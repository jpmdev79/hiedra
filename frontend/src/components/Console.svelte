<script lang="ts">
  import { commands, clearCommands, loadCommands } from '../lib/commands.svelte'
  import type { CommandEvent } from '../lib/api'
  import Icon from './Icon.svelte'
  import { untrack } from 'svelte'
  import { prefs, setSize } from '../lib/prefs.svelte'
  import Splitter from './Splitter.svelte'

  let startHeight = 0
  const resize = (d: number) =>
    setSize('console', Math.min(Math.max(startHeight - d, 80), window.innerHeight * 0.7))

  // Per-viewer preferences; storage may be unavailable.
  function pref(key: string, fallback: boolean): boolean {
    try {
      const v = localStorage.getItem(`kraken.console.${key}`)
      return v === null ? fallback : v === '1'
    } catch {
      return fallback
    }
  }
  function savePref(key: string, v: boolean) {
    try {
      localStorage.setItem(`kraken.console.${key}`, v ? '1' : '0')
    } catch {}
  }

  let open = $state(pref('open', true))
  let showReads = $state(pref('reads', false))
  let expanded = $state(new Set<number>())
  let unseenErrors = $state(0)
  let scroller = $state<HTMLDivElement>()
  let stickToBottom = true

  $effect(() => savePref('open', open))
  $effect(() => savePref('reads', showReads))
  // The console is remounted per tab, so this loads that tab's log.
  $effect(() => {
    loadCommands()
  })

  const visible = $derived(commands.list.filter((c) => showReads || c.write))
  const readCount = $derived(commands.list.length - commands.list.filter((c) => c.write).length)

  // Count failures that happen while the console is collapsed.
  let lastSeenId = 0
  $effect(() => {
    const list = commands.list
    const last = list.at(-1)
    if (!last) return
    const isOpen = open
    untrack(() => {
      if (isOpen) {
        unseenErrors = 0
      } else {
        unseenErrors += list.filter((c) => c.id > lastSeenId && !c.running && c.error && (showReads || c.write)).length
      }
      lastSeenId = list.findLast((c) => !c.running)?.id ?? lastSeenId
    })
  })

  // Follow new output unless the user scrolled up to read something.
  $effect(() => {
    visible.length
    if (scroller && stickToBottom) queueMicrotask(() => scroller!.scrollTo({ top: scroller!.scrollHeight }))
  })

  function onscroll() {
    if (!scroller) return
    stickToBottom = scroller.scrollTop + scroller.clientHeight >= scroller.scrollHeight - 8
  }

  function toggle(id: number) {
    const next = new Set(expanded)
    next.has(id) ? next.delete(id) : next.add(id)
    expanded = next
  }

  let copied = $state<number | null>(null)
  async function copy(c: CommandEvent, e: MouseEvent) {
    e.stopPropagation()
    await navigator.clipboard.writeText(c.command)
    copied = c.id
    setTimeout(() => copied === c.id && (copied = null), 1200)
  }

  const time = (ms: number) =>
    new Date(ms).toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit', second: '2-digit' })

  const duration = (ms: number) => (ms < 1000 ? `${ms} ms` : `${(ms / 1000).toFixed(1)} s`)

  // Show control characters (NUL, \x1f, \x1e… used as separators by -z and
  // our --format strings) with the same escapes the command line uses,
  // breaking lines after record separators so the output stays readable.
  const printable = (s: string) =>
    s.replace(/[\x00-\x08\x0b-\x1f\x7f]/g, (c) => {
      const code = c.charCodeAt(0)
      const esc = code === 0 ? '\\0' : '\\x' + code.toString(16).padStart(2, '0')
      return code === 0 || code === 0x1e ? esc + '\n' : esc
    })

  // "git <sub>" highlighted, rest dimmer.
  function split(cmd: string): [string, string] {
    const m = /^(git \S+)(.*)$/s.exec(cmd)
    return m ? [m[1], m[2]] : [cmd, '']
  }
</script>

