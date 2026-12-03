<script lang="ts">
  import type { Threshold, ThresholdDirection, ThresholdOp } from '../api/types'
  import { thresholdDirectionLabels, thresholdLevelLabels, thresholdOpLabels } from '../utils/format'
  import { normalizeThresholdInput } from '../utils/thresholds'

  let {
    levels,
    onchange,
    errorField = '',
    readonly = false
  }: {
    levels: Threshold[]
    onchange: (levels: Threshold[]) => void
    errorField?: string
    readonly?: boolean
  } = $props()

  const directions: ThresholdDirection[] = ['HIGH', 'LOW', 'BOTH']
  const ops: ThresholdOp[] = ['GT', 'GE', 'LT', 'LE', 'OUTSIDE', 'INSIDE']

  function update(index: number, key: keyof Threshold, raw: string | boolean): void {
    const next = levels.map((item, i) => {
      if (i !== index) return item
      if (key === 'enabled') return { ...item, enabled: Boolean(raw) }
      if (key === 'level' || key === 'direction' || key === 'op') {
        return { ...item, [key]: String(raw) }
      }
      if (key === 'durationPoints') {
        return { ...item, durationPoints: Number(raw) }
      }
      if (key === 'value' || key === 'valueHigh') {
        return { ...item, [key]: normalizeThresholdInput(String(raw)) }
      }
      return item
    })
    onchange(next)
  }

  function updateDirection(direction: ThresholdDirection): void {
    onchange(levels.map((item) => ({ ...item, direction })))
  }

  const activeDirection = $derived(levels[0]?.direction || 'HIGH')
</script>

<div class="threshold-grid" data-testid="threshold-editor">
  <div style="display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap">
    <div class="field" style="max-width:190px">
      <label for="threshold-direction">阈值方向</label>
      <select
        id="threshold-direction"
        class="select"
        value={activeDirection}
        disabled={readonly}
        onchange={(event) => updateDirection(event.currentTarget.value as ThresholdDirection)}
      >
        {#each directions as direction}
          <option value={direction}>{thresholdDirectionLabels[direction]}</option>
        {/each}
      </select>
    </div>
    <p class="field-hint" style="max-width:520px">
      HIGH：预警 &lt; 报警 &lt; 严重 &lt; 停机；LOW：预警 &gt; 报警 &gt; 严重 &gt; 停机；BOTH 同时校验上下限。
      持续点数 1–60，与 P0-B 告警引擎一致。
    </p>
  </div>

  {#each levels as item, index (item.level)}
    <div class="threshold-row level-{item.level.toLowerCase()}">
      <div>
        <div class="field-label" style="margin-bottom:5px">级别</div>
        <div class="threshold-level">{thresholdLevelLabels[item.level]}</div>
      </div>
      <div class="field">
        <label for={`op-${item.level}`}>比较符</label>
        <select
          id={`op-${item.level}`}
          class="select"
          value={item.op}
          disabled={readonly}
          onchange={(event) => update(index, 'op', event.currentTarget.value)}
        >
          {#each ops as op}
            <option value={op}>{thresholdOpLabels[op]}</option>
          {/each}
        </select>
      </div>
      <div class="field">
        <label for={`value-${item.level}`}>阈值</label>
        <input
          id={`value-${item.level}`}
          class="input"
          type="number"
          step="any"
          value={item.value}
          disabled={readonly}
          class:input-error={errorField === `levels[${item.level}].value`}
          oninput={(event) => update(index, 'value', event.currentTarget.value)}
        />
      </div>
      <div class="field">
        <label for={`high-${item.level}`}>{activeDirection === 'BOTH' ? '高侧值' : '高侧值（BOTH 用）'}</label>
        <input
          id={`high-${item.level}`}
          class="input"
          type="number"
          step="any"
          value={item.valueHigh ?? ''}
          disabled={readonly || activeDirection !== 'BOTH'}
          class:input-error={errorField === `levels[${item.level}].valueHigh`}
          oninput={(event) => update(index, 'valueHigh', event.currentTarget.value)}
        />
      </div>
      <div class="field">
        <label for={`duration-${item.level}`}>持续点数</label>
        <input
          id={`duration-${item.level}`}
          class="input"
          type="number"
          min="1"
          max="60"
          value={item.durationPoints}
          disabled={readonly}
          class:input-error={errorField === `levels[${item.level}].durationPoints`}
          oninput={(event) => update(index, 'durationPoints', event.currentTarget.value)}
        />
      </div>
      <label class="checkbox-row" style="padding-bottom:8px">
        <input
          type="checkbox"
          checked={item.enabled !== false}
          disabled={readonly}
          onchange={(event) => update(index, 'enabled', event.currentTarget.checked)}
        />
        启用
      </label>
    </div>
  {/each}
</div>
