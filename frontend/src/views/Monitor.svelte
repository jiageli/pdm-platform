<script lang="ts">
  import { onMount } from 'svelte'
  import { getMonitorOverview, listMonitorDevices } from '../api/monitor'
  import type { AlarmLevel, MonitorDevice, MonitorDevicePage, MonitorOverview } from '../api/types'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import ModelCircuitBanner from '../components/ModelCircuitBanner.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import { navigate } from '../router'
  import { can } from '../stores/auth'
  import {
    alarmLevelClass,
    alarmLevelLabels,
    conditionLabels,
    equipmentStatusLabels,
    formatDateTime,
    formatRelativeTime,
    healthScoreClass,
    healthStatusLabels
  } from '../utils/format'

  const POLL_MS = 3000
  const levels: AlarmLevel[] = ['WARNING', 'ALARM', 'CRITICAL', 'STOP']

  let overview = $state<MonitorOverview | null>(null)
  let data = $state<MonitorDevicePage | null>(null)
  let loading = $state(true)
  let polling = $state(false)
  let error = $state<unknown>(null)
  let overviewError = $state<unknown>(null)
  let requestSeq = 0
  let pollId: ReturnType<typeof setInterval> | null = null

  let keyword = $state('')
  let online = $state<boolean | ''>('')
  let alarmLevel = $state<AlarmLevel | ''>('')
  let sort = $state<'updatedAt' | 'healthScore' | 'code'>('updatedAt')
  let page = $state(1)
  let size = $state(20)

  const rows = $derived.by(() => {
    const items = [...(data?.items ?? [])]
    if (sort === 'healthScore') return items.sort((a, b) => a.healthScore - b.healthScore)
    if (sort === 'code') return items.sort((a, b) => a.code.localeCompare(b.code))
    return items.sort((a, b) => new Date(b.updatedAt).getTime() - new Date(a.updatedAt).getTime())
  })

  async function load(silent = false): Promise<void> {
    const seq = ++requestSeq
    if (!silent) loading = true
    else polling = true
    error = null
    try {
      const [nextOverview, nextPage] = await Promise.all([
        getMonitorOverview().catch((err) => {
          overviewError = err
          return null
        }),
        listMonitorDevices({
          keyword,
          online,
          alarmLevel,
          page,
          size
        })
      ])
      if (seq !== requestSeq) return
      if (nextOverview) {
        overview = nextOverview
        overviewError = null
      }
      data = nextPage
    } catch (err) {
      if (seq !== requestSeq) return
      error = err
    } finally {
      if (seq === requestSeq) {
        loading = false
        polling = false
      }
    }
  }

  onMount(() => {
    void load()
    pollId = setInterval(() => {
      if (typeof document !== 'undefined' && document.hidden) return
      void load(true)
    }, POLL_MS)
    return () => {
      if (pollId) clearInterval(pollId)
      pollId = null
    }
  })

  function search(event: SubmitEvent): void {
    event.preventDefault()
    page = 1
    void load()
  }

  function reset(): void {
    keyword = ''
    online = ''
    alarmLevel = ''
    page = 1
    void load()
  }

  function changePage(next: number): void {
    page = next
    void load()
  }

  const freshness = $derived(
    overview?.generatedAt ? `数据生成于 ${formatDateTime(overview.generatedAt)} · ${formatRelativeTime(overview.generatedAt)}` : '等待首次概览数据…'
  )
</script>

<ModelCircuitBanner />

<PageHeader
  title="在线监测"
  subtitle="设备在线状态、健康分/等级、告警标识与最后更新时间，每 3 s 轮询；离线设备及其测点整行置灰，不伪造最新值。"
  eyebrow="P0-B / 监测"
