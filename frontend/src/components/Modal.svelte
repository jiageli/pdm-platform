<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    open,
    title,
    size = 'normal',
    onclose,
    children,
    footer
  }: {
    open: boolean
    title: string
    size?: 'normal' | 'wide' | 'narrow'
    onclose: () => void
    children: Snippet
    footer?: Snippet
  } = $props()

  function handleBackdrop(event: MouseEvent): void {
    if (event.target === event.currentTarget) onclose()
  }

  function handleKeydown(event: KeyboardEvent): void {
    if (event.key === 'Escape' && open) onclose()
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
  <div class="modal-backdrop" role="presentation" onclick={handleBackdrop} data-testid="modal-backdrop">
    <div
      class="modal-panel {size === 'normal' ? '' : size}"
      role="dialog"
      aria-modal="true"
      aria-label={title}
      data-testid="modal"
    >
      <header class="modal-head">
        <h2 class="modal-title">{title}</h2>
        <button type="button" class="icon-btn" aria-label="关闭" onclick={onclose}>×</button>
      </header>
      <div class="modal-body">{@render children()}</div>
      {#if footer}<footer class="modal-foot">{@render footer()}</footer>{/if}
    </div>
  </div>
{/if}
