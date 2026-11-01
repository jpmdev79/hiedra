// Context menu entries for branches, remote branches, tags and commits.
import type { History } from './api'
import * as act from './actions'
import { shortHash } from './format'
import type { MenuItem } from './menu.svelte'

export function branchItems(h: History, name: string): MenuItem[] {
  const current = h.head.branch
  const isCurrent = name === current
  const target = h.branches?.find((b) => b.name === name)?.target ?? name
  return [
    { label: `Checkout ${name}`, action: () => act.checkout(name), disabled: isCurrent },
    { separator: true },
    {
      label: `Merge ${name} en ${current || 'HEAD'}`,
      action: () => act.merge(name, name),
      disabled: isCurrent,
    },
    {
      label: `Rebase ${current} sobre ${name}`,
      action: () => act.rebase(name, name, current),
      disabled: isCurrent || !current,
    },
    { separator: true },
    { label: 'Crear rama aquí…', action: () => act.createBranch(target, name) },
    { label: 'Renombrar…', action: () => act.renameBranch(name) },
    { label: `Borrar ${name}`, action: () => act.deleteBranch(name), danger: true, disabled: isCurrent },
  ]
}

export function remoteItems(h: History, remoteRef: string): MenuItem[] {
  const local = remoteRef.slice(remoteRef.indexOf('/') + 1)
  const exists = !!h.branches?.some((b) => b.name === local)
  return [
    {
      label: `Checkout como rama local ${local}`,
      action: () => act.trackRemote(remoteRef),
      disabled: exists,
      hint: exists ? 'ya existe' : undefined,
    },
    {
      label: `Merge ${remoteRef} en ${h.head.branch || 'HEAD'}`,
      action: () => act.merge(remoteRef, remoteRef),
    },
  ]
}

export function commitItems(h: History, hash: string): MenuItem[] {
  const current = h.head.branch
  const short = shortHash(hash)
  const isHead = hash === h.head.hash
  return [
    { label: 'Checkout de este commit', hint: 'HEAD separado', action: () => act.checkoutDetached(hash), disabled: isHead && !current },
    { label: 'Crear rama aquí…', action: () => act.createBranch(hash, short) },
    { separator: true },
    { label: `Merge ${short} en ${current || 'HEAD'}`, action: () => act.merge(hash, short), disabled: isHead },
    { label: `Rebase ${current} sobre ${short}`, action: () => act.rebase(hash, short, current), disabled: isHead || !current },
    { separator: true },
    { label: 'Copiar SHA', hint: short, action: () => navigator.clipboard.writeText(hash) },
  ]
}

// Menu for a graph row: the commit itself plus any branches pointing at it.
export function rowItems(h: History, hash: string): MenuItem[] {
  const items: MenuItem[] = []
  for (const r of h.refs ?? []) {
    if (r.target !== hash) continue
    if (r.kind === 'branch') items.push(...branchItems(h, r.name), { separator: true })
    if (r.kind === 'remote') items.push(...remoteItems(h, r.name), { separator: true })
  }
  // Branch entries already offer "create branch here".
  const commit = commitItems(h, hash).filter((i) => !(items.length && i.label === 'Crear rama aquí…'))
  return [...items, ...commit]
}
