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
    alarmTrendHasData,
    buildAlarmTrend,
    healthTrendPoints,
    healthTrendSummary,
    topAbnormalDevices,
    trendStats
  } from '../utils/chartData'
  import { alarmLevelLabels, formatDateTime, formatRelativeTime } from '../utils/format'

  const POLL_MS = 3000
  const TREND_HOURS = 24

  let stats = $state<StatsOverview | null>(null)
  let overview = $state<MonitorOverview | null>(null)
  let healthTrend = $state<HealthTrendResponse | null>(null)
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

  async function loadCharts(): Promise<void> {
    if (!can('monitor:read')) return
    chartsLoading = true
    await Promise.all([
      getHealthTrend('24h')
        .then((value) => {
          healthTrend = value
          trendError = null
        })
        .catch((err) => {
          healthTrend = null
          trendError = err
        }),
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
    return () => {
      if (pollId) clearInterval(pollId)
      pollId = null
    }
  })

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
  const summaryText = $derived(healthTrendSummary(healthTrend))
  const healthSpark = $derived(trendPoints.map((point) => ({ time: point.ts, value: point.score })))

  const alarmBuckets = $derived(buildAlarmTrend(alarmWindow))
  const alarmHasData = $derived(alarmTrendHasData(alarmBuckets))
  const alarmDistribution = $derived(alarmLevelDistribution(alarmWindow))
  const alarmSpark = $derived(
    alarmBuckets.length >= 2 ? alarmBuckets.map((bucket) => ({ time: bucket.key, value: bucket.total })) : []
  )

  const abnormal = $derived(topAbnormalDevices(devices))

  const healthOption = $derived(
    trendPoints.length === 0
      ? null
      : {
          grid: { left: 42, right: 20, top: 18, bottom: 28 },
          tooltip: { trigger: 'axis' },
          xAxis: {
            type: 'category',
            boundaryGap: false,
            data: trendPoints.map((point) =>
              new Date(point.ts).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
            ),
            axisLabel: { color: '#6b7280', fontSize: 12 },
            axisLine: { lineStyle: { color: '#e5e7eb' } }
          },
          yAxis: {
            type: 'value',
            min: 0,
            max: 100,
            axisLabel: { color: '#6b7280', fontSize: 12 },
            splitLine: { lineStyle: { color: '#e5e7eb', type: 'dashed' } }
          },
          series: [
            {
              name: '健康均值',
              type: 'line',
              smooth: true,
              showSymbol: false,
              data: trendPoints.map((point) => point.score),
              lineStyle: { width: 2, color: '#2563eb' },
              areaStyle: { color: 'rgba(37, 99, 235, 0.12)' }
            }
          ]
        }
  )

  const alarmOption = $derived(
    !alarmHasData
      ? null
      : {
          grid: { left: 42, right: 16, top: 40, bottom: 28 },
          tooltip: { trigger: 'axis' },
          legend: { top: 0, right: 0, textStyle: { fontSize: 12, color: '#6b7280' } },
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
          series: ALARM_LEVELS.map((level) => ({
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
            }
          }))
        }
  )

  const abnormalOption = $derived(
    abnormal.length === 0
      ? null
      : {
          grid: { left: 84, right: 32, top: 12, bottom: 24 },
          tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
          xAxis: {
            type: 'value',
            minInterval: 1,
            axisLabel: { color: '#6b7280', fontSize: 12 },
            splitLine: { lineStyle: { color: '#e5e7eb', type: 'dashed' } }
          },
          yAxis: {
            type: 'category',
            inverse: true,
            data: abnormal.map((device) => device.name),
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
  subtitle={`欢迎，${$auth.user?.displayName || '用户'}。设备在线状态、健康度与告警按当前账号的数据范围实时汇总。`}
  eyebrow="总览"
>
  <span class="live-chip" class:live-on={Boolean(overview && !monitorError)}><span class="live-dot" aria-hidden="true"></span>实时刷新</span>
  <button type="button" class="btn btn-sm" onclick={load} disabled={loading}>刷新</button>
  {#if can('equipment:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={() => navigate('/equipments/new')}>新增设备</button>
  {/if}
</PageHeader>

{#if loading}
  <LoadingState label="正在汇总主数据与监测概览…" rows={4} />
{:else if error && !stats}
  <div class="card"><ErrorState {error} onretry={load} /></div>
{:else}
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
        subtitle="按小时聚合健康度历史账本，空桶不补造"
        option={healthOption}
        loading={chartsLoading}
        error={trendError}
        empty={!chartsLoading && !trendError && trendPoints.length === 0}
        emptyTitle="暂无历史数据"
        emptyHint="健康度账本写入后自动展示近 24 小时趋势；不使用当前值补点。"
        ariaLabel="健康度趋势图"
        summary={summaryText}
        onretry={loadCharts}
      />

      <div class="chart-row">
        <ChartPanel
          title="告警趋势"
          subtitle="近 24 小时按小时堆叠"
          option={alarmOption}
          loading={chartsLoading}
          error={alarmError}
          empty={!chartsLoading && !alarmError && !alarmHasData}
          emptyTitle="暂无历史数据"
          emptyHint="当前时间窗内没有告警记录。"
          ariaLabel="近 24 小时告警趋势图"
          summary={alarmHasData ? `近 24 小时告警 ${alarmWindow.length} 条` : '暂无告警'}
          onretry={loadCharts}
        />
        <ChartPanel
          title="Top 异常设备"
          subtitle="按未处理告警数排序"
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
              {#each alarmWindow.slice(0, 5) as alarm (alarm.dedupKey)}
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
