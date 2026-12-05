// Package knowledge owns the embedded P1 knowledge seed. It is intentionally
// tiny and deterministic: MySQL is the runtime index, the seed only fills the
// curated P1 documents once and never loads all documents into memory.
package knowledge

import (
	"context"
	"embed"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

//go:embed seeddata/*.md
var seedFS embed.FS

const (
	ChunkRunes   = 320
	OverlapRunes = 64
)

type seedDoc struct {
	SourceID        string
	Title           string
	KnowledgeBaseID string
	Body            string
}

// ChunkText splits a document into deterministic 320-rune windows with a
// 64-rune overlap. It never returns empty chunks.
func ChunkText(content string) []string {
	runes := []rune(strings.TrimSpace(content))
	if len(runes) == 0 {
		return nil
	}
	out := make([]string, 0, (len(runes)/ChunkRunes)+1)
	for start := 0; start < len(runes); {
		end := start + ChunkRunes
		if end > len(runes) {
			end = len(runes)
		}
		piece := strings.TrimSpace(string(runes[start:end]))
		if piece != "" {
			out = append(out, piece)
		}
		if end == len(runes) {
			break
		}
		start = end - OverlapRunes
		if start <= 0 {
			start = end
		}
	}
	return out
}

// ChunkID is the only citation key accepted from the model.
func ChunkID(sourceID string, no int) string {
	return sourceID + "#" + strconv.Itoa(no)
}

func loadSeedDocs() ([]seedDoc, error) {
	entries, err := seedFS.ReadDir("seeddata")
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	docs := make([]seedDoc, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := seedFS.ReadFile("seeddata/" + e.Name())
		if err != nil {
			return nil, err
		}
		doc := parseMarkdown(string(raw))
		if doc.SourceID == "" || doc.KnowledgeBaseID == "" || strings.TrimSpace(doc.Body) == "" {
			return nil, fmt.Errorf("invalid knowledge seed %s", e.Name())
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func parseMarkdown(raw string) seedDoc {
	doc := seedDoc{}
	text := strings.ReplaceAll(raw, "\r\n", "\n")
	if strings.HasPrefix(text, "---\n") {
		if end := strings.Index(text[4:], "\n---"); end >= 0 {
			header := text[4 : 4+end]
			doc.Body = strings.TrimSpace(text[4+end+5:])
			for _, line := range strings.Split(header, "\n") {
				key, value, ok := strings.Cut(line, ":")
				if !ok {
					continue
				}
				value = strings.TrimSpace(strings.Trim(value, `"'`))
				switch strings.TrimSpace(key) {
				case "sourceId", "source_id":
					doc.SourceID = value
				case "title":
					doc.Title = value
				case "knowledgeBaseId", "knowledge_base_id":
					doc.KnowledgeBaseID = value
				}
			}
		}
	}
	if strings.TrimSpace(doc.Body) == "" {
		doc.Body = strings.TrimSpace(text)
	}
	return doc
}

// Seed is idempotent and batch-upserts the curated knowledge documents. Each
// document and its chunks are committed independently; the whole table is
// never loaded into memory.
func Seed(ctx context.Context, db *gorm.DB, log interface{ Info(string, ...any) }) error {
	docs, err := loadSeedDocs()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, doc := range docs {
		err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var kb model.KnowledgeBase
			if err := tx.Where("code = ?", doc.KnowledgeBaseID).First(&kb).Error; err != nil {
				if err != gorm.ErrRecordNotFound {
					return err
				}
				kb = model.KnowledgeBase{
					Code: doc.KnowledgeBaseID, Name: doc.KnowledgeBaseID,
					Description: "P1 内置知识库", Status: model.KnowledgeStatusActive,
					Version: 1, CreatedAt: now, UpdatedAt: now,
				}
				if err := tx.Create(&kb).Error; err != nil {
					return err
				}
			}
			var existing model.KnowledgeDocument
			err := tx.Where("kb_id = ? AND source_id = ? AND deleted_at IS NULL", kb.ID, doc.SourceID).First(&existing).Error
			if err == nil && existing.Content == doc.Body {
				return nil
			}
			if err != nil && err != gorm.ErrRecordNotFound {
				return err
			}
			if err == nil {
				// Content drift: soft-delete old chunks and rewrite content.
				if e := tx.Model(&model.KnowledgeChunk{}).Where("doc_id = ? AND deleted_at IS NULL", existing.ID).
					Update("deleted_at", now).Error; e != nil {
					return e
				}
				if e := tx.Model(&model.KnowledgeDocument{}).Where("id = ?", existing.ID).Updates(map[string]any{
					"title": doc.Title, "content": doc.Body, "content_length": len([]rune(doc.Body)),
					"version": gorm.Expr("version + 1"), "updated_at": now,
				}).Error; e != nil {
					return e
				}
				return writeChunks(tx, kb.ID, existing.ID, doc, now)
			}
			row := model.KnowledgeDocument{
				KbID: kb.ID, SourceID: doc.SourceID, Title: doc.Title, Content: doc.Body,
				ContentLength: len([]rune(doc.Body)), Status: model.KnowledgeStatusActive,
				Version: 1, CreatedAt: now, UpdatedAt: now,
			}
			if e := tx.Create(&row).Error; e != nil {
				return e
			}
			return writeChunks(tx, kb.ID, row.ID, doc, now)
		})
		if err != nil {
			return fmt.Errorf("seed knowledge %s: %w", doc.SourceID, err)
		}
	}
	if log != nil {
		log.Info("knowledge seed completed", "documents", len(docs))
	}
	return nil
}

func writeChunks(tx *gorm.DB, kbID, docID model.ID, doc seedDoc, now time.Time) error {
	for i, piece := range ChunkText(doc.Body) {
		chunk := model.KnowledgeChunk{
			KbID: kbID, DocID: docID, ChunkNo: i + 1,
			ChunkID: ChunkID(doc.SourceID, i+1), Content: piece,
			NgramText: piece, CreatedAt: now,
		}
		if err := tx.Create(&chunk).Error; err != nil {
			return err
		}
	}
	return nil
}
