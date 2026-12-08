package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/ai"
	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func (s *Service) qaSessionOut(row model.QaSession) model.QaSessionOut {
	return model.QaSessionOut{
		ID: row.ID.String(), Title: row.Title, MessageCount: row.MessageCount,
		LastMessageAt: timePtrString(row.LastMessageAt),
		CreatedAt:     timeString(row.CreatedAt), UpdatedAt: timeString(row.UpdatedAt),
	}
}

func (s *Service) qaMessageOut(row model.QaMessage) model.QaMessageOut {
	cites := []model.Citation(row.Citations)
	if cites == nil {
		cites = []model.Citation{}
	}
	return model.QaMessageOut{
		ID: row.ID.String(), SessionID: row.SessionID.String(), Role: row.Role,
		Content: row.Content, Citations: cites, Status: row.Status, Source: row.Source,
		ModelVersion: row.ModelVersion, Degraded: row.Degraded, DegradedReason: row.DegradedReason,
		FeedbackRating: row.FeedbackRating, FeedbackReason: row.FeedbackReason,
		RegeneratedFrom: strPtrOrNil(row.RegeneratedFrom), CreatedAt: timeString(row.CreatedAt),
	}
}

func (s *Service) CreateQaSession(ctx context.Context, p *auth.Principal, in model.QaSessionCreateRequest) (model.QaSessionOut, *model.AppError) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "新会话"
	}
	if len([]rune(title)) > 128 {
		return model.QaSessionOut{}, model.FieldError("title", "MAX_LENGTH", "title 最多 128 字符")
	}
	now := time.Now().UTC()
	row := model.QaSession{OrgID: p.OrgID, UserID: p.UserID, Title: title, Status: "ACTIVE", CreatedAt: now, UpdatedAt: now}
	if err := s.Store.DB.WithContext(ctx).Create(&row).Error; err != nil {
		return model.QaSessionOut{}, model.NewError(500, model.CodeInternal, "创建会话失败")
	}
	return s.qaSessionOut(row), nil
}

func (s *Service) ListQaSessions(ctx context.Context, p *auth.Principal, page, size int) (model.Page[model.QaSessionOut], *model.AppError) {
	page, size, aerr := pagination(page, size)
	if aerr != nil {
		return model.Page[model.QaSessionOut]{}, aerr
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.QaSession{}).Where("user_id = ? AND deleted_at IS NULL", p.UserID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.QaSessionOut]{}, model.NewError(500, model.CodeInternal, "查询会话失败")
	}
	var rows []model.QaSession
	if err := q.Order("updated_at desc, id desc").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return model.Page[model.QaSessionOut]{}, model.NewError(500, model.CodeInternal, "查询会话失败")
	}
	items := make([]model.QaSessionOut, 0, len(rows))
	for _, r := range rows {
		items = append(items, s.qaSessionOut(r))
	}
	return model.Page[model.QaSessionOut]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) GetQaSession(ctx context.Context, p *auth.Principal, rawID string) (model.QaSessionOut, *model.AppError) {
	row, aerr := s.loadOwnedSession(ctx, p, rawID)
	if aerr != nil {
		return model.QaSessionOut{}, aerr
	}
	return s.qaSessionOut(row), nil
}

func (s *Service) loadOwnedSession(ctx context.Context, p *auth.Principal, rawID string) (model.QaSession, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.QaSession{}, aerr
	}
	var row model.QaSession
	err := s.Store.DB.WithContext(ctx).Where("id = ? AND user_id = ? AND deleted_at IS NULL", id, p.UserID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.QaSession{}, model.NotFound("会话不存在")
	}
	if err != nil {
		return model.QaSession{}, model.NewError(500, model.CodeInternal, "查询会话失败")
	}
	return row, nil
}

func (s *Service) DeleteQaSession(ctx context.Context, p *auth.Principal, rawID string, m Meta) *model.AppError {
	row, aerr := s.loadOwnedSession(ctx, p, rawID)
	if aerr != nil {
		return aerr
	}
	now := time.Now().UTC()
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Model(&model.QaSession{}).Where("id = ? AND user_id = ?", row.ID, p.UserID).Updates(map[string]any{
			"deleted_at": now, "status": "DELETED", "updated_at": now,
		}).Error; err != nil {
			return err
		}
		return writeAudit(tx, m, "AI_SESSION_DELETE", "qa_session", row.ID.String(), &row.OrgID, nil,
			map[string]any{"softDeleted": true, "messageCount": row.MessageCount, "retentionDays": model.SoftDeleteRetentionDays})
	})
	if err != nil {
		return model.NewError(500, model.CodeInternal, "删除会话失败")
	}
	return nil
}

