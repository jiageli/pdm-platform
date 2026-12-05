package api

import (
	"net/http"
	"regexp"
	"strconv"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/service"
)

func (a *API) listFaults(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListFaults(r.Context(), p, service.FaultFilter{
		EquipmentID: r.URL.Query().Get("equipmentId"), Status: r.URL.Query().Get("status"),
		Source: r.URL.Query().Get("source"), ConfidenceLabel: r.URL.Query().Get("confidenceLabel"),
		From: r.URL.Query().Get("from"), To: r.URL.Query().Get("to"), Page: page, Size: size,
	})
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getFault(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetFault(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createFault(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.FaultCreateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateFault(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) updateFault(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.FaultUpdateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.UpdateFault(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) closeFault(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.FaultCloseRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CloseFault(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) alarmToFault(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.AlarmToFaultRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateFaultFromAlarm(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) listHazards(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListHazards(r.Context(), p, service.HazardFilter{
		EquipmentID: r.URL.Query().Get("equipmentId"), Status: r.URL.Query().Get("status"),
		From: r.URL.Query().Get("from"), To: r.URL.Query().Get("to"), Page: page, Size: size,
	})
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getHazard(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetHazard(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createHazard(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.HazardCreateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateHazard(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) updateHazard(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.HazardUpdateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.UpdateHazard(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) closeHazard(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.HazardCloseRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CloseHazard(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) listWorkOrders(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListWorkOrders(r.Context(), p, service.WorkOrderFilter{
		EquipmentID: r.URL.Query().Get("equipmentId"), Status: r.URL.Query().Get("status"),
		AssigneeID: r.URL.Query().Get("assigneeId"), From: r.URL.Query().Get("from"),
		To: r.URL.Query().Get("to"), Page: page, Size: size,
	})
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getWorkOrder(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetWorkOrder(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createWorkOrder(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.WorkOrderCreateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateWorkOrder(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) updateWorkOrder(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.WorkOrderUpdateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.UpdateWorkOrder(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) transitionWorkOrder(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.WorkOrderTransitionRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.TransitionWorkOrder(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) healthSnapshot(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.HealthSnapshot(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) healthHistory(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.HealthHistory(r.Context(), p, r.PathValue("id"), page, size)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) healthReport(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	days := 30
	if v := r.URL.Query().Get("windowDays"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			writeError(w, r, badQuery("windowDays", "windowDays 必须为整数"))
			return
		}
		days = n
	}
	res, aerr := a.svc.HealthReport(r.Context(), p, r.PathValue("id"), days)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) equipmentArchive(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.Archive(r.Context(), p, r.PathValue("id"),
		r.URL.Query().Get("eventTypes"), r.URL.Query().Get("from"), r.URL.Query().Get("to"), page, size)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) diagnose(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.DiagnosisRequest
	if aerr := decodeJSON(w, r, &in, 2<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.Diagnose(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getDiagnosis(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetDiagnosis(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) listAdvices(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListAdvices(r.Context(), p, service.AdviceFilter{
		EquipmentID: r.URL.Query().Get("equipmentId"), AlarmID: r.URL.Query().Get("alarmId"),
		FaultID: r.URL.Query().Get("faultId"), DiagnosisID: r.URL.Query().Get("diagnosisId"),
		Status: r.URL.Query().Get("status"), Page: page, Size: size,
	})
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createAdvice(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.AdviceGenerateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.GenerateAdvice(r.Context(), p, in, a.meta(r, p), 1)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getAdvice(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetAdvice(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) retryAdvice(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.RetryAdvice(r.Context(), p, r.PathValue("id"), a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) askQA(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.QaAskRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.AskQA(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) listQaSessions(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListQaSessions(r.Context(), p, page, size)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createQaSession(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.QaSessionCreateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateQaSession(r.Context(), p, in)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getQaSession(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetQaSession(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) deleteQaSession(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if aerr := a.svc.DeleteQaSession(r.Context(), p, r.PathValue("id"), a.meta(r, p)); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeNoContent(w)
}

func (a *API) listQaMessages(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListQaMessages(r.Context(), p, r.PathValue("id"), page, size)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) feedbackQaMessage(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.FeedbackRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.FeedbackQaMessage(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) regenerateQaMessage(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.RegenerateQA(r.Context(), p, r.PathValue("id"), a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) listKnowledgeBases(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListKnowledgeBases(r.Context(), p, page, size)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createKnowledgeBase(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.KnowledgeBaseCreateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateKnowledgeBase(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) getKnowledgeBase(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	res, aerr := a.svc.GetKnowledgeBase(r.Context(), r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) updateKnowledgeBase(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.KnowledgeBaseUpdateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.UpdateKnowledgeBase(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) deleteKnowledgeBase(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if aerr := a.svc.DeleteKnowledgeBase(r.Context(), p, r.PathValue("id"), a.meta(r, p)); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeNoContent(w)
}

func (a *API) listKnowledgeDocuments(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListKnowledgeDocuments(r.Context(), r.PathValue("id"), page, size)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createKnowledgeDocument(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.KnowledgeDocumentCreateRequest
	if aerr := decodeJSON(w, r, &in, 4<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateKnowledgeDocument(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) getKnowledgeDocumentScoped(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	res, aerr := a.svc.GetKBScopedDocument(r.Context(), r.PathValue("id"), r.PathValue("docId"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) updateKnowledgeDocument(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.KnowledgeDocumentUpdateRequest
	if aerr := decodeJSON(w, r, &in, 4<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.UpdateKnowledgeDocument(r.Context(), p, r.PathValue("id"), r.PathValue("docId"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) deleteKnowledgeDocument(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if aerr := a.svc.DeleteKnowledgeDocument(r.Context(), p, r.PathValue("id"), r.PathValue("docId"), a.meta(r, p)); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeNoContent(w)
}

func (a *API) searchKnowledge(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.KnowledgeSearchRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.SearchKnowledge(r.Context(), p, in)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getKnowledgeDocument(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	res, aerr := a.svc.GetKnowledgeDocument(r.Context(), r.PathValue("docId"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	// chunkId is accepted for UI highlighting; the full original document is
	// returned so every citation can be verified against the source text.
	writeJSON(w, http.StatusOK, res)
}

var equipmentP1Pattern = regexp.MustCompile(`^/api/v1/equipments/([0-9]+)/(health|health-history|health-report|archive)/?$`)

// equipmentP1Fallback resolves the P1 equipment sub-resources before the mux.
// ServeMux cannot register /equipments/{id}/health next to the existing
// /equipments/import/{batchNo} pattern; both are 3-segment wildcards and the
// router refuses ambiguous registrations.
func (a *API) equipmentP1Fallback(next http.Handler) http.Handler {
	health := a.authed(auth.PermHealthRead, func(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
		switch r.PathValue("sub") {
		case "health":
			a.healthSnapshot(w, r, p)
		case "health-history":
			a.healthHistory(w, r, p)
		case "health-report":
			a.healthReport(w, r, p)
		}
	})
	archive := a.authed(auth.PermArchiveRead, a.equipmentArchive)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			if m := equipmentP1Pattern.FindStringSubmatch(r.URL.Path); m != nil {
				r.SetPathValue("id", m[1])
				r.SetPathValue("sub", m[2])
				if m[2] == "archive" {
					archive(w, r)
				} else {
					health(w, r)
				}
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
