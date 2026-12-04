<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { deleteEquipment, getEquipment, restoreEquipment } from '../api/equipments'
  import type { Equipment } from '../api/types'
  import ConfirmDialog from '../components/ConfirmDialog.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import TrendChart from '../components/TrendChart.svelte'
  import { navigate } from '../router'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import {
    equipmentStatusLabels,
    equipmentTypeLabels,
    formatDate,
    formatDateTime,
    formatNumber,
    healthStatusLabels
  } from '../utils/format'

  let { id }: { id: string } = $props()

  let equipment = $state<Equipment | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let actionError = $state<unknown>(null)
  let pending = $state<'delete' | 'restore' | null>(null)
  let busy = $state(false)

  async function load(): Promise<void> {
    loading = true
    error = null
    try {
      equipment = await getEquipment(id)
    } catch (err) {
      error = err
    } finally {
      loading = false
    }
  }

  onMount(load)

  async function confirmPending(): Promise<void> {
    if (!equipment || !pending) return
    busy = true
    actionError = null
    try {
      if (pending === 'delete') {
        await deleteEquipment(equipment.id)
        notify('success', `设备 ${equipment.code} 已软删除`)
        pending = null
        // 软删后详情按契约返回 404，直接回台账；管理员可勾选「含软删记录」再恢复。
        navigate('/equipments', { replace: true })
      } else {
        await restoreEquipment(equipment.id, equipment.version)
        notify('success', `设备 ${equipment.code} 已恢复`)
        pending = null
        await load()
      }
    } catch (err) {
      pending = null
      actionError = err
    } finally {
      busy = false
    }
  }

  function healthClass(health: string): string {
    if (health === 'HEALTHY') return 'badge-green'
    if (health === 'SUB_HEALTHY') return 'badge-amber'
    if (health === 'FAULT') return 'badge-red'
    return 'badge-purple'
  }

  function statusClass(value: string): string {
    if (value === 'RUNNING') return 'badge-green'
    if (value === 'MAINTENANCE') return 'badge-amber'
    if (value === 'RETIRED') return 'badge-gray'
    return 'badge-blue'
  }
</script>

<PageHeader
  title={equipment ? `${equipment.name}` : '设备详情'}
  subtitle={equipment ? `设备编号 ${equipment.code} · 组织 ${equipment.orgName || equipment.orgId} · version ${equipment.version}` : '加载中…'}
  eyebrow="P0-A / 设备台账"
