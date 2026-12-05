<script lang="ts">
  import { onMount } from 'svelte'
  import { getAlarm, handleAlarm, listAlarms } from '../api/alarms'
  import { convertAlarmToFault, generateAdvice, listAdvices } from '../api/p1'
  import { getMonitorOverview } from '../api/monitor'
  import { isApiError } from '../api/client'
  import type { Advice, Alarm, AlarmLevel, AlarmStatus, AlarmType, MonitorOverview, Page } from '../api/types'
  import AdviceCard from '../components/AdviceCard.svelte'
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
    alarmLevelClass,
    alarmLevelLabels,
    alarmStatusLabels,
    alarmTypeLabels,
    formatDateTime,
    formatNumber
  } from '../utils/format'

  const levels: AlarmLevel[] = ['WARNING', 'ALARM', 'CRITICAL', 'STOP']
  const types: AlarmType[] = ['THRESHOLD', 'OFFLINE', 'FLAT_VALUES']
  const statuses: AlarmStatus[] = ['OPEN', 'HANDLED']

  let data = $state<Page<Alarm> | null>(null)
  let overview = $state<MonitorOverview | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let actionError = $state<unknown>(null)
  let requestedSeq = 0

  let deviceId = $state(queryParam('deviceId') || '')
  let level = $state<AlarmLevel | ''>('')
  let type = $state<AlarmType | ''>('')
  let status = $state<AlarmStatus | ''>('')
  let from = $state('')
  let to = $state('')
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

  const rows = $derived.by(() => {
    const items = dedupeAlarms(data?.items ?? [])
    if (sort === 'occurrence') return [...items].sort((a, b) => b.occurrenceCount - a.occurrenceCount)
    if (sort === 'level') {
      const rank: Record<AlarmLevel, number> = { WARNING: 1, ALARM: 2, CRITICAL: 3, STOP: 4 }
      return [...items].sort((a, b) => rank[b.level] - rank[a.level])
    }
    return [...items].sort((a, b) => new Date(b.lastTs).getTime() - new Date(a.lastTs).getTime())
  })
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

  onMount(() => {
    void load()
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
      if (isApiError(err)) notify('error', err.display(), err.requestId)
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
      notify('success', `告警已转故障 ${fault.faultNo}，状态 ${fault.status}`)
      navigate(`/faults/${fault.id}`)
    } catch (err) {
      notify('error', isApiError(err) ? err.display() : '告警转故障失败', isApiError(err) ? err.requestId : undefined)
    } finally {
      convertBusy = ''
    }
  }

  function requestIdOf(err: unknown): string {
    return isApiError(err) ? err.requestId : ''
  }
</script>

<PageHeader
  title="告警中心"
  subtitle="阈值/离线/恒值告警按 dedupKey 同日去重；处理告警幂等回补健康度。列表受组织闭包约束，OPEN 告警含 OFFLINE。"
  eyebrow="P0-B / 告警"
