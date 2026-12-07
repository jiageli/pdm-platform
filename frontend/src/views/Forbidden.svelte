<script lang="ts">
  import { navigate } from '../router'

  let { permission = '' }: { permission?: string } = $props()
</script>

<div class="state-block" style="min-height:60vh" data-testid="forbidden-page">
  <div class="state-icon" style="color:var(--amber);background:var(--amber-soft)" aria-hidden="true">403</div>
  <h1 class="state-title" style="font-size: var(--font-size-lg)">无权限访问</h1>
  <p class="state-desc">
    当前角色没有{permission ? `「${permission}」` : '该页面'}权限。按钮与菜单已按权限隐藏；如需访问请联系管理员调整角色。
  </p>
  <div class="state-actions">
    <button type="button" class="btn btn-sm" onclick={() => navigate('/dashboard')}>返回总览</button>
  </div>
</div>
