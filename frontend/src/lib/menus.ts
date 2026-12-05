// Context menu entries for branches, remote branches, tags and commits.
import type { History } from './api'
import * as act from './actions'
import { shortHash } from './format'
import { t } from './i18n.svelte'
import type { MenuItem } from './menu.svelte'

export function branchItems(h: History, name: string): MenuItem[] {
  const current = h.head.branch
  const isCurrent = name === current
  const target = h.branches?.find((b) => b.name === name)?.target ?? name
  return [
    { label: `Checkout ${name}`, action: () => act.checkout(name), disabled: isCurrent },
    { separator: true },
    {
      label: t('Merge {name} into {target}', { name, target: current || 'HEAD' }),
      action: () => act.merge(name, name),
      disabled: isCurrent,
    },
    {
      label: t('Rebase {current} onto {name}', { current, name }),
      action: () => act.rebase(name, name, current),
      disabled: isCurrent || !current,
    },
    { separator: true },
    { label: t('Create branch here…'), action: () => act.createBranch(target, name) },
    { label: t('Rename…'), action: () => act.renameBranch(name) },
    { label: t('Delete {name}', { name }), action: () => act.deleteBranch(name), danger: true, disabled: isCurrent },
  ]
}

export function remoteItems(h: History, remoteRef: string): MenuItem[] {
  const local = remoteRef.slice(remoteRef.indexOf('/') + 1)
  const exists = !!h.branches?.some((b) => b.name === local)
  return [
    {
      label: t('Check out as local branch {name}', { name: local }),
      action: () => act.trackRemote(remoteRef),
      disabled: exists,
      hint: exists ? t('already exists') : undefined,
    },
    {
      label: t('Merge {name} into {target}', { name: remoteRef, target: h.head.branch || 'HEAD' }),
      action: () => act.merge(remoteRef, remoteRef),
    },
  ]
}

export function commitItems(h: History, hash: string): MenuItem[] {
  const current = h.head.branch
  const short = shortHash(hash)
  const isHead = hash === h.head.hash
  return [
    { label: t('Check out this commit'), hint: t('detached HEAD'), action: () => act.checkoutDetached(hash), disabled: isHead && !current },
    { label: t('Create branch here…'), action: () => act.createBranch(hash, short) },
    { separator: true },
    { label: t('Merge {name} into {target}', { name: short, target: current || 'HEAD' }), action: () => act.merge(hash, short), disabled: isHead },
    { label: t('Rebase {current} onto {name}', { current, name: short }), action: () => act.rebase(hash, short, current), disabled: isHead || !current },
    { separator: true },
    { label: t('Cherry-pick onto {target}', { target: current || 'HEAD' }), hint: t('copies the commit'), action: () => act.cherryPick(hash, short, current || 'HEAD'), disabled: isHead },
    { label: 'Revert', hint: t('commit that undoes it'), action: () => act.revertCommit(hash, short) },
    { label: t('Reset {branch} to this commit…', { branch: current || 'HEAD' }), action: () => act.resetTo(hash, short, current), danger: true, disabled: isHead },
    { separator: true },
    { label: t('Create tag here…'), action: () => act.createTag(hash, short) },
    { label: t('Copy SHA'), hint: short, action: () => navigator.clipboard.writeText(hash) },
  ]
}

export function tagItems(h: History, name: string): MenuItem[] {
  return [
    { label: t('Push tag {name}', { name }), action: () => act.pushTag(name, h.remotes ?? []), disabled: !h.remotes?.length },
    { label: t('Delete tag {name}', { name }), action: () => act.deleteTag(name), danger: true },
  ]
}

export function stashItems(hash: string, label: string): MenuItem[] {
  return [
    { label: t('Apply'), hint: t('keeps the stash'), action: () => act.stashApply(hash) },
    { label: 'Pop', hint: t('applies and deletes it'), action: () => act.stashPop(hash) },
    { separator: true },
    { label: t('Delete stash'), action: () => act.stashDrop(hash, label), danger: true },
  ]
}

// Menu for a graph row: the commit itself plus any branches pointing at it.
export function rowItems(h: History, hash: string): MenuItem[] {
  const items: MenuItem[] = []
  for (const r of h.refs ?? []) {
    if (r.target !== hash) continue
    if (r.kind === 'branch') items.push(...branchItems(h, r.name), { separator: true })
    if (r.kind === 'remote') items.push(...remoteItems(h, r.name), { separator: true })
    if (r.kind === 'tag') items.push(...tagItems(h, r.name), { separator: true })
  }
  // Branch entries already offer "create branch here".
  const commit = commitItems(h, hash).filter((i) => !(items.length && i.label === t('Create branch here…')))
  return [...items, ...commit]
}
