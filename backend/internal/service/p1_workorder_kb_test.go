package service

import (
	"context"
	"testing"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// TestP1WorkOrderStartRequiresHandling covers N-15/R5-3: START must reject a
// linked fault that is not yet HANDLING (409 INVALID_TRANSITION) and leave the
// work order/fault untouched. Once the fault is HANDLING the full
// ASSIGN→START→COMPLETE→CLOSE path must close it and write FAULT_CLOSE.
func TestP1WorkOrderStartRequiresHandling(t *testing.T) {
	svc, p := newReferenceTestService(t)
	ctx := context.Background()
	eq, _, _, _ := seedEquipParamSensorPoint(t, svc, p, "N15")

	fault, aerr := svc.CreateFault(ctx, p, model.FaultCreateRequest{
		EquipmentID: eq.ID.String(), FaultCode: "N15-FAULT", FaultName: "N15 故障",
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("create fault: %v", aerr)
	}
	if fault.Status != model.FaultStatusRecorded {
		t.Fatalf("new manual fault status=%s", fault.Status)
	}
	wo, aerr := svc.CreateWorkOrder(ctx, p, model.WorkOrderCreateRequest{
		FaultID: fault.ID.String(), Title: "N15 工单", Priority: model.PriorityHigh,
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("create workorder: %v", aerr)
	}
	wo, aerr = svc.TransitionWorkOrder(ctx, p, wo.ID.String(), model.WorkOrderTransitionRequest{
		Action: model.WorkOrderActionAssign, Version: wo.Version, AssigneeID: p.UserID.String(),
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("assign: %v", aerr)
	}

	// Linked fault is still RECORDED: START must be 409 and change nothing.
	_, aerr = svc.TransitionWorkOrder(ctx, p, wo.ID.String(), model.WorkOrderTransitionRequest{
		Action: model.WorkOrderActionStart, Version: wo.Version,
	}, testMeta(p))
	if aerr == nil {
		t.Fatal("START with RECORDED linked fault was accepted")
	}
	if aerr.Status != 409 || aerr.Code != model.CodeInvalidTransition {
		t.Fatalf("want 409 INVALID_TRANSITION, got %d %s", aerr.Status, aerr.Code)
	}
	curFault, aerr := svc.GetFault(ctx, p, fault.ID.String())
	if aerr != nil {
		t.Fatalf("get fault: %v", aerr)
	}
	curWO, aerr := svc.GetWorkOrder(ctx, p, wo.ID.String())
	if aerr != nil {
		t.Fatalf("get workorder: %v", aerr)
	}
	if curFault.Status != model.FaultStatusRecorded || curWO.Status != model.WorkOrderStatusAssigned {
		t.Fatalf("side effect after rejected START: fault=%s workorder=%s", curFault.Status, curWO.Status)
	}
	var closeAudits int64
	if err := svc.Store.DB.Model(&model.AuditLog{}).
		Where("action = ? AND target_id = ?", "FAULT_CLOSE", fault.ID.String()).Count(&closeAudits).Error; err != nil {
		t.Fatal(err)
	}
	if closeAudits != 0 {
		t.Fatalf("rejected START wrote FAULT_CLOSE audit: %d", closeAudits)
	}

	// RECORDED→CONFIRMED→HANDLING, then the work order may run to CLOSED.
	fault, aerr = svc.UpdateFault(ctx, p, fault.ID.String(), model.FaultUpdateRequest{
		Status: model.FaultStatusConfirmed, Version: fault.Version,
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("confirm fault: %v", aerr)
	}
	fault, aerr = svc.UpdateFault(ctx, p, fault.ID.String(), model.FaultUpdateRequest{
		Status: model.FaultStatusHandling, Version: fault.Version,
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("handling fault: %v", aerr)
	}

	for _, action := range []string{model.WorkOrderActionStart, model.WorkOrderActionComplete, model.WorkOrderActionClose} {
		cur, aerr := svc.GetWorkOrder(ctx, p, wo.ID.String())
		if aerr != nil {
			t.Fatalf("get workorder before %s: %v", action, aerr)
		}
		cur, aerr = svc.TransitionWorkOrder(ctx, p, wo.ID.String(), model.WorkOrderTransitionRequest{
			Action: action, Version: cur.Version, CloseNote: "N15 处理完成",
		}, testMeta(p))
		if aerr != nil {
			t.Fatalf("%s: %v", action, aerr)
		}
		if action == model.WorkOrderActionClose && cur.Status != model.WorkOrderStatusClosed {
			t.Fatalf("workorder close status=%s", cur.Status)
		}
	}

	closed, aerr := svc.GetFault(ctx, p, fault.ID.String())
	if aerr != nil {
		t.Fatalf("get closed fault: %v", aerr)
	}
	if closed.Status != model.FaultStatusClosed || closed.ClosedAt == nil {
		t.Fatalf("fault not cascade-closed: %+v", closed)
	}
	if err := svc.Store.DB.Model(&model.AuditLog{}).
		Where("action = ? AND target_id = ?", "FAULT_CLOSE", fault.ID.String()).Count(&closeAudits).Error; err != nil {
		t.Fatal(err)
	}
	if closeAudits != 1 {
		t.Fatalf("expected exactly one FAULT_CLOSE audit from workorder close, got %d", closeAudits)
	}
	var archive int64
	if err := svc.Store.DB.Model(&model.EquipmentEvent{}).
		Where("ref_type = ? AND ref_id = ?", "FAULT", fault.ID.String()+":CLOSE").Count(&archive).Error; err != nil {
		t.Fatal(err)
	}
	if archive != 1 {
		t.Fatalf("expected one FAULT close archive event, got %d", archive)
	}
}

// TestP1WorkOrderStartRejectsNonHandlingHazard is the N-15 hazard branch.
func TestP1WorkOrderStartRejectsNonHandlingHazard(t *testing.T) {
	svc, p := newReferenceTestService(t)
	ctx := context.Background()
	eq, _, _, _ := seedEquipParamSensorPoint(t, svc, p, "N15H")
	h, aerr := svc.CreateHazard(ctx, p, model.HazardCreateRequest{
		EquipmentID: eq.ID.String(), Title: "N15H 隐患", Severity: model.SeverityMedium,
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("create hazard: %v", aerr)
	}
	wo, aerr := svc.CreateWorkOrder(ctx, p, model.WorkOrderCreateRequest{
		HazardID: h.ID.String(), Title: "N15H 工单",
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("create workorder: %v", aerr)
	}
	wo, aerr = svc.TransitionWorkOrder(ctx, p, wo.ID.String(), model.WorkOrderTransitionRequest{
		Action: model.WorkOrderActionAssign, Version: wo.Version, AssigneeID: p.UserID.String(),
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("assign: %v", aerr)
	}
	_, aerr = svc.TransitionWorkOrder(ctx, p, wo.ID.String(), model.WorkOrderTransitionRequest{
		Action: model.WorkOrderActionStart, Version: wo.Version,
	}, testMeta(p))
	if aerr == nil || aerr.Status != 409 || aerr.Code != model.CodeInvalidTransition {
		t.Fatalf("START with OPEN hazard: want 409 INVALID_TRANSITION, got %v", aerr)
	}
	cur, aerr := svc.GetHazard(ctx, p, h.ID.String())
	if aerr != nil {
		t.Fatalf("get hazard: %v", aerr)
	}
	if cur.Status != model.HazardStatusOpen {
		t.Fatalf("hazard changed after rejected START: %s", cur.Status)
	}
}

// TestP1KnowledgeDeleteUpdateNoResurrect covers N-16/R5-4: once a KB or a
// document is soft deleted, a subsequent versioned update must be 404 and must
// not clear deleted_at (the update path takes FOR UPDATE on MySQL and filters
// deleted_at IS NULL).
func TestP1KnowledgeDeleteUpdateNoResurrect(t *testing.T) {
	svc, p := newReferenceTestService(t)
	ctx := context.Background()

	kb, aerr := svc.CreateKnowledgeBase(ctx, p, model.KnowledgeBaseCreateRequest{
		Code: "N16-KB", Name: "N16 知识库",
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("create kb: %v", aerr)
	}
	doc, aerr := svc.CreateKnowledgeDocument(ctx, p, kb.ID.String(), model.KnowledgeDocumentCreateRequest{
		SourceID: "KB-N16-001", Title: "N16 文档", Content: "N16 轴承温度高处理：先停机检查。",
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("create doc: %v", aerr)
	}

	if aerr := svc.DeleteKnowledgeDocument(ctx, p, kb.ID.String(), doc.ID, testMeta(p)); aerr != nil {
		t.Fatalf("delete doc: %v", aerr)
	}
	name := "复活"
	_, aerr = svc.UpdateKnowledgeDocument(ctx, p, kb.ID.String(), doc.ID, model.KnowledgeDocumentUpdateRequest{
		Title: &name, Version: doc.Version,
	}, testMeta(p))
	if aerr == nil || aerr.Status != 404 {
		t.Fatalf("update deleted doc: want 404, got %v", aerr)
	}
	var docRow model.KnowledgeDocument
	if err := svc.Store.DB.Unscoped().Where("id = ?", doc.ID).First(&docRow).Error; err != nil {
		t.Fatal(err)
	}
	if docRow.DeletedAt == nil || docRow.Title == name {
		t.Fatalf("deleted document resurrected: deletedAt=%v title=%q", docRow.DeletedAt, docRow.Title)
	}

	if aerr := svc.DeleteKnowledgeBase(ctx, p, kb.ID.String(), testMeta(p)); aerr != nil {
		t.Fatalf("delete kb: %v", aerr)
	}
	_, aerr = svc.UpdateKnowledgeBase(ctx, p, kb.ID.String(), model.KnowledgeBaseUpdateRequest{
		Name: &name, Version: kb.Version,
	}, testMeta(p))
	if aerr == nil || aerr.Status != 404 {
		t.Fatalf("update deleted kb: want 404, got %v", aerr)
	}
	var kbRow model.KnowledgeBase
	if err := svc.Store.DB.Unscoped().Where("id = ?", kb.ID).First(&kbRow).Error; err != nil {
		t.Fatal(err)
	}
	if kbRow.DeletedAt == nil || kbRow.Name == name {
		t.Fatalf("deleted KB resurrected: deletedAt=%v name=%q", kbRow.DeletedAt, kbRow.Name)
	}
}
