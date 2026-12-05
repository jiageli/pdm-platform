package ai

import (
	"context"
	"testing"
)

func TestMechanismMockScenarios(t *testing.T) {
	a := MechanismAdapter{Mode: "stub"}
	for scenario, p := range map[string]float64{"GEAR_TOOTH_082": 0.82, "GEAR_TOOTH_065": 0.65, "GEAR_TOOTH_055": 0.55} {
		res := a.Analyze(context.Background(), MechanismInput{EquipmentName: "泵", MockScenario: scenario})
		if res.Mode != "STUB" || !res.Mock || res.ModelVersion != StubVersion {
			t.Fatalf("%s: not labelled stub: %+v", scenario, res)
		}
		if len(res.Faults) != 1 || res.Faults[0].Probability != p || res.Faults[0].FaultCode != "GEAR_TOOTH_BREAKAGE" {
			t.Fatalf("%s: candidates=%+v", scenario, res.Faults)
		}
		want := "RECORDED"
		if p >= 0.75 {
			want = "CONFIRMED"
		} else if p >= 0.60 {
			want = "SUSPECTED"
		}
		if res.Faults[0].ConfidenceLabel != want {
			t.Fatalf("%s: label=%s want=%s", scenario, res.Faults[0].ConfidenceLabel, want)
		}
	}
}

func TestMechanismRemoteModeRejectsMockScenario(t *testing.T) {
	a := MechanismAdapter{Mode: "remote", RemoteURL: ""}
	// Empty remote URL degrades to STUB_FALLBACK, but a mock scenario must
	// never masquerade as a remote model result.
	res := a.Analyze(context.Background(), MechanismInput{EquipmentName: "泵", MockScenario: "GEAR_TOOTH_082"})
	if res.Mode != "STUB_FALLBACK" || !res.Mock {
		t.Fatalf("remote fallback must be labelled: %+v", res)
	}
}

func TestSafetyBlocksDangerousInputAndAbsoluteOutput(t *testing.T) {
	if r := CheckInput("带电拆检轴承"); r.OK {
		t.Fatal("dangerous input not blocked")
	}
	if r := CheckInput("轴承温度高怎么处理"); !r.OK {
		t.Fatalf("safe maintenance question was blocked: %+v", r)
	}
	if r := CheckOutput("保证彻底解决，100%无风险"); r.OK {
		t.Fatal("absolute claim not detected")
	}
	msg := BlockedMessage()
	if !containsAll(msg, "停电", "验电", "挂牌上锁") {
		t.Fatalf("blocked message lacks isolation steps: %q", msg)
	}
	if containsAll(msg, "带电拆检", "带电作业步骤") {
		t.Fatalf("blocked message leaks dangerous step: %q", msg)
	}
}

func TestCitationWhitelist(t *testing.T) {
	allowed := map[string]bool{"KB-ROT-001": true}
	if bad, ok := CitationIDsAllowed("参考 KB-ROT-001 与 KB-P1-001", allowed); ok || bad != "KB-P1-001" {
		t.Fatalf("out-of-scope citation not rejected: %s %v", bad, ok)
	}
	if _, ok := CitationIDsAllowed("参考 KB-ROT-001", allowed); !ok {
		t.Fatal("allowed citation rejected")
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		found := false
		for i := 0; i+len(p) <= len(s); i++ {
			if s[i:i+len(p)] == p {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
