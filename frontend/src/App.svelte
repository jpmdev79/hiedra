<script lang="ts">
  import { WindowSetTitle } from '../wailsjs/runtime/runtime'
  import { StartupError } from '../wailsjs/go/main/App'
  import { notify } from './lib/notify.svelte'
  import { tabs, loadTabs, activate, closeTab, pickAndOpen, openRepo, recents, moveTab } from './lib/tabs.svelte'
  import { openMenu, type MenuItem } from './lib/menu.svelte'
  import { prefs, setTheme, isLight, type Theme } from './lib/prefs.svelte'
  import RepoView from './components/RepoView.svelte'
  import Welcome from './components/Welcome.svelte'
  import ConfirmDialog from './components/ConfirmDialog.svelte'
  import ContextMenu from './components/ContextMenu.svelte'
  import Toasts from './components/Toasts.svelte'
  import Icon from './components/Icon.svelte'
  import Logo from './components/Logo.svelte'
  import About from './components/About.svelte'
  import UpdateDialog from './components/UpdateDialog.svelte'
  import { updates, startUpdateChecks } from './lib/update.svelte'

  $effect(() => {
    loadTabs()
    StartupError().then((e) => e && notify('error', e))
    startUpdateChecks()
  })

  $effect(() => {
    const t = tabs.list.find((t) => t.id === tabs.active)
    WindowSetTitle(t ? `Hiedra — ${t.name}` : 'Hiedra')
  })

  async function addMenu(e: MouseEvent) {
    const open = new Set(tabs.list.map((t) => t.id))
    const list = (await recents()).filter((r) => !open.has(r.path))
    const items: MenuItem[] = [{ label: 'Abrir carpeta…', action: pickAndOpen }]
    if (list.length) items.push({ separator: true })
    for (const r of list) items.push({ label: r.name, hint: r.path, action: () => openRepo(r.path) })
    openMenu(e, items)
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.ctrlKey && e.key === 'Tab' && tabs.list.length > 1) {
      e.preventDefault()
      const i = tabs.list.findIndex((t) => t.id === tabs.active)
      const n = tabs.list.length
      activate(tabs.list[(i + (e.shiftKey ? n - 1 : 1)) % n].id)
    }
  }

  const themes: [Theme, string][] = [['dark', 'Oscuro'], ['light', 'Claro'], ['system', 'Según el sistema']]

  function themeMenu(e: MouseEvent) {
    openMenu(e, themes.map(([t, label]) => ({
      label,
      hint: prefs.theme === t ? '✓' : undefined,
      action: () => setTheme(t),
    })))
  }

  let aboutOpen = $state(false)

  let dragging = $state<string | null>(null)
</script>

<svelte:window {onkeydown} />

<main>
  <nav class="tabbar" aria-label="Repositorios abiertos">
    <span class="logo"><Logo variant="mono" size={18} /></span>
    {#each tabs.list as t, i (t.id)}
      <div
        class="tab"
        class:active={t.id === tabs.active}
        class:dragging={dragging === t.id}
        role="tab"
        tabindex="0"
        aria-selected={t.id === tabs.active}
        title={t.path}
        draggable="true"
        ondragstart={() => (dragging = t.id)}
        ondragend={() => (dragging = null)}
        ondragover={(e) => e.preventDefault()}
        ondrop={() => dragging && moveTab(dragging, i)}
        onclick={() => activate(t.id)}
        onkeydown={(e) => e.key === 'Enter' && activate(t.id)}
        onauxclick={(e) => e.button === 1 && closeTab(t.id)}
      >
        <Icon name="branch" />
        <span class="name">{t.name}</span>
        <button
          class="close"
          title="Cerrar pestaña"
          onclick={(e) => (e.stopPropagation(), closeTab(t.id))}
        ><Icon name="x" /></button>
      </div>
    {/each}
    <button class="add" title="Abrir otro repositorio" onclick={addMenu}>+</button>
    {#if updates.info?.available}
      <button class="update" title="Ver novedades y actualizar" onclick={() => (updates.open = true)}>
        <Icon name="up" /> Nueva versión {updates.info.latest}
      </button>
    {/if}
    <button class="theme" title="Tema" onclick={themeMenu}><Icon name={isLight() ? 'sun' : 'moon'} /></button>
    <button class="about" title="Acerca de Hiedra" onclick={() => (aboutOpen = true)}><Icon name="info" /></button>
  </nav>

  {#if !tabs.ready}
    <p class="loading">Cargando…</p>
  {:else if tabs.active}
    {#key tabs.active}
      <RepoView id={tabs.active} />
    {/key}
  {:else}
    <Welcome />
  {/if}

  {#if aboutOpen}
    <About onclose={() => (aboutOpen = false)} />
  {/if}
  {#if updates.open && updates.info}
    <UpdateDialog />
  {/if}
  <ConfirmDialog />
  <ContextMenu />
  <Toasts />
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    height: 100vh;
  }
  .tabbar {
    display: flex;
    align-items: flex-end;
    gap: 2px;
    height: 34px;
    padding: 0 8px;
    background: var(--bg);
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
    overflow-x: auto;
    overflow-y: hidden;
  }
  .logo {
    display: flex;
    align-self: center;
    color: var(--brand);
    margin-right: 8px;
  }
  .tab {
    display: flex;
    align-items: center;
    gap: 6px;
    max-width: 220px;
    height: 28px;
    padding: 0 6px 0 10px;
    border: 1px solid transparent;
    border-bottom: none;
    border-radius: 6px 6px 0 0;
    color: var(--fg-dim);
    font-size: 12.5px;
    cursor: pointer;
    flex-shrink: 0;
  }
  .tab:hover {
    background: var(--bg-hover);
  }
  .tab.active {
    background: var(--bg-raised);
    border-color: var(--border);
    color: var(--fg);
    font-weight: 600;
    margin-bottom: -1px;
    height: 29px;
  }
  .tab.dragging {
    opacity: 0.4;
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .close {
    display: grid;
    place-items: center;
    width: 18px;
    height: 18px;
    border: none;
    border-radius: 3px;
    background: none;
    color: var(--fg-faint);
    cursor: pointer;
  }
  .close:hover {
    background: var(--bg-selected);
    color: var(--fg);
  }
  .add {
    align-self: center;
    width: 24px;
    height: 24px;
    margin-left: 4px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: none;
    color: var(--fg-dim);
    font-size: 16px;
    line-height: 1;
    cursor: pointer;
  }
  .add:hover {
    color: var(--fg);
    border-color: var(--accent);
  }
  .theme,
  .about {
    display: grid;
    place-items: center;
    align-self: center;
    width: 26px;
    height: 24px;
    border: none;
    border-radius: 4px;
    background: none;
    color: var(--fg-dim);
    cursor: pointer;
    flex-shrink: 0;
  }
  .theme {
    margin-left: auto;
  }
  .update {
    display: flex;
    align-items: center;
    gap: 5px;
    align-self: center;
    margin-left: auto;
    height: 22px;
    padding: 0 10px;
    border: 1px solid var(--brand);
    border-radius: 11px;
    background: color-mix(in srgb, var(--brand) 14%, transparent);
    color: var(--fg);
    font-size: 11.5px;
    white-space: nowrap;
    cursor: pointer;
    flex-shrink: 0;
  }
  .update:hover {
    background: color-mix(in srgb, var(--brand) 26%, transparent);
  }
  .update + .theme {
    margin-left: 6px;
  }
  .theme:hover,
  .about:hover {
    background: var(--bg-hover);
    color: var(--fg);
  }
  .loading {
    padding: 24px;
    color: var(--fg-dim);
  }
</style>
