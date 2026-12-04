import type { SeriesRange } from '../api/types'

/**
 * P0-B/P0-3 趋势桶上限：服务端 CapSamples 保留最新 N 桶（尾部截断）。
 * 24 h × 1 min = 1440 桶、7 d × 5 min = 2016 桶，均超过默认 1200；
 * 因此页面按范围显式传入上限，避免默认路径丢失最新数据。
 * 上限与 openapi.yaml `maxPoints`（1～5000）一致。
 */
export const SERIES_MAX_POINTS: Record<SeriesRange, number> = {
  '1h': 1200,
  '24h': 1500,
  '7d': 2100
}

export function seriesMaxPoints(range: SeriesRange): number {
  return SERIES_MAX_POINTS[range] ?? 1200
}
