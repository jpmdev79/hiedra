<script lang="ts">
  import * as api from '../lib/api'
  import type { Operation } from '../lib/api'
  import { confirm } from '../lib/confirm.svelte'
  import { run } from '../lib/notify.svelte'
  import { untrack } from 'svelte'
  import Icon from './Icon.svelte'
  import Tokens from './Tokens.svelte'
  import { highlight, langFor, type Tok } from '../lib/highlight'

  let { path, op, onclose }: { path: string; op: Operation; onclose: () => void } = $props()

  type Side = 'ours' | 'theirs'
  type Block =
    | { kind: 'common'; text: string }
    | {
        kind: 'conflict'
        ours: string
        base: string
        theirs: string
        result: string
        resolved: boolean
        applied: Side[] // order in which sides were accepted
        ignored: Side[]
      }

  let blocks = $state<Block[]>([])
  let loading = $state(true)
  let error = $state('')
  let wholeFileOnly = $state(false)
  // A side without a version deleted the file; taking it deletes it.
  let hasOurs = $state(true)
  let hasTheirs = $state(true)

  $effect(() => {
    const p = path
    loading = true
    api
      .conflictFor(p)
      .then((c) => {
        wholeFileOnly = !c.hasOurs || !c.hasTheirs
        hasOurs = c.hasOurs
        hasTheirs = c.hasTheirs
        blocks = (c.segments ?? []).map((s) =>
          s.conflict
            ? {
                kind: 'conflict',
                ours: s.ours ?? '',
                base: s.base ?? '',
                theirs: s.theirs ?? '',
                result: s.base ?? '',
                resolved: false,
                applied: [],
                ignored: [],
              }
            : { kind: 'common', text: s.text ?? '' },
        )
      })
      .catch((e) => (error = String(e)))
      .finally(() => (loading = false))
  })

  const conflicts = $derived(blocks.filter((b) => b.kind === 'conflict'))
  const pending = $derived(conflicts.filter((b) => b.kind === 'conflict' && !b.resolved).length)

  // Labels: during a rebase "ours" is the branch being rebased onto.
  const oursLabel = $derived(op.kind === 'rebase' ? `${op.ours} (destino)` : op.ours || 'HEAD')
  const theirsLabel = $derived(op.kind === 'rebase' ? `${op.theirs} (tu commit)` : op.theirs || 'entrante')

  // Accepting one side replaces the chunk; accepting the other too appends
  // it, so both versions end up in the order they were clicked.
  function accept(b: Block, side: Side) {
    if (b.kind !== 'conflict' || b.applied.includes(side)) return
    b.result = b.applied.length ? b.result + b[side] : b[side]
    b.applied.push(side)
    b.ignored = b.ignored.filter((s) => s !== side)
    b.resolved = true
  }

  function ignore(b: Block, side: Side) {
    if (b.kind !== 'conflict') return
    if (!b.ignored.includes(side)) b.ignored.push(side)
    const other: Side = side === 'ours' ? 'theirs' : 'ours'
    if (b.applied.includes(other) || b.ignored.includes(other)) b.resolved = true
  }

  function reset(b: Block) {
    if (b.kind !== 'conflict') return
    Object.assign(b, { result: b.base, resolved: false, applied: [], ignored: [] })
  }

  function acceptAll(side: Side) {
    for (const b of blocks) if (b.kind === 'conflict') reset(b), accept(b, side)
  }

  // Mark code that scrolls sideways so CSS can keep its last line clear of
  // the horizontal scrollbar (a textarea's height is fixed by `rows`, so
  // the bar would cover the line). The argument is the text, to recheck
  // when it changes from code (accepting a side).
  function hscroll(el: HTMLElement, _text: string) {
    const check = () => el.classList.toggle('hscroll', el.scrollWidth > el.clientWidth)
    const ro = new ResizeObserver(check)
    ro.observe(el)
    el.addEventListener('input', check)
    check()
    return {
      update: () => requestAnimationFrame(check),
      destroy() {
        ro.disconnect()
        el.removeEventListener('input', check)
      },
    }
  }

  // --- syntax colours ----------------------------------------------------------
  // Each column is highlighted as a whole file (common blocks plus that
  // column's version of every conflict) and then cut back into blocks. The
  // result column is redone shortly after typing stops; until then a block
  // whose text no longer matches its tokens is shown plain, never with
  // stale colours.

  interface Piece {
    src: string // the text these tokens were made from
    toks: Tok[][]
  }
  let pieces = $state<{ ours: Piece[]; theirs: Piece[]; result: Piece[] } | null>(null)
  let hlSeq = 0

  function asFile(texts: string[]) {
    // Every block must end its last line, or it would merge with the next.
    const norm = texts.map((t) => (t && !t.endsWith('\n') ? t + '\n' : t))
    const counts = norm.map((t) => (t ? t.split('\n').length - 1 : 0))
    return {
      code: norm.join(''),
      split(lines: Tok[][]): Piece[] {
        let at = 0
        return counts.map((n, i) => ({ src: texts[i], toks: lines.slice(at, (at += n)) }))
      },
    }
  }

  $effect(() => {
    const cols = blocks.map((b) => (b.kind === 'common' ? [b.text, b.text, b.text] : [b.ours, b.theirs, b.result]))
    const lang = langFor(path)
    if (!lang || !cols.length) return
    const run = () => {
      const id = ++hlSeq
      const docs = [0, 1, 2].map((k) => asFile(cols.map((c) => c[k])))
      highlight(lang, docs.map((d) => d.code)).then((r) => {
        if (id !== hlSeq || !r) return
        pieces = { ours: docs[0].split(r[0]), theirs: docs[1].split(r[1]), result: docs[2].split(r[2]) }
      })
    }
    const timer = setTimeout(run, untrack(() => pieces) ? 150 : 0)
    return () => clearTimeout(timer)
  })

  // Keeps the coloured copy under a result textarea scrolled with it.
  function follow(el: HTMLTextAreaElement) {
    const sync = () => {
      const under = el.previousElementSibling
      if (under) under.scrollLeft = el.scrollLeft
    }
    el.addEventListener('scroll', sync)
    return { destroy: () => el.removeEventListener('scroll', sync) }
  }

  const rows = (s: string) => Math.max(1, s.split('\n').length - (s.endsWith('\n') ? 1 : 0))

  async function save() {
    if (pending > 0) {
      const ok = await confirm({
        title: 'Quedan conflictos sin resolver',
        message: `${pending} bloque${pending === 1 ? '' : 's'} se guardarán con el texto base (el de antes de ambos cambios). ¿Guardar igualmente?`,
        action: 'Guardar',
        commands: [`git add -- ${path}`],
      })
      if (!ok) return
    }
    const content = blocks.map((b) => (b.kind === 'common' ? b.text : b.result)).join('')
    if (await run(() => api.saveResolution(path, content))) onclose()
  }

  async function wholeFile(side: Side) {
    if (await run(() => api.resolveWith(side, [path]))) onclose()
  }
