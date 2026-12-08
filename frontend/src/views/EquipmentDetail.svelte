<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { deleteEquipment, getEquipment, restoreEquipment } from '../api/equipments'
  import { listPoints, getThresholds } from '../api/points'
  import {
    createDeviceToken,
    getLatestValues,
    getSeries,
    revokeDeviceToken
  } from '../api/telemetry'
  import type {
    DeviceTokenCreated,
    Equipment,
    Point,
    SeriesRange,
    SeriesResponse,
    TelemetryLatestItem,
    Threshold
  } from '../api/types'
  import ConfirmDialog from '../components/ConfirmDialog.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import TrendChart from '../components/TrendChart.svelte'
  import { navigate } from '../router'
  import { abnormalWindowByThresholds } from '../utils/chartData'
  import { seriesMaxPoints } from '../utils/series'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import {
    equipmentStatusLabels,
    equipmentTypeLabels,
    formatDate,
    formatDateTime,
    formatNumber,
    healthStatusLabels,
    thresholdLevelLabels
  } from '../utils/format'

  let { id }: { id: string } = $props()

  let equipment = $state<Equipment | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let actionError = $state<unknown>(null)
  let pending = $state<'delete' | 'restore' | null>(null)
  let busy = $state(false)

  // 趋势：测点选择 + 1h/24h/7d 范围；默认 24h 且聚焦越阈值异常区间。
  let points = $state<Point[]>([])
  let selectedPointId = $state('')
  let range = $state<SeriesRange>('24h')
  let abnormalOnly = $state(true)
  let series = $state<SeriesResponse | null>(null)
  let thresholds = $state<Threshold[]>([])
  let seriesLoading = $state(false)
  let seriesError = $state<unknown>(null)

  // 最新测点值：3 秒轮询刷新。
  let latest = $state<TelemetryLatestItem[]>([])
  let latestError = $state<unknown>(null)
  let latestId: ReturnType<typeof setInterval> | null = null

  // 设备 Token：明文只保留在当前页面内存中，刷新即丢失，不写 localStorage。
  let tokenPanelOpen = $state(false)
  let tokenName = $state('采集端 Token')
  let tokenTtl = $state(90)
  let tokenBusy = $state(false)
  let tokenError = $state<unknown>(null)
  let createdToken = $state<DeviceTokenCreated | null>(null)

  const selectedPoint = $derived(points.find((point) => point.id === selectedPointId) || null)
  const pointById = $derived(new Map(points.map((point) => [point.id, point])))
  const activeThresholds = $derived(thresholds.filter((threshold) => threshold.enabled !== false))
  const abnormal = $derived(
    abnormalWindowByThresholds(
      (series?.samples || []).map((sample) => ({ ...sample, value: sample.value })),
      activeThresholds,
      2
    )
  )
  const displaySamples = $derived(abnormalOnly ? abnormal.samples : (series?.samples || []))
  const trendSeries = $derived(
    series && displaySamples.length > 0
      ? [
          {
            name: `${series.paramCode || selectedPoint?.paramCode || '测点'}${series.unit ? ` (${series.unit})` : ''}`,
            data: displaySamples.map((sample) => ({ time: sample.ts, value: sample.value }))
          }
        ]
      : []
  )
  const trendSummary = $derived(
    series
      ? abnormalOnly && abnormal.abnormalCount > 0
        ? `已聚焦 ${abnormal.abnormalCount} 个越阈值点，显示 ${displaySamples.length} 个样本`
        : abnormalOnly
          ? '窗口内无越阈值点，已展示完整趋势'
          : `显示 ${displaySamples.length} 个样本`
      : ''
  )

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

  async function refreshLatest(): Promise<void> {
    if (!can('telemetry:read')) return
    try {
      const result = await getLatestValues(id)
      latest = result.items
      latestError = null
    } catch (err) {
      latestError = err
    }
  }

  async function loadPointTrend(): Promise<void> {
    if (!selectedPointId) return
    seriesLoading = true
    seriesError = null
    try {
      const [thresholdSet, nextSeries] = await Promise.all([
        getThresholds(selectedPointId),
        getSeries(id, { point: selectedPointId, range, maxPoints: seriesMaxPoints(range) })
      ])
      thresholds = thresholdSet.levels || []
      series = nextSeries
    } catch (err) {
      seriesError = err
      series = null
      thresholds = []
    } finally {
      seriesLoading = false
    }
  }

  async function loadTrendMeta(): Promise<void> {
    if (!can('point:read')) return
    try {
      const page = await listPoints({ equipmentId: id, page: 1, size: 200 })
      points = page.items
      if (!selectedPointId && points.length > 0) {
        selectedPointId = points[0].id
        await loadPointTrend()
      }
    } catch (err) {
      seriesError = err
    }
  }

  function changePoint(event: Event): void {
    selectedPointId = (event.currentTarget as HTMLSelectElement).value
    series = null
    thresholds = []
    void loadPointTrend()
  }

  function changeRange(next: SeriesRange): void {
    if (range === next) return
    range = next
    void loadPointTrend()
  }

  async function bootDetail(): Promise<void> {
    await load()
    if (equipment) {
      await Promise.all([loadTrendMeta(), refreshLatest()])
    }
  }

  onMount(() => {
    void bootDetail()
    latestId = setInterval(() => {
      if (typeof document !== 'undefined' && document.hidden) return
      void refreshLatest()
    }, 3000)
    return () => {
      if (latestId) clearInterval(latestId)
      latestId = null
    }
  })

  async function submitToken(): Promise<void> {
    if (!tokenName.trim()) {
      tokenError = new Error('Token 名称不能为空')
      return
    }
    tokenBusy = true
    tokenError = null
    try {
      createdToken = await createDeviceToken(id, {
        name: tokenName.trim(),
        ttlDays: Number(tokenTtl) || 90
      })
      notify('success', '设备 Token 已创建；明文只展示这一次，请立即复制到采集端安全存储')
    } catch (err) {
      tokenError = err
    } finally {
      tokenBusy = false
    }
  }

  async function copyToken(): Promise<void> {
    if (!createdToken) return
    try {
      await navigator.clipboard.writeText(createdToken.token)
      notify('success', 'Token 已复制到剪贴板')
    } catch {
      notify('warning', '浏览器拒绝剪贴板访问，请手动选择 Token 文本复制')
    }
  }

  async function revokeCreatedToken(): Promise<void> {
    if (!createdToken) return
    tokenBusy = true
    tokenError = null
    try {
      await revokeDeviceToken(id, createdToken.id)
      notify('success', `Token ${createdToken.id} 已吊销，采集端后续上报将返回 401`)
      createdToken = null
    } catch (err) {
      tokenError = err
    } finally {
      tokenBusy = false
    }
  }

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
  subtitle="设备档案、健康分与运行趋势"
  eyebrow="主数据"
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

