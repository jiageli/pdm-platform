<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    icon = '◌',
    title,
    description = '',
    children
  }: { icon?: string; title: string; description?: string; children?: Snippet } = $props()
</script>

<div class="state-block" data-testid="empty-state">
  <div class="state-icon" aria-hidden="true">{icon}</div>
  <div class="state-title">{title}</div>
  {#if description}<p class="state-desc">{description}</p>{/if}
  {#if children}<div class="state-actions">{@render children()}</div>{/if}
</div>
