<script lang="ts">
  let {
    open,
    title = '确认操作',
    message,
    confirmText = '确认',
    cancelText = '取消',
    danger = false,
    loading = false,
    onconfirm,
    oncancel
  }: {
    open: boolean
    title?: string
    message: string
    confirmText?: string
    cancelText?: string
    danger?: boolean
    loading?: boolean
    onconfirm: () => void
    oncancel: () => void
  } = $props()
</script>

{#if open}
  <div class="modal-backdrop" role="presentation" data-testid="confirm-backdrop">
    <div class="modal-panel narrow" role="alertdialog" aria-modal="true" aria-label={title}>
      <header class="modal-head">
        <h2 class="modal-title">{title}</h2>
      </header>
      <div class="modal-body">
        <p style="font-size: var(--font-size-xs);line-height:1.7;color:var(--ink-soft)">{message}</p>
      </div>
      <footer class="modal-foot">
        <button type="button" class="btn" onclick={oncancel} disabled={loading}>{cancelText}</button>
        <button
          type="button"
          class:btn-danger={danger}
          class:btn-primary={!danger}
          class="btn"
          onclick={onconfirm}
          disabled={loading}
          data-testid="confirm-action"
        >
          {#if loading}<span class="spinner" aria-hidden="true"></span>{/if}
          {confirmText}
        </button>
      </footer>
    </div>
  </div>
{/if}
