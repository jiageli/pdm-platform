<script lang="ts">
  import { onMount } from 'svelte'
  import { getIntegrationStatus, probeModel } from '../api/integration'
  import { isApiError } from '../api/client'
  import type { IntegrationStatus, ModelStatus } from '../api/types'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { formatDateTime } from '../utils/format'

  const REFRESH_MS = 15_000

  let status = $state<IntegrationStatus | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let probeError = $state<unknown>(null)
  let probing = $state(false)
  let timer: ReturnType<typeof setInterval> | null = null

  const anyMock = $derived(
    Boolean(status && (status.sso.mock || status.platform.mock || status.model.mock))
  )
  const circuitLabels: Record<string, string> = {
    CLOSED: '正常',
    OPEN: '熔断中',
    HALF_OPEN: '恢复探测'
  }
  const circuitLabel = $derived(circuitLabels[status?.model.circuit || ''] || '未知')
  const circuitClass = $derived(
    status?.model.circuit === 'OPEN'
      ? 'badge-red'
      : status?.model.circuit === 'HALF_OPEN'
        ? 'badge-amber'
        : 'badge-green'
  )

  async function load(silent = false): Promise<void> {
    if (!silent) loading = true
    error = null
    try {
      status = await getIntegrationStatus()
    } catch (err) {
      if (!silent) error = err
    } finally {
      loading = false
    }
  }

  async function probe(): Promise<void> {
    if (!can('integration:write')) return
    probing = true
    probeError = null
    try {
      const next: ModelStatus = await probeModel()
      if (status) status = { ...status, model: next }
      notify(
        next.circuit === 'CLOSED' ? 'success' : 'warning',
        `模型探活完成：${circuitLabels[next.circuit] || '未知'}（连续失败 ${next.consecutiveFailures} 次）`
      )
    } catch (err) {
      probeError = err
      notify('error', isApiError(err) ? err.display() : '模型探活失败', isApiError(err) ? err.requestId : '')
    } finally {
      probing = false
    }
  }

  onMount(() => {
    void load()
    timer = setInterval(() => {
      if (typeof document !== 'undefined' && document.hidden) return
      void load(true)
    }, REFRESH_MS)
    return () => {
      if (timer) clearInterval(timer)
      timer = null
    }
  })
</script>

<PageHeader
  title="系统管理"
  subtitle="SSO / 平台同步 / 告警出站 / 模型熔断 / 构建证据对齐。mock 模式在响应与页面均显式标注，不写成已对接。"
  eyebrow="系统管理"
