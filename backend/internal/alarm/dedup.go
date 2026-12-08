// Package alarm owns the stable suppression/deduplication identity shared by
// alarm creation, the change feed and health deductions.
package alarm

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

var levelOrder = map[string]int{
	model.LevelWarning:  1,
	model.LevelAlarm:    2,
	model.LevelCritical: 3,
	model.LevelStop:     4,
}

// LevelRank returns 1..4 for the four alarm levels and 0 for unknown.
func LevelRank(level string) int { return levelOrder[level] }

// DedupKey is SHA-256(设备+测点+参数+类型+等级+UTC日期), the contract required
// by BR-02 and B-07. The separator is a unit separator byte so concatenation
// cannot collide across fields.
func DedupKey(deviceID, pointID, paramCode, alarmType, level string, at time.Time) string {
	date := at.UTC().Format("2006-01-02")
	return Hash(deviceID, pointID, paramCode, alarmType, level, date)
}

// DeductionKey is the S2b health-score merge identity:
// SHA-256(设备|来源类型|测点或参数|UTC 日期). Alarm levels are deliberately not
// part of the key so an escalation in the same chain tops up the difference
// instead of deducting the full amount again.
func DeductionKey(equipmentID, sourceType, pointOrParam string, at time.Time) string {
	return Hash(equipmentID, sourceType, pointOrParam, at.UTC().Format("2006-01-02"))
}

func Hash(parts ...string) string {
	h := sha256.New()
	for i, p := range parts {
		if i > 0 {
			h.Write([]byte{0x1f})
		}
		h.Write([]byte(p))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ChangeType returns CREATED for the first alarm of a family and ESCALATED
// when a higher level is added for the same device/point/param/type on the
// same UTC day.
func ChangeType(previousHighest, newLevel int) string {
	if previousHighest > 0 && newLevel > previousHighest {
		return model.ChangeEscalated
	}
	return model.ChangeCreated
}
