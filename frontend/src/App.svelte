<script lang="ts">
  import { EventsOn, EventsOff } from '../wailsjs/runtime/runtime'
  import { loadHistory, status as loadStatus, WIP, type History, type Status } from './lib/api'
  import GraphView from './components/GraphView.svelte'
  import CommitDetail from './components/CommitDetail.svelte'
  import WorkingTree from './components/WorkingTree.svelte'
  import ConfirmDialog from './components/ConfirmDialog.svelte'
  import Icon from './components/Icon.svelte'
  import Console from './components/Console.svelte'

  let history = $state<History | null>(null)
  let status = $state<Status | null>(null)
  let error = $state('')
  let selected = $state<string | null>(null)

  const changed = (s: Status | null) => !!s && s.staged.length + s.unstaged.length + s.conflicted.length > 0

  // Fall back to a sensible selection when the current one disappears:
  // after a commit the WIP row goes away, after a reset a commit may vanish.
  function fixSelection() {
    if (!history) return
    const hasWip = changed(status)
    if (selected === WIP && hasWip) return
    if (selected && selected !== WIP && history.commits?.some((c) => c.hash === selected)) return
    selected = hasWip && !selected ? WIP : history.head.hash || history.commits?.[0]?.hash || (hasWip ? WIP : null)
  }

  // Responses can arrive out of order when events come in bursts.
  let seq = 0
  async function refresh() {
    const id = ++seq
    try {
      const [h, s] = await Promise.all([loadHistory(), loadStatus()])
      if (id !== seq) return
      history = h
      status = s
      error = ''
      fixSelection()
    } catch (e) {
      if (id === seq) error = String(e)
    }
  }

  let statusSeq = 0
  async function refreshStatus() {
    const id = ++statusSeq
    try {
      const s = await loadStatus()
      if (id !== statusSeq) return
      status = s
      fixSelection()
    } catch (e) {
      error = String(e)
    }
  }

  $effect(() => {
    refresh()
    EventsOn('repo:changed', refresh)
    EventsOn('worktree:changed', refreshStatus)
    return () => EventsOff('repo:changed', 'worktree:changed')
  })

  const wip = $derived(
    status && changed(status)
      ? {
          files: new Set([...status.staged, ...status.unstaged, ...status.conflicted].map((c) => c.path)).size,
          staged: status.staged.length,
        }
      : null,
  )

  const branchLabel = $derived(
    history ? history.head.branch || (history.head.hash ? `HEAD separado en ${history.head.hash.slice(0, 7)}` : '') : '',
  )
</script>

<main>
  <header>
    <span class="logo"><Icon name="logo" size={20} /></span>
    {#if history}
      <span class="repo" title={history.root}>{history.name}</span>
      {#if branchLabel}<span class="branch"><Icon name="branch" />{branchLabel}</span>{/if}
      <span class="count">{history.commits?.length ?? 0} commits</span>
    {/if}
    <button class="refresh" onclick={refresh} title="Refrescar"><Icon name="refresh" /></button>
  </header>

  {#if error}
    <p class="error">{error}</p>
  {:else if history}
    <div class="panes">
      <GraphView {history} {selected} {wip} onselect={(h) => (selected = h)} />
      <aside>
        {#if selected === WIP && status}
          <WorkingTree {status} hasHead={!!history.head.hash} />
        {:else if selected}
          <CommitDetail hash={selected} onselect={(h) => (selected = h)} />
        {/if}
      </aside>
    </div>
  {:else}
    <p class="loading">Cargando historial…</p>
  {/if}
  <Console />
  <ConfirmDialog />
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    height: 100vh;
  }
  header {
    display: flex;
    align-items: center;
    gap: 14px;
    height: 42px;
    padding: 0 14px;
    background: var(--bg-raised);
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }
  .repo {
    font-weight: 700;
    font-size: 14px;
  }
  .logo {
    display: flex;
    color: var(--accent);
  }
  .branch {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 12px;
    padding: 2px 8px;
    border-radius: 4px;
    background: var(--bg-selected);
  }
  .count {
    font-size: 12px;
    color: var(--fg-dim);
  }
  .refresh {
    margin-left: auto;
    background: none;
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--fg);
    font-size: 15px;
    width: 30px;
    height: 26px;
    cursor: pointer;
    display: grid;
    place-items: center;
  }
  .refresh:hover {
    background: var(--bg-hover);
  }
  .panes {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(380px, 40%);
    grid-template-rows: minmax(0, 1fr);
    overflow: hidden;
  }
  aside {
    border-left: 1px solid var(--border);
    min-height: 0;
    background: var(--bg-panel);
  }
  .loading,
  .error {
    flex: 1;
    margin: 0;
    padding: 24px;
    color: var(--fg-dim);
  }
  .error {
    color: var(--del);
    white-space: pre-wrap;
  }
</style>
