<script lang="ts">
  import { onMount } from 'svelte'
  import { getMonitorOverview } from '../api/monitor'
  import { getHealth, getStatsOverview } from '../api/stats'
  import type { HealthResponse, MonitorOverview, StatsOverview } from '../api/types'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import TrendChart from '../components/TrendChart.svelte'
  import { navigate } from '../router'
  import { auth, can } from '../stores/auth'
  import { formatDateTime, formatRelativeTime } from '../utils/format'

  const POLL_MS = 3000
  let stats = $state<StatsOverview | null>(null)
  let health = $state<HealthResponse | null>(null)
  let overview = $state<MonitorOverview | null>(null)
  let healthSamples = $state<Array<{ time: string; value: number }>>([])
  let loading = $state(true)
  let error = $state<unknown>(null)
  let monitorError = $state<unknown>(null)
  let pollId: ReturnType<typeof setInterval> | null = null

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
    try {
      health = await getHealth()
    } catch {
      health = null
    }
    if (can('monitor:read')) await refreshMonitor()
  }

  async function refreshMonitor(): Promise<void> {
    try {
      const next = await getMonitorOverview()
      overview = next
      monitorError = null
      const point = { time: next.generatedAt, value: next.healthAvg }
      healthSamples = [...healthSamples.slice(-59), point]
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
      { path: '/monitor', icon: '◉', title: '在线监测', desc: '在线/离线、健康分、告警标识与最后更新时间', permission: 'monitor:read' },
      { path: '/alarms', icon: '⚠', title: '告警中心', desc: '阈值/离线/恒值告警，按 dedupKey 去重与幂等处理', permission: 'alarm:read' },
      { path: '/faults', icon: '⚑', title: '故障清单', desc: '告警转故障、置信度落点与状态机', permission: 'fault:read' },
      { path: '/hazards', icon: '⚐', title: '隐患清单', desc: '上报、整改与关闭', permission: 'hazard:read' },
      { path: '/workorders', icon: '☑', title: '工单中心', desc: '派工/开始/完成/关闭，关闭回补健康分', permission: 'workorder:read' },
      { path: '/ai/qa', icon: '✦', title: '智能问答', desc: '知识库多选、引用回原文、反馈与重生成', permission: 'ai:ask' },
      { path: '/knowledge', icon: '▤', title: '知识库', desc: '最小 CRUD + Top5 检索', permission: 'knowledge:read' },
      { path: '/equipments', icon: '⚙', title: '设备台账', desc: '按组织范围查看与维护设备', permission: 'equipment:read' },
      { path: '/parameters', icon: '≡', title: '参数库', desc: '参数、单位与关联型号', permission: 'parameter:read' },
      { path: '/sensors', icon: '◎', title: '传感器', desc: '唯一绑定测点与参数多选', permission: 'sensor:read' },
      { path: '/audits', icon: '☰', title: '审计日志', desc: '写操作前后值与 requestId', permission: 'audit:read' },
      { path: '/integration', icon: '⇄', title: '集成状态', desc: 'SSO/同步/出站/模型熔断与 imageDigest', permission: 'integration:read' }
    ].filter((item) => can(item.permission))
  )

  const freshness = $derived(
    overview?.generatedAt
      ? `${formatDateTime(overview.generatedAt)} · ${formatRelativeTime(overview.generatedAt)}`
      : '—'
  )
</script>

<PageHeader
  title="运行总览"
  subtitle={`欢迎，${$auth.user?.displayName || '用户'}。设备在线状态、健康度与 OPEN 告警每 3 s 刷新；统计数据按当前账号的数据范围计算。`}
  eyebrow="P0-B / 概览"
