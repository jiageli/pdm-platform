<script lang="ts">
  import { onMount } from 'svelte'
  import { listAlarms } from '../api/alarms'
  import { getMonitorOverview, listMonitorDevices } from '../api/monitor'
  import { getHealthTrend, getStatsOverview } from '../api/stats'
  import type {
    Alarm,
    HealthTrendResponse,
    MonitorDevice,
    MonitorOverview,
    StatsOverview
  } from '../api/types'
  import ChartPanel from '../components/ChartPanel.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Sparkline from '../components/Sparkline.svelte'
  import { navigate } from '../router'
  import { auth, can } from '../stores/auth'
  import {
    ALARM_LEVELS,
    alarmLevelDistribution,
    alarmPeak,
    alarmTrendHasData,
    buildAlarmTrend,
    healthAlarmOverlay,
    healthTrendPoints,
    healthTrendSummary,
    topAbnormalDevices,
    trendStats
  } from '../utils/chartData'
  import {
    alarmLevelClass,
    alarmLevelLabels,
    alarmTypeLabels,
    equipmentStatusLabels,
    formatDateTime,
    formatRelativeTime,
    healthScoreClass,
    healthStatusLabels,
    toDateTimeInput
  } from '../utils/format'

  type HealthRange = '2h' | '24h'
  const POLL_MS = 3000
  const HEALTH_POLL_MS = 30_000
  const TREND_HOURS = 24

  let stats = $state<StatsOverview | null>(null)
  let overview = $state<MonitorOverview | null>(null)
  let healthTrend = $state<HealthTrendResponse | null>(null)
  let healthRange = $state<HealthRange>('24h')
  let healthLoading = $state(false)
  let healthSeq = 0
  let trendError = $state<unknown>(null)
  let alarmWindow = $state<Alarm[]>([])
  let alarmError = $state<unknown>(null)
  let devices = $state<MonitorDevice[]>([])
  let devicesError = $state<unknown>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let monitorError = $state<unknown>(null)
  let chartsLoading = $state(false)
  let pollId: ReturnType<typeof setInterval> | null = null
  let healthPollId: ReturnType<typeof setInterval> | null = null

  async function loadAlarmWindow(): Promise<Alarm[]> {
    const to = new Date()
    const from = new Date(to.getTime() - TREND_HOURS * 3600 * 1000)
    const items: Alarm[] = []
    for (let page = 1; page <= 3; page += 1) {
      const result = await listAlarms({
        from: from.toISOString(),
        to: to.toISOString(),
        page,
        size: 200
      })
      items.push(...result.items)
      if (items.length >= result.total || result.items.length === 0) break
    }
    return items
  }

  async function loadHealth(): Promise<void> {
    if (!can('monitor:read')) return
    const seq = ++healthSeq
    healthLoading = true
    try {
      const value = await getHealthTrend(healthRange)
      if (seq !== healthSeq) return
      healthTrend = value
      trendError = null
    } catch (err) {
      if (seq !== healthSeq) return
      healthTrend = null
      trendError = err
    } finally {
      if (seq === healthSeq) healthLoading = false
    }
  }

  async function changeHealthRange(next: HealthRange): Promise<void> {
    if (healthRange === next) return
    healthRange = next
    await loadHealth()
  }

  async function loadCharts(): Promise<void> {
    if (!can('monitor:read')) return
    chartsLoading = true
    await Promise.all([
      loadHealth(),
      loadAlarmWindow()
        .then((value) => {
          alarmWindow = value
          alarmError = null
        })
        .catch((err) => {
          alarmWindow = []
          alarmError = err
        }),
      listMonitorDevices({ page: 1, size: 200 })
        .then((value) => {
          devices = value.items
          devicesError = null
        })
        .catch((err) => {
          devices = []
          devicesError = err
        })
    ])
    chartsLoading = false
  }

  async function load(): Promise<void> {
    loading = true
    error = null
    try {
      stats = await getStatsOverview()
    } catch (err) {
      error = err
    } finally {
      loading = false
    }
    if (can('monitor:read')) {
      await refreshMonitor()
      await loadCharts()
    }
  }

  async function refreshMonitor(): Promise<void> {
    try {
      const next = await getMonitorOverview()
      overview = next
      monitorError = null
    } catch (err) {
      monitorError = err
    }
  }

  onMount(() => {
    void load()
    pollId = setInterval(() => {
      if (typeof document !== 'undefined' && document.hidden) return
      if (can('monitor:read')) void refreshMonitor()
    }, POLL_MS)
    healthPollId = setInterval(() => {
      if (typeof document !== 'undefined' && document.hidden) return
      if (healthRange === '2h' && can('monitor:read')) void loadHealth()
    }, HEALTH_POLL_MS)
    return () => {
      if (pollId) clearInterval(pollId)
      if (healthPollId) clearInterval(healthPollId)
      pollId = null
      healthPollId = null
    }
  })

  let aiQuestion = $state('')
  const aiSuggestions = ['轴承温度持续升高怎么处理？', '振动超标有哪些常见原因？', '如何制定停机检修计划？']

  const devicesById = $derived(new Map(devices.map((device) => [device.id, device])))
  const bootRate = $derived(
    overview && overview.deviceTotal > 0 ? Math.round((overview.onlineCount / overview.deviceTotal) * 100) : 0
  )
  const healthCounts = $derived({
    SEVERE_FAULT: devices.filter((device) => device.healthStatus === 'SEVERE_FAULT').length,
    FAULT: devices.filter((device) => device.healthStatus === 'FAULT').length,
    SUB_HEALTHY: devices.filter((device) => device.healthStatus === 'SUB_HEALTHY').length,
    HEALTHY: devices.filter((device) => device.healthStatus === 'HEALTHY').length
  })
  const healthTotal = $derived(
    healthCounts.SEVERE_FAULT + healthCounts.FAULT + healthCounts.SUB_HEALTHY + healthCounts.HEALTHY
  )
  const healthRing = $derived.by(() => {
    if (healthTotal === 0) return 'conic-gradient(#e2e8f0 0 100%)'
    const severe = (healthCounts.SEVERE_FAULT / healthTotal) * 100
    const fault = severe + (healthCounts.FAULT / healthTotal) * 100
    const sub = fault + (healthCounts.SUB_HEALTHY / healthTotal) * 100
    return `conic-gradient(#dc2626 0 ${severe}%, #d97706 ${severe}% ${fault}%, #f59e0b ${fault}% ${sub}%, #2563eb ${sub}% 100%)`
  })
  const pendingAlarms = $derived(alarmWindow.filter((alarm) => alarm.status === 'OPEN').slice(0, 6))
  const monitorCards = $derived(devices.slice(0, 4))

  function askDashboard(): void {
    navigate('/ai/qa')
    aiQuestion = ''
  }

  const quickLinks = $derived(
    [
      { path: '/monitor', icon: '◉', title: '在线监测', desc: '在线状态、健康分与告警标识', permission: 'monitor:read' },
      { path: '/alarms', icon: '⚠', title: '告警中心', desc: '四级告警筛选、趋势与处理', permission: 'alarm:read' },
      { path: '/faults', icon: '⚑', title: '故障清单', desc: '告警转故障、置信度与状态机', permission: 'fault:read' },
      { path: '/hazards', icon: '⚐', title: '隐患清单', desc: '上报、整改与关闭', permission: 'hazard:read' },
      { path: '/workorders', icon: '☑', title: '工单中心', desc: '派工、处理、完成与关闭', permission: 'workorder:read' },
      { path: '/ai/qa', icon: '✦', title: '智能问答', desc: '知识库引用、反馈与重生成', permission: 'ai:ask' },
      { path: '/knowledge', icon: '▤', title: '知识库', desc: '文档入库与检索', permission: 'knowledge:read' },
      { path: '/equipments', icon: '⚙', title: '设备台账', desc: '按组织范围查看与维护设备', permission: 'equipment:read' },
      { path: '/parameters', icon: '≡', title: '参数库', desc: '参数、单位与关联型号', permission: 'parameter:read' },
      { path: '/sensors', icon: '◎', title: '传感器', desc: '绑定测点与参数', permission: 'sensor:read' },
      { path: '/audits', icon: '☰', title: '审计日志', desc: '操作留痕与前后值', permission: 'audit:read' },
      { path: '/integration', icon: '⇄', title: '系统管理', desc: '集成与运行环境', permission: 'integration:read' }
    ].filter((item) => can(item.permission))
  )

  const freshness = $derived(
    overview?.generatedAt
      ? `${formatDateTime(overview.generatedAt)} · ${formatRelativeTime(overview.generatedAt)}`
      : '—'
  )

  const trendPoints = $derived(healthTrendPoints(healthTrend))
  const trend = $derived(trendStats(trendPoints))
  const healthWindowLabel = $derived(healthRange === '2h' ? '近 2 小时' : '近 24 小时')
  const healthAxisLabels = $derived(
    trendPoints.map((point) =>
      new Date(point.ts).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
    )
  )
  const healthAlarms = $derived.by(() => {
    if (trendPoints.length === 0) return []
    const start = new Date(trendPoints[0].ts).getTime()
    const end = new Date(trendPoints[trendPoints.length - 1].ts).getTime()
    return alarmWindow.filter((alarm) => {
      const at = new Date(alarm.firstTs || alarm.lastTs).getTime()
      return Number.isFinite(at) && at >= start && at <= end
    })
  })
  const healthOverlay = $derived(
    healthAlarmOverlay(trendPoints, healthAxisLabels, healthAlarms)
  )
  const summaryText = $derived.by(() => {
    const base = healthTrendSummary(healthTrend, healthWindowLabel)
    if (healthOverlay.markerCount === 0) return base
    return `${base}；叠加告警点 ${healthOverlay.markerCount} 个、告警区间 ${healthOverlay.areaCount} 段`
  })
  const healthSpark = $derived(trendPoints.map((point) => ({ time: point.ts, value: point.score })))

  const alarmBuckets = $derived(buildAlarmTrend(alarmWindow))
  const alarmPeakPoint = $derived(alarmPeak(alarmBuckets))
  const alarmHasData = $derived(alarmTrendHasData(alarmBuckets))
  const alarmDistribution = $derived(alarmLevelDistribution(alarmWindow))
  const alarmSpark = $derived(
    alarmBuckets.length >= 2 ? alarmBuckets.map((bucket) => ({ time: bucket.key, value: bucket.total })) : []
  )

  const abnormal = $derived(topAbnormalDevices(devices))

  function drillAlarmTrend(params: { dataIndex?: number }): void {
    const bucket = alarmBuckets[params.dataIndex ?? -1]
    if (!bucket) return
    const from = new Date(bucket.key)
    const to = new Date(from.getTime() + 3600 * 1000)
    navigate(`/alarms?from=${encodeURIComponent(toDateTimeInput(from.toISOString()))}&to=${encodeURIComponent(toDateTimeInput(to.toISOString()))}`)
  }

  const healthOption = $derived.by(() => {
    if (trendPoints.length === 0) return null
    const line: Record<string, unknown> = {
      name: '健康均值',
      type: 'line',
      smooth: true,
      showSymbol: false,
      data: trendPoints.map((point) => point.score),
      lineStyle: { width: 2, color: '#2563eb' },
      areaStyle: { color: 'rgba(37, 99, 235, 0.12)' },
      markLine: {
        silent: true,
        symbol: 'none',
        label: { fontSize: 10, color: '#6b7280', formatter: '{b}' },
        data: [
          { name: '健康 90', yAxis: 90, lineStyle: { color: '#16a34a', type: 'dashed' } },
          { name: '亚健康 70', yAxis: 70, lineStyle: { color: '#d97706', type: 'dashed' } },
          { name: '故障 60', yAxis: 60, lineStyle: { color: '#dc2626', type: 'dashed' } }
        ]
      }
    }
    if (healthOverlay.areas.length > 0) {
      line.markArea = {
        silent: true,
        itemStyle: { color: 'rgba(220, 38, 38, 0.08)' },
        label: {
          show: healthOverlay.areaCount <= 2,
          position: 'insideTop',
          fontSize: 10,
          color: '#b91c1c',
          formatter: '告警区间'
        },
        data: healthOverlay.areas
      }
    }
    if (healthOverlay.points.length > 0) {
      line.markPoint = {
        symbol: 'pin',
        symbolSize: 30,
        itemStyle: { color: '#dc2626' },
        label: { fontSize: 10, color: '#ffffff', formatter: '{c}' },
        tooltip: { formatter: '告警 {b}：累计 {c} 次' },
        data: healthOverlay.points
      }
    }
    return {
      grid: { left: 46, right: 20, top: 18, bottom: 28 },
      tooltip: { trigger: 'axis', confine: true, appendToBody: false },
      xAxis: {
        type: 'category',
        boundaryGap: false,
        data: healthAxisLabels,
        axisLabel: { color: '#6b7280', fontSize: 12, interval: healthRange === '2h' ? 9 : 3 },
        axisLine: { lineStyle: { color: '#e5e7eb' } }
      },
      yAxis: {
        type: 'value',
        min: 0,
        max: 100,
        axisLabel: { color: '#6b7280', fontSize: 12 },
        splitLine: { lineStyle: { color: '#e5e7eb', type: 'dashed' } }
      },
      series: [line]
    }
  })

  const alarmOption = $derived.by(() => {
    if (!alarmHasData) return null
    return {
      grid: { left: 42, right: 16, top: 16, bottom: 48 },
      tooltip: { trigger: 'axis', confine: true, appendToBody: false },
      legend: { bottom: 0, left: 0, itemGap: 14, textStyle: { fontSize: 12, color: '#6b7280' } },
      xAxis: {
        type: 'category',
        data: alarmBuckets.map((bucket) => bucket.label),
        axisLabel: { color: '#6b7280', fontSize: 12, interval: 3 },
        axisLine: { lineStyle: { color: '#e5e7eb' } }
      },
      yAxis: {
        type: 'value',
        minInterval: 1,
        axisLabel: { color: '#6b7280', fontSize: 12 },
        splitLine: { lineStyle: { color: '#e5e7eb', type: 'dashed' } }
      },
      series: ALARM_LEVELS.map((level, index) => ({
        name: alarmLevelLabels[level],
        type: 'bar',
        stack: 'alarm',
        barMaxWidth: 18,
        data: alarmBuckets.map((bucket) => bucket[level]),
        itemStyle: {
          color:
            level === 'WARNING'
              ? '#d97706'
              : level === 'ALARM'
                ? '#dc2626'
                : level === 'CRITICAL'
                  ? '#7c3aed'
                  : '#6b7280'
        },
        ...(index === 0 && alarmPeakPoint
          ? {
              markPoint: {
                symbol: 'pin',
                symbolSize: 42,
                itemStyle: { color: '#b91c1c' },
                label: { fontSize: 10, color: '#ffffff', position: 'top', formatter: '峰值 {c}' },
                data: [{ name: '峰值时段', coord: [alarmPeakPoint.label, alarmPeakPoint.total], value: alarmPeakPoint.total }]
              }
            }
          : {})
      }))
    }
  })

  const abnormalOption = $derived(
    abnormal.length === 0
      ? null
      : {
          grid: { left: 132, right: 32, top: 12, bottom: 24 },
          tooltip: {
            trigger: 'axis',
            axisPointer: { type: 'shadow' },
            formatter: (params: Array<{ dataIndex: number }>) => {
              const item = abnormal[params[0]?.dataIndex ?? -1]
              if (!item) return ''
              return `${item.name}<br/>未处理告警：${item.openAlarmCount} 条<br/>健康分：${item.healthScore}`
            }
          },
          xAxis: {
            type: 'value',
            minInterval: 1,
            axisLabel: { color: '#6b7280', fontSize: 12 },
            splitLine: { lineStyle: { color: '#e5e7eb', type: 'dashed' } }
          },
          yAxis: {
            type: 'category',
            inverse: true,
            data: abnormal.map((device) => `${device.name} · 健康 ${device.healthScore}`),
            axisLabel: { color: '#374151', fontSize: 12 },
            axisLine: { show: false }
          },
          series: [
            {
              name: '未处理告警',
              type: 'bar',
              barMaxWidth: 16,
              data: abnormal.map((device) => device.openAlarmCount),
              label: { show: true, position: 'right', fontSize: 12, color: '#374151' },
              itemStyle: { color: '#dc2626', borderRadius: [0, 6, 6, 0] }
            }
          ]
        }
  )
