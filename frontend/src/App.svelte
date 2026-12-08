<script lang="ts">
  import { onMount } from 'svelte'
  import { onForbidden, onUnauthorized } from './api/client'
  import AppShell from './components/AppShell.svelte'
  import ToastHost from './components/ToastHost.svelte'
  import {
    currentLocation,
    evaluateAccess,
    matchRoute,
    navigate,
    redirectToLogin
  } from './router'
  import { auth, clearSession, hasPermissionFrom, loadSession, logoutUser } from './stores/auth'
  import { notify } from './stores/notifications'
  import Alarms from './views/Alarms.svelte'
  import Audits from './views/Audits.svelte'
  import Dashboard from './views/Dashboard.svelte'
  import Monitor from './views/Monitor.svelte'
  import MonitorDevice from './views/MonitorDevice.svelte'
  import EquipmentDetail from './views/EquipmentDetail.svelte'
  import EquipmentForm from './views/EquipmentForm.svelte'
  import EquipmentList from './views/EquipmentList.svelte'
  import Forbidden from './views/Forbidden.svelte'
  import Import from './views/Import.svelte'
  import Login from './views/Login.svelte'
  import NotFound from './views/NotFound.svelte'
  import ParameterLibrary from './views/ParameterLibrary.svelte'
  import Points from './views/Points.svelte'
  import Sensors from './views/Sensors.svelte'
  import Thresholds from './views/Thresholds.svelte'
  import Faults from './views/Faults.svelte'
  import Hazards from './views/Hazards.svelte'
  import WorkOrders from './views/WorkOrders.svelte'
  import EquipmentHealth from './views/EquipmentHealth.svelte'
  import EquipmentArchive from './views/EquipmentArchive.svelte'
  import QaChat from './views/QaChat.svelte'
  import Knowledge from './views/Knowledge.svelte'
  import Algorithm from './views/Algorithm.svelte'
  import SsoCallback from './views/SsoCallback.svelte'
  import IntegrationStatus from './views/IntegrationStatus.svelte'

  let location = $state(currentLocation())

  const pathname = $derived(location.split('?')[0])
  const match = $derived(matchRoute(pathname))
  const permission = $derived(match.route?.permission || '')
  const access = $derived(
    evaluateAccess(match, Boolean($auth.token), (code) => hasPermissionFrom($auth, code))
  )

  const routeTitles: Record<string, string> = {
    login: '登录',
    dashboard: '运行总览',
    monitor: '在线监测',
    'monitor-device': '设备监测详情',
    alarms: '告警中心',
    'equipment-list': '设备台账',
    'equipment-new': '新增设备',
    'equipment-import': '设备批量导入',
    'equipment-detail': '设备详情',
    'equipment-edit': '编辑设备',
    parameters: '参数库',
    sensors: '传感器',
    points: '测点与阈值',
    thresholds: '四级阈值',
    faults: '故障清单',
    'fault-detail': '故障详情',
    hazards: '隐患清单',
    'hazard-detail': '隐患详情',
    workorders: '工单中心',
    'workorder-detail': '工单详情',
    'equipment-health': '设备健康度',
    'equipment-archive': '运行档案',
    qa: '智能问答',
    knowledge: '知识库',
    algorithms: '算法管理',
    audits: '审计日志',
    integration: '系统管理',
    'sso-callback': '平台登录',
    forbidden: '无权限',
    'not-found': '页面不存在'
  }
  const pageTitle = $derived(routeTitles[match.route?.name || 'not-found'] || 'PDM')

  function sync(): void {
    location = currentLocation()
  }

  async function boot(): Promise<void> {
    if ($auth.token) await loadSession()
    sync()
    if (evaluateAccess(matchRoute(currentLocation().split('?')[0]), Boolean($auth.token), (code) => hasPermissionFrom($auth, code)) === 'login') {
      redirectToLogin()
    }
  }

  onMount(() => {
    onUnauthorized(() => {
      clearSession()
      redirectToLogin()
    })
    onForbidden((message) => {
      notify('error', message || '无权限执行该操作')
    })
    window.addEventListener('popstate', sync)
    window.addEventListener('pdm:navigate', sync)
    void boot()
    return () => {
      onUnauthorized(null)
      onForbidden(null)
      window.removeEventListener('popstate', sync)
      window.removeEventListener('pdm:navigate', sync)
    }
  })


  $effect(() => {
    if (access === 'login') redirectToLogin()
  })

  async function logout(): Promise<void> {
    await logoutUser()
    notify('info', '已退出登录')
    navigate('/login', { replace: true })
  }
