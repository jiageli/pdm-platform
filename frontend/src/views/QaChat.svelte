<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import {
    askQa,
    createQaSession,
    deleteQaSession,
    feedbackQaMessage,
    listKnowledgeBases,
    listQaMessages,
    listQaSessions,
    regenerateQaMessage
  } from '../api/p1'
  import type { KnowledgeBase, Page, QaAnswer, QaMessage, QaSession } from '../api/types'
  import CitationViewer from '../components/CitationViewer.svelte'
  import ConfirmDialog from '../components/ConfirmDialog.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import ModelCircuitBanner from '../components/ModelCircuitBanner.svelte'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { formatDateTime } from '../utils/format'
  import { aiStatusClass, aiStatusLabels, aiSourceLabels } from '../utils/p1'

  const PAGE_SIZE = 20
  const SESSION_PAGE_SIZE = 20

  let sessions = $state<Page<QaSession> | null>(null)
  let sessionPage = $state(1)
  let sessionsLoading = $state(true)
  let sessionsError = $state<unknown>(null)

  let selectedId = $state('')
  let messages = $state<QaMessage[]>([])
  let msgPage = $state(1)
  let msgTotal = $state(0)
  let msgLoading = $state(false)
  let msgError = $state<unknown>(null)
  let initialLoaded = $state(false)
  // 防止旧会话的慢请求覆盖当前会话消息（切会话/新会话/提问并发时）。
  let messageRequest = 0

  let question = $state('')
  let asking = $state(false)
  let askError = $state<unknown>(null)
  let kbOptions = $state<KnowledgeBase[]>([])
  let selectedKbs = $state<string[]>([])
  const suggestions = ['轴承温度持续升高怎么处理？', '振动超标有哪些常见原因？', '如何制定停机检修计划？']
  let webEnabled = $state(false)

  let deleteOpen = $state(false)
  let deleteBusy = $state(false)
  let busyMessageId = $state('')
  let copiedId = $state('')
  let copyError = $state('')

  const currentSession = $derived((sessions?.items || []).find((item) => item.id === selectedId) || null)
  const hasEarlier = $derived(messages.length < msgTotal)


  function reasonLabel(reason?: string | null): string {
    if (!reason) return ''
    if (reason.startsWith('AI')) return reason // 已是中文描述
    const map: Record<string, string> = {
      LLM_UNAVAILABLE: 'AI 服务暂不可用',
      LLM_TIMEOUT: 'AI 服务响应超时',
      CITATION_OUT_OF_SCOPE: '引用不在本次检索范围内',
      SAFETY_CHECK_FAILED: '内容含危险操作已被拦截',
      NO_HIT: '知识库未命中相关内容',
      MECHANISM_REQUIRED: '缺少机理结论，请先完成诊断'
    }
    return map[reason] || 'AI 生成受限'
  }

  async function loadSessions(nextPage = 1, append = false): Promise<void> {
    sessionsLoading = true
    sessionsError = null
    try {
      const result = await listQaSessions({ page: nextPage, size: SESSION_PAGE_SIZE })
      if (append && sessions) {
        const known = new Set(sessions.items.map((item) => item.id))
        sessions = {
          ...result,
          items: [...sessions.items, ...result.items.filter((item) => !known.has(item.id))]
        }
      } else {
        sessions = result
      }
      sessionPage = nextPage
      if (!selectedId && result.items[0]) {
        selectedId = result.items[0].id
        await loadMessages(1)
      }
    } catch (err) {
      sessionsError = err
    } finally {
      sessionsLoading = false
    }
  }

  async function loadKbs(): Promise<void> {
    if (!can('knowledge:read')) return
    try {
      const result = await listKnowledgeBases({ page: 1, size: 100 })
      kbOptions = result.items.filter((item) => item.status !== 'DELETED')
    } catch {
      kbOptions = []
    }
  }

  async function selectSession(id: string): Promise<void> {
    if (selectedId === id && initialLoaded) return
    selectedId = id
    messages = []
    msgPage = 1
    msgTotal = 0
    initialLoaded = false
    await loadMessages(1)
  }

  async function loadMessages(nextPage: number): Promise<void> {
    if (!selectedId) return
    const seq = ++messageRequest
    const sessionId = selectedId
    msgLoading = true
    msgError = null
    try {
      const result = await listQaMessages(sessionId, { page: nextPage, size: PAGE_SIZE })
      if (seq !== messageRequest || sessionId !== selectedId) return
      if (nextPage === 1) {
        messages = result.items
        msgPage = 1
      } else {
        const known = new Set(messages.map((item) => item.id))
        const older = result.items.filter((item) => !known.has(item.id))
        messages = [...older, ...messages]
        msgPage = nextPage
      }
      msgTotal = result.total
      initialLoaded = true
    } catch (err) {
      if (seq === messageRequest && sessionId === selectedId) msgError = err
    } finally {
      if (seq === messageRequest && sessionId === selectedId) msgLoading = false
    }
  }

  onMount(() => {
    void loadSessions()
    void loadKbs()
  })

  async function newSession(): Promise<void> {
    sessionsError = null
    try {
      const created = await createQaSession({ title: '新会话' })
      selectedId = created.id
      messages = []
      msgPage = 1
      msgTotal = 0
      initialLoaded = true
      await loadSessions()
      notify('success', `会话 #${created.id} 已创建`)
    } catch (err) {
      sessionsError = err
    }
  }

  async function confirmDelete(): Promise<void> {
    if (!selectedId) return
    deleteBusy = true
    try {
      await deleteQaSession(selectedId)
      messages = []
      selectedId = ''
      initialLoaded = false
      deleteOpen = false
      notify('success', '会话已删除（软删，消息保留 180 天）')
      await loadSessions()
    } catch (err) {
      notify('error', isApiError(err) ? err.display() : '删除会话失败')
    } finally {
      deleteBusy = false
    }
  }

  function answerToMessage(answer: QaAnswer): QaMessage {
    return {
      id: answer.messageId,
      sessionId: answer.sessionId,
      role: 'ASSISTANT',
      content: answer.answer,
      citations: answer.citations || [],
      status: answer.status,
      source: answer.source,
      degraded: answer.degraded,
      degradedReason: answer.degradedReason,
      createdAt: answer.generatedAt
    }
  }

  async function submitAsk(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    const text = question.trim()
    if (!text || asking) return
    asking = true
    askError = null
    const wasNew = !selectedId
    try {
      const answer = await askQa({
        question: text,
        sessionId: selectedId || undefined,
        knowledgeBaseIds: selectedKbs,
        webEnabled: false,
        topK: 5
      })
      const userMessage: QaMessage = {
        id: `local-user-${Date.now()}`,
        sessionId: answer.sessionId,
        role: 'USER',
        content: text,
        createdAt: new Date().toISOString()
      }
      if (wasNew) {
        selectedId = answer.sessionId
        messages = [userMessage, answerToMessage(answer)]
        msgPage = 1
        msgTotal = 2
        initialLoaded = true
      } else {
        // 追加新消息，不重置已加载的历史分页；同时作废切会话前未完成的旧消息请求。
        messageRequest += 1
        msgLoading = false
        messages = [...messages, userMessage, answerToMessage(answer)]
        msgTotal += 2
      }
      question = ''
      await loadSessions()
      notify(
        answer.status === 'OK' ? 'success' : answer.status === 'BLOCKED' ? 'warning' : 'info',
        `问答结果：${aiStatusLabels[answer.status] || answer.status}`
      )
    } catch (err) {
      askError = err
      if (isApiError(err) && err.code === 'WEB_DISABLED') {
        webEnabled = false
      }
    } finally {
      asking = false
    }
  }

  async function copyMessage(message: QaMessage): Promise<void> {
    copyError = ''
    try {
      await navigator.clipboard.writeText(message.content)
      copiedId = message.id
      notify('success', '答案已复制到剪贴板')
      window.setTimeout(() => {
        if (copiedId === message.id) copiedId = ''
      }, 2000)
    } catch {
      copiedId = ''
      copyError = '浏览器拒绝剪贴板访问，请手动选择文本复制'
    }
  }

  async function regenerate(message: QaMessage): Promise<void> {
    if (busyMessageId) return
    busyMessageId = message.id
    try {
      const answer = await regenerateQaMessage(message.id)
      const replacement: QaMessage = {
        ...answerToMessage(answer),
        regeneratedFrom: message.regeneratedFrom || message.id
      }
      messages = messages.map((item) => (item.id === message.id ? replacement : item))
      notify('success', '已重新生成答案')
    } catch (err) {
      notify('error', isApiError(err) ? err.display() : '重新生成失败')
    } finally {
      busyMessageId = ''
    }
  }

  async function feedback(message: QaMessage, rating: 'HELPFUL' | 'NOT_HELPFUL'): Promise<void> {
    if (busyMessageId) return
    busyMessageId = message.id
    try {
      const updated = await feedbackQaMessage(message.id, { rating })
      messages = messages.map((item) =>
        item.id === message.id
          ? { ...item, feedbackRating: updated.feedbackRating ?? rating, feedbackReason: updated.feedbackReason || item.feedbackReason }
          : item
      )
      notify('success', rating === 'HELPFUL' ? '已标记有用' : '已标记无用，感谢反馈')
    } catch (err) {
      notify('error', isApiError(err) ? err.display() : '反馈提交失败')
    } finally {
      busyMessageId = ''
    }
  }

  function toggleKb(code: string): void {
    selectedKbs = selectedKbs.includes(code)
      ? selectedKbs.filter((item) => item !== code)
      : [...selectedKbs, code]
  }

