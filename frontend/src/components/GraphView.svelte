<script lang="ts">
  import type { History, Ref } from '../lib/api'
  import { laneColor, relativeDate, fullDate, shortHash } from '../lib/format'
  import GraphCell from './GraphCell.svelte'
  import Icon from './Icon.svelte'

  let { history, selected, onselect }: {
    history: History
    selected: string | null
    onselect: (hash: string) => void
  } = $props()

  const ROW = 28
  const LANE = 16
  const OVERSCAN = 10

  const commits = $derived(history.commits ?? [])
  const rows = $derived(history.rows ?? [])
  const graphWidth = $derived(Math.min(Math.max(...rows.map((r) => r.width), 1) * LANE + 8, 360))

  interface Badge {
    label: string
    kind: Ref['kind'] | 'head'
    current: boolean
    remote: boolean // local branch whose remote twin points at the same commit
  }

  // Group refs by commit; a local branch and its remote twin on the same
  // commit collapse into one badge.
  const badges = $derived.by(() => {
    const byHash = new Map<string, Badge[]>()
    const refs = history.refs ?? []
    const add = (hash: string, b: Badge) => {
      const list = byHash.get(hash) ?? []
      list.push(b)
      byHash.set(hash, list)
    }
    const localAt = new Set(refs.filter((r) => r.kind === 'branch').map((r) => `${r.target} ${r.name}`))
    const remoteAt = new Set(
      refs.filter((r) => r.kind === 'remote').map((r) => `${r.target} ${r.name.replace(/^[^/]+\//, '')}`),
    )
    if (history.head.hash && !history.head.branch) {
      add(history.head.hash, { label: 'HEAD', kind: 'head', current: true, remote: false })
    }
    for (const r of refs) {
      if (r.kind === 'remote' && localAt.has(`${r.target} ${r.name.replace(/^[^/]+\//, '')}`)) continue
      add(r.target, {
        label: r.name,
        kind: r.kind,
        current: r.kind === 'branch' && r.name === history.head.branch,
        remote: r.kind === 'branch' && remoteAt.has(`${r.target} ${r.name}`),
      })
    }
    for (const list of byHash.values()) list.sort((a, b) => Number(b.current) - Number(a.current))
    return byHash
  })

  let scroller: HTMLDivElement
  let scrollTop = $state(0)
  let viewport = $state(600)
  const start = $derived(Math.max(0, Math.floor(scrollTop / ROW) - OVERSCAN))
  const end = $derived(Math.min(commits.length, Math.ceil((scrollTop + viewport) / ROW) + OVERSCAN))
  const selectedIndex = $derived(commits.findIndex((c) => c.hash === selected))

  function scrollIntoView(i: number) {
    const top = i * ROW
    if (top < scroller.scrollTop) scroller.scrollTop = top
    else if (top + ROW > scroller.scrollTop + viewport) scroller.scrollTop = top + ROW - viewport
  }

  function onkeydown(e: KeyboardEvent) {
    const step = { ArrowDown: 1, ArrowUp: -1, PageDown: 20, PageUp: -20 }[e.key]
    if (step === undefined || commits.length === 0) return
    e.preventDefault()
    const i = Math.min(commits.length - 1, Math.max(0, selectedIndex + step))
    onselect(commits[i].hash)
    scrollIntoView(i)
  }
</script>

<div class="graph" style="--graph-w: {graphWidth}px">
  <div class="header">
    <span>Grafo</span><span>Descripción</span><span>Autor</span><span>Fecha</span><span>Commit</span>
  </div>
  <div
    class="scroller"
    bind:this={scroller}
    bind:clientHeight={viewport}
    onscroll={() => (scrollTop = scroller.scrollTop)}
    {onkeydown}
    tabindex="0"
    role="listbox"
    aria-label="Historial de commits"
  >
    {#if commits.length === 0}
      <p class="empty">Este repositorio aún no tiene commits.</p>
    {/if}
    <div class="spacer" style="height: {commits.length * ROW}px">
      {#each commits.slice(start, end) as c, k (c.hash)}
        {@const i = start + k}
        {@const row = rows[i]}
        <!-- svelte-ignore a11y_click_events_have_key_events (keyboard handled by the listbox) -->
        <div
          class="row"
          class:selected={c.hash === selected}
          class:head={c.hash === history.head.hash}
          style="top: {i * ROW}px"
          onclick={() => onselect(c.hash)}
          role="option"
          aria-selected={c.hash === selected}
          tabindex="-1"
        >
          <GraphCell
            {row}
            width={graphWidth}
            height={ROW}
            lane={LANE}
            isHead={c.hash === history.head.hash}
            isMerge={c.parents.length > 1}
          />
          <span class="desc">
            {#each badges.get(c.hash) ?? [] as b}
              <span
                class="badge {b.kind}"
                class:current={b.current}
                style="--c: {laneColor(row.color)}"
                title={b.kind === 'remote' ? 'Rama remota' : b.kind === 'tag' ? 'Tag' : 'Rama local'}
              >
                {#if b.current}<Icon name="check" />{/if}
                {#if b.kind === 'tag'}<Icon name="tag" />{/if}{b.label}{#if b.remote}<span class="cloud" title="Sincronizada con remoto"><Icon name="cloud" /></span>{/if}
              </span>
            {/each}
            <span class="subject">{c.subject}</span>
          </span>
          <span class="author" title={c.authorEmail}>{c.authorName}</span>
          <span class="date" title={fullDate(c.authorTime)}>{relativeDate(c.authorTime)}</span>
          <span class="hash">{shortHash(c.hash)}</span>
        </div>
      {/each}
    </div>
  </div>
</div>

<style>
  .graph {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-width: 0;
    --cols: var(--graph-w) minmax(0, 1fr) 150px 120px 70px;
  }
  .header,
  .row {
    display: grid;
    grid-template-columns: var(--cols);
    align-items: center;
    column-gap: 10px;
    padding-right: 12px;
  }
  .header {
    height: 30px;
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--fg-dim);
    border-bottom: 1px solid var(--border);
    background: var(--bg-raised);
  }
  .header span:first-child {
    padding-left: 10px;
  }
  .scroller {
    flex: 1;
    overflow-y: auto;
    position: relative;
    outline: none;
  }
  .spacer {
    position: relative;
  }
  .row {
    position: absolute;
    left: 0;
    right: 0;
    height: 28px;
    cursor: default;
    font-size: 13px;
    white-space: nowrap;
  }
  .row:hover {
    background: var(--bg-hover);
  }
  .row.selected {
    background: var(--bg-selected);
  }
  .row.head .subject {
    font-weight: 600;
  }
  .desc {
    display: flex;
    align-items: center;
    gap: 5px;
    overflow: hidden;
  }
  .subject {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .author,
  .date,
  .hash {
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--fg-dim);
  }
  .hash {
    font-family: var(--mono);
    font-size: 12px;
  }
  .badge {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
    font-size: 11px;
    padding: 1px 7px;
    border-radius: 4px;
    border: 1px solid var(--c);
    background: color-mix(in srgb, var(--c) 18%, transparent);
    color: var(--fg);
    max-width: 220px;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .badge.remote {
    border-style: dashed;
    color: var(--fg-dim);
  }
  .badge.tag {
    border-radius: 10px;
  }
  .badge.head {
    border-color: var(--fg);
    background: var(--bg-raised);
  }
  .badge.current {
    font-weight: 700;
    background: color-mix(in srgb, var(--c) 40%, transparent);
  }
  .cloud {
    display: inline-flex;
    opacity: 0.7;
  }
  .empty {
    padding: 24px;
    color: var(--fg-dim);
  }
</style>
