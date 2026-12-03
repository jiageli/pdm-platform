package api

import (
	"net/http"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/service"
)

func (a *API) listAudits(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListAudits(r.Context(), p, service.AuditFilter{
		Actor: r.URL.Query().Get("actor"), Action: r.URL.Query().Get("action"),
		TargetType: r.URL.Query().Get("targetType"), TargetID: r.URL.Query().Get("targetId"),
		From: r.URL.Query().Get("from"), To: r.URL.Query().Get("to"), Page: page, Size: size,
	})
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getAudit(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetAudit(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) statsOverview(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.StatsOverview(r.Context(), p)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
