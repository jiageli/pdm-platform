package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type WorkOrderFilter struct {
	EquipmentID string
	Status      string
	AssigneeID  string
	From        string
	To          string
	Page        int
	Size        int
}

func (s *Service) ListWorkOrders(ctx context.Context, p *auth.Principal, f WorkOrderFilter) (model.Page[model.WorkOrder], *model.AppError) {
	page, size, aerr := pagination(f.Page, f.Size)
	if aerr != nil {
		return model.Page[model.WorkOrder]{}, aerr
	}
	if f.Status != "" && !validEnum(f.Status, []string{model.WorkOrderStatusPending, model.WorkOrderStatusAssigned, model.WorkOrderStatusInProgress, model.WorkOrderStatusDone, model.WorkOrderStatusClosed, model.WorkOrderStatusCancelled}) {
		return model.Page[model.WorkOrder]{}, model.FieldError("status", "ENUM", "工单状态不合法")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Page[model.WorkOrder]{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	q := s.applyEquipmentScope(s.Store.DB.WithContext(ctx).Model(&model.WorkOrder{}), sc, "org_id")
	if f.EquipmentID != "" {
		eq, aerr := s.loadEquipmentInScope(ctx, p, f.EquipmentID)
		if aerr != nil {
			return model.Page[model.WorkOrder]{}, aerr
		}
		q = q.Where("equipment_id = ?", eq.ID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.AssigneeID != "" {
		id, aerr := pathID(f.AssigneeID)
		if aerr != nil {
			return model.Page[model.WorkOrder]{}, aerr
		}
		q = q.Where("assignee_id = ?", id)
	}
	from, aerr := parseOptionalTime(f.From, "from")
	if aerr != nil {
		return model.Page[model.WorkOrder]{}, aerr
	}
	to, aerr := parseOptionalTime(f.To, "to")
	if aerr != nil {
		return model.Page[model.WorkOrder]{}, aerr
	}
	if from != nil {
		q = q.Where("created_at >= ?", *from)
	}
	if to != nil {
		q = q.Where("created_at <= ?", *to)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.WorkOrder]{}, model.NewError(500, model.CodeInternal, "查询工单失败")
	}
	var items []model.WorkOrder
	if err := q.Order("created_at desc, id desc").Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return model.Page[model.WorkOrder]{}, model.NewError(500, model.CodeInternal, "查询工单失败")
	}
	if items == nil {
		items = []model.WorkOrder{}
	}
	s.fillAssigneeNames(ctx, items)
	return model.Page[model.WorkOrder]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) fillAssigneeNames(ctx context.Context, items []model.WorkOrder) {
	ids := make([]model.ID, 0, len(items))
	for _, it := range items {
		if it.AssigneeID != nil {
			ids = append(ids, *it.AssigneeID)
		}
	}
	if len(ids) == 0 {
		return
	}
	var users []model.User
	if err := s.Store.DB.WithContext(ctx).Select("id, display_name").Where("id IN ?", ids).Find(&users).Error; err != nil {
		return
	}
	names := make(map[model.ID]string, len(users))
	for _, u := range users {
		names[u.ID] = u.DisplayName
	}
	for i := range items {
		if items[i].AssigneeID != nil {
			items[i].AssigneeName = names[*items[i].AssigneeID]
		}
	}
}

func (s *Service) GetWorkOrder(ctx context.Context, p *auth.Principal, rawID string) (model.WorkOrder, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.WorkOrder{}, aerr
	}
	var row model.WorkOrder
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.WorkOrder{}, model.NotFound("工单不存在")
		}
		return model.WorkOrder{}, model.NewError(500, model.CodeInternal, "查询工单失败")
	}
	if _, aerr := s.loadEquipmentInScope(ctx, p, row.EquipmentID.String()); aerr != nil {
		return model.WorkOrder{}, aerr
	}
	items := []model.WorkOrder{row}
	s.fillAssigneeNames(ctx, items)
	return items[0], nil
}

