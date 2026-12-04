package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/service"
)

func (a *API) ingestPoints(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.TelemetryBatchRequest
	if aerr := a.decodeTelemetryJSON(w, r, &in); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.IngestTelemetry(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) heartbeat(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.CollectorHeartbeatRequest
	if aerr := a.decodeTelemetryJSON(w, r, &in); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.Heartbeat(r.Context(), p, in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) latestTelemetry(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.LatestTelemetry(r.Context(), p, r.URL.Query().Get("deviceId"), r.URL.Query().Get("pointId"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) qualityEvents(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.QualityEvents(r.Context(), p,
		r.URL.Query().Get("deviceId"), r.URL.Query().Get("pointId"), r.URL.Query().Get("type"),
		r.URL.Query().Get("from"), r.URL.Query().Get("to"), page, size)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) equipmentSeries(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	maxPoints := 0
	if v := r.URL.Query().Get("maxPoints"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			writeError(w, r, badQuery("maxPoints", "maxPoints 必须为整数"))
			return
		}
		maxPoints = n
	}
	res, aerr := a.svc.Series(r.Context(), p, r.PathValue("id"),
		r.URL.Query().Get("point"), r.URL.Query().Get("range"),
		r.URL.Query().Get("from"), r.URL.Query().Get("to"),
		r.URL.Query().Get("interval"), maxPoints)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) listAlarms(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.ListAlarms(r.Context(), p, service.AlarmFilter{
		DeviceID: r.URL.Query().Get("deviceId"), PointID: r.URL.Query().Get("pointId"),
		Level: r.URL.Query().Get("level"), Type: r.URL.Query().Get("type"),
		Status: r.URL.Query().Get("status"), From: r.URL.Query().Get("from"), To: r.URL.Query().Get("to"),
		Page: page, Size: size,
	})
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getAlarm(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetAlarm(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) handleAlarm(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.AlarmHandleRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.HandleAlarm(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) alarmChanges(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	limit := 200
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			writeError(w, r, badQuery("limit", "limit 必须为整数"))
			return
		}
		limit = n
	}
	res, aerr := a.svc.AlarmChanges(r.Context(), p, r.URL.Query().Get("since"), limit)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) alarmStream(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, r, model.NewError(500, model.CodeInternal, "当前服务器不支持 SSE"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	since := r.URL.Query().Get("since")
	if since == "" {
		since = r.Header.Get("Last-Event-ID")
	}
	if since == "" {
		since = "0"
	}
	writeEvents := func() bool {
		events, next, _, aerr := a.svc.AlarmChangeEvents(r.Context(), p, since, 200)
		if aerr != nil {
			return false
		}
		for _, ev := range events {
			raw, _ := json.Marshal(ev.Alarm)
			if _, err := fmt.Fprintf(w, "id: %d\nevent: alarm\ndata: %s\n\n", ev.Seq, raw); err != nil {
				return false
			}
		}
		since = next
		flusher.Flush()
		return true
	}
	if !writeEvents() {
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	keepAlive := time.NewTicker(15 * time.Second)
	defer keepAlive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if !writeEvents() {
				return
			}
		case <-keepAlive.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (a *API) monitorOverview(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.MonitorOverview(r.Context(), p)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) listMonitorDevices(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	page, size, aerr := parsePagination(r)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	var online *bool
	if v := r.URL.Query().Get("online"); v != "" {
		b, err := parseBool(v)
		if err != nil {
			writeError(w, r, badQuery("online", "online 必须为布尔值"))
			return
		}
		online = &b
	}
	res, aerr := a.svc.ListMonitorDevices(r.Context(), p, service.MonitorFilter{
		Keyword: r.URL.Query().Get("keyword"), Online: online, AlarmLevel: r.URL.Query().Get("alarmLevel"),
		OrgID: r.URL.Query().Get("orgId"), Page: page, Size: size,
	})
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getMonitorDevice(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.GetMonitorDevice(r.Context(), p, r.PathValue("id"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) createDeviceToken(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	var in model.DeviceTokenCreateRequest
	if aerr := decodeJSON(w, r, &in, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.CreateDeviceToken(r.Context(), p, r.PathValue("id"), in, a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (a *API) revokeDeviceToken(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if aerr := a.svc.RevokeDeviceToken(r.Context(), p, r.PathValue("id"), r.PathValue("tokenId"), a.meta(r, p)); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeNoContent(w)
}

var equipmentSeriesPattern = regexp.MustCompile(`^/api/v1/equipments/([0-9]+)/series/?$`)

// equipmentSeriesFallback keeps /equipments/{id}/series reachable despite the
// ambiguous ServeMux pattern with the existing import batch route.
func (a *API) equipmentSeriesFallback(next http.Handler) http.Handler {
	h := a.authed(auth.PermTelemetryRead, a.equipmentSeries)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			if m := equipmentSeriesPattern.FindStringSubmatch(r.URL.Path); m != nil {
				r.SetPathValue("id", m[1])
				h(w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
