<script lang="ts">
  import { recents, openRepo, pickAndOpen, forgetRecent, type Recent } from '../lib/tabs.svelte'
  import { relativeDate } from '../lib/format'
  import { t } from '../lib/i18n.svelte'
  import Icon from './Icon.svelte'
  import Logo from './Logo.svelte'

  let list = $state<Recent[]>([])
  $effect(() => {
    recents().then((r) => (list = r))
  })

  async function forget(r: Recent) {
    await forgetRecent(r.path)
    list = list.filter((x) => x.path !== r.path)
  }
</script>

<div class="welcome">
  <div class="card">
    <div class="logo"><Logo size={64} /></div>
    <h1>Hiedra</h1>
    <p>{t('Open a git repository to see its history.')}</p>
    <button class="primary" onclick={pickAndOpen}>{t('Open folder…')}</button>

    {#if list.length}
      <h2>{t('Recent')}</h2>
      <ul>
        {#each list as r (r.path)}
          <li>
            <button class="recent" onclick={() => openRepo(r.path)}>
              <span class="name">{r.name}</span>
              <span class="path">{r.path}</span>
              <span class="when">{relativeDate(r.opened)}</span>
            </button>
            <button class="forget" title={t('Remove from recent')} onclick={() => forget(r)}><Icon name="x" /></button>
          </li>
        {/each}
      </ul>
    {/if}
  </div>
</div>

<style>
  .welcome {
    flex: 1;
    display: grid;
    place-items: center;
    overflow: auto;
  }
  .card {
    width: min(560px, calc(100vw - 32px));
    text-align: center;
  }
  .logo {
    color: var(--brand);
    display: flex;
    justify-content: center;
  }
  h1 {
    margin: 8px 0 4px;
    font-size: 22px;
  }
  p {
    margin: 0 0 18px;
    color: var(--fg-dim);
  }
  .primary {
    padding: 8px 18px;
    border-radius: 5px;
    border: none;
    background: var(--accent);
    color: var(--on-accent);
    font-weight: 600;
    cursor: pointer;
  }
  h2 {
    margin: 28px 0 8px;
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--fg-dim);
    text-align: left;
    font-weight: 500;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
    text-align: left;
  }
  li {
    display: flex;
    align-items: center;
    border-radius: 5px;
  }
  li:hover {
    background: var(--bg-hover);
  }
  .recent {
    flex: 1;
    min-width: 0;
    display: grid;
    grid-template-columns: auto 1fr auto;
    gap: 10px;
    align-items: baseline;
    padding: 7px 10px;
    border: none;
    background: none;
    color: var(--fg);
    text-align: left;
    cursor: pointer;
  }
  .name {
    font-weight: 600;
  }
  .path {
    color: var(--fg-faint);
    font-family: var(--mono);
    font-size: 11.5px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .when {
    color: var(--fg-dim);
    font-size: 11.5px;
  }
  .forget {
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    margin-right: 6px;
    border: none;
    border-radius: 4px;
    background: none;
    color: var(--fg-faint);
    cursor: pointer;
    opacity: 0;
  }
  li:hover .forget {
    opacity: 1;
  }
</style>
