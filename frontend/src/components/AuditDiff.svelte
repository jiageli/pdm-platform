<script lang="ts">
  import { auditFieldLabel, changedKeys, jsonLines, lineMatchesKey } from '../utils/diff'

  let {
    before,
    after,
    beforeLabel = '变更前',
    afterLabel = '变更后'
  }: {
    before?: Record<string, unknown> | null
    after?: Record<string, unknown> | null
    beforeLabel?: string
    afterLabel?: string
  } = $props()

  const keys = $derived(changedKeys(before, after))
  const beforeLines = $derived(jsonLines(before))
  const afterLines = $derived(jsonLines(after))
</script>

<div data-testid="audit-diff">
  {#if keys.length}
    <p class="field-hint" style="margin-bottom:8px">变更字段：{keys.map(auditFieldLabel).join('、')}</p>
  {/if}
  <div class="diff-grid">
    <div class="diff-panel">
      <div class="diff-head">{beforeLabel}</div>
      <pre class="diff-body" data-testid="diff-before">{#each beforeLines as line}
<span class="diff-line" class:diff-del={lineMatchesKey(line, keys)}>{line}</span>{/each}</pre>
    </div>
    <div class="diff-panel">
      <div class="diff-head">{afterLabel}</div>
      <pre class="diff-body" data-testid="diff-after">{#each afterLines as line}
<span class="diff-line" class:diff-add={lineMatchesKey(line, keys)}>{line}</span>{/each}</pre>
    </div>
  </div>
</div>
