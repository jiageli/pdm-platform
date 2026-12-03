<script lang="ts">
  import { dismiss, notifications } from '../stores/notifications'
</script>

<aside class="toast-host" aria-live="polite" aria-label="通知">
  {#each $notifications as item (item.id)}
    <div class="toast toast-{item.kind}" role={item.kind === 'error' ? 'alert' : 'status'} data-testid="toast">
      <div class="toast-text">
        <span>{item.message}</span>
        {#if item.requestId}<span class="toast-trace">requestId: {item.requestId}</span>{/if}
      </div>
      <button type="button" class="icon-btn" aria-label="关闭通知" onclick={() => dismiss(item.id)}>×</button>
    </div>
  {/each}
</aside>
