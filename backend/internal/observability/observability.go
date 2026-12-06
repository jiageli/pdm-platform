package observability

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	klog "github.com/go-kratos/kratos/v2/log"
	"github.com/prometheus/client_golang/prometheus"
)

// NewLogger returns the structured JSON logger used for every server log.
func NewLogger(level string) *slog.Logger {
	var lv slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lv = slog.LevelDebug
	case "warn":
		lv = slog.LevelWarn
	case "error":
		lv = slog.LevelError
	default:
		lv = slog.LevelInfo
	}
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lv, ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
		if len(groups) == 0 && a.Key == slog.TimeKey {
			a.Key = "ts"
		}
		return a
	}})
	return slog.New(h)
}

type Metrics struct {
	Registry *prometheus.Registry
	Requests *prometheus.CounterVec
	Latency  *prometheus.HistogramVec
	Build    *prometheus.GaugeVec

	TelemetryBatches *prometheus.CounterVec
	TelemetryPoints  *prometheus.CounterVec
	BatchLatency     *prometheus.HistogramVec
	AlarmsCreated    *prometheus.CounterVec
	QualityEvents    *prometheus.CounterVec
	OfflineDevices   prometheus.Gauge
	TSQueryLatency   *prometheus.HistogramVec

	// P2 integration/security metrics. Every exported name is asserted by the
	// security/ops runbook and the acceptance evidence.
	SSOLoginTotal      *prometheus.CounterVec
	SyncTotal          *prometheus.CounterVec
	OutboxPending      prometheus.Gauge
	OutboxSent         *prometheus.CounterVec
	ModelProbeFailures prometheus.Counter
	ModelCircuitState  prometheus.Gauge
	AuditWriteFailures prometheus.Counter
}

func NewMetrics(version string) *Metrics {
	reg := prometheus.NewRegistry()
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pdm", Subsystem: "http", Name: "requests_total", Help: "HTTP requests by method and status.",
	}, []string{"method", "status"})
	latency := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "pdm", Subsystem: "http", Name: "request_duration_seconds", Help: "HTTP request latency.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method"})
	build := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "pdm", Name: "build_info", Help: "Build information.",
	}, []string{"version", "phase"})
	batches := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pdm", Subsystem: "telemetry", Name: "batches_total", Help: "Telemetry batches by mode/result.",
	}, []string{"mode", "result"})
	points := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pdm", Subsystem: "telemetry", Name: "points_total", Help: "Telemetry points by result.",
	}, []string{"result"})
	batchLatency := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "pdm", Subsystem: "telemetry", Name: "batch_latency_ms", Help: "Telemetry batch latency.",
		Buckets: []float64{10, 25, 50, 100, 250, 500, 1000, 2000, 5000},
	}, []string{"mode"})
	alarms := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pdm", Subsystem: "alarm", Name: "created_total", Help: "Alarms created by level/type.",
	}, []string{"level", "type"})
	quality := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pdm", Subsystem: "quality", Name: "events_total", Help: "Quality events by type.",
	}, []string{"type"})
	offline := prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: "pdm", Subsystem: "monitor", Name: "offline_devices", Help: "Currently offline devices.",
	})
	tsQuery := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "pdm", Subsystem: "timeseries", Name: "query_latency_ms", Help: "Time-series query latency.",
		Buckets: []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2000},
	}, []string{"range"})
	ssoLogin := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pdm", Subsystem: "sso", Name: "login_total", Help: "SSO login attempts by result.",
	}, []string{"result"})
	syncTotal := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pdm", Subsystem: "integration", Name: "sync_total", Help: "Org/user sync batches by result.",
	}, []string{"result"})
	outboxPending := prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: "pdm", Subsystem: "alarm", Name: "outbox_pending", Help: "Alarm outbox rows waiting to be sent.",
	})
	outboxSent := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pdm", Subsystem: "alarm", Name: "outbox_sent_total", Help: "Alarm outbox sends by result.",
	}, []string{"result"})
	modelProbeFailures := prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "pdm", Subsystem: "model", Name: "probe_failures", Help: "Model service probe failures.",
	})
	modelCircuitState := prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: "pdm", Subsystem: "model", Name: "circuit_state", Help: "Model circuit: 0 closed, 1 open, 2 half-open.",
	})
	auditFails := prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "pdm", Name: "audit_write_failures_total", Help: "Audit writes that failed after retry.",
	})
	reg.MustRegister(requests, latency, build, batches, points, batchLatency, alarms, quality, offline, tsQuery,
		ssoLogin, syncTotal, outboxPending, outboxSent, modelProbeFailures, modelCircuitState, auditFails)
	build.WithLabelValues(version, "P2").Set(1)
	return &Metrics{
		Registry: reg, Requests: requests, Latency: latency, Build: build,
		TelemetryBatches: batches, TelemetryPoints: points, BatchLatency: batchLatency,
		AlarmsCreated: alarms, QualityEvents: quality, OfflineDevices: offline, TSQueryLatency: tsQuery,
		SSOLoginTotal: ssoLogin, SyncTotal: syncTotal, OutboxPending: outboxPending,
		OutboxSent: outboxSent, ModelProbeFailures: modelProbeFailures,
		ModelCircuitState: modelCircuitState, AuditWriteFailures: auditFails,
	}
}

func (m *Metrics) Observe(method string, status int, started time.Time) {
	if m == nil {
		return
	}
	m.Requests.WithLabelValues(method, statusText(status)).Inc()
	m.Latency.WithLabelValues(method).Observe(time.Since(started).Seconds())
}

func statusText(code int) string {
	switch {
	case code >= 500:
		return "5xx"
	case code >= 400:
		return "4xx"
	case code >= 300:
		return "3xx"
	case code >= 200:
		return "2xx"
	default:
		return "1xx"
	}
}

// KratosLogger adapts slog to the Kratos logger interface so framework logs
// stay structured JSON and carry the same request fields as app logs.
type KratosLogger struct{ L *slog.Logger }

func NewKratosLogger(l *slog.Logger) *KratosLogger { return &KratosLogger{L: l} }

func (k *KratosLogger) Log(level klog.Level, keyvals ...any) error {
	msg := ""
	attrs := make([]any, 0, len(keyvals))
	for i := 0; i < len(keyvals); i += 2 {
		key := "key"
		if s, ok := keyvals[i].(string); ok {
			key = s
		}
		var val any = ""
		if i+1 < len(keyvals) {
			val = keyvals[i+1]
		}
		if key == "msg" {
			msg = fmt.Sprint(val)
			continue
		}
		attrs = append(attrs, key, val)
	}
	switch level {
	case klog.LevelDebug:
		k.L.Debug(msg, attrs...)
	case klog.LevelWarn:
		k.L.Warn(msg, attrs...)
	case klog.LevelError:
		k.L.Error(msg, attrs...)
	default:
		k.L.Info(msg, attrs...)
	}
	return nil
}