func (s *Service) scopedAssignee(ctx context.Context, p *auth.Principal, raw string) (*model.ID, *model.AppError) {
	if strings.TrimSpace(raw) == "" {
		return nil, model.FieldError("assigneeId", "REQUIRED", "assigneeId 不能为空")
	}
	id, aerr := pathID(raw)
	if aerr != nil {
		return nil, model.FieldError("assigneeId", "INVALID", "assigneeId 不合法")
	}
	var u model.User
	if err := s.Store.DB.WithContext(ctx).Where("id = ? AND status = ?", id, "ACTIVE").First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.FieldError("assigneeId", "NOT_FOUND", "处理人不存在")
		}
		return nil, model.NewError(500, model.CodeInternal, "查询处理人失败")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return nil, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	if !sc.Contains(u.OrgID) {
		return nil, model.Forbidden("处理人不在可分配的数据范围内")
	}
	return &u.ID, nil
}

func (s *Service) CreateWorkOrder(ctx context.Context, p *auth.Principal, in model.WorkOrderCreateRequest, m Meta) (model.WorkOrder, *model.AppError) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return model.WorkOrder{}, model.FieldError("title", "REQUIRED", "title 不能为空")
	}
	if len([]rune(title)) > 128 || len([]rune(in.Description)) > 2048 {
		return model.WorkOrder{}, model.FieldError("title", "MAX_LENGTH", "title/description 超出长度限制")
	}
	if in.FaultID != "" && in.HazardID != "" {
		return model.WorkOrder{}, model.FieldError("faultId", "CONFLICT", "faultId 与 hazardId 只能提供一个")
	}
	var eq model.Equipment
	var fault *model.FaultEvent
	var hazard *model.Hazard
	if in.FaultID != "" {
		f, aerr := s.GetFault(ctx, p, in.FaultID)
		if aerr != nil {
			return model.WorkOrder{}, aerr
		}
		fault = &f
		eq, aerr = s.loadEquipmentInScope(ctx, p, f.EquipmentID.String())
		if aerr != nil {
			return model.WorkOrder{}, aerr
		}
	}
	if in.HazardID != "" {
		h, aerr := s.GetHazard(ctx, p, in.HazardID)
		if aerr != nil {
			return model.WorkOrder{}, aerr
		}
		hazard = &h
		eq, aerr = s.loadEquipmentInScope(ctx, p, h.EquipmentID.String())
		if aerr != nil {
			return model.WorkOrder{}, aerr
		}
	}
	if fault == nil && hazard == nil {
		if strings.TrimSpace(in.EquipmentID) == "" {
			return model.WorkOrder{}, model.FieldError("equipmentId", "REQUIRED", "equipmentId 不能为空")
		}
		var aerr *model.AppError
		eq, aerr = s.loadEquipmentInScope(ctx, p, in.EquipmentID)
		if aerr != nil {
			return model.WorkOrder{}, aerr
		}
	}
	if in.EquipmentID != "" && eq.ID != 0 && in.EquipmentID != eq.ID.String() {
		return model.WorkOrder{}, model.FieldError("equipmentId", "MISMATCH", "equipmentId 与关联单据不一致")
	}
	typ := in.Type
	if typ == "" {
		typ = model.WorkOrderTypeRepair
	}
	if !validEnum(typ, []string{model.WorkOrderTypeRepair, model.WorkOrderTypeInspection, model.WorkOrderTypePreventive}) {
		return model.WorkOrder{}, model.FieldError("type", "ENUM", "type 不合法")
	}
	priority := in.Priority
	if priority == "" {
		priority = model.PriorityNormal
	}
	if !validEnum(priority, []string{model.PriorityUrgent, model.PriorityHigh, model.PriorityNormal, model.PriorityLow}) {
		return model.WorkOrder{}, model.FieldError("priority", "ENUM", "priority 不合法")
	}
	due, aerr := parseOptionalTime(in.DueAt, "dueAt")
	if aerr != nil {
		return model.WorkOrder{}, aerr
	}
	var assignee *model.ID
	if strings.TrimSpace(in.AssigneeID) != "" {
		assignee, aerr = s.scopedAssignee(ctx, p, in.AssigneeID)
		if aerr != nil {
			return model.WorkOrder{}, aerr
		}
	}
	now := time.Now().UTC()
	out := model.WorkOrder{
		OrderNo: nextBusinessNo("W"), OrgID: eq.OrgID, EquipmentID: eq.ID,
		Type: typ, Priority: priority, Title: title, Description: in.Description,
		AssigneeID: assignee, DueAt: due, Version: 1, CreatedBy: p.UserID, CreatedAt: now, UpdatedAt: now,
	}
	if fault != nil {
		out.FaultID = &fault.ID
		out.Status = model.WorkOrderStatusPending
	}
	if hazard != nil {
		out.HazardID = &hazard.ID
		out.Status = model.WorkOrderStatusPending
	}
	if out.Status == "" {
		out.Status = model.WorkOrderStatusPending
	}
	if assignee != nil {
		out.Status = model.WorkOrderStatusAssigned
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Create(&out).Error; err != nil {
			return err
		}
		action := "CREATE"
		if assignee != nil {
			action = model.WorkOrderActionAssign
		}
		if err := tx.Create(&model.WorkOrderEvent{WorkOrderID: out.ID, Action: action, FromStatus: "", ToStatus: out.Status, ActorID: p.UserID, Note: out.Title, CreatedAt: now}).Error; err != nil {
			return err
		}
		if err := s.writeEquipmentEvent(tx, eq, model.ArchiveWorkOrder, "WORKORDER", out.ID.String(), "工单创建："+out.Title, out.OrderNo, now); err != nil {
			return err
		}
		return writeAudit(tx, m, "WORKORDER_CREATE", "workorder", out.ID.String(), &eq.OrgID,
			nil, map[string]any{"orderNo": out.OrderNo, "status": out.Status, "priority": out.Priority, "assigneeId": strPtrOrNil(out.AssigneeID)})
	})
	if err != nil {
		return model.WorkOrder{}, model.NewError(500, model.CodeInternal, "创建工单失败")
	}
	return out, nil
}

