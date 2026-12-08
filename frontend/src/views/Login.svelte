<script lang="ts">
  import { breakGlassLogin, getSsoAuthorizeUrl } from '../api/auth'
  import { isApiError } from '../api/client'
  import { navigate, queryParam } from '../router'
  import { auth, loginUser, setSession } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { safeRedirect } from '../utils/format'
  import { assignLocation } from '../utils/navigation'

  let username = $state('')
  let password = $state('')
  let error = $state<unknown>(null)
  let fieldError = $state('')
  let ssoLoading = $state(false)
  let breakOpen = $state(false)
  let breakReason = $state('')
  let breakLoading = $state(false)
  let breakError = $state<unknown>(null)

  const accounts = [
    { username: 'admin', label: '系统管理员' },
    { username: 'mgr-a', label: '华东设备管理员' },
    { username: 'mgr-b', label: '华南设备管理员' },
    { username: 'operator', label: '运行人员' },
    { username: 'maint', label: '检修人员' },
    { username: 'viewer', label: '访客' }
  ]

  const loading = $derived($auth.loading)

  $effect(() => {
    if ($auth.token && $auth.user) navigate(safeRedirect(queryParam('redirect')), { replace: true })
  })

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    error = null
    fieldError = ''
    if (!username.trim()) {
      fieldError = '请输入用户名'
      return
    }
    if (password.length < 8) {
      fieldError = '密码至少 8 位'
      return
    }
    try {
      const redirect = safeRedirect(queryParam('redirect'))
      await loginUser(username.trim(), password)
      navigate(redirect, { replace: true })
    } catch (err) {
      error = err
      if (isApiError(err) && err.code === 'TOO_MANY_REQUESTS') {
        notify('warning', '登录尝试过于频繁，请稍后再试', err.requestId)
      }
    }
  }

  function fillAccount(name: string): void {
    username = name
    fieldError = ''
  }

  async function startSso(): Promise<void> {
    ssoLoading = true
    error = null
    try {
      const redirect = safeRedirect(queryParam('redirect'))
      const result = await getSsoAuthorizeUrl(redirect)
      // 一次性凭据由服务端生成并存储；前端只负责整页跳转，不缓存/复用。
      notify('info', '认证入口已生成，正在跳转统一认证…')
      assignLocation(result.authorizeUrl)
    } catch (err) {
      error = err
    } finally {
      ssoLoading = false
    }
  }

  async function submitBreakGlass(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    breakError = null
    // 与后端 service/integration_sso.go 的 BreakGlass 校验逐字对齐：
    // 密码按字节长度 12～128；原因按字符（rune）8～500。
    if (!username.trim() || password.length < 12 || password.length > 128) {
      breakError = new Error('请填写账号与 12～128 位密码')
      return
    }
    const reason = breakReason.trim()
    const reasonChars = Array.from(reason).length
    if (reasonChars < 8 || Array.from(breakReason).length > 500) {
      breakError = new Error('应急登录必须填写 8～500 个字符的应急原因')
      return
    }
    breakLoading = true
    try {
      const session = await breakGlassLogin({
        username: username.trim(),
        password,
        reason
      })
      setSession(session)
      notify('warning', '应急会话已建立，操作全程审计')
      navigate(safeRedirect(queryParam('redirect')), { replace: true })
    } catch (err) {
      breakError = err
    } finally {
      breakLoading = false
    }
  }
</script>

