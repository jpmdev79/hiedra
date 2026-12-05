<script lang="ts">
  import { dialog, answer } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n.svelte'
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
  // Previews may come from the backend; keep only the latest answer.
  let commands = $state<string[]>([])
  let previewError = $state(false)
  let seq = 0
  $effect(() => {
    const req = dialog.req
    if (!req) return
    const out = req.preview ? req.preview(dialog.value.trim(), dialog.checked, dialog.choice, dialog.extra.trim()) : (req.commands ?? [])
    const id = ++seq
    if (out instanceof Promise) {
      out
        .then((c) => id === seq && ((commands = c), (previewError = false)))
        .catch((e) => id === seq && ((commands = [String(e).replace(/^Error: /, '')]), (previewError = true)))
    } else {
      commands = out
      previewError = false
    }
  })
  const canConfirm = $derived(
    (!dialog.req?.input || dialog.req.input.optional || dialog.value.trim() !== '') && !previewError,
  )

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
          {#if dialog.req.extra && dialog.checked}
            <label class="field">
              <span class="label">{dialog.req.extra.label}</span>
              <input bind:value={dialog.extra} placeholder={dialog.req.extra.placeholder} />
            </label>
          {/if}
        {/if}
        {#if dialog.req.choice}
          <fieldset>
            <legend class="label">{dialog.req.choice.label}</legend>
            {#each dialog.req.choice.options as o}
              <label class="radio">
                <input type="radio" name="choice" value={o.value} bind:group={dialog.choice} />
                <span>
                  <b>{o.label}</b>
                  {#if o.hint}<span class="hint">{o.hint}</span>{/if}
                </span>
              </label>
            {/each}
          </fieldset>
        {/if}
        <div class="label">{t('Will run:')}</div>
        <pre class:error={previewError}>{commands.join('\n')}</pre>
        <div class="buttons">
          <button type="button" class="cancel" onclick={() => answer(false)}>{t('Cancel')}</button>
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
    box-shadow: 0 12px 40px var(--shadow);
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
  fieldset {
    border: none;
    margin: 0 0 12px;
    padding: 0;
  }
  .radio {
    display: flex;
    gap: 8px;
    align-items: flex-start;
    padding: 5px 8px;
    border-radius: 4px;
    cursor: pointer;
    font-size: 12.5px;
  }
  .radio:hover {
    background: var(--bg-hover);
  }
  .radio input {
    margin-top: 2px;
  }
  .radio .hint {
    display: block;
    color: var(--fg-dim);
    font-size: 11.5px;
    margin-top: 1px;
  }
  pre.error {
    color: var(--del-fg);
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
    color: var(--on-accent);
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
