<script lang="ts">
  export interface SparkPoint {
    time: string
    value: number
  }

  let {
    points = [],
    label = '近 24 小时走势',
    height = 32
  }: { points?: SparkPoint[]; label?: string; height?: number } = $props()

  const valid = $derived(points.filter((point) => Number.isFinite(point.value)))
  const hasData = $derived(valid.length >= 2)
  const min = $derived(hasData ? Math.min(...valid.map((point) => point.value)) : 0)
  const max = $derived(hasData ? Math.max(...valid.map((point) => point.value)) : 1)
  const span = $derived(Math.max(1, max - min))
  const path = $derived(
    valid
      .map((point, index) => {
        const x = valid.length === 1 ? 0 : (index / (valid.length - 1)) * 100
        const y = 28 - ((point.value - min) / span) * 24
        return `${index === 0 ? 'M' : 'L'}${x.toFixed(1)},${y.toFixed(1)}`
      })
      .join(' ')
  )
</script>

{#if hasData}
  <svg
    class="sparkline"
    viewBox="0 0 100 32"
    preserveAspectRatio="none"
    style={`height:${height}px`}
    role="img"
    aria-label={`${label}：${valid[0].value} 至 ${valid[valid.length - 1].value}`}
    data-testid="sparkline"
  >
    <path class="sparkline-area" d={`${path} L100,32 L0,32 Z`}></path>
    <path class="sparkline-line" d={path}></path>
  </svg>
{:else}
  <div class="sparkline-empty" data-testid="sparkline-empty">暂无历史数据</div>
{/if}
