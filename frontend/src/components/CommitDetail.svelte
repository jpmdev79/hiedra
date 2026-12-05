<script lang="ts">
  import { commitDetail, fileDiff, type CommitDetail, type FileChange } from '../lib/api'
  import { fullDate, shortHash } from '../lib/format'
  import DiffView from './DiffView.svelte'
  import Icon from './Icon.svelte'
  import { openMenu } from '../lib/menu.svelte'
  import { t, tn } from '../lib/i18n.svelte'

  let { hash, onselect, onhistory }: {
    hash: string
    onselect: (hash: string) => void
    onhistory: (path: string, hash: string) => void // open the file history view at this commit
  } = $props()

  let detail = $state<CommitDetail | null>(null)
  let error = $state('')
  let file = $state<FileChange | null>(null)
  let diff = $state<string | null>(null)

  // Requests can resolve out of order when the user scrolls through commits
  // quickly; only the latest one may write state.
  let seq = 0
  let fileSeq = 0

  $effect(() => {
    const id = ++seq
    const h = hash
    error = ''
    file = null
    diff = null
    commitDetail(h)
      .then((d) => {
        if (id !== seq) return
        detail = d
        if (d.files?.length) openFile(d.files[0])
      })
      .catch((e) => id === seq && (error = String(e)))
  })

  function openFile(f: FileChange) {
    const id = ++fileSeq
    file = f
    diff = null
    fileDiff(hash, f.path, f.oldPath)
      .then((d) => id === fileSeq && (diff = d))
      .catch((e) => id === fileSeq && (diff = String(e)))
  }

  // English labels, translated where shown.
  const statusLabel: Record<string, string> = {
    A: 'Added', M: 'Modified', D: 'Deleted', R: 'Renamed', C: 'Copied', T: 'Type changed',
  }
</script>

<div class="detail">
  {#if error}
    <p class="error">{error}</p>
  {:else if detail}
    <section class="info">
      <h2>{detail.subject}</h2>
      {#if detail.body}<pre class="body">{detail.body}</pre>{/if}
      <dl>
        <dt>{t('Author')}</dt>
        <dd>{detail.authorName} &lt;{detail.authorEmail}&gt; · {fullDate(detail.authorTime)}</dd>
        {#if detail.committerName !== detail.authorName || detail.commitTime !== detail.authorTime}
          <dt>Commit</dt>
          <dd>{detail.committerName} · {fullDate(detail.commitTime)}</dd>
        {/if}
        <dt>SHA</dt>
        <dd>
          <code>{detail.hash}</code>
          <button class="link" onclick={() => navigator.clipboard.writeText(detail!.hash)} title={t('Copy')}><Icon name="copy" /></button>
        </dd>
        {#if detail.parents.length}
          <dt>{detail.parents.length > 1 ? t('Parents') : t('Parent')}</dt>
          <dd>
            {#each detail.parents as p}
              <button class="link mono" onclick={() => onselect(p)}>{shortHash(p)}</button>
            {/each}
          </dd>
        {/if}
      </dl>
      {#if detail.parents.length > 1}
        <p class="note">{t('Merge: changes are shown against the first parent.')}</p>
      {/if}
    </section>

    <section class="files">
      <h3>{tn(detail.files?.length ?? 0, '{n} file changed', '{n} files changed')}</h3>
      <ul>
        {#each detail.files ?? [] as f}
          <li>
            <button
              class:active={file?.path === f.path}
              onclick={() => openFile(f)}
              oncontextmenu={(e) => openMenu(e, [{ label: t('View file history'), action: () => onhistory(f.path, hash) }])}
              title={statusLabel[f.status] ? t(statusLabel[f.status]) : f.status}
            >
              <span class="status s-{f.status}">{f.status}</span>
              <span class="path">
                {#if f.oldPath}<span class="old">{f.oldPath} →</span>{/if}
                {f.path}
              </span>
            </button>
          </li>
        {/each}
      </ul>
    </section>

    <section class="diff">
      {#if file}
        <div class="diff-title">
          <span>{file.path}</span>
          <button class="link history" onclick={() => onhistory(file!.path, hash)} title={t('View all commits of this file')}>
            <Icon name="history" /> {t('History')}
          </button>
        </div>
        {#if diff === null}
          <p class="dim">{t('Loading…')}</p>
        {:else}
          <DiffView text={diff} />
        {/if}
      {/if}
    </section>
  {/if}
</div>

<style>
  .detail {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }
  section {
    padding: 12px 14px;
    border-bottom: 1px solid var(--border);
  }
  h2 {
    margin: 0 0 8px;
    font-size: 15px;
    font-weight: 600;
  }
  h3 {
    margin: 0 0 6px;
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--fg-dim);
    font-weight: 500;
  }
  .body {
    margin: 0 0 10px;
    white-space: pre-wrap;
    font-family: inherit;
    color: var(--fg-dim);
    max-height: 120px;
    overflow: auto;
  }
  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 3px 10px;
    margin: 0;
    font-size: 12px;
  }
  dt {
    color: var(--fg-dim);
  }
  dd {
    margin: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  code,
  .mono {
    font-family: var(--mono);
    font-size: 11.5px;
  }
  .link {
    background: none;
    border: none;
    color: var(--accent);
    cursor: pointer;
    padding: 0 4px 0 0;
  }
  .note {
    margin: 8px 0 0;
    font-size: 11px;
    color: var(--fg-dim);
  }
  .files {
    max-height: 30%;
    overflow-y: auto;
    flex-shrink: 0;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  li button {
    display: flex;
    gap: 8px;
    width: 100%;
    padding: 3px 6px;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--fg);
    font-size: 12.5px;
    text-align: left;
    cursor: pointer;
  }
  li button:hover {
    background: var(--bg-hover);
  }
  li button.active {
    background: var(--bg-selected);
  }
  .status {
    width: 14px;
    font-family: var(--mono);
    font-weight: 700;
    flex-shrink: 0;
  }
  .s-A { color: var(--add); }
  .s-D { color: var(--del); }
  .s-M { color: var(--mod); }
  .s-R, .s-C, .s-T { color: var(--accent); }
  .path {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .old {
    color: var(--fg-dim);
  }
  .diff {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    padding: 0;
    border-bottom: none;
  }
  .diff-title {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 6px 14px;
    font-family: var(--mono);
    font-size: 12px;
    background: var(--bg-raised);
    border-bottom: 1px solid var(--border);
  }
  .diff-title span {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .history {
    display: flex;
    align-items: center;
    gap: 4px;
    font-family: var(--sans);
    font-size: 11.5px;
    white-space: nowrap;
  }
  .dim {
    padding: 12px 14px;
    color: var(--fg-dim);
  }
  .error {
    padding: 14px;
    color: var(--del);
  }
</style>
