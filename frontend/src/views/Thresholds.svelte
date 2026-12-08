<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { getPoint, getThresholds, putThresholds } from '../api/points'
  import type { Point, Threshold, ThresholdSet } from '../api/types'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import ThresholdEditor from '../components/ThresholdEditor.svelte'
  import TrendChart from '../components/TrendChart.svelte'
  import { navigate } from '../router'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { formatDateTime, thresholdLevelLabels } from '../utils/format'
  import { defaultThresholds, validateThresholdLevels } from '../utils/thresholds'

  let { id }: { id: string } = $props()

  let point = $state<Point | null>(null)
  let thresholdSet = $state<ThresholdSet | null>(null)
  let levels = $state<Threshold[]>([])
  let version = $state(1)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let saving = $state(false)
  let saveError = $state<unknown>(null)
  let clientError = $state<{ field: string; message: string } | null>(null)
  let loadedFromDefault = $state(false)

  async function load(): Promise<void> {
    loading = true
    error = null
    try {
      point = await getPoint(id)
      const set = await getThresholds(id)
      thresholdSet = set
      version = set.version || point.version
      if (set.levels.length === 0) {
        levels = defaultThresholds()
        loadedFromDefault = true
      } else {
        levels = set.levels.map((level) => ({ ...level, enabled: level.enabled !== false }))
        loadedFromDefault = false
      }
    } catch (err) {
      error = err
    } finally {
      loading = false
    }
  }

  onMount(load)

  function updateLevels(next: Threshold[]): void {
    levels = next
    clientError = null
  }

  function applyDefaults(): void {
    levels = defaultThresholds()
    loadedFromDefault = true
    clientError = null
  }

  async function save(): Promise<void> {
    saveError = null
    clientError = validateThresholdLevels(levels)
    if (clientError) return
    if (!can('threshold:write')) {
      saveError = new Error('当前角色没有 threshold:write 权限')
      return
    }
    saving = true
    try {
      const updated = await putThresholds(id, { version, levels })
      thresholdSet = updated
      version = updated.version
      levels = updated.levels.map((level) => ({ ...level, enabled: level.enabled !== false }))
      loadedFromDefault = false
      notify('success', '四级阈值已保存（THRESHOLD_UPDATE 已写入审计）')
    } catch (err) {
      saveError = err
      if (isApiError(err) && err.code === 'VERSION_CONFLICT') {
        notify('error', '阈值已被其他用户修改，请刷新后重试', err.requestId)
      }
    } finally {
      saving = false
    }
  }
</script>

<PageHeader
  title={point ? `四级阈值 · ${point.pointCode}` : '四级阈值'}
  subtitle="四级阈值配置，服务端二次校验。"
  eyebrow="主数据"
