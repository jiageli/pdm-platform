package api

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/timeseries"
)

// healthTrend serves the read-only health_changes aggregation. It is scoped by
// the authenticated principal and never accepts a client-supplied org filter.
func (a *API) healthTrend(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	res, aerr := a.svc.HealthTrend(r.Context(), p, r.URL.Query().Get("range"))
	if aerr != nil {
		writeError(w, r, aerr)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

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
	tsStatus := "UP"
	if prober, ok := a.svc.TS.(timeseries.Prober); ok {
		if err := prober.Ping(ctx); err != nil {
			tsStatus = "DOWN"
		}
	}
	status := "UP"
	code := http.StatusOK
	if dbStatus == "DOWN" || redisStatus == "DOWN" || tsStatus == "DOWN" {
		status = "DOWN"
		code = http.StatusServiceUnavailable
	}
	components := map[string]string{"db": dbStatus, "redis": redisStatus, "timeseries": tsStatus}
	// Integration components are informational: a mock/stub/platform outage
	// must never take the main site down (design §6 health checks).
	components["sso"] = strings.ToUpper(a.svc.SSO.Mode())
	components["platform"] = strings.ToUpper(a.svc.Platform.Mode())
	components["model"] = strings.ToUpper(a.svc.Model.Mode())
	components["mock"] = strconv.FormatBool(a.svc.MockEndpointsAllowed())
	writeJSON(w, code, model.HealthResponse{
		Status: status, Service: "pdm-backend", Phase: "P2",
		Time:       time.Now().UTC().Format(time.RFC3339),
		Components: components,
	})
}
