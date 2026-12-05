<script lang="ts">
  import { toasts, dismiss } from '../lib/notify.svelte'
  import Icon from './Icon.svelte'
  import { t } from '../lib/i18n.svelte'
</script>

<div class="toasts">
  {#each toasts.list as toast (toast.id)}
    <div class="toast {toast.kind}" role={toast.kind === 'error' ? 'alert' : 'status'}>
      <Icon name={toast.kind === 'error' ? 'alert' : 'check'} size={14} />
      <span class="text">{toast.text}</span>
      <button onclick={() => dismiss(toast.id)} title={t('Close')}><Icon name="x" /></button>
    </div>
  {/each}
</div>

<style>
  .toasts {
    position: fixed;
    top: 50px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 80;
    display: flex;
    flex-direction: column;
    gap: 6px;
    width: min(640px, calc(100vw - 32px));
    pointer-events: none;
  }
  .toast {
    pointer-events: auto;
    display: flex;
    gap: 10px;
    align-items: flex-start;
    padding: 10px 12px;
    border-radius: 6px;
    background: var(--bg-raised);
    border: 1px solid var(--border);
    box-shadow: 0 8px 24px var(--shadow);
    font-size: 12.5px;
  }
  .toast.error {
    border-color: var(--del);
    color: var(--del-fg);
  }
  .toast.info {
    border-color: var(--add);
    color: var(--add-fg);
  }
  .text {
    flex: 1;
    white-space: pre-wrap;
    user-select: text;
    color: var(--fg);
  }
  button {
    background: none;
    border: none;
    color: var(--fg-dim);
    cursor: pointer;
    display: flex;
  }
</style>
