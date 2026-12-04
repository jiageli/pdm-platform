<script lang="ts">
  import { getSsoAuthorizeUrl } from '../api/auth'
  import { isApiError } from '../api/client'
  import { navigate, queryParam } from '../router'
  import { auth, loginUser } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { safeRedirect } from '../utils/format'

  let username = $state('')
  let password = $state('')
  let error = $state<unknown>(null)
  let fieldError = $state('')
  let ssoUrl = $state('')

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

  async function mockSso(): Promise<void> {
    try {
      const result = await getSsoAuthorizeUrl(`${window.location.origin}/dashboard`)
      ssoUrl = result.authorizeUrl
      notify('info', `SSO adapter 当前为 ${result.mode} 模式，P2 再接入真实 IdP`)
    } catch (err) {
      error = err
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
      <div class="login-kicker">P0-A · 基座与主数据</div>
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
    <div style="font-size:11px;color:#71849c;line-height:1.7">
      P0-A 范围：登录、设备主数据、参数/传感器/测点/阈值、审计。<br />
      时序接入、告警计算、健康度与 AI 在后续阶段交付。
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
        <div class="account-hints-title">开发种子账号（密码由环境变量注入）</div>
        <div class="account-pills">
          {#each accounts as account (account.username)}
            <button type="button" class="account-pill" onclick={() => fillAccount(account.username)}>
              {account.username} · {account.label}
            </button>
          {/each}
        </div>
      </div>

      <div style="margin-top:16px;display:flex;align-items:center;justify-content:space-between;gap:10px">
        <button type="button" class="btn btn-sm btn-ghost" onclick={mockSso}>SSO 授权（mock）</button>
        <span class="cell-muted">P2 接入真实 IdP</span>
      </div>
      {#if ssoUrl}
        <div class="info-banner" style="margin-top:10px;word-break:break-all">
          mock authorizeUrl：<span class="cell-mono">{ssoUrl}</span>
        </div>
      {/if}

      <p class="login-foot">
        登录即代表你同意平台审计策略。连续失败可能触发 5 次/分钟/IP 限流。<br />
        本地开发：<span class="cell-mono">npm run dev</span> · API 代理见 vite.config.ts
      </p>
    </div>
  </section>
</div>
