package api

import (
	"net/http"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/service"
)

func (a *API) listParameters(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListParameters(r.Context(), p, service.ParameterFilter{Keyword: r.URL.Query().Get("keyword"), Page: page, Size: size})
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createParameter(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.ParameterCreate
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateParameter(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) getParameter(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	res, aerr := a.svc.GetParameter(r.Context(), r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) updateParameter(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.ParameterUpdate
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.UpdateParameter(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) deleteParameter(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if aerr := a.svc.DeleteParameter(r.Context(), p, r.PathValue("id"), a.meta(r, p)); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeNoContent(w)
}

func (a *API) parameterReferences(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	res, aerr := a.svc.GetParameterReferences(r.Context(), r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) listSensors(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListSensors(r.Context(), p, service.SensorFilter{
		EquipmentID: r.URL.Query().Get("equipmentId"), Type: r.URL.Query().Get("type"),
		Keyword: r.URL.Query().Get("keyword"), Page: page, Size: size,
	})
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createSensor(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.SensorCreate
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateSensor(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) getSensor(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetSensor(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) updateSensor(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.SensorUpdate
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.UpdateSensor(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) deleteSensor(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if aerr := a.svc.DeleteSensor(r.Context(), p, r.PathValue("id"), a.meta(r, p)); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeNoContent(w)
}

func (a *API) listPoints(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListPoints(r.Context(), p, service.PointFilter{
		EquipmentID: r.URL.Query().Get("equipmentId"), ParamCode: r.URL.Query().Get("paramCode"),
		Page: page, Size: size,
	})
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createPoint(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.PointCreate
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreatePoint(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) getPoint(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetPoint(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) updatePoint(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.PointUpdate
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.UpdatePoint(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) deletePoint(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if aerr := a.svc.DeletePoint(r.Context(), p, r.PathValue("id"), a.meta(r, p)); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeNoContent(w)
}

func (a *API) getThresholds(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetThresholds(r.Context(), p, r.PathValue("pointId"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) updateThresholds(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.ThresholdUpdateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.UpdateThresholds(r.Context(), p, r.PathValue("pointId"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
