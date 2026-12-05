<script lang="ts">
  import { getKnowledgeDocumentForCitation } from '../api/p1'
  import type { Citation, KnowledgeDocument } from '../api/types'
  import { isApiError } from '../api/client'
  import ErrorState from './ErrorState.svelte'
  import LoadingState from './LoadingState.svelte'
  import Modal from './Modal.svelte'

  let {
    citations = [],
    mode = 'KB',
    compact = false
  }: { citations?: Citation[]; mode?: 'KB' | 'GENERAL'; compact?: boolean } = $props()

  let open = $state(false)
  let loading = $state(false)
  let error = $state<unknown>(null)
  let doc = $state<KnowledgeDocument | null>(null)
  let active = $state<Citation | null>(null)

  function docIdOf(citation: Citation): string {
    if (citation.documentId) return citation.documentId
    const match = String(citation.documentUrl || '').match(/\/knowledge\/documents\/(\d+)/)
    return match?.[1] || ''
  }

  async function openCitation(citation: Citation): Promise<void> {
    active = citation
    open = true
    doc = null
    error = null
    const docId = docIdOf(citation)
    if (!docId) {
      error = new Error('该引用没有可回查的 documentId（后端未返回 documentUrl）')
      return
    }
    loading = true
    try {
      doc = await getKnowledgeDocumentForCitation(docId, citation.chunkId)
    } catch (err) {
      error = err
    } finally {
      loading = false
    }
  }

  function retry(): void {
    if (active) void openCitation(active)
  }
</script>

<div class="citation-row" data-testid="citation-list">
  <span class="citation-label">{mode === 'KB' ? '引用原文' : '通用建议'}</span>
  {#if citations.length === 0}
    <span class="citation-empty" data-testid="citation-empty">
      {mode === 'KB' ? '本次没有可回查引用，按通用建议展示' : '通用建议（非知识库检索结果）'}
    </span>
  {:else}
    {#each citations as citation (citation.chunkId || citation.sourceId)}
      <button
        type="button"
        class="citation-chip"
        title={citation.snippet || citation.title || citation.sourceId}
        onclick={() => openCitation(citation)}
        data-testid="citation-chip"
      >
        <span class="citation-source">{citation.sourceId}</span>
        {#if !compact && citation.title}<span class="citation-title">{citation.title}</span>{/if}
        {#if citation.score !== undefined}<span class="citation-score">{Number(citation.score).toFixed(2)}</span>{/if}
      </button>
    {/each}
  {/if}
</div>

<Modal open={open} title={active ? `引用原文 · ${active.sourceId}` : '引用原文'} size="wide" onclose={() => (open = false)}>
  {#if loading}
    <LoadingState label="正在按 chunkId 回查原文…" rows={4} />
  {:else if error}
    <ErrorState {error} title="引用原文加载失败" onretry={retry} />
  {:else if doc}
    <div class="kv-grid">
      <div class="kv"><div class="kv-label">sourceId</div><div class="kv-value cell-mono">{doc.sourceId}</div></div>
      <div class="kv"><div class="kv-label">标题</div><div class="kv-value">{doc.title}</div></div>
      <div class="kv"><div class="kv-label">文档 ID</div><div class="kv-value cell-mono">{doc.id}</div></div>
      <div class="kv"><div class="kv-label">切片 ID</div><div class="kv-value cell-mono">{active?.chunkId || '—'}</div></div>
    </div>
    {#if active?.snippet}
      <div class="info-banner" style="margin-top:12px">
        命中片段：{active.snippet}
      </div>
    {/if}
    <div class="citation-doc" data-testid="citation-document">{doc.content}</div>
  {:else}
    <ErrorState error={new Error('引用内容为空')} title="没有可展示的原文" />
  {/if}
</Modal>
