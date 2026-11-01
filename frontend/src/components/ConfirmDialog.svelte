<script lang="ts">
  import { dialog, answer } from '../lib/confirm.svelte'
  import Icon from './Icon.svelte'

  let confirmBtn = $state<HTMLButtonElement>()
  let inputEl = $state<HTMLInputElement>()

  $effect(() => {
    if (!dialog.req) return
    if (inputEl) {
      inputEl.focus()
      inputEl.select()
    } else confirmBtn?.focus()
  })

  const danger = $derived(dialog.req?.danger ?? true)
  const commands = $derived(
    dialog.req?.preview ? dialog.req.preview(dialog.value.trim(), dialog.checked) : (dialog.req?.commands ?? []),
  )
  const canConfirm = $derived(!dialog.req?.input || dialog.value.trim() !== '')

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
      <h2 id="confirm-title" class:danger>
        {#if danger}<Icon name="alert" size={16} />{/if}{dialog.req.title}
      </h2>
      <p>{dialog.req.message}</p>
      <form onsubmit={(e) => (e.preventDefault(), canConfirm && answer(true))}>
        {#if dialog.req.input}
          <label class="field">
            <span class="label">{dialog.req.input.label}</span>
            <input bind:this={inputEl} bind:value={dialog.value} placeholder={dialog.req.input.placeholder} />
          </label>
        {/if}
        {#if dialog.req.checkbox}
          <label class="check">
            <input type="checkbox" bind:checked={dialog.checked} />
            {dialog.req.checkbox.label}
          </label>
        {/if}
        <div class="label">Se ejecutará:</div>
        <pre>{commands.join('\n')}</pre>
        <div class="buttons">
          <button type="button" class="cancel" onclick={() => answer(false)}>Cancelar</button>
          <button type="submit" class:danger class="confirm" bind:this={confirmBtn} disabled={!canConfirm}>
            {dialog.req.action}
          </button>
        </div>
      </form>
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
  }
  h2.danger {
    color: var(--del-fg);
  }
  .field {
    display: block;
    margin-bottom: 12px;
  }
  .field input {
    display: block;
    width: 100%;
    margin-top: 4px;
    padding: 6px 8px;
    background: var(--bg);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--fg);
    font: 13px var(--mono);
    user-select: text;
  }
  .field input:focus {
    outline: none;
    border-color: var(--accent);
  }
  .check {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-bottom: 12px;
    font-size: 12.5px;
    cursor: pointer;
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
  .confirm {
    background: var(--accent);
    border-color: var(--accent);
    color: #0b1220;
    font-weight: 600;
  }
  .confirm.danger {
    background: var(--del);
    border-color: var(--del);
    color: #fff;
  }
  .confirm:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