>
  <button type="button" class="btn btn-sm" onclick={() => navigate('/points')}>返回测点</button>
  {#if can('threshold:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={save} disabled={saving || loading} data-testid="threshold-save">
      {#if saving}<span class="spinner" aria-hidden="true"></span>{/if}
      {saving ? '保存中…' : '保存四级阈值'}
    </button>
  {/if}
</PageHeader>

{#if !point && !loading && !error}
  <div class="card"><EmptyState title="请选择测点" description="从上方选择测点后配置四级阈值" /></div>
{:else if loading}
  <LoadingState label="正在加载测点与阈值…" rows={5} />
{:else if error}
  <div class="card"><ErrorState error={error} title="阈值加载失败" onretry={load} /></div>
{:else if point}
  {#if saveError}
    <div class="error-banner" role="alert" style="margin-bottom:14px" data-testid="threshold-error">
      <span aria-hidden="true">!</span>
      <div>
        {isApiError(saveError) ? saveError.message : '保存失败'}
        {#if isApiError(saveError) && saveError.field}
          <div style="margin-top:4px">冲突字段：{saveError.field}</div>
        {/if}
        {#if isApiError(saveError) && saveError.requestId}<span class="request-id">requestId: {saveError.requestId}</span>{/if}
      </div>
    </div>
  {/if}
  {#if clientError}
    <div class="error-banner" role="alert" style="margin-bottom:14px" data-testid="threshold-client-error">
      <span aria-hidden="true">!</span>
      <div>
        <strong>本地校验未通过</strong>
        <div style="margin-top:4px">{clientError.message}</div>
        <span class="request-id">field: {clientError.field}</span>
      </div>
    </div>
  {/if}

  <div class="detail-grid">
    <div class="detail-main">
      <section class="card">
        <header class="card-header">
          <div class="card-title">阈值配置</div>
          <div style="display:flex;align-items:center;gap:8px">
            {#if loadedFromDefault}<span class="badge badge-amber">默认值待保存</span>{/if}
            <span class="badge badge-gray">version {version}</span>
          </div>
        </header>
        <div class="card-pad">
          {#if loadedFromDefault}
            <div class="warn-banner" style="margin-bottom:14px">
              该测点尚未配置阈值，已载入默认四级值。确认后保存，首次保存将写入 THRESHOLD_UPDATE 审计。
            </div>
          {/if}
          <ThresholdEditor
            {levels}
            onchange={updateLevels}
            errorField={clientError?.field || (isApiError(saveError) ? saveError.field : '')}
            readonly={!can('threshold:write')}
          />
          <div style="display:flex;justify-content:space-between;align-items:center;margin-top:16px;gap:10px;flex-wrap:wrap">
            <button type="button" class="btn btn-sm btn-ghost" onclick={applyDefaults} disabled={!can('threshold:write')}>载入默认值</button>
            {#if !can('threshold:write')}
              <span class="cell-muted">当前角色只读；按钮已按 threshold:write 权限隐藏。</span>
            {/if}
          </div>
        </div>
      </section>

      <TrendChart
        title="阈值线预览"
        subtitle="四级阈值随测点配置；无时序数据时图表显示空态"
        series={[]}
        thresholds={levels}
        emptyTitle="暂无时序数据"
        emptyHint="接入测点时序后，本图自动叠加四级阈值线；当前仅展示阈值配置摘要。"
      />

      <section class="card">
        <header class="card-header"><div class="card-title">阈值摘要</div></header>
        <div class="card-pad">
          <div class="threshold-chips">
            {#each levels as level (level.level)}
              <span class="threshold-chip">
                {thresholdLevelLabels[level.level]} <strong>{level.value}</strong>
                {#if level.direction === 'BOTH'}<span>~ {level.valueHigh}</span>{/if}
                <span class="cell-muted">{level.durationPoints} 点</span>
              </span>
            {/each}
          </div>
        </div>
      </section>
    </div>

    <div class="detail-side">
      <section class="card">
        <header class="card-header"><div class="card-title">测点信息</div></header>
        <div class="card-pad">
          <div class="health-row"><span class="health-label">测点编码</span><span class="cell-mono">{point.pointCode}</span></div>
          <div class="health-row"><span class="health-label">名称</span><span>{point.name}</span></div>
          <div class="health-row"><span class="health-label">设备</span><span class="cell-mono">{point.equipmentCode || point.equipmentId}</span></div>
          <div class="health-row"><span class="health-label">传感器</span><span class="cell-mono">{point.sensorSn || point.sensorId}</span></div>
          <div class="health-row"><span class="health-label">参数</span><span>{point.paramCode}</span></div>
          <div class="health-row"><span class="health-label">采样频率</span><span>{point.speedHz ?? '—'}{#if point.speedHz} Hz{/if}</span></div>
          <div class="health-row"><span class="health-label">诊断资格</span>
            <span class="badge {point.diagnosisEligible ? 'badge-green' : 'badge-gray'}">{point.diagnosisEligible ? '可诊断' : '仅趋势'}</span>
          </div>
          <div class="health-row"><span class="health-label">更新时间</span><span class="cell-muted">{formatDateTime(point.updatedAt)}</span></div>
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">校验规则</div></header>
        <div class="card-pad">
          <div class="timeline-note">
            <span aria-hidden="true">ⓘ</span>
            <span>
              HIGH：预警 &lt; 报警 &lt; 严重 &lt; 停机；LOW 方向相反；BOTH 低侧沿用 LOW、高侧沿用 HIGH，且每级 value &lt; valueHigh。
              持续点数 1–60，更新携带 version，冲突返回 409 VERSION_CONFLICT。
            </span>
          </div>
          {#if thresholdSet?.updatedAt}
            <div class="health-row" style="margin-top:10px"><span class="health-label">上次保存</span><span class="cell-muted">{formatDateTime(thresholdSet.updatedAt)}</span></div>
          {/if}
        </div>
      </section>
    </div>
  </div>
{:else}
  <div class="card"><ErrorState error={new Error('测点不存在')} title="测点不存在" /></div>
{/if}
