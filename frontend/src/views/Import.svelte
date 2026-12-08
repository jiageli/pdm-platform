<script lang="ts">
  import { isApiError } from '../api/client'
  import {
    commitImport,
    downloadImportTemplate,
    getImportBatch,
    validateImport
  } from '../api/equipments'
  import type { ImportCommitResult, ImportReport } from '../api/types'
  import LoadingState from '../components/LoadingState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import ImportReportView from '../components/ImportReportView.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import { navigate } from '../router'
  import { notify } from '../stores/notifications'
  import { downloadBlob, formatDateTime } from '../utils/format'
  import { importStatusLabel } from '../utils/labels'
  import EmptyState from '../components/EmptyState.svelte'

  let file = $state<File | null>(null)
  let dragging = $state(false)
  let validating = $state(false)
  let committing = $state(false)
  let error = $state<unknown>(null)
  let report = $state<ImportReport | null>(null)
  let result = $state<ImportCommitResult | null>(null)
  let batchLookup = $state('')
  let batchLoading = $state(false)

  const MAX_SIZE = 50 * 1024 * 1024

  function pickFile(next: File | null): void {
    error = null
    result = null
    report = null
    if (!next) {
      file = null
      return
    }
    if (!next.name.toLowerCase().endsWith('.zip')) {
      error = new Error('仅支持 zip 模板（内含 equipments.xlsx 与可选 images/）')
      file = null
      return
    }
    if (next.size > MAX_SIZE) {
      error = new Error('zip 大小超过 50MB 限制')
      file = null
      return
    }
    file = next
  }

  function onFileChange(event: Event): void {
    const input = event.currentTarget as HTMLInputElement
    pickFile(input.files?.[0] || null)
  }

  function onDrop(event: DragEvent): void {
    event.preventDefault()
    dragging = false
    pickFile(event.dataTransfer?.files?.[0] || null)
  }

  async function validate(): Promise<void> {
    if (!file) {
      error = new Error('请先选择 zip 模板文件')
      return
    }
    validating = true
    error = null
    result = null
    report = null
    try {
      report = await validateImport(file)
      notify(
        report.invalidRows === 0 ? 'success' : 'warning',
        report.invalidRows === 0
          ? `校验通过：${report.validRows} 行可提交`
          : `校验完成：${report.invalidRows} 行存在错误，逐行报告已生成`
      )
    } catch (err) {
      error = err
    } finally {
      validating = false
    }
  }

  async function commit(): Promise<void> {
    if (!report) return
    committing = true
    error = null
    try {
      result = await commitImport(report.batchNo)
      report = { ...report, status: 'COMMITTED' }
      notify(
        result.idempotent ? 'info' : 'success',
        result.idempotent
          ? `批次 ${result.batchNo} 已提交过，本次不重复入库`
          : `批次 ${result.batchNo} 已提交：新增 ${result.inserted} 条，跳过 ${result.skipped} 条`
      )
    } catch (err) {
      error = err
    } finally {
      committing = false
    }
  }

  async function downloadTemplate(): Promise<void> {
    try {
      const blob = await downloadImportTemplate()
      downloadBlob(blob, 'equipments-template.zip')
      notify('success', '导入模板已下载')
    } catch (err) {
      error = err
    }
  }

  async function lookupBatch(): Promise<void> {
    const batchNo = batchLookup.trim()
    if (!batchNo) {
      error = new Error('请输入批次号')
      return
    }
    batchLoading = true
    error = null
    result = null
    try {
      report = await getImportBatch(batchNo)
      notify('info', `已加载批次 ${batchNo} 的报告`)
    } catch (err) {
      error = err
      report = null
    } finally {
      batchLoading = false
    }
  }

  function retryImport(): void {
    if (report && report.invalidRows === 0 && report.status !== 'COMMITTED') {
      void commit()
      return
    }
    if (file) {
      void validate()
      return
    }
    if (batchLookup.trim()) {
      void lookupBatch()
      return
    }
    void downloadTemplate()
  }

  function detailText(err: unknown): string {
    if (!isApiError(err) || !err.details) return ''
    const details = err.details
    const parts: string[] = []
    if (details.sheet) parts.push(`工作表 ${String(details.sheet)}`)
    if (details.rowNo) parts.push(`第 ${String(details.rowNo)} 行`)
    if (details.field) parts.push(`字段 ${String(details.field)}`)
    if (details.reason) parts.push(String(details.reason))
    return parts.join(' · ')
  }
</script>

<PageHeader
  title="设备批量导入"
  subtitle="两阶段批量导入与逐行校验。"
  eyebrow="治理"
>
  <button type="button" class="btn btn-sm" onclick={() => navigate('/equipments')}>返回台账</button>
  <button type="button" class="btn btn-sm" onclick={downloadTemplate}>下载模板 zip</button>
</PageHeader>