<section class="console" class:open style="--console-h: {prefs.console}px">
  {#if open}
    <Splitter direction="row" onstart={() => (startHeight = prefs.console)} ondrag={resize} />
  {/if}
  <header>
    <button class="title" onclick={() => (open = !open)} aria-expanded={open}>
      <span class="chev" class:rot={open}><Icon name="chevron" /></span>
      <Icon name="terminal" size={13} />
      Consola
      {#if !open && unseenErrors > 0}
        <span class="err-badge">{unseenErrors} error{unseenErrors > 1 ? 'es' : ''}</span>
      {/if}
    </button>
    <label class="reads" title="Mostrar también los comandos de consulta (log, show, diff…)">
      <input type="checkbox" bind:checked={showReads} />
      Lecturas ({readCount})
    </label>
    <button class="icon-btn" onclick={clearCommands} title="Limpiar consola"><Icon name="trash" /></button>
  </header>

  {#if open}
    <div class="list" bind:this={scroller} {onscroll}>
      {#if visible.length === 0}
        <p class="empty">
          {#if commands.list.length === 0}
            Aún no se ha ejecutado ningún comando.
          {:else}
            Aún no se ha ejecutado ningún comando que modifique el repositorio. Activa «Lecturas» para ver las
            consultas.
          {/if}
        </p>
      {/if}
      {#each visible as c (c.id)}
        {@const firstLine = c.command.split('\n', 1)[0]}
        {@const extra = c.command.split('\n').length - 2}
        {@const [head, rest] = split(firstLine)}
        <div class="entry" class:read={!c.write} class:failed={!!c.error}>
          <button class="line" onclick={() => toggle(c.id)} title="Ver salida">
            <span class="status">
              {#if c.running}<span class="spinner"></span>
              {:else if c.error}<Icon name="x" />
              {:else}<Icon name="check" />{/if}
            </span>
            <span class="time">{time(c.start)}</span>
            <span class="cmd"
              ><span class="sub">{head}</span>{rest}{#if extra > 0}<span class="stdin"
                  >parche {extra} línea{extra === 1 ? '' : 's'}</span
                >{/if}</span
            >
            <span class="dur">{c.running ? '…' : duration(c.durationMs)}</span>
            <span
              class="copy"
              role="button"
              tabindex="-1"
              onclick={(e) => copy(c, e)}
              onkeydown={() => {}}
              title="Copiar comando"
            >
              <Icon name={copied === c.id ? 'check' : 'copy'} />
            </span>
          </button>
          {#if expanded.has(c.id)}
            {#if extra > 0}<pre class="output stdin-full">{c.command}</pre>{/if}
            <pre class="output">{#if c.error}<span class="error">{c.error}{c.exitCode > 0 ? ` (exit ${c.exitCode})` : ''}</span>
{/if}{printable(c.output) || (c.running ? 'En ejecución…' : '(sin salida)')}</pre>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</section>

<style>
  .console {
    background: var(--bg-panel);
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
  }
  .console.open {
    height: var(--console-h);
  }
  .console:not(.open) {
    border-top: 1px solid var(--border);
  }
  header {
    display: flex;
    align-items: center;
    gap: 12px;
    height: 28px;
    padding: 0 8px;
    background: var(--bg-raised);
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }
  .title {
    display: flex;
    align-items: center;
    gap: 6px;
    background: none;
    border: none;
    color: var(--fg);
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    cursor: pointer;
    padding: 0;
  }
  .chev {
    display: flex;
    transition: transform 0.1s;
  }
  .chev.rot {
    transform: rotate(90deg);
  }
  .err-badge {
    text-transform: none;
    letter-spacing: 0;
    background: var(--del);
    color: #fff;
    border-radius: 8px;
    padding: 0 6px;
    font-size: 10.5px;
  }
  .reads {
    margin-left: auto;
    display: flex;
    align-items: center;
    gap: 5px;
    font-size: 11.5px;
    color: var(--fg-dim);
    cursor: pointer;
  }
  .icon-btn {
    display: grid;
    place-items: center;
    background: none;
    border: none;
    color: var(--fg-dim);
    cursor: pointer;
    width: 22px;
    height: 22px;
    border-radius: 4px;
  }
  .icon-btn:hover {
    background: var(--bg-hover);
    color: var(--fg);
  }
  .list {
    flex: 1;
    overflow-y: auto;
    font-family: var(--mono);
    font-size: 12px;
    padding: 4px 0;
  }
  .empty {
    font-family: var(--sans);
    color: var(--fg-dim);
    padding: 8px 14px;
    margin: 0;
  }
  .line {
    display: grid;
    grid-template-columns: 16px 64px minmax(0, 1fr) auto 18px;
    align-items: center;
    gap: 8px;
    width: 100%;
    padding: 2px 10px;
    background: none;
    border: none;
    color: var(--fg);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .line:hover {
    background: var(--bg-hover);
  }
  .entry.read .line {
    color: var(--fg-dim);
  }
  .status {
    display: flex;
    color: var(--add);
  }
  .failed .status,
  .failed .cmd {
    color: var(--del);
  }
  .time,
  .dur {
    color: var(--fg-faint);
    font-size: 11px;
  }
  .cmd {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    user-select: text;
  }
  .sub {
    font-weight: 700;
  }
  .entry:not(.read) .sub {
    color: var(--accent);
  }
  .stdin {
    margin-left: 8px;
    padding: 0 6px;
    border-radius: 3px;
    background: var(--bg-selected);
    color: var(--fg-dim);
    font-family: var(--sans);
    font-size: 10.5px;
  }
  .stdin-full {
    color: var(--fg);
  }
  .copy {
    display: flex;
    color: var(--fg-faint);
    opacity: 0;
  }
  .line:hover .copy {
    opacity: 1;
  }
  .copy:hover {
    color: var(--fg);
  }
  .output {
    margin: 0 10px 6px 34px;
    padding: 6px 10px;
    background: var(--bg);
    border-left: 2px solid var(--border);
    white-space: pre-wrap;
    word-break: break-all;
    max-height: 160px;
    overflow: auto;
    color: var(--fg-dim);
    user-select: text;
  }
  .error {
    color: var(--del-fg);
  }
  .spinner {
    width: 10px;
    height: 10px;
    border: 2px solid var(--fg-faint);
    border-top-color: var(--accent);
    border-radius: 50%;
    animation: spin 0.7s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
