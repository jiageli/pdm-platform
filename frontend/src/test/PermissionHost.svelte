<script lang="ts">
  import PermissionGate from '../components/PermissionGate.svelte'

  let { permission }: { permission: string } = $props()
</script>

<PermissionGate {permission}>
  <button type="button" data-testid="allowed-action">新增设备</button>
</PermissionGate>
