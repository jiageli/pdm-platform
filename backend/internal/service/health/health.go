// Package health owns the P0-B health-score rule table and level boundaries.
// It is deliberately dependency-free so the alarm transaction can use it
// without importing the service layer.
package health

import "github.com/jiageli/pdm-platform/backend/internal/model"

const (
	ScoreInitial = 100
	ScoreMin     = 0
	ScoreMax     = 100

	CodeFault    = "FAULT"
	CodeHidden   = "HIDDEN"
	CodeWarning  = "WARNING"
	CodeAlarm    = "ALARM"
	CodeCritical = "CRITICAL"
	CodeStop     = "STOP"
)

// ruleDelta is the single source of truth for B-11.
var ruleDelta = map[string]int{
	CodeFault:    -30,
	CodeHidden:   -15,
	CodeWarning:  -3,
	CodeAlarm:    -10,
	CodeCritical: -15,
	CodeStop:     -20,
}

// DeltaForCode returns the configured score delta for a rule/level code.
func DeltaForCode(code string) (int, bool) {
	d, ok := ruleDelta[code]
	return d, ok
}

// DeltaForLevel maps a four-level alarm to its deduction (negative).
func DeltaForLevel(level string) int {
	if d, ok := ruleDelta[level]; ok {
		return d
	}
	return 0
}

// Apply clamps the resulting score to [0,100].
func Apply(score, delta int) int {
	next := score + delta
	if next < ScoreMin {
		return ScoreMin
	}
	if next > ScoreMax {
		return ScoreMax
	}
	return next
}

// LevelForScore implements HEALTHY>=90 / SUB_HEALTHY>=70 / FAULT>=60 /
// SEVERE_FAULT<60.
func LevelForScore(score int) string {
	switch {
	case score >= 90:
		return model.HealthHealthy
	case score >= 70:
		return model.HealthSubHealthy
	case score >= 60:
		return model.HealthFault
	default:
		return model.HealthSevereFault
	}
}

// Normalize returns the effective score/level for a possibly missing row.
func Normalize(score int, level string) (int, string) {
	if score < ScoreMin || score > ScoreMax {
		score = ScoreInitial
	}
	if level == "" {
		level = LevelForScore(score)
	}
	return score, level
}
