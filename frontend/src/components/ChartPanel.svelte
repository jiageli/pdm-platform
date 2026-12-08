<script lang="ts">
  import type { Snippet } from 'svelte'
  import ErrorState from './ErrorState.svelte'

  export interface ChartClickParams {
    dataIndex?: number
    name?: string
    seriesName?: string
  }

  export interface ChartPanelProps {
    title: string
    subtitle?: string
    option: Record<string, unknown> | null
    height?: number
    loading?: boolean
    error?: unknown
    empty?: boolean
    emptyTitle?: string
    emptyHint?: string
    ariaLabel?: string
    summary?: string
    onretry?: () => void
  }

  let {
    title,
    subtitle = '',
    option,
    height = 260,
    loading = false,
    error = null,
    empty = false,
    emptyTitle = '暂无历史数据',
    emptyHint = '有数据后自动展示；不使用当前值补点或绘制假线。',
    ariaLabel = '',
    summary = '',
    actions,
    onretry,
    onpointclick
  }: ChartPanelProps & { actions?: Snippet; onpointclick?: (params: ChartClickParams) => void } = $props()

  let container = $state<HTMLDivElement | null>(null)
  let chart: import('echarts').ECharts | null = null
  let failed = $state(false)

  $effect(() => {
    if (loading || error || empty || !option || !container) {
      // loading/empty/error 切换后 DOM 会被卸载重挂，旧实例指向已脱离的节点，
      // 必须销毁，否则下次初始化会复用失效实例导致空图。
      try { chart?.dispose() } catch { /* 忽略销毁异常 */ }
      chart = null
      return
    }
    const target = container
    const nextOption = option
    let cancelled = false
    failed = false

    import('echarts')
      .then((module) => {
        if (cancelled || !target) return
        const echarts = ('default' in module ? (module as unknown as { default: typeof import('echarts') }).default : module) as typeof import('echarts')
        const instance = chart ?? echarts.init(target)
        chart = instance
        instance.setOption(nextOption, true)
        instance.resize()
        const clickable = instance as unknown as {
          off?: (event: string) => void
          on?: (event: string, handler: (params: ChartClickParams) => void) => void
        }
        if (onpointclick && typeof clickable.on === 'function') {
          clickable.off?.('click')
          clickable.on('click', (params) => onpointclick(params))
        }
      })
      .catch((error) => {
        if (!cancelled) {
          failed = true
          console.error('图表初始化失败', error)
        }
      })

    const onResize = (): void => chart?.resize()
    window.addEventListener('resize', onResize)
    return () => {
      cancelled = true
      window.removeEventListener('resize', onResize)
    }
  })

  $effect(() => {
    return () => {
      try {
        chart?.dispose()
      } catch {
        /* jsdom 无 canvas 时 dispose 可能抛错；真实浏览器不受影响 */
      }
      chart = null
    }
  })
</script>

<section class="card chart-card" data-testid="chart-panel" aria-label={ariaLabel || title}>
  <header class="card-header">
    <div>
      <div class="card-title">{title}</div>
      {#if subtitle}<div class="card-subtle chart-subtitle">{subtitle}</div>{/if}
    </div>
    {#if summary || actions}
      <div class="chart-header-actions">
        {#if summary}<span class="chart-summary">{summary}</span>{/if}
        {#if actions}{@render actions()}{/if}
      </div>
    {/if}
  </header>
  {#if loading}
    <div class="card-pad" aria-busy="true">
      <div class="skeleton chart-skeleton" style={`height:${Math.max(160, height - 48)}px`}></div>
    </div>
  {:else if error}
    <div class="card-pad">
      <ErrorState {error} title={`${title}加载失败`} {onretry} />
    </div>
  {:else if empty || !option}
    <div class="chart-empty" data-testid="chart-empty">
      <div class="chart-empty-icon" aria-hidden="true">⌁</div>
      <strong>{emptyTitle}</strong>
      <span class="chart-empty-hint">{emptyHint}</span>
    </div>
  {:else if failed}
    <div class="state-block" data-testid="chart-failed">
      <div class="state-title">图表组件加载失败</div>
      <p class="state-desc">数据已返回，但图表未成功初始化，请刷新页面重试。</p>
    </div>
  {:else}
    <div
      class="chart-canvas"
      bind:this={container}
      style={`height:${height}px`}
      data-testid="chart-canvas"
      role="img"
      aria-label={ariaLabel || `${title}图表`}
    ></div>
  {/if}
</section>
