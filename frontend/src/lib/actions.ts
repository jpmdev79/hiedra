// Branch, merge and rebase operations shared by the graph's context menu,
// the sidebar and the operation banner. Each one confirms first when it is
// destructive or rewrites history, showing the exact git command.
import * as api from './api'
import { confirm } from './confirm.svelte'
import { notify, run } from './notify.svelte'
import { t } from './i18n.svelte'

const quote = (s: string) => (/^[\w@%+=:,./^~-]+$/.test(s) ? s : `'${s.replace(/'/g, `'\\''`)}'`)

export const checkout = (branch: string) => run(() => api.checkout(branch))

export const checkoutDetached = (hash: string) => run(() => api.checkoutDetached(hash))

export const trackRemote = (remoteRef: string) => run(() => api.trackRemote(remoteRef))

export async function createBranch(rev: string, revLabel: string) {
  const r = await confirm({
    title: t('Create branch'),
    message: t('New branch at {rev}.', { rev: revLabel }),
    action: t('Create branch'),
    danger: false,
    input: { label: t('Name'), value: '', placeholder: t('feature/my-branch') },
    checkbox: { label: t('Check out'), checked: true },
    preview: (name, co) => [
      co ? `git switch -c ${quote(name || t('<name>'))} ${rev}` : `git branch ${quote(name || t('<name>'))} ${rev}`,
    ],
  })
  if (r && r.value) await run(() => api.createBranch(r.value, rev, r.checked))
}

export async function renameBranch(name: string) {
  const r = await confirm({
    title: t('Rename branch'),
    message: t('New name for {name}.', { name }),
    action: t('Rename'),
    danger: false,
    input: { label: t('Name'), value: name },
    preview: (to) => [`git branch -m ${quote(name)} ${quote(to || t('<name>'))}`],
  })
  if (r && r.value && r.value !== name) await run(() => api.renameBranch(name, r.value))
}

export async function deleteBranch(name: string) {
  const ok = await confirm({
    title: t('Delete branch'),
    message: t('The local branch {name} will be deleted. If it has commits not merged into another branch, git will refuse.', { name }),
    action: t('Delete'),
    commands: [await api.deleteBranchPlan(name, false)],
  })
  if (!ok) return
  try {
    await api.deleteBranch(name, false)
  } catch (e) {
    if (!String(e).includes('not fully merged')) return notify('error', String(e))
    const force = await confirm({
      title: t('The branch has unmerged commits'),
      message: t('{name} has commits that are not on any other branch. If you delete it, they can only be recovered from the reflog.', { name }),
      action: t('Delete anyway'),
      commands: [await api.deleteBranchPlan(name, true)],
    })
    if (force) await run(() => api.deleteBranch(name, true))
  }
}

export async function merge(rev: string, label: string) {
  if (await run(() => api.merge(rev))) notify('info', t('Merged {label}.', { label }))
}

export async function rebase(rev: string, label: string, current: string) {
  const ok = await confirm({
    title: 'Rebase',
    message: t(
      'The commits of {current} that are not in {label} will be rewritten and placed on top of it. If you have already pushed them, you will need to force push.',
      { current, label },
    ),
    action: 'Rebase',
    danger: false,
    commands: [await api.rebasePlan(rev)],
  })
  if (ok && (await run(() => api.rebase(rev)))) notify('info', t('{current} rebased onto {label}.', { current, label }))
}

export async function abortOp(kind: string) {
  const ok = await confirm({
    title: t('Abort {kind}', { kind }),
    message: t('The conflict resolution done so far will be discarded and the previous state restored.'),
    action: t('Abort'),
    commands: [await api.abortPlan()],
  })
  if (ok) await run(api.abort)
}

export const continueOp = () => run(api.continueOp)

// --- stash ---------------------------------------------------------------

export async function stashChanges(hasUntracked: boolean) {
  const r = await confirm({
    title: t('Stash changes'),
    message: t(
      'Saves your uncommitted changes (staged and unstaged) in a stash and leaves the working tree clean. You can get them back later with “Apply” or “Pop”.',
    ),
    action: 'Stash',
    danger: false,
    input: { label: t('Message (optional)'), value: '', placeholder: t('e.g. half-done work on the login'), optional: true },
    checkbox: { label: t('Include untracked (new) files'), checked: hasUntracked },
    preview: (msg, untracked) => api.stashPlan(msg, untracked).then((c) => [c]),
  })
  if (r && (await run(() => api.stash(r.value, r.checked)))) notify('info', t('Changes stashed.'))
}

export async function stashApply(hash: string) {
  if (await run(() => api.stashApply(hash))) notify('info', t('Stash applied (kept in the list).'))
}

export async function stashPop(hash: string) {
  if (await run(() => api.stashPop(hash))) notify('info', t('Stash applied and dropped.'))
}

export async function stashDrop(hash: string, label: string) {
  const ok = await confirm({
    title: t('Delete stash'),
    message: t('The stash “{label}” will be deleted. Its changes could only be recovered with advanced tools (git fsck).', { label }),
    action: t('Delete'),
    commands: [await api.stashDropPlan(hash)],
  })
  if (ok) await run(() => api.stashDrop(hash))
}

// --- commits ---------------------------------------------------------------

export async function cherryPick(hash: string, label: string, current: string) {
  if (await run(() => api.cherryPick(hash))) notify('info', t('Commit {label} applied onto {current}.', { label, current }))
}

export async function revertCommit(hash: string, label: string) {
  if (await run(() => api.revert(hash))) notify('info', t('Created a commit that reverts {label}.', { label }))
}

const resetModes = () => [
  { value: 'soft', label: 'Soft', hint: t('Moves the branch. The changes from the undone commits stay staged, ready to be committed again.') },
  { value: 'mixed', label: 'Mixed', hint: t('Moves the branch. The changes stay in your files, unstaged.') },
  { value: 'hard', label: 'Hard', hint: t('Moves the branch and DISCARDS those changes and any uncommitted change. This cannot be undone from the app.') },
]

export async function resetTo(hash: string, label: string, current: string) {
  const r = await confirm({
    title: t('Reset {branch} to {label}', { branch: current || 'HEAD', label }),
    message: t('{branch} will point to {label}; later commits will no longer be on the branch (they stay in the reflog for a while).', {
      branch: current || 'HEAD',
      label,
    }),
    action: 'Reset',
    choice: { label: t('What to do with the changes'), value: 'mixed', options: resetModes() },
    preview: (_v, _c, mode) => api.resetPlan(mode as api.ResetMode, hash).then((c) => [c]),
  })
  if (r && (await run(() => api.reset(r.choice as api.ResetMode, hash)))) notify('info', t('{branch} now points to {label}.', { branch: current || 'HEAD', label }))
}

// --- tags --------------------------------------------------------------------

export async function createTag(hash: string, label: string) {
  const r = await confirm({
    title: t('Create tag'),
    message: t(
      'A fixed label on {label}, usually to mark versions. An annotated tag also stores author, date and message (recommended for releases).',
      { label },
    ),
    action: t('Create tag'),
    danger: false,
    input: { label: t('Name'), value: '', placeholder: 'v1.0.0' },
    checkbox: { label: t('Annotated'), checked: true },
    extra: { label: t('Message'), placeholder: t('Defaults to the tag name') },
    preview: (name, annotated, _ch, msg) => api.tagPlan(name || t('<name>'), hash, msg, annotated).then((c) => [c]),
  })
  if (r && r.value && (await run(() => api.createTag(r.value, hash, r.extra, r.checked)))) {
    notify('info', t('Tag {name} created. Remember that tags are not sent by Push: use “Push tag”.', { name: r.value }))
  }
}

export async function deleteTag(name: string) {
  const ok = await confirm({
    title: t('Delete tag'),
    message: t('The local tag {name} will be deleted. If you already pushed it, it will still exist on the remote.', { name }),
    action: t('Delete'),
    commands: [await api.deleteTagPlan(name)],
  })
  if (ok) await run(() => api.deleteTag(name))
}

export async function pushTag(name: string, remotes: string[]) {
  if (!remotes.length) return notify('error', t('This repository has no remotes configured.'))
  const r = await confirm({
    title: t('Push tag'),
    message: t('Pushes the tag {name} to the remote. Tags do not travel with a normal branch push.', { name }),
    action: 'Push',
    danger: false,
    choice: { label: t('Remote'), value: remotes.includes('origin') ? 'origin' : remotes[0], options: remotes.map((x) => ({ value: x, label: x })) },
    preview: (_v, _c, rem) => api.pushTagPlan(rem, name).then((c) => [c]),
  })
  if (r && (await run(() => api.pushTag(r.choice, name)))) notify('info', t('Tag {name} pushed to {remote}.', { name, remote: r.choice }))
}
