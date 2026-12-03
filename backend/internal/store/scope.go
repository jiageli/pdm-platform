package store

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// OrgDescendantIDs returns the closed set of an organization and all of its
// descendants using org_closure. Results are cached in Redis for five minutes.
func (s *Store) OrgDescendantIDs(ctx context.Context, orgID model.ID) ([]model.ID, error) {
	key := "pdm:org:closure:" + orgID.String()
	if s.Cache != nil {
		if raw, err := s.Cache.Get(ctx, key); err == nil && raw != "" {
			ids := make([]model.ID, 0)
			for _, part := range splitCSV(raw) {
				if id, err := model.ParseID(part); err == nil {
					ids = append(ids, id)
				}
			}
			if len(ids) > 0 {
				return ids, nil
			}
		} else if err != nil && err != redis.Nil {
			s.log.Warn("org closure cache read failed; falling back to database", "error", err.Error())
		}
	}
	var ids []model.ID
	if err := s.DB.WithContext(ctx).Model(&model.OrgClosure{}).
		Where("ancestor_id = ?", orgID).Order("depth asc").Pluck("descendant_id", &ids).Error; err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		ids = []model.ID{orgID}
	}
	if s.Cache != nil {
		parts := make([]string, 0, len(ids))
		for _, id := range ids {
			parts = append(parts, id.String())
		}
		if err := s.Cache.Set(ctx, key, joinCSV(parts), 5*time.Minute); err != nil {
			s.log.Warn("org closure cache write failed", "error", err.Error())
		}
	}
	return ids, nil
}

func splitCSV(s string) []string {
	out := make([]string, 0)
	cur := ""
	for _, r := range s {
		if r == ',' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func joinCSV(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ","
		}
		out += p
	}
	return out
}
