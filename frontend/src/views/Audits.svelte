<script lang="ts">
  import { onMount } from 'svelte'
  import { getAudit, listAudits } from '../api/audits'
  import type { AuditLog, AuditTargetType, Page } from '../api/types'
  import AuditDiff from '../components/AuditDiff.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import Modal from '../components/Modal.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import { formatDateTime, prettyJson } from '../utils/format'

  let data = $state<Page<AuditLog> | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)

  let actor = $state('')
  let action = $state('')
  let targetType = $state<AuditTargetType | ''>('')
  let targetId = $state('')
  let from = $state('')
  let to = $state('')
  let page = $state(1)
  let size = $state(20)

  let detailOpen = $state(false)
  let detail = $state<AuditLog | null>(null)
  let detailLoading = $state(false)
  let detailError = $state<unknown>(null)
  let requestSeq = 0

  // requirement §4/F7：targetType 合法集合 17 类（P0 六类 + P1 十一类）。
  const targetTypes: AuditTargetType[] = [
    'equipment',
    'parameter',
    'sensor',
    'point',
    'threshold',
    'import',
    'fault',
    'hazard',
    'workorder',
    'ai_diagnosis',
    'ai_advice',
    'qa_session',
    'qa_message',
    'knowledge_base',
    'knowledge_document',
    'alarm',
    'device_token'
  ]
  const quickActions = [
    'EQUIPMENT_CREATE',
    'EQUIPMENT_UPDATE',
    'EQUIPMENT_DELETE',
    'EQUIPMENT_RESTORE',
    'EQUIPMENT_IMPORT_COMMIT',
    'THRESHOLD_UPDATE',
    'PARAMETER_DELETE',
    'SENSOR_DELETE',
    'FAULT_CREATE',
    'FAULT_CLOSE',
    'HAZARD_CREATE',
    'HAZARD_CLOSE',
    'WORKORDER_CREATE',
    'WORKORDER_TRANSITION',
    'AI_DIAGNOSE',
    'AI_ADVICE',
    'AI_ASK',
    'AI_REGENERATE',
    'KB_CREATE',
    'KB_DOC_CREATE'
  ]

  async function load(): Promise<void> {
    const seq = ++requestSeq
    loading = true
    error = null
    try {
      const result = await listAudits({
        actor,
        action,
        targetType,
        targetId,
        from: from ? new Date(from).toISOString() : '',
        to: to ? new Date(to).toISOString() : '',
        page,
        size
      })
      if (seq === requestSeq) data = result
    } catch (err) {
      if (seq === requestSeq) error = err
    } finally {
      if (seq === requestSeq) loading = false
    }
  }

  onMount(load)

  function search(event: SubmitEvent): void {
    event.preventDefault()
    page = 1
    void load()
  }

  function reset(): void {
    actor = ''
    action = ''
    targetType = ''
    targetId = ''
    from = ''
    to = ''
    page = 1
    void load()
  }

  function changePage(next: number): void {
    page = next
    void load()
  }

  async function openDetail(log: AuditLog): Promise<void> {
    detail = log
    detailOpen = true
    detailLoading = true
    detailError = null
    try {
      detail = await getAudit(log.id)
    } catch (err) {
      detailError = err
    } finally {
      detailLoading = false
    }
  }

  function actionClass(name: string): string {
    if (name.includes('DELETE') || name.includes('CLOSE')) return 'badge-red'
    if (name.includes('CREATE')) return 'badge-green'
    if (name.includes('UPDATE') || name.includes('TRANSITION')) return 'badge-blue'
    if (name.includes('IMPORT')) return 'badge-purple'
    if (name.includes('RESTORE') || name.includes('REGENERATE')) return 'badge-teal'
    if (name.startsWith('AI_') || name.startsWith('KB_')) return 'badge-amber'
    return 'badge-gray'
  }
</script>

<PageHeader
  title="审计日志"
  subtitle="所有写操作在同一事务写入只追加审计；记录 action、target、before/after、操作人、IP 与 requestId。ADMIN 可查全部，DEVICE_MANAGER 限本组织闭包。"
  eyebrow="P0-A / 治理"
>
  <button type="button" class="btn btn-sm" onclick={load} disabled={loading}>刷新</button>
</PageHeader>

