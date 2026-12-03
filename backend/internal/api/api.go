package api

import (
	"log/slog"
	"net"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/observability"
	"github.com/jiageli/pdm-platform/backend/internal/service"
)

type API struct {
	svc            *service.Service
	cfg            *config.Config
	log            *slog.Logger
	metrics        *observability.Metrics
	mux            *http.ServeMux
	trustedProxies []*net.IPNet
}

func New(svc *service.Service, cfg *config.Config, log *slog.Logger, metrics *observability.Metrics) *API {
	a := &API{svc: svc, cfg: cfg, log: log, metrics: metrics, mux: http.NewServeMux()}
	for _, raw := range cfg.TrustedProxies {
		if ip := net.ParseIP(raw); ip != nil {
			bits := 32
			if ip.To4() == nil {
				bits = 128
			}
			a.trustedProxies = append(a.trustedProxies, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
			continue
		}
		if _, block, err := net.ParseCIDR(raw); err == nil {
			a.trustedProxies = append(a.trustedProxies, block)
		}
	}
	a.routes()
	return a
}

func (a *API) Handler() http.Handler {
	var h http.Handler = a.mux
	h = a.accessLog(h)
	h = a.recoverer(h)
	h = a.requestID(h)
	return h
}

func (a *API) routes() {
	m := a.mux

	m.HandleFunc("GET /api/v1/health", a.public(a.health))
	if a.cfg.MetricsEnabled {
		m.Handle("GET /metrics", promhttp.HandlerFor(a.metrics.Registry, promhttp.HandlerOpts{}))
	}

	m.HandleFunc("POST /api/v1/auth/login", a.public(a.login))
	m.HandleFunc("POST /api/v1/auth/logout", a.authed("", a.logout))
	m.HandleFunc("GET /api/v1/auth/me", a.authed("", a.me))
	m.HandleFunc("GET /api/v1/auth/sso/authorize", a.public(a.ssoAuthorize))

	m.HandleFunc("GET /api/v1/orgs/tree", a.authed("", a.orgTree))
	m.HandleFunc("GET /api/v1/menus", a.authed("", a.menus))

	m.HandleFunc("GET /api/v1/equipments", a.authed("equipment:read", a.listEquipments))
	m.HandleFunc("POST /api/v1/equipments", a.authed("equipment:write", a.createEquipment))
	m.HandleFunc("POST /api/v1/equipments/batch", a.authed("equipment:write", a.batchEquipments))
	m.HandleFunc("GET /api/v1/equipments/export", a.authed("equipment:export", a.exportEquipments))
	m.HandleFunc("GET /api/v1/equipments/import/template", a.authed("equipment:import", a.importTemplate))
	m.HandleFunc("POST /api/v1/equipments/import/validate", a.authed("equipment:import", a.importValidate))
	m.HandleFunc("POST /api/v1/equipments/import/commit", a.authed("equipment:import", a.importCommit))
	m.HandleFunc("GET /api/v1/equipments/import/{batchNo}", a.authed("equipment:import", a.importBatch))
	m.HandleFunc("GET /api/v1/equipments/{id}", a.authed("equipment:read", a.getEquipment))
	m.HandleFunc("PUT /api/v1/equipments/{id}", a.authed("equipment:write", a.updateEquipment))
	m.HandleFunc("DELETE /api/v1/equipments/{id}", a.authed("equipment:write", a.deleteEquipment))
	m.HandleFunc("POST /api/v1/equipments/{id}/restore", a.authed("equipment:restore", a.restoreEquipment))

	m.HandleFunc("GET /api/v1/parameters", a.authed("parameter:read", a.listParameters))
	m.HandleFunc("POST /api/v1/parameters", a.authed("parameter:write", a.createParameter))
	m.HandleFunc("GET /api/v1/parameters/{id}", a.authed("parameter:read", a.getParameter))
	m.HandleFunc("PUT /api/v1/parameters/{id}", a.authed("parameter:write", a.updateParameter))
	m.HandleFunc("DELETE /api/v1/parameters/{id}", a.authed("parameter:write", a.deleteParameter))
	m.HandleFunc("GET /api/v1/parameters/{id}/references", a.authed("parameter:read", a.parameterReferences))

	m.HandleFunc("GET /api/v1/sensors", a.authed("sensor:read", a.listSensors))
	m.HandleFunc("POST /api/v1/sensors", a.authed("sensor:write", a.createSensor))
	m.HandleFunc("GET /api/v1/sensors/{id}", a.authed("sensor:read", a.getSensor))
	m.HandleFunc("PUT /api/v1/sensors/{id}", a.authed("sensor:write", a.updateSensor))
	m.HandleFunc("DELETE /api/v1/sensors/{id}", a.authed("sensor:write", a.deleteSensor))

	m.HandleFunc("GET /api/v1/points", a.authed("point:read", a.listPoints))
	m.HandleFunc("POST /api/v1/points", a.authed("point:write", a.createPoint))
	m.HandleFunc("GET /api/v1/points/{id}", a.authed("point:read", a.getPoint))
	m.HandleFunc("PUT /api/v1/points/{id}", a.authed("point:write", a.updatePoint))
	m.HandleFunc("DELETE /api/v1/points/{id}", a.authed("point:write", a.deletePoint))
	m.HandleFunc("GET /api/v1/points/{pointId}/thresholds", a.authed("threshold:read", a.getThresholds))
	m.HandleFunc("PUT /api/v1/points/{pointId}/thresholds", a.authed("threshold:write", a.updateThresholds))

	m.HandleFunc("GET /api/v1/audits", a.authed("audit:read", a.listAudits))
	m.HandleFunc("GET /api/v1/audits/{id}", a.authed("audit:read", a.getAudit))
	m.HandleFunc("GET /api/v1/stats/overview", a.authed("stats:read", a.statsOverview))

	m.HandleFunc("/api/v1/", a.notFound)
}

func (a *API) notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, r, model.NotFound("接口不存在"))
}
