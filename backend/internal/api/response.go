package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type ctxKey string

const (
	ctxRequestID ctxKey = "requestId"
	ctxAccess    ctxKey = "access"
)

type accessInfo struct {
	ActorID    string
	StatusCode int
}

type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusWriter) WriteHeader(code int) {
	if w.wrote {
		return
	}
	w.status = code
	w.wrote = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func requestID(r *http.Request) string {
	if v := r.Header.Get("X-Request-ID"); v != "" && len(v) <= 64 {
		ok := true
		for _, c := range v {
			if !(c == '-' || c == '_' || c == '.' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
				ok = false
				break
			}
		}
		if ok {
			return v
		}
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func requestIDFrom(ctx context.Context) string {
	if v, ok := ctx.Value(ctxRequestID).(string); ok {
		return v
	}
	return ""
}

// clientIP only honours forwarding headers when the immediate peer is a
// configured trusted proxy (PDM_TRUSTED_PROXIES). A direct client that forges
// X-Forwarded-For can never influence audit or login-rate-limit keys.
func (a *API) clientIP(r *http.Request) string {
	remote := remoteHost(r.RemoteAddr)
	peer := net.ParseIP(remote)
	if peer != nil && a.isTrustedProxy(peer) {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			if ip := strings.TrimSpace(parts[0]); net.ParseIP(ip) != nil {
				return ip
			}
		}
		if xr := strings.TrimSpace(r.Header.Get("X-Real-IP")); net.ParseIP(xr) != nil {
			return xr
		}
	}
	return remote
}

func remoteHost(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}

func (a *API) isTrustedProxy(ip net.IP) bool {
	for _, n := range a.trustedProxies {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) *model.AppError {
	if r.Body == nil {
		return model.BadRequest("请求体不能为空", nil)
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "请求体过大", Details: map[string]any{"maxBytes": maxBytes}}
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

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeError(w http.ResponseWriter, r *http.Request, err *model.AppError) {
	if err == nil {
		err = model.NewError(500, model.CodeInternal, "内部错误")
	}
	if err.Status == 0 {
		err.Status = 500
	}
	body := map[string]any{
		"code":      err.Code,
		"message":   err.Message,
		"requestId": requestIDFrom(r.Context()),
	}
	if err.Details != nil {
		body["details"] = err.Details
	}
	if err.Status >= 500 {
		body["message"] = err.Message
	}
	writeJSON(w, err.Status, body)
}

func writeNoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }

func badQuery(field, msg string) *model.AppError {
	return model.FieldError(field, "INVALID", msg)
}

func parsePagination(r *http.Request) (int, int, *model.AppError) {
	page, size := 1, 20
	if v := r.URL.Query().Get("page"); v != "" {
		n, err := parseInt(v)
		if err != nil || n < 1 {
			return 0, 0, badQuery("page", "page 必须为大于等于 1 的整数")
		}
		page = n
	}
	if v := r.URL.Query().Get("size"); v != "" {
		n, err := parseInt(v)
		if err != nil || n < 1 || n > 200 {
			return 0, 0, badQuery("size", "size 必须在 1-200 之间")
		}
		size = n
	}
	return page, size, nil
}

func parseInt(v string) (int, error) {
	return strconv.Atoi(strings.TrimSpace(v))
}

func parseBool(v string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "false", "0":
		return false, nil
	case "true", "1":
		return true, nil
	default:
		return false, errors.New("invalid bool")
	}
}
