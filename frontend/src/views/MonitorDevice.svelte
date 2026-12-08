<script lang="ts">
  import { onMount } from 'svelte'
  import { getMonitorDevice } from '../api/monitor'
  import { listQualityEvents } from '../api/telemetry'
  import type { MonitorDevice as MonitorDeviceModel, QualityEvent } from '../api/types'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import ModelCircuitBanner from '../components/ModelCircuitBanner.svelte'
  import TrendChart from '../components/TrendChart.svelte'
  import Modal from '../components/Modal.svelte'
  import { getSeries } from '../api/telemetry'
  import { listPoints, getThresholds } from '../api/points'
  import { listAlarms } from '../api/alarms'
  import type { Alarm, Threshold, ThresholdSet } from '../api/types'
  import PageHeader from '../components/PageHeader.svelte'
  import { navigate } from '../router'
  import { can } from '../stores/auth'
  import {
    alarmLevelClass,
    alarmLevelLabels,
    conditionLabels,
    equipmentStatusLabels,
    formatDateTime,
    formatNumber,
    formatRelativeTime,
    healthScoreClass,
    healthStatusLabels,
    qualityEventLabels
  } from '../utils/format'

  let { id }: { id: string } = $props()

  const POLL_MS = 3000
  let device = $state<MonitorDeviceModel | null>(null)
  let quality = $state<QualityEvent[]>([])
  let loading = $state(true)
  let error = $state<unknown>(null)
  let polling = $state(false)
  let requestSeq = 0
  let pollId: ReturnType<typeof setInterval> | null = null
  let activeParam = $state('')
  let series = $state<Array<{ time: string; value: number }>>([])
  let seriesLoading = $state(false)
  let seriesError = $state<unknown>(null)
  let thresholds = $state<Threshold[]>([])
  let pointIdByCode = $state<Record<string, string>>({})
  let alarmOpen = $state(false)
  let alarms = $state<Alarm[]>([])
  let alarmsLoading = $state(false)
  const paramTabs = $derived(Array.from(new Set((device?.points || []).map((p) => p.paramCode).filter(Boolean))))

  async function loadPointIndex(): Promise<void> {
    if (!device) return
    try {
      const page = await listPoints({ equipmentId: device.id, page: 1, size: 100 } as never)
      const map: Record<string, string> = {}
      for (const item of page.items) map[item.pointCode] = item.id
      pointIdByCode = map
    } catch {
      pointIdByCode = {}
    }
  }

  async function loadSeries(param: string): Promise<void> {
    if (!device || !param) return
    const point = (device.points || []).find((p) => p.paramCode === param)
    if (!point) return
    activeParam = param
    seriesLoading = true
    seriesError = null
    try {
      const res = await getSeries(device.id, { point: point.pointCode, range: '24h' } as never)
      series = (res.samples || []).map((sample) => ({ time: String(sample.ts), value: Number(sample.value) }))
      const pid = pointIdByCode[point.pointCode]
      if (pid) {
        const set: ThresholdSet = await getThresholds(pid)
        thresholds = (set.levels || []) as Threshold[]
      } else {
        thresholds = []
      }
    } catch (err) {
      series = []
      thresholds = []
      seriesError = err
    } finally {
      seriesLoading = false
    }
  }

  async function openAlarms(): Promise<void> {
    if (!device) return
    alarmOpen = true
    alarmsLoading = true
    try {
      const page = await listAlarms({ deviceId: device.id, page: 1, size: 10 } as never)
      alarms = page.items
    } catch {
      alarms = []
    } finally {
      alarmsLoading = false
    }
  }

  let bootTrend = false
  async function bootTrendOnce(): Promise<void> {
    if (bootTrend || !device) return
    bootTrend = true
    await loadPointIndex()
    const first = (device.points || [])[0]?.paramCode
    if (first) await loadSeries(first)
  }

  async function load(silent = false): Promise<void> {
    const seq = ++requestSeq
    if (!silent) loading = true
    else polling = true
    error = null
    try {
      const next = await getMonitorDevice(id)
      if (seq !== requestSeq) return
    void bootTrendOnce()
      device = next
      if (can('telemetry:read')) {
        try {
          const events = await listQualityEvents({ deviceId: id, page: 1, size: 20 })
          if (seq === requestSeq) quality = events.items
        } catch {
          if (seq === requestSeq) quality = []
        }
      }
    } catch (err) {
      if (seq === requestSeq) error = err
    } finally {
      if (seq === requestSeq) {
        loading = false
        polling = false
      }
    }
  }

  onMount(async () => {
    await loadPointIndex()
    const first = (device?.points || [])[0]?.paramCode
    if (first) await loadSeries(first)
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

  function detailText(detail: Record<string, unknown> | null | undefined): string {
    if (!detail || Object.keys(detail).length === 0) return '—'
    return Object.entries(detail)
      .map(([key, value]) => `${key}=${typeof value === 'object' ? JSON.stringify(value) : String(value)}`)
      .join(' · ')
  }
</script>

<ModelCircuitBanner />

<PageHeader
  title={device ? device.name : '设备监测详情'}
  subtitle="设备运行状态与测点数据"
  eyebrow="监测"
>
  <span class="live-chip" class:live-on={!polling}><span class="live-dot" aria-hidden="true"></span>{polling ? '刷新中…' : '自动刷新'}</span>
  <button type="button" class="btn btn-sm" onclick={() => navigate('/monitor')}>返回监测列表</button>
  <button type="button" class="btn btn-sm" onclick={() => load()} disabled={loading || polling}>刷新</button>
  {#if device && can('alarm:read')}
    <button type="button" class="btn btn-sm btn-primary" onclick={() => navigate(`/alarms?deviceId=${device?.id}`)}>查看告警</button>
  {/if}
</PageHeader>

{#if loading && !device}
  <LoadingState label="正在加载设备监测详情…" rows={6} />
{:else if error && !device}
  <div class="card"><ErrorState {error} title="设备监测详情加载失败" onretry={() => load()} /></div>
{:else if !device}
  <div class="card"><EmptyState icon="◌" title="设备不存在" description="设备可能已删除，或不在当前账号的组织闭包内。" /></div>
{:else}
  {#if !device.online}
    <div class="warn-banner" style="margin-bottom:14px" role="status" data-testid="offline-banner">
      <span aria-hidden="true">!</span>
      <div>
        该设备已离线（60 s 无有效数据）：全部测点置灰，最后更新时间 {formatDateTime(device.lastSeenAt)}（{formatRelativeTime(device.lastSeenAt)}）。
        心跳不刷新在线状态；恢复上报后由下一次巡检自动更新。
      </div>
    </div>
  {/if}

  <div class="stat-grid">
    <div class="stat-card">
      <div class="stat-label">在线状态</div>
      <div class="stat-value">
        <span class="online-pill" class:online={device.online} class:offline={!device.online} data-testid="device-online">
          <span class="online-dot" aria-hidden="true"></span>{device.online ? '在线' : '离线'}
        </span>
      </div>
      <div class="stat-foot">最后有效数据 {formatDateTime(device.lastSeenAt)}</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">健康度</div>
      <div class="stat-value">
        <span class="badge {healthScoreClass(device.healthScore)}">{device.healthScore}</span>
      </div>
      <div class="stat-foot">{healthStatusLabels[device.healthStatus] || device.healthStatus} · 处理告警后回补</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">待处理告警</div>
      <div class="stat-value">{device.openAlarmCount}</div>
      <div class="stat-foot">
        {#if device.highestAlarmLevel}
          <span class="badge {alarmLevelClass(device.highestAlarmLevel)}">{alarmLevelLabels[device.highestAlarmLevel]}</span>
        {:else}无未处理告警{/if}
      </div>
    </div>
    <div class="stat-card">
      <div class="stat-label">工况匹配</div>
      <div class="stat-value" style="font-size: var(--font-size-md)">{conditionLabels[device.condition] || device.condition}</div>
      <div class="stat-foot">
        {device.diagnosisEligible ? '可进入诊断范围' : '缺失/带外，仅展示不推理'}
      </div>
    </div>
  </div>

  <div class="freshness-line">
    最后汇总 {formatDateTime(device.updatedAt)} · 运行状态 {equipmentStatusLabels[device.status] || device.status}
    {#if device.speedHz !== null && device.speedHz !== undefined} · 采集频率 {formatNumber(device.speedHz, ' Hz')}{/if}
  </div>

  <section class="card" style="margin-top:14px" data-testid="monitor-trend">
    <header class="card-header">
      <div>
        <div class="card-title">参数趋势</div>
        <div class="card-subtle">近 24 小时；含阈值参考线与告警区间</div>
      </div>
      <div class="param-tabs">
        {#each paramTabs as param (param)}
          <button type="button" class="btn btn-sm" class:btn-primary={activeParam === param} onclick={() => loadSeries(param)}>{param}</button>
        {/each}
      </div>
    </header>
    <div class="card-pad">
      {#if seriesError}
        <ErrorState error={seriesError} title="趋势加载失败" onretry={() => loadSeries(activeParam)} />
      {:else}
        <TrendChart
          title={activeParam ? `${activeParam} 趋势` : '参数趋势'}
          subtitle="数据来自服务端时序，无数据时不留空线"
          series={[{ name: activeParam || '测点', data: series }]}
          {thresholds}
          loading={seriesLoading}
          height={260}
        />
      {/if}
    </div>
  </section>

  <section class="card" style="margin-top:14px">
    <header class="card-header">
      <div>
        <div class="card-title">测点最新值</div>
        <div class="card-subtle">仅展示服务端 latest；离线测点不展示旧值作为“当前值”</div>
      </div>
      <span class="badge badge-gray">{(device.points || []).length} 个测点</span>
    </header>
    {#if !device.points || device.points.length === 0}
      <EmptyState
        icon="⌁"
        title="暂无测点"
        description="该设备尚未配置测点。先到测点页面新增测点并配置四级阈值，再接入 1 Hz 上报。"
      >
        {#if can('point:read')}
          <button type="button" class="btn btn-sm" onclick={() => navigate(`/points?equipmentId=${device?.id}`)}>配置测点</button>
        {/if}
      </EmptyState>
    {:else}
      <div class="table-wrap">
        <table class="data-table" data-testid="monitor-points-table">
          <thead>
            <tr>
              <th>测点</th>
              <th>参数</th>
              <th>最新值</th>
              <th>数据时间</th>
              <th>在线</th>
              <th>告警</th>
              <th>最后上报</th>
            </tr>
          </thead>
          <tbody>
            {#each device.points as point (point.pointId)}
              <tr data-testid="monitor-point-row" class:row-offline={!point.online} class:row-alarm={point.alarmFlag}>
                <td>
                  <div class="cell-strong cell-mono">{point.pointCode}</div>
                  <div class="cell-muted">#{point.pointId}</div>
                </td>
                <td class="cell-mono">{point.paramCode}</td>
                <td>
                  {#if point.online}
                    <span class="cell-strong">{formatNumber(point.value, point.unit ? ` ${point.unit}` : '')}</span>
                  {:else}
                    <span class="cell-muted">—（已置灰）</span>
                  {/if}
                </td>
                <td class="cell-muted">{formatDateTime(point.ts)}</td>
                <td>
                  <span class="online-pill" class:online={point.online} class:offline={!point.online}>
                    <span class="online-dot" aria-hidden="true"></span>{point.online ? '在线' : '离线'}
                  </span>
                </td>
                <td>
                  {#if point.alarmFlag}<button type="button" class="btn-link" onclick={() => openAlarms()} title="查看告警详情"><span class="badge badge-red">有告警</span></button>{:else}<span class="badge badge-gray">无</span>{/if}
                </td>
                <td class="cell-muted">{formatDateTime(point.lastSeenAt)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </section>

  <section class="card" style="margin-top:14px">
    <header class="card-header">
      <div>
        <div class="card-title">数据质量事件</div>
        <div class="card-subtle">乱序、坏质量、超量程、恒值与缺失窗口，均由服务端质量规则写入</div>
      </div>
      <span class="badge badge-gray">最近 20 条</span>
    </header>
    {#if quality.length === 0}
      <EmptyState icon="✓" title="暂无质量事件" description="当前设备最近没有乱序/坏质量/超量程/恒值/缺失窗口记录。" />
    {:else}
      <div class="table-wrap">
        <table class="data-table" data-testid="quality-table">
          <thead>
            <tr>
              <th>类型</th>
              <th>测点</th>
              <th>发生时间</th>
              <th>详情</th>
            </tr>
          </thead>
          <tbody>
            {#each quality as event (event.id)}
              <tr>
                <td><span class="badge badge-amber">{qualityEventLabels[event.type] || event.type}</span></td>
                <td class="cell-mono">{event.pointId || '设备级'}</td>
                <td class="cell-muted">{formatDateTime(event.ts)}</td>
                <td class="cell-muted" style="max-width:360px;word-break:break-word">{detailText(event.detail)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </section>
{/if}

<Modal open={alarmOpen} title="设备告警详情" size="wide" onclose={() => (alarmOpen = false)}>
  {#if alarmsLoading}
    <LoadingState label="正在加载告警…" rows={3} />
  {:else if alarms.length === 0}
    <EmptyState icon="⚠" title="暂无告警" description="该设备当前没有告警记录。" />
  {:else}
    <div class="table-wrap">
      <table class="data-table">
        <thead><tr><th>等级</th><th>类型</th><th>参数</th><th>值 / 阈值</th><th>时间</th><th>状态</th></tr></thead>
        <tbody>
          {#each alarms as alarm (alarm.id)}
            <tr>
              <td><span class="badge {alarmLevelClass(alarm.level)}">{alarmLevelLabels[alarm.level]}</span></td>
              <td>{alarm.type}</td>
              <td class="cell-mono">{alarm.paramCode}</td>
              <td>{formatNumber(alarm.value, '')} / {formatNumber(alarm.thresholdValue, '')}</td>
              <td class="cell-muted">{formatDateTime(alarm.firstTs)}</td>
              <td class="cell-muted">{alarm.status === 'OPEN' ? '待处理' : '已处理'}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <div class="card-pad"><button type="button" class="btn btn-sm" onclick={() => navigate(`/alarms?deviceId=${device?.id}`)}>进入告警中心</button></div>
  {/if}
</Modal>