func (s *Service) ListQaMessages(ctx context.Context, p *auth.Principal, rawID string, page, size int) (model.Page[model.QaMessageOut], *model.AppError) {
	page, size, aerr := pagination(page, size)
	if aerr != nil {
		return model.Page[model.QaMessageOut]{}, aerr
	}
	if size > 100 {
		return model.Page[model.QaMessageOut]{}, model.FieldError("size", "RANGE", "消息 size 不能超过 100")
	}
	sess, aerr := s.loadOwnedSession(ctx, p, rawID)
	if aerr != nil {
		return model.Page[model.QaMessageOut]{}, aerr
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.QaMessage{}).Where("session_id = ?", sess.ID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.QaMessageOut]{}, model.NewError(500, model.CodeInternal, "查询消息失败")
	}
	var rows []model.QaMessage
	// page=1 is the newest N; rows are reversed below so the UI renders in
	// chronological order without dropping the latest message.
	if err := q.Order("created_at desc, id desc").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return model.Page[model.QaMessageOut]{}, model.NewError(500, model.CodeInternal, "查询消息失败")
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	items := make([]model.QaMessageOut, 0, len(rows))
	for _, r := range rows {
		items = append(items, s.qaMessageOut(r))
	}
	return model.Page[model.QaMessageOut]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) FeedbackQaMessage(ctx context.Context, p *auth.Principal, rawID string, in model.FeedbackRequest, m Meta) (map[string]any, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return nil, aerr
	}
	if !validEnum(in.Rating, []string{model.FeedbackHelpful, model.FeedbackNotHelpful}) {
		return nil, model.FieldError("rating", "ENUM", "rating 只能是 HELPFUL/NOT_HELPFUL")
	}
	if len([]rune(in.Reason)) > 500 {
		return nil, model.FieldError("reason", "MAX_LENGTH", "reason 最多 500 字符")
	}
	var msg model.QaMessage
	if err := s.Store.DB.WithContext(ctx).Where("id = ? AND user_id = ?", id, p.UserID).First(&msg).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.NotFound("消息不存在")
		}
		return nil, model.NewError(500, model.CodeInternal, "查询消息失败")
	}
	var sess model.QaSession
	if err := s.Store.DB.WithContext(ctx).Where("id = ? AND user_id = ? AND deleted_at IS NULL", msg.SessionID, p.UserID).First(&sess).Error; err != nil {
		return nil, model.NotFound("消息不存在")
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Model(&model.QaMessage{}).Where("id = ?", msg.ID).Updates(map[string]any{
			"feedback_rating": in.Rating, "feedback_reason": in.Reason,
		}).Error; err != nil {
			return err
		}
		return writeAudit(tx, m, "AI_FEEDBACK", "qa_message", msg.ID.String(), &msg.OrgID, nil,
			map[string]any{"rating": in.Rating, "reasonLength": len([]rune(in.Reason)), "sessionId": msg.SessionID.String()})
	})
	if err != nil {
		return nil, model.NewError(500, model.CodeInternal, "记录反馈失败")
	}
	return map[string]any{"messageId": msg.ID.String(), "rating": in.Rating}, nil
}

type qaGenerated struct {
	answer       string
	citations    []model.Citation
	citationMode string
	status       string
	source       string
	modelVersion string
	degraded     bool
	reason       string
	reasonCode   string
	retryable    bool
	noHit        bool
	blocked      bool
	safetyNotice string
	llmCalled    bool
}