<div class="section-stack">
  {#if error}
    <div class="card" data-testid="import-error">
      <ErrorState error={error} title="导入操作失败" onretry={retryImport} />
      {#if detailText(error)}
        <div class="card-pad" style="padding-top:0">
          <div class="field-hint">定位：{detailText(error)}</div>
          {#if isApiError(error) && error.code === 'IMPORT_HEADER_MISSING'}
            <div class="info-banner" style="margin-top:8px">
              模板缺少必需表头。请下载最新模板，确保 equipments.xlsx 首行包含「设备编号、设备名称、设备类型、所属组织」。
            </div>
          {/if}
        </div>
      {/if}
    </div>
  {/if}

  <div class="two-col">
    <section class="card">
      <header class="card-header">
        <div class="card-title">① 上传并校验</div>
        <span class="card-subtle">zip ≤ 50MB · ≤ 10000 行</span>
      </header>
      <div class="card-pad">
        <label
          class="upload-zone"
          style={dragging ? 'border-color:var(--accent);background:#f2fbfa' : ''}
          ondragover={(event) => {
            event.preventDefault()
            dragging = true
          }}
          ondragleave={() => (dragging = false)}
          ondrop={onDrop}
        >
          <input type="file" accept=".zip,application/zip" onchange={onFileChange} data-testid="import-file" />
          <div class="upload-icon" aria-hidden="true">⇪</div>
          <div class="upload-title">{file ? file.name : '点击选择或拖拽 zip 模板'}</div>
          <div class="upload-hint">
            {file
              ? `${(file.size / 1024).toFixed(1)} KB · 校验阶段不写业务表`
              : '固定 equipments.xlsx；可选 images/ 目录（jpg/png，按设备编号命名）'}
          </div>
        </label>

        <div style="display:flex;align-items:center;gap:8px;margin-top:14px">
          <button type="button" class="btn btn-primary" onclick={validate} disabled={!file || validating} data-testid="import-validate">
            {#if validating}<span class="spinner" aria-hidden="true"></span>{/if}
            {validating ? '校验中…' : '开始校验'}
          </button>
          {#if file}
            <button type="button" class="btn btn-ghost btn-sm" onclick={() => pickFile(null)} disabled={validating}>移除</button>
          {/if}
        </div>

        <div class="info-banner" style="margin-top:14px">
          提交前必须保证<strong>错误行数为 0</strong>。校验覆盖编号唯一、组织范围、引用与采样频率。
        </div>
      </div>
    </section>

    <section class="card">
      <header class="card-header">
        <div class="card-title">② 提交已校验批次</div>
        <span class="card-subtle">同一批次重复提交不重复入库</span>
      </header>
      <div class="card-pad">
        {#if !file && !report && !result}
  <div class="card"><EmptyState title="尚未选择文件" description="上传包含 equipments.xlsx 的 zip 模板开始导入" /></div>
{/if}
{#if validating}
  <LoadingState label="正在校验导入文件…" rows={3} />
{/if}
{#if report}
          <div class="health-row"><span class="health-label">批次号</span><span class="cell-mono">{report.batchNo}</span></div>
          <div class="health-row"><span class="health-label">校验结果</span>
            <span class="badge {report.invalidRows === 0 ? 'badge-green' : 'badge-red'}">
              {report.validRows} 通过 / {report.invalidRows} 错误
            </span>
          </div>
          <div class="health-row"><span class="health-label">批次状态</span><span class="badge badge-blue">{importStatusLabel(report.status)}</span></div>
          <div class="health-row"><span class="health-label">校验时间</span><span class="cell-muted">{formatDateTime(report.createdAt)}</span></div>
          <button
            type="button"
            class="btn btn-primary"
            style="margin-top:12px;width:100%"
            onclick={commit}
            disabled={committing || report.invalidRows > 0 || report.status === 'FAILED'}
            data-testid="import-commit"
          >
            {#if committing}<span class="spinner" aria-hidden="true"></span>{/if}
            {committing ? '提交中…' : report.status === 'COMMITTED' ? '再次提交（验证幂等）' : '提交入库'}
          </button>
          {#if report.invalidRows > 0}
            <p class="field-hint" style="margin-top:8px;color:var(--red)">存在错误行，提交被阻止；请修正后重新上传。</p>
          {/if}
        {:else}
          <div class="state-block" style="padding:26px 10px">
            <div class="state-icon" aria-hidden="true">②</div>
            <div class="state-title">等待校验批次</div>
            <p class="state-desc">先完成左侧校验，批次号会显示在这里。</p>
          </div>
        {/if}

        {#if result}
          <div class="info-banner" style="margin-top:12px" data-testid="import-result">
            <strong>{result.idempotent ? '幂等提交' : '提交成功'}</strong><br />
            批次号：<span class="cell-mono">{result.batchNo}</span><br />
            新增 {result.inserted} 条 · 跳过 {result.skipped} 条 · 重复提交：{result.idempotent ? '是' : '否'}
            {#if result.committedAt}<br />提交时间：{formatDateTime(result.committedAt)}{/if}
          </div>
        {/if}
      </div>
    </section>
  </div>

  {#if report}
    <ImportReportView {report} />
  {:else if validating}
    <section class="card"><LoadingState label="正在解析 zip 并逐行校验…" rows={6} /></section>
  {:else}
    <section class="card">
      <header class="card-header"><div class="card-title">批次查询</div></header>
      <div class="card-pad">
        <form
          class="filter-bar"
          style="border:none;background:transparent;padding:0"
          onsubmit={(event) => {
            event.preventDefault()
            void lookupBatch()
          }}
        >
          <div class="field" style="min-width:280px">
            <label for="batch-no">批次号</label>
            <input id="batch-no" class="input" bind:value={batchLookup} placeholder="输入已校验批次号" />
          </div>
          <button type="submit" class="btn btn-sm" disabled={batchLoading}>{batchLoading ? '查询中…' : '查询'}</button>
        </form>
        <p class="field-hint" style="margin-top:8px">报告与状态落库，Redis 缓存 24 小时；历史批次可通过批次号重新拉取。</p>
      </div>
    </section>
  {/if}
</div>