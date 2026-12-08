<script lang="ts">
  import { currentLocation, navigate } from '../router'
</script>

<div class="state-block" style="min-height:60vh" data-testid="not-found-page">
  <div class="state-icon" aria-hidden="true">404</div>
  <h1 class="state-title" style="font-size: var(--font-size-lg)">页面不存在</h1>
  <p class="state-desc">路由 <span class="cell-mono">{currentLocation()}</span> 不存在或已调整。</p>
  <div class="state-actions">
    <button type="button" class="btn btn-sm" onclick={() => navigate('/dashboard')}>返回总览</button>
  </div>
</div>