func (s *Service) callQA(ctx context.Context, question string, kbCodes []string, topK int, hits []model.KnowledgeHit) qaGenerated {
	allowedChunks := make(map[string]model.Citation, len(hits))
	allowedSources := make(map[string]bool, len(hits))
	for _, h := range hits {
		allowedChunks[h.Citation.ChunkID] = h.Citation
		allowedSources[h.Citation.SourceID] = true
	}
	if len(hits) == 0 {
		return qaGenerated{status: model.AiStatusNoHit, source: model.AiSourceGeneral,
			answer: "不知道：知识库中未找到与该问题相关的可引用依据。请补充知识库文档或联系专业人员确认。",
			noHit:  true, citationMode: model.CitationModeGeneral}
	}
	if s.AI.Enabled() {
		docs := make([]ai.QADocument, 0, len(hits))
		for _, h := range hits {
			docs = append(docs, ai.QADocument{SourceID: h.Citation.SourceID, Title: h.Citation.Title, Text: h.Content, KnowledgeBaseID: h.Citation.KnowledgeBaseID})
		}
		callCtx, cancel := context.WithTimeout(ctx, s.Cfg.AITimeout)
		defer cancel()
		res, err := s.AI.QA(callCtx, ai.QARequest{
			Question: question, KnowledgeBaseIDs: append([]string{}, kbCodes...), WebEnabled: false, TopK: topK, Documents: docs,
		})
		if err == nil {
			if res.Blocked || res.Status == model.AiStatusBlocked {
				return qaGenerated{status: model.AiStatusBlocked, source: model.AiSourceRules,
					answer: ai.BlockedMessage(), blocked: true, degraded: true, llmCalled: false,
					reason: "安全拦截：未调用大模型", safetyNotice: ai.SafetyNotice(question),
					citationMode: model.CitationModeGeneral, retryable: false, modelVersion: "safety-guard-v1"}
			}
			answer := stripInlineSources(strings.TrimSpace(res.Answer))
			if answer != "" {
				if _, ok := ai.CitationIDsAllowed(answer, allowedSources); !ok {
					fb := s.extractiveFallback(hits, "引用来源超出知识库范围，已返回知识库摘录")
					fb.llmCalled = res.LlmCalled
					fb.reasonCode = "CITATION_OUT_OF_SCOPE"
					return fb
				}
				cites := make([]model.Citation, 0, len(res.Citations))
				for _, c := range res.Citations {
					if hit, ok := allowedChunks[c.ChunkID]; ok {
						cites = append(cites, hit)
						continue
					}
					// 兼容：AI 服务只回 sourceId（它不认识后端生成的 chunkId）时，
					// 按 sourceId 映射回本次检索命中的 chunk，避免误判引用越界而降级。
					if c.SourceID != "" {
						for _, h := range hits {
							if h.Citation.SourceID == c.SourceID {
								cites = append(cites, h.Citation)
								break
							}
						}
					}
				}
				if len(cites) == 0 {
					// 模型给了回答但没有可用的本次命中引用：保留回答（标注为无引用），
					// 不用知识库摘录整条替换，避免出现"问答不可用"的观感。
					return qaGenerated{status: model.AiStatusOK, source: model.AiSourceModel,
						answer:       answer + "（本次回答未带可引用片段，仅供参考）",
						citationMode: model.CitationModeGeneral, llmCalled: res.LlmCalled,
						modelVersion: res.ModelVersion, safetyNotice: res.SafetyNotice}
				}
				safety := ai.CheckOutput(answer)
				// 仅"危险操作"硬拦截；绝对化措辞/越界提示改为追加安全提示，
				// 避免模型正常回答（如"保证润滑"）把整条回答降级成知识库摘录。
				onlyAbsolute := safety.OK
				if !safety.OK {
					onlyAbsolute = true
					for _, c := range safety.Categories {
						if c == "DANGEROUS_OPERATION" {
							onlyAbsolute = false
						}
					}
				}
				if !safety.OK && !onlyAbsolute {
					fb := s.extractiveFallback(hits, "AI 生成失败：内容含危险操作，已返回知识库摘录")
					fb.llmCalled = res.LlmCalled
					fb.reasonCode = "SAFETY_CHECK_FAILED"
					return fb
				}
				status := model.AiStatusOK
				degraded := false
				reason := ""
				source := model.AiSourceModel
				if res.Status == model.AiStatusDegraded || res.Degraded {
					status = model.AiStatusDegraded
					degraded = true
					source = model.AiSourceRAG
					reason = res.DegradedReason
					if reason == "" {
						reason = "AI 生成失败：模型降级，已返回知识库摘录"
					}
					if !strings.Contains(reason, "AI 生成失败") {
						reason = "AI 生成失败：" + reason
					}
				}
				notice := strings.TrimSpace(res.SafetyNotice)
				if notice == "" {
					notice = ai.SafetyNotice(question + " " + answer)
				}
				mode := model.CitationModeKB
				if res.CitationMode != "" {
					mode = res.CitationMode
				}
				return qaGenerated{answer: answer, citations: cites, citationMode: mode, status: status,
					source: source, modelVersion: res.ModelVersion, degraded: degraded, reason: reason,
					reasonCode: res.DegradedReasonCode, retryable: degraded, safetyNotice: notice,
					llmCalled: res.LlmCalled}
			}
		}
		fb := s.extractiveFallback(hits, "AI 生成失败：AI 服务暂不可用，已返回知识库摘录")
		// The backend->AI HTTP call failed before an llmCalled flag was
		// observed; never assert a request was sent without evidence.
		fb.llmCalled = false
		return fb
	}
	return s.extractiveFallback(hits, "AI 生成失败：AI 服务未配置，已返回知识库摘录")
}

