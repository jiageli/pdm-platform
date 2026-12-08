<script lang="ts">
  import type { ImportReport } from '../api/types'
  import { formatDateTime } from '../utils/format'

  let { report }: { report: ImportReport } = $props()

  const statusLabel = $derived(
    report.status === 'VALIDATED' ? '已校验' : report.status === 'COMMITTED' ? '已提交' : '失败'
  )
  const statusClass = $derived(
    report.status === 'VALIDATED' ? 'badge-blue' : report.status === 'COMMITTED' ? 'badge-green' : 'badge-red'
  )
</script>

<section class="card" data-testid="import-report">
  <header class="card-header">
    <div>
      <div class="card-title">逐行校验报告</div>
      <div class="card-subtle" style="margin-top:3px">
        批次 <span class="cell-mono">{report.batchNo}</span> · {report.fileName} · {formatDateTime(report.createdAt)}
      </div>
    </div>
    <span class="badge {statusClass}">{statusLabel}</span>
  </header>
  <div class="card-pad">
    <div class="report-summary">
      <div class="report-metric">
        <div class="report-metric-label">数据行</div>
        <div class="report-metric-value">{report.totalRows}</div>
      </div>
      <div class="report-metric">
        <div class="report-metric-label">通过</div>
        <div class="report-metric-value" style="color:var(--green)">{report.validRows}</div>
      </div>
      <div class="report-metric">
        <div class="report-metric-label">错误</div>
        <div class="report-metric-value" style="color:{report.invalidRows ? 'var(--red)' : 'var(--ink)'}">
          {report.invalidRows}
        </div>
      </div>
      <div class="report-metric">
        <div class="report-metric-label">批次状态</div>
        <div class="report-metric-value" style="font-size: var(--font-size-sm);padding-top:5px">{statusLabel}</div>
      </div>
    </div>

    {#if report.rows.length}
      <div class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>行号</th>
              <th>工作表</th>
              <th>字段</th>
              <th>值</th>
              <th>校验码</th>
              <th>说明</th>
            </tr>
          </thead>
          <tbody>
            {#each report.rows as row, index (row.rowNo + '-' + row.field + '-' + index)}
              <tr>
                <td class="cell-mono">{row.rowNo}</td>
                <td>{row.sheet || '—'}</td>
                <td class="cell-strong">{row.field}</td>
                <td class="cell-mono">{row.value ?? '—'}</td>
                <td><details><summary class="cell-muted">查看</summary><span class="cell-mono">{row.errorCode}</span></details></td>
                <td>{row.message}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {:else}
      <div class="info-banner">全部行通过校验，可进入提交阶段。提交为单事务，同一批次重复提交不重复入库。</div>
    {/if}
  </div>
</section>
