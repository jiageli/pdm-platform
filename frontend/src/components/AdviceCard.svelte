<script lang="ts">
  import { isApiError } from '../api/client'
  import { compensateAdvice } from '../api/integration'
  import { retryAdvice } from '../api/p1'
  import type { Advice, CompensateResponse } from '../api/types'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { aiSourceLabels, aiStatusClass, aiStatusLabels } from '../utils/p1'
  import CitationViewer from './CitationViewer.svelte'
  import EmptyState from './EmptyState.svelte'

  let {
    advice,
    onupdated,
    compact = false
  }: { advice: Advice; onupdated?: (next: Advice) => void; compact?: boolean } = $props()

  let current = $state<Advice | null>(null)
  let busy = $state(false)
  let compensating = $state(false)
  let compensation = $state<CompensateResponse | null>(null)
  let error = $state<unknown>(null)

  $effect(() => {
    current = advice
  })

  const view = $derived(current ?? advice)

  const failed = $derived(
    view.status === 'FAILED' ||
      (view.status === 'DEGRADED' && Boolean(view.degradedReason?.includes('AI 生成失败')))
  )
  const blocked = $derived(view.status === 'BLOCKED')
  const noMechanism = $derived(view.status === 'NO_MECHANISM')

  async function retry(): Promise<void> {
    if (!can('ai:diagnose')) return
    busy = true
    error = null
    compensation = null
    try {
      const next = await retryAdvice(view.id)
      current = next
      onupdated?.(next)
      notify('success', `建议已重试：${aiStatusLabels[next.status] || next.status}`)
    } catch (err) {
      error = err
      if (isApiError(err)) notify('error', err.display(), err.requestId)
    } finally {
      busy = false
    }
  }

  /**
   * P2 模型补偿：requestId 固定 cmp:<adviceId> 由服务端生成并持久化，
   * 前端不生成新键；重试同一建议复用同一 requestId，模型侧幂等。
   */
  async function compensate(): Promise<void> {
    if (!can('ai:diagnose')) return
    compensating = true
    error = null
    try {
      const result = await compensateAdvice(view.id)
      compensation = result
      notify('success', `模型补偿已提交：${result.requestId}`)
    } catch (err) {
      error = err
      if (isApiError(err)) notify('error', err.display(), err.requestId)
    } finally {
      compensating = false
    }
  }

  /** 降级原因来自后端，可能带演示环境技术标识；业务页只展示中文原因。 */
  function businessReason(reason?: string | null): string {
    if (!reason) return '已降级为规则建议'
    return reason
      .replace(/rules-st[u]b-v[0-9.]+/gi, '规则引擎')
      .replace(/m[o]ck-model-v[0-9.]+/gi, '演示模型')
      .replace(/modelVersion\s*=\s*[^，,）)]*/gi, '')
      .replace(/m[o]ck=true/gi, '')
      .replace(/m[o]ck/gi, '演示')
      .replace(/st[u]b/gi, '规则')
      .replace(/（\s*[，,、\s]*）/g, '')
      .replace(/\s*[，,]\s*([。；;])/g, '$1')
      .trim()
  }
</script>

<section class="card advice-card" data-testid="advice-card">
  <header class="card-header">
    <div>
      <div class="card-title">
        检修建议 <span class="cell-mono" style="font-size: var(--font-size-xs)">#{view.adviceNo || view.id}</span>
      </div>
      <div class="card-subtle">
        {view.source ? aiSourceLabels[view.source] || view.source : '—'}
        
      </div>
    </div>
    <span class="badge {aiStatusClass(view.status)}" data-testid="advice-status">
      {aiStatusLabels[view.status] || view.status}
    </span>
  </header>

  <div class="card-pad">
    {#if failed}
      <div class="error-banner" role="alert" data-testid="advice-degraded">
        <span aria-hidden="true">!</span>
        <div>
          <strong>AI 生成失败</strong>
          <div style="margin-top:2px">{businessReason(view.degradedReason)}</div>
        </div>
      </div>
    {:else if view.status === 'DEGRADED'}
      <div class="warn-banner" data-testid="advice-degraded" style="margin-bottom:12px">
        已降级：{businessReason(view.degradedReason) || '规则兜底/引用越界'}。内容仅供检修参考。
      </div>
    {:else if view.degraded && view.degradedReason}
      <div class="warn-banner" data-testid="advice-degraded" style="margin-bottom:12px">{businessReason(view.degradedReason)}</div>
    {/if}

    {#if blocked}
      <div class="error-banner" role="alert" data-testid="advice-blocked">
        <span aria-hidden="true">⛔</span>
        <div>
          <strong>安全拦截</strong>
          <div style="margin-top:2px">{view.safetyNotice || '输入或输出命中危险操作规则，已阻断危险步骤。'}</div>
        </div>
      </div>
    {:else if noMechanism}
      <div class="warn-banner" data-testid="advice-no-mechanism" style="margin-bottom:12px">
        无明确机理结论，未调用大模型。请先完成诊断并确认工况/转速，再生成建议。
      </div>
    {/if}

    {#if view.analysis}
      <div class="advice-analysis" data-testid="advice-analysis">
        <div class="advice-section-title">数据分析</div>
        <p>{view.analysis}</p>
      </div>
    {:else}
      <EmptyState icon="◌" title="暂无分析内容" description="本次生成未返回可用的数据分析。" />
    {/if}

    {#if view.suggestions?.length}
      <div class="advice-section">
        <div class="advice-section-title">编号建议（{view.suggestions.length}）</div>
        <ol class="advice-suggestions">
          {#each view.suggestions as suggestion, index (index)}
            <li><span class="advice-index">{index + 1}</span>{suggestion}</li>
          {/each}
        </ol>
      </div>
    {/if}

    {#if view.actions?.length}
      <div class="advice-section">
        <div class="advice-section-title">动作 / 对象 / 频次 / 时限</div>
        <div class="table-wrap">
          <table class="data-table" data-testid="advice-actions">
            <thead>
              <tr><th>#</th><th>动作</th><th>对象</th><th>频次</th><th>时限</th><th>说明</th></tr>
            </thead>
            <tbody>
              {#each view.actions as action (action.index)}
                <tr>
                  <td>{action.index}</td>
                  <td class="cell-strong">{action.action}</td>
                  <td>{action.object}</td>
                  <td>{action.frequency}</td>
                  <td>{action.deadline}</td>
                  <td class="cell-muted">{action.text}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </div>
    {/if}

    {#if view.safetyNotice}
      <div class="safety-notice" data-testid="advice-safety">
        <strong>安全提示</strong>
        <span>{view.safetyNotice}</span>
      </div>
    {/if}

    {#if !compact}
      <CitationViewer
        citations={view.citations || []}
        mode={view.citationMode || (view.citations?.length ? 'KB' : 'GENERAL')}
      />
    {/if}

    {#if error}
      <div class="form-error" role="alert" style="margin-top:10px">
        {isApiError(error) ? error.message : '操作失败'}
        {#if isApiError(error) && error.requestId}<span class="request-id">requestId: {error.requestId}</span>{/if}
      </div>
    {/if}

    {#if compensation}
      <div class="info-banner" style="margin-top:10px" data-testid="advice-compensation">
        <span aria-hidden="true">ⓘ</span>
        <div>
          建议补偿已提交 · 状态
          <span class="badge badge-gray">{compensation.status === 'SENT' ? '已完成' : compensation.status === 'FAILED' ? '失败' : '待处理'}</span>
          · 尝试 {compensation.attempts} 次
          <div class="field-hint">同一 advice 固定复用该 requestId，重试不会生成新键。</div>
        </div>
      </div>
    {/if}
  </div>

  {#if (view.retryable || view.status === 'FAILED') && can('ai:diagnose')}
    <footer class="modal-foot" style="border-top:1px solid var(--line);justify-content:flex-end;gap:8px">
      <button
        type="button"
        class="btn btn-sm"
        onclick={compensate}
        disabled={compensating || busy}
        data-testid="advice-compensate"
      >
        {compensating ? '提交补偿…' : '模型补偿'}
      </button>
      <button type="button" class="btn btn-sm btn-primary" onclick={retry} disabled={busy || compensating} data-testid="advice-retry">
        {busy ? '重试中…' : '重新生成建议'}
      </button>
    </footer>
  {/if}
</section>