func (s *Service) extractiveFallback(hits []model.KnowledgeHit, reason string) qaGenerated {
	top := hits[0]
	answer := fmt.Sprintf("根据知识库 %s《%s》：%s 参考来源：%s", top.Citation.SourceID, top.Citation.Title, top.Citation.Snippet, top.Citation.SourceID)
	return qaGenerated{
		answer: clampText(answer, 600), citations: []model.Citation{top.Citation},
		citationMode: model.CitationModeKB, status: model.AiStatusDegraded, source: model.AiSourceRAG,
		modelVersion: "rules-v1", degraded: true, reason: reason, retryable: true,
		safetyNotice: ai.SafetyNotice(answer),
	}
}

func (s *Service) AskQA(ctx context.Context, p *auth.Principal, in model.QaAskRequest, m Meta) (model.QaAnswer, *model.AppError) {
	return s.askQA(ctx, p, in, m, nil, true)
}

func (s *Service) askQA(ctx context.Context, p *auth.Principal, in model.QaAskRequest, m Meta, regenFrom *model.ID, saveUser bool) (model.QaAnswer, *model.AppError) {
	question := strings.TrimSpace(in.Question)
	if question == "" || len([]rune(question)) > 2000 {
		return model.QaAnswer{}, model.FieldError("question", "LENGTH", "question 必须为 1-2000 字符")
	}
	if in.WebEnabled {
		return model.QaAnswer{}, model.WebDisabled("联网检索未配置，webEnabled 必须为 false")
	}
	if len(in.KnowledgeBaseIDs) > 10 {
		return model.QaAnswer{}, model.FieldError("knowledgeBaseIds", "MAX_ITEMS", "最多选择 10 个知识库")
	}
	topK := in.TopK
	if topK == 0 {
		topK = 5
	}
	if topK < 1 || topK > 5 {
		return model.QaAnswer{}, model.FieldError("topK", "RANGE", "topK 必须在 1-5")
	}
	var sess model.QaSession
	var aerr *model.AppError
	if strings.TrimSpace(in.SessionID) == "" {
		now := time.Now().UTC()
		title := []rune(question)
		if len(title) > 32 {
			title = title[:32]
		}
		sess = model.QaSession{OrgID: p.OrgID, UserID: p.UserID, Title: string(title), Status: "ACTIVE", CreatedAt: now, UpdatedAt: now}
		if err := s.Store.DB.WithContext(ctx).Create(&sess).Error; err != nil {
			return model.QaAnswer{}, model.NewError(500, model.CodeInternal, "创建会话失败")
		}
	} else {
		sess, aerr = s.loadOwnedSession(ctx, p, in.SessionID)
		if aerr != nil {
			return model.QaAnswer{}, aerr
		}
	}
	now := time.Now().UTC()
	gen := qaGenerated{}
	questionSafety := ai.CheckInput(question)
	if !questionSafety.OK {
		gen = qaGenerated{status: model.AiStatusBlocked, source: model.AiSourceRules,
			answer: ai.BlockedMessage(), blocked: true, degraded: true,
			reason: "安全拦截：未调用大模型", safetyNotice: ai.SafetyNotice(question),
			citationMode: model.CitationModeGeneral, retryable: false, modelVersion: "safety-guard-v1"}
	} else {
		hits, _, raerr := s.retrieveKnowledge(ctx, question, in.KnowledgeBaseIDs, topK)
		if raerr != nil {
			return model.QaAnswer{}, raerr
		}
		gen = s.callQA(ctx, question, in.KnowledgeBaseIDs, topK, hits)
	}
	var messageID model.ID
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if saveUser {
			userMsg := model.QaMessage{SessionID: sess.ID, OrgID: p.OrgID, UserID: p.UserID, Role: model.QaRoleUser,
				Content: question, Citations: model.CitationList{},
				KnowledgeBaseIDs: model.StringList(append([]string{}, in.KnowledgeBaseIDs...)), CreatedAt: now}
			if err := tx.Create(&userMsg).Error; err != nil {
				return err
			}
		}
		assistant := model.QaMessage{
			SessionID: sess.ID, OrgID: p.OrgID, UserID: p.UserID, Role: model.QaRoleAssistant,
			Content: gen.answer, Citations: model.CitationList(gen.citations), Status: gen.status,
			Source: gen.source, ModelVersion: gen.modelVersion, Degraded: gen.degraded,
			DegradedReason: clampText(gen.reason, 255), RegeneratedFrom: regenFrom, CreatedAt: now,
		}
		if err := tx.Create(&assistant).Error; err != nil {
			return err
		}
		messageID = assistant.ID
		inc := 1
		if saveUser {
			inc = 2
		}
		if err := tx.Model(&model.QaSession{}).Where("id = ?", sess.ID).Updates(map[string]any{
			"message_count": gorm.Expr("message_count + ?", inc), "last_message_at": now, "updated_at": now,
		}).Error; err != nil {
			return err
		}
		action := "AI_ASK"
		if regenFrom != nil {
			action = "AI_REGENERATE"
		}
		return writeAudit(tx, m, action, "qa_message", assistant.ID.String(), &sess.OrgID, nil,
			map[string]any{
				"status": gen.status, "answerLength": len([]rune(gen.answer)), "questionLength": len([]rune(question)),
				"citationIds": citationIDs(gen.citations), "modelVersion": gen.modelVersion, "provider": providerOf(gen.modelVersion),
				"llmCalled": gen.llmCalled, "degraded": gen.degraded,
				"degradedReasonCode": adviceReasonCode(gen.reasonCode, gen.reason),
				"sessionId":          sess.ID.String(), "messageId": assistant.ID.String(), "retryable": gen.retryable,
				"citationMode": gen.citationMode, "webStatus": "DISABLED",
			})
	})
	if err != nil {
		return model.QaAnswer{}, model.NewError(500, model.CodeInternal, "保存问答失败")
	}
	return model.QaAnswer{
		MessageID: messageID.String(), SessionID: sess.ID.String(), Status: gen.status,
		Answer: gen.answer, Citations: gen.citations, CitationMode: gen.citationMode,
		NoHit: gen.noHit, Blocked: gen.blocked, Source: gen.source, SafetyNotice: gen.safetyNotice,
		Degraded: gen.degraded, DegradedReason: gen.reason, Retryable: gen.retryable,
		ModelVersion: gen.modelVersion, WebEnabled: false, WebStatus: "DISABLED",
		GeneratedAt: timeString(now),
	}, nil
}

