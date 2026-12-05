package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/knowledge"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

var kbCodePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{2,63}$`)
var kbSourcePattern = regexp.MustCompile(`^KB-[A-Z0-9-]{2,64}$`)

func (s *Service) ListKnowledgeBases(ctx context.Context, _ *auth.Principal, page, size int) (model.Page[model.KnowledgeBase], *model.AppError) {
	page, size, aerr := pagination(page, size)
	if aerr != nil {
		return model.Page[model.KnowledgeBase]{}, aerr
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.KnowledgeBase{}).Where("deleted_at IS NULL")
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.KnowledgeBase]{}, model.NewError(500, model.CodeInternal, "查询知识库失败")
	}
	var items []model.KnowledgeBase
	if err := q.Order("id asc").Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return model.Page[model.KnowledgeBase]{}, model.NewError(500, model.CodeInternal, "查询知识库失败")
	}
	for i := range items {
		s.fillKnowledgeCounts(ctx, &items[i])
	}
	if items == nil {
		items = []model.KnowledgeBase{}
	}
	return model.Page[model.KnowledgeBase]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) fillKnowledgeCounts(ctx context.Context, kb *model.KnowledgeBase) {
	var docs, chunks int64
	_ = s.Store.DB.WithContext(ctx).Model(&model.KnowledgeDocument{}).Where("kb_id = ? AND deleted_at IS NULL", kb.ID).Count(&docs).Error
	_ = s.Store.DB.WithContext(ctx).Model(&model.KnowledgeChunk{}).Where("kb_id = ? AND deleted_at IS NULL", kb.ID).Count(&chunks).Error
	kb.DocumentCount = int(docs)
	kb.ChunkCount = int(chunks)
}

func (s *Service) CreateKnowledgeBase(ctx context.Context, p *auth.Principal, in model.KnowledgeBaseCreateRequest, m Meta) (model.KnowledgeBase, *model.AppError) {
	in.Code = strings.TrimSpace(in.Code)
	in.Name = strings.TrimSpace(in.Name)
	if !kbCodePattern.MatchString(in.Code) {
		return model.KnowledgeBase{}, model.FieldError("code", "PATTERN", "code 必须为 3-64 位字母、数字、下划线或短横线")
	}
	if in.Name == "" || len([]rune(in.Name)) > 128 {
		return model.KnowledgeBase{}, model.FieldError("name", "LENGTH", "name 必须为 1-128 字符")
	}
	if len([]rune(in.Description)) > 512 {
		return model.KnowledgeBase{}, model.FieldError("description", "MAX_LENGTH", "description 最多 512 字符")
	}
	now := time.Now().UTC()
	row := model.KnowledgeBase{Code: in.Code, Name: in.Name, Description: in.Description, Status: model.KnowledgeStatusActive, Version: 1, CreatedBy: p.UserID, CreatedAt: now, UpdatedAt: now}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return writeAudit(tx, m, "KB_CREATE", "knowledge_base", row.ID.String(), nil, nil,
			map[string]any{"code": row.Code, "nameLength": len([]rune(row.Name)), "status": row.Status})
	})
	if err != nil {
		if isDuplicate(err) {
			return model.KnowledgeBase{}, model.Duplicated("code", "知识库 code 已存在")
		}
		return model.KnowledgeBase{}, model.NewError(500, model.CodeInternal, "创建知识库失败")
	}
	return row, nil
}

func (s *Service) GetKnowledgeBase(ctx context.Context, rawID string) (model.KnowledgeBase, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.KnowledgeBase{}, aerr
	}
	var row model.KnowledgeBase
	if err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.KnowledgeBase{}, model.NotFound("知识库不存在")
		}
		return model.KnowledgeBase{}, model.NewError(500, model.CodeInternal, "查询知识库失败")
	}
	s.fillKnowledgeCounts(ctx, &row)
	return row, nil
}

func (s *Service) UpdateKnowledgeBase(ctx context.Context, p *auth.Principal, rawID string, in model.KnowledgeBaseUpdateRequest, m Meta) (model.KnowledgeBase, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.KnowledgeBase{}, aerr
	}
	if in.Version < 1 {
		return model.KnowledgeBase{}, model.FieldError("version", "REQUIRED", "version 必须提供")
	}
	if in.Name != nil && (strings.TrimSpace(*in.Name) == "" || len([]rune(*in.Name)) > 128) {
		return model.KnowledgeBase{}, model.FieldError("name", "LENGTH", "name 必须为 1-128 字符")
	}
	if in.Description != nil && len([]rune(*in.Description)) > 512 {
		return model.KnowledgeBase{}, model.FieldError("description", "MAX_LENGTH", "description 最多 512 字符")
	}
	var out model.KnowledgeBase
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cur model.KnowledgeBase
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND deleted_at IS NULL", id).First(&cur).Error; err != nil {
			return err
		}
		if cur.Version != in.Version {
			return model.VersionConflict(cur.Version, in.Version)
		}
		if in.Name != nil {
			cur.Name = *in.Name
		}
		if in.Description != nil {
			cur.Description = *in.Description
		}
		cur.Version++
		cur.UpdatedAt = time.Now().UTC()
		if err := tx.Save(&cur).Error; err != nil {
			return err
		}
		if err := writeAudit(tx, m, "KB_UPDATE", "knowledge_base", cur.ID.String(), nil, nil,
			map[string]any{"version": cur.Version, "nameLength": len([]rune(cur.Name))}); err != nil {
			return err
		}
		out = cur
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.KnowledgeBase{}, model.NotFound("知识库不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.KnowledgeBase{}, ae
		}
		return model.KnowledgeBase{}, model.NewError(500, model.CodeInternal, "更新知识库失败")
	}
	s.fillKnowledgeCounts(ctx, &out)
	return out, nil
}

func (s *Service) DeleteKnowledgeBase(ctx context.Context, p *auth.Principal, rawID string, m Meta) *model.AppError {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return aerr
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cur model.KnowledgeBase
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND deleted_at IS NULL", id).First(&cur).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		if err := tx.Model(&model.KnowledgeBase{}).Where("id = ?", id).Updates(map[string]any{
			"deleted_at": now, "status": model.KnowledgeStatusDeleted, "updated_at": now,
			"version": gorm.Expr("version + 1"),
		}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.KnowledgeDocument{}).Where("kb_id = ? AND deleted_at IS NULL", id).Updates(map[string]any{
			"deleted_at": now, "status": model.KnowledgeStatusDeleted, "updated_at": now,
			"version": gorm.Expr("version + 1"),
		}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.KnowledgeChunk{}).Where("kb_id = ? AND deleted_at IS NULL", id).Update("deleted_at", now).Error; err != nil {
			return err
		}
		if err := writeAudit(tx, m, "KB_DELETE", "knowledge_base", cur.ID.String(), nil, nil,
			map[string]any{"code": cur.Code, "softDeleted": true}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.NotFound("知识库不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return ae
		}
		return model.NewError(500, model.CodeInternal, "删除知识库失败")
	}
	return nil
}

func (s *Service) ListKnowledgeDocuments(ctx context.Context, rawKBID string, page, size int) (model.Page[model.KnowledgeDocumentSummary], *model.AppError) {
	page, size, aerr := pagination(page, size)
	if aerr != nil {
		return model.Page[model.KnowledgeDocumentSummary]{}, aerr
	}
	kb, aerr := s.GetKnowledgeBase(ctx, rawKBID)
	if aerr != nil {
		return model.Page[model.KnowledgeDocumentSummary]{}, aerr
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.KnowledgeDocument{}).Where("kb_id = ? AND deleted_at IS NULL", kb.ID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.KnowledgeDocumentSummary]{}, model.NewError(500, model.CodeInternal, "查询文档失败")
	}
	var rows []model.KnowledgeDocument
	if err := q.Order("id asc").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return model.Page[model.KnowledgeDocumentSummary]{}, model.NewError(500, model.CodeInternal, "查询文档失败")
	}
	items := make([]model.KnowledgeDocumentSummary, 0, len(rows))
	for _, r := range rows {
		var chunks int64
		_ = s.Store.DB.WithContext(ctx).Model(&model.KnowledgeChunk{}).Where("doc_id = ? AND deleted_at IS NULL", r.ID).Count(&chunks).Error
		items = append(items, documentSummary(r, int(chunks)))
	}
	return model.Page[model.KnowledgeDocumentSummary]{Items: items, Total: total, Page: page, Size: size}, nil
}

func documentSummary(d model.KnowledgeDocument, chunks int) model.KnowledgeDocumentSummary {
	return model.KnowledgeDocumentSummary{
		ID: d.ID.String(), KbID: d.KbID.String(), SourceID: d.SourceID, Title: d.Title,
		ContentLength: d.ContentLength, ChunkCount: chunks, Status: d.Status, Version: d.Version,
		CreatedAt: timeString(d.CreatedAt), UpdatedAt: timeString(d.UpdatedAt),
	}
}

func documentOut(d model.KnowledgeDocument, chunks int) model.KnowledgeDocumentOut {
	return model.KnowledgeDocumentOut{KnowledgeDocumentSummary: documentSummary(d, chunks), Content: d.Content}
}

func (s *Service) CreateKnowledgeDocument(ctx context.Context, p *auth.Principal, rawKBID string, in model.KnowledgeDocumentCreateRequest, m Meta) (model.KnowledgeDocumentOut, *model.AppError) {
	kb, aerr := s.GetKnowledgeBase(ctx, rawKBID)
	if aerr != nil {
		return model.KnowledgeDocumentOut{}, aerr
	}
	in.SourceID = strings.TrimSpace(in.SourceID)
	in.Title = strings.TrimSpace(in.Title)
	if !kbSourcePattern.MatchString(in.SourceID) {
		return model.KnowledgeDocumentOut{}, model.FieldError("sourceId", "PATTERN", "sourceId 必须形如 KB-XXX")
	}
	if in.Title == "" || len([]rune(in.Title)) > 128 {
		return model.KnowledgeDocumentOut{}, model.FieldError("title", "LENGTH", "title 必须为 1-128 字符")
	}
	if strings.TrimSpace(in.Content) == "" || len([]rune(in.Content)) > 200000 {
		return model.KnowledgeDocumentOut{}, model.FieldError("content", "LENGTH", "content 必须为 1-200000 字符")
	}
	now := time.Now().UTC()
	doc := model.KnowledgeDocument{
		KbID: kb.ID, SourceID: in.SourceID, Title: in.Title, Content: in.Content,
		ContentLength: len([]rune(in.Content)), Status: model.KnowledgeStatusActive,
		Version: 1, CreatedBy: p.UserID, CreatedAt: now, UpdatedAt: now,
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&model.KnowledgeDocument{}).Where("kb_id = ? AND source_id = ? AND deleted_at IS NULL", kb.ID, in.SourceID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return model.Duplicated("sourceId", "该知识库内 sourceId 已存在")
		}
		if err := tx.Create(&doc).Error; err != nil {
			return err
		}
		if err := s.writeChunksTx(tx, kb.ID, doc.ID, doc.SourceID, doc.Content, now, p.UserID); err != nil {
			return err
		}
		return writeAudit(tx, m, "KB_DOC_CREATE", "knowledge_document", doc.ID.String(), nil, nil,
			map[string]any{"kbId": kb.ID.String(), "sourceId": doc.SourceID, "contentLength": doc.ContentLength, "chunkCount": len(knowledge.ChunkText(doc.Content))})
	})
	if err != nil {
		if isDuplicate(err) {
			return model.KnowledgeDocumentOut{}, model.Duplicated("sourceId", "该知识库内 sourceId 已存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.KnowledgeDocumentOut{}, ae
		}
		return model.KnowledgeDocumentOut{}, model.NewError(500, model.CodeInternal, "创建文档失败")
	}
	return documentOut(doc, len(knowledge.ChunkText(doc.Content))), nil
}

func (s *Service) writeChunksTx(tx *gorm.DB, kbID, docID model.ID, sourceID, content string, now time.Time, actor model.ID) error {
	// chunk_id is globally unique in MySQL. Scope it by document + write
	// generation so the same sourceId in another KB, or a content rewrite
	// that soft-deletes the old chunks, cannot collide with a tombstone.
	generation := fmt.Sprintf("%s@%s@%d", sourceID, docID.String(), now.UnixNano())
	for i, piece := range knowledge.ChunkText(content) {
		row := model.KnowledgeChunk{
			KbID: kbID, DocID: docID, ChunkNo: i + 1, ChunkID: knowledge.ChunkID(generation, i+1),
			Content: piece, NgramText: piece, CreatedAt: now,
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) GetKnowledgeDocument(ctx context.Context, rawDocID string) (model.KnowledgeDocumentOut, *model.AppError) {
	id, aerr := pathID(rawDocID)
	if aerr != nil {
		return model.KnowledgeDocumentOut{}, aerr
	}
	var doc model.KnowledgeDocument
	if err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&doc).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.KnowledgeDocumentOut{}, model.NotFound("文档不存在")
		}
		return model.KnowledgeDocumentOut{}, model.NewError(500, model.CodeInternal, "查询文档失败")
	}
	var chunks int64
	_ = s.Store.DB.WithContext(ctx).Model(&model.KnowledgeChunk{}).Where("doc_id = ? AND deleted_at IS NULL", doc.ID).Count(&chunks).Error
	return documentOut(doc, int(chunks)), nil
}

func (s *Service) GetKBScopedDocument(ctx context.Context, rawKBID, rawDocID string) (model.KnowledgeDocumentOut, *model.AppError) {
	kb, aerr := s.GetKnowledgeBase(ctx, rawKBID)
	if aerr != nil {
		return model.KnowledgeDocumentOut{}, aerr
	}
	doc, aerr := s.GetKnowledgeDocument(ctx, rawDocID)
	if aerr != nil {
		return model.KnowledgeDocumentOut{}, aerr
	}
	if doc.KbID != kb.ID.String() {
		return model.KnowledgeDocumentOut{}, model.NotFound("文档不存在")
	}
	return doc, nil
}

func (s *Service) UpdateKnowledgeDocument(ctx context.Context, p *auth.Principal, rawKBID, rawDocID string, in model.KnowledgeDocumentUpdateRequest, m Meta) (model.KnowledgeDocumentOut, *model.AppError) {
	kb, aerr := s.GetKnowledgeBase(ctx, rawKBID)
	if aerr != nil {
		return model.KnowledgeDocumentOut{}, aerr
	}
	id, aerr := pathID(rawDocID)
	if aerr != nil {
		return model.KnowledgeDocumentOut{}, aerr
	}
	if in.Version < 1 {
		return model.KnowledgeDocumentOut{}, model.FieldError("version", "REQUIRED", "version 必须提供")
	}
	var out model.KnowledgeDocument
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cur model.KnowledgeDocument
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND kb_id = ? AND deleted_at IS NULL", id, kb.ID).First(&cur).Error; err != nil {
			return err
		}
		if cur.Version != in.Version {
			return model.VersionConflict(cur.Version, in.Version)
		}
		now := time.Now().UTC()
		if in.Title != nil {
			if strings.TrimSpace(*in.Title) == "" || len([]rune(*in.Title)) > 128 {
				return model.FieldError("title", "LENGTH", "title 必须为 1-128 字符")
			}
			cur.Title = *in.Title
		}
		rewrite := false
		if in.Content != nil {
			if strings.TrimSpace(*in.Content) == "" || len([]rune(*in.Content)) > 200000 {
				return model.FieldError("content", "LENGTH", "content 必须为 1-200000 字符")
			}
			cur.Content = *in.Content
			cur.ContentLength = len([]rune(cur.Content))
			rewrite = true
		}
		cur.Version++
		cur.UpdatedAt = now
		if err := tx.Save(&cur).Error; err != nil {
			return err
		}
		if rewrite {
			if err := tx.Model(&model.KnowledgeChunk{}).Where("doc_id = ? AND deleted_at IS NULL", cur.ID).Update("deleted_at", now).Error; err != nil {
				return err
			}
			if err := s.writeChunksTx(tx, kb.ID, cur.ID, cur.SourceID, cur.Content, now, p.UserID); err != nil {
				return err
			}
		}
		if err := writeAudit(tx, m, "KB_DOC_UPDATE", "knowledge_document", cur.ID.String(), nil, nil,
			map[string]any{"kbId": kb.ID.String(), "sourceId": cur.SourceID, "version": cur.Version, "contentLength": cur.ContentLength}); err != nil {
			return err
		}
		out = cur
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.KnowledgeDocumentOut{}, model.NotFound("文档不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.KnowledgeDocumentOut{}, ae
		}
		return model.KnowledgeDocumentOut{}, model.NewError(500, model.CodeInternal, "更新文档失败")
	}
	var chunks int64
	_ = s.Store.DB.WithContext(ctx).Model(&model.KnowledgeChunk{}).Where("doc_id = ? AND deleted_at IS NULL", out.ID).Count(&chunks).Error
	return documentOut(out, int(chunks)), nil
}

func (s *Service) DeleteKnowledgeDocument(ctx context.Context, p *auth.Principal, rawKBID, rawDocID string, m Meta) *model.AppError {
	kb, aerr := s.GetKnowledgeBase(ctx, rawKBID)
	if aerr != nil {
		return aerr
	}
	id, aerr := pathID(rawDocID)
	if aerr != nil {
		return aerr
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cur model.KnowledgeDocument
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND kb_id = ? AND deleted_at IS NULL", id, kb.ID).First(&cur).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		if err := tx.Model(&model.KnowledgeDocument{}).Where("id = ?", cur.ID).Updates(map[string]any{
			"deleted_at": now, "status": model.KnowledgeStatusDeleted, "updated_at": now,
			"version": gorm.Expr("version + 1"),
		}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.KnowledgeChunk{}).Where("doc_id = ? AND deleted_at IS NULL", cur.ID).Update("deleted_at", now).Error; err != nil {
			return err
		}
		return writeAudit(tx, m, "KB_DOC_DELETE", "knowledge_document", cur.ID.String(), nil, nil,
			map[string]any{"kbId": kb.ID.String(), "sourceId": cur.SourceID})
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.NotFound("文档不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return ae
		}
		return model.NewError(500, model.CodeInternal, "删除文档失败")
	}
	return nil
}

// resolveKnowledgeBases maps public KB codes to ids. An unknown selected code
// is a 400 rather than silently searching a different corpus.
func (s *Service) resolveKnowledgeBases(ctx context.Context, codes []string) (map[model.ID]string, []model.ID, *model.AppError) {
	q := s.Store.DB.WithContext(ctx).Model(&model.KnowledgeBase{}).Where("deleted_at IS NULL AND status = ?", model.KnowledgeStatusActive)
	if len(codes) > 0 {
		q = q.Where("code IN ?", codes)
	}
	var rows []model.KnowledgeBase
	if err := q.Order("id asc").Limit(200).Find(&rows).Error; err != nil {
		return nil, nil, model.NewError(500, model.CodeInternal, "读取知识库失败")
	}
	byCode := make(map[string]model.KnowledgeBase, len(rows))
	for _, r := range rows {
		byCode[r.Code] = r
	}
	ids := make([]model.ID, 0, len(rows))
	codeByID := make(map[model.ID]string, len(rows))
	for _, code := range codes {
		code = strings.TrimSpace(code)
		if code == "" {
			continue
		}
		kb, ok := byCode[code]
		if !ok {
			return nil, nil, model.FieldError("knowledgeBaseIds", "NOT_FOUND", "知识库不存在："+code)
		}
		ids = append(ids, kb.ID)
		codeByID[kb.ID] = kb.Code
	}
	if len(codes) == 0 {
		for _, r := range rows {
			ids = append(ids, r.ID)
			codeByID[r.ID] = r.Code
		}
	}
	return codeByID, ids, nil
}

func queryTokens(query string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 16)
	add := func(v string) {
		v = strings.TrimSpace(v)
		if len([]rune(v)) < 1 || seen[v] {
			return
		}
		seen[v] = true
		out = append(out, v)
	}
	for _, word := range strings.FieldsFunc(query, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("，,。；;：:？！?!、()（）[]【】", r)
	}) {
		if len([]rune(word)) >= 2 {
			add(word)
		}
	}
	han := make([]rune, 0, len(query))
	flush := func() {
		if len(han) >= 2 {
			for i := 0; i+2 <= len(han) && len(out) < 10; i++ {
				add(string(han[i : i+2]))
			}
			if len(out) < 10 {
				add(string(han))
			}
		}
		han = han[:0]
	}
	for _, r := range query {
		if unicode.Is(unicode.Han, r) {
			han = append(han, r)
		} else {
			flush()
		}
	}
	flush()
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}

// retrieveKnowledge is the only retrieval path for search, QA and advice. It
// reads at most 50 candidate chunks and returns at most topK (<=5).
func (s *Service) retrieveKnowledge(ctx context.Context, query string, codes []string, topK int) ([]model.KnowledgeHit, []string, *model.AppError) {
	if topK <= 0 {
		topK = 5
	}
	if topK > 5 {
		topK = 5
	}
	codeByID, ids, aerr := s.resolveKnowledgeBases(ctx, codes)
	if aerr != nil {
		return nil, nil, aerr
	}
	searched := make([]string, 0, len(ids))
	for _, id := range ids {
		searched = append(searched, codeByID[id])
	}
	if len(ids) == 0 || strings.TrimSpace(query) == "" {
		return []model.KnowledgeHit{}, searched, nil
	}
	tokens := queryTokens(query)
	if len(tokens) == 0 {
		tokens = []string{strings.TrimSpace(query)}
	}
	var rows []model.KnowledgeChunk
	if s.Store.IsMySQL() {
		boolQuery := make([]string, 0, len(tokens))
		for _, t := range tokens {
			boolQuery = append(boolQuery, "+"+t)
		}
		err := s.Store.DB.WithContext(ctx).Where("deleted_at IS NULL AND kb_id IN ?", ids).
			Where("MATCH(ngram_text) AGAINST(? IN BOOLEAN MODE)", strings.Join(boolQuery, " ")).
			Order("id desc").Limit(50).Find(&rows).Error
		if err != nil {
			rows = nil
		}
	}
	if len(rows) == 0 {
		q := s.Store.DB.WithContext(ctx).Where("deleted_at IS NULL AND kb_id IN ?", ids)
		conds := make([]string, 0, len(tokens))
		args := make([]any, 0, len(tokens))
		for _, t := range tokens {
			conds = append(conds, "ngram_text LIKE ?")
			args = append(args, "%"+t+"%")
		}
		if err := q.Where("("+strings.Join(conds, " OR ")+")", args...).Order("id desc").Limit(50).Find(&rows).Error; err != nil {
			return nil, nil, model.NewError(500, model.CodeInternal, "检索知识库失败")
		}
	}
	type scored struct {
		row   model.KnowledgeChunk
		score float64
	}
	list := make([]scored, 0, len(rows))
	for _, row := range rows {
		hitCount := 0
		for _, t := range tokens {
			if strings.Contains(row.NgramText, t) {
				hitCount++
			}
		}
		if hitCount == 0 {
			continue
		}
		list = append(list, scored{row: row, score: float64(hitCount) / float64(len(tokens))})
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].score == list[j].score {
			return list[i].row.ID > list[j].row.ID
		}
		return list[i].score > list[j].score
	})
	if len(list) > topK {
		list = list[:topK]
	}
	if len(list) == 0 {
		return []model.KnowledgeHit{}, searched, nil
	}
	docIDs := make([]model.ID, 0, len(list))
	for _, s := range list {
		docIDs = append(docIDs, s.row.DocID)
	}
	var docs []model.KnowledgeDocument
	if err := s.Store.DB.WithContext(ctx).Where("id IN ? AND deleted_at IS NULL", docIDs).Find(&docs).Error; err != nil {
		return nil, nil, model.NewError(500, model.CodeInternal, "读取引用原文失败")
	}
	docByID := make(map[model.ID]model.KnowledgeDocument, len(docs))
	for _, d := range docs {
		docByID[d.ID] = d
	}
	hits := make([]model.KnowledgeHit, 0, len(list))
	for _, item := range list {
		doc, ok := docByID[item.row.DocID]
		if !ok {
			continue
		}
		hits = append(hits, model.KnowledgeHit{
			Citation: model.Citation{
				SourceID: doc.SourceID, Title: doc.Title,
				Snippet: clampText(item.row.Content, 180), Score: item.score,
				KnowledgeBaseID: codeByID[item.row.KbID], ChunkID: item.row.ChunkID,
				DocumentID:  doc.ID.String(),
				DocumentURL: fmt.Sprintf("/api/v1/knowledge/documents/%s?chunkId=%s", doc.ID.String(), item.row.ChunkID),
			},
			Content: item.row.Content,
		})
	}
	return hits, searched, nil
}

func (s *Service) SearchKnowledge(ctx context.Context, _ *auth.Principal, in model.KnowledgeSearchRequest) (model.KnowledgeSearchResponse, *model.AppError) {
	if in.WebEnabled {
		return model.KnowledgeSearchResponse{}, model.WebDisabled("联网检索未配置，webEnabled 必须为 false")
	}
	query := strings.TrimSpace(in.Query)
	if query == "" || len([]rune(query)) > 512 {
		return model.KnowledgeSearchResponse{}, model.FieldError("query", "LENGTH", "query 必须为 1-512 字符")
	}
	if len(in.KnowledgeBaseIDs) > 10 {
		return model.KnowledgeSearchResponse{}, model.FieldError("knowledgeBaseIds", "MAX_ITEMS", "最多选择 10 个知识库")
	}
	hits, searched, aerr := s.retrieveKnowledge(ctx, query, in.KnowledgeBaseIDs, in.TopK)
	if aerr != nil {
		return model.KnowledgeSearchResponse{}, aerr
	}
	items := make([]model.Citation, 0, len(hits))
	for _, h := range hits {
		items = append(items, h.Citation)
	}
	return model.KnowledgeSearchResponse{
		Query: query, Items: items, Total: len(items), SearchedKnowledgeBaseIDs: searched,
		WebEnabled: false, WebStatus: "DISABLED",
	}, nil
}