</script>

<ModelCircuitBanner />

<PageHeader
  title="智能问答"
  subtitle="知识库问答与引用回原文。"
  eyebrow="AI 助手"
>

  <button type="button" class="btn btn-sm" onclick={() => loadSessions()} disabled={sessionsLoading}>刷新会话</button>
  {#if can('ai:ask')}
    <button type="button" class="btn btn-sm btn-primary" onclick={newSession} data-testid="qa-new-session">新建会话</button>
  {/if}
</PageHeader>

<div class="qa-layout">
  <aside class="card qa-sidebar">
    <header class="card-header">
      <div>
        <div class="card-title">我的会话</div>
        <div class="card-subtle">仅自己可见</div>
      </div>
      {#if sessions}<span class="badge badge-gray">{sessions.total}</span>{/if}
    </header>
    <div class="card-pad qa-sidebar-body" style="padding-top:8px">
      {#if sessionsLoading && !sessions}
        <LoadingState label="加载会话…" rows={3} />
      {:else if sessionsError && !sessions}
        <ErrorState error={sessionsError} title="会话加载失败" onretry={loadSessions} />
      {:else if !sessions?.items.length}
        <EmptyState icon="✦" title="还没有会话" description="直接提问会自动创建会话，也可以先点「新建会话」。" />
      {:else}
        <ul class="qa-session-list" data-testid="qa-session-list">
          {#each sessions.items as session (session.id)}
            <li>
              <button
                type="button"
                class="qa-session"
                class:active={session.id === selectedId}
                onclick={() => selectSession(session.id)}
                data-testid="qa-session-item"
              >
                <span class="qa-session-title">{session.title || `会话 #${session.id}`}</span>
                <span class="qa-session-meta">{session.messageCount} 条 · {formatDateTime(session.lastMessageAt || session.updatedAt)}</span>
              </button>
            </li>
          {/each}
        </ul>
        {#if sessions.total > sessions.items.length}
          <div style="text-align:center;margin-top:8px">
            <button
              type="button"
              class="btn btn-sm btn-ghost"
              onclick={() => loadSessions(sessionPage + 1, true)}
              disabled={sessionsLoading}
              data-testid="qa-load-more-sessions"
            >
              {sessionsLoading ? '加载中…' : `加载更多会话（剩余 ${sessions.total - sessions.items.length} 个）`}
            </button>
          </div>
        {/if}
      {/if}
    </div>
  </aside>

  <section class="card qa-main">
    <header class="card-header">
      <div>
        <div class="card-title">{currentSession?.title || (selectedId ? `会话 #${selectedId}` : '新提问')}</div>
        <div class="card-subtle">
          {#if selectedId}共 {msgTotal} 条消息{:else}未选择会话，提问后自动新建{/if}
        </div>
      </div>
      {#if selectedId}
        <button type="button" class="btn btn-sm btn-danger" onclick={() => (deleteOpen = true)} data-testid="qa-delete">删除会话</button>
      {/if}
    </header>

    <div class="qa-messages" data-testid="qa-messages">
      {#if !selectedId && messages.length === 0}
        <div class="qa-empty" data-testid="qa-empty">
          <div class="qa-empty-icon" aria-hidden="true">✦</div>
          <div class="state-title">你可以这样问我</div>
          <p class="state-desc">仅检索所选知识库；引用来自本次命中片段。</p>
          <div class="qa-suggestions">
            {#each suggestions as item (item)}
              <button type="button" class="ai-suggestion" onclick={() => { question = item }}>{item}</button>
            {/each}
          </div>
        </div>
      {:else if msgLoading && messages.length === 0}
        <LoadingState label="正在加载消息历史…" rows={4} />
      {:else if msgError && messages.length === 0}
        <ErrorState error={msgError} title="消息加载失败" onretry={() => loadMessages(1)} />
      {:else}
        {#if hasEarlier}
          <div style="text-align:center;margin-bottom:10px">
            <button
              type="button"
              class="btn btn-sm btn-ghost"
              onclick={() => loadMessages(msgPage + 1)}
              disabled={msgLoading}
              data-testid="qa-load-earlier"
            >
              {msgLoading ? '加载中…' : `加载更早消息（剩余 ${msgTotal - messages.length} 条）`}
            </button>
          </div>
        {/if}
        {#each messages as message (message.id)}
          <div class="qa-message {message.role === 'USER' ? 'qa-user' : 'qa-assistant'}" data-testid="qa-message">
            <div class="qa-bubble">
              <div class="qa-meta">
                <span class="badge {message.role === 'USER' ? 'badge-blue' : aiStatusClass(message.status || 'OK')}">
                  {message.role === 'USER' ? '我' : aiStatusLabels[message.status || 'OK']}
                </span>
                {#if message.source}<span class="cell-muted">{aiSourceLabels[message.source] || '其他来源'}</span>{/if}
                
                <span class="cell-muted">{formatDateTime(message.createdAt)}</span>
              </div>
              <div class="qa-content">{message.content}</div>
              {#if message.role === 'ASSISTANT'}
                {#if message.degraded || message.status === 'DEGRADED' || message.status === 'FAILED'}
                  <div class="warn-banner" style="margin:8px 0" data-testid="qa-degraded">
                    {message.status === 'FAILED' ? 'AI 生成失败' : '已降级'}
                    {#if message.degradedReason}：{reasonLabel(message.degradedReason)}{/if}
                  </div>
                {/if}
                {#if message.status === 'BLOCKED'}
                  <div class="error-banner" style="margin:8px 0" data-testid="qa-blocked">
                    安全拦截：{reasonLabel(message.degradedReason) || '未输出危险操作步骤'}
                  </div>
                {/if}
                <CitationViewer citations={message.citations || []} mode={message.citations?.length ? 'KB' : 'GENERAL'} />
                <div class="qa-actions">
                  <button type="button" class="btn-link" onclick={() => copyMessage(message)} data-testid="qa-copy">
                    {copiedId === message.id ? '已复制' : '复制'}
                  </button>
                  <button
                    type="button"
                    class="btn-link"
                    onclick={() => regenerate(message)}
                    disabled={busyMessageId === message.id}
                    data-testid="qa-regenerate"
                  >
                    {busyMessageId === message.id ? '重生成中…' : '重新生成'}
                  </button>
                  <button
                    type="button"
                    class="btn-link"
                    class:active={message.feedbackRating === 'HELPFUL'}
                    onclick={() => feedback(message, 'HELPFUL')}
                    disabled={busyMessageId === message.id}
                    data-testid="qa-feedback-helpful"
                  >
                    {message.feedbackRating === 'HELPFUL' ? '已赞' : '有用'}
                  </button>
                  <button
                    type="button"
                    class="btn-link"
                    class:active={message.feedbackRating === 'NOT_HELPFUL'}
                    onclick={() => feedback(message, 'NOT_HELPFUL')}
                    disabled={busyMessageId === message.id}
                    data-testid="qa-feedback-not-helpful"
                  >
                    {message.feedbackRating === 'NOT_HELPFUL' ? '已踩' : '无用'}
                  </button>
                  
                </div>
              {/if}
            </div>
          </div>
        {/each}
        {#if copyError}<div class="form-error" role="alert">{copyError}</div>{/if}
      {/if}
    </div>

    <form class="qa-composer" onsubmit={submitAsk}>
      <div class="field">
        <label for="qa-question">问题</label>
        <textarea
          id="qa-question"
          class="textarea"
          bind:value={question}
          maxlength="2000"
          placeholder="例如：轴承温度高怎么处理"
          disabled={asking}
          data-testid="qa-question"
        ></textarea>
      </div>
      <div class="qa-composer-row">
        <details class="qa-kb-picker kb-dropdown">
          <summary class="btn btn-sm">
            知识库{selectedKbs.length ? `（已选 ${selectedKbs.length}）` : '（全部可见）'}
          </summary>
          <div class="kb-menu">
            {#if kbOptions.length === 0}
              <div class="cell-muted kb-empty">暂无可见知识库，空选=全部可见库</div>
            {:else}
              {#each kbOptions as kb (kb.id)}
                <label class="checkbox-row kb-option" title={kb.code}>
                  <input type="checkbox" checked={selectedKbs.includes(kb.code)} onchange={() => toggleKb(kb.code)} />
                  <span class="kb-name">{kb.name || kb.code}</span>
                </label>
              {/each}
            {/if}
          </div>
        </details>
        <button type="submit" class="btn btn-primary" disabled={asking || !question.trim()} data-testid="qa-submit">
          {#if asking}<span class="spinner" aria-hidden="true"></span>{/if}
          {asking ? '检索并生成中…' : '发送'}
        </button>
      </div>
      {#if askError}
        <div class="form-error" role="alert" data-testid="qa-error">
          {isApiError(askError) ? askError.message : '提问失败'}
        </div>
      {/if}
      <div class="field-hint">
        仅检索选中知识库；引用来自本次检索结果，可点击查看原文；会话仅本人可见。
      </div>
    </form>
  </section>
</div>

<ConfirmDialog
  open={deleteOpen}
  title="删除会话"
  message="软删除后会话在列表中隐藏，消息保留 180 天后分批清理；此操作不可撤销。"
  confirmText="确认删除"
  danger
  loading={deleteBusy}
  onconfirm={confirmDelete}
  oncancel={() => (deleteOpen = false)}
/>
<style>
  .kb-dropdown { position: relative; }
  .kb-dropdown > summary { list-style: none; cursor: pointer; user-select: none; }
  .kb-dropdown > summary::-webkit-details-marker { display: none; }
  .kb-menu {
    position: absolute; z-index: 30; left: 0; bottom: calc(100% + 6px);
    min-width: 260px; max-height: 240px; overflow: auto;
    background: #fff; border: 1px solid #e6ebf2; border-radius: 10px;
    box-shadow: 0 8px 24px rgba(15,23,42,.12); padding: 8px 10px;
  }
  .kb-empty { padding: 6px 4px; }
  .kb-option { padding: 4px 2px; }

  .kb-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
    gap: 6px 12px;
    max-height: 168px;
    overflow: auto;
    padding: 4px 2px;
    border-radius: 8px;
  }
  .kb-option { align-items: center; }
  .kb-name { font-weight: 500; }
  .kb-code { font-size: var(--font-size-xs); }
</style>

