package api

import (
	"log/slog"
	"net"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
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
	// Go's ServeMux cannot register /equipments/{id}/series next to the
	// existing /equipments/import/{batchNo}: the two patterns are ambiguous
	// for /equipments/import/series. Resolve the series path before the mux so
	// both OpenAPI paths remain available without changing the import route.
	h = a.equipmentSeriesFallback(h)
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

	// P0-B telemetry ingestion. Both endpoints accept a user JWT with
	// telemetry:write or a write-only X-Device-Token for the bound device.
	m.HandleFunc("POST /api/v1/telemetry/points", a.telemetryAuth(auth.PermTelemetryWrite, a.ingestPoints))
	m.HandleFunc("POST /api/v1/telemetry/heartbeat", a.telemetryAuth(auth.PermTelemetryWrite, a.heartbeat))
	m.HandleFunc("GET /api/v1/telemetry/latest", a.authed(auth.PermTelemetryRead, a.latestTelemetry))
	m.HandleFunc("GET /api/v1/telemetry/quality", a.authed(auth.PermTelemetryRead, a.qualityEvents))
	m.HandleFunc("GET /api/v1/devices/{id}/series", a.authed(auth.PermTelemetryRead, a.equipmentSeries))

	m.HandleFunc("GET /api/v1/alarms", a.authed(auth.PermAlarmRead, a.listAlarms))
	m.HandleFunc("GET /api/v1/alarms/changes", a.authed(auth.PermAlarmRead, a.alarmChanges))
	m.HandleFunc("GET /api/v1/alarms/stream", a.authed(auth.PermAlarmRead, a.alarmStream))
	m.HandleFunc("GET /api/v1/alarms/{id}", a.authed(auth.PermAlarmRead, a.getAlarm))
	m.HandleFunc("POST /api/v1/alarms/{id}/handle", a.authed(auth.PermAlarmHandle, a.handleAlarm))

	m.HandleFunc("GET /api/v1/monitor/overview", a.authed(auth.PermMonitorRead, a.monitorOverview))
	m.HandleFunc("GET /api/v1/monitor/devices", a.authed(auth.PermMonitorRead, a.listMonitorDevices))
	m.HandleFunc("GET /api/v1/monitor/devices/{id}", a.authed(auth.PermMonitorRead, a.getMonitorDevice))

	m.HandleFunc("POST /api/v1/equipments/{id}/tokens", a.authed(auth.PermDeviceTokenManage, a.createDeviceToken))
	m.HandleFunc("DELETE /api/v1/equipments/{id}/tokens/{tokenId}", a.authed(auth.PermDeviceTokenManage, a.revokeDeviceToken))

	m.HandleFunc("/api/v1/", a.notFound)
}

func (a *API) notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, r, model.NotFound("接口不存在"))
}
