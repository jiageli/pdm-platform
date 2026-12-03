package service

import (
	"testing"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func level(level, dir, op string, value float64, high *float64, duration int) model.ThresholdInput {
	return model.ThresholdInput{Level: level, Direction: dir, Op: op, Value: &value, ValueHigh: high, DurationPoints: &duration}
}

func req(levels ...model.ThresholdInput) model.ThresholdUpdateRequest {
	return model.ThresholdUpdateRequest{Version: 1, Levels: levels}
}

func TestThresholdValidationHighLowBoth(t *testing.T) {
	validHigh := req(
		level(model.LevelWarning, model.DirectionHigh, model.OpGT, 70, nil, 1),
		level(model.LevelAlarm, model.DirectionHigh, model.OpGT, 80, nil, 1),
		level(model.LevelCritical, model.DirectionHigh, model.OpGT, 90, nil, 1),
		level(model.LevelStop, model.DirectionHigh, model.OpGT, 95, nil, 1),
	)
	if err := validateThresholdRequest(&validHigh); err != nil {
		t.Fatalf("valid HIGH rejected: %v", err)
	}
	invalidHigh := req(
		level(model.LevelWarning, model.DirectionHigh, model.OpGT, 80, nil, 1),
		level(model.LevelAlarm, model.DirectionHigh, model.OpGT, 70, nil, 1),
		level(model.LevelCritical, model.DirectionHigh, model.OpGT, 90, nil, 1),
		level(model.LevelStop, model.DirectionHigh, model.OpGT, 95, nil, 1),
	)
	err := validateThresholdRequest(&invalidHigh)
	if err == nil || err.Details["field"] != "levels[1].value" || err.Details["rule"] != "THRESHOLD_ORDER" {
		t.Fatalf("invalid HIGH not precise: %+v", err)
	}
	validLow := req(
		level(model.LevelWarning, model.DirectionLow, model.OpLT, 90, nil, 1),
		level(model.LevelAlarm, model.DirectionLow, model.OpLT, 80, nil, 1),
		level(model.LevelCritical, model.DirectionLow, model.OpLT, 70, nil, 1),
		level(model.LevelStop, model.DirectionLow, model.OpLT, 60, nil, 1),
	)
	if err := validateThresholdRequest(&validLow); err != nil {
		t.Fatalf("valid LOW rejected: %v", err)
	}
	invalidLow := req(
		level(model.LevelWarning, model.DirectionLow, model.OpLT, 60, nil, 1),
		level(model.LevelAlarm, model.DirectionLow, model.OpLT, 80, nil, 1),
		level(model.LevelCritical, model.DirectionLow, model.OpLT, 70, nil, 1),
		level(model.LevelStop, model.DirectionLow, model.OpLT, 50, nil, 1),
	)
	if err := validateThresholdRequest(&invalidLow); err == nil || err.Details["rule"] != "THRESHOLD_ORDER" {
		t.Fatalf("invalid LOW accepted: %+v", err)
	}
	low1, low2, low3, low4 := 40.0, 30.0, 20.0, 10.0
	high1, high2, high3, high4 := 100.0, 110.0, 120.0, 130.0
	validBoth := req(
		level(model.LevelWarning, model.DirectionBoth, model.OpOutside, low1, &high1, 1),
		level(model.LevelAlarm, model.DirectionBoth, model.OpOutside, low2, &high2, 1),
		level(model.LevelCritical, model.DirectionBoth, model.OpOutside, low3, &high3, 1),
		level(model.LevelStop, model.DirectionBoth, model.OpOutside, low4, &high4, 1),
	)
	if err := validateThresholdRequest(&validBoth); err != nil {
		t.Fatalf("valid BOTH rejected: %v", err)
	}
	badRange := req(
		level(model.LevelWarning, model.DirectionBoth, model.OpOutside, 100, &high1, 1),
		level(model.LevelAlarm, model.DirectionBoth, model.OpOutside, low2, &high2, 1),
		level(model.LevelCritical, model.DirectionBoth, model.OpOutside, low3, &high3, 1),
		level(model.LevelStop, model.DirectionBoth, model.OpOutside, low4, &high4, 1),
	)
	if err := validateThresholdRequest(&badRange); err == nil {
		t.Fatal("BOTH value >= valueHigh accepted")
	}
}

func TestThresholdValidationCountDurationAndDirection(t *testing.T) {
	empty := req()
	if err := validateThresholdRequest(&empty); err == nil || err.Details["rule"] != "EXACTLY_FOUR" {
		t.Fatalf("missing levels not rejected: %+v", err)
	}
	dup := req(
		level(model.LevelWarning, model.DirectionHigh, model.OpGT, 70, nil, 1),
		level(model.LevelWarning, model.DirectionHigh, model.OpGT, 80, nil, 1),
		level(model.LevelCritical, model.DirectionHigh, model.OpGT, 90, nil, 1),
		level(model.LevelStop, model.DirectionHigh, model.OpGT, 95, nil, 1),
	)
	if err := validateThresholdRequest(&dup); err == nil {
		t.Fatal("duplicate level accepted")
	}
	badDuration := req(
		level(model.LevelWarning, model.DirectionHigh, model.OpGT, 70, nil, 0),
		level(model.LevelAlarm, model.DirectionHigh, model.OpGT, 80, nil, 1),
		level(model.LevelCritical, model.DirectionHigh, model.OpGT, 90, nil, 1),
		level(model.LevelStop, model.DirectionHigh, model.OpGT, 95, nil, 1),
	)
	if err := validateThresholdRequest(&badDuration); err == nil || err.Details["field"] != "levels[0].durationPoints" {
		t.Fatalf("bad duration not rejected: %+v", err)
	}
	mixed := req(
		level(model.LevelWarning, model.DirectionHigh, model.OpGT, 70, nil, 1),
		level(model.LevelAlarm, model.DirectionLow, model.OpLT, 80, nil, 1),
		level(model.LevelCritical, model.DirectionHigh, model.OpGT, 90, nil, 1),
		level(model.LevelStop, model.DirectionHigh, model.OpGT, 95, nil, 1),
	)
	if err := validateThresholdRequest(&mixed); err == nil || err.Details["rule"] != "THRESHOLD_DIRECTION" {
		t.Fatalf("mixed direction not rejected: %+v", err)
	}
}
