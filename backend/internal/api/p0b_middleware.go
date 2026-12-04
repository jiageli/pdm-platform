package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// telemetryAuth accepts either a user JWT (with the telemetry permission) or a
// write-only X-Device-Token. Device tokens are never accepted by read routes.
func (a *API) telemetryAuth(perm string, h appHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p *auth.Principal
		if hdr := r.Header.Get("Authorization"); hdr != "" {
			if !strings.HasPrefix(hdr, "Bearer ") {
				writeError(w, r, model.NewError(401, model.CodeUnauthorized, "未登录或登录已过期"))
				return
			}
			var err error
			p, err = a.svc.Authenticate(r.Context(), strings.TrimPrefix(hdr, "Bearer "))
			if err != nil {
				if errors.Is(err, model.ErrDependencyUnavailable) {
					writeError(w, r, model.DependencyUnavailable("认证依赖不可用，请稍后重试"))
					return
				}
				writeError(w, r, model.NewError(401, model.CodeUnauthorized, "未登录或登录已过期"))
				return
			}
			if perm != "" && !p.Has(perm) {
				writeError(w, r, model.Forbidden("无权限执行该操作"))
				return
			}
		} else if token := r.Header.Get("X-Device-Token"); token != "" {
			var err error
			p, err = a.svc.AuthenticateDeviceToken(r.Context(), token)
			if err != nil {
				if errors.Is(err, model.ErrDependencyUnavailable) {
					writeError(w, r, model.DependencyUnavailable("认证依赖不可用，请稍后重试"))
					return
				}
				writeError(w, r, model.NewError(401, model.CodeUnauthorized, "设备 Token 无效、已吊销或已过期"))
				return
			}
		} else {
			writeError(w, r, model.NewError(401, model.CodeUnauthorized, "未登录或登录已过期"))
			return
		}
		if info, ok := r.Context().Value(ctxAccess).(*accessInfo); ok {
			if p.IsDevice() {
				info.ActorID = "device:" + p.DeviceID.String()
			} else {
				info.ActorID = p.UserID.String()
			}
		}
		if aerr := a.rateLimitTelemetry(r, p); aerr != nil {
			writeError(w, r, aerr)
			return
		}
		h(w, r.WithContext(auth.WithPrincipal(r.Context(), p)), p)
	}
}

func (a *API) rateLimitTelemetry(r *http.Request, p *auth.Principal) *model.AppError {
	limit := a.cfg.TelemetryRateLimit
	if limit <= 0 {
		limit = 200
	}
	subject := "ip:" + a.clientIP(r)
	if p != nil {
		if p.IsDevice() {
			subject = "device:" + p.DeviceID.String()
		} else {
			subject = "user:" + p.UserID.String()
		}
	}
	key := "pdm:rl:telemetry:" + subject + ":" + strconv.FormatInt(time.Now().UTC().Unix(), 10)
	n, err := a.svc.Store.Cache.Incr(r.Context(), key, 2*time.Second)
	if err != nil {
		return model.DependencyUnavailable("限流依赖不可用，请稍后重试")
	}
	if n > int64(limit) {
		return model.NewError(429, model.CodeTooManyRequests, "上报过于频繁，请稍后重试")
	}
	return nil
}

// decodeTelemetryJSON is the strict 2 MB telemetry body decoder. Oversized
// bodies must be 413 PAYLOAD_TOO_LARGE, not the generic 400 used elsewhere.
func (a *API) decodeTelemetryJSON(w http.ResponseWriter, r *http.Request, dst any) *model.AppError {
	max := a.cfg.TelemetryMaxBytes
	if max <= 0 {
		max = 2 << 20
	}
	if r.Body == nil {
		return model.BadRequest("请求体不能为空", nil)
	}
	if r.ContentLength > max {
		return model.PayloadTooLarge("请求体超过限制", map[string]any{"maxBytes": max})
	}
	r.Body = http.MaxBytesReader(w, r.Body, max)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return model.PayloadTooLarge("请求体超过限制", map[string]any{"maxBytes": max})
		}
		msg := err.Error()
		if strings.HasPrefix(msg, "json: unknown field ") {
			field := strings.Trim(strings.TrimPrefix(msg, "json: unknown field "), `"`)
			return model.FieldError(field, "UNKNOWN_FIELD", "请求包含未知字段 "+field)
		}
		if strings.Contains(msg, "EOF") {
			return model.BadRequest("请求体不能为空", nil)
		}
		return model.BadRequest("请求体不是合法 JSON", map[string]any{"error": msg})
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return model.BadRequest("请求体只能包含一个 JSON 对象", nil)
	}
	return nil
}
