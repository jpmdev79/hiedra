// Branch, merge and rebase operations shared by the graph's context menu,
// the sidebar and the operation banner. Each one confirms first when it is
// destructive or rewrites history, showing the exact git command.
import * as api from './api'
import { confirm } from './confirm.svelte'
import { notify, run } from './notify.svelte'

const quote = (s: string) => (/^[\w@%+=:,./^~-]+$/.test(s) ? s : `'${s.replace(/'/g, `'\\''`)}'`)

export const checkout = (branch: string) => run(() => api.checkout(branch))

export const checkoutDetached = (hash: string) => run(() => api.checkoutDetached(hash))

export const trackRemote = (remoteRef: string) => run(() => api.trackRemote(remoteRef))

export async function createBranch(rev: string, revLabel: string) {
  const r = await confirm({
    title: 'Crear rama',
    message: `Nueva rama en ${revLabel}.`,
    action: 'Crear rama',
    danger: false,
    input: { label: 'Nombre', value: '', placeholder: 'feature/mi-rama' },
    checkbox: { label: 'Hacer checkout', checked: true },
    preview: (name, co) => [
      co ? `git switch -c ${quote(name || '<nombre>')} ${rev}` : `git branch ${quote(name || '<nombre>')} ${rev}`,
    ],
  })
  if (r && r.value) await run(() => api.createBranch(r.value, rev, r.checked))
}

export async function renameBranch(name: string) {
  const r = await confirm({
    title: 'Renombrar rama',
    message: `Nuevo nombre para ${name}.`,
    action: 'Renombrar',
    danger: false,
    input: { label: 'Nombre', value: name },
    preview: (to) => [`git branch -m ${quote(name)} ${quote(to || '<nombre>')}`],
  })
  if (r && r.value && r.value !== name) await run(() => api.renameBranch(name, r.value))
}

export async function deleteBranch(name: string) {
  const ok = await confirm({
    title: 'Borrar rama',
    message: `Se borrará la rama local ${name}. Si tiene commits sin integrar en otra rama, git se negará.`,
    action: 'Borrar',
    commands: [await api.deleteBranchPlan(name, false)],
  })
  if (!ok) return
  try {
    await api.deleteBranch(name, false)
  } catch (e) {
    if (!String(e).includes('not fully merged')) return notify('error', String(e))
    const force = await confirm({
      title: 'La rama tiene commits sin integrar',
      message: `${name} contiene commits que no están en ninguna otra rama. Si la borras, solo se podrán recuperar desde el reflog.`,
      action: 'Borrar de todos modos',
      commands: [await api.deleteBranchPlan(name, true)],
    })
    if (force) await run(() => api.deleteBranch(name, true))
  }
}

export async function merge(rev: string, label: string) {
  if (await run(() => api.merge(rev))) notify('info', `Merge de ${label} completado.`)
}

export async function rebase(rev: string, label: string, current: string) {
  const ok = await confirm({
    title: 'Rebase',
    message: `Se reescribirán los commits de ${current} que no están en ${label}, poniéndolos encima. Si ya los has publicado, tendrás que hacer force push.`,
    action: 'Rebase',
    danger: false,
    commands: [await api.rebasePlan(rev)],
  })
  if (ok && (await run(() => api.rebase(rev)))) notify('info', `${current} rebasada sobre ${label}.`)
}

export async function abortOp(kind: string) {
  const ok = await confirm({
    title: `Abortar ${kind}`,
    message: 'Se descartará la resolución de conflictos hecha hasta ahora y se volverá al estado anterior.',
    action: 'Abortar',
    commands: [await api.abortPlan()],
  })
  if (ok) await run(api.abort)
}

export const continueOp = () => run(api.continueOp)