>
  <button type="button" class="btn btn-sm" onclick={() => load()} disabled={loading} data-testid="integration-refresh">
    刷新
  </button>
  {#if can('integration:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={probe} disabled={probing} data-testid="integration-probe">
      {probing ? '探活中…' : '模型探活'}
    </button>
  {/if}
</PageHeader>

{#if loading && !status}
  <div class="card"><LoadingState label="正在读取集成状态…" rows={5} /></div>
{:else if error && !status}
  <div class="card"><ErrorState error={error} title="集成状态加载失败" onretry={() => load()} /></div>
{:else if status}
  {#if anyMock}
    <div class="info-banner" style="margin-bottom:14px" data-testid="integration-mock-banner">
      <span aria-hidden="true">ⓘ</span>
      <div>
        <strong>mock，未对接真实系统</strong>
        <div style="margin-top:2px">
          {[
            status.sso.mock ? `SSO=${status.sso.mode}` : '',
            status.platform.mock ? `平台=${status.platform.mode}` : '',
            status.model.mock ? `模型=${status.model.mode}` : ''
          ]
            .filter(Boolean)
            .join(' · ')}
          ；响应头/字段 mock:true，验收按 mock 契约执行，真实联调需显式切换模式。
        </div>
      </div>
    </div>
  {/if}

  <div class="stat-grid" data-testid="integration-summary">
    <div class="stat-card">
      <div class="stat-label">运行环境</div>
      <div class="stat-value" style="font-size: var(--font-size-lg)">
        {status.env === 'prod' ? 'prod' : 'dev'}
      </div>
      <div class="stat-foot">配置强校验仅在 prod 生效</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">SSO 模式</div>
      <div class="stat-value" style="font-size: var(--font-size-lg)">
        {status.sso.mode}
        <span class="badge {status.sso.mock ? 'badge-amber' : 'badge-green'}">{status.sso.mock ? 'mock' : 'live'}</span>
      </div>
      <div class="stat-foot">最近登录：{formatDateTime(status.sso.lastLoginAt)}</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">平台同步</div>
      <div class="stat-value" style="font-size: var(--font-size-lg)">
        {status.platform.mode}
        <span class="badge {status.platform.mock ? 'badge-amber' : 'badge-green'}">{status.platform.mock ? 'mock' : 'real'}</span>
      </div>
      <div class="stat-foot">最近批次：{status.platform.lastSyncBatchId || '—'}</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">模型熔断</div>
      <div class="stat-value" style="font-size: var(--font-size-lg)">
        <span class="badge {circuitClass}" data-testid="integration-circuit">{circuitLabel}</span>
      </div>
      <div class="stat-foot">连续失败 {status.model.consecutiveFailures} 次 · {status.model.mode}</div>
    </div>
  </div>

  <div class="content-grid" style="display:grid;grid-template-columns:repeat(auto-fit,minmax(340px,1fr));gap:14px;margin-top:14px">
    <section class="card" data-testid="integration-platform-card">
      <header class="card-header">
        <div>
          <div class="card-title">平台同步与告警出站</div>
          <div class="card-subtle">outbox 积压不阻塞告警落库</div>
        </div>
        <span class="badge {status.platform.mock ? 'badge-amber' : 'badge-green'}">{status.platform.mode}</span>
      </header>
      <div class="card-pad">
        <div class="health-row"><span class="health-label">最近同步批次</span><span class="cell-mono">{status.platform.lastSyncBatchId || '—'}</span></div>
        <div class="health-row"><span class="health-label">最近同步时间</span><span class="cell-muted">{formatDateTime(status.platform.lastSyncAt)}</span></div>
        <div class="health-row"><span class="health-label">出站待发送</span><span class="badge badge-gray">{status.platform.outboxPending}</span></div>
        <div class="health-row"><span class="health-label">出站失败</span><span class="badge {status.platform.outboxFailed > 0 ? 'badge-red' : 'badge-green'}">{status.platform.outboxFailed}</span></div>
        <div class="health-row"><span class="health-label">SSE 连接</span><span class="cell-muted">{status.platform.streamClients ?? 0} / 50</span></div>
        <p class="field-hint" style="margin-top:8px">
          失败按 1s/2s/4s 退避，3 次后 FAILED；手动重试复用同一 eventId。平台不可用不影响本地告警事务。
        </p>
      </div>
    </section>

    <section class="card" data-testid="integration-model-card">
      <header class="card-header">
        <div>
          <div class="card-title">模型服务心跳 / 熔断</div>
          <div class="card-subtle">连续 3 次失败进入熔断，60 秒后自动探测</div>
        </div>
        <span class="badge {circuitClass}">{circuitLabel}</span>
      </header>
      <div class="card-pad">
        <div class="health-row"><span class="health-label">运行模式</span><span class="cell-mono">{status.model.mode}{#if status.model.mock} · mock{/if}</span></div>
        <div class="health-row"><span class="health-label">连续失败</span><span class="cell-muted">{status.model.consecutiveFailures}</span></div>
        <div class="health-row"><span class="health-label">最近探活</span><span class="cell-muted">{formatDateTime(status.model.lastProbeAt)}</span></div>
        <div class="health-row"><span class="health-label">最近成功</span><span class="cell-muted">{formatDateTime(status.model.lastSuccessAt)}</span></div>
        <div class="health-row"><span class="health-label">冷却截止</span><span class="cell-muted">{formatDateTime(status.model.cooldownUntil)}</span></div>
        <div class="health-row"><span class="health-label">模型版本</span><span class="cell-mono">{status.model.modelVersion || '—'}</span></div>
        {#if status.model.circuit !== 'CLOSED'}
          <div class="warn-banner" style="margin-top:8px">
            自动建议已暂停：任务保留待处理，不调用模型、不生成未经确认的建议。
          </div>
        {/if}
        {#if probeError}
          <div class="form-error" role="alert" style="margin-top:8px" data-testid="integration-probe-error">
            {isApiError(probeError) ? probeError.message : '探活失败'}
            {#if isApiError(probeError) && probeError.requestId}<span class="request-id">requestId: {probeError.requestId}</span>{/if}
          </div>
        {/if}
      </div>
    </section>

    <section class="card" data-testid="integration-build-card">
      <header class="card-header">
        <div>
          <div class="card-title">构建与镜像证据</div>
          <div class="card-subtle">部署/回滚证据按 imageDigest 对齐</div>
        </div>
        <span class="badge badge-blue">{status.build.version}</span>
      </header>
      <div class="card-pad">
        <div class="health-row"><span class="health-label">服务</span><span class="cell-mono">{status.build.service}</span></div>
        <div class="health-row"><span class="health-label">commit</span><span class="cell-mono" style="word-break:break-all">{status.build.commit}</span></div>
        <div class="health-row"><span class="health-label">构建时间</span><span class="cell-muted">{formatDateTime(status.build.builtAt)}</span></div>
        <div class="health-row" style="align-items:flex-start">
          <span class="health-label">imageDigest</span>
          <span class="cell-mono" style="word-break:break-all;text-align:right" data-testid="integration-digest">{status.build.imageDigest}</span>
        </div>
        {#if status.build.integration}
          <div class="health-row"><span class="health-label">模式快照</span><span class="cell-muted">SSO {status.build.integration.ssoMode} · 平台 {status.build.integration.platformMode} · 模型 {status.build.integration.modelMode}</span></div>
        {/if}
      </div>
    </section>
  </div>

  {#if error}
    <div class="warn-banner" style="margin-top:14px" data-testid="integration-refresh-error">
      自动刷新失败，当前展示上次结果：{isApiError(error) ? error.message : '网络异常'}
      {#if isApiError(error) && error.requestId}<span class="request-id">requestId: {error.requestId}</span>{/if}
    </div>
  {/if}
{/if}