>
  <span class="live-chip" class:live-on={Boolean(overview && !monitorError)}><span class="live-dot" aria-hidden="true"></span>3 s 自动刷新</span>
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
        <div class="stat-label"><span aria-hidden="true">⚠</span> OPEN 告警</div>
        <div class="stat-value">{overview.openAlarmCount}</div>
        <div class="stat-foot">
          严重/停机 {overview.criticalAlarmCount} 条
          {#if overview.openAlarmCount > 0}<span class="badge badge-red" style="margin-left:4px">告警中</span>{/if}
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-label"><span aria-hidden="true">♡</span> 健康均值</div>
        <div class="stat-value">{overview.healthAvg.toFixed(1)}</div>
        <div class="stat-foot">处理告警后按 scoreDelta 回补</div>
      </div>
      <div class="stat-card">
        <div class="stat-label"><span aria-hidden="true">⌁</span> 采集测点</div>
        <div class="stat-value">{overview.pointsTotal}</div>
        <div class="stat-foot">最新数据 {freshness}</div>
      </div>
    </div>
  {:else if stats}
    <div class="stat-grid" data-testid="dashboard-stats">
      {#if stats.equipmentTotal !== undefined}
        <div class="stat-card">
          <div class="stat-label"><span aria-hidden="true">⚙</span> 设备总数</div>
          <div class="stat-value">{stats.equipmentTotal}</div>
          <div class="stat-foot">当前组织范围（含下级闭包）</div>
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
      监测概览暂不可用：设备列表与告警页面仍可独立访问；请确认 /api/v1/monitor/overview 已由后端提供。
    </div>
  {/if}

  <div class="detail-grid">
    <div class="detail-main">
      <TrendChart
        title="健康度均值趋势"
        subtitle="本次会话按 3 s 轮询 /monitor/overview 采样；服务端健康快照落库后可替换为历史趋势"
        series={healthSamples.length >= 2 ? [{ name: '健康均值', data: healthSamples }] : []}
        emptyTitle="健康度样本不足"
        emptyHint="首页每 3 s 采集一次健康均值；至少 2 个样本后展示趋势。处理告警后的回补会体现在下一次采样。"
      />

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
            <span class="card-subtle">P0-A 基线</span>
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
          <div class="card-title">服务健康</div>
          {#if health}
            <span class="badge {health.status === 'UP' ? 'badge-green' : 'badge-red'}">{health.status}</span>
          {:else}
            <span class="badge badge-gray">未知</span>
          {/if}
        </header>
        <div class="card-pad">
          {#if health}
            <div class="health-row">
              <span class="health-label">服务</span>
              <span class="cell-mono">{health.service}</span>
            </div>
            <div class="health-row">
              <span class="health-label">MySQL</span>
              <span class="badge {health.components.db === 'UP' ? 'badge-green' : 'badge-red'}">{health.components.db}</span>
            </div>
            <div class="health-row">
              <span class="health-label">Redis</span>
              <span class="badge {health.components.redis === 'UP' ? 'badge-green' : health.components.redis === 'MEMORY' ? 'badge-amber' : 'badge-red'}">{health.components.redis}</span>
            </div>
            {#if health.components.timeseries}
              <div class="health-row">
                <span class="health-label">TimeSeriesStore</span>
                <span class="badge {health.components.timeseries === 'UP' ? 'badge-green' : health.components.timeseries === 'MEMORY' ? 'badge-amber' : 'badge-red'}">{health.components.timeseries}</span>
              </div>
            {/if}
            {#if health.components.redis === 'MEMORY'}
              <div class="field-hint" style="margin-top:6px">
                非 prod 开发模式未配置 Redis，使用内存缓存；健康响应必须显示 MEMORY 而不是 UP。
              </div>
            {/if}
            <div class="health-row">
              <span class="health-label">采集时间</span>
              <span class="cell-muted">{formatDateTime(health.time)}</span>
            </div>
          {:else}
            <EmptyState icon="!" title="健康检查不可达" description="请确认后端已启动，或检查 /api/v1/health 代理配置。" />
          {/if}
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">阶段边界</div></header>
        <div class="card-pad">
          <div class="timeline-note">
            <span aria-hidden="true">ⓘ</span>
            <span>
              P0-B 交付 1 Hz 接入、趋势、在线监测与四级告警；P1 交付故障/隐患/工单闭环与 AI；P2 增加 SSO、同步、菜单挂载、告警出站与模型熔断状态。mock 模式在本页与集成状态页显式标注。
            </span>
          </div>
          <div style="margin-top:12px">
            <div class="health-row"><span class="health-label">P0-A 基座</span><span class="badge badge-green">已交付</span></div>
            <div class="health-row"><span class="health-label">P0-B 时序/告警</span><span class="badge badge-green">已接入</span></div>
            <div class="health-row"><span class="health-label">P1 健康度/AI</span><span class="badge badge-green">已交付</span></div>
          </div>
        </div>
      </section>
    </div>
  </div>
{/if}
