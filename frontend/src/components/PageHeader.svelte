<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    title,
    subtitle = '',
    eyebrow = '',
    children
  }: { title: string; subtitle?: string; eyebrow?: string; children?: Snippet } = $props()
</script>

<header class="page-header">
  <div>
    {#if eyebrow}<div class="crumb" style="margin-bottom:4px">{eyebrow}</div>{/if}
    <h1 class="page-title">{title}</h1>
    {#if subtitle}<p class="page-subtitle">{subtitle}</p>{/if}
  </div>
  {#if children}
    <div class="page-actions">{@render children()}</div>
  {/if}
</header>