func (s *Service) UpdateWorkOrder(ctx context.Context, p *auth.Principal, rawID string, in model.WorkOrderUpdateRequest, m Meta) (model.WorkOrder, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.WorkOrder{}, aerr
	}
	if in.Version < 1 {
		return model.WorkOrder{}, model.FieldError("version", "REQUIRED", "version 必须提供")
	}
	if in.Priority != "" && !validEnum(in.Priority, []string{model.PriorityUrgent, model.PriorityHigh, model.PriorityNormal, model.PriorityLow}) {
		return model.WorkOrder{}, model.FieldError("priority", "ENUM", "priority 不合法")
	}
	due, aerr := parseOptionalTime(derefString(in.DueAt), "dueAt")
	if aerr != nil {
		return model.WorkOrder{}, aerr
	}
	var assignee *model.ID
	if in.AssigneeID != nil {
		assignee, aerr = s.scopedAssignee(ctx, p, *in.AssigneeID)
		if aerr != nil {
			return model.WorkOrder{}, aerr
		}
	}
	sc, serr := s.scopeFor(ctx, p)
	if serr != nil {
		return model.WorkOrder{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cur model.WorkOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&cur).Error; err != nil {
			return err
		}
		// Validate scope under the row lock before any update/audit write.
		if !sc.Contains(cur.OrgID) {
			return model.Forbidden("无权访问该组织的数据")
		}
		if cur.Status == model.WorkOrderStatusClosed || cur.Status == model.WorkOrderStatusCancelled {
			return model.InvalidTransition("终态工单不可修改")
		}
		if cur.Version != in.Version {
			return model.VersionConflict(cur.Version, in.Version)
		}
		next := cur
		if in.Title != nil {
			if strings.TrimSpace(*in.Title) == "" || len([]rune(*in.Title)) > 128 {
				return model.FieldError("title", "LENGTH", "title 必须为 1-128 字符")
			}
			next.Title = *in.Title
		}
		if in.Description != nil {
			next.Description = *in.Description
		}
		if in.Priority != "" {
			next.Priority = in.Priority
		}
		if in.DueAt != nil {
			next.DueAt = due
		}
		if in.AssigneeID != nil {
			next.AssigneeID = assignee
			if next.Status == model.WorkOrderStatusPending {
				next.Status = model.WorkOrderStatusAssigned
			}
		}
		next.Version++
		next.UpdatedAt = time.Now().UTC()
		if err := tx.Save(&next).Error; err != nil {
			return err
		}
		return writeAudit(tx, m, "WORKORDER_UPDATE", "workorder", cur.ID.String(), &cur.OrgID,
			map[string]any{"status": cur.Status, "priority": cur.Priority, "version": cur.Version},
			map[string]any{"status": next.Status, "priority": next.Priority, "version": next.Version})
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.WorkOrder{}, model.NotFound("工单不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.WorkOrder{}, ae
		}
		return model.WorkOrder{}, model.NewError(500, model.CodeInternal, "更新工单失败")
	}
	// re-read under scope
	return s.GetWorkOrder(ctx, p, id.String())
}

