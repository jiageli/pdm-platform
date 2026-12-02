package httpapi

import (
	"encoding/json"
	"net/http"
	"time"
)

// Router 注册当前阶段已实现的 HTTP 路由。
func Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/health", health)
	return mux
}

// NewRouter 是 Router 的别名，保持调用点稳定。
func NewRouter() http.Handler { return Router() }

func health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":  "UP",
		"service": "pdm-backend",
		"phase":   "P0-A",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}
