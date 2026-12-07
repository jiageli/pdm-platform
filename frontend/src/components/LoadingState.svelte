<script lang="ts">
  let { label = '正在加载…', rows = 3 }: { label?: string; rows?: number } = $props()
</script>

<div class="card-pad" data-testid="loading-state" aria-busy="true" aria-live="polite">
  <div style="display:flex;align-items:center;gap:9px;margin-bottom:14px;color:var(--ink-muted);font-size: var(--font-size-xs)">
    <span class="spinner dark" aria-hidden="true"></span>
    {label}
  </div>
  <div style="display:grid;gap:9px">
    {#each Array(rows) as _, index}
      <div class="skeleton" style={`height:${index === 0 ? 14 : 11}px;width:${index === 0 ? '38%' : `${88 - index * 9}%`}`}></div>
    {/each}
  </div>
</div>
