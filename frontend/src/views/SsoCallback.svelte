<script lang="ts">
  import { onMount } from 'svelte'
  import { exchangeSsoTicket } from '../api/auth'
  import { isApiError } from '../api/client'
  import { navigate, queryParam } from '../router'
  import { setSession } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { safeRedirect } from '../utils/format'

  type Phase = 'exchanging' | 'error' | 'done'

  let phase = $state<Phase>('exchanging')
  let error = $state<unknown>(null)
  let missingTicket = $state(false)
  let started = false

  const ticket = queryParam('ticket') || ''
  const idpError = queryParam('error') || ''
  const idpErrorDescription = queryParam('error_description') || ''

  const errorCode = $derived(isApiError(error) ? error.code : '')
  const errorMessage = $derived(
    isApiError(error) ? error.message : error instanceof Error ? error.message : 'SSO 登录失败'
  )
  const requestId = $derived(isApiError(error) ? error.requestId : '')

  async function exchange(): Promise<void> {
    if (started) return
    started = true

    if (idpError) {
      missingTicket = false
      error = new Error(`平台认证失败：${idpErrorDescription || idpError}`)
      phase = 'error'
      return
    }
    if (!ticket) {
      missingTicket = true
      error = new Error('缺少一次性 ticket，无法建立会话')
      phase = 'error'
      return
    }

    phase = 'exchanging'
    error = null
    try {
      const session = await exchangeSsoTicket(ticket)
      setSession(session)
      phase = 'done'
      notify('success', `平台 SSO 登录成功：${session.user.displayName}`)
      navigate(safeRedirect(queryParam('redirect')), { replace: true })
    } catch (err) {
      // 失败不建会话：本地不写 token、不调用 setSession。
      error = err
      phase = 'error'
    }
  }

  onMount(() => {
    void exchange()
  })

  function backToLogin(): void {
    navigate('/login', { replace: true })
  }
</script>

<main class="login-screen" aria-live="polite" data-testid="sso-callback">
  <section class="login-panel" style="grid-column:1 / -1;min-height:100vh">
    <div class="login-card" style="max-width:480px">
      {#if phase === 'exchanging'}
        <div class="state-block" style="min-height:0;padding:18px 0" data-testid="sso-exchanging">
          <span class="spinner dark" aria-hidden="true"></span>
          <div class="state-title">正在兑换平台登录票据…</div>
          <p class="state-desc">
            一次性 ticket 由服务端 GETDEL 消费；请勿刷新或重复打开本页面。
          </p>
        </div>
      {:else if phase === 'error'}
        <div class="state-block" style="min-height:0;padding:12px 0" role="alert" data-testid="sso-error">
          <div class="state-icon" style="color:var(--red);background:var(--red-soft)" aria-hidden="true">!</div>
          <div class="state-title">平台登录未完成</div>
          <p class="state-desc">{missingTicket ? '缺少 ticket，未建立会话。' : errorMessage}</p>
          {#if errorCode || requestId}
            <div class="cell-mono" style="font-size: var(--font-size-xs);color:var(--ink-muted);word-break:break-all;text-align:center">
              {#if errorCode}错误码：{errorCode}{/if}{#if errorCode && requestId} · {/if}{#if requestId}requestId：{requestId}{/if}
            </div>
          {/if}
          <div class="state-actions">
            <button type="button" class="btn btn-primary btn-sm" onclick={backToLogin} data-testid="sso-back-login">
              返回账号登录
            </button>
          </div>
          <p class="state-desc" style="margin-top:12px;font-size: var(--font-size-xs)">
            错误 state/nonce 或过期/被重放的 ticket 一律 401，不签发 JWT、不写 LOGIN_SUCCESS 审计。
          </p>
        </div>
      {:else}
        <div class="state-block" style="min-height:0;padding:18px 0" data-testid="sso-success">
          <span class="spinner dark" aria-hidden="true"></span>
          <div class="state-title">登录成功，正在进入工作台…</div>
        </div>
      {/if}
    </div>
  </section>
</main>