func citationIDs(cites []model.Citation) []string {
	out := make([]string, 0, len(cites))
	for _, c := range cites {
		out = append(out, c.ChunkID)
	}
	return out
}

func providerOf(modelVersion string) string {
	if i := strings.Index(modelVersion, ":"); i > 0 {
		return modelVersion[:i]
	}
	return ""
}

func degradedCode(reason string) string {
	for _, code := range []string{"LLM_TIMEOUT", "LLM_UNAVAILABLE", "OUTPUT_INCOMPLETE", "CITATION_OUT_OF_SCOPE", "SAFETY_CHECK_FAILED", "LLM_NOT_CONFIGURED"} {
		if strings.Contains(reason, code) {
			return code
		}
	}
	return ""
}

// adviceReasonCode prefers the code reported by the ai service over string
// matching: the human-readable degraded reason is localized and does not
// necessarily contain the machine code.
func adviceReasonCode(explicit, reason string) string {
	if explicit != "" {
		return explicit
	}
	return degradedCode(reason)
}

func (s *Service) RegenerateQA(ctx context.Context, p *auth.Principal, rawMessageID string, m Meta) (model.QaAnswer, *model.AppError) {
	id, aerr := pathID(rawMessageID)
	if aerr != nil {
		return model.QaAnswer{}, aerr
	}
	var msg model.QaMessage
	if err := s.Store.DB.WithContext(ctx).Where("id = ? AND user_id = ? AND role = ?", id, p.UserID, model.QaRoleAssistant).First(&msg).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.QaAnswer{}, model.NotFound("消息不存在")
		}
		return model.QaAnswer{}, model.NewError(500, model.CodeInternal, "查询消息失败")
	}
	if _, aerr := s.loadOwnedSession(ctx, p, msg.SessionID.String()); aerr != nil {
		return model.QaAnswer{}, aerr
	}
	var userMsg model.QaMessage
	if err := s.Store.DB.WithContext(ctx).Where("session_id = ? AND user_id = ? AND role = ? AND id < ?", msg.SessionID, p.UserID, model.QaRoleUser, msg.ID).
		Order("id desc").First(&userMsg).Error; err != nil {
		return model.QaAnswer{}, model.NotFound("原问题不存在，无法重新生成")
	}
	kbCodes := []string(userMsg.KnowledgeBaseIDs)
	if len(kbCodes) == 0 {
		// No explicit selection on the original question: reuse the most
		// recent selection in this session instead of silently widening to
		// every visible knowledge base.
		var recent model.QaMessage
		if err := s.Store.DB.WithContext(ctx).
			Where("session_id = ? AND user_id = ? AND role = ? AND id < ? AND knowledge_base_ids_json IS NOT NULL AND knowledge_base_ids_json <> ?",
				msg.SessionID, p.UserID, model.QaRoleUser, msg.ID, "[]").
			Order("id desc").First(&recent).Error; err == nil {
			kbCodes = []string(recent.KnowledgeBaseIDs)
		}
	}
	if len(kbCodes) > 0 {
		if _, _, aerr := s.resolveKnowledgeBases(ctx, kbCodes); aerr != nil {
			return model.QaAnswer{}, aerr
		}
	}
	in := model.QaAskRequest{SessionID: msg.SessionID.String(), Question: userMsg.Content, KnowledgeBaseIDs: kbCodes, WebEnabled: false}
	return s.askQA(ctx, p, in, m, &msg.ID, false)
}

