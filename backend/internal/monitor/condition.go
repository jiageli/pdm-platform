// Package monitor contains the pure condition-matching rules (FR-01..05)
// shared by equipment series and online-monitor responses.
package monitor

const (
	Condition20HZ    = "20HZ"
	Condition30HZ    = "30HZ"
	Condition40HZ    = "40HZ"
	ConditionUnknown = "UNKNOWN"
)

// MatchCondition maps speedHz to 20/30/40 Hz with ±5% tolerance:
// [19,21], [28.5,31.5], [38,42]. Missing/out-of-band values are UNKNOWN and
// must only be displayed, never inferred.
func MatchCondition(speedHz *float64) (string, bool) {
	if speedHz == nil {
		return ConditionUnknown, false
	}
	v := *speedHz
	switch {
	case v >= 19 && v <= 21:
		return Condition20HZ, true
	case v >= 28.5 && v <= 31.5:
		return Condition30HZ, true
	case v >= 38 && v <= 42:
		return Condition40HZ, true
	default:
		return ConditionUnknown, false
	}
}