>
  {#if newCount > 0}
    <span class="badge badge-amber" data-testid="alarm-new-count">增量 {newCount} 条</span>
  {/if}
  <button type="button" class="btn btn-sm" onclick={() => load()} disabled={loading}>刷新列表</button>
</PageHeader>

{#if overview}
  <div class="stat-grid">
    <div class="stat-card">
      <div class="stat-label">OPEN 告警</div>
      <div class="stat-value">{overview.openAlarmCount}</div>
      <div class="stat-foot">含阈值与离线告警</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">严重告警</div>
      <div class="stat-value">{overview.criticalAlarmCount}</div>
      <div class="stat-foot">CRITICAL + STOP 合计</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">在线 / 离线设备</div>
      <div class="stat-value" style="font-size:22px">{overview.onlineCount} / {overview.offlineCount}</div>
      <div class="stat-foot">3 s 监测刷新</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">健康均值</div>
      <div class="stat-value">{overview.healthAvg.toFixed(1)}</div>
      <div class="stat-foot">处理后按 scoreDelta 回补</div>
    </div>
  </div>
{/if}

{#if actionError}
  <div class="error-banner" role="alert" style="margin:14px 0">
    <span aria-hidden="true">!</span>
    <div>
      {isApiError(actionError) ? actionError.message : '操作失败'}
      {#if requestIdOf(actionError)}<span class="request-id">requestId: {requestIdOf(actionError)}</span>{/if}
    </div>
    <button type="button" class="icon-btn" aria-label="关闭" onclick={() => (actionError = null)}>×</button>
  </div>
{/if}

<div class="alarm-layout">
  <div>
    <section class="card">
      <form class="filter-bar" onsubmit={search}>
        <div class="field" style="min-width:120px">
          <label for="alarm-device">设备 ID</label>
          <input id="alarm-device" class="input" bind:value={deviceId} placeholder="数字 ID" inputmode="numeric" />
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
                <th>等级 / 状态</th>
                <th>类型</th>
                <th>设备 / 测点</th>
                <th>参数</th>
                <th>值 / 阈值</th>
                <th>次数</th>
                <th>首次 / 最后</th>
                <th>扣分</th>
                <th style="width:130px">操作</th>
              </tr>
            </thead>
            <tbody>
              {#each rows as alarm (alarm.dedupKey)}
                <tr data-testid="alarm-row" class:row-alarm={alarm.status === 'OPEN'}>
                  <td>
                    <div class="cell-actions" style="gap:4px">
                      <span class="badge {alarmLevelClass(alarm.level)}">{alarmLevelLabels[alarm.level]}</span>
                      <span class="badge {alarm.status === 'OPEN' ? 'badge-red' : 'badge-green'}">
                        {alarmStatusLabels[alarm.status]}
                      </span>
                    </div>
                  </td>
                  <td>{alarmTypeLabels[alarm.type] || alarm.type}</td>
                  <td>
                    <div class="cell-mono">设备 #{alarm.deviceId}</div>
                    <div class="cell-muted">测点 {alarm.pointId || '设备级'}</div>
                  </td>
                  <td class="cell-mono">{alarm.paramCode}</td>
                  <td>
                    <div>{formatNumber(alarm.value, '')}</div>
                    <div class="cell-muted">阈值 {formatNumber(alarm.thresholdValue, '')}</div>
                  </td>
                  <td>{alarm.occurrenceCount}</td>
                  <td class="cell-muted">
                    <div>{formatDateTime(alarm.firstTs)}</div>
                    <div>{formatDateTime(alarm.lastTs)}</div>
                  </td>
                  <td>
                    <span class="badge badge-gray">{alarm.scoreDelta}</span>
                    {#if alarm.restored}<div class="cell-muted" style="font-size:10.5px">已回补</div>{/if}
                  </td>
                  <td>
                    <div class="cell-actions">
                      <button type="button" class="btn-link" onclick={() => openDetail(alarm)}>详情</button>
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
        <div class="card-title">增量变更</div>
        <div class="card-subtle">SSE 主通道 + 10 s 游标轮询兜底</div>
      </div>
      <span class="badge {$alarmFeed.status === 'live' ? 'badge-green' : $alarmFeed.status === 'error' ? 'badge-red' : 'badge-amber'}">
        {$alarmFeed.status === 'live' ? 'SSE' : $alarmFeed.status === 'error' ? '异常' : '轮询'}
      </span>
    </header>
    <div class="card-pad">
      <div class="health-row"><span class="health-label">游标</span><span class="cell-mono">{$alarmFeed.cursor}</span></div>
      <div class="health-row"><span class="health-label">本次接收</span><span>{$alarmFeed.received} 条</span></div>
      <div class="health-row"><span class="health-label">最后更新</span><span class="cell-muted">{formatDateTime($alarmFeed.lastUpdated)}</span></div>
      {#if $alarmFeed.lastError}
        <div class="field-hint" style="color:var(--amber);margin-top:6px">{$alarmFeed.lastError}</div>
      {/if}

      <div class="alarm-live-title">按 dedupKey 去重后的最新事件</div>
      {#if liveItems.length === 0}
        <div class="chart-empty" style="padding:18px 8px">
          <strong>暂无增量</strong>
          <span style="text-align:center">收到 CREATED / ESCALATED / HANDLED 事件后会出现在这里；同键重复事件不重复展示。</span>
        </div>
      {:else}
        <ul class="alarm-live-list">
          {#each liveItems as alarm (alarm.dedupKey)}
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
        <span>刷新列表会同步游标与接收计数；SSE 断线使用 Last-Event-ID/游标续传，不重复处理同一 dedupKey。</span>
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
      <div class="kv"><div class="kv-label">健康扣分</div><div class="kv-value">{selected.scoreDelta} {selected.restored ? '（已回补）' : ''}</div></div>
      <div class="kv"><div class="kv-label">首次发生</div><div class="kv-value">{formatDateTime(selected.firstTs)}</div></div>
      <div class="kv"><div class="kv-label">最后发生</div><div class="kv-value">{formatDateTime(selected.lastTs)}</div></div>
      <div class="kv span-2"><div class="kv-label">dedupKey</div><div class="kv-value cell-mono" style="word-break:break-all">{selected.dedupKey}</div></div>
      {#if selected.handledAt}
        <div class="kv"><div class="kv-label">处理时间</div><div class="kv-value">{formatDateTime(selected.handledAt)}</div></div>
        <div class="kv"><div class="kv-label">处理人</div><div class="kv-value">{selected.handledBy || '—'}</div></div>
        <div class="kv span-2"><div class="kv-label">处理说明</div><div class="kv-value">{selected.handleNote || '—'}</div></div>
      {/if}
    </div>

    <div class="timeline-note" style="margin-top:12px">
      <span aria-hidden="true">ⓘ</span>
      <span>处理完成后状态置为 HANDLED 并首次回补该告警 scoreDelta；重复调用 idempotent=true，不重复回补。操作写审计（before/after、actor、IP、requestId）。</span>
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
              {#if requestIdOf(handleError)}<span class="request-id">requestId: {requestIdOf(handleError)}</span>{/if}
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
    <LoadingState label="正在读取/生成建议；严重告警由 outbox worker 生成，超过 15s 会提示处理中…" rows={4} />
  {:else if adviceError}
    <ErrorState error={adviceError} title="AI 建议不可用" />
    <div class="info-banner" style="margin-top:10px">
      若返回 MECHANISM_REQUIRED，请先在故障/诊断中补齐机理结论；P1 不会在无机理时调用大模型。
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
