<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import {
    createKnowledgeBase,
    createKnowledgeDocument,
    deleteKnowledgeBase,
    deleteKnowledgeDocument,
    getKnowledgeDocument,
    listKnowledgeBases,
    listKnowledgeDocuments,
    searchKnowledge,
    updateKnowledgeBase,
    updateKnowledgeDocument
  } from '../api/p1'
  import type {
    KnowledgeBase,
    KnowledgeDocument,
    KnowledgeDocumentSummary,
    KnowledgeSearchResponse,
    Page
  } from '../api/types'
  import ConfirmDialog from '../components/ConfirmDialog.svelte'
  import CitationViewer from '../components/CitationViewer.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import Modal from '../components/Modal.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { formatDateTime } from '../utils/format'

  let kbs = $state<Page<KnowledgeBase> | null>(null)
  let kbPage = $state(1)
  let kbLoading = $state(true)
  let kbError = $state<unknown>(null)
  let selectedKbId = $state('')

  let docs = $state<Page<KnowledgeDocumentSummary> | null>(null)
  let docPage = $state(1)
  let docLoading = $state(false)
  let docError = $state<unknown>(null)

  let kbModalOpen = $state(false)
  let kbEditing = $state<KnowledgeBase | null>(null)
  let kbForm = $state({ code: '', name: '', description: '' })
  let kbBusy = $state(false)
  let kbFormError = $state<unknown>(null)

  let docModalOpen = $state(false)
  let docEditing = $state<KnowledgeDocument | null>(null)
  let docForm = $state({ sourceId: '', title: '', content: '' })
  let docBusy = $state(false)
  let docFormError = $state<unknown>(null)

  async function uploadDoc(event: Event): Promise<void> {
    const input = event.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return
    const text = await file.text()
    const base = file.name.replace(/\.[^.]+$/, '').toUpperCase().replace(/[^A-Z0-9]+/g, '-').slice(0, 40)
    docForm = {
      sourceId: `KB-${base || 'DOC'}-${Date.now().toString().slice(-4)}`,
      title: file.name.replace(/\.[^.]+$/, ''),
      content: text.slice(0, 20000)
    }
    docEditing = false
    docFormError = null
    docModalOpen = true
  }

  let confirmOpen = $state(false)
  let confirmKind = $state<'kb' | 'doc' | ''>('')
  let confirmTarget = $state<{ id: string; label: string } | null>(null)
  let confirmBusy = $state(false)

  let searchQuery = $state('轴承')
  let searchSelectedKbs = $state<string[]>([])
  let searchBusy = $state(false)
  let searchError = $state<unknown>(null)
  let searchResult = $state<KnowledgeSearchResponse | null>(null)

  const selectedKb = $derived((kbs?.items || []).find((item) => item.id === selectedKbId) || null)

  async function loadKbs(): Promise<void> {
    kbLoading = true
    kbError = null
    try {
      const result = await listKnowledgeBases({ page: kbPage, size: 50 })
      kbs = result
      if (!selectedKbId && result.items[0]) {
        selectedKbId = result.items[0].id
        await loadDocs(1)
      } else if (selectedKbId && !result.items.some((item) => item.id === selectedKbId)) {
        selectedKbId = result.items[0]?.id || ''
        if (selectedKbId) await loadDocs(1)
      }
    } catch (err) {
      kbError = err
    } finally {
      kbLoading = false
    }
  }

  async function loadDocs(nextPage = docPage): Promise<void> {
    if (!selectedKbId) {
      docs = null
      return
    }
    docLoading = true
    docError = null
    try {
      docs = await listKnowledgeDocuments(selectedKbId, { page: nextPage, size: 20 })
      docPage = nextPage
    } catch (err) {
      docError = err
    } finally {
      docLoading = false
    }
  }

  async function selectKb(id: string): Promise<void> {
    selectedKbId = id
    docPage = 1
    await loadDocs(1)
  }

  onMount(() => {
    void loadKbs()
  })

  function openKbCreate(): void {
    kbEditing = null
    kbForm = { code: '', name: '', description: '' }
    kbFormError = null
    kbModalOpen = true
  }

  function openKbEdit(kb: KnowledgeBase): void {
    kbEditing = kb
    kbForm = { code: kb.code, name: kb.name, description: kb.description || '' }
    kbFormError = null
    kbModalOpen = true
  }

  async function submitKb(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    if (!kbForm.code.trim() || !kbForm.name.trim()) {
      kbFormError = new Error('知识库 code 与名称必填')
      return
    }
    kbBusy = true
    kbFormError = null
    try {
      if (kbEditing) {
        const updated = await updateKnowledgeBase(kbEditing.id, {
          version: kbEditing.version,
          name: kbForm.name.trim(),
          description: kbForm.description.trim() || undefined
        })
        notify('success', `知识库 ${updated.code} 已更新`)
      } else {
        const created = await createKnowledgeBase({
          code: kbForm.code.trim(),
          name: kbForm.name.trim(),
          description: kbForm.description.trim() || undefined
        })
        selectedKbId = created.id
        notify('success', `知识库 ${created.code} 已创建`)
      }
      kbModalOpen = false
      await loadKbs()
      await loadDocs(1)
    } catch (err) {
      kbFormError = err
    } finally {
      kbBusy = false
    }
  }

  function openDocCreate(): void {
    docEditing = null
    docForm = { sourceId: '', title: '', content: '' }
    docFormError = null
    docModalOpen = true
  }

  async function openDocEdit(doc: KnowledgeDocumentSummary): Promise<void> {
    if (!selectedKbId) return
    docBusy = true
    docFormError = null
    try {
      const full = await getKnowledgeDocument(selectedKbId, doc.id)
      docEditing = full
      docForm = { sourceId: full.sourceId, title: full.title, content: full.content }
      docModalOpen = true
    } catch (err) {
      docFormError = err
      notify('error', isApiError(err) ? err.display() : '文档加载失败')
    } finally {
      docBusy = false
    }
  }

  async function submitDoc(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    if (!selectedKbId) return
    if (!docEditing && (!docForm.sourceId.trim() || !docForm.title.trim() || !docForm.content.trim())) {
      docFormError = new Error('来源编号、标题、正文均为必填')
      return
    }
    if (!docEditing && !/^KB-[A-Z0-9][A-Z0-9-]{1,63}$/.test(docForm.sourceId.trim())) {
      docFormError = new Error('来源编号格式应为 KB-XXXX（大写字母/数字/短横线，2–64 位）')
      return
    }
    docBusy = true
    docFormError = null
    try {
      if (docEditing) {
        await updateKnowledgeDocument(selectedKbId, docEditing.id, {
          version: docEditing.version,
          title: docForm.title.trim(),
          content: docForm.content
        })
        notify('success', '文档已更新，切片已重建（旧切片软删）')
      } else {
        await createKnowledgeDocument(selectedKbId, {
          sourceId: docForm.sourceId.trim(),
          title: docForm.title.trim(),
          content: docForm.content
        })
        notify('success', '文档已新增，切片已生成')
      }
      docModalOpen = false
      await loadDocs(docPage)
      await loadKbs()
    } catch (err) {
      docFormError = err
    } finally {
      docBusy = false
    }
  }

  function askDelete(kind: 'kb' | 'doc', target: { id: string; label: string }): void {
    confirmKind = kind
    confirmTarget = target
    confirmOpen = true
  }

  async function confirmDelete(): Promise<void> {
    if (!confirmTarget || !confirmKind) return
    confirmBusy = true
    try {
      if (confirmKind === 'kb') {
        await deleteKnowledgeBase(confirmTarget.id)
        notify('success', `知识库 ${confirmTarget.label} 已软删除，文档与切片级联隐藏`)
        if (selectedKbId === confirmTarget.id) {
          selectedKbId = ''
          docs = null
        }
      } else if (selectedKbId) {
        await deleteKnowledgeDocument(selectedKbId, confirmTarget.id)
        notify('success', `文档 ${confirmTarget.label} 已软删除，软删后不可检索`)
      }
      confirmOpen = false
      confirmTarget = null
      confirmKind = ''
      await loadKbs()
      if (selectedKbId) await loadDocs(docPage)
    } catch (err) {
      notify('error', isApiError(err) ? err.display() : '删除失败')
    } finally {
      confirmBusy = false
    }
  }

  function toggleSearchKb(code: string): void {
    searchSelectedKbs = searchSelectedKbs.includes(code)
      ? searchSelectedKbs.filter((item) => item !== code)
      : [...searchSelectedKbs, code]
  }

  async function submitSearch(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    if (!searchQuery.trim()) return
    searchBusy = true
    searchError = null
    try {
      searchResult = await searchKnowledge({
        query: searchQuery.trim(),
        knowledgeBaseIds: searchSelectedKbs,
        webEnabled: false,
        topK: 5
      })
    } catch (err) {
      searchError = err
      searchResult = null
    } finally {
      searchBusy = false
    }
  }
