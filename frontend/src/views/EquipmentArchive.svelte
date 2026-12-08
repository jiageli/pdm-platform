<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { listArchive } from '../api/p1'
  import type { ArchiveEvent, ArchiveEventType, Page } from '../api/types'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import { navigate } from '../router'
  import { formatDateTime } from '../utils/format'
  import { archiveEventLabels, eventTypeClass } from '../utils/p1'

  let { id }: { id: string } = $props()

  const allTypes: ArchiveEventType[] = ['ALARM', 'FAULT', 'HAZARD', 'WORKORDER', 'HEALTH', 'ADVICE']
  let selectedTypes = $state<ArchiveEventType[]>([...allTypes])
  let from = $state('')
  let to = $state('')
  let page = $state(1)
  let size = $state(20)
  let data = $state<Page<ArchiveEvent> | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let seq = 0

  async function load(silent = false): Promise<void> {
    const current = ++seq
    if (!silent) loading = true
    error = null
    try {
      const result = await listArchive(id, {
        eventTypes: selectedTypes.join(','),
        from: from ? new Date(from).toISOString() : '',
        to: to ? new Date(to).toISOString() : '',
        page,
        size
      })
      if (current === seq) data = result
    } catch (err) {
      if (current === seq) error = err
    } finally {
      if (current === seq) loading = false
    }
  }

  onMount(() => load())

  function toggleType(type: ArchiveEventType): void {
    selectedTypes = selectedTypes.includes(type)
      ? selectedTypes.filter((item) => item !== type)
      : [...selectedTypes, type]
  }

  function search(event: SubmitEvent): void {
    event.preventDefault()
    page = 1
    void load()
  }

  function changePage(next: number): void {
    page = next
    void load()
  }
</script>

<PageHeader
  title="运行档案"
  subtitle={`设备 #${id} 的告警/故障/隐患/工单/健康/AI 建议事件时间线；equipment_events 只追加，按 (occurred_at, seq) 分页。`}
  eyebrow="业务闭环"
>
  <button type="button" class="btn btn-sm" onclick={() => navigate(`/equipments/${id}`)}>返回设备</button>
  <button type="button" class="btn btn-sm" onclick={() => load()} disabled={loading}>刷新</button>
</PageHeader>

<section class="card">
  <form class="filter-bar" onsubmit={search}>
    <div class="field" style="min-width:260px">
      <div class="field-label">事件类型</div>
      <div class="checkbox-row" style="flex-wrap:wrap">
        {#each allTypes as type (type)}
          <label class="checkbox-row">
            <input type="checkbox" checked={selectedTypes.includes(type)} onchange={() => toggleType(type)} />
            {archiveEventLabels[type]}
          </label>
        {/each}
      </div>
    </div>
    <div class="field" style="min-width:165px">
      <label for="archive-from">开始时间</label>
      <input id="archive-from" class="input" type="datetime-local" bind:value={from} />
    </div>
    <div class="field" style="min-width:165px">
      <label for="archive-to">结束时间</label>
      <input id="archive-to" class="input" type="datetime-local" bind:value={to} />
    </div>
    <div class="field" style="min-width:80px">
      <label for="archive-size">每页</label>
      <select id="archive-size" class="select" bind:value={size} onchange={() => { page = 1; load() }}>
        <option value={10}>10</option><option value={20}>20</option><option value={50}>50</option>
      </select>
    </div>
    <button type="submit" class="btn btn-sm btn-primary">查询</button>
  </form>

  {#if loading && !data}
    <LoadingState label="正在加载运行档案…" rows={6} />
  {:else if error && !data}
    <ErrorState {error} title="运行档案加载失败" onretry={() => load()} />
  {:else if data && data.items.length === 0}
    <EmptyState
      icon="☰"
      title="当前条件下没有档案事件"
      description="告警转故障、工单状态迁移、健康扣分/回补与 AI 建议落库都会追加 equipment_events。"
    />
  {:else if data}
    <div class="card-pad">
      <ol class="archive-timeline" data-testid="archive-list">
        {#each data.items as event (event.seq)}
          <li class="archive-item">
            <div class="archive-dot" aria-hidden="true"></div>
            <div class="archive-content">
              <div class="archive-head">
                <span class="badge {eventTypeClass(event.eventType)}">{archiveEventLabels[event.eventType] || event.eventType}</span>
                <span class="cell-strong">{event.title}</span>
                <span class="cell-muted">seq {event.seq}</span>
              </div>
              <div class="cell-muted" style="font-size: var(--font-size-xs);margin-top:3px">{formatDateTime(event.occurredAt)} · ref {event.refType || '—'} / {event.refId}</div>
              {#if event.summary}<p class="archive-summary">{event.summary}</p>{/if}
            </div>
          </li>
        {/each}
      </ol>
    </div>
    <Pagination page={data.page} size={data.size} total={data.total} onpage={changePage} />
  {:else}
    <EmptyState icon="◌" title="暂无数据" description="请调整筛选条件后重试。" />
  {/if}
</section>
