<script lang="ts">
  import * as api from '../lib/api'
  import type { ConfigChange, ConfigEntry } from '../lib/api'
  import { confirm } from '../lib/confirm.svelte'
  import { notify, run } from '../lib/notify.svelte'
  import Icon from './Icon.svelte'
  import { t, tn } from '../lib/i18n.svelte'

  let { onclose }: { onclose: () => void } = $props()

  type Scope = 'global' | 'local'
  const scopes: Scope[] = ['global', 'local']
  // English labels; translated with t() where shown.
  const scopeLabel: Record<string, string> = {
    system: 'System',
    global: 'Global',
    local: 'This repo',
    worktree: 'Worktree',
    command: 'Command',
  }

  let entries = $state<ConfigEntry[]>([])
  let loading = $state(true)

  // Pending edits: `${scope}\0${key}` → new value, or null to unset.
  let pending = $state<Record<string, string | null>>({})

  interface RemoteRow {
    orig: string | null // name when loaded; null for a new remote
    origUrl: string
    name: string
    url: string
    removed: boolean
  }
  let remotes = $state<RemoteRow[]>([])

  async function load() {
    loading = true
    try {
      entries = await api.config()
      pending = {}
      remotes = entries
        .filter((e) => e.scope === 'local' && /^remote\..+\.url$/.test(e.key))
        .map((e) => {
          const name = e.key.slice('remote.'.length, -'.url'.length)
          return { orig: name, origUrl: e.value, name, url: e.value, removed: false }
        })
    } catch (e) {
      notify('error', String(e))
    } finally {
      loading = false
    }
  }

  $effect(() => {
    load()
  })

  const k = (scope: string, key: string) => `${scope}\u0000${key}`

  // Stored value in a scope (last one wins for multi-valued keys).
  function stored(scope: string, key: string): string | undefined {
    return entries.findLast((e) => e.scope === scope && e.key === key)?.value
  }

  function shown(scope: Scope, key: string): string {
    const p = pending[k(scope, key)]
    return p === undefined ? (stored(scope, key) ?? '') : (p ?? '')
  }

  function edit(scope: Scope, key: string, value: string) {
    const before = stored(scope, key)
    const id = k(scope, key)
    if (value === (before ?? '')) delete pending[id]
    else pending[id] = value === '' && before !== undefined ? null : value
  }

  // Which scope's value git will actually use (local beats global).
  function effective(key: string): Scope | 'system' | null {
    for (const s of ['local', 'global'] as Scope[]) {
      const p = pending[k(s, key)]
      if (p === null) continue
      if (p !== undefined || stored(s, key) !== undefined) return s
    }
    return stored('system', key) !== undefined ? 'system' : null
  }

  // --- changes and saving -------------------------------------------------

  const changes = $derived.by((): ConfigChange[] => {
    const out: ConfigChange[] = []
    for (const [id, value] of Object.entries(pending)) {
      const [scope, key] = id.split('\u0000')
      out.push(value === null ? { op: 'unset', scope, key } : { op: 'set', scope, key, value })
    }
    for (const r of remotes) {
      if (r.orig === null) {
        if (!r.removed && r.name && r.url) out.push({ op: 'remote-add', name: r.name, url: r.url })
        continue
      }
      if (r.removed) {
        out.push({ op: 'remote-remove', name: r.orig })
        continue
      }
      if (r.name !== r.orig) out.push({ op: 'remote-rename', name: r.orig, newName: r.name })
      if (r.url !== r.origUrl) out.push({ op: 'remote-url', name: r.name, url: r.url })
    }
    return out
  })

  async function save() {
    const plan = changes
    let commands: string[]
    try {
      commands = await api.configPlan(plan)
    } catch (e) {
      return notify('error', String(e))
    }
    const ok = await confirm({
      title: t('Save configuration'),
      message: tn(
        plan.length,
        '{n} change will be applied. Global ones affect all your repositories; none connects to a server.',
        '{n} changes will be applied. Global ones affect all your repositories; none connects to a server.',
      ),
      action: t('Save'),
      danger: plan.some((c) => c.op === 'remote-remove'),
      commands,
    })
    if (!ok) return
    if (await run(() => api.applyConfig(plan))) {
      notify('info', t('Configuration saved.'))
      await load()
    } else {
      await load() // some commands may have run before the failure
    }
  }

  async function close() {
    if (changes.length) {
      const ok = await confirm({
        title: t('Discard changes'),
        message: tn(
          changes.length,
          'There is {n} unsaved change. Close without saving it?',
          'There are {n} unsaved changes. Close without saving them?',
        ),
        action: t('Discard'),
        commands: [],
      })
      if (!ok) return
    }
    onclose()
  }

  // --- field definitions --------------------------------------------------

  // Labels, help and hints are English and translated with t() where shown
  // (raw: the label is a literal value, not text).
  interface Preset {
    value: string
    label: string
    raw?: boolean
    hint?: string
  }
  interface Field {
    key: string
    label: string
    help: string
    placeholder?: string
    presets?: Preset[]
    validate?: (v: string) => string | null
  }

  const identity: Field[] = [
    {
      key: 'user.name',
      label: 'Name',
      help: 'Name shown as the author of your commits. It does not have to match your GitHub or GitLab username.',
      placeholder: 'Jane Doe',
    },
    {
      key: 'user.email',
      label: 'Email',
      help: 'Author email of your commits. Servers use it to link them to your account, so use one registered there (or the private "noreply" email they offer).',
      placeholder: 'jane@example.com',
      validate: (v) => (v === '' || /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v) ? null : t('This does not look like a valid email')),
    },
  ]

  const tools: Field[] = [
    {
      key: 'credential.helper',
      label: 'Credential helper',
      help: 'Program git asks for the username and password/token for HTTPS remotes. Hiedra cannot prompt for them, so without a helper HTTPS fetch/push will fail. Not needed for SSH.',
      presets: [
        {
          value: '/mnt/c/Program\\ Files/Git/mingw64/bin/git-credential-manager.exe',
          label: 'Windows Git Credential Manager',
          hint: 'Recommended in WSL if you have Git for Windows: uses the secure Windows store and opens the browser login.',
        },
        { value: 'cache --timeout=3600', label: 'In-memory cache (1 hour)', hint: 'Secure, but you will have to type the token again every hour.' },
        { value: 'store', label: 'File ~/.git-credentials', hint: 'Convenient, but stores the token in plain text on disk.' },
      ],
    },
    {
      key: 'core.editor',
      label: 'Editor',
      help: 'Editor git opens when it needs you to write text from the terminal (commit messages without -m, interactive rebase). Hiedra does not use it.',
      presets: [
        { value: 'code --wait', label: 'VS Code', raw: true, hint: '--wait makes git wait until you close the tab.' },
        { value: 'nano', label: 'nano', raw: true },
        { value: 'vim', label: 'vim', raw: true },
      ],
    },
    {
      key: 'core.autocrlf',
      label: 'Line endings',
      help: 'How git converts line breaks between Windows (CRLF) and Linux (LF). When working inside WSL the usual choice is "input" or "false".',
      presets: [
        { value: 'input', label: 'input', raw: true, hint: 'Converts CRLF→LF on commit and leaves files untouched on checkout. Recommended on WSL/Linux.' },
        { value: 'false', label: 'false', raw: true, hint: 'Converts nothing. Fine if the whole team uses LF or the repo has .gitattributes.' },
        { value: 'true', label: 'true', raw: true, hint: 'LF in the repo and CRLF in your files. Meant for editing on native Windows, not WSL.' },
      ],
    },
  ]

  // --- remotes -------------------------------------------------------------

  const urlKind = (u: string) =>
    /^https?:\/\//.test(u) ? 'HTTPS' : /^(ssh:\/\/|[\w.-]+@[\w.-]+:)/.test(u) ? 'SSH' : u.startsWith('/') || u.startsWith('file:') ? 'Local' : ''

  // git@host:owner/repo.git <-> https://host/owner/repo.git
  function convertUrl(u: string): string | null {
    let m = /^https?:\/\/([^/]+)\/(.+)$/.exec(u)
    if (m) return `git@${m[1]}:${m[2]}`
    m = /^[\w.-]+@([\w.-]+):(.+)$/.exec(u)
    if (m) return `https://${m[1]}/${m[2]}`
    return null
  }

  function addRemote() {
    remotes.push({ orig: null, origUrl: '', name: remotes.some((r) => r.name === 'origin') ? '' : 'origin', url: '', removed: false })
  }

  // --- advanced ------------------------------------------------------------

  let filter = $state('')
  let newRow = $state({ scope: 'local' as Scope, key: '', value: '' })

  const advanced = $derived(
    entries.filter((e) => !filter || `${e.key} ${e.value}`.toLowerCase().includes(filter.toLowerCase())),
  )

  function addEntry() {
    if (!newRow.key.trim()) return
    pending[k(newRow.scope, newRow.key.trim())] = newRow.value
    newRow = { scope: newRow.scope, key: '', value: '' }
  }

  // New keys only exist in `pending` until saved; list them too.
  const pendingNew = $derived(
    Object.entries(pending)
      .map(([id, v]) => ({ scope: id.split('\u0000')[0], key: id.split('\u0000')[1], value: v }))
      .filter((p) => p.value !== null && stored(p.scope, p.key) === undefined),
  )