<div class="login-screen">
  <section class="login-visual" aria-label="产品介绍">
    <div>
      <div class="brand" style="padding:0;margin-bottom:38px">
        <div class="brand-mark">P</div>
        <div>
          <div class="brand-title">PDM 预测性维护</div>
          <div class="brand-sub">Predictive Maintenance</div>
        </div>
      </div>
      <div class="login-kicker">设备预测性维护平台</div>
      <h2 class="login-title">让每一台旋转设备的<br />健康状态可追溯、可治理</h2>
      <p class="login-desc">
        统一设备台账、参数库、传感器、测点与四级阈值，所有写操作留痕；组织闭包与按钮级权限在入口完成隔离。
      </p>
      <div class="login-points">
        <div class="login-point">
          <strong>主数据闭环</strong>
          <span>设备四组字段、编号禁改、软删 180 天可恢复</span>
        </div>
        <div class="login-point">
          <strong>四级阈值</strong>
          <span>预警 / 报警 / 严重 / 停机，方向与持续点数校验</span>
        </div>
        <div class="login-point">
          <strong>审计可回溯</strong>
          <span>前后值快照、操作人、IP 与 requestId</span>
        </div>
        <div class="login-point">
          <strong>两阶段导入</strong>
          <span>zip 校验报告逐行定位，同批次幂等提交</span>
        </div>
      </div>
    </div>
    <div style="font-size: var(--font-size-xs);color:#71849c;line-height:1.7">
      从设备台账、在线监测到告警闭环与智能问答，<br />
      一条链路支撑设备健康管理。
    </div>
  </section>

  <section class="login-panel">
    <div class="login-card">
      <h1>登录控制台</h1>
      <p class="muted">使用平台账号登录。5 个角色共用同一入口，数据范围由服务端组织闭包决定。</p>

      <form class="login-form" onsubmit={submit} novalidate>
        <div class="field">
          <label for="username">用户名</label>
          <input
            id="username"
            class="input"
            name="username"
            autocomplete="username"
            maxlength="64"
            placeholder="例如 admin"
            bind:value={username}
            disabled={loading}
            data-testid="login-username"
          />
        </div>
        <div class="field">
          <label for="password">密码</label>
          <input
            id="password"
            class="input"
            name="password"
            type="password"
            autocomplete="current-password"
            maxlength="128"
            placeholder="由 PDM_SEED_PASSWORD 注入"
            bind:value={password}
            disabled={loading}
            data-testid="login-password"
          />
        </div>

        {#if fieldError}<p class="form-error" role="alert">{fieldError}</p>{/if}
        {#if error}
          <div class="error-banner" role="alert" data-testid="login-error">
            <span aria-hidden="true">!</span>
            <div>
              {isApiError(error) ? error.message : '登录失败，请稍后重试'}
              {#if isApiError(error) && error.requestId}
                <span class="request-id">requestId: {error.requestId}</span>
              {/if}
            </div>
          </div>
        {/if}

        <button type="submit" class="btn btn-primary" disabled={loading} data-testid="login-submit">
          {#if loading}<span class="spinner" aria-hidden="true"></span>{/if}
          {loading ? '正在登录…' : '登录'}
        </button>
      </form>

      <div class="account-hints">
        <div class="account-hints-title">演示账号（密码由部署环境配置）</div>
        <div class="account-pills">
          {#each accounts as account (account.username)}
            <button type="button" class="account-pill" onclick={() => fillAccount(account.username)}>
              {account.username} · {account.label}
            </button>
          {/each}
        </div>
      </div>

      <div style="margin-top:16px;display:flex;align-items:center;justify-content:space-between;gap:10px">
        <button
          type="button"
          class="btn btn-sm btn-ghost"
          onclick={startSso}
          disabled={ssoLoading || loading}
          data-testid="login-sso"
        >
          {ssoLoading ? '正在获取授权入口…' : '能源平台 SSO 登录'}
        </button>
        <span class="cell-muted" data-testid="login-sso-mode">
          统一认证入口
        </span>
      </div>
      <div style="margin-top:14px">
        <button
          type="button"
          class="btn btn-sm btn-ghost"
          onclick={() => (breakOpen = !breakOpen)}
          data-testid="break-glass-toggle"
        >
          {breakOpen ? '收起应急登录' : '应急登录'}
        </button>
        {#if breakOpen}
          <form class="login-form" style="margin-top:10px;gap:10px" onsubmit={submitBreakGlass} novalidate>
            <div class="field">
              <label for="break-reason">应急原因（必填，写入审计）</label>
              <input
                id="break-reason"
                class="input"
                name="reason"
                maxlength="500"
                placeholder="例如：生产事故应急排查（至少 8 个字符）"
                bind:value={breakReason}
                disabled={breakLoading}
                data-testid="break-glass-reason"
              />
            </div>
            {#if breakError}
              <div class="error-banner" role="alert" data-testid="break-glass-error">
                <span aria-hidden="true">!</span>
                <div>
                  {isApiError(breakError) ? breakError.message : breakError instanceof Error ? breakError.message : '应急登录失败'}
                  {#if isApiError(breakError) && breakError.requestId}
                    <span class="request-id">requestId: {breakError.requestId}</span>
                  {/if}
                </div>
              </div>
            {/if}
            <button type="submit" class="btn btn-sm" disabled={breakLoading} data-testid="break-glass-submit">
              {breakLoading ? '正在验证…' : '使用上方账号应急登录'}
            </button>
            <p class="field-hint" data-testid="break-glass-hint">
              密码 12～128 位、原因 8～500 字符。应急登录默认关闭，仅管理员可用，操作全程审计。
            </p>
          </form>
        {/if}
      </div>

      <p class="login-foot">
        登录即代表你同意平台审计策略。连续失败将触发登录频率限制。
      </p>
    </div>
  </section>
</div>
