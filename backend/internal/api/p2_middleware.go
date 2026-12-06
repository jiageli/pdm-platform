package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/integration"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// platformAuth authenticates the energy platform service account. It is
// separate from JWT auth: a platform token can only reach integration paths
// and never satisfies a human permission code.
func (a *API) platformAuth(h appHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw, aerr := readBodyForSignature(w, r, 2<<20)
		if aerr != nil {
			writeError(w, r, aerr)
			return
		}
		wantToken := a.cfg.PlatformToken
		if strings.HasSuffix(r.URL.Path, "/stream") {
			wantToken = a.cfg.PlatformStreamToken
		}
		if !integration.TokenEqual(wantToken, r.Header.Get("X-Platform-Token")) {
			writeError(w, r, platformAuthError("平台令牌无效"))
			return
		}
		ts := r.Header.Get("X-Platform-Timestamp")
		if !integration.TimestampFresh(ts, time.Now().UTC()) {
			writeError(w, r, platformAuthError("平台时间戳超出 ±300s 窗口"))
			return
		}
		nonce := strings.TrimSpace(r.Header.Get("X-Platform-Nonce"))
		if nonce == "" || len(nonce) > 64 {
			writeError(w, r, platformAuthError("平台 nonce 缺失或过长"))
			return
		}
		if !integration.VerifySignature(a.cfg.PlatformSigningSecret, ts, r.Header.Get("X-Platform-Signature"), raw) {
			writeError(w, r, platformAuthError("平台签名校验失败"))
			return
		}
		n, err := a.svc.Store.Cache.Incr(r.Context(), "pdm:platform:nonce:"+nonce, 10*time.Minute)
		if err != nil {
			writeError(w, r, model.DependencyUnavailable("平台 nonce 存储不可用"))
			return
		}
		if n > 1 {
			writeError(w, r, platformAuthError("平台 nonce 重放"))
			return
		}
		h(w, r, nil)
	}
}

func platformAuthError(msg string) *model.AppError {
	return model.NewError(401, model.CodePlatformAuthFail, msg)
}
