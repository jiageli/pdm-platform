<script lang="ts">
  let {
    page,
    size,
    total,
    onpage
  }: { page: number; size: number; total: number; onpage: (page: number) => void } = $props()

  const pages = $derived(Math.max(1, Math.ceil(total / Math.max(1, size))))
  const start = $derived(total === 0 ? 0 : (page - 1) * size + 1)
  const end = $derived(Math.min(total, page * size))

  const windowPages = $derived.by(() => {
    const list: number[] = []
    const from = Math.max(1, page - 2)
    const to = Math.min(pages, page + 2)
    for (let value = from; value <= to; value += 1) list.push(value)
    return list
  })

  function go(next: number): void {
    if (next < 1 || next > pages || next === page) return
    onpage(next)
  }
</script>

<div class="table-foot">
  <span>共 {total} 条 · 当前 {start}–{end}</span>
  <div class="pagination" aria-label="分页">
    <button type="button" class="page-btn" onclick={() => go(page - 1)} disabled={page <= 1} aria-label="上一页">‹</button>
    {#if windowPages[0] > 1}
      <button type="button" class="page-btn" onclick={() => go(1)}>1</button>
      {#if windowPages[0] > 2}<span class="cell-muted">…</span>{/if}
    {/if}
    {#each windowPages as value (value)}
      <button
        type="button"
        class="page-btn"
        class:active={value === page}
        aria-current={value === page ? 'page' : undefined}
        onclick={() => go(value)}
      >
        {value}
      </button>
    {/each}
    {#if windowPages[windowPages.length - 1] < pages}
      {#if windowPages[windowPages.length - 1] < pages - 1}<span class="cell-muted">…</span>{/if}
      <button type="button" class="page-btn" onclick={() => go(pages)}>{pages}</button>
    {/if}
    <button type="button" class="page-btn" onclick={() => go(page + 1)} disabled={page >= pages} aria-label="下一页">›</button>
  </div>
</div>
