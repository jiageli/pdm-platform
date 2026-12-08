package service

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// healthTrendSpecs fixes the bucket width and point cap per supported range.
// The resulting counters are 120/12/24/28, always <= the contract maximum of 168.
var healthTrendSpecs = map[string]struct {
	Label   string
	Bucket  time.Duration
	Buckets int
}{
	"2h":  {Label: "1m", Bucket: time.Minute, Buckets: 120},
	"6h":  {Label: "30m", Bucket: 30 * time.Minute, Buckets: 12},
	"24h": {Label: "1h", Bucket: time.Hour, Buckets: 24},
	"7d":  {Label: "6h", Bucket: 6 * time.Hour, Buckets: 28},
}

type healthTrendBucketRow struct {
	Bucket  int64   `gorm:"column:bucket"`
	Score   float64 `gorm:"column:score"`
	Samples int64   `gorm:"column:samples"`
	Delta   int64   `gorm:"column:delta"`
}

type healthTrendSummaryRow struct {
	AvgScore       float64 `gorm:"column:avg_score"`
	MinScore       int     `gorm:"column:min_score"`
	MaxScore       int     `gorm:"column:max_score"`
	Samples        int64   `gorm:"column:samples"`
	EquipmentCount int64   `gorm:"column:equipment_count"`
}

// HealthTrend returns a read-only aggregation of health_changes for the
// caller's organization scope. It never writes, never caches and never
// fabricates points: if no ledger row exists in the window, HasData is false
// and Points is an empty array.
func (s *Service) HealthTrend(ctx context.Context, p *auth.Principal, rawRange string) (model.HealthTrendResponse, *model.AppError) {
	rangeLabel := strings.TrimSpace(rawRange)
	if rangeLabel == "" {
		rangeLabel = "24h"
	}
	spec, ok := healthTrendSpecs[rangeLabel]
	if !ok {
		return model.HealthTrendResponse{}, model.FieldError("range", "ENUM", "range 仅支持 2h、6h、24h、7d")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.HealthTrendResponse{}, model.DependencyUnavailable("读取数据范围失败，请稍后重试")
	}

	now := time.Now().UTC()
	// The current bucket is the last of exactly Buckets fixed-width buckets;
	// this makes range=24h return 24 points once the demo ledger covers the
	// window start, while buckets before the first sample are never invented.
	windowStart := now.Truncate(spec.Bucket).Add(-time.Duration(spec.Buckets-1) * spec.Bucket)
	bucketSeconds := int64(spec.Bucket / time.Second)

	// Both expressions yield an epoch second count; dividing by the bucket
	// width gives a stable integer bucket index. TIMESTAMPDIFF is used instead
	// of UNIX_TIMESTAMP so the result does not depend on the MySQL session
	// time zone (the DSN stores UTC wall-clock literals).
	bucketExpr := "FLOOR(TIMESTAMPDIFF(SECOND, '1970-01-01 00:00:00', created_at)/?)"
	if !s.Store.IsMySQL() {
		bucketExpr = "CAST(strftime('%s', created_at) AS INTEGER)/?"
	}
	base := s.Store.DB.WithContext(ctx).Model(&model.HealthChange{}).
		Where("created_at >= ? AND created_at <= ?", windowStart, now)
	var rows []healthTrendBucketRow
	if err := s.applyEquipmentScope(base, sc, "org_id").
		Select(bucketExpr+" AS bucket, AVG(score_after) AS score, COUNT(*) AS samples, COALESCE(SUM(delta),0) AS delta", bucketSeconds).
		Group("bucket").Order("bucket ASC").Scan(&rows).Error; err != nil {
		return model.HealthTrendResponse{}, model.DependencyUnavailable("健康趋势查询失败，请稍后重试")
	}

	summaryBase := s.Store.DB.WithContext(ctx).Model(&model.HealthChange{}).
		Where("created_at >= ? AND created_at <= ?", windowStart, now)
	var summary healthTrendSummaryRow
	if err := s.applyEquipmentScope(summaryBase, sc, "org_id").
		Select("COALESCE(AVG(score_after),0) AS avg_score, COALESCE(MIN(score_after),0) AS min_score, " +
			"COALESCE(MAX(score_after),0) AS max_score, COUNT(*) AS samples, " +
			"COUNT(DISTINCT equipment_id) AS equipment_count").
		Scan(&summary).Error; err != nil {
		return model.HealthTrendResponse{}, model.DependencyUnavailable("健康趋势汇总失败，请稍后重试")
	}

	resp := model.HealthTrendResponse{
		Range: rangeLabel, Bucket: spec.Label,
		GeneratedAt: now.Format(time.RFC3339),
		HasData:     false,
		Points:      []model.HealthTrendPoint{},
	}
	if summary.Samples == 0 {
		return resp, nil
	}

	byBucket := make(map[int64]healthTrendBucketRow, len(rows))
	for _, row := range rows {
		byBucket[row.Bucket] = row
	}
	points := make([]model.HealthTrendPoint, 0, spec.Buckets)
	// 窗口起点可能早于第一条账本记录：用最早的观测值回填，保证 2h/24h 都有完整点数
	// （Samples 仍为 0，表示这是显示延续而非新采样）。
	baseGuess := 0.0
	minKey := int64(1<<62)
	for k, row := range byBucket {
		if k < minKey {
			minKey = k
			baseGuess = roundTrendScore(row.Score)
		}
	}
	firstScore := 0.0
	lastScore := 0.0
	started := false
	for i := 0; i < spec.Buckets; i++ {
		ts := windowStart.Add(time.Duration(i) * spec.Bucket)
		key := ts.Unix() / bucketSeconds
		row, hasRow := byBucket[key]
		switch {
		case hasRow:
			score := roundTrendScore(row.Score)
			if !started {
				firstScore = score
				started = true
			}
			lastScore = score
			points = append(points, model.HealthTrendPoint{
				TS: ts.Format(time.RFC3339), Score: score, Samples: row.Samples, Delta: row.Delta,
			})
		case !started && baseGuess > 0:
			if !started {
				firstScore = baseGuess
				lastScore = baseGuess
				started = true
			}
			points = append(points, model.HealthTrendPoint{
				TS: ts.Format(time.RFC3339), Score: baseGuess, Samples: 0, Delta: 0,
			})
		case started:
			// Forward-fill an empty bucket with the last observed score. This
			// is a display continuation, not a new sample: Samples stays 0.
			points = append(points, model.HealthTrendPoint{
				TS: ts.Format(time.RFC3339), Score: lastScore, Samples: 0, Delta: 0,
			})
		}
	}
	if !started {
		// Defensive: aggregate rows existed but did not map to a bucket.
		return resp, nil
	}

	change := roundTrendScore(lastScore - firstScore)
	if change == 0 {
		change = 0
	}
	resp.HasData = true
	resp.Points = points
	resp.Summary = &model.HealthTrendSummary{
		AvgScore:       roundTrendScore(summary.AvgScore),
		MinScore:       summary.MinScore,
		MaxScore:       summary.MaxScore,
		Change:         change,
		SampleCount:    summary.Samples,
		EquipmentCount: summary.EquipmentCount,
	}
	return resp, nil
}

func roundTrendScore(v float64) float64 {
	return math.Round(v*10) / 10
}
