<script lang="ts">
  import type { Branch, History } from '../lib/api'
  import * as act from '../lib/actions'
  import { relativeDate } from '../lib/format'
  import { openMenu } from '../lib/menu.svelte'
  import { branchItems, commitItems, stashItems, tagItems } from '../lib/menus'
  import Icon from './Icon.svelte'

  let { history, selected, onselect }: {
    history: History
    selected: string | null
    onselect: (hash: string) => void
  } = $props()

  let collapsed = $state<Record<string, boolean>>({})
  const toggle = (k: string) => (collapsed[k] = !collapsed[k])

  // One level of folders: "feature/a" and "feature/b" go under "feature".
  const groups = $derived.by(() => {
    const out: { folder: string; branches: Branch[] }[] = []
    const byFolder = new Map<string, Branch[]>()
    for (const b of history.branches ?? []) {
      const i = b.name.indexOf('/')
      const folder = i > 0 ? b.name.slice(0, i) : ''
      if (!byFolder.has(folder)) {
        byFolder.set(folder, [])
        out.push({ folder, branches: byFolder.get(folder)! })
      }
      byFolder.get(folder)!.push(b)
    }
    return out.sort((a, b) => (a.folder === '' ? -1 : b.folder === '' ? 1 : a.folder.localeCompare(b.folder)))
  })

  const tags = $derived((history.refs ?? []).filter((r) => r.kind === 'tag').reverse())
  const stashes = $derived(history.stashes ?? [])
</script>

{#snippet branchRow(b: Branch, label: string, indent: boolean)}
  <li>
    <button
      class="item"
      class:indent
      class:current={b.current}
      class:selected={selected === b.target}
      onclick={() => onselect(b.target)}
      ondblclick={() => !b.current && act.checkout(b.name)}
      oncontextmenu={(e) => openMenu(e, branchItems(history, b.name))}
      title={b.upstream ? `${b.name} → ${b.upstream}${b.gone ? ' (borrada en el remoto)' : ''}` : b.name}
    >
      <span class="icon">{#if b.current}<Icon name="check" />{:else}<Icon name="branch" />{/if}</span>
      <span class="name">{label}</span>
      {#if b.ahead}<span class="track ahead" title="{b.ahead} commits por delante de {b.upstream}">↑{b.ahead}</span>{/if}
      {#if b.behind}<span class="track behind" title="{b.behind} commits por detrás de {b.upstream}">↓{b.behind}</span>{/if}
      {#if b.gone}<span class="track gone">✕</span>{/if}
    </button>
  </li>
{/snippet}

<nav class="sidebar">
  <section>
    <button class="heading" onclick={() => toggle('branches')}>
      <span class="chev" class:open={!collapsed.branches}><Icon name="chevron" /></span>
      Ramas locales <span class="n">{history.branches?.length ?? 0}</span>
    </button>
    {#if !collapsed.branches}
      <ul>
        {#each groups as g (g.folder)}
          {#if g.folder === ''}
            {#each g.branches as b (b.name)}{@render branchRow(b, b.name, false)}{/each}
          {:else}
            <li>
              <button class="item folder" onclick={() => toggle('f:' + g.folder)}>
                <span class="chev" class:open={!collapsed['f:' + g.folder]}><Icon name="chevron" /></span>
                <span class="name">{g.folder}</span>
                <span class="n">{g.branches.length}</span>
              </button>
            </li>
            {#if !collapsed['f:' + g.folder]}
              {#each g.branches as b (b.name)}{@render branchRow(b, b.name.slice(g.folder.length + 1), true)}{/each}
            {/if}
          {/if}
        {/each}
      </ul>
    {/if}
  </section>

  <section>
    <button class="heading" onclick={() => toggle('tags')}>
      <span class="chev" class:open={!collapsed.tags}><Icon name="chevron" /></span>
      Tags <span class="n">{tags.length}</span>
    </button>
    {#if !collapsed.tags}
      <ul>
        {#each tags as t (t.name)}
          <li>
            <button
              class="item"
              class:selected={selected === t.target}
              onclick={() => onselect(t.target)}
              oncontextmenu={(e) => openMenu(e, [...tagItems(history, t.name), { separator: true }, ...commitItems(history, t.target)])}
            >
              <span class="icon"><Icon name="tag" /></span><span class="name">{t.name}</span>
            </button>
          </li>
        {:else}
          <li class="none">Sin tags</li>
        {/each}
      </ul>
    {/if}
  </section>

  <section>
    <button class="heading" onclick={() => toggle('stashes')}>
      <span class="chev" class:open={!collapsed.stashes}><Icon name="chevron" /></span>
      Stashes <span class="n">{stashes.length}</span>
    </button>
    {#if !collapsed.stashes}
      <ul>
        {#each stashes as s (s.hash)}
          <li>
            <button
              class="item"
              class:selected={selected === s.hash}
              onclick={() => onselect(s.hash)}
              ondblclick={() => act.stashApply(s.hash)}
              oncontextmenu={(e) => openMenu(e, stashItems(s.hash, s.message.replace(/^On [^:]+: /, '')))}
              title="{s.ref} · {relativeDate(s.time)} · doble clic: aplicar"
            >
              <span class="icon"><Icon name="stash" /></span>
              <span class="name">{s.message.replace(/^On [^:]+: /, '')}</span>
            </button>
          </li>
        {:else}
          <li class="none">Sin stashes</li>
        {/each}
      </ul>
    {/if}
  </section>
</nav>

<style>
  .sidebar {
    height: 100%;
    overflow-y: auto;
    background: var(--bg-panel);
    border-right: 1px solid var(--border);
    padding: 6px 0;
    font-size: 12.5px;
  }
  section {
    margin-bottom: 6px;
  }
  .heading {
    display: flex;
    align-items: center;
    gap: 6px;
    width: 100%;
    padding: 4px 10px;
    background: none;
    border: none;
    color: var(--fg-dim);
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    cursor: pointer;
  }
  .n {
    margin-left: auto;
    color: var(--fg-faint);
    font-size: 11px;
    text-transform: none;
  }
  .chev {
    display: flex;
    transition: transform 0.1s;
  }
  .chev.open {
    transform: rotate(90deg);
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .item {
    display: flex;
    align-items: center;
    gap: 6px;
    width: 100%;
    padding: 3px 10px 3px 22px;
    background: none;
    border: none;
    color: var(--fg);
    font-size: 12.5px;
    text-align: left;
    cursor: pointer;
  }
  .item.indent {
    padding-left: 38px;
  }
  .item:hover {
    background: var(--bg-hover);
  }
  .item.selected {
    background: var(--bg-selected);
  }
  .item.current .name {
    font-weight: 700;
  }
  .item.current .icon {
    color: var(--add);
  }
  .item.folder {
    color: var(--fg-dim);
  }
  .icon {
    display: flex;
    color: var(--fg-dim);
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .track {
    font-family: var(--mono);
    font-size: 10.5px;
    padding: 0 4px;
    border-radius: 3px;
    background: var(--bg-raised);
  }
  .ahead {
    color: var(--add-fg);
  }
  .behind {
    color: var(--mod);
  }
  .gone {
    color: var(--del-fg);
  }
  .none {
    padding: 2px 22px;
    color: var(--fg-faint);
    font-size: 12px;
  }
</style>
