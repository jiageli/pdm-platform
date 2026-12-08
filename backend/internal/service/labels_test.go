package service

import (
	"strings"
	"testing"
)

// TestUserFacingLabelsAreChinese locks OPEN-P0A-07: error messages and
// generated prose must render workflow enums in Chinese, never as raw
// OPEN/HANDLING/ASSIGNED/CONFIRMED values.
func TestUserFacingLabelsAreChinese(t *testing.T) {
	cases := map[string]string{
		statusLabel("OPEN"):          "待处理",
		statusLabel("HANDLED"):       "已处理",
		statusLabel("CONFIRMED"):     "已确认",
		statusLabel("HANDLING"):      "处理中",
		statusLabel("CLOSED"):        "已关闭",
		statusLabel("ASSIGNED"):      "已派工",
		statusLabel("IN_PROGRESS"):   "处理中",
		statusLabel("DONE"):          "已完成",
		levelLabel("CRITICAL"):       "严重",
		levelLabel("STOP"):           "停机",
		confidenceLabel("SUSPECTED"): "疑似",
		confidenceLabel("RECORDED"):  "已记录",
		conditionLabel("30HZ"):       "30 Hz 工况",
		conditionLabel("ALARM"):      "告警工况",
		conditionLabel("UNKNOWN"):    "工况未知",
	}
	for got, want := range cases {
		if got != want {
			t.Fatalf("label=%q want %q", got, want)
		}
		for _, enum := range []string{"OPEN", "HANDLED", "CONFIRMED", "HANDLING", "CLOSED", "ASSIGNED", "IN_PROGRESS", "DONE"} {
			if strings.Contains(got, enum) {
				t.Fatalf("label %q still exposes enum %s", got, enum)
			}
		}
	}
}
