package health

import (
	"testing"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// TestDeductionTable is the executable B-11 contract.
func TestDeductionTable(t *testing.T) {
	cases := []struct {
		code  string
		delta int
	}{
		{CodeFault, -30}, {CodeHidden, -15}, {CodeWarning, -3},
		{CodeAlarm, -10}, {CodeCritical, -15}, {CodeStop, -20},
	}
	for _, c := range cases {
		got, ok := DeltaForCode(c.code)
		if !ok || got != c.delta {
			t.Fatalf("delta(%s)=%d ok=%v want %d", c.code, got, ok, c.delta)
		}
	}
	if got := Apply(100, -30); got != 70 {
		t.Fatalf("100-30=%d want 70", got)
	}
	if got := Apply(100, -15); got != 85 {
		t.Fatalf("100-15=%d want 85", got)
	}
	if got := Apply(10, -20); got != 0 {
		t.Fatalf("lower bound=%d want 0", got)
	}
	if got := Apply(95, 20); got != 100 {
		t.Fatalf("upper bound=%d want 100", got)
	}
	levels := []struct {
		score int
		want  string
	}{
		{100, model.HealthHealthy}, {90, model.HealthHealthy}, {89, model.HealthSubHealthy},
		{70, model.HealthSubHealthy}, {69, model.HealthFault}, {60, model.HealthFault},
		{59, model.HealthSevereFault}, {0, model.HealthSevereFault},
	}
	for _, l := range levels {
		if got := LevelForScore(l.score); got != l.want {
			t.Fatalf("level(%d)=%s want %s", l.score, got, l.want)
		}
	}
	if got := DeltaForLevel(model.LevelStop); got != -20 {
		t.Fatalf("stop delta=%d", got)
	}
}