>
  <button type="button" class="btn btn-sm" onclick={() => navigate('/equipments')}>返回列表</button>
  {#if equipment && !equipment.deletedAt && can('equipment:write')}
    <button type="button" class="btn btn-sm" onclick={() => navigate(`/equipments/${equipment?.id}/edit`)}>编辑</button>
  {/if}
  {#if equipment && !equipment.deletedAt && can('equipment:write')}
    <button type="button" class="btn btn-sm btn-danger" onclick={() => (pending = 'delete')}>软删除</button>
  {/if}
  {#if equipment?.deletedAt && can('equipment:restore')}
    <button type="button" class="btn btn-sm btn-primary" onclick={() => (pending = 'restore')}>恢复设备</button>
  {/if}
</PageHeader>

{#if actionError}
  <div class="error-banner" role="alert" style="margin-bottom:14px">
    <span aria-hidden="true">!</span>
    <div>
      {isApiError(actionError) ? actionError.message : '操作失败'}
      {#if isApiError(actionError) && actionError.requestId}<span class="request-id">requestId: {actionError.requestId}</span>{/if}
    </div>
  </div>
{/if}

{#if loading}
  <LoadingState label="正在加载设备详情…" rows={6} />
{:else if error}
  <div class="card"><ErrorState error={error} title="设备详情加载失败" onretry={load} /></div>
{:else if !equipment}
  <div class="card"><EmptyState icon="◌" title="设备不存在" description="记录可能已被物理清理。" /></div>
{:else}
  {#if equipment.deletedAt}
    <div class="warn-banner" style="margin-bottom:14px" data-testid="deleted-banner">
      该设备已于 {formatDateTime(equipment.deletedAt)} 软删除，180 天内可恢复；恢复需携带删除前 version {equipment.version}。
    </div>
  {/if}

  <div class="detail-grid">
    <div class="detail-main">
      <section class="card">
        <header class="card-header">
          <div class="card-title">① 基本字段</div>
          <div style="display:flex;gap:6px">
            <span class="badge badge-teal">{equipmentTypeLabels[equipment.type] || equipment.type}</span>
            <span class="badge {statusClass(equipment.status)}">{equipmentStatusLabels[equipment.status] || equipment.status}</span>
            <span class="badge {healthClass(equipment.healthStatus)}">{healthStatusLabels[equipment.healthStatus] || equipment.healthStatus}</span>
          </div>
        </header>
        <div class="card-pad">
          <div class="kv-grid">
            <div class="kv"><div class="kv-label">设备编号</div><div class="kv-value cell-mono">{equipment.code}</div></div>
            <div class="kv"><div class="kv-label">设备名称</div><div class="kv-value">{equipment.name}</div></div>
            <div class="kv"><div class="kv-label">型号</div><div class="kv-value">{equipment.model || '—'}</div></div>
            <div class="kv"><div class="kv-label">制造商</div><div class="kv-value">{equipment.manufacturer || '—'}</div></div>
            <div class="kv"><div class="kv-label">投运日期</div><div class="kv-value">{formatDate(equipment.commissionDate)}</div></div>
            <div class="kv"><div class="kv-label">健康状态（只读）</div><div class="kv-value">{healthStatusLabels[equipment.healthStatus] || equipment.healthStatus}</div></div>
          </div>
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">② 归属 / ③ 运行 / ④ 管理</div></header>
        <div class="card-pad">
          <div class="kv-grid">
            <div class="kv"><div class="kv-label">所属组织</div><div class="kv-value">{equipment.orgName || equipment.orgId}（{equipment.orgId}）</div></div>
            <div class="kv"><div class="kv-label">安装位置</div><div class="kv-value">{equipment.location || '—'}</div></div>
            <div class="kv"><div class="kv-label">产线 / 工艺线</div><div class="kv-value">{equipment.line || '—'}</div></div>
            <div class="kv"><div class="kv-label">运行状态</div><div class="kv-value">{equipmentStatusLabels[equipment.status] || equipment.status}</div></div>
            <div class="kv"><div class="kv-label">额定功率</div><div class="kv-value">{formatNumber(equipment.ratedPowerKw, ' kW')}</div></div>
            <div class="kv"><div class="kv-label">额定转速</div><div class="kv-value">{formatNumber(equipment.ratedSpeedRpm, ' rpm')}</div></div>
            <div class="kv"><div class="kv-label">额定电压</div><div class="kv-value">{formatNumber(equipment.ratedVoltageV, ' V')}</div></div>
            <div class="kv"><div class="kv-label">额定电流</div><div class="kv-value">{formatNumber(equipment.ratedCurrentA, ' A')}</div></div>
            <div class="kv span-2">
              <div class="kv-label">标签</div>
              <div class="kv-value">
                {#if equipment.tags?.length}
                  <div class="threshold-chips">
                    {#each equipment.tags as tag}<span class="badge badge-gray">{tag}</span>{/each}
                  </div>
                {:else}—{/if}
              </div>
            </div>
            <div class="kv span-2"><div class="kv-label">备注</div><div class="kv-value">{equipment.remark || '—'}</div></div>
          </div>
        </div>
      </section>

      <TrendChart
        title="振动 / 温度趋势"
        subtitle="设备详情的时间序列面板；P0-A 不接入 1Hz 数据，阈值线由测点配置提供"
        series={[]}
        thresholds={[]}
        emptyTitle="暂无时序数据"
        emptyHint="P0-B 接入 telemetry_raw 后，该面板按测点展示趋势与四级阈值线；当前仅保留 ECharts 容器和空态。"
      />

      <section class="card">
        <header class="card-header">
          <div class="card-title">健康度趋势</div>
          <span class="card-subtle">P1 健康度服务 · 本阶段只读</span>
        </header>
        <div class="chart-empty" data-testid="health-trend-empty">
          <div class="chart-empty-icon" aria-hidden="true">♡</div>
          <strong>暂无健康度快照</strong>
          <span style="max-width:460px;text-align:center;line-height:1.6">
            healthStatus 当前为 {healthStatusLabels[equipment.healthStatus] || equipment.healthStatus}，由种子/运维流程写入；P1 将按日生成健康度趋势。
          </span>
        </div>
      </section>
    </div>

    <div class="detail-side">
      <section class="card">
        <header class="card-header"><div class="card-title">生命周期</div></header>
        <div class="card-pad">
          <div class="health-row"><span class="health-label">当前 version</span><span class="cell-mono">{equipment.version}</span></div>
          <div class="health-row"><span class="health-label">创建时间</span><span class="cell-muted">{formatDateTime(equipment.createdAt)}</span></div>
          <div class="health-row"><span class="health-label">更新时间</span><span class="cell-muted">{formatDateTime(equipment.updatedAt)}</span></div>
          <div class="health-row">
            <span class="health-label">软删除</span>
            {#if equipment.deletedAt}
              <span class="badge badge-gray">{formatDateTime(equipment.deletedAt)}</span>
            {:else}<span class="badge badge-green">未删除</span>{/if}
          </div>
          <div class="timeline-note" style="margin-top:12px">
            <span aria-hidden="true">ⓘ</span>
            <span>编辑、删除与恢复均会写入审计：before/after、操作人、IP 与 requestId。删除被测点/传感器引用时返回 409 REFERENCED。</span>
          </div>
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">关联对象</div></header>
        <div class="card-pad">
          <div class="link-row">
            <button type="button" class="btn btn-sm" onclick={() => navigate(`/points?equipmentId=${equipment?.id}`)}>查看测点</button>
            <button type="button" class="btn btn-sm" onclick={() => navigate(`/sensors?equipmentId=${equipment?.id}`)}>查看传感器</button>
          </div>
          <p class="field-hint" style="margin-top:10px">
            测点与传感器必须属于同一设备；一个传感器最多绑定一个有效测点，删除前需先解绑。
          </p>
        </div>
      </section>
    </div>
  </div>
{/if}

<ConfirmDialog
  open={pending !== null}
  title={pending === 'restore' ? '恢复设备' : '软删除设备'}
  message={equipment
    ? pending === 'restore'
      ? `确认恢复设备 ${equipment.code}？恢复后 version 保持 ${equipment.version}。`
      : `确认软删除设备 ${equipment.code}？软删后详情返回 404，180 天内可恢复。`
    : ''}
  confirmText={pending === 'restore' ? '恢复' : '软删除'}
  danger={pending !== 'restore'}
  loading={busy}
  onconfirm={confirmPending}
  oncancel={() => (pending = null)}
/>
