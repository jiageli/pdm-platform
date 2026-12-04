<script lang="ts">
  import { onMount } from 'svelte'
  import { getHealth, getStatsOverview } from '../api/stats'
  import type { HealthResponse, StatsOverview } from '../api/types'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import TrendChart from '../components/TrendChart.svelte'
  import { navigate } from '../router'
  import { auth, can } from '../stores/auth'
  import { formatDateTime } from '../utils/format'

  let stats = $state<StatsOverview | null>(null)
  let health = $state<HealthResponse | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)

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
  }

  onMount(load)

  const quickLinks = $derived(
    [
      { path: '/equipments', icon: '⚙', title: '设备台账', desc: '按组织范围查看与维护设备', permission: 'equipment:read' },
      { path: '/parameters', icon: '≡', title: '参数库', desc: '参数、单位与关联型号', permission: 'parameter:read' },
      { path: '/sensors', icon: '◎', title: '传感器', desc: '唯一绑定测点与参数多选', permission: 'sensor:read' },
      { path: '/audits', icon: '☰', title: '审计日志', desc: '写操作前后值与 requestId', permission: 'audit:read' }
    ].filter((item) => can(item.permission))
  )
</script>

<PageHeader
  title="运行总览"
  subtitle={`欢迎，${$auth.user?.displayName || '用户'}。以下统计均按当前账号的数据范围计算，P0-A 不包含时序与告警计算。`}
  eyebrow="P0-A / 概览"
>
  <button type="button" class="btn btn-sm" onclick={load} disabled={loading}>刷新</button>
  {#if can('equipment:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={() => navigate('/equipments/new')}>新增设备</button>
  {/if}
</PageHeader>

{#if loading}
  <LoadingState label="正在汇总主数据…" rows={4} />
{:else if error}
  <div class="card"><ErrorState {error} onretry={load} /></div>
{:else if stats}
  <div class="stat-grid">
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

  <div class="detail-grid">
    <div class="detail-main">
      <TrendChart
        title="设备健康度趋势"
        subtitle="健康度由 P1 健康度服务写入，P0-A 只保留只读字段与图表容器"
        series={[]}
        emptyTitle="暂无健康度时序"
        emptyHint="P0-B 接入设备状态快照后，这里展示健康度分级趋势；P1 由健康度服务回写 healthStatus。"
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
            <EmptyState icon="◌" title="暂无可用入口" description="当前角色没有主数据读权限，请联系管理员。" />
          {/if}
        </div>
      </section>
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
              P0-A 交付主数据闭环与审计；在线监测、告警引擎、故障/隐患、健康度、AI 问答与知识库在 P0-B/P1 实现。
              本页面不伪造时序数据。
            </span>
          </div>
          <div style="margin-top:12px">
            <div class="health-row"><span class="health-label">P0-A 基座</span><span class="badge badge-green">已交付</span></div>
            <div class="health-row"><span class="health-label">P0-B 时序/告警</span><span class="badge badge-gray">待接入</span></div>
            <div class="health-row"><span class="health-label">P1 健康度/AI</span><span class="badge badge-gray">待接入</span></div>
          </div>
        </div>
      </section>
    </div>
  </div>
{:else}
  <div class="card">
    <EmptyState icon="◌" title="暂无统计数据" description="当前数据范围内还没有设备或参数。" />
  </div>
{/if}
