package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/service"
)

func equipmentFilter(r *http.Request) (service.EquipmentFilter, *model.AppError) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		return service.EquipmentFilter{}, aerr
	}
	inc, err := parseBool(r.URL.Query().Get("includeDeleted"))
	if err != nil {
		return service.EquipmentFilter{}, badQuery("includeDeleted", "includeDeleted 必须为布尔值")
	}
	return service.EquipmentFilter{
		Keyword: r.URL.Query().Get("keyword"), OrgID: r.URL.Query().Get("orgId"),
		Type: r.URL.Query().Get("type"), Status: r.URL.Query().Get("status"),
		HealthStatus: r.URL.Query().Get("healthStatus"), IncludeDeleted: inc,
		Sort: r.URL.Query().Get("sort"), Order: r.URL.Query().Get("order"),
		Page: page, Size: size,
	}, nil
}

func (a *API) listEquipments(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	f, aerr := equipmentFilter(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListEquipments(r.Context(), p, f)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getEquipment(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetEquipment(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createEquipment(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.EquipmentCreate
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateEquipment(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) batchEquipments(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.EquipmentBatchCreate
	if aerr := decodeJSON(w, r, &in, 8<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateEquipmentBatch(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) updateEquipment(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.EquipmentUpdate
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.UpdateEquipment(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) deleteEquipment(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if aerr := a.svc.DeleteEquipment(r.Context(), p, r.PathValue("id"), a.meta(r, p)); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeNoContent(w)
}

func (a *API) restoreEquipment(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.VersionRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.RestoreEquipment(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) exportEquipments(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if f := r.URL.Query().Get("format"); f != "" && f != "csv" {
		writeError(w, r, model.FieldError("format", "ENUM", "仅支持 csv 格式"))
		return
	}
	f, aerr := equipmentFilter(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	data, filename, aerr := a.svc.ExportEquipments(r.Context(), p, f)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func contentTypeOf(name string) string {
	if strings.HasSuffix(strings.ToLower(name), ".zip") {
		return "application/zip"
	}
	return "application/octet-stream"
}
