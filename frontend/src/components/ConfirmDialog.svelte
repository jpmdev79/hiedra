<script lang="ts">
  import { dialog, answer } from '../lib/confirm.svelte'
  import Icon from './Icon.svelte'

  let confirmBtn = $state<HTMLButtonElement>()

  $effect(() => {
    if (dialog.req) confirmBtn?.focus()
  })

  function onkeydown(e: KeyboardEvent) {
    if (dialog.req && e.key === 'Escape') answer(false)
  }
</script>

<svelte:window {onkeydown} />

{#if dialog.req}
  <div class="backdrop" onclick={() => answer(false)} role="presentation">
    <div
      class="dialog"
      role="alertdialog"
      aria-modal="true"
      aria-labelledby="confirm-title"
      tabindex="-1"
      onclick={(e) => e.stopPropagation()}
      onkeydown={() => {}}
    >
      <h2 id="confirm-title"><Icon name="alert" size={16} />{dialog.req.title}</h2>
      <p>{dialog.req.message}</p>
      <div class="label">Se ejecutará:</div>
      <pre>{dialog.req.commands.join('\n')}</pre>
      <div class="buttons">
        <button class="cancel" onclick={() => answer(false)}>Cancelar</button>
        <button class="danger" bind:this={confirmBtn} onclick={() => answer(true)}>{dialog.req.action}</button>
      </div>
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background: rgb(0 0 0 / 0.5);
    display: grid;
    place-items: center;
    z-index: 100;
  }
  .dialog {
    width: min(640px, calc(100vw - 32px));
    background: var(--bg-raised);
    border: 1px solid var(--border);
    border-radius: 8px;
    padding: 18px 20px;
    box-shadow: 0 12px 40px rgb(0 0 0 / 0.5);
    outline: none;
  }
  h2 {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0 0 8px;
    font-size: 15px;
    color: var(--del-fg);
  }
  p {
    margin: 0 0 14px;
    color: var(--fg);
  }
  .label {
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--fg-dim);
    margin-bottom: 4px;
  }
  pre {
    margin: 0 0 16px;
    padding: 10px 12px;
    background: var(--bg);
    border: 1px solid var(--border);
    border-radius: 4px;
    font-family: var(--mono);
    font-size: 12px;
    white-space: pre-wrap;
    word-break: break-all;
    max-height: 260px;
    overflow: auto;
    user-select: text;
  }
  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
  button {
    padding: 6px 14px;
    border-radius: 4px;
    font-size: 13px;
    cursor: pointer;
    border: 1px solid var(--border);
  }
  .cancel {
    background: none;
    color: var(--fg);
  }
  .danger {
    background: var(--del);
    border-color: var(--del);
    color: #fff;
    font-weight: 600;
  }
</style>