{#if equipment && !equipment.deletedAt}
  <nav class="p1-tabs" aria-label="设备业务页签" data-testid="equipment-p1-tabs">
    {#if can('health:read')}
      <button type="button" class="p1-tab" onclick={() => navigate(`/equipments/${id}/health`)}>健康度</button>
    {/if}
    {#if can('fault:read')}
      <button type="button" class="p1-tab" onclick={() => navigate(`/faults?equipmentId=${id}`)}>故障</button>
    {/if}
    {#if can('hazard:read')}
      <button type="button" class="p1-tab" onclick={() => navigate(`/hazards?equipmentId=${id}`)}>隐患</button>
    {/if}
    {#if can('workorder:read')}
      <button type="button" class="p1-tab" onclick={() => navigate(`/workorders?equipmentId=${id}`)}>工单</button>
    {/if}
    {#if can('archive:read')}
      <button type="button" class="p1-tab" onclick={() => navigate(`/equipments/${id}/archive`)}>运行档案</button>
    {/if}
  </nav>
{/if}

{#if actionError}
  <div class="error-banner" role="alert" style="margin-bottom:14px">
    <span aria-hidden="true">!</span>
    <div>
      {isApiError(actionError) ? actionError.message : '操作失败'}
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
          <div class="card-title">① 基础信息</div>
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
        <header class="card-header"><div class="card-title">② 使用信息</div></header>
        <div class="card-pad">
          <div class="kv-grid">
            <div class="kv"><div class="kv-label">所属组织</div><div class="kv-value">{equipment.orgName || equipment.orgId}</div></div>
            <div class="kv"><div class="kv-label">安装位置</div><div class="kv-value">{equipment.location || '—'}</div></div>
            <div class="kv"><div class="kv-label">产线 / 工艺线</div><div class="kv-value">{equipment.line || '—'}</div></div>
            <div class="kv"><div class="kv-label">运行状态</div><div class="kv-value">{equipmentStatusLabels[equipment.status] || equipment.status}</div></div>
            <div class="kv"><div class="kv-label">负责人</div><div class="kv-value">—</div></div>
          </div>
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">③ 技术参数</div></header>
        <div class="card-pad">
          <div class="kv-grid">
            <div class="kv"><div class="kv-label">额定功率</div><div class="kv-value">{formatNumber(equipment.ratedPowerKw, ' kW')}</div></div>
            <div class="kv"><div class="kv-label">额定转速</div><div class="kv-value">{formatNumber(equipment.ratedSpeedRpm, ' rpm')}</div></div>
            <div class="kv"><div class="kv-label">额定电压</div><div class="kv-value">{formatNumber(equipment.ratedVoltageV, ' V')}</div></div>
            <div class="kv"><div class="kv-label">额定电流</div><div class="kv-value">{formatNumber(equipment.ratedCurrentA, ' A')}</div></div>
          </div>
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">④ 补充信息</div></header>
        <div class="card-pad">
          <div class="kv-grid">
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

      <section class="card">
        <header class="card-header"><div class="card-title">⑤ 设备资料</div></header>
        <div class="card-pad">
          <div class="field-hint">设备说明书、安装手册等资料由后端附件服务托管；当前版本后端未提供附件接口，资料请在「运行档案」中以事件形式登记（含说明与文件编号）。</div>
          <button type="button" class="btn btn-sm" style="margin-top:8px" onclick={() => navigate(`/equipments/${id}/archive`)}>前往运行档案登记</button>
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">⑥ 快捷入口</div></header>
        <div class="card-pad">
          <div class="cell-actions">
            <button type="button" class="btn btn-sm" onclick={() => navigate(`/monitor/devices/${id}`)}>在线监测</button>
            <button type="button" class="btn btn-sm" onclick={() => navigate(`/equipments/${id}/health`)}>健康诊断</button>
            <button type="button" class="btn btn-sm" onclick={() => navigate(`/equipments/${id}/archive`)}>运行档案</button>
            <button type="button" class="btn btn-sm" onclick={() => navigate(`/alarms?deviceId=${id}`)}>查看告警</button>
          </div>
        </div>
      </section>

      <section class="card">
        <header class="card-header">
          <div>
            <div class="card-title">⑦ 测点最新值</div>
            <div class="card-subtle">自动刷新最新值；乱序旧点不覆盖，离线测点置灰</div>
          </div>
          {#if latestError}
            <span class="badge badge-amber">最新值暂不可用</span>
          {:else}
            <span class="badge badge-green">实时</span>
          {/if}
        </header>
        {#if latest.length === 0}
          <EmptyState
            icon="⌁"
            title="暂无最新值"
            description="设备尚未开始上报，或当前账号没有监测数据权限。"
          />
        {:else}
          <div class="table-wrap">
            <table class="data-table" data-testid="latest-table">
              <thead>
                <tr>
                  <th>测点</th>
                  <th>参数</th>
                  <th>最新值</th>
                  <th>质量</th>
                  <th>数据时间</th>
                  <th>在线</th>
                  <th>最后上报</th>
                </tr>
              </thead>
              <tbody>
                {#each latest as item (item.pointId)}
                  <tr class:row-offline={!item.online}>
                    <td>
                      <div class="cell-mono">{pointById.get(item.pointId)?.pointCode || item.pointId}</div>
                      <div class="cell-muted">#{item.pointId}</div>
                    </td>
                    <td class="cell-mono">{item.paramCode}</td>
                    <td class="cell-strong">{formatNumber(item.value, item.unit ? ` ${item.unit}` : '')}</td>
                    <td><span class="badge {item.quality === 'GOOD' ? 'badge-green' : 'badge-red'}">{item.quality === 'GOOD' ? '正常' : '异常'}</span></td>
                    <td class="cell-muted">{formatDateTime(item.ts)}</td>
                    <td>{#if item.online}<span class="badge badge-green">在线</span>{:else}<span class="badge badge-gray">离线</span>{/if}</td>
                    <td class="cell-muted">{formatDateTime(item.lastSeenAt)}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {/if}
      </section>

      <section class="card" data-testid="equipment-trend">
        <header class="card-header">
          <div>
            <div class="card-title">趋势与阈值线</div>
            <div class="card-subtle">默认聚焦越阈值异常区间；阈值线与均值带叠加展示</div>
          </div>
          <div class="tabs" style="margin:0;border-bottom:none">
            {#each ['1h', '24h', '7d'] as item (item)}
              <button
                type="button"
                class="tab"
                class:active={range === item}
                onclick={() => changeRange(item as SeriesRange)}
                data-testid={`trend-range-${item}`}
              >
                {item === '1h' ? '1 小时' : item === '24h' ? '24 小时' : '7 天'}
              </button>
            {/each}
          </div>
        </header>
        <div class="card-pad">
          {#if !can('point:read')}
            <div class="field-hint">当前角色没有 point:read 权限，无法选择测点查询趋势。</div>
          {:else if points.length === 0}
            <EmptyState
              icon="⌁"
              title="暂无测点"
              description="设备尚未配置测点；配置测点与四级阈值后，1 Hz 数据会在这里形成趋势并叠加阈值线。"
            >
              <button type="button" class="btn btn-sm" onclick={() => navigate(`/points?equipmentId=${equipment?.id}`)}>配置测点</button>
            </EmptyState>
          {:else}
            <div class="filter-bar" style="padding:0 0 12px;border-bottom:none">
              <div class="field" style="min-width:240px">
                <label for="trend-point">测点</label>
                <select id="trend-point" class="select" value={selectedPointId} onchange={changePoint}>
                  {#each points as point (point.id)}
                    <option value={point.id}>{point.pointCode} · {point.name}（{point.paramCode}）</option>
                  {/each}
                </select>
              </div>
              <label class="checkbox-row" style="align-self:end;min-height:36px">
                <input type="checkbox" bind:checked={abnormalOnly} data-testid="trend-abnormal-only" />
                仅看异常
              </label>
              <button type="button" class="btn btn-sm" onclick={() => loadPointTrend()} disabled={seriesLoading}>
                {seriesLoading ? '加载中…' : '刷新趋势'}
              </button>
              {#if trendSummary}<span class="field-hint" data-testid="trend-abnormal-summary">{trendSummary}</span>{/if}
              {#if series}<span class="badge badge-gray" data-testid="trend-sample-count">{series.samples.length} 点</span>{/if}
              {#if series}<span class="field-hint">{series.interval} 桶</span>{/if}
              {#if series?.truncated}<span class="badge badge-amber" data-testid="trend-truncated">已截断：仅保留最新 {series.samples.length} 点</span>{/if}
            </div>
            {#if seriesError}
              <ErrorState error={seriesError} title="趋势加载失败" onretry={() => loadPointTrend()} />
            {:else}
              <TrendChart
                title={`${selectedPoint?.pointCode || '测点'} 趋势`}
                subtitle="测点趋势、阈值参考线与异常区间"
                series={trendSeries}
                thresholds={activeThresholds}
                loading={seriesLoading}
                meanBand
                ariaLabel="设备测点趋势图，含阈值参考线与均值带"
                emptyTitle="暂无历史数据"
                emptyHint="该测点在此时间范围没有时序数据；接入上报后自动展示。"
              />
            {/if}
            {#if activeThresholds.length > 0}
              <div class="field-hint" style="margin-top:8px">
                阈值线：{activeThresholds.map((item) => `${thresholdLevelLabels[item.level]} ${item.value}`).join(' · ')}
              </div>
            {/if}
          {/if}
        </div>
      </section>

      <section class="card">
        <header class="card-header">
          <div class="card-title">⑧ 健康度趋势</div>
          <span class="card-subtle">设备健康快照</span>
        </header>
        <div class="chart-empty" data-testid="health-trend-empty">
          <div class="chart-empty-icon" aria-hidden="true">♡</div>
          <strong>暂无按日健康快照</strong>
          <span style="max-width:460px;text-align:center;line-height:1.6">
            当前健康状态为 {healthStatusLabels[equipment.healthStatus] || equipment.healthStatus}；告警处理后会按规则扣分与回补。
            设备级历史快照写入后自动展示，不使用当前值补造历史点。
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
            <span>编辑、删除与恢复均会留痕；设备被测点或传感器引用时不能删除，请先解除关联。</span>
          </div>
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">关联对象</div></header>
        <div class="card-pad">
          <div class="link-row">
            <button type="button" class="btn btn-sm" onclick={() => navigate(`/points?equipmentId=${equipment?.id}`)}>查看测点</button>
            <button type="button" class="btn btn-sm" onclick={() => navigate(`/sensors?equipmentId=${equipment?.id}`)}>查看传感器</button>
            {#if can('monitor:read')}
              <button type="button" class="btn btn-sm" onclick={() => navigate(`/monitor/devices/${equipment?.id}`)}>在线监测</button>
            {/if}
          </div>
          <p class="field-hint" style="margin-top:10px">
            测点与传感器必须属于同一设备；一个传感器最多绑定一个有效测点，删除前需先解绑。
          </p>
        </div>
      </section>

      {#if can('device_token:manage')}
        <section class="card" data-testid="device-token-card">
          <header class="card-header">
            <div class="card-title">设备 Token</div>
            <span class="badge badge-gray">仅 ADMIN / 设备管理员</span>
          </header>
          <div class="card-pad">
            {#if createdToken}
              <div class="warn-banner" style="margin-bottom:10px">
                <span aria-hidden="true">!</span>
                <div>明文只展示这一次，关闭/刷新后不可再查看；服务端只保存 SHA-256。</div>
              </div>
              <div class="token-secret" data-testid="device-token-secret">{createdToken.token}</div>
              <div class="health-row"><span class="health-label">Token ID</span><span class="cell-mono">{createdToken.id}</span></div>
              <div class="health-row"><span class="health-label">名称</span><span>{createdToken.name}</span></div>
              <div class="health-row"><span class="health-label">过期时间</span><span class="cell-muted">{formatDateTime(createdToken.expiresAt)}</span></div>
              <div class="link-row" style="margin-top:10px">
                <button type="button" class="btn btn-sm btn-primary" onclick={copyToken}>复制 Token</button>
                <button type="button" class="btn btn-sm btn-danger" onclick={revokeCreatedToken} disabled={tokenBusy}>吊销</button>
              </div>
            {:else if tokenPanelOpen}
              <div class="field">
                <label for="token-name">名称 <span class="required">*</span></label>
                <input id="token-name" class="input" bind:value={tokenName} maxlength="64" placeholder="如 1 号泵采集端" />
              </div>
              <div class="field" style="margin-top:8px">
                <label for="token-ttl">有效期（天）</label>
                <input id="token-ttl" class="input" type="number" min="1" max="365" bind:value={tokenTtl} />
              </div>
              {#if tokenError}
                <div class="form-error" role="alert" style="margin-top:8px">
                  {isApiError(tokenError) ? tokenError.message : tokenError instanceof Error ? tokenError.message : '创建失败'}
                </div>
              {/if}
              <div class="link-row" style="margin-top:10px">
                <button type="button" class="btn btn-sm btn-primary" onclick={submitToken} disabled={tokenBusy} data-testid="device-token-submit">
                  {tokenBusy ? '创建中…' : '创建 Token'}
                </button>
                <button type="button" class="btn btn-sm btn-ghost" onclick={() => (tokenPanelOpen = false)} disabled={tokenBusy}>取消</button>
              </div>
            {:else}
              <p class="field-hint">
                设备 Token 仅允许对本设备上报/心跳，读取任何列表返回 401/403；默认 90 天、可吊销，创建与吊销写审计。
              </p>
              <button type="button" class="btn btn-sm btn-primary" style="margin-top:10px" onclick={() => (tokenPanelOpen = true)} data-testid="device-token-create">
                创建 Token
              </button>
            {/if}
          </div>
        </section>
      {/if}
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