<section class="card">
  <form class="filter-bar" onsubmit={search}>
    <div class="field" style="min-width:140px">
      <label for="audit-action">Action</label>
      <input id="audit-action" class="input" bind:value={action} list="audit-actions" placeholder="EQUIPMENT_DELETE" />
      <datalist id="audit-actions">
        {#each quickActions as item}<option value={item}></option>{/each}
      </datalist>
    </div>
    <div class="field" style="min-width:130px">
      <label for="audit-target-type">Target type</label>
      <select id="audit-target-type" class="select" bind:value={targetType}>
        <option value="">全部</option>
        {#each targetTypes as item}<option value={item}>{item}</option>{/each}
      </select>
    </div>
    <div class="field" style="min-width:120px">
      <label for="audit-target-id">Target ID</label>
      <input id="audit-target-id" class="input" bind:value={targetId} placeholder="123 或导入批次 hex" />
    </div>
    <div class="field" style="min-width:140px">
      <label for="audit-actor">操作人</label>
      <input id="audit-actor" class="input" bind:value={actor} placeholder="用户名 / 姓名" />
    </div>
    <div class="field" style="min-width:170px">
      <label for="audit-from">开始时间</label>
      <input id="audit-from" class="input" type="datetime-local" bind:value={from} />
    </div>
    <div class="field" style="min-width:170px">
      <label for="audit-to">结束时间</label>
      <input id="audit-to" class="input" type="datetime-local" bind:value={to} />
    </div>
    <button type="submit" class="btn btn-sm btn-primary">查询</button>
    <button type="button" class="btn btn-sm btn-ghost" onclick={reset}>重置</button>
  </form>

  {#if loading && !data}
    <LoadingState label="正在加载审计日志…" rows={5} />
  {:else if error && !data}
    <ErrorState {error} title="审计日志加载失败" onretry={load} />
  {:else if data && data.items.length === 0}
    <EmptyState icon="☰" title="当前条件下没有审计记录" description="写操作（创建/更新/删除/恢复/导入提交/阈值更新）完成后会出现在这里。" />
  {:else if data}
    <div class="table-wrap">
      <table class="data-table" data-testid="audit-table">
        <thead>
          <tr>
            <th>时间</th>
            <th>操作人</th>
            <th>Action</th>
            <th>Target</th>
            <th>IP</th>
            <th>requestId</th>
            <th style="width:80px">详情</th>
          </tr>
        </thead>
        <tbody>
          {#each data.items as log (log.id)}
            <tr data-testid="audit-row">
              <td class="cell-muted">{formatDateTime(log.createdAt)}</td>
              <td>
                <div class="cell-strong">{log.actorName}</div>
                <div class="cell-muted cell-mono">#{log.actorId}</div>
              </td>
              <td><span class="badge {actionClass(log.action)}">{log.action}</span></td>
              <td>
                <div>{log.targetType}</div>
                <div class="cell-muted cell-mono">#{log.targetId}</div>
              </td>
              <td class="cell-mono">{log.ip}</td>
              <td class="cell-mono" style="max-width:210px;overflow:hidden;text-overflow:ellipsis" title={log.requestId}>{log.requestId}</td>
              <td><button type="button" class="btn-link" onclick={() => openDetail(log)}>查看</button></td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <Pagination page={data.page} size={data.size} total={data.total} onpage={changePage} />
  {/if}
</section>

<Modal open={detailOpen} title="审计详情" size="wide" onclose={() => (detailOpen = false)}>
  {#if detailLoading}
    <LoadingState label="正在加载审计详情…" rows={4} />
  {:else if detailError}
    <ErrorState error={detailError} title="审计详情加载失败" />
  {:else if detail}
    <div class="kv-grid" style="margin-bottom:14px">
      <div class="kv"><div class="kv-label">Action</div><div class="kv-value"><span class="badge {actionClass(detail.action)}">{detail.action}</span></div></div>
      <div class="kv"><div class="kv-label">操作人</div><div class="kv-value">{detail.actorName}（#{detail.actorId}）</div></div>
      <div class="kv"><div class="kv-label">Target</div><div class="kv-value cell-mono">{detail.targetType} / {detail.targetId}</div></div>
      <div class="kv"><div class="kv-label">时间</div><div class="kv-value">{formatDateTime(detail.createdAt)}</div></div>
      <div class="kv"><div class="kv-label">IP</div><div class="kv-value cell-mono">{detail.ip}</div></div>
      <div class="kv"><div class="kv-label">requestId</div><div class="kv-value cell-mono" style="word-break:break-all">{detail.requestId}</div></div>
      <div class="kv"><div class="kv-label">User-Agent</div><div class="kv-value cell-muted" style="word-break:break-all">{detail.userAgent || '—'}</div></div>
    </div>

    <h3 class="card-title" style="margin-bottom:8px">前后值 diff</h3>
    <AuditDiff before={detail.before} after={detail.after} />

    <details style="margin-top:16px">
      <summary class="cell-muted" style="cursor:pointer;font-size:12px">查看原始 JSON</summary>
      <pre class="mono-block" style="margin-top:8px">{prettyJson({ before: detail.before, after: detail.after })}</pre>
    </details>
  {/if}
</Modal>
