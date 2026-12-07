<script lang="ts">
  import { onMount } from 'svelte'
  import { getIntegrationStatus, getModelStatus } from '../api/integration'
  import type { ModelStatus } from '../api/types'
  import { navigate } from '../router'
  import { can } from '../stores/auth'
  import { formatDateTime } from '../utils/format'

  const POLL_MS = 10_000

  let status = $state<ModelStatus | null>(null)
  let unavailable = $state(false)
  let timer: ReturnType<typeof setInterval> | null = null

  const open = $derived(status?.circuit === 'OPEN')
  const halfOpen = $derived(status?.circuit === 'HALF_OPEN')
  const visible = $derived(Boolean(status) && (open || halfOpen))
  const circuitLabel = $derived(open ? '熔断中' : halfOpen ? '恢复探测' : '正常')

  async function load(): Promise<void> {
    unavailable = false
    try {
      // 契约：所有已登录角色都可读（服务端只裁剪非敏感字段）。
      status = await getModelStatus()
      return
    } catch (primary) {
      // 前端降级 1：部分后端把 /model/status 收窄到 integration:read；改用集成概览里的
      // 裁剪 model 字段。
      try {
        const snapshot = await getIntegrationStatus()
        status = snapshot.model ?? null
        return
      } catch (fallback) {
        status = null
        // 前端降级 2：两个接口都 403 时不再完全静默，给所有角色一个不含敏感字段的
        // “状态不可读”提示，避免非 ADMIN 误以为模型一定健康。网络错误不冒充权限提示。
        unavailable =
          (primary as { status?: number })?.status === 403 || (fallback as { status?: number })?.status === 403
      }
    }
  }

  onMount(() => {
    void load()
    timer = setInterval(() => {
      if (typeof document !== 'undefined' && document.hidden) return
      void load()
    }, POLL_MS)
    return () => {
      if (timer) clearInterval(timer)
      timer = null
    }
  })
</script>

{#if visible}
  <div
    class="error-banner"
    role="alert"
    data-testid="model-circuit-banner"
    style="margin-bottom:14px;align-items:flex-start"
  >
    <span aria-hidden="true">⛔</span>
    <div style="flex:1">
      <strong data-testid="model-circuit-title">
        智能建议服务暂不可用（{circuitLabel}）
      </strong>
      <div style="margin-top:3px">
        自动建议已暂停，任务保留待处理，不会生成未经确认的建议。
        {#if halfOpen}
          冷却期结束，正在自动探测；成功后恢复。
        {:else}
          已连续失败 {status?.consecutiveFailures ?? 0} 次，冷却 60 秒后自动探测。
        {/if}
      </div>
      <div class="cell-muted" style="font-size: var(--font-size-xs);margin-top:4px">
        最近探活：{formatDateTime(status?.lastProbeAt)}
        {#if status?.lastSuccessAt}· 最近成功：{formatDateTime(status.lastSuccessAt)}{/if}
        {#if status?.modelVersion}· 模型版本：{status.modelVersion}{/if}
      </div>
    </div>
    {#if can('integration:read')}
      <button type="button" class="btn btn-sm" onclick={() => navigate('/integration')} data-testid="model-circuit-detail">
        查看系统管理
      </button>
    {/if}
  </div>
{:else if unavailable}
  <div
    class="info-banner"
    role="status"
    data-testid="model-circuit-unavailable"
    style="margin-bottom:14px;align-items:flex-start"
  >
    <span aria-hidden="true">ⓘ</span>
    <div style="flex:1">
      <strong>智能建议服务状态当前不可读</strong>
      <div style="margin-top:3px">
        当前角色无权读取智能建议服务状态。若服务不可用，自动建议会暂停并保留待处理状态；
        如需确认，请联系管理员查看系统管理。
      </div>
    </div>
  </div>
{/if}
