<script lang="ts">
  import { onMount } from 'svelte'
  import { getAlarm, handleAlarm, listAlarms } from '../api/alarms'
  import { listEquipments } from '../api/equipments'
  import { convertAlarmToFault, generateAdvice, listAdvices } from '../api/p1'
  import { getMonitorOverview } from '../api/monitor'
  import { isApiError } from '../api/client'
  import type { Advice, Alarm, AlarmLevel, AlarmStatus, AlarmType, Equipment, MonitorOverview, Page } from '../api/types'
  import AdviceCard from '../components/AdviceCard.svelte'
  import ChartPanel from '../components/ChartPanel.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import Modal from '../components/Modal.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import { navigate, queryParam } from '../router'
  import { alarmFeed, dedupeAlarms, resetAlarmFeed, startAlarmFeed, stopAlarmFeed } from '../stores/alarmFeed'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import {
    ALARM_LEVELS,
    alarmDelta,
    alarmLevelDistribution,
    alarmPeak,
    alarmTrendHasData,
    buildAlarmTrend
  } from '../utils/chartData'
  import {
    alarmLevelClass,
    alarmLevelLabels,
    alarmStatusLabels,
    alarmTypeLabels,
    equipmentTypeLabels,
    formatDateTime,
    formatNumber,
    toDateTimeInput
  } from '../utils/format'

  const levels: AlarmLevel[] = ['WARNING', 'ALARM', 'CRITICAL', 'STOP']
  const types: AlarmType[] = ['THRESHOLD', 'OFFLINE', 'FLAT_VALUES']
  const statuses: AlarmStatus[] = ['OPEN', 'HANDLED']

  let data = $state<Page<Alarm> | null>(null)
  let equipmentOptions = $state<Equipment[]>([])
  let overview = $state<MonitorOverview | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let actionError = $state<unknown>(null)
  let requestedSeq = 0

  let deviceId = $state(queryParam('deviceId') || '')
  let level = $state<AlarmLevel | ''>('')
  let type = $state<AlarmType | ''>('')
  let status = $state<AlarmStatus | ''>('')
  let from = $state(queryParam('from') ? toDateTimeInput(queryParam('from')) : '')
  let to = $state(queryParam('to') ? toDateTimeInput(queryParam('to')) : '')
  let sort = $state<'lastTs' | 'occurrence' | 'level'>('lastTs')
  let page = $state(1)
  let size = $state(20)

  let selected = $state<Alarm | null>(null)
  let detailOpen = $state(false)
  let detailLoading = $state(false)
  let detailError = $state<unknown>(null)
  let note = $state('')
  let handleBusy = $state(false)
  let handleError = $state<unknown>(null)
  let seenReceived = $state(0)
  let adviceOpen = $state(false)
  let adviceAlarm = $state<Alarm | null>(null)
  let advice = $state<Advice | null>(null)
  let adviceLoading = $state(false)
  let adviceError = $state<unknown>(null)
  let convertBusy = $state<string>('')
  let trendAlarms = $state<Alarm[]>([])
  let previousAlarms = $state<Alarm[]>([])
  let previousLoaded = $state(false)
  let trendLoading = $state(false)
  let trendError = $state<unknown>(null)

  const rows = $derived.by(() => {
    const items = dedupeAlarms(data?.items ?? [])
    if (sort === 'occurrence') return [...items].sort((a, b) => b.occurrenceCount - a.occurrenceCount)
    if (sort === 'level') {
      const rank: Record<AlarmLevel, number> = { WARNING: 1, ALARM: 2, CRITICAL: 3, STOP: 4 }
      return [...items].sort((a, b) => rank[b.level] - rank[a.level])
    }
    return [...items].sort((a, b) => new Date(b.lastTs).getTime() - new Date(a.lastTs).getTime())
  })
  const equipmentById = $derived(new Map(equipmentOptions.map((item) => [item.id, item])))
  const newCount = $derived(Math.max(0, $alarmFeed.received - seenReceived))
  const liveItems = $derived($alarmFeed.items.slice(0, 6))

  async function load(silent = false): Promise<void> {
    const seq = ++requestedSeq
    if (!silent) loading = true
    error = null
    try {
      const result = await listAlarms({
        deviceId,
        level,
        type,
        status,
        from: from ? new Date(from).toISOString() : '',
        to: to ? new Date(to).toISOString() : '',
        page,
        size
      })
      if (seq !== requestedSeq) return
      data = result
      if (seq === requestedSeq) seenReceived = $alarmFeed.received
    } catch (err) {
      if (seq === requestedSeq) error = err
    } finally {
      if (seq === requestedSeq) loading = false
    }
  }

  async function fetchAlarmWindow(start: Date, end: Date): Promise<Alarm[]> {
    const items: Alarm[] = []
    for (let nextPage = 1; nextPage <= 3; nextPage += 1) {
      const result = await listAlarms({
        deviceId,
        level,
        type,
        status,
        from: start.toISOString(),
        to: end.toISOString(),
        page: nextPage,
        size: 200
      })
      items.push(...result.items)
      if (items.length >= result.total || result.items.length === 0) break
    }
    return items
  }

  async function loadTrend(): Promise<void> {
    if (!can('alarm:read')) return
    trendLoading = true
    trendError = null
    const end = to ? new Date(to) : new Date()
    const start = from ? new Date(from) : new Date(end.getTime() - 24 * 3600 * 1000)
    const customWindow = Boolean(from || to)
    try {
      trendAlarms = await fetchAlarmWindow(start, end)
      if (customWindow) {
        previousAlarms = []
        previousLoaded = false
      } else {
        const span = Math.max(3600 * 1000, end.getTime() - start.getTime())
        previousAlarms = await fetchAlarmWindow(new Date(start.getTime() - span), start)
        previousLoaded = true
      }
    } catch (err) {
      trendAlarms = []
      previousAlarms = []
      previousLoaded = false
      trendError = err
    } finally {
      trendLoading = false
    }
  }

  function drillTrend(params: { dataIndex?: number }): void {
    const bucket = trendBuckets[params.dataIndex ?? -1]
    if (!bucket) return
    const start = new Date(bucket.key)
    from = toDateTimeInput(start.toISOString())
    to = toDateTimeInput(new Date(start.getTime() + 3600 * 1000).toISOString())
    page = 1
    void load()
    void loadTrend()
  }

  async function loadEquipments(): Promise<void> {
    try {
      equipmentOptions = (await listEquipments({ page: 1, size: 200 })).items
    } catch {
      equipmentOptions = []
    }
  }

  onMount(() => {
    void load()
    void loadEquipments()
    void loadTrend()
    if (can('monitor:read')) {
      getMonitorOverview()
        .then((value) => {
          overview = value
        })
        .catch(() => {
          overview = null
        })
    }
    resetAlarmFeed()
    startAlarmFeed()
    seenReceived = $alarmFeed.received
    return () => stopAlarmFeed()
  })

  function search(event: SubmitEvent): void {
    event.preventDefault()
    page = 1
    void load()
    void loadTrend()
  }

  function reset(): void {
    deviceId = ''
    level = ''
    type = ''
    status = ''
    from = ''
    to = ''
    page = 1
    void load()
    void loadTrend()
  }

  function changePage(next: number): void {
    page = next
    void load()
  }

  async function openDetail(alarm: Alarm): Promise<void> {
    selected = alarm
    detailOpen = true
    note = ''
    handleError = null
    detailLoading = true
    detailError = null
    try {
      selected = await getAlarm(alarm.id)
    } catch (err) {
      detailError = err
    } finally {
      detailLoading = false
    }
  }

  function closeDetail(): void {
    detailOpen = false
    selected = null
    note = ''
    handleError = null
  }

  async function submitHandle(): Promise<void> {
    if (!selected || !can('alarm:handle')) return
    const trimmed = note.trim()
    if (!trimmed) {
      handleError = new Error('处理说明不能为空')
      return
    }
    handleBusy = true
    handleError = null
    try {
      const result = await handleAlarm(selected.id, trimmed)
      notify(
        'success',
        result.idempotent
          ? `告警 ${selected.id} 已处理（幂等重放，未重复回补）`
          : `告警 ${selected.id} 已处理，回补 ${result.scoreRestored} 分，当前健康度 ${result.healthScore}`
      )
      selected = {
        ...selected,
        status: 'HANDLED',
        restored: !result.idempotent,
        handledAt: result.handledAt,
        handleNote: trimmed
      }
      note = ''
      await load(true)
    } catch (err) {
      handleError = err
      if (isApiError(err)) notify('error', err.display())
    } finally {
      handleBusy = false
    }
  }

  async function openAdvice(alarm: Alarm): Promise<void> {
    adviceAlarm = alarm
    adviceOpen = true
    advice = null
    adviceError = null
    adviceLoading = true
    try {
      const existing = await listAdvices({ alarmId: alarm.id, page: 1, size: 1 })
      if (existing.items[0]) {
        advice = existing.items[0]
      } else {
        advice = await generateAdvice({ alarmId: alarm.id })
      }
    } catch (err) {
      adviceError = err
    } finally {
      adviceLoading = false
    }
  }

  async function convertToFault(alarm: Alarm): Promise<void> {
    if (convertBusy) return
    convertBusy = alarm.id
    try {
      const fault = await convertAlarmToFault(alarm.id, { note: '由告警中心转故障' })
      notify('success', `告警已转故障 ${fault.faultNo}，已进入处理流程`)
      navigate(`/faults/${fault.id}`)
    } catch (err) {
      notify('error', isApiError(err) ? err.display() : '告警转故障失败')
    } finally {
      convertBusy = ''
    }
  }

  const trendBuckets = $derived(buildAlarmTrend(trendAlarms))
  const trendHasData = $derived(alarmTrendHasData(trendBuckets))
  const distribution = $derived(alarmLevelDistribution(trendAlarms))
  const trendPeak = $derived(alarmPeak(trendBuckets))
  const customWindow = $derived(Boolean(from || to))
  const donutDelta = $derived(
    alarmDelta(trendAlarms.length, previousAlarms.length, previousLoaded && !customWindow)
  )

  const trendOption = $derived.by(() => {
    if (!trendHasData) return null
    return {
          grid: { left: 42, right: 16, top: 16, bottom: 48 },
          tooltip: { trigger: 'axis', confine: true, appendToBody: false },
          legend: { bottom: 0, left: 0, itemGap: 14, textStyle: { fontSize: 12, color: '#6b7280' } },
          xAxis: {
            type: 'category',
            data: trendBuckets.map((bucket) => bucket.label),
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
            data: trendBuckets.map((bucket) => bucket[level]),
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
            ...(index === 0 && trendPeak
              ? {
                  markPoint: {
                    symbol: 'pin',
                    symbolSize: 42,
                    itemStyle: { color: '#b91c1c' },
                    label: { fontSize: 10, color: '#ffffff', position: 'top', formatter: '峰值 {c}' },
                    data: [{ name: '峰值时段', coord: [trendPeak.label, trendPeak.total], value: trendPeak.total }]
                  }
                }
              : {})
          }))
        }
  })

  const donutOption = $derived(
    trendAlarms.length === 0
      ? null
      : {
          tooltip: { trigger: 'item', formatter: '{b}：{c} 条（{d}%）' },
          title: {
            text: String(trendAlarms.length),
            subtext:
              donutDelta === null
                ? '告警总数'
                : `较昨日 ${donutDelta >= 0 ? '+' : ''}${donutDelta}`,
            left: '50%',
            top: '34%',
            textAlign: 'center',
            textStyle: { fontSize: 20, fontWeight: 600, color: '#182235' },
            subtextStyle: {
              fontSize: 12,
              color: donutDelta !== null && donutDelta > 0 ? '#dc2626' : '#16a34a'
            }
          },
          legend: { bottom: 0, textStyle: { fontSize: 12, color: '#6b7280' } },
          series: [
            {
              name: '告警等级',
              type: 'pie',
              radius: ['52%', '74%'],
              center: ['50%', '44%'],
              avoidLabelOverlap: true,
              label: { show: false },
              emphasis: { label: { show: true, fontSize: 14, fontWeight: 600 } },
              data: distribution.map((item) => ({
                name: alarmLevelLabels[item.level],
                value: item.count,
                itemStyle: {
                  color:
                    item.level === 'WARNING'
                      ? '#d97706'
                      : item.level === 'ALARM'
                        ? '#dc2626'
                        : item.level === 'CRITICAL'
                          ? '#7c3aed'
                          : '#6b7280'
                }
              }))
            }
          ]
        }
  )