// PurgeExpiredQaMessages hard-deletes messages from sessions soft-deleted
// more than 180 days ago. It walks qa_messages.id in ascending cursor order,
// at most 5000 rows per transaction, so a large backlog never becomes one
// long DELETE and no table is loaded into memory.
func (s *Service) PurgeExpiredQaMessages(ctx context.Context, now time.Time) (int64, error) {
	cutoff := now.UTC().AddDate(0, 0, -model.SoftDeleteRetentionDays)
	var total int64
	cursor := model.ID(0)
	for {
		var ids []model.ID
		if err := s.Store.DB.WithContext(ctx).
			Table("qa_messages AS m").
			Joins("JOIN qa_sessions AS s ON s.id = m.session_id").
			Where("s.deleted_at IS NOT NULL AND s.deleted_at < ? AND m.id > ?", cutoff, cursor).
			Order("m.id asc").Limit(5000).Pluck("m.id", &ids).Error; err != nil {
			return total, err
		}
		if len(ids) == 0 {
			return total, nil
		}
		cursor = ids[len(ids)-1]
		var deleted int64
		err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
			res := tx.Where("id IN ?", ids).Delete(&model.QaMessage{})
			if res.Error != nil {
				return res.Error
			}
			deleted = res.RowsAffected
			return nil
		})
		if err != nil {
			return total, err
		}
		total += deleted
		if len(ids) < 5000 {
			return total, nil
		}
	}
}

// stripInlineSources 去掉回答正文末尾的“参考来源：KB-xxx”。
// 引用已由 citations 单独渲染，正文重复既冗余，也容易被误读成“还在查知识库”。
func stripInlineSources(answer string) string {
	idx := strings.LastIndex(answer, "参考来源")
	if idx < 0 || !strings.Contains(answer[idx:], "KB-") {
		return answer
	}
	return strings.TrimSpace(answer[:idx])
}
