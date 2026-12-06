package api

import (
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/service"
)

type appHandler func(http.ResponseWriter, *http.Request, *auth.Principal)

func (a *API) wrap(perm string, h appHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var principal *auth.Principal
		if perm != "" || requiresAuth(r) {
			hdr := r.Header.Get("Authorization")
			if hdr == "" || !lenAtLeast(hdr, 7) || hdr[:7] != "Bearer " {
				writeError(w, r, model.NewError(401, model.CodeUnauthorized, "未登录或登录已过期"))
				return
			}
			p, err := a.svc.Authenticate(r.Context(), hdr[7:])
			if err != nil {
				if errors.Is(err, model.ErrDependencyUnavailable) {
					writeError(w, r, model.DependencyUnavailable("认证依赖不可用，请稍后重试"))
					return
				}
				writeError(w, r, model.NewError(401, model.CodeUnauthorized, "未登录或登录已过期"))
				return
			}
			principal = p
			if info, ok := r.Context().Value(ctxAccess).(*accessInfo); ok {
				info.ActorID = p.UserID.String()
			}
			if perm != "" && !p.Has(perm) {
				writeError(w, r, model.Forbidden("无权限执行该操作"))
				return
			}
			r = r.WithContext(auth.WithPrincipal(r.Context(), p))
		}
		h(w, r, principal)
	}
}

func requiresAuth(r *http.Request) bool {
	p := r.URL.Path
	switch p {
	case "/api/v1/health", "/api/v1/version", "/api/v1/auth/login",
		"/api/v1/auth/sso/authorize", "/api/v1/auth/sso/callback",
		"/api/v1/auth/sso/exchange", "/api/v1/auth/break-glass", "/metrics":
		return false
	}
	if strings.HasPrefix(p, "/api/v1/_mock/") {
		return false
	}
	return true
}

func lenAtLeast(s string, n int) bool { return len(s) >= n }

func (a *API) public(h appHandler) http.HandlerFunc { return a.wrap("", h) }

func (a *API) authed(perm string, h appHandler) http.HandlerFunc { return a.wrap(perm, h) }

func (a *API) meta(r *http.Request, p *auth.Principal) service.Meta {
	return service.Meta{
		RequestID: requestIDFrom(r.Context()),
		IP:        a.clientIP(r),
		UserAgent: r.UserAgent(),
		Actor:     p,
	}
}

func (a *API) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				a.log.Error("panic recovered", "panic", fmt.Sprint(rec), "requestId", requestIDFrom(r.Context()), "stack", string(debug.Stack()))
				writeError(w, r, model.NewError(500, model.CodeInternal, "内部错误"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (a *API) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := requestID(r)
		w.Header().Set("X-Request-ID", id)
		ctx := contextWithValue(r.Context(), ctxRequestID, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *API) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		info := &accessInfo{StatusCode: 200}
		ctx := contextWithValue(r.Context(), ctxAccess, info)
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r.WithContext(ctx))
		status := sw.status
		if !sw.wrote {
			status = 200
		}
		info.StatusCode = status
		if a.metrics != nil {
			a.metrics.Observe(r.Method, status, start)
		}
		a.log.Info("http_request",
			"requestId", requestIDFrom(r.Context()),
			"actorId", info.ActorID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"latencyMs", time.Since(start).Milliseconds(),
			"ip", a.clientIP(r),
			"userAgent", r.UserAgent(),
		)
	})
}
