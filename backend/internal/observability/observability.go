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
	reg.MustRegister(requests, latency, build)
	build.WithLabelValues(version, "P0-A").Set(1)
	return &Metrics{Registry: reg, Requests: requests, Latency: latency, Build: build}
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
