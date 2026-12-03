package api

import (
	"net/http"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func (a *API) login(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	var req model.LoginRequest
	if aerr := decodeJSON(w, r, &req, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	session, aerr := a.svc.Login(r.Context(), req, a.clientIP(r))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, session)
}

func (a *API) logout(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if aerr := a.svc.Logout(r.Context(), p); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeNoContent(w)
}

func (a *API) me(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.Me(r.Context(), p)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) ssoAuthorize(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	res := a.svc.SSOAuthorize(r.Context(), r.URL.Query().Get("redirect"))
	writeJSON(w, http.StatusOK, res)
}

func (a *API) orgTree(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.OrgTree(r.Context(), p)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) menus(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	writeJSON(w, http.StatusOK, a.svc.Menus(p))
}