</script>

<div class="editor" role="dialog" aria-label="Resolver conflictos de {path}">
  <header>
    <Icon name="alert" size={14} />
    <span class="path">{path}</span>
    {#if !loading && !wholeFileOnly}
      <span class="pending" class:done={pending === 0}>
        {pending === 0 ? 'Todos los conflictos resueltos' : `${pending} de ${conflicts.length} conflictos sin resolver`}
      </span>
    {/if}
    <span class="spacer"></span>
    <button
      onclick={() => (wholeFileOnly ? wholeFile('ours') : acceptAll('ours'))}
      title={hasOurs ? '' : 'git rm: nuestra rama borró el fichero'}
    >{hasOurs ? 'Todo nuestro' : 'Nuestro: borrarlo'}</button>
    <button
      onclick={() => (wholeFileOnly ? wholeFile('theirs') : acceptAll('theirs'))}
      title={hasTheirs ? '' : 'git rm: su rama borró el fichero'}
    >{hasTheirs ? 'Todo suyo' : 'Suyo: borrarlo'}</button>
    <button onclick={onclose}>Cancelar</button>
    {#if !wholeFileOnly}
      <button class="primary" onclick={save} disabled={loading}>Guardar y marcar resuelto</button>
    {/if}
  </header>

  {#if error}
    <p class="msg error">{error}</p>
  {:else if loading}
    <p class="msg">Cargando…</p>
  {:else if wholeFileOnly}
    <p class="msg">
      {#if !hasOurs && !hasTheirs}
        Las dos ramas borraron este fichero. Cualquiera de las dos opciones lo elimina (<code>git rm</code>).
      {:else if !hasTheirs}
        <b>{theirsLabel}</b> borró este fichero y <b>{oursLabel}</b> lo modificó. «Todo nuestro» conserva nuestra
        versión; «Suyo: borrarlo» lo elimina (<code>git rm</code>).
      {:else}
        <b>{oursLabel}</b> borró este fichero y <b>{theirsLabel}</b> lo modificó. «Todo suyo» conserva su versión;
        «Nuestro: borrarlo» lo elimina (<code>git rm</code>).
      {/if}
    </p>
  {:else}
    <div class="cols head">
      <div class="col-title ours">Nuestro · {oursLabel}</div>
      <div class="col-title">Resultado</div>
      <div class="col-title theirs">Suyo · {theirsLabel}</div>
    </div>
    {#snippet code(p: Piece | undefined, text: string)}{#if p && p.src === text && text}{#each p.toks as line, j}{#if j}{'\n'}{/if}<Tokens
            toks={line}
          />{/each}{:else}{text || ' '}{/if}{/snippet}
    <div class="body">
      {#each blocks as b, i (i)}
        {#if b.kind === 'common'}
          <div class="cols common">
            <pre class="side" use:hscroll={b.text}>{@render code(pieces?.ours[i], b.text)}</pre>
            <div class="ta" class:colored={!!pieces}>
              {#if pieces}<pre class="under" aria-hidden="true">{@render code(pieces.result[i], b.text)}</pre>{/if}
              <textarea class="result" rows={rows(b.text)} bind:value={b.text} spellcheck="false" use:hscroll={b.text} use:follow
              ></textarea>
            </div>
            <pre class="side" use:hscroll={b.text}>{@render code(pieces?.theirs[i], b.text)}</pre>
          </div>
        {:else}
          <div class="cols conflict" class:resolved={b.resolved}>
            <div class="side-wrap ours" class:used={b.applied.includes('ours')} class:ignored={b.ignored.includes('ours')}>
              <div class="tools">
                <button title="Descartar este lado" onclick={() => ignore(b, 'ours')}><Icon name="x" /></button>
                <button class="take" title="Aceptar nuestro bloque" onclick={() => accept(b, 'ours')}>»</button>
              </div>
              <pre class="side" use:hscroll={b.ours}>{@render code(pieces?.ours[i], b.ours)}</pre>
            </div>
            <div class="result-wrap">
              <div class="tools center">
                <span>{b.resolved ? 'resuelto' : 'conflicto'}</span>
                <button title="Volver al texto base" onclick={() => reset(b)}><Icon name="refresh" /></button>
              </div>
              <div class="ta" class:colored={!!pieces}>
                {#if pieces}<pre class="under" aria-hidden="true">{@render code(pieces.result[i], b.result)}</pre>{/if}
                <textarea
                  class="result"
                  rows={rows(b.result)}
                  bind:value={b.result}
                  oninput={() => (b.resolved = true)}
                  spellcheck="false"
                  use:hscroll={b.result}
                  use:follow
                ></textarea>
              </div>
            </div>
            <div class="side-wrap theirs" class:used={b.applied.includes('theirs')} class:ignored={b.ignored.includes('theirs')}>
              <div class="tools">
                <button class="take" title="Aceptar su bloque" onclick={() => accept(b, 'theirs')}>«</button>
                <button title="Descartar este lado" onclick={() => ignore(b, 'theirs')}><Icon name="x" /></button>
              </div>
              <pre class="side" use:hscroll={b.theirs}>{@render code(pieces?.theirs[i], b.theirs)}</pre>
            </div>
          </div>
        {/if}
      {/each}
    </div>
  {/if}
</div>

<style>
  .editor {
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
    padding: 8px 12px;
    background: var(--bg-raised);
    border-bottom: 1px solid var(--border);
    color: var(--del-fg);
  }
  .path {
    font-family: var(--mono);
    color: var(--fg);
    font-weight: 600;
  }
  .pending {
    font-size: 12px;
    color: var(--mod);
  }
  .pending.done {
    color: var(--add-fg);
  }
  .spacer {
    flex: 1;
  }
  header button {
    padding: 4px 12px;
    border-radius: 4px;
    border: 1px solid var(--border);
    background: var(--bg);
    color: var(--fg);
    font-size: 12px;
    cursor: pointer;
  }
  header button.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-accent);
    font-weight: 600;
  }
  .msg {
    padding: 20px;
    color: var(--fg-dim);
  }
  .msg.error {
    color: var(--del-fg);
  }
  .cols {
    display: grid;
    grid-template-columns: 1fr 1fr 1fr;
  }
  .cols > * {
    min-width: 0;
  }
  .cols.head {
    border-bottom: 1px solid var(--border);
    background: var(--bg-panel);
    padding-right: 10px; /* scrollbar of .body */
  }
  .col-title {
    padding: 5px 12px;
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--fg-dim);
    text-align: center;
  }
  .col-title.ours {
    color: var(--accent);
  }
  .col-title.theirs {
    color: var(--add-fg);
  }
  .body {
    flex: 1;
    overflow: auto;
    font-family: var(--mono);
    font-size: 12px;
    line-height: 18px;
  }
  pre,
  textarea {
    margin: 0;
    padding: 0 10px;
    font: inherit;
    line-height: 18px;
    white-space: pre;
    overflow-x: auto;
  }
  .side {
    color: var(--fg-dim);
  }
  /* Room between the code and a horizontal scrollbar (10px, style.css). A
     pre grows to fit the bar; a textarea doesn't, so it needs the bar's
     height too. */
  pre:global(.hscroll) {
    padding-bottom: 4px;
  }
  textarea:global(.hscroll) {
    padding-bottom: 14px;
  }
  .common > * {
    border-right: 1px solid var(--border);
  }
  textarea.result {
    width: 100%;
    display: block;
    resize: none;
    border: none;
    background: transparent;
    color: var(--fg);
    user-select: text;
    overflow-y: hidden;
  }
  /* Coloured result: the highlighted text sits under a transparent
     textarea with identical metrics, so editing works as before. */
  .ta {
    position: relative;
    min-width: 0;
  }
  .under {
    position: absolute;
    inset: 0;
    overflow: hidden;
    pointer-events: none;
    color: var(--fg);
  }
  .colored textarea.result {
    position: relative;
    color: transparent;
    caret-color: var(--fg);
  }
  textarea.result:focus {
    outline: 1px solid var(--accent);
    outline-offset: -1px;
  }
  .conflict {
    margin: 6px 0;
    border-top: 1px solid var(--border);
    border-bottom: 1px solid var(--border);
  }
  .side-wrap,
  .result-wrap {
    display: flex;
    flex-direction: column;
    padding-bottom: 4px;
  }
  .side-wrap.ours {
    background: color-mix(in srgb, var(--accent) 12%, transparent);
  }
  .side-wrap.theirs {
    background: color-mix(in srgb, var(--add) 12%, transparent);
  }
  .side-wrap .side {
    color: var(--fg);
  }
  .side-wrap.used {
    opacity: 0.55;
  }
  .side-wrap.ignored {
    opacity: 0.3;
    text-decoration: line-through;
  }
  .result-wrap {
    background: color-mix(in srgb, var(--del) 14%, transparent);
    border-left: 1px solid var(--border);
    border-right: 1px solid var(--border);
  }
  .resolved .result-wrap {
    background: var(--bg-panel);
  }
  .tools {
    display: flex;
    justify-content: flex-end;
    gap: 2px;
    padding: 2px 6px;
    font-family: var(--sans);
  }
  .theirs .tools {
    justify-content: flex-start;
  }
  .tools.center {
    justify-content: space-between;
    align-items: center;
    font-size: 10.5px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--del-fg);
  }
  .resolved .tools.center {
    color: var(--add-fg);
  }
  .tools button {
    display: grid;
    place-items: center;
    min-width: 22px;
    height: 20px;
    padding: 0 4px;
    border: 1px solid transparent;
    border-radius: 3px;
    background: none;
    color: var(--fg-dim);
    cursor: pointer;
    font-size: 14px;
    line-height: 1;
  }
  .tools button:hover {
    border-color: var(--border);
    color: var(--fg);
  }
  .tools button.take {
    color: var(--fg);
    font-weight: 700;
    border-color: var(--border);
    background: var(--bg-raised);
  }
</style>
