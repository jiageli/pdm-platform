package monitor

import "testing"

func f(v float64) *float64 { return &v }

// TestConditionMatchTolerance is the executable D-04 contract.
func TestConditionMatchTolerance(t *testing.T) {
	cases := []struct {
		name string
		hz   *float64
		want string
		ok   bool
	}{
		{"exact20", f(20), Condition20HZ, true},
		{"low20", f(19), Condition20HZ, true},
		{"high20", f(21), Condition20HZ, true},
		{"below20", f(18.99), ConditionUnknown, false},
		{"exact30", f(30), Condition30HZ, true},
		{"low30", f(28.5), Condition30HZ, true},
		{"high30", f(31.5), Condition30HZ, true},
		{"above30", f(31.51), ConditionUnknown, false},
		{"exact40", f(40), Condition40HZ, true},
		{"low40", f(38), Condition40HZ, true},
		{"high40", f(42), Condition40HZ, true},
		{"above40", f(42.01), ConditionUnknown, false},
		{"missing", nil, ConditionUnknown, false},
	}
	for _, c := range cases {
		got, ok := MatchCondition(c.hz)
		if got != c.want || ok != c.ok {
			t.Fatalf("%s: got (%s,%v) want (%s,%v)", c.name, got, ok, c.want, c.ok)
		}
	}
}
