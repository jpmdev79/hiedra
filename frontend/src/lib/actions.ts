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

// --- stash ---------------------------------------------------------------

export async function stashChanges(hasUntracked: boolean) {
  const r = await confirm({
    title: 'Guardar cambios en un stash',
    message:
      'Guarda tus cambios sin commitear (en stage y sin stage) en un stash y deja el working tree limpio. Podrás recuperarlos luego con «Aplicar» o «Pop».',
    action: 'Stash',
    danger: false,
    input: { label: 'Mensaje (opcional)', value: '', placeholder: 'p. ej. trabajo a medias en el login', optional: true },
    checkbox: { label: 'Incluir ficheros sin seguimiento (nuevos)', checked: hasUntracked },
    preview: (msg, untracked) => api.stashPlan(msg, untracked).then((c) => [c]),
  })
  if (r && (await run(() => api.stash(r.value, r.checked)))) notify('info', 'Cambios guardados en un stash.')
}

export async function stashApply(hash: string) {
  if (await run(() => api.stashApply(hash))) notify('info', 'Stash aplicado (se conserva en la lista).')
}

export async function stashPop(hash: string) {
  if (await run(() => api.stashPop(hash))) notify('info', 'Stash aplicado y eliminado.')
}

export async function stashDrop(hash: string, label: string) {
  const ok = await confirm({
    title: 'Borrar stash',
    message: `Se borrará el stash «${label}». Sus cambios solo se podrían recuperar con herramientas avanzadas (git fsck).`,
    action: 'Borrar',
    commands: [await api.stashDropPlan(hash)],
  })
  if (ok) await run(() => api.stashDrop(hash))
}

// --- commits ---------------------------------------------------------------

export async function cherryPick(hash: string, label: string, current: string) {
  if (await run(() => api.cherryPick(hash))) notify('info', `Commit ${label} aplicado sobre ${current}.`)
}

export async function revertCommit(hash: string, label: string) {
  if (await run(() => api.revert(hash))) notify('info', `Creado un commit que deshace ${label}.`)
}

const resetModes = [
  { value: 'soft', label: 'Soft', hint: 'Mueve la rama. Los cambios de los commits deshechos quedan en stage, listos para volver a commitear.' },
  { value: 'mixed', label: 'Mixed', hint: 'Mueve la rama. Los cambios quedan en tus ficheros, sin stage.' },
  { value: 'hard', label: 'Hard', hint: 'Mueve la rama y DESCARTA esos cambios y cualquier cambio sin commitear. No se puede deshacer desde la app.' },
]

export async function resetTo(hash: string, label: string, current: string) {
  const r = await confirm({
    title: `Reset de ${current || 'HEAD'} a ${label}`,
    message: `${current || 'HEAD'} pasará a apuntar a ${label}; los commits posteriores dejarán de estar en la rama (seguirán en el reflog un tiempo).`,
    action: 'Reset',
    choice: { label: 'Qué hacer con los cambios', value: 'mixed', options: resetModes },
    preview: (_v, _c, mode) => api.resetPlan(mode as api.ResetMode, hash).then((c) => [c]),
  })
  if (r && (await run(() => api.reset(r.choice as api.ResetMode, hash)))) notify('info', `${current || 'HEAD'} ahora apunta a ${label}.`)
}

// --- tags --------------------------------------------------------------------

export async function createTag(hash: string, label: string) {
  const r = await confirm({
    title: 'Crear tag',
    message: `Etiqueta fija en ${label}, normalmente para marcar versiones. Un tag anotado guarda además autor, fecha y mensaje (recomendado para releases).`,
    action: 'Crear tag',
    danger: false,
    input: { label: 'Nombre', value: '', placeholder: 'v1.0.0' },
    checkbox: { label: 'Anotado', checked: true },
    extra: { label: 'Mensaje', placeholder: 'Por defecto, el nombre del tag' },
    preview: (name, annotated, _ch, msg) => api.tagPlan(name || '<nombre>', hash, msg, annotated).then((c) => [c]),
  })
  if (r && r.value && (await run(() => api.createTag(r.value, hash, r.extra, r.checked)))) {
    notify('info', `Tag ${r.value} creado. Recuerda que los tags no se suben con Push: usa «Push del tag».`)
  }
}

export async function deleteTag(name: string) {
  const ok = await confirm({
    title: 'Borrar tag',
    message: `Se borrará el tag local ${name}. Si ya lo subiste, seguirá existiendo en el remoto.`,
    action: 'Borrar',
    commands: [await api.deleteTagPlan(name)],
  })
  if (ok) await run(() => api.deleteTag(name))
}

export async function pushTag(name: string, remotes: string[]) {
  if (!remotes.length) return notify('error', 'Este repositorio no tiene remotos configurados.')
  const r = await confirm({
    title: 'Push del tag',
    message: `Sube el tag ${name} al remoto. Los tags no viajan con el push normal de ramas.`,
    action: 'Push',
    danger: false,
    choice: { label: 'Remoto', value: remotes.includes('origin') ? 'origin' : remotes[0], options: remotes.map((x) => ({ value: x, label: x })) },
    preview: (_v, _c, rem) => api.pushTagPlan(rem, name).then((c) => [c]),
  })
  if (r && (await run(() => api.pushTag(r.choice, name)))) notify('info', `Tag ${name} subido a ${r.choice}.`)
}