>
  <span class="live-chip" class:live-on={!polling} data-testid="monitor-poll-state">
    <span class="live-dot" aria-hidden="true"></span>
    {polling ? '刷新中…' : '3 s 自动刷新'}
  </span>
  <button type="button" class="btn btn-sm" onclick={() => load()} disabled={loading || polling}>刷新</button>
  {#if can('alarm:read')}
    <button type="button" class="btn btn-sm btn-primary" onclick={() => navigate('/alarms')}>告警中心</button>
  {/if}
</PageHeader>

{#if overviewError}
  <div class="warn-banner" role="status" style="margin-bottom:14px" data-testid="monitor-overview-error">
    概览暂不可用，设备列表仍按 3 s 轮询；请检查 /api/v1/monitor/overview。
  </div>
{/if}

{#if overview}
  <div class="stat-grid" data-testid="monitor-overview">
    <div class="stat-card">
      <div class="stat-label"><span aria-hidden="true">⚙</span> 设备总数</div>
      <div class="stat-value">{overview.deviceTotal}</div>
      <div class="stat-foot">当前组织闭包范围</div>
    </div>
    <div class="stat-card">
      <div class="stat-label"><span aria-hidden="true">●</span> 在线 / 离线</div>
      <div class="stat-value">{overview.onlineCount}<span class="stat-divider">/</span>{overview.offlineCount}</div>
      <div class="stat-foot">离线依据 60 s 无有效数据</div>
    </div>
    <div class="stat-card">
      <div class="stat-label"><span aria-hidden="true">⚠</span> OPEN 告警</div>
      <div class="stat-value">{overview.openAlarmCount}</div>
      <div class="stat-foot">含 OFFLINE；严重 {overview.criticalAlarmCount} 条</div>
    </div>
    <div class="stat-card">
      <div class="stat-label"><span aria-hidden="true">♡</span> 健康均值</div>
      <div class="stat-value">{overview.healthAvg.toFixed(1)}</div>
      <div class="stat-foot">测点总数 {overview.pointsTotal}</div>
    </div>
  </div>
  <div class="freshness-line" data-testid="monitor-freshness">{freshness}</div>
{:else if loading}
  <div class="stat-grid">
    {#each Array(4) as _, index (index)}
      <div class="stat-card"><div class="skeleton" style="height:52px"></div></div>
    {/each}
  </div>
{/if}

<section class="card" style="margin-top:14px">
  <form class="filter-bar" onsubmit={search}>
    <div class="field" style="min-width:180px">
      <label for="monitor-keyword">设备编号 / 名称</label>
      <input id="monitor-keyword" class="input" bind:value={keyword} placeholder="模糊匹配" maxlength="64" />
    </div>
    <div class="field" style="min-width:130px">
      <label for="monitor-online">在线状态</label>
      <select id="monitor-online" class="select" bind:value={online}>
        <option value="">全部</option>
        <option value={true}>在线</option>
        <option value={false}>离线</option>
      </select>
    </div>
    <div class="field" style="min-width:130px">
      <label for="monitor-level">最高告警等级</label>
      <select id="monitor-level" class="select" bind:value={alarmLevel}>
        <option value="">全部</option>
        {#each levels as level (level)}
          <option value={level}>{alarmLevelLabels[level]}</option>
        {/each}
      </select>
    </div>
    <div class="field" style="min-width:140px">
      <label for="monitor-sort">排序（当前页）</label>
      <select id="monitor-sort" class="select" bind:value={sort}>
        <option value="updatedAt">最后更新时间</option>
        <option value="healthScore">健康分升序</option>
        <option value="code">设备编号</option>
      </select>
    </div>
    <div class="field" style="min-width:80px">
      <label for="monitor-size">每页</label>
      <select id="monitor-size" class="select" bind:value={size} onchange={() => { page = 1; load() }}>
        <option value={10}>10</option>
        <option value={20}>20</option>
        <option value={50}>50</option>
        <option value={100}>100</option>
      </select>
    </div>
    <button type="submit" class="btn btn-sm btn-primary">查询</button>
    <button type="button" class="btn btn-sm btn-ghost" onclick={reset}>重置</button>
  </form>

  {#if loading && !data}
    <LoadingState label="正在加载在线监测…" rows={5} />
  {:else if error && !data}
    <ErrorState {error} title="在线监测加载失败" onretry={() => load()} />
  {:else if data && data.items.length === 0}
    <EmptyState
      icon="◉"
      title="当前条件下没有设备"
      description="在线监测只展示可见组织闭包内的设备。调整筛选条件，或先在设备台账新增设备并接入测点。"
    >
      {#if can('equipment:read')}
        <button type="button" class="btn btn-sm" onclick={() => navigate('/equipments')}>前往设备台账</button>
      {/if}
    </EmptyState>
  {:else if data}
    <div class="table-wrap">
      <table class="data-table" data-testid="monitor-table">
        <thead>
          <tr>
            <th>在线</th>
            <th>设备</th>
            <th>运行状态</th>
            <th>健康分 / 等级</th>
            <th>告警标识</th>
            <th>工况</th>
            <th>最后更新时间</th>
            <th style="width:150px">操作</th>
          </tr>
        </thead>
        <tbody>
          {#each rows as device (device.id)}
            <tr
              data-testid="monitor-row"
              class:row-offline={!device.online}
              class:row-alarm={device.alarmFlag}
              title={device.online ? '在线' : `离线：${formatRelativeTime(device.lastSeenAt)}`}
            >
              <td>
                <span class="online-pill" class:online={device.online} class:offline={!device.online} data-testid="online-pill">
                  <span class="online-dot" aria-hidden="true"></span>{device.online ? '在线' : '离线'}
                </span>
              </td>
              <td>
                <div class="cell-strong cell-mono">{device.code}</div>
                <div class="cell-muted">{device.name}</div>
              </td>
              <td>
                <span class="badge badge-blue">{equipmentStatusLabels[device.status] || device.status}</span>
              </td>
              <td>
                <div class="score-cell">
                  <span class="badge {healthScoreClass(device.healthScore)}" data-testid="health-score">{device.healthScore}</span>
                  <span class="cell-muted">{healthStatusLabels[device.healthStatus] || device.healthStatus}</span>
                </div>
              </td>
              <td>
                {#if device.alarmFlag}
                  <span class="badge {alarmLevelClass(device.highestAlarmLevel)}" data-testid="alarm-flag">
                    {device.highestAlarmLevel ? alarmLevelLabels[device.highestAlarmLevel] : '有告警'} · {device.openAlarmCount}
                  </span>
                {:else}
                  <span class="badge badge-gray">无</span>
                {/if}
              </td>
              <td>
                <span class="cell-muted">{conditionLabels[device.condition] || device.condition}</span>
                {#if !device.diagnosisEligible}<span class="badge badge-gray" style="margin-left:4px">仅展示</span>{/if}
              </td>
              <td class="cell-muted">
                <div>{formatDateTime(device.lastSeenAt)}</div>
                <div class="cell-mono" style="font-size:10.5px">{formatRelativeTime(device.lastSeenAt)}</div>
              </td>
              <td>
                <div class="cell-actions">
                  <button type="button" class="btn-link" onclick={() => navigate(`/monitor/devices/${device.id}`)}>监测详情</button>
                  {#if can('alarm:read')}
                    <button type="button" class="btn-link" onclick={() => navigate(`/alarms?deviceId=${device.id}`)}>告警</button>
                  {/if}
                </div>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <Pagination page={data.page} size={data.size} total={data.total} onpage={changePage} />
  {:else}
    <EmptyState icon="◌" title="暂无监测数据" description="请调整筛选条件后重试。" />
  {/if}
</section>
