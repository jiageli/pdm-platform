// Command loadgen drives the P0-B telemetry endpoint at a configured device
// rate. Each device sends one small batch per interval (default 5 one-second
// samples), keeping the HTTP rate near 400 rps for 2000 devices at 1 Hz while
// staying inside the documented <=500 points/request ceiling.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type device struct {
	EquipmentID string `json:"equipmentId"`
	PointID     string `json:"pointId"`
}

type config struct {
	baseURL      string
	token        string
	devicesFile  string
	devices      int
	hz           int
	minutes      int
	batchSeconds int
	out          string
}

type stats struct {
	accepted  atomic.Int64
	rejected  atomic.Int64
	requests  atomic.Int64
	httpFails atomic.Int64
	pointLost atomic.Int64
	latencyMu sync.Mutex
	latencies []float64
	e2eMu     sync.Mutex
	e2e       []float64
}

func main() {
	var cfg config
	flag.StringVar(&cfg.baseURL, "base-url", "http://127.0.0.1:8080", "PDM API base URL")
	flag.StringVar(&cfg.token, "token", "", "admin JWT with telemetry:write")
	flag.StringVar(&cfg.devicesFile, "devices-file", "", "JSON array of {equipmentId,pointId}")
	flag.IntVar(&cfg.devices, "devices", 2000, "device count (validated against the file)")
	flag.IntVar(&cfg.hz, "hz", 1, "samples per device per second")
	flag.IntVar(&cfg.minutes, "minutes", 30, "test duration in minutes")
	flag.IntVar(&cfg.batchSeconds, "batch-seconds", 5, "seconds of samples coalesced per request")
	flag.StringVar(&cfg.out, "out", "artifacts/p2/d07-loadtest.json", "result JSON")
	flag.Parse()
	if cfg.token == "" || cfg.devicesFile == "" {
		fmt.Fprintln(os.Stderr, "loadgen: --token and --devices-file are required")
		os.Exit(2)
	}
	raw, err := os.ReadFile(cfg.devicesFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "loadgen:", err)
		os.Exit(2)
	}
	var devices []device
	if err := json.Unmarshal(raw, &devices); err != nil {
		fmt.Fprintln(os.Stderr, "loadgen:", err)
		os.Exit(2)
	}
	if len(devices) < cfg.devices {
		fmt.Fprintf(os.Stderr, "loadgen: devices file has %d entries, need %d\n", len(devices), cfg.devices)
		os.Exit(2)
	}
	devices = devices[:cfg.devices]
	if cfg.batchSeconds < 1 || cfg.batchSeconds > 60 {
		fmt.Fprintln(os.Stderr, "loadgen: batch-seconds must be 1..60")
		os.Exit(2)
	}
	if cfg.minutes < 1 {
		fmt.Fprintln(os.Stderr, "loadgen: minutes must be >= 1")
		os.Exit(2)
	}
	perTick := cfg.hz * cfg.batchSeconds
	ticks := cfg.minutes * 60 / cfg.batchSeconds
	expected := int64(len(devices)) * int64(perTick) * int64(ticks)

	st := &stats{}
	client := &http.Client{Timeout: 60 * time.Second, Transport: &http.Transport{
		MaxIdleConns: 600, MaxIdleConnsPerHost: 600, MaxConnsPerHost: 600, IdleConnTimeout: 90 * time.Second,
	}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	start := time.Now()
	var wg sync.WaitGroup
	for i, d := range devices {
		wg.Add(1)
		go func(index int, dev device) {
			defer wg.Done()
			// Spread each device uniformly across the whole batch interval so
			// the server sees a steady ~400 rps instead of a 2000-request
			// burst every 5 s. The sample window is shifted by the same
			// offset, so per-device timestamps remain contiguous 1 Hz.
			stagger := time.Duration(index) * time.Duration(cfg.batchSeconds) * time.Second / time.Duration(len(devices))
			tick := int64(0)
			for tick < int64(ticks) {
				sendAt := start.Add(time.Duration(int(tick+1)*cfg.batchSeconds) * time.Second).Add(stagger)
				if wait := time.Until(sendAt); wait > 0 {
					select {
					case <-ctx.Done():
						return
					case <-time.After(wait):
					}
				}
				base := start.Add(time.Duration(int(tick)*cfg.batchSeconds) * time.Second)
				points := make([]map[string]any, 0, perTick)
				for j := 0; j < perTick; j++ {
					ts := base.Add(stagger).Add(time.Duration(j) * time.Second / time.Duration(cfg.hz))
					points = append(points, map[string]any{
						"pointId": dev.PointID, "ts": ts.UTC().Format(time.RFC3339Nano),
						"value": float64((index + j) % 100), "quality": "GOOD",
					})
				}
				body, _ := json.Marshal(map[string]any{
					"batchId": fmt.Sprintf("d07-%s-%d-%d", dev.EquipmentID, tick, time.Now().UnixNano()%100000),
					"mode":    "REALTIME", "deviceId": dev.EquipmentID, "points": points,
				})
				sent := time.Now()
				var respRaw []byte
				var lastErr error
				ok := false
				for attempt := 0; attempt < 12; attempt++ {
					req, _ := http.NewRequestWithContext(ctx, http.MethodPost, cfg.baseURL+"/api/v1/telemetry/points", bytes.NewReader(body))
					req.Header.Set("Content-Type", "application/json")
					req.Header.Set("Authorization", "Bearer "+cfg.token)
					resp, err := client.Do(req)
					if err != nil {
						lastErr = err
					} else {
						respRaw, _ = io.ReadAll(io.LimitReader(resp.Body, 1<<20))
						resp.Body.Close()
						if resp.StatusCode == http.StatusOK {
							ok = true
							break
						}
						lastErr = fmt.Errorf("status=%d", resp.StatusCode)
					}
					st.httpFails.Add(1)
					// Same batchId is reused, so the server-side idempotency
					// record makes the retry safe and keeps lost=0.
					time.Sleep(5 * time.Second)
				}
				lat := float64(time.Since(sent).Milliseconds())
				st.requests.Add(1)
				st.latencyMu.Lock()
				st.latencies = append(st.latencies, lat)
				st.latencyMu.Unlock()
				if !ok {
					st.pointLost.Add(int64(perTick))
					_ = lastErr
					tick++
					continue
				}
				var out struct {
					Accepted int `json:"accepted"`
					Rejected int `json:"rejected"`
				}
				_ = json.Unmarshal(respRaw, &out)
				st.accepted.Add(int64(out.Accepted))
				st.rejected.Add(int64(out.Rejected))
				newestTS := base.Add(stagger).Add(time.Duration(perTick-1) * time.Second / time.Duration(cfg.hz))
				e2e := float64(time.Since(newestTS).Milliseconds())
				st.e2eMu.Lock()
				st.e2e = append(st.e2e, e2e)
				st.e2eMu.Unlock()
				tick++
			}
		}(i, d)
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Duration(cfg.minutes)*time.Minute + 5*time.Minute):
		cancel()
		<-done
	}
	elapsed := time.Since(start)
	p95 := func(v []float64) float64 {
		if len(v) == 0 {
			return 0
		}
		sort.Float64s(v)
		i := int(math.Ceil(0.95*float64(len(v)))) - 1
		if i < 0 {
			i = 0
		}
		return v[i]
	}
	lat := append([]float64{}, st.latencies...)
	e2e := append([]float64{}, st.e2e...)
	result := map[string]any{
		"devices": cfg.devices, "hz": cfg.hz, "minutes": cfg.minutes,
		"batchSeconds": cfg.batchSeconds, "expectedPoints": expected,
		"accepted": st.accepted.Load(), "rejected": st.rejected.Load(),
		"lost": st.pointLost.Load(), "requests": st.requests.Load(), "httpFailures": st.httpFails.Load(),
		"p95IngestMs": p95(lat), "p95EndToEndMs": p95(e2e),
		"maxIngestMs": last(lat), "maxEndToEndMs": last(e2e),
		"elapsedSeconds": elapsed.Seconds(), "rps": float64(st.requests.Load()) / elapsed.Seconds(),
		"mock": false, "note": "HTTP telemetry ingest; DB row count checked independently by p2_loadtest.sh",
	}
	rawOut, _ := json.MarshalIndent(result, "", " ")
	if cfg.out != "" {
		_ = os.MkdirAll(dirOf(cfg.out), 0o755)
		_ = os.WriteFile(cfg.out, rawOut, 0o644)
	}
	fmt.Println(string(rawOut))
}

func last(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	m := 0.0
	for _, x := range v {
		if x > m {
			m = x
		}
	}
	return m
}

func dirOf(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			return p[:i]
		}
	}
	return "."
}