</script>

<PageHeader
  title="知识库"
  subtitle="知识库、文档与检索引用。"
  eyebrow="AI 助手"
>
  <button type="button" class="btn btn-sm" onclick={() => loadKbs()} disabled={kbLoading}>刷新</button>
  {#if can('knowledge:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={openKbCreate} data-testid="create-kb">新建知识库</button>
  {:else}
    <span class="badge badge-gray" data-testid="knowledge-readonly">只读（knowledge:write 仅 ADMIN）</span>
  {/if}
</PageHeader>

<div class="knowledge-layout">
  <aside class="card">
    <header class="card-header">
      <div><div class="card-title">知识库</div><div class="card-subtle">全局字典 · 分页</div></div>
      {#if kbs}<span class="badge badge-gray">{kbs.total}</span>{/if}
    </header>
    <div class="card-pad" style="padding-top:8px">
      {#if kbLoading && !kbs}
        <LoadingState label="加载知识库…" rows={3} />
      {:else if kbError && !kbs}
        <ErrorState error={kbError} title="知识库加载失败" onretry={loadKbs} />
      {:else if !kbs?.items.length}
        <EmptyState icon="▤" title="暂无知识库" description="ADMIN 可创建知识库并录入文档；VIEWER 仅可读取与检索。" />
      {:else}
        <ul class="kb-list" data-testid="kb-list">
          {#each kbs.items as kb (kb.id)}
            <li class="kb-row" class:active={kb.id === selectedKbId} data-testid="kb-row">
              <button type="button" class="kb-select" onclick={() => selectKb(kb.id)}>
                <span class="cell-strong">{kb.name}</span>
                <span class="cell-mono cell-muted">{kb.code}</span>
                <span class="cell-muted" style="font-size: var(--font-size-xs)">{kb.documentCount ?? 0} 文档 · {kb.chunkCount ?? 0} 切片</span>
              </button>
              {#if can('knowledge:write')}
                <div class="cell-actions">
                  <button type="button" class="btn-link" onclick={() => openKbEdit(kb)}>编辑</button>
                  <button type="button" class="btn-link danger" onclick={() => askDelete('kb', { id: kb.id, label: kb.code })} data-testid="delete-kb">删除</button>
                </div>
              {/if}
            </li>
          {/each}
        </ul>
        {#if kbs.total > kbs.items.length}
          <Pagination page={kbs.page} size={kbs.size} total={kbs.total} onpage={(next) => { kbPage = next; loadKbs() }} />
        {/if}
      {/if}
    </div>
  </aside>

  <div class="knowledge-main">
    <section class="card">
      <header class="card-header">
        <div>
          <div class="card-title">{selectedKb ? `${selectedKb.name} · 文档` : '文档'}</div>
          <div class="card-subtle">content 上限 200k 字符；新增/更新在事务内切片（320 字 / 64 重叠）</div>
        </div>
        {#if selectedKb && can('knowledge:write')}
          <label class="btn btn-sm" style="cursor:pointer;margin-right:6px">
            上传文档
            <input id="upload-input" type="file" accept=".txt,.md,.markdown,text/plain" style="display:none" onchange={uploadDoc} data-testid="upload-doc" />
          </label>
          <button type="button" class="btn btn-sm btn-primary" onclick={openDocCreate} data-testid="create-doc">新增文档</button>
        {/if}
      </header>
      <div class="card-pad">
        {#if !selectedKb}
          <EmptyState icon="▤" title="请选择知识库" description="左侧选择知识库后查看文档列表。" />
        {:else if docLoading && !docs}
          <LoadingState label="加载文档…" rows={4} />
        {:else if docError && !docs}
          <ErrorState error={docError} title="文档加载失败" onretry={() => loadDocs(1)} />
        {:else if !docs?.items.length}
          <EmptyState icon="▤" title="暂无文档" description="新增 sourceId 唯一、正文可检索的文档；引用回原文依赖文档 ID。" />
        {:else}
          <div class="table-wrap">
            <table class="data-table" data-testid="kb-doc-table">
              <thead><tr><th>标题</th><th>来源编号</th><th>更新时间</th><th style="width:160px">操作</th></tr></thead>
              <tbody>
                {#each docs.items as doc (doc.id)}
                  <tr data-testid="kb-doc-row">
                    <td>{doc.title}</td>
                    <td class="cell-mono">{doc.sourceId}</td>
                    <td class="cell-muted">{formatDateTime(doc.updatedAt)}</td>
                    <td>
                      <div class="cell-actions">
                        <button type="button" class="btn-link" onclick={() => openDocEdit(doc)}>{can('knowledge:write') ? '查看/编辑' : '查看'}</button>
                        {#if can('knowledge:write')}
                          <button type="button" class="btn-link danger" onclick={() => askDelete('doc', { id: doc.id, label: doc.sourceId })} data-testid="delete-doc">删除</button>
                        {/if}
                      </div>
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
          <Pagination page={docs.page} size={docs.size} total={docs.total} onpage={(next) => loadDocs(next)} />
        {/if}
      </div>
    </section>

    <section class="card">
      <header class="card-header">
        <div>
          <div class="card-title">Top5 检索</div>
          <div class="card-subtle">只检索选中的知识库；不联网；无命中明确返回 0 条，不调用 LLM</div>
        </div>
        <span class="badge badge-gray">联网检索：已关闭</span>
      </header>
      <div class="card-pad">
        <form class="filter-bar" onsubmit={submitSearch}>
          <div class="field" style="min-width:260px;flex:1">
            <label for="kb-search">检索词</label>
            <input id="kb-search" class="input" bind:value={searchQuery} maxlength="512" placeholder="例如：轴承 温度" data-testid="kb-search-input" />
          </div>
          <button type="submit" class="btn btn-sm btn-primary" disabled={searchBusy} data-testid="kb-search-submit">
            {searchBusy ? '检索中…' : '检索 Top5'}
          </button>
        </form>
        <div class="field" style="margin-top:8px">
          <span class="field-label">检索范围（知识库 code，多选）</span>
          <div class="checkbox-row" style="flex-wrap:wrap">
            {#each kbs?.items || [] as kb (kb.id)}
              <label class="checkbox-row">
                <input type="checkbox" checked={searchSelectedKbs.includes(kb.code)} onchange={() => toggleSearchKb(kb.code)} />
                {kb.name} <span class="cell-mono cell-muted">{kb.code}</span>
              </label>
            {/each}
            {#if !kbs?.items.length}<span class="cell-muted">暂无知识库</span>{/if}
          </div>
          <div class="field-hint">不勾选=全部可见库；勾选后只检索选中库，联网检索固定关闭。</div>
        </div>

        {#if searchError}
          <div class="error-banner" role="alert" style="margin-top:10px">
            {isApiError(searchError) ? searchError.message : '检索失败'}
          </div>
        {:else if searchResult}
          <div style="margin-top:12px" data-testid="kb-search-result">
            <div class="cell-muted" style="margin-bottom:8px">
              命中 {searchResult.total} 条（最多 5 条）· 检索库：{(searchResult.searchedKnowledgeBaseIds || searchSelectedKbs || []).join(', ') || '全部可见库'}
            </div>
            {#if searchResult.items.length === 0}
              <EmptyState icon="◌" title="知识库无命中" description="系统会明确告知「不知道」，不会编造引用或调用大模型。" />
            {:else}
              <CitationViewer citations={searchResult.items} mode="KB" />
              <div class="table-wrap" style="margin-top:10px">
                <table class="data-table">
                  <thead><tr><th>sourceId</th><th>标题</th><th>片段</th><th>score</th></tr></thead>
                  <tbody>
                    {#each searchResult.items as item (item.chunkId)}
                      <tr>
                        <td class="cell-mono">{item.sourceId}</td>
                        <td>{item.title || '—'}</td>
                        <td class="cell-muted">{item.snippet || '—'}</td>
                        <td>{item.score !== undefined ? Number(item.score).toFixed(3) : '—'}</td>
                      </tr>
                    {/each}
                  </tbody>
                </table>
              </div>
            {/if}
          </div>
        {/if}
      </div>
    </section>
  </div>
</div>

<Modal open={kbModalOpen} title={kbEditing ? `编辑知识库 ${kbEditing.code}` : '新建知识库'} onclose={() => (kbModalOpen = false)}>
  <form class="form-grid" onsubmit={submitKb}>
    <div class="field">
      <label for="kb-code">code <span class="required">*</span></label>
      <input id="kb-code" class="input" bind:value={kbForm.code} disabled={Boolean(kbEditing)} maxlength="64" placeholder="rotating-equipment" />
      {#if kbEditing}<div class="field-hint">code 创建后不可修改。</div>{/if}
    </div>
    <div class="field">
      <label for="kb-name">名称 <span class="required">*</span></label>
      <input id="kb-name" class="input" bind:value={kbForm.name} maxlength="128" />
    </div>
    <div class="field span-2">
      <label for="kb-desc">描述</label>
      <textarea id="kb-desc" class="textarea" bind:value={kbForm.description} maxlength="512"></textarea>
    </div>
    {#if kbFormError}
      <div class="form-error span-2" role="alert">
        {isApiError(kbFormError) ? kbFormError.message : '保存失败'}
      </div>
    {/if}
    <div class="cell-actions span-2" style="justify-content:flex-end">
      <button type="button" class="btn btn-sm" onclick={() => (kbModalOpen = false)} disabled={kbBusy}>取消</button>
      <button type="submit" class="btn btn-sm btn-primary" disabled={kbBusy} data-testid="kb-submit">{kbBusy ? '保存中…' : '保存'}</button>
    </div>
  </form>
</Modal>

<Modal open={docModalOpen} title={docEditing ? `文档 ${docEditing.sourceId}` : '新增文档'} size="wide" onclose={() => (docModalOpen = false)}>
  <form class="form-grid" onsubmit={submitDoc}>
    <div class="field">
      <label for="doc-source">sourceId <span class="required">*</span></label>
      <input id="doc-source" class="input" bind:value={docForm.sourceId} disabled={Boolean(docEditing) || !can('knowledge:write')} maxlength="64" placeholder="KB-ROT-001" />
    </div>
    <div class="field">
      <label for="doc-title">标题 <span class="required">*</span></label>
      <input id="doc-title" class="input" bind:value={docForm.title} maxlength="128" disabled={!can('knowledge:write')} />
    </div>
    <div class="field span-2">
      <label for="doc-content">正文 <span class="required">*</span></label>
      <textarea id="doc-content" class="textarea" style="min-height:220px" bind:value={docForm.content} maxlength="200000" disabled={!can('knowledge:write')} placeholder="粘贴纯文本；前端按文本渲染，不执行 HTML/脚本"></textarea>
      <div class="field-hint">{docForm.content.length} / 200000 字符 · 保存后后端按 320/64 重建切片</div>
    </div>
    {#if docFormError}
      <div class="form-error span-2" role="alert">
        {isApiError(docFormError) ? docFormError.message : '保存失败'}
      </div>
    {/if}
    <div class="cell-actions span-2" style="justify-content:flex-end">
      <button type="button" class="btn btn-sm" onclick={() => (docModalOpen = false)} disabled={docBusy}>{can('knowledge:write') ? '取消' : '关闭'}</button>
      {#if can('knowledge:write')}
        <button type="submit" class="btn btn-sm btn-primary" disabled={docBusy} data-testid="doc-submit">{docBusy ? '保存中…' : '保存'}</button>
      {/if}
    </div>
  </form>
</Modal>

<ConfirmDialog
  open={confirmOpen}
  title={confirmKind === 'kb' ? '删除知识库' : '删除文档'}
  message={confirmKind === 'kb'
    ? `将软删除知识库 ${confirmTarget?.label || ''} 并级联隐藏文档/切片；已产生的引用仍按原文档 ID 回查，删除后不再参与检索。`
    : `将软删除文档 ${confirmTarget?.label || ''}，其切片不再可检索；该操作保留历史 180 天。`}
  confirmText="确认删除"
  danger
  loading={confirmBusy}
  onconfirm={confirmDelete}
  oncancel={() => (confirmOpen = false)}
/>
