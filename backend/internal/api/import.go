package api

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func (a *API) importTemplate(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	data, aerr := a.svc.ImportTemplate()
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="equipments-import-template.zip"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (a *API) importValidate(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	max := a.cfg.MaxUploadBytes
	r.Body = http.MaxBytesReader(w, r.Body, max+(1<<20))
	if err := r.ParseMultipartForm(max); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, r, &model.AppError{Status: 400, Code: model.CodeImportLimitExceeded,
				Message: "文件超过 50MB 或数据行超过 10000", Details: map[string]any{"maxBytes": max, "maxRows": a.cfg.MaxImportRows}})
			return
		}
		writeError(w, r, model.BadRequest("multipart 表单解析失败", map[string]any{"field": "file"}))
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeError(w, r, model.FieldError("file", "REQUIRED", "缺少上传文件 file"))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, max+1))
	if err != nil {
		writeError(w, r, model.NewError(500, model.CodeInternal, "读取上传文件失败"))
		return
	}
	if int64(len(data)) > max {
		writeError(w, r, &model.AppError{Status: 400, Code: model.CodeImportLimitExceeded,
			Message: "文件超过 50MB 或数据行超过 10000", Details: map[string]any{"maxBytes": max, "maxRows": a.cfg.MaxImportRows}})
		return
	}
	report, aerr := a.svc.ValidateImport(r.Context(), p, hdr.Filename, data)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (a *API) importCommit(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.ImportCommitRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CommitImport(r.Context(), p, in.BatchNo, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) importBatch(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetImportBatch(r.Context(), p, r.PathValue("batchNo"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