</script>

{#snippet field(f: Field)}
  {@const eff = effective(f.key)}
  <div class="field">
    <div class="field-head">
      <span class="field-label">{t(f.label)}</span>
      <code class="key">{f.key}</code>
    </div>
    <p class="help">{t(f.help)}</p>
    <div class="scopes">
      {#each scopes as s}
        {@const value = shown(s, f.key)}
        {@const err = f.validate?.(value)}
        <label class="scope" class:effective={eff === s} class:changed={pending[k(s, f.key)] !== undefined}>
          <span class="scope-name">
            {s === 'global' ? t('Global · all your repos') : t('This repository · takes priority')}
            {#if eff === s}<span class="badge">{t('in use')}</span>{/if}
          </span>
          <input
            value={value}
            placeholder={s === 'local' && stored('global', f.key) ? t('(inherits: {value})', { value: stored('global', f.key) ?? '' }) : f.placeholder && t(f.placeholder)}
            oninput={(e) => edit(s, f.key, e.currentTarget.value)}
            spellcheck="false"
            class:invalid={!!err}
          />
          {#if err}<span class="err">{err}</span>{/if}
          {#if f.presets}
            <span class="presets">
              {#each f.presets as p}
                <button type="button" class:on={value === p.value} title={p.hint && t(p.hint)} onclick={() => edit(s, f.key, p.value)}>{p.raw ? p.label : t(p.label)}</button>
              {/each}
              {#if value}
                <button type="button" class="clear" title={t('Remove this value')} onclick={() => edit(s, f.key, '')}>{t('Remove')}</button>
              {/if}
            </span>
          {/if}
        </label>
      {/each}
    </div>
    {#if f.presets}
      <ul class="preset-help">
        {#each f.presets as p}
          {#if p.hint}<li><b>{p.raw ? p.label : t(p.label)}:</b> {t(p.hint)}</li>{/if}
        {/each}
      </ul>
    {/if}
  </div>
{/snippet}

<div class="settings" role="dialog" aria-label={t('Git configuration')}>
  <header>
    <Icon name="gear" size={16} />
    <h1>{t('Git configuration')}</h1>
    <span class="spacer"></span>
    <button onclick={close}>{t('Close')}</button>
  </header>

  {#if loading}
    <p class="msg">{t('Loading…')}</p>
  {:else}
    <div class="body">
      <p class="intro">
        {@html t(
          'Git stores configuration in two places: the <b>global</b> one (<code>~/.gitconfig</code>, for all your repositories) and <b>this repository</b>\'s (<code>.git/config</code>), which takes priority. Leave a field empty to not set it at that level. Nothing is applied until you press <b>Save</b>.',
        )}
      </p>

      <section>
        <h2>{t('Identity')}</h2>
        {#each identity as f}{@render field(f)}{/each}
      </section>

      <section>
        <h2>{t('Remotes of this repository')}</h2>
        <p class="help">
          {@html t(
            'Servers you sync with (fetch, pull, push). <b>HTTPS</b> uses a username and token (needs a credential helper); <b>SSH</b> uses your SSH key. Changing the URL here only edits <code>.git/config</code>: it does not connect to the server.',
          )}
        </p>
        <table class="remotes">
          <thead><tr><th>{t('Name')}</th><th>URL</th><th></th></tr></thead>
          <tbody>
            {#each remotes as r, i (i)}
              {@const conv = convertUrl(r.url)}
              <tr class:removed={r.removed} class:changed={r.orig === null || r.name !== r.orig || r.url !== r.origUrl}>
                <td><input bind:value={r.name} disabled={r.removed} spellcheck="false" placeholder="origin" /></td>
                <td>
                  <div class="url">
                    <input bind:value={r.url} disabled={r.removed} spellcheck="false" placeholder={t('git@github.com:user/repo.git')} />
                    {#if urlKind(r.url)}<span class="kind">{urlKind(r.url)}</span>{/if}
                    {#if conv && !r.removed}
                      <button type="button" title={conv} onclick={() => (r.url = conv)}>
                        {t('Use {kind}', { kind: urlKind(r.url) === 'HTTPS' ? 'SSH' : 'HTTPS' })}
                      </button>
                    {/if}
                  </div>
                </td>
                <td class="actions">
                  {#if r.removed}
                    <button type="button" onclick={() => (r.removed = false)}>{t('Undo')}</button>
                  {:else}
                    <button type="button" class="danger" title={t('Remove remote')} onclick={() => (r.orig === null ? remotes.splice(i, 1) : (r.removed = true))}>
                      <Icon name="trash" />
                    </button>
                  {/if}
                </td>
              </tr>
            {:else}
              <tr><td colspan="3" class="none">{t('This repository has no remotes.')}</td></tr>
            {/each}
          </tbody>
        </table>
        <button type="button" class="add" onclick={addRemote}>{t('+ Add remote')}</button>
      </section>

      <section>
        <h2>{t('Credentials and editor')}</h2>
        {#each tools as f}{@render field(f)}{/each}
      </section>

      <section>
        <h2>{t('Advanced: all keys')}</h2>
        <p class="help">
          {@html t(
            'Everything git has configured, in order of priority (lower rows win). System keys are read-only. Full reference: <code>git help config</code>.',
          )}
        </p>
        <input class="filter" bind:value={filter} placeholder={t('Filter keys…')} spellcheck="false" />
        <table class="all">
          <thead><tr><th>{t('Scope')}</th><th>{t('Key')}</th><th>{t('Value')}</th><th></th></tr></thead>
          <tbody>
            {#each advanced as e, i (i)}
              {@const editable = e.scope === 'global' || e.scope === 'local'}
              {@const p = editable ? pending[k(e.scope, e.key)] : undefined}
              <tr class:changed={p !== undefined} class:removed={p === null}>
                <td><span class="scope-tag {e.scope}" title={e.origin}>{scopeLabel[e.scope] ? t(scopeLabel[e.scope]) : e.scope}</span></td>
                <td><code>{e.key}</code></td>
                <td>
                  {#if editable}
                    <input
                      value={p ?? e.value}
                      disabled={p === null}
                      oninput={(ev) => edit(e.scope as Scope, e.key, ev.currentTarget.value)}
                      spellcheck="false"
                    />
                  {:else}
                    <span class="ro">{e.value}</span>
                  {/if}
                </td>
                <td class="actions">
                  {#if editable}
                    {#if p === null}
                      <button type="button" onclick={() => delete pending[k(e.scope, e.key)]}>{t('Undo')}</button>
                    {:else}
                      <button type="button" class="danger" title={t('Delete key ({command})', { command: 'git config --unset-all' })} onclick={() => (pending[k(e.scope, e.key)] = null)}><Icon name="trash" /></button>
                    {/if}
                  {/if}
                </td>
              </tr>
            {/each}
            {#each pendingNew as n}
              <tr class="changed">
                <td><span class="scope-tag {n.scope}">{t(scopeLabel[n.scope])}</span></td>
                <td><code>{n.key}</code></td>
                <td><span class="ro">{n.value}</span> <em>{t('(new)')}</em></td>
                <td class="actions"><button type="button" onclick={() => delete pending[k(n.scope, n.key)]}>{t('Remove')}</button></td>
              </tr>
            {/each}
          </tbody>
        </table>
        <form class="new" onsubmit={(e) => (e.preventDefault(), addEntry())}>
          <select bind:value={newRow.scope}>
            <option value="local">{t('This repo')}</option>
            <option value="global">{t('Global')}</option>
          </select>
          <input bind:value={newRow.key} placeholder={t('section.key (e.g. pull.rebase)')} spellcheck="false" />
          <input bind:value={newRow.value} placeholder={t('value')} spellcheck="false" />
          <button type="submit" disabled={!newRow.key.trim()}>{t('Add')}</button>
        </form>
      </section>
    </div>

    <footer class:dirty={changes.length > 0}>
      <span>{changes.length ? tn(changes.length, '{n} unsaved change', '{n} unsaved changes') : t('No changes')}</span>
      <span class="spacer"></span>
      <button disabled={!changes.length} onclick={load}>{t('Discard')}</button>
      <button class="primary" disabled={!changes.length} onclick={save}>{t('Save…')}</button>
    </footer>
  {/if}
</div>

<style>
  .settings {
    position: absolute;
    inset: 0;
    z-index: 40;
    display: flex;
    flex-direction: column;
    background: var(--bg);
  }
  header {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 16px;
    background: var(--bg-raised);
    border-bottom: 1px solid var(--border);
  }
  h1 {
    margin: 0;
    font-size: 15px;
  }
  .spacer {
    flex: 1;
  }
  button {
    padding: 4px 12px;
    border-radius: 4px;
    border: 1px solid var(--border);
    background: var(--bg);
    color: var(--fg);
    font-size: 12px;
    cursor: pointer;
  }
  button:disabled {
    opacity: 0.45;
    cursor: default;
  }
  button.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-accent);
    font-weight: 600;
  }
  button.danger:hover {
    border-color: var(--del);
    color: var(--del-fg);
  }
  .msg {
    padding: 20px;
    color: var(--fg-dim);
  }
  .body {
    flex: 1;
    overflow-y: auto;
    padding: 16px 24px 40px;
  }
  .intro {
    max-width: 900px;
    margin: 0 0 8px;
    color: var(--fg-dim);
    line-height: 1.5;
  }
  section {
    max-width: 1100px;
    margin-top: 22px;
  }
  h2 {
    margin: 0 0 8px;
    padding-bottom: 6px;
    border-bottom: 1px solid var(--border);
    font-size: 13px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--accent);
  }
  code {
    font-family: var(--mono);
    font-size: 11.5px;
  }
  .field {
    padding: 10px 0 14px;
    border-bottom: 1px dashed var(--border);
  }
  .field-head {
    display: flex;
    align-items: baseline;
    gap: 10px;
  }
  .field-label {
    font-weight: 600;
  }
  .key {
    color: var(--fg-faint);
  }
  .help {
    margin: 4px 0 8px;
    color: var(--fg-dim);
    font-size: 12.5px;
    line-height: 1.45;
    max-width: 900px;
  }
  .scopes {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }
  .scope {
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 8px 10px;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-panel);
  }
  .scope.effective {
    border-color: color-mix(in srgb, var(--add) 60%, var(--border));
  }
  .scope.changed {
    border-color: var(--mod);
  }
  .scope-name {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 11px;
    color: var(--fg-dim);
  }
  .badge {
    padding: 0 6px;
    border-radius: 8px;
    background: color-mix(in srgb, var(--add) 25%, transparent);
    color: var(--add-fg);
    font-size: 10.5px;
  }
  input,
  select {
    padding: 5px 8px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg);
    color: var(--fg);
    font: 12.5px var(--mono);
    user-select: text;
    min-width: 0;
  }
  input:focus {
    outline: none;
    border-color: var(--accent);
  }
  input.invalid {
    border-color: var(--del);
  }
  .err {
    color: var(--del-fg);
    font-size: 11.5px;
  }
  .presets {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }
  .presets button {
    padding: 1px 8px;
    font-size: 11px;
  }
  .presets button.on {
    background: var(--bg-selected);
    border-color: var(--accent);
  }
  .presets .clear {
    color: var(--fg-dim);
  }
  .preset-help {
    margin: 8px 0 0;
    padding-left: 18px;
    color: var(--fg-dim);
    font-size: 12px;
    line-height: 1.5;
  }
  table {
    width: 100%;
    border-collapse: collapse;
    font-size: 12.5px;
  }
  th {
    text-align: left;
    font-weight: 500;
    font-size: 11px;
    color: var(--fg-dim);
    padding: 4px 6px;
    border-bottom: 1px solid var(--border);
  }
  td {
    padding: 3px 6px;
    border-bottom: 1px solid color-mix(in srgb, var(--border) 50%, transparent);
    vertical-align: middle;
  }
  td input {
    width: 100%;
  }
  tr.changed td {
    background: color-mix(in srgb, var(--mod) 10%, transparent);
  }
  tr.removed td {
    opacity: 0.5;
    text-decoration: line-through;
  }
  .remotes td:first-child {
    width: 160px;
  }
  .url {
    display: flex;
    gap: 6px;
    align-items: center;
  }
  .url input {
    flex: 1;
  }
  .kind {
    font-size: 10.5px;
    padding: 1px 6px;
    border-radius: 3px;
    background: var(--bg-selected);
    color: var(--fg-dim);
  }
  .url button {
    padding: 2px 8px;
    font-size: 11px;
    white-space: nowrap;
  }
  .actions {
    width: 1%;
    white-space: nowrap;
  }
  .actions button {
    padding: 2px 6px;
    display: inline-grid;
    place-items: center;
  }
  .none {
    color: var(--fg-faint);
  }
  .add {
    margin-top: 8px;
  }
  .filter {
    width: 320px;
    margin-bottom: 6px;
  }
  .all td:nth-child(2) {
    width: 30%;
    word-break: break-all;
  }
  .ro {
    font-family: var(--mono);
    font-size: 12px;
    color: var(--fg-dim);
    word-break: break-all;
  }
  .scope-tag {
    font-size: 10.5px;
    padding: 1px 6px;
    border-radius: 3px;
    background: var(--bg-raised);
    color: var(--fg-dim);
    white-space: nowrap;
  }
  .scope-tag.local {
    color: var(--accent);
  }
  .scope-tag.global {
    color: var(--add-fg);
  }
  .new {
    display: grid;
    grid-template-columns: 120px 1fr 1fr auto;
    gap: 6px;
    margin-top: 8px;
  }
  footer {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 16px;
    background: var(--bg-raised);
    border-top: 1px solid var(--border);
    color: var(--fg-dim);
    font-size: 12.5px;
  }
  footer.dirty {
    color: var(--mod);
  }
</style>