</script>

<PageHeader
  title="告警中心"
  subtitle="四级告警筛选、分布与处理闭环。"
  eyebrow="告警"
>
  {#if newCount > 0}
    <span class="badge badge-amber" data-testid="alarm-new-count">增量 {newCount} 条</span>
  {/if}
  <button type="button" class="btn btn-sm" onclick={() => load()} disabled={loading}>刷新列表</button>
</PageHeader>

{#if overview}
  <div class="stat-grid">
    <div class="stat-card">
      <div class="stat-label">待处理告警</div>
      <div class="stat-value">{overview.openAlarmCount}</div>
      <div class="stat-foot">含阈值与离线告警</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">严重告警</div>
      <div class="stat-value">{overview.criticalAlarmCount}</div>
      <div class="stat-foot">严重与停机合计</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">在线 / 离线设备</div>
      <div class="stat-value" style="font-size: var(--font-size-lg)">{overview.onlineCount} / {overview.offlineCount}</div>
      <div class="stat-foot">自动刷新</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">健康均值</div>
      <div class="stat-value">{overview.healthAvg.toFixed(1)}</div>
      <div class="stat-foot">处理后按规则回补</div>
    </div>
  </div>

{/if}

  <div class="chart-row">
    <ChartPanel
      title="告警等级分布"
      subtitle={customWindow ? '当前筛选窗口，随筛选同步刷新' : '近 24 小时，随筛选同步刷新'}
      option={donutOption}
      height={260}
      loading={trendLoading}
      error={trendError}
      empty={!trendLoading && !trendError && trendAlarms.length === 0}
      emptyTitle="暂无历史数据"
      emptyHint="当前筛选条件下没有告警记录。"
      ariaLabel="告警等级分布环形图，中心显示总数与较昨日变化"
      summary={trendAlarms.length ? `共 ${trendAlarms.length} 条${donutDelta === null ? '' : ` · 较昨日 ${donutDelta >= 0 ? '+' : ''}${donutDelta}`}` : '暂无告警'}
      onretry={loadTrend}
    />
    <ChartPanel
      title={customWindow ? '筛选窗口告警趋势' : '近 24 小时告警趋势'}
      subtitle="按小时堆叠、四级分色，点击柱体下钻"
      option={trendOption}
      height={260}
      loading={trendLoading}
      error={trendError}
      empty={!trendLoading && !trendError && !trendHasData}
      emptyTitle="暂无历史数据"
      emptyHint="当前筛选条件下没有按小时的告警记录。"
      ariaLabel="告警趋势图，含峰值标记，可点击下钻"
      summary={trendHasData ? `峰值 ${trendPeak?.total ?? 0} 条（${trendPeak?.label ?? '—'}），共 ${trendAlarms.length} 条` : '暂无告警'}
      onpointclick={drillTrend}
      onretry={loadTrend}
    />
  </div>
{#if actionError}
  <div class="error-banner" role="alert" style="margin:14px 0">
    <span aria-hidden="true">!</span>
    <div>
      {isApiError(actionError) ? actionError.message : '操作失败'}
    </div>
    <button type="button" class="icon-btn" aria-label="关闭" onclick={() => (actionError = null)}>×</button>
  </div>
{/if}

<div class="alarm-layout">
  <div>
    <section class="card">
      <form class="filter-bar" onsubmit={search}>
        <div class="field" style="min-width:170px">
          <label for="alarm-device">设备名称</label>
          <select id="alarm-device" class="select" bind:value={deviceId} onchange={() => { page = 1; load() }}>
            <option value="">全部设备</option>
            {#each equipmentOptions as equipment (equipment.id)}
              <option value={equipment.id}>{equipment.name}</option>
            {/each}
          </select>
        </div>
        <div class="field" style="min-width:110px">
          <label for="alarm-level">等级</label>
          <select id="alarm-level" class="select" bind:value={level}>
            <option value="">全部</option>
            {#each levels as item (item)}<option value={item}>{alarmLevelLabels[item]}</option>{/each}
          </select>
        </div>
        <div class="field" style="min-width:120px">
          <label for="alarm-type">类型</label>
          <select id="alarm-type" class="select" bind:value={type}>
            <option value="">全部</option>
            {#each types as item (item)}<option value={item}>{alarmTypeLabels[item]}</option>{/each}
          </select>
        </div>
        <div class="field" style="min-width:110px">
          <label for="alarm-status">状态</label>
          <select id="alarm-status" class="select" bind:value={status}>
            <option value="">全部</option>
            {#each statuses as item (item)}<option value={item}>{alarmStatusLabels[item]}</option>{/each}
            <option value="OBSERVING" disabled>观察中（暂不支持）</option>
            <option value="IGNORED" disabled>已忽略（暂不支持）</option>
          </select>
        </div>
        <div class="field" style="min-width:165px">
          <label for="alarm-from">开始时间</label>
          <input id="alarm-from" class="input" type="datetime-local" bind:value={from} />
        </div>
        <div class="field" style="min-width:165px">
          <label for="alarm-to">结束时间</label>
          <input id="alarm-to" class="input" type="datetime-local" bind:value={to} />
        </div>
        <div class="field" style="min-width:140px">
          <label for="alarm-sort">排序（当前页）</label>
          <select id="alarm-sort" class="select" bind:value={sort}>
            <option value="lastTs">最后发生时间</option>
            <option value="occurrence">发生次数</option>
            <option value="level">告警等级</option>
          </select>
        </div>
        <div class="field" style="min-width:80px">
          <label for="alarm-size">每页</label>
          <select id="alarm-size" class="select" bind:value={size} onchange={() => { page = 1; load() }}>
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
        <LoadingState label="正在加载告警列表…" rows={5} />
      {:else if error && !data}
        <ErrorState {error} title="告警列表加载失败" onretry={() => load()} />
      {:else if data && rows.length === 0}
        <EmptyState
          icon="⚠"
          title="当前条件下没有告警"
          description="连续 3 点越限、60 s 无有效数据或连续 20 点恒值才会生成告警；同键同 UTC 日只展示 1 条。"
        />
      {:else if data}
        <div class="table-wrap">
          <table class="data-table" data-testid="alarm-table">
            <thead>
              <tr>
                <th>负责人</th>
                <th>设备分类</th>
                <th>设备名称</th>
                <th>告警名称</th>
                <th>告警等级</th>
                <th>告警时间</th>
                <th>处理状态</th>
                <th style="width:130px">操作</th>
              </tr>
            </thead>
            <tbody>
              {#each rows as alarm (alarm.id)}
                <tr data-testid="alarm-row" class:row-alarm={alarm.status === 'OPEN'}>
                  <td class="cell-muted">—</td>
                  <td>{equipmentById.get(alarm.deviceId)?.type ? equipmentTypeLabels[equipmentById.get(alarm.deviceId)?.type || 'OTHER'] : '—'}</td>
                  <td>
                    <div class="cell-strong">{equipmentById.get(alarm.deviceId)?.name || `设备 #${alarm.deviceId}`}</div>
                    <div class="cell-muted">{equipmentById.get(alarm.deviceId)?.code || alarm.paramCode}</div>
                  </td>
                  <td>
                    <div>{alarmTypeLabels[alarm.type] || '告警'} · {alarm.paramCode}</div>
                    <div class="cell-muted">{formatNumber(alarm.value, '')} / 阈值 {formatNumber(alarm.thresholdValue, '')} · {alarm.occurrenceCount} 次</div>
                  </td>
                  <td><span class="badge {alarmLevelClass(alarm.level)}">{alarmLevelLabels[alarm.level]}</span></td>
                  <td class="cell-muted">
                    <div>{formatDateTime(alarm.lastTs)}</div>
                    <div class="cell-muted">首次 {formatDateTime(alarm.firstTs)}</div>
                  </td>
                  <td>
                    <div class="cell-actions" style="gap:4px">
                      <span class="badge {alarm.status === 'OPEN' ? 'badge-amber' : 'badge-green'}">
                        {alarmStatusLabels[alarm.status]}
                      </span>
                      {#if alarm.restored}<span class="badge badge-green">已回补</span>{:else if alarm.scoreDelta !== 0}<span class="badge badge-gray">扣 {Math.abs(alarm.scoreDelta)} 分</span>{/if}
                    </div>
                  </td>
                  <td>
                    <div class="cell-actions">
                      <button type="button" class="btn-link" onclick={() => openDetail(alarm)}>查看</button>
                      {#if can('alarm:handle') && alarm.status === 'OPEN'}
                        <button type="button" class="btn-link" onclick={() => openDetail(alarm)} data-testid="alarm-handle-entry">处理</button>
                      {/if}
                      {#if can('fault:write') && alarm.status === 'OPEN'}
                        <button type="button" class="btn-link" onclick={() => convertToFault(alarm)} disabled={convertBusy === alarm.id} data-testid="alarm-to-fault">
                          转故障
                        </button>
                      {/if}
                      {#if can('ai:diagnose') && ['CRITICAL', 'STOP'].includes(alarm.level)}
                        <button type="button" class="btn-link" onclick={() => openAdvice(alarm)} data-testid="alarm-ai-advice">AI 建议</button>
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
        <EmptyState icon="◌" title="暂无数据" description="请调整筛选条件后重试。" />
      {/if}
    </section>
  </div>

  <aside class="card alarm-live" data-testid="alarm-live">
    <header class="card-header">
      <div>
        <div class="card-title">实时增量</div>
        <div class="card-subtle">实时推送优先，断线自动恢复</div>
      </div>
      <span class="badge {$alarmFeed.status === 'live' ? 'badge-green' : $alarmFeed.status === 'error' ? 'badge-red' : 'badge-amber'}">
        {$alarmFeed.status === 'live' ? '实时' : $alarmFeed.status === 'error' ? '异常' : '轮询'}
      </span>
    </header>
    <div class="card-pad">
      <div class="health-row"><span class="health-label">游标</span><span class="cell-mono">{$alarmFeed.cursor}</span></div>
      <div class="health-row"><span class="health-label">本次接收</span><span>{$alarmFeed.received} 条</span></div>
      <div class="health-row"><span class="health-label">最后更新</span><span class="cell-muted">{formatDateTime($alarmFeed.lastUpdated)}</span></div>
      {#if $alarmFeed.lastError}
        <div class="field-hint" style="color:var(--amber);margin-top:6px">{$alarmFeed.lastError}</div>
      {/if}

      <div class="alarm-live-title">最新告警事件</div>
      {#if liveItems.length === 0}
        <div class="chart-empty" style="padding:18px 8px">
          <strong>暂无增量</strong>
          <span style="text-align:center">收到新增、升级或处理完成事件后会出现在这里；同一条告警不重复展示。</span>
        </div>
      {:else}
        <ul class="alarm-live-list">
          {#each liveItems as alarm (alarm.id)}
            <li>
              <span class="badge {alarmLevelClass(alarm.level)}">{alarmLevelLabels[alarm.level]}</span>
              <div>
                <div class="cell-strong">{alarmTypeLabels[alarm.type] || alarm.type} · 设备 #{alarm.deviceId}</div>
                <div class="cell-muted">{formatDateTime(alarm.lastTs)} · 次数 {alarm.occurrenceCount}</div>
              </div>
            </li>
          {/each}
        </ul>
      {/if}
      <div class="timeline-note" style="margin-top:10px">
        <span aria-hidden="true">ⓘ</span>
        <span>刷新列表会同步接收计数；推送断线后自动续传，不重复展示同一条告警。</span>
      </div>
    </div>
  </aside>
</div>

<Modal open={detailOpen} title={selected ? `告警 #${selected.id} 详情` : '告警详情'} size="wide" onclose={closeDetail}>
  {#if detailLoading}
    <LoadingState label="正在加载告警详情…" rows={3} />
  {:else if detailError && !selected}
    <ErrorState error={detailError} title="告警详情加载失败" />
  {:else if selected}
    <div class="kv-grid">
      <div class="kv"><div class="kv-label">等级</div><div class="kv-value"><span class="badge {alarmLevelClass(selected.level)}">{alarmLevelLabels[selected.level]}</span></div></div>
      <div class="kv"><div class="kv-label">状态</div><div class="kv-value">{alarmStatusLabels[selected.status]}</div></div>
      <div class="kv"><div class="kv-label">类型</div><div class="kv-value">{alarmTypeLabels[selected.type]}</div></div>
      <div class="kv"><div class="kv-label">设备 / 测点</div><div class="kv-value">#{selected.deviceId} / {selected.pointId || '设备级'}</div></div>
      <div class="kv"><div class="kv-label">参数</div><div class="kv-value cell-mono">{selected.paramCode}</div></div>
      <div class="kv"><div class="kv-label">值 / 阈值</div><div class="kv-value">{formatNumber(selected.value)} / {formatNumber(selected.thresholdValue)}</div></div>
      <div class="kv"><div class="kv-label">连续点数</div><div class="kv-value">{selected.occurrenceCount}</div></div>
      <div class="kv"><div class="kv-label">健康影响</div><div class="kv-value">{selected.scoreDelta === 0 ? '无影响' : `扣 ${Math.abs(selected.scoreDelta)} 分`} {selected.restored ? '（已回补）' : ''}</div></div>
      <div class="kv"><div class="kv-label">首次发生</div><div class="kv-value">{formatDateTime(selected.firstTs)}</div></div>
      <div class="kv"><div class="kv-label">最后发生</div><div class="kv-value">{formatDateTime(selected.lastTs)}</div></div>
      {#if selected.handledAt}
        <div class="kv"><div class="kv-label">处理时间</div><div class="kv-value">{formatDateTime(selected.handledAt)}</div></div>
        <div class="kv"><div class="kv-label">处理人</div><div class="kv-value">{selected.handledBy || '—'}</div></div>
        <div class="kv span-2"><div class="kv-label">处理说明</div><div class="kv-value">{selected.handleNote || '—'}</div></div>
      {/if}
    </div>

    <div class="timeline-note" style="margin-top:12px">
      <span aria-hidden="true">ⓘ</span>
      <span>处理完成后状态置为「已处理」并首次回补该告警扣分；重复提交只返回幂等结果，不重复回补。操作全程审计。</span>
    </div>

    {#if selected.status === 'OPEN' && can('alarm:handle')}
      <div class="form-section" style="margin-top:16px">
        <div class="form-section-head"><span class="form-section-title">处理告警</span></div>
        <div class="form-section-body">
          <div class="field">
            <label for="alarm-note">处理说明 <span class="required">*</span></label>
            <textarea id="alarm-note" class="textarea" bind:value={note} maxlength="512" placeholder="例如：已现场复位并更换传感器，观察 10 分钟"></textarea>
          </div>
          {#if handleError}
            <div class="form-error" role="alert">
              {isApiError(handleError) ? handleError.message : handleError instanceof Error ? handleError.message : '处理失败'}
            </div>
          {/if}
        </div>
      </div>
    {:else if selected.status === 'OPEN'}
      <div class="field-hint" style="margin-top:12px">当前角色没有 alarm:handle 权限，仅可查看告警。</div>
    {:else}
      <div class="info-banner" style="margin-top:12px">该告警已处理；重复处理会返回幂等结果，不再回补健康度。</div>
    {/if}
  {:else}
    <EmptyState icon="◌" title="告警不存在" description="记录可能已被清理。" />
  {/if}

  {#if selected && selected.status === 'OPEN' && can('alarm:handle')}
    <div class="modal-foot" style="padding:14px 0 0;border-top:1px solid var(--line);margin-top:14px;justify-content:flex-end">
      <button type="button" class="btn btn-sm" onclick={closeDetail} disabled={handleBusy}>取消</button>
      <button type="button" class="btn btn-sm btn-primary" onclick={submitHandle} disabled={handleBusy || !note.trim()} data-testid="alarm-handle-submit">
        {handleBusy ? '提交中…' : '标记已处理'}
      </button>
    </div>
  {/if}
</Modal>


<Modal open={adviceOpen} title={adviceAlarm ? `AI 建议 · 告警 #${adviceAlarm.id}` : 'AI 建议'} size="wide" onclose={() => (adviceOpen = false)}>
  {#if adviceLoading}
    <LoadingState label="正在生成建议，通常 15 秒内完成…" rows={4} />
  {:else if adviceError}
    <ErrorState error={adviceError} title="AI 建议不可用" />
    <div class="info-banner" style="margin-top:10px">
      请先在故障/诊断中补齐机理结论；没有机理结论时不会调用大模型。
    </div>
  {:else if advice}
    <AdviceCard {advice} onupdated={(next) => (advice = next)} />
    {#if advice.status === 'DEGRADED' || advice.status === 'FAILED'}
      <div class="warn-banner" style="margin-top:10px">AI 生成失败时已自动降级规则建议；可点「重新生成建议」重试。</div>
    {/if}
  {:else}
    <EmptyState icon="✦" title="建议生成中" description="严重告警由 worker 异步生成；可关闭后稍后刷新，或直接重试。" />
  {/if}
</Modal>