</script>

{#if match.route?.public}
  {#if match.route.name === 'login'}
    <Login />
  {:else if match.route.name === 'sso-callback'}
    <SsoCallback />
  {:else}
    <NotFound />
  {/if}
{:else if access === 'login' || (!$auth.ready && $auth.token)}
  <div class="state-block" style="min-height:100vh">
    <span class="spinner dark" aria-hidden="true"></span>
    <div class="state-title">正在校验登录状态…</div>
    <p class="state-desc">未登录将跳转到 /login?redirect=当前地址。</p>
  </div>
{:else if access === 'ok' || access === 'forbidden' || access === 'not-found'}
  <AppShell activePath={pathname} title={pageTitle} user={$auth.user} onlogout={logout}>
    {#if access === 'forbidden'}
      <Forbidden {permission} />
    {:else if access === 'not-found'}
      <NotFound />
    {:else if match.route?.name === 'dashboard'}
      <Dashboard />
    {:else if match.route?.name === 'monitor'}
      <Monitor />
    {:else if match.route?.name === 'monitor-device'}
      <MonitorDevice id={match.params.id} />
    {:else if match.route?.name === 'alarms'}
      <Alarms />
    {:else if match.route?.name === 'equipment-list'}
      <EquipmentList />
    {:else if match.route?.name === 'equipment-new'}
      <EquipmentForm />
    {:else if match.route?.name === 'equipment-import'}
      <Import />
    {:else if match.route?.name === 'equipment-detail'}
      <EquipmentDetail id={match.params.id} />
    {:else if match.route?.name === 'equipment-edit'}
      <EquipmentForm id={match.params.id} />
    {:else if match.route?.name === 'parameters'}
      <ParameterLibrary />
    {:else if match.route?.name === 'sensors'}
      <Sensors />
    {:else if match.route?.name === 'points'}
      <Points />
    {:else if match.route?.name === 'thresholds'}
      <Thresholds id={match.params.id} />
    {:else if match.route?.name === 'faults'}
      <Faults />
    {:else if match.route?.name === 'fault-detail'}
      <Faults id={match.params.id} />
    {:else if match.route?.name === 'hazards'}
      <Hazards />
    {:else if match.route?.name === 'hazard-detail'}
      <Hazards id={match.params.id} />
    {:else if match.route?.name === 'workorders'}
      <WorkOrders />
    {:else if match.route?.name === 'workorder-detail'}
      <WorkOrders id={match.params.id} />
    {:else if match.route?.name === 'equipment-health'}
      <EquipmentHealth id={match.params.id} />
    {:else if match.route?.name === 'equipment-archive'}
      <EquipmentArchive id={match.params.id} />
    {:else if match.route?.name === 'qa'}
      <QaChat />
    {:else if match.route?.name === 'knowledge'}
      <Knowledge />
    {:else if match.route?.name === 'algorithms'}
      <Algorithm />
    {:else if match.route?.name === 'audits'}
      <Audits />
    {:else if match.route?.name === 'integration'}
      <IntegrationStatus />
    {:else}
      <NotFound />
    {/if}
  </AppShell>
{:else}
  <div class="state-block" style="min-height:100vh">
    <span class="spinner dark" aria-hidden="true"></span>
    <div class="state-title">正在跳转…</div>
  </div>
{/if}

<ToastHost />
