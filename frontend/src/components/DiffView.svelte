<script lang="ts" module>
  import type { HunkOp } from '../lib/api'

  export interface HunkAction {
    op: HunkOp
    label: string
    danger?: boolean
  }
</script>

<script lang="ts">
  import { prefs, setSplitDiff } from '../lib/prefs.svelte'
  import { highlight, langFor, type Tok } from '../lib/highlight'
  import Tokens from './Tokens.svelte'
  import { t } from '../lib/i18n.svelte'

  let {
    text,
    path = '',
    hunkActions = [],
    onhunk,
  }: {
    text: string
    path?: string // for the syntax colours; taken from the diff header if empty
    hunkActions?: HunkAction[]
    onhunk?: (hunk: number, op: HunkOp) => void
  } = $props()

  interface Line {
    kind: 'add' | 'del' | 'hunk' | 'meta' | 'ctx'
    text: string
    oldNo?: number
    newNo?: number
    hunk?: number // index of the hunk, on 'hunk' lines
  }

  // Classify unified-diff lines and number them from the hunk headers.
  const lines = $derived.by(() => {
    const out: Line[] = []
    let oldNo = 0, newNo = 0, inHunk = false, hunks = 0
    for (const line of text.split('\n')) {
      const text = line
      const hunk = /^@@ -(\d+)(?:,\d+)? \+(\d+)/.exec(text)
      if (hunk) {
        oldNo = +hunk[1]
        newNo = +hunk[2]
        inHunk = true
        out.push({ kind: 'hunk', text, hunk: hunks++ })
      } else if (!inHunk) {
        if (text) out.push({ kind: 'meta', text })
      } else if (text.startsWith('+')) {
        out.push({ kind: 'add', text, newNo: newNo++ })
      } else if (text.startsWith('-')) {
        out.push({ kind: 'del', text, oldNo: oldNo++ })
      } else if (text.startsWith('\\')) {
        out.push({ kind: 'meta', text })
      } else if (text !== '' || out.length) {
        out.push({ kind: 'ctx', text, oldNo: oldNo++, newNo: newNo++ })
      }
    }
    while (out.length && out[out.length - 1].kind === 'ctx' && out[out.length - 1].text === '') out.pop()
    return out
  })

  const binary = $derived(/^Binary files /m.test(text))

  // --- syntax colours ---------------------------------------------------------
  // Each hunk's old side (context + deletions) and new side (context +
  // additions) is highlighted as one piece, so constructs spanning lines
  // (comments, template strings) keep their colours; every line then takes
  // its tokens from the side it belongs to.

  const file = $derived(
    path ||
      /^\+\+\+ b\/(.+)$/m.exec(text)?.[1] ||
      /^--- a\/(.+)$/m.exec(text)?.[1] ||
      '',
  )

  const plan = $derived.by(() => {
    const sides: string[][] = []
    const refs: ([number, number] | null)[] = [] // per line: [side, line in side]
    let o = -1
    let n = -1
    for (const l of lines) {
      if (l.kind === 'hunk') {
        o = sides.push([]) - 1
        n = sides.push([]) - 1
        refs.push(null)
      } else if (o < 0 || l.kind === 'meta') {
        refs.push(null)
      } else {
        const code = l.text.slice(1)
        if (l.kind === 'del') refs.push([o, sides[o].push(code) - 1])
        else if (l.kind === 'add') refs.push([n, sides[n].push(code) - 1])
        else {
          sides[o].push(code)
          refs.push([n, sides[n].push(code) - 1])
        }
      }
    }
    return { codes: sides.map((s) => s.join('\n')), refs }
  })

  let toks = $state<Tok[][][] | null>(null)
  let hlSeq = 0
  $effect(() => {
    const { codes } = plan
    const lang = langFor(file)
    const id = ++hlSeq
    toks = null
    highlight(lang, codes).then((r) => id === hlSeq && (toks = r))
  })

  const lineToks = (i: number): Tok[] | null => {
    const r = plan.refs[i]
    return (r && toks?.[r[0]]?.[r[1]]) || null
  }

  // Side-by-side rows: each run of deletions is paired line by line with the
  // run of additions that follows it; context lines appear on both sides.
  type Cell = { no?: number; text: string; kind: 'del' | 'add' | 'ctx'; li: number }
  type SplitRow =
    | { kind: 'hunk'; text: string; hunk: number }
    | { kind: 'meta'; text: string }
    | { kind: 'pair'; left?: Cell; right?: Cell }

  const split = $derived.by(() => {
    const rows: SplitRow[] = []
    let dels: Cell[] = [], adds: Cell[] = []
    const flush = () => {
      for (let i = 0; i < Math.max(dels.length, adds.length); i++) rows.push({ kind: 'pair', left: dels[i], right: adds[i] })
      dels = []
      adds = []
    }
    for (const [li, l] of lines.entries()) {
      if (l.kind === 'del') dels.push({ no: l.oldNo, text: l.text.slice(1), kind: 'del', li })
      else if (l.kind === 'add') adds.push({ no: l.newNo, text: l.text.slice(1), kind: 'add', li })
      else {
        flush()
        if (l.kind === 'hunk') rows.push({ kind: 'hunk', text: l.text, hunk: l.hunk! })
        else if (l.kind === 'meta') rows.push({ kind: 'meta', text: l.text })
        else {
          const code = l.text.slice(1)
          rows.push({ kind: 'pair', left: { no: l.oldNo, text: code, kind: 'ctx', li }, right: { no: l.newNo, text: code, kind: 'ctx', li } })
        }
      }
    }
    flush()
    return rows
  })
