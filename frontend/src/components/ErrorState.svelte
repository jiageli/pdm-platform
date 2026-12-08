<script lang="ts">
  import { isApiError } from '../api/client'
  import type { ApiError } from '../api/client'

  let {
    error,
    title = '加载失败',
    onretry
  }: { error: unknown; title?: string; onretry?: () => void } = $props()

  const parsed = $derived(isApiError(error) ? (error as ApiError) : null)
</script>

<div class="state-block" role="alert" data-testid="error-state">
  <div class="state-icon" style="color:var(--red);background:var(--red-soft)" aria-hidden="true">!</div>
  <div class="state-title">{title}</div>
  <p class="state-desc">
    {parsed?.message || (error instanceof Error ? error.message : String(error || '未知错误'))}
  </p>
  {#if onretry}
    <div class="state-actions">
      <button type="button" class="btn btn-sm" onclick={onretry}>重试</button>
    </div>
  {/if}
</div>