</script>

<PageHeader
  title="运行总览"
  subtitle={`欢迎，${$auth.user?.displayName || '用户'}。近 24 小时运行态势。`}
  eyebrow="总览"
>
  <span class="live-chip" class:live-on={Boolean(overview && !monitorError)}><span class="live-dot" aria-hidden="true"></span>实时刷新</span>
  <button type="button" class="btn btn-sm" onclick={load} disabled={loading}>刷新</button>
  {#if can('equipment:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={() => navigate('/equipments/new')}>新增设备</button>
  {/if}
</PageHeader>

{#snippet healthRangeActions()}
  <div class="range-toggle" role="group" aria-label="健康趋势时间窗">
    <button
      type="button"
      class:active={healthRange === '2h'}
      aria-pressed={healthRange === '2h'}
      data-testid="health-range-2h"
      onclick={() => changeHealthRange('2h')}
    >2 小时</button>
    <button
      type="button"
      class:active={healthRange === '24h'}
      aria-pressed={healthRange === '24h'}
      data-testid="health-range-24h"
      onclick={() => changeHealthRange('24h')}
    >24 小时</button>
  </div>
{/snippet}

{#if loading}
  <LoadingState label="正在汇总主数据与监测概览…" rows={4} />
{:else if error && !stats}
  <div class="card"><ErrorState {error} onretry={load} /></div>
{:else}
  <div class="dashboard-blueprint" data-testid="dashboard-blueprint">
    <div class="blueprint-col">
      <section class="card blueprint-card">
        <header class="card-header"><div class="card-title">设备运行情况</div></header>
        <div class="card-pad blueprint-run">
          <div class="boot-gauge" style={`background:${bootRate > 0 ? `conic-gradient(#2563eb 0 ${bootRate}%, #e2e8f0 ${bootRate}% 100%)` : 'conic-gradient(#e2e8f0 0 100%)'}`}>
            <div class="boot-gauge-inner">
              <strong>{bootRate}%</strong>
              <span>开机率</span>
            </div>
          </div>
          <div class="blueprint-counts">
            <div><span class="dot dot-blue"></span>设备总数 <strong>{overview?.deviceTotal ?? 0} 台</strong></div>
            <div class="blueprint-count-row">
              <span><span class="dot dot-blue"></span>运行 <strong>{overview?.onlineCount ?? 0} 台</strong></span>
              <span><span class="dot dot-gray"></span>停机 <strong>{overview?.offlineCount ?? 0} 台</strong></span>
            </div>
          </div>
        </div>
      </section>

      <section class="card blueprint-card">
        <header class="card-header">
          <div class="card-title">待处理预警</div>
          <button type="button" class="btn-link" onclick={() => navigate('/alarms')}>查看全部</button>
        </header>
        <div class="card-pad">
          {#if pendingAlarms.length === 0}
            <EmptyState icon="✓" title="暂无待处理预警" description="运行平稳，无需立即处理。" />
          {:else}
            <ul class="pending-list">
              {#each pendingAlarms as alarm (alarm.id)}
                <li>
                  <span class="badge {alarmLevelClass(alarm.level)}">{alarmLevelLabels[alarm.level]}</span>
                  <div class="pending-main">
                    <div class="cell-strong">{devicesById.get(alarm.deviceId)?.name || `设备 ${alarm.deviceId}`} · {alarmTypeLabels[alarm.type]}</div>
                    <div class="cell-muted">{formatDateTime(alarm.lastTs)}</div>
                  </div>
                  <button type="button" class="btn-link" onclick={() => navigate(`/alarms?deviceId=${alarm.deviceId}`)}>去处理</button>
                </li>
              {/each}
            </ul>
          {/if}
        </div>
      </section>
    </div>

    <div class="blueprint-col blueprint-main">
      <section class="card blueprint-card">
        <header class="card-header"><div class="card-title">健康度统计</div></header>
        <div class="card-pad blueprint-health">
          <div class="health-matrix">
            <div><span class="dot dot-red"></span>严重故障 <strong>{healthCounts.SEVERE_FAULT} 台</strong></div>
            <div><span class="dot dot-gray"></span>故障 <strong>{healthCounts.FAULT} 台</strong></div>
            <div><span class="dot dot-amber"></span>亚健康 <strong>{healthCounts.SUB_HEALTHY} 台</strong></div>
            <div><span class="dot dot-blue"></span>健康 <strong>{healthCounts.HEALTHY} 台</strong></div>
          </div>
          <div class="health-ring" style={`background:${healthRing}`}>
            <div class="health-ring-inner">
              <strong>{healthTotal}</strong>
              <span>设备总数</span>
            </div>
          </div>
        </div>
      </section>

      <section class="card blueprint-card">
        <header class="card-header">
          <div class="card-title">在线监测</div>
          <button type="button" class="btn-link" onclick={() => navigate('/monitor')}>查看更多 &gt;</button>
        </header>
        <div class="card-pad">
          {#if monitorCards.length === 0}
            <EmptyState icon="◉" title="暂无监测设备" description="接入设备与测点后展示在线状态。" />
          {:else}
            <div class="monitor-mini-grid">
              {#each monitorCards as device (device.id)}
                <button
                  type="button"
                  class="monitor-mini"
                  class:fault={device.healthStatus === 'FAULT' || device.healthStatus === 'SEVERE_FAULT'}
                  onclick={() => navigate(`/monitor/devices/${device.id}`)}
                >
                  <div class="monitor-mini-head">
                    <span class="cell-strong">{device.name}</span>
                    <span class="mini-badges">
                      <span class="badge badge-blue">{equipmentStatusLabels[device.status] || '运行'}</span>
                      {#if device.alarmFlag}<span class="badge {alarmLevelClass(device.highestAlarmLevel)}">{healthStatusLabels[device.healthStatus]}</span>{/if}
                    </span>
                  </div>
                  <div class="monitor-mini-photo" aria-hidden="true">⚙</div>
                  <div class="monitor-mini-foot">健康度 <span class="badge {healthScoreClass(device.healthScore)}">{device.healthScore}%</span></div>
                </button>
              {/each}
            </div>
          {/if}
        </div>
      </section>

      <section class="card blueprint-card">
        <header class="card-header">
          <div class="tabs" style="margin:0;border-bottom:none">
            <button type="button" class="tab active" onclick={() => navigate('/alarms')}>告警清单</button>
            <button type="button" class="tab" onclick={() => navigate('/faults')}>故障清单</button>
            <button type="button" class="tab" onclick={() => navigate('/hazards')}>隐患清单</button>
          </div>
          <button type="button" class="btn-link" onclick={() => navigate('/alarms')}>全部</button>
        </header>
        {#if alarmWindow.length === 0}
          <EmptyState icon="⚠" title="暂无告警" description="当前时间窗内没有告警记录。" />
        {:else}
          <div class="table-wrap">
            <table class="data-table">
              <thead>
                <tr><th>负责人</th><th>设备分类</th><th>设备名称</th><th>告警名称</th><th>告警等级</th><th>告警时间</th><th>处理状态</th><th>操作</th></tr>
              </thead>
              <tbody>
                {#each alarmWindow.slice(0, 5) as alarm (alarm.id)}
                  <tr>
                    <td class="cell-muted">—</td>
                    <td class="cell-muted">—</td>
                    <td>{devicesById.get(alarm.deviceId)?.name || `设备 ${alarm.deviceId}`}</td>
                    <td>{alarmTypeLabels[alarm.type]} · {alarm.paramCode}</td>
                    <td><span class="badge {alarmLevelClass(alarm.level)}">{alarmLevelLabels[alarm.level]}</span></td>
                    <td class="cell-muted">{formatDateTime(alarm.lastTs)}</td>
                    <td><span class="badge {alarm.status === 'HANDLED' ? 'badge-green' : 'badge-amber'}">{alarm.status === 'HANDLED' ? '已处理' : '待处理'}</span></td>
                    <td><button type="button" class="btn-link" onclick={() => navigate(`/alarms?deviceId=${alarm.deviceId}`)}>查看</button></td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
          <div class="blueprint-pager">共 {alarmWindow.length} 条 · 每页 20 条 <button type="button" class="btn-link" onclick={() => navigate('/alarms')}>查看全部</button></div>
        {/if}
      </section>
    </div>

    <div class="blueprint-col">
      <section class="card blueprint-card ai-panel">
        <header class="card-header"><div class="card-title">基于知识库内容问答 · AI 问答</div></header>
        <div class="card-pad">
          <div class="card-subtle" style="margin-bottom:8px">你可以这样问我</div>
          <div class="ai-suggestions">
            {#each aiSuggestions as question (question)}
              <button type="button" class="ai-suggestion" onclick={() => { aiQuestion = question }}>{question}</button>
            {/each}
          </div>
          <div class="ai-input-row">
            <input class="input" bind:value={aiQuestion} placeholder="直接向模型提问" maxlength="200" />
            <button type="button" class="btn btn-sm btn-primary" onclick={askDashboard}>发送</button>
          </div>
          <div class="field-hint">发送后进入智能问答，答案仅来自所选知识库并附引用。</div>
        </div>
      </section>
    </div>
  </div>

  {#if overview}
    <div class="stat-grid" data-testid="dashboard-monitor-cards">
      <div class="stat-card">
        <div class="stat-label"><span aria-hidden="true">⚙</span> 设备总数</div>
        <div class="stat-value">{overview.deviceTotal}</div>
        <div class="stat-foot">在线 {overview.onlineCount} · 离线 {overview.offlineCount}</div>
      </div>
      <div class="stat-card">
        <div class="stat-label"><span aria-hidden="true">⚠</span> 待处理告警</div>
        <div class="stat-value">{overview.openAlarmCount}</div>
        <div class="stat-foot">
          严重/停机 {overview.criticalAlarmCount} 条
          {#if overview.openAlarmCount > 0}<span class="badge badge-red" style="margin-left:4px">需关注</span>{/if}
        </div>
        <Sparkline points={alarmSpark} label="近 24 小时告警走势" />
      </div>
      <div class="stat-card">
        <div class="stat-label"><span aria-hidden="true">♡</span> 健康均值</div>
        <div class="stat-value">{overview.healthAvg.toFixed(1)}</div>
        <div class="stat-foot">处理告警后按规则回补</div>
        <Sparkline points={healthSpark} label="近 24 小时健康度走势" />
      </div>
      <div class="stat-card">
        <div class="stat-label"><span aria-hidden="true">⌁</span> 采集测点</div>
        <div class="stat-value">{overview.pointsTotal}</div>
        <div class="stat-foot">数据更新 {freshness}</div>
      </div>
    </div>
  {:else if stats}
    <div class="stat-grid" data-testid="dashboard-stats">
      {#if stats.equipmentTotal !== undefined}
        <div class="stat-card">
          <div class="stat-label"><span aria-hidden="true">⚙</span> 设备总数</div>
          <div class="stat-value">{stats.equipmentTotal}</div>
          <div class="stat-foot">当前组织范围（含下级）</div>
        </div>
      {/if}
      <div class="stat-card">
        <div class="stat-label"><span aria-hidden="true">◎</span> 已配置传感器</div>
        <div class="stat-value">{stats.configuredSensors}</div>
        <div class="stat-foot">已绑定有效测点的传感器数</div>
      </div>
      <div class="stat-card">
        <div class="stat-label"><span aria-hidden="true">≡</span> 参数总数</div>
        <div class="stat-value">{stats.parameterTotal}</div>
        <div class="stat-foot">参数库有效记录</div>
      </div>
      <div class="stat-card">
        <div class="stat-label"><span aria-hidden="true">▦</span> 型号数</div>
        <div class="stat-value">{stats.modelTotal}</div>
        <div class="stat-foot">去重后的设备/参数型号</div>
      </div>
    </div>
  {/if}

  {#if monitorError}
    <div class="warn-banner" role="status" style="margin-bottom:14px" data-testid="dashboard-monitor-error">
      监测概览暂不可用，设备列表与告警页面仍可独立访问；恢复后本页自动刷新。
    </div>
  {/if}

  <div class="detail-grid">
    <div class="detail-main">
      <ChartPanel
        title="健康度趋势"
        subtitle={healthRange === '2h' ? '近 2 小时分钟级，叠加告警区间与阈值线' : '近 24 小时按小时聚合，叠加告警区间与阈值线'}
        option={healthOption}
        loading={healthLoading || chartsLoading}
        error={trendError}
        empty={!healthLoading && !chartsLoading && !trendError && trendPoints.length === 0}
        emptyTitle="暂无历史数据"
        emptyHint={`有健康度变更后自动展示${healthWindowLabel}趋势；不使用当前值补点。`}
        ariaLabel="健康度趋势图，含告警区间、告警点与阈值参考线"
        summary={summaryText}
        actions={healthRangeActions}
        onretry={loadHealth}
      />

      <div class="chart-row">
        <ChartPanel
          title="告警趋势"
          subtitle="近 24 小时按小时堆叠，点击柱体下钻"
          option={alarmOption}
          loading={chartsLoading}
          error={alarmError}
          empty={!chartsLoading && !alarmError && !alarmHasData}
          emptyTitle="暂无历史数据"
          emptyHint="当前时间窗内没有告警记录。"
          ariaLabel="近 24 小时告警趋势图"
          summary={alarmHasData ? `近 24 小时告警 ${alarmWindow.length} 条${alarmPeakPoint ? ` · 峰值 ${alarmPeakPoint.total} 条（${alarmPeakPoint.label}）` : ''}` : '暂无告警'}
          onpointclick={drillAlarmTrend}
          onretry={loadCharts}
        />
        <ChartPanel
          title="Top 异常设备"
          subtitle="按未处理告警数排序，标注健康分"
          option={abnormalOption}
          loading={chartsLoading}
          error={devicesError}
          empty={!chartsLoading && !devicesError && abnormal.length === 0}
          emptyTitle="当前无异常设备"
          emptyHint="所有设备均无未处理告警。"
          ariaLabel="异常设备排行图"
          summary={abnormal.length ? `共 ${abnormal.length} 台设备需关注` : '运行平稳'}
          onretry={loadCharts}
        />
      </div>

      <section class="card">
        <header class="card-header">
          <div class="card-title">快捷入口</div>
          <span class="card-subtle">按当前角色权限过滤</span>
        </header>
        <div class="card-pad">
          {#if quickLinks.length}
            <div class="two-col">
              {#each quickLinks as link (link.path)}
                <a
                  href={link.path}
                  class="quick-link"
                  onclick={(event) => {
                    event.preventDefault()
                    navigate(link.path)
                  }}
                >
                  <span class="quick-icon" aria-hidden="true">{link.icon}</span>
                  <span>
                    <span class="quick-title">{link.title}</span>
                    <span class="quick-desc">{link.desc}</span>
                  </span>
                </a>
              {/each}
            </div>
          {:else}
            <EmptyState icon="◌" title="暂无可用入口" description="当前角色没有读权限，请联系管理员。" />
          {/if}
        </div>
      </section>

      {#if stats}
        <section class="card">
          <header class="card-header">
            <div class="card-title">主数据统计</div>
            <span class="card-subtle">参数与传感器资产</span>
          </header>
          <div class="card-pad">
            <div class="health-row"><span class="health-label">已配置传感器</span><span>{stats.configuredSensors}</span></div>
            <div class="health-row"><span class="health-label">参数总数</span><span>{stats.parameterTotal}</span></div>
            <div class="health-row"><span class="health-label">型号数</span><span>{stats.modelTotal}</span></div>
          </div>
        </section>
      {/if}
    </div>

    <div class="detail-side">
      <section class="card">
        <header class="card-header">
          <div class="card-title">告警等级分布</div>
          <span class="card-subtle">近 24 小时</span>
        </header>
        <div class="card-pad">
          {#if alarmHasData}
            {#each alarmDistribution as item (item.level)}
              <div class="health-row">
                <span class="health-label">{alarmLevelLabels[item.level]}</span>
                <span class="cell-strong">{item.count}</span>
              </div>
            {/each}
          {:else}
            <EmptyState icon="⚠" title="暂无告警" description="近 24 小时没有告警记录。" />
          {/if}
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">最近告警</div></header>
        <div class="card-pad">
          {#if alarmWindow.length === 0}
            <EmptyState icon="✓" title="运行平稳" description="近 24 小时没有需要展示的告警。" />
          {:else}
            <ul class="alarm-live-list">
              {#each alarmWindow.slice(0, 5) as alarm (alarm.id)}
                <li>
                  <span class="badge {alarm.level === 'WARNING' ? 'badge-amber' : alarm.level === 'ALARM' ? 'badge-red' : alarm.level === 'CRITICAL' ? 'badge-purple' : 'badge-gray'}">
                    {alarmLevelLabels[alarm.level]}
                  </span>
                  <div>
                    <div class="cell-strong">设备 #{alarm.deviceId} · {alarm.paramCode}</div>
                    <div class="cell-muted">{formatDateTime(alarm.lastTs)}</div>
                  </div>
                </li>
              {/each}
            </ul>
          {/if}
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">运行摘要</div></header>
        <div class="card-pad">
          <div class="health-row"><span class="health-label">数据更新</span><span class="cell-muted">{freshness}</span></div>
          <div class="health-row"><span class="health-label">健康趋势</span><span class="cell-strong">{trend.count ? trend.avg.toFixed(1) : '—'}</span></div>
          <div class="health-row"><span class="health-label">最低 / 最高</span><span>{trend.count ? `${trend.min} / ${trend.max}` : '—'}</span></div>
          <div class="health-row"><span class="health-label">异常设备</span><span>{abnormal.length} 台</span></div>
        </div>
      </section>
    </div>
  </div>
{/if}
