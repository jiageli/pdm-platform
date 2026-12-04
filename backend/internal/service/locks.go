package service

import (
	"sort"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// Reference-integrity lock helpers (requirement §5.2-§5.5 / design §3.3).
//
// Every helper below is meant to be called inside withWriteTx/Store.Tx, in the
// fixed global order equipments -> parameters -> sensors -> points ->
// thresholds. All SELECT ... FOR UPDATE statements filter deleted_at IS NULL:
// a soft-deleted parent can never be used as an effective reference. SQLite is
// a development/test engine without row locks; the write transaction still
// serialises writers, while MySQL production takes the explicit row locks.

func (s *Service) lockQuery(tx *gorm.DB) *gorm.DB {
	if s.Store.IsMySQL() {
		return tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	return tx
}

// lockEquipments locks every requested equipment row in ascending id order and
// returns the rows that exist and are not soft-deleted.
func (s *Service) lockEquipments(tx *gorm.DB, ids []model.ID) ([]model.Equipment, error) {
	ids = sortedUniqueIDs(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []model.Equipment
	q := s.lockQuery(tx).Where("id IN ? AND deleted_at IS NULL", ids).Order("id asc")
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// lockParameters locks every requested parameter code in lexical order.
func (s *Service) lockParameters(tx *gorm.DB, codes []string) ([]model.Parameter, error) {
	codes = sortedUniqueStrings(codes)
	if len(codes) == 0 {
		return nil, nil
	}
	var rows []model.Parameter
	q := s.lockQuery(tx).Where("param_code IN ? AND deleted_at IS NULL", codes).Order("param_code asc")
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// lockSensors locks every requested sensor row in ascending id order.
func (s *Service) lockSensors(tx *gorm.DB, ids []model.ID) ([]model.Sensor, error) {
	ids = sortedUniqueIDs(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []model.Sensor
	q := s.lockQuery(tx).Where("id IN ? AND deleted_at IS NULL", ids).Order("id asc")
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// lockPoint takes the point row lock used by threshold writes and point
// deletion. The deleted_at predicate is mandatory: a threshold update racing a
// point soft delete must never write thresholds back to a deleted point.
func (s *Service) lockPoint(tx *gorm.DB, id model.ID) (model.Point, error) {
	var pt model.Point
	q := s.lockQuery(tx).Where("id = ? AND deleted_at IS NULL", id)
	if err := q.First(&pt).Error; err != nil {
		return model.Point{}, err
	}
	return pt, nil
}

// sensorInScope applies the same visibility rule as applySensorScope to an
// already locked sensor row: NULL org_id is an ADMIN-only global pool row.
func sensorInScope(sn model.Sensor, sc Scope) bool {
	if sc.All {
		return true
	}
	return sn.OrgID != nil && sc.Contains(*sn.OrgID)
}

func sortedUniqueIDs(ids []model.ID) []model.ID {
	seen := make(map[model.ID]bool, len(ids))
	out := make([]model.ID, 0, len(ids))
	for _, id := range ids {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func sortedUniqueStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}
