<script lang="ts" module>
  import type { HunkOp } from '../lib/api'

  export interface HunkAction {
    op: HunkOp
    label: string
    danger?: boolean
  }
</script>

<script lang="ts">
  let {
    text,
    hunkActions = [],
    onhunk,
  }: {
    text: string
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
</script>

<div class="diff">
  {#if binary}
    <p class="msg">Fichero binario.</p>
  {:else if lines.length === 0}
    <p class="msg">Sin cambios de contenido.</p>
  {:else}
    <table>
      <tbody>
        {#each lines as l}
          {#if l.kind === 'hunk' && hunkActions.length}
            <tr class="hunk">
              <td colspan="3">
                <div class="hunk-bar">
                  <span class="hunk-text">{l.text}</span>
                  {#each hunkActions as a}
                    <button class:danger={a.danger} onclick={() => onhunk?.(l.hunk!, a.op)}>{a.label}</button>
                  {/each}
                </div>
              </td>
            </tr>
          {:else}
            <tr class={l.kind}>
              <td class="no">{l.oldNo ?? ''}</td>
              <td class="no">{l.newNo ?? ''}</td>
              <td class="code">{l.text}</td>
            </tr>
          {/if}
        {/each}
      </tbody>
    </table>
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
  .meta {
    color: var(--fg-faint);
  }
  .msg {
    padding: 12px 14px;
    color: var(--fg-dim);
    font-family: var(--sans);
  }
</style>
