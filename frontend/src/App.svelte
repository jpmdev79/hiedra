<script lang="ts">
  import { EventsOn, EventsOff } from '../wailsjs/runtime/runtime'
  import { loadHistory, type History } from './lib/api'
  import GraphView from './components/GraphView.svelte'
  import CommitDetail from './components/CommitDetail.svelte'
  import Icon from './components/Icon.svelte'
  import Console from './components/Console.svelte'

  let history = $state<History | null>(null)
  let error = $state('')
  let selected = $state<string | null>(null)

  async function refresh() {
    try {
      const h = await loadHistory()
      history = h
      error = ''
      // Keep the selection across refreshes while the commit still exists.
      if (!selected || !h.commits?.some((c) => c.hash === selected)) {
        selected = h.head.hash || h.commits?.[0]?.hash || null
      }
    } catch (e) {
      error = String(e)
    }
  }

  $effect(() => {
    refresh()
    EventsOn('repo:changed', refresh)
    return () => EventsOff('repo:changed')
  })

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
      <GraphView {history} {selected} onselect={(h) => (selected = h)} />
      <aside>
        {#if selected}
          <CommitDetail hash={selected} onselect={(h) => (selected = h)} />
        {/if}
      </aside>
    </div>
  {:else}
    <p class="loading">Cargando historial…</p>
  {/if}
  <Console />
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
