package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func (a *API) version(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	writeJSON(w, http.StatusOK, a.svc.Version())
}

// rateLimit is a small Redis-backed fixed window. It is deliberately applied
// to anonymous SSO and platform endpoints before expensive work.
func (a *API) rateLimit(r *http.Request, scope string, limit int) bool {
	if limit <= 0 {
		return true
	}
	key := "pdm:rate:" + scope + ":" + a.clientIP(r)
	n, err := a.svc.Store.Cache.Incr(r.Context(), key, time.Minute)
	if err != nil {
		return false
	}
	return int(n) <= limit
}

func (a *API) ssoCallback(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	if !a.rateLimit(r, "sso_callback", 60) {
		writeError(w, r, model.NewError(429, model.CodeTooManyRequests, "回调过于频繁"))
		return
	}
	url, aerr := a.svc.SSOCallback(r.Context(), r.URL.Query().Get("code"), r.URL.Query().Get("state"),
		requestIDFrom(r.Context()), a.clientIP(r), r.UserAgent())
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	http.Redirect(w, r, url, http.StatusFound)
}

func (a *API) ssoExchange(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	if !a.rateLimit(r, "sso_exchange", 60) {
		writeError(w, r, model.NewError(429, model.CodeTooManyRequests, "兑换过于频繁"))
		return
	}
	var req model.SsoExchangeRequest
	if aerr := decodeJSON(w, r, &req, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	session, aerr := a.svc.SSOExchange(r.Context(), req.Ticket, requestIDFrom(r.Context()), a.clientIP(r), r.UserAgent())
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, session)
}

func (a *API) breakGlass(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	if !a.rateLimit(r, "breakglass", 10) {
		writeError(w, r, model.NewError(429, model.CodeTooManyRequests, "尝试过于频繁"))
		return
	}
	var req model.BreakGlassRequest
	if aerr := decodeJSON(w, r, &req, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	session, aerr := a.svc.BreakGlass(r.Context(), req, requestIDFrom(r.Context()), a.clientIP(r), r.UserAgent())
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, session)
}