func (s *Service) TransitionWorkOrder(ctx context.Context, p *auth.Principal, rawID string, in model.WorkOrderTransitionRequest, m Meta) (model.WorkOrder, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.WorkOrder{}, aerr
	}
	if in.Version < 1 {
		return model.WorkOrder{}, model.FieldError("version", "REQUIRED", "version 必须提供")
	}
	if !validEnum(in.Action, []string{model.WorkOrderActionAssign, model.WorkOrderActionStart, model.WorkOrderActionComplete, model.WorkOrderActionClose, model.WorkOrderActionCancel}) {
		return model.WorkOrder{}, model.FieldError("action", "ENUM", "action 不合法")
	}
	// ASSIGN is a dispatch (write) operation. workorder:handle alone must not
	// let a MAINTAINER self-assign an arbitrary work order and then process it.
	if in.Action == model.WorkOrderActionAssign && !p.Has(auth.PermWorkOrderWrite) {
		return model.WorkOrder{}, model.Forbidden("派工需要 workorder:write")
	}
	var assignee *model.ID
	if in.Action == model.WorkOrderActionAssign {
		assignee, aerr = s.scopedAssignee(ctx, p, in.AssigneeID)
		if aerr != nil {
			return model.WorkOrder{}, aerr
		}
	}
	sc, serr := s.scopeFor(ctx, p)
	if serr != nil {
		return model.WorkOrder{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var out model.WorkOrder
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cur model.WorkOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&cur).Error; err != nil {
			return err
		}
		// Scope check under the lock, before status/assignee writes and before
		// any cascaded fault/hazard/health/archive/audit mutation.
		if !sc.Contains(cur.OrgID) {
			return model.Forbidden("无权访问该组织的数据")
		}
		if cur.Version != in.Version {
			return model.VersionConflict(cur.Version, in.Version)
		}
		var eq model.Equipment
		if err := tx.Where("id = ? AND deleted_at IS NULL", cur.EquipmentID).First(&eq).Error; err != nil {
			return err
		}
		if !sc.Contains(eq.OrgID) {
			return model.Forbidden("无权访问该组织的数据")
		}
		now := time.Now().UTC()
		next := cur
		from := cur.Status
		switch in.Action {
		case model.WorkOrderActionAssign:
			if !p.Has(auth.PermWorkOrderWrite) {
				return model.Forbidden("派工需要 workorder:write")
			}
			if !validEnum(cur.Status, []string{model.WorkOrderStatusPending, model.WorkOrderStatusAssigned}) {
				return model.InvalidTransition("只有待派工/已派工工单可以派工")
			}
			next.Status = model.WorkOrderStatusAssigned
			next.AssigneeID = assignee
		case model.WorkOrderActionStart:
			if cur.Status != model.WorkOrderStatusAssigned {
				return model.InvalidTransition("只有 ASSIGNED 工单可以开始")
			}
			if !s.canHandle(p, cur) {
				return model.Forbidden("只能处理派给本人的工单")
			}
			next.Status = model.WorkOrderStatusInProgress
			next.StartedAt = &now
		case model.WorkOrderActionComplete:
			if cur.Status != model.WorkOrderStatusInProgress {
				return model.InvalidTransition("只有 IN_PROGRESS 工单可以完成")
			}
			if !s.canHandle(p, cur) {
				return model.Forbidden("只能处理派给本人的工单")
			}
			next.Status = model.WorkOrderStatusDone
			next.DoneAt = &now
		case model.WorkOrderActionClose:
			if cur.Status != model.WorkOrderStatusDone {
				return model.InvalidTransition("只有 DONE 工单可以关闭")
			}
			if !s.canHandle(p, cur) {
				return model.Forbidden("只能处理派给本人的工单")
			}
			next.Status = model.WorkOrderStatusClosed
			next.ClosedAt = &now
			next.CloseNote = in.CloseNote
			if strings.TrimSpace(next.CloseNote) == "" {
				next.CloseNote = "工单关闭"
			}
		case model.WorkOrderActionCancel:
			if cur.Status == model.WorkOrderStatusClosed || cur.Status == model.WorkOrderStatusCancelled {
				return model.InvalidTransition("终态工单不可取消")
			}
			if !p.Has(auth.PermWorkOrderWrite) {
				return model.Forbidden("取消工单需要 workorder:write")
			}
			next.Status = model.WorkOrderStatusCancelled
			next.ClosedAt = &now
		}
		// Pre-lock linked fault/hazard and verify they belong to the same org and
		// equipment before mutating anything. This guarantees a cross-org link
		// cannot cascade a close/health change/archive row. START and CLOSE both
		// need the linked objects so the work order cannot skip HANDLING (N-15).
		var linkedFault *model.FaultEvent
		var linkedHazard *model.Hazard
		if in.Action == model.WorkOrderActionStart || in.Action == model.WorkOrderActionClose {
			if next.FaultID != nil {
				var f model.FaultEvent
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", *next.FaultID).First(&f).Error; err != nil {
					return err
				}
				if f.OrgID != eq.OrgID || f.EquipmentID != eq.ID {
					return model.Forbidden("关联故障与工单不属于同一组织/设备")
				}
				if f.Status != model.FaultStatusHandling && f.Status != model.FaultStatusClosed {
					return model.InvalidTransition("关联故障必须先进入 HANDLING 才能开始/关闭工单")
				}
				linkedFault = &f
			}
			if next.HazardID != nil {
				var h model.Hazard
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", *next.HazardID).First(&h).Error; err != nil {
					return err
				}
				if h.OrgID != eq.OrgID || h.EquipmentID != eq.ID {
					return model.Forbidden("关联隐患与工单不属于同一组织/设备")
				}
				if h.Status != model.HazardStatusHandling && h.Status != model.HazardStatusClosed {
					return model.InvalidTransition("关联隐患必须先进入 HANDLING 才能开始/关闭工单")
				}
				linkedHazard = &h
			}
		}
		next.Version++
		next.UpdatedAt = now
		if err := tx.Save(&next).Error; err != nil {
			return err
		}
		if err := tx.Create(&model.WorkOrderEvent{WorkOrderID: next.ID, Action: in.Action, FromStatus: from, ToStatus: next.Status, ActorID: p.UserID, Note: in.Note, CreatedAt: now}).Error; err != nil {
			return err
		}
		if in.Action == model.WorkOrderActionClose {
			if linkedFault != nil && linkedFault.Status != model.FaultStatusClosed {
				f := linkedFault
				fromStatus, fromVersion := f.Status, f.Version
				f.Status = model.FaultStatusClosed
				f.ClosedAt = &now
				f.Version++
				f.UpdatedAt = now
				if err := tx.Save(f).Error; err != nil {
					return err
				}
				if _, err := s.applyHealthDelta(tx, eq, 30, "FAULT_RESTORE", f.ID.String(), "FAULT:"+f.ID.String()+":RESTORE", "故障关闭回补", now); err != nil {
					return err
				}
				if err := s.writeEquipmentEvent(tx, eq, model.ArchiveFault, "FAULT", f.ID.String()+":CLOSE", "故障关闭："+f.FaultName, next.CloseNote, now); err != nil {
					return err
				}
				if err := writeAudit(tx, m, "FAULT_CLOSE", "fault", f.ID.String(), &f.OrgID,
					map[string]any{"status": fromStatus, "version": fromVersion},
					map[string]any{"status": model.FaultStatusClosed, "version": f.Version, "closeNoteLength": len([]rune(next.CloseNote)), "via": "WORKORDER"}); err != nil {
					return err
				}
			}
			if linkedHazard != nil && linkedHazard.Status != model.HazardStatusClosed {
				h := linkedHazard
				fromStatus, fromVersion := h.Status, h.Version
				h.Status = model.HazardStatusClosed
				h.ClosedAt = &now
				h.CloseNote = next.CloseNote
				h.Version++
				h.UpdatedAt = now
				if err := tx.Save(h).Error; err != nil {
					return err
				}
				if _, err := s.applyHealthDelta(tx, eq, 15, "HIDDEN_RESTORE", h.ID.String(), "HAZARD:"+h.ID.String()+":RESTORE", "隐患关闭回补", now); err != nil {
					return err
				}
				if err := s.writeEquipmentEvent(tx, eq, model.ArchiveHazard, "HAZARD", h.ID.String()+":CLOSE", "隐患关闭："+h.Title, next.CloseNote, now); err != nil {
					return err
				}
				if err := writeAudit(tx, m, "HAZARD_CLOSE", "hazard", h.ID.String(), &h.OrgID,
					map[string]any{"status": fromStatus, "version": fromVersion},
					map[string]any{"status": model.HazardStatusClosed, "version": h.Version, "closeNoteLength": len([]rune(next.CloseNote)), "via": "WORKORDER"}); err != nil {
					return err
				}
			}
			if err := s.writeEquipmentEvent(tx, eq, model.ArchiveWorkOrder, "WORKORDER", next.ID.String()+":CLOSE", "工单关闭："+next.Title, next.CloseNote, now); err != nil {
				return err
			}
		}
		if err := writeAudit(tx, m, "WORKORDER_TRANSITION", "workorder", cur.ID.String(), &cur.OrgID,
			map[string]any{"status": from, "version": cur.Version},
			map[string]any{"status": next.Status, "action": in.Action, "version": next.Version, "assigneeId": strPtrOrNil(next.AssigneeID)}); err != nil {
			return err
		}
		out = next
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.WorkOrder{}, model.NotFound("工单不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.WorkOrder{}, ae
		}
		return model.WorkOrder{}, model.NewError(500, model.CodeInternal, "工单状态迁移失败")
	}
	items := []model.WorkOrder{out}
	s.fillAssigneeNames(ctx, items)
	return items[0], nil
}

func (s *Service) canHandle(p *auth.Principal, wo model.WorkOrder) bool {
	if p.Has(auth.PermWorkOrderWrite) {
		return true
	}
	if !p.Has(auth.PermWorkOrderHandle) {
		return false
	}
	return wo.AssigneeID != nil && *wo.AssigneeID == p.UserID
}