</script>

<div class="diff">
  {#if binary}
    <p class="msg">{t('Binary file.')}</p>
  {:else if lines.length === 0}
    <p class="msg">{t('No content changes.')}</p>
  {:else}
    <div class="modes" role="group" aria-label={t('Diff mode')}>
      <button class:on={!prefs.splitDiff} onclick={() => setSplitDiff(false)}>{t('Unified')}</button>
      <button class:on={prefs.splitDiff} onclick={() => setSplitDiff(true)}>{t('Side by side')}</button>
    </div>
    {#snippet hunkBar(text: string, hunk: number, span: number)}
      <tr class="hunk">
        <td colspan={span}>
          <div class="hunk-bar">
            <span class="hunk-text">{text}</span>
            {#each hunkActions as a}
              <button class:danger={a.danger} onclick={() => onhunk?.(hunk, a.op)}>{a.label}</button>
            {/each}
          </div>
        </td>
      </tr>
    {/snippet}
    {#if prefs.splitDiff}
      <table class="split">
        <colgroup><col class="nocol" /><col /><col class="nocol" /><col /></colgroup>
        <tbody>
          {#each split as r}
            {#if r.kind === 'hunk'}
              {@render hunkBar(r.text, r.hunk, 4)}
            {:else if r.kind === 'meta'}
              <tr class="meta"><td colspan="4" class="code">{r.text}</td></tr>
            {:else}
              <tr>
                <td class="no {r.left?.kind ?? 'empty'}">{r.left?.no ?? ''}</td>
                <td class="code {r.left?.kind ?? 'empty'}" class:hl={r.left && lineToks(r.left.li)}
                  >{#if r.left}<Tokens toks={lineToks(r.left.li)} text={r.left.text} />{/if}</td
                >
                <td class="no {r.right?.kind ?? 'empty'}">{r.right?.no ?? ''}</td>
                <td class="code {r.right?.kind ?? 'empty'}" class:hl={r.right && lineToks(r.right.li)}
                  >{#if r.right}<Tokens toks={lineToks(r.right.li)} text={r.right.text} />{/if}</td
                >
              </tr>
            {/if}
          {/each}
        </tbody>
      </table>
    {:else}
    <table>
      <tbody>
        {#each lines as l, i}
          {#if l.kind === 'hunk' && hunkActions.length}
            {@render hunkBar(l.text, l.hunk!, 3)}
          {:else}
            {@const lt = lineToks(i)}
            <tr class={l.kind}>
              <td class="no">{l.oldNo ?? ''}</td>
              <td class="no">{l.newNo ?? ''}</td>
              {#if lt}
                <td class="code hl"><span class="sign">{l.text[0]}</span><Tokens toks={lt} /></td>
              {:else}
                <td class="code">{l.text}</td>
              {/if}
            </tr>
          {/if}
        {/each}
      </tbody>
    </table>
    {/if}
  {/if}
</div>

<style>
  .diff {
    flex: 1;
    overflow: auto;
    container-type: inline-size;
    font-family: var(--mono);
    font-size: 12px;
    line-height: 1.5;
  }
  table {
    border-collapse: collapse;
    min-width: 100%;
  }
  td {
    padding: 0 8px;
    white-space: pre;
    vertical-align: top;
  }
  .no {
    width: 1%;
    text-align: right;
    color: var(--fg-faint);
    user-select: none;
  }
  .add {
    background: color-mix(in srgb, var(--add) 14%, transparent);
  }
  .add .code {
    color: var(--add-fg);
  }
  .del {
    background: color-mix(in srgb, var(--del) 14%, transparent);
  }
  .del .code {
    color: var(--del-fg);
  }
  .hunk {
    background: color-mix(in srgb, var(--accent) 10%, transparent);
    color: var(--accent);
  }
  /* Pinned to the visible width so the buttons stay reachable when long
     lines scroll the table horizontally. */
  .hunk-bar {
    position: sticky;
    left: 0;
    width: 100cqw;
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 2px 8px;
    box-sizing: border-box;
  }
  .hunk-text {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .hunk-bar button {
    font: 11px var(--sans);
    padding: 1px 8px;
    border-radius: 3px;
    border: 1px solid var(--accent);
    background: color-mix(in srgb, var(--accent) 15%, transparent);
    color: var(--fg);
    cursor: pointer;
  }
  .hunk-bar button.danger {
    border-color: var(--del);
    background: color-mix(in srgb, var(--del) 15%, transparent);
  }
  .hunk td {
    padding: 0;
  }
  .modes {
    position: sticky;
    top: 0;
    left: 0;
    z-index: 1;
    display: flex;
    justify-content: flex-end;
    gap: 2px;
    width: 100cqw;
    padding: 3px 8px;
    box-sizing: border-box;
    background: var(--bg-panel);
    border-bottom: 1px solid var(--border);
    font-family: var(--sans);
  }
  .modes button {
    padding: 1px 8px;
    border: 1px solid var(--border);
    border-radius: 3px;
    background: none;
    color: var(--fg-dim);
    font-size: 11px;
    cursor: pointer;
  }
  .modes button.on {
    background: var(--bg-selected);
    color: var(--fg);
  }
  table.split {
    table-layout: fixed;
    width: 100%;
  }
  .split .nocol {
    width: 44px;
  }
  .split td.code {
    white-space: pre-wrap;
    word-break: break-all;
  }
  .split td.code:nth-child(2) {
    border-right: 1px solid var(--border);
  }
  .split td.del {
    background: color-mix(in srgb, var(--del) 14%, transparent);
  }
  .split td.code.del {
    color: var(--del-fg);
  }
  .split td.add {
    background: color-mix(in srgb, var(--add) 14%, transparent);
  }
  .split td.code.add {
    color: var(--add-fg);
  }
  .split td.empty {
    background: repeating-linear-gradient(135deg, transparent 0 4px, color-mix(in srgb, var(--border) 50%, transparent) 4px 5px);
  }
  .meta {
    color: var(--fg-faint);
  }
  /* With syntax colours the line background alone says added/removed;
     the +/- sign keeps the line colour. */
  td.code.hl,
  .split td.code.hl {
    color: var(--fg);
  }
  .add .sign {
    color: var(--add-fg);
  }
  .del .sign {
    color: var(--del-fg);
  }
  .msg {
    padding: 12px 14px;
    color: var(--fg-dim);
    font-family: var(--sans);
  }
</style>