func (a *API) mockSSOAuthorize(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	if !a.svc.MockEndpointsAllowed() {
		writeError(w, r, model.NotFound("mock 端点未启用"))
		return
	}
	q := r.URL.Query()
	location, aerr := a.svc.SSOMockAuthorize(r.Context(), q.Get("state"), q.Get("nonce"), q.Get("redirect_uri"), q.Get("uid"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	http.Redirect(w, r, location, http.StatusFound)
}

func (a *API) syncMenus(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	if !a.rateLimit(r, "menus_sync", 60) {
		writeError(w, r, model.NewError(429, model.CodeTooManyRequests, "同步过于频繁"))
		return
	}
	res, aerr := a.svc.SyncMenus(r.Context(), a.meta(r, nil))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) syncOrgUsers(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	if !a.rateLimit(r, "org_sync", 120) {
		writeError(w, r, model.NewError(429, model.CodeTooManyRequests, "同步过于频繁"))
		return
	}
	var req model.SyncOrgUsersRequest
	if aerr := decodeJSON(w, r, &req, 2<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.SyncOrgUsers(r.Context(), req, a.meta(r, nil))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getSyncBatch(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	res, aerr := a.svc.GetSyncBatch(r.Context(), r.PathValue("batchId"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) integrationStatus(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.IntegrationStatus(r.Context())
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) pushAlarms(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	var req model.AlarmPushRequest
	if aerr := decodeJSON(w, r, &req, 2<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.PushAlarms(r.Context(), req, a.meta(r, nil))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getOutbox(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	batchKey := r.PathValue("batchKey")
	res, aerr := a.svc.OutboxStatus(r.Context(), batchKey)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	a.svc.AuditAccess(r.Context(), a.meta(r, p), "INTEGRATION_OUTBOX_READ", "alarm", batchKey,
		map[string]any{"total": res.Total, "pending": res.Pending, "sent": res.Sent, "failed": res.Failed})
	writeJSON(w, http.StatusOK, res)
}

func (a *API) retryOutbox(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.RetryOutbox(r.Context(), r.PathValue("batchKey"), a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) modelStatus(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	writeJSON(w, http.StatusOK, a.svc.ModelStatus(r.Context()))
}

func (a *API) modelProbe(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	status, err := a.svc.ProbeModel(r.Context())
	if err != nil {
		writeError(w, r, &model.AppError{Status: 503, Code: model.CodeModelUnavailable,
			Message: "模型服务不可用（已计数，不伪造成功）", Details: map[string]any{
				"circuit": status.Circuit, "consecutiveFailures": status.ConsecutiveFailures,
			}})
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *API) compensateAdvice(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.CompensateAdvice(r.Context(), p, r.PathValue("id"), a.meta(r, p))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) mockPlatformAlarms(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	res, aerr := a.svc.MockPlatformAlarms(r.Context())
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) mockPlatformReset(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	if aerr := a.svc.ResetMockPlatform(r.Context()); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reset": true, "mock": true})
}

func (a *API) mockModelFailures(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	var req model.MockModelFailureRequest
	if aerr := decodeJSON(w, r, &req, 1<<20); aerr != nil {
		writeError(w, r, aerr)
		return
	}
	res, aerr := a.svc.MockModelFailures(r.Context(), req.Count)
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) mockModelRecover(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	res, aerr := a.svc.MockModelRecover(r.Context())
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// platformAlarmStream is the platform data-plane SSE endpoint. It enforces
// the 50-client ceiling and a per-write deadline for slow consumers.
func (a *API) platformAlarmStream(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, r, model.NewError(500, model.CodeInternal, "当前服务器不支持 SSE"))
		return
	}
	if a.svc.StreamClients() > 50 {
		writeError(w, r, model.NewError(429, model.CodeTooManyRequests, "SSE 并发超过 50"))
		return
	}
	release := a.svc.AcquireStream()
	defer release()
	connectionID := requestIDFrom(r.Context())
	a.svc.AuditAccess(r.Context(), a.meta(r, nil), "INTEGRATION_STREAM", "alarm", connectionID,
		map[string]any{"event": "connect", "lastEventId": r.Header.Get("Last-Event-ID")})
	defer func() {
		// The request context is cancelled on disconnect; use a short bounded
		// background context so the close event is still recorded and counted.
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		a.svc.AuditAccess(ctx, a.meta(r, nil), "INTEGRATION_STREAM", "alarm", connectionID,
			map[string]any{"event": "disconnect"})
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	last := r.Header.Get("Last-Event-ID")
	writeEvents := func() bool {
		events, next, aerr := a.svc.PlatformAlarmEvents(r.Context(), last, 200)
		if aerr != nil {
			return false
		}
		for _, ev := range events {
			raw, _ := json.Marshal(ev)
			rc := http.NewResponseController(w)
			_ = rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := fmt.Fprintf(w, "id: %s:%d\nevent: alarm\ndata: %s\n\n", ev.AlarmID, ev.Version, raw); err != nil {
				return false
			}
		}
		if next != "" {
			last = next
		}
		flusher.Flush()
		return true
	}
	if !writeEvents() {
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if !writeEvents() {
				return
			}
		case <-heartbeat.C:
			rc := http.NewResponseController(w)
			_ = rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := io.WriteString(w, ": heartbeat\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// readBodyForSignature keeps the body available to the handler after HMAC
// verification and rejects anything above the configured 2 MiB sync ceiling.
func readBodyForSignature(w http.ResponseWriter, r *http.Request, max int64) ([]byte, *model.AppError) {
	if r.Body == nil {
		return nil, nil
	}
	if r.ContentLength > max {
		return nil, model.PayloadTooLarge("请求体过大", map[string]any{"maxBytes": max})
	}
	r.Body = http.MaxBytesReader(w, r.Body, max)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if ok := asMaxBytes(err, &maxErr); ok {
			return nil, model.PayloadTooLarge("请求体过大", map[string]any{"maxBytes": max})
		}
		return nil, model.BadRequest("读取请求体失败", nil)
	}
	r.Body = io.NopCloser(strings.NewReader(string(raw)))
	return raw, nil
}

func asMaxBytes(err error, target **http.MaxBytesError) bool {
	for err != nil {
		if e, ok := err.(*http.MaxBytesError); ok {
			*target = e
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
