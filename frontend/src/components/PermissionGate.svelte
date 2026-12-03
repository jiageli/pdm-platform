<script lang="ts">
  import type { Snippet } from 'svelte'
  import { auth, hasPermissionFrom } from '../stores/auth'

  let {
    permission,
    children,
    fallback
  }: { permission: string; children: Snippet; fallback?: Snippet } = $props()
</script>

{#if hasPermissionFrom($auth, permission)}
  {@render children()}
{:else if fallback}
  {@render fallback()}
{/if}
