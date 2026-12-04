package api

import (
	"context"
	"net/http"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func (a *API) health(w http.ResponseWriter, r *http.Request, _ *auth.Principal) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	dbStatus := "UP"
	if err := a.svc.Store.PingDB(ctx); err != nil {
		dbStatus = "DOWN"
	}
	// Never report a memory cache as redis UP. In prod memory is unreachable
	// by construction (config.Load rejects it), so this branch is dev/test only
	// and the component is explicitly labelled MEMORY.
	redisStatus := "MEMORY"
	if a.cfg.RedisMode == "redis" {
		redisStatus = "UP"
		if err := a.svc.Store.PingCache(ctx); err != nil {
			redisStatus = "DOWN"
		}
	}
	status := "UP"
	code := http.StatusOK
	if dbStatus == "DOWN" || redisStatus == "DOWN" {
		status = "DOWN"
		code = http.StatusServiceUnavailable
	}
	writeJSON(w, code, model.HealthResponse{
		Status: status, Service: "pdm-backend", Phase: "P0-A",
		Time:       time.Now().UTC().Format(time.RFC3339),
		Components: map[string]string{"db": dbStatus, "redis": redisStatus},
	})
}
