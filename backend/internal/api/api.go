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
	h = a.equipmentP1Fallback(h)
	h = a.equipmentSeriesFallback(h)
	h = a.accessLog(h)
	h = a.recoverer(h)
	h = a.requestID(h)
	return h
}

func (a *API) routes() {
	m := a.mux

	m.HandleFunc("GET /api/v1/health", a.public(a.health))
	m.HandleFunc("GET /api/v1/health/trend", a.authed(auth.PermMonitorRead, a.healthTrend))
	m.HandleFunc("GET /api/v1/version", a.public(a.version))
	if a.cfg.MetricsEnabled {
		m.Handle("GET /metrics", promhttp.HandlerFor(a.metrics.Registry, promhttp.HandlerOpts{}))
	}

	m.HandleFunc("POST /api/v1/auth/login", a.public(a.login))
	m.HandleFunc("POST /api/v1/auth/logout", a.authed("", a.logout))
	m.HandleFunc("GET /api/v1/auth/me", a.authed("", a.me))
	m.HandleFunc("GET /api/v1/auth/sso/authorize", a.public(a.ssoAuthorize))
	m.HandleFunc("GET /api/v1/auth/sso/callback", a.public(a.ssoCallback))
	m.HandleFunc("POST /api/v1/auth/sso/exchange", a.public(a.ssoExchange))
	m.HandleFunc("POST /api/v1/auth/break-glass", a.public(a.breakGlass))

	m.HandleFunc("POST /api/v1/integration/sync/org-users", a.platformAuth(a.syncOrgUsers))
	m.HandleFunc("GET /api/v1/integration/sync/org-users/{batchId}", a.platformAuth(a.getSyncBatch))
	m.HandleFunc("POST /api/v1/integration/menus/sync", a.platformAuth(a.syncMenus))
	m.HandleFunc("POST /api/v1/integration/alarms/push", a.platformAuth(a.pushAlarms))
	m.HandleFunc("GET /api/v1/integration/alarms/stream", a.platformAuth(a.platformAlarmStream))
	m.HandleFunc("GET /api/v1/integration/status", a.authed(auth.PermIntegrationRead, a.integrationStatus))
	m.HandleFunc("GET /api/v1/integration/alarms/outbox/{batchKey}", a.authed(auth.PermIntegrationRead, a.getOutbox))
	m.HandleFunc("POST /api/v1/integration/alarms/outbox/{batchKey}/retry", a.authed(auth.PermIntegrationWrite, a.retryOutbox))
	m.HandleFunc("GET /api/v1/integration/model/status", a.authed("", a.modelStatus))
	m.HandleFunc("POST /api/v1/integration/model/probe", a.authed(auth.PermIntegrationWrite, a.modelProbe))
	m.HandleFunc("POST /api/v1/ai/advices/{id}/compensate", a.authed(auth.PermAiDiagnose, a.compensateAdvice))

	m.HandleFunc("GET /api/v1/_mock/sso/authorize", a.public(a.mockSSOAuthorize))
	m.HandleFunc("GET /api/v1/_mock/platform/alarms", a.public(a.mockPlatformAlarms))
	m.HandleFunc("POST /api/v1/_mock/platform/alarms/reset", a.public(a.mockPlatformReset))
	m.HandleFunc("POST /api/v1/_mock/model/failures", a.public(a.mockModelFailures))
	m.HandleFunc("POST /api/v1/_mock/model/recover", a.public(a.mockModelRecover))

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

	// P1 health / fault / hazard / workorder / archive closure.
	m.HandleFunc("GET /api/v1/faults", a.authed(auth.PermFaultRead, a.listFaults))
	m.HandleFunc("POST /api/v1/faults", a.authed(auth.PermFaultWrite, a.createFault))
	m.HandleFunc("GET /api/v1/faults/{id}", a.authed(auth.PermFaultRead, a.getFault))
	m.HandleFunc("PUT /api/v1/faults/{id}", a.authed(auth.PermFaultWrite, a.updateFault))
	m.HandleFunc("POST /api/v1/faults/{id}/close", a.authed(auth.PermFaultWrite, a.closeFault))
	m.HandleFunc("POST /api/v1/alarms/{id}/fault", a.authed(auth.PermFaultWrite, a.alarmToFault))
	m.HandleFunc("GET /api/v1/hazards", a.authed(auth.PermHazardRead, a.listHazards))
	m.HandleFunc("POST /api/v1/hazards", a.authed(auth.PermHazardWrite, a.createHazard))
	m.HandleFunc("GET /api/v1/hazards/{id}", a.authed(auth.PermHazardRead, a.getHazard))
	m.HandleFunc("PUT /api/v1/hazards/{id}", a.authed(auth.PermHazardWrite, a.updateHazard))
	m.HandleFunc("POST /api/v1/hazards/{id}/close", a.authed(auth.PermHazardWrite, a.closeHazard))
	m.HandleFunc("GET /api/v1/workorders", a.authed(auth.PermWorkOrderRead, a.listWorkOrders))
	m.HandleFunc("POST /api/v1/workorders", a.authed(auth.PermWorkOrderWrite, a.createWorkOrder))
	m.HandleFunc("GET /api/v1/workorders/{id}", a.authed(auth.PermWorkOrderRead, a.getWorkOrder))
	m.HandleFunc("PUT /api/v1/workorders/{id}", a.authed(auth.PermWorkOrderWrite, a.updateWorkOrder))
	m.HandleFunc("POST /api/v1/workorders/{id}/transitions", a.authed(auth.PermWorkOrderHandle, a.transitionWorkOrder))

	// P1 AI diagnosis / advice / QA / knowledge.
	m.HandleFunc("POST /api/v1/ai/diagnoses", a.authed(auth.PermAiDiagnose, a.diagnose))
	m.HandleFunc("GET /api/v1/ai/diagnoses/{id}", a.authed(auth.PermAiDiagnose, a.getDiagnosis))
	m.HandleFunc("GET /api/v1/ai/advices", a.authed(auth.PermAiDiagnose, a.listAdvices))
	m.HandleFunc("POST /api/v1/ai/advices", a.authed(auth.PermAiDiagnose, a.createAdvice))
	m.HandleFunc("GET /api/v1/ai/advices/{id}", a.authed(auth.PermAiDiagnose, a.getAdvice))
	m.HandleFunc("POST /api/v1/ai/advices/{id}/retry", a.authed(auth.PermAiDiagnose, a.retryAdvice))
	m.HandleFunc("POST /api/v1/ai/qa", a.authed(auth.PermAiAsk, a.askQA))
	m.HandleFunc("GET /api/v1/ai/qa/sessions", a.authed(auth.PermAiAsk, a.listQaSessions))
	m.HandleFunc("POST /api/v1/ai/qa/sessions", a.authed(auth.PermAiAsk, a.createQaSession))
	m.HandleFunc("GET /api/v1/ai/qa/sessions/{id}", a.authed(auth.PermAiAsk, a.getQaSession))
	m.HandleFunc("DELETE /api/v1/ai/qa/sessions/{id}", a.authed(auth.PermAiAsk, a.deleteQaSession))
	m.HandleFunc("GET /api/v1/ai/qa/sessions/{id}/messages", a.authed(auth.PermAiAsk, a.listQaMessages))
	m.HandleFunc("POST /api/v1/ai/qa/messages/{id}/feedback", a.authed(auth.PermAiAsk, a.feedbackQaMessage))
	m.HandleFunc("POST /api/v1/ai/qa/messages/{id}/regenerate", a.authed(auth.PermAiAsk, a.regenerateQaMessage))
	m.HandleFunc("GET /api/v1/knowledge-bases", a.authed(auth.PermKnowledgeRead, a.listKnowledgeBases))
	m.HandleFunc("POST /api/v1/knowledge-bases", a.authed(auth.PermKnowledgeWrite, a.createKnowledgeBase))
	m.HandleFunc("GET /api/v1/knowledge-bases/{id}", a.authed(auth.PermKnowledgeRead, a.getKnowledgeBase))
	m.HandleFunc("PUT /api/v1/knowledge-bases/{id}", a.authed(auth.PermKnowledgeWrite, a.updateKnowledgeBase))
	m.HandleFunc("DELETE /api/v1/knowledge-bases/{id}", a.authed(auth.PermKnowledgeWrite, a.deleteKnowledgeBase))
	m.HandleFunc("GET /api/v1/knowledge-bases/{id}/documents", a.authed(auth.PermKnowledgeRead, a.listKnowledgeDocuments))
	m.HandleFunc("POST /api/v1/knowledge-bases/{id}/documents", a.authed(auth.PermKnowledgeWrite, a.createKnowledgeDocument))
	m.HandleFunc("GET /api/v1/knowledge-bases/{id}/documents/{docId}", a.authed(auth.PermKnowledgeRead, a.getKnowledgeDocumentScoped))
	m.HandleFunc("PUT /api/v1/knowledge-bases/{id}/documents/{docId}", a.authed(auth.PermKnowledgeWrite, a.updateKnowledgeDocument))
	m.HandleFunc("DELETE /api/v1/knowledge-bases/{id}/documents/{docId}", a.authed(auth.PermKnowledgeWrite, a.deleteKnowledgeDocument))
	m.HandleFunc("POST /api/v1/knowledge/search", a.authed(auth.PermKnowledgeRead, a.searchKnowledge))
	m.HandleFunc("GET /api/v1/knowledge/documents/{docId}", a.authed(auth.PermKnowledgeRead, a.getKnowledgeDocument))

	m.HandleFunc("/api/v1/", a.notFound)
}

func (a *API) notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, r, model.NotFound("接口不存在"))
}
