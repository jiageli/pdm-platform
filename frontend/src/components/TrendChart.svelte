<script lang="ts">
  import type { Threshold } from '../api/types'
  import { thresholdLevelLabels } from '../utils/format'

  export interface TrendSeries {
    name: string
    data: Array<{ time: string; value: number }>
  }

  let {
    title = '趋势图',
    subtitle = '',
    series = [],
    thresholds = [],
    height = 260,
    loading = false,
    emptyTitle = '暂无时序数据',
    emptyHint = 'P0-B 接入 1Hz 时序后展示趋势；P0-A 仅保留图表容器与阈值线契约。'
  }: {
    title?: string
    subtitle?: string
    series?: TrendSeries[]
    thresholds?: Threshold[]
    height?: number
    loading?: boolean
    emptyTitle?: string
    emptyHint?: string
  } = $props()

  let container = $state<HTMLDivElement | null>(null)
  let chart: import('echarts').ECharts | null = null
  let failed = $state(false)

  const hasData = $derived(series.some((item) => (item.data?.length ?? 0) > 0))
  const colors = ['#0f8f8a', '#2563eb', '#b7791f', '#7c3aed']
  const thresholdColors: Record<string, string> = {
    WARNING: '#d69e2e',
    ALARM: '#dd6b20',
    CRITICAL: '#c53030',
    STOP: '#742a2a'
  }

  $effect(() => {
    if (!hasData || !container) return
    let cancelled = false
    const target = container
    const option = {
      color: colors,
      tooltip: { trigger: 'axis' },
      legend: { bottom: 0, textStyle: { fontSize: 11 } },
      grid: { left: 46, right: 22, top: 20, bottom: 44 },
      xAxis: {
        type: 'time',
        axisLabel: { fontSize: 10, color: '#8492a6' },
        axisLine: { lineStyle: { color: '#dbe3ee' } },
        splitLine: { show: false }
      },
      yAxis: {
        type: 'value',
        axisLabel: { fontSize: 10, color: '#8492a6' },
        splitLine: { lineStyle: { color: '#edf1f7' } }
      },
      series: series.map((item) => ({
        name: item.name,
        type: 'line',
        showSymbol: false,
        smooth: true,
        data: item.data.map((point) => [point.time, point.value]),
        markLine:
          thresholds.length > 0
            ? {
                silent: true,
                symbol: 'none',
                label: { fontSize: 10, formatter: '{b}' },
                data: thresholds.map((threshold) => ({
                  name: `${thresholdLevelLabels[threshold.level]} ${threshold.value}`,
                  yAxis: threshold.value,
                  lineStyle: { color: thresholdColors[threshold.level] || '#999', type: 'dashed' }
                }))
              }
            : undefined
      }))
    }

    import('echarts')
      .then((echarts) => {
        if (cancelled || !target) return
        chart = echarts.init(target)
        chart.setOption(option, true)
        chart.resize()
      })
      .catch(() => {
        if (!cancelled) failed = true
      })

    const onResize = (): void => chart?.resize()
    window.addEventListener('resize', onResize)
    return () => {
      cancelled = true
      window.removeEventListener('resize', onResize)
      try {
        chart?.dispose()
      } catch {
        /* jsdom 无 canvas 时 dispose 可能抛错；真实浏览器不受影响 */
      }
      chart = null
    }
  })
</script>

<section class="card chart-card">
  <header class="card-header">
    <div>
      <div class="card-title">{title}</div>
      {#if subtitle}<div class="card-subtle" style="margin-top:3px">{subtitle}</div>{/if}
    </div>
    {#if thresholds.length}
      <div class="threshold-chips">
        {#each thresholds as threshold (threshold.level)}
          <span class="threshold-chip">
            {thresholdLevelLabels[threshold.level]} <strong>{threshold.value}</strong>
          </span>
        {/each}
      </div>
    {/if}
  </header>
  {#if loading}
    <div class="card-pad" aria-busy="true">
      <div class="skeleton" style={`height:${height - 40}px`}></div>
    </div>
  {:else if !hasData}
    <div class="chart-empty" data-testid="trend-empty">
      <div class="chart-empty-icon" aria-hidden="true">⌁</div>
      <strong>{emptyTitle}</strong>
      <span style="max-width:420px;text-align:center;line-height:1.6">{emptyHint}</span>
      {#if thresholds.length}
        <span class="cell-muted">阈值线已就绪：{thresholds.length} 级</span>
      {/if}
    </div>
  {:else if failed}
    <div class="state-block">
      <div class="state-title">图表组件加载失败</div>
      <p class="state-desc">趋势数据已返回，但 ECharts 未成功初始化，请刷新页面重试。</p>
    </div>
  {:else}
    <div class="chart-canvas" bind:this={container} style={`height:${height}px`} data-testid="trend-canvas"></div>
  {/if}
</section>
