package collector

import (
	"context"
	"encoding/json"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestCollectorAdapterContract is the executable D-08 contract: retry reuses
// batchId/ts/traceId, heartbeat is HTTP-only, and the package has no DB import.
func TestCollectorAdapterContract(t *testing.T) {
	var mu sync.Mutex
	var batches []Batch
	var requestIDs []string
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/telemetry/points":
			mu.Lock()
			calls++
			call := calls
			var b Batch
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &b)
			batches = append(batches, b)
			requestIDs = append(requestIDs, r.Header.Get("X-Request-ID"))
			mu.Unlock()
			if call == 1 {
				http.Error(w, "temporary", http.StatusInternalServerError)
				return
			}
			if r.Header.Get("X-Device-Token") != "pdm_dev_test" {
				t.Errorf("missing device token header")
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"batchId":"` + b.BatchID + `","accepted":1,"traceId":"` + r.Header.Get("X-Request-ID") + `"}`))
		case "/api/v1/telemetry/heartbeat":
			if r.Header.Get("X-Request-ID") == "" {
				t.Errorf("heartbeat missing trace id")
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"deviceId":"12","accepted":true,"offline":false,"traceId":"hb"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	a := NewHTTPAdapter(srv.URL, "12", "pdm_dev_test", "test-agent")
	a.Sleep = func(context.Context, time.Duration) error { return nil }
	now := time.Now().UTC().Truncate(time.Second)
	window := Window{DeviceID: "12", From: now.Add(-10 * time.Second), To: now, Points: []Point{
		{PointID: "101", TS: now, Value: 1.5, Quality: "GOOD"},
	}}
	batch, err := a.Collect(context.Background(), window)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Points) != 1 || batch.BatchID == "" {
		t.Fatalf("collect produced %+v", batch)
	}
	if err := a.Flush(context.Background(), batch); err != nil {
		t.Fatalf("flush retry failed: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(batches) != 2 {
		t.Fatalf("expected 2 attempts, got %d", len(batches))
	}
	if batches[0].BatchID != batches[1].BatchID || !batches[0].Points[0].TS.Equal(batches[1].Points[0].TS) {
		t.Fatalf("retry changed batchId/ts: %+v vs %+v", batches[0], batches[1])
	}
	if requestIDs[0] == "" || requestIDs[0] != requestIDs[1] {
		t.Fatalf("retry changed traceId: %v", requestIDs)
	}
	if err := a.Heartbeat(context.Background()); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
}

func TestCollectorPackageHasNoDBImport(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, imp := range f.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			if strings.HasPrefix(path, "gorm") || path == "database"+"/sql" || strings.Contains(path, "redis") {
				t.Fatalf("collector imports forbidden storage package %s", path)
			}
		}
	}
}
