// Fetch, pull, push and publish. Every action that talks to a remote is
// confirmed first, showing the exact command the backend will run.
import * as api from './api'
import type { Branch, History, PullMode } from './api'
import { confirm } from './confirm.svelte'
import { notify } from './notify.svelte'

export const remote = $state({ busy: '' }) // name of the running action

const pullModes = [
  { value: 'ff-only', label: 'Solo fast-forward', hint: 'Avanza tu rama hasta la remota. Si has hecho commits que el remoto no tiene, no hace nada.' },
  { value: 'rebase', label: 'Rebase', hint: 'Pone tus commits locales encima de los remotos. Historial lineal; reescribe tus commits no subidos.' },
  { value: 'merge', label: 'Merge', hint: 'Si ambos lados tienen commits nuevos, crea un merge commit que los une.' },
]

// Extra guidance for failures that aren't about the repository itself.
export function explain(err: string): string {
  const e = err.toLowerCase()
  if (e.includes('could not read username') || e.includes('terminal prompts disabled') || e.includes('authentication failed')) {
    return (
      'Git necesita credenciales HTTPS y Hiedra no puede preguntarlas. Configura un credential helper, por ejemplo:\n' +
      '  • Windows (WSL): git config --global credential.helper "/mnt/c/Program Files/Git/mingw64/bin/git-credential-manager.exe"\n' +
      '  • Caché temporal: git config --global credential.helper "cache --timeout=3600"\n' +
      'y haz un fetch una vez desde la terminal para guardar el usuario/token.'
    )
  }
  if (e.includes('permission denied (publickey)') || e.includes('passphrase')) {
    return (
      'SSH no ha podido autenticar. Si tu clave tiene passphrase, cárgala en ssh-agent antes de abrir Hiedra:\n' +
      '  eval "$(ssh-agent -s)" && ssh-add\n' +
      'y lanza hiedra desde esa misma terminal. Comprueba también que la clave pública está en tu cuenta del servidor.'
    )
  }
  if (e.includes('host key verification failed')) {
    return 'El servidor SSH aún no es de confianza. Conéctate una vez desde la terminal (p. ej. ssh -T git@github.com) y acepta su huella.'
  }
  if (e.includes('could not resolve host') || e.includes('unable to access') || e.includes('timed out')) {
    return 'No se ha podido conectar con el servidor. Revisa tu conexión o la URL del remoto.'
  }
  if (e.includes('[rejected]') || e.includes('fetch first') || e.includes('non-fast-forward')) {
    return 'El remoto tiene commits que tú no tienes. Haz Pull primero para integrarlos y vuelve a hacer Push.'
  }
  return ''
}

async function exec(name: string, fn: () => Promise<unknown>): Promise<string | null> {
  remote.busy = name
  try {
    await fn()
    return null
  } catch (e) {
    return String(e).replace(/^Error: /, '')
  } finally {
    remote.busy = ''
  }
}

function fail(err: string) {
  const help = explain(err)
  notify('error', help ? `${err}\n\n${help}` : err)
}

const current = (h: History): Branch | undefined => h.branches?.find((b) => b.current)

export async function fetchAll() {
  const ok = await confirm({
    title: 'Fetch',
    message: 'Descarga los commits, ramas y tags nuevos de todos los remotos. No toca tus ramas locales ni tus ficheros; solo actualiza las ramas origin/*.',
    action: 'Fetch',
    danger: false,
    commands: [await api.fetchPlan()],
  })
  if (!ok) return
  const err = await exec('fetch', api.fetchAll)
  if (err) fail(err)
  else notify('info', 'Fetch completado.')
}

export async function pull(h: History, mode: PullMode = 'ff-only') {
  const b = current(h)
  if (!b) return notify('error', 'HEAD está separado: haz checkout de una rama para hacer pull.')
  if (!b.upstream) return notify('error', `${b.name} no tiene rama remota asociada. Usa Push para publicarla.`)
  const r = await confirm({
    title: 'Pull',
    message: `Descarga los commits nuevos de ${b.upstream} (un fetch) y los integra en ${b.name}, que sí cambia.`,
    action: 'Pull',
    danger: false,
    choice: { label: 'Cómo integrar', value: mode, options: pullModes },
    preview: (_v, _c, m) => api.pullPlan(m as PullMode).then((c) => [c]),
  })
  if (!r) return
  const err = await exec('pull', () => api.pull(r.choice as PullMode))
  if (!err) return notify('info', `${b.name} actualizada desde ${b.upstream}.`)
  if (/fast-forward/i.test(err) && r.choice === 'ff-only') {
    // Diverged: offer the two ways to integrate.
    const again = await confirm({
      title: 'Las ramas han divergido',
      message: `${b.name} y ${b.upstream} tienen commits que la otra no tiene, así que no se puede avanzar sin más. Elige cómo integrarlos:`,
      action: 'Pull',
      danger: false,
      choice: { label: 'Cómo integrar', value: 'rebase', options: pullModes.slice(1) },
      preview: (_v, _c, m) => api.pullPlan(m as PullMode).then((c) => [c]),
    })
    if (!again) return
    const err2 = await exec('pull', () => api.pull(again.choice as PullMode))
    if (err2) fail(err2)
    else notify('info', `${b.name} actualizada desde ${b.upstream}.`)
    return
  }
  fail(err)
}

export async function push(h: History) {
  const b = current(h)
  if (!b) return notify('error', 'HEAD está separado: haz checkout de una rama para hacer push.')
  let plan: string
  try {
    plan = await api.pushPlan()
  } catch (e) {
    if (String(e).includes('no-upstream')) return publish(h, b)
    return fail(String(e).replace(/^Error: /, ''))
  }
  const what = b.ahead
    ? `Sube ${b.ahead} commit${b.ahead === 1 ? '' : 's'} de ${b.name} a ${b.upstream}.`
    : `${b.name} no tiene commits nuevos respecto a ${b.upstream} (según el último fetch).`
  const ok = await confirm({
    title: 'Push',
    message: what + (b.behind ? ` Ojo: el remoto tiene ${b.behind} commit${b.behind === 1 ? '' : 's'} que no tienes; el push será rechazado hasta que hagas pull.` : ''),
    action: 'Push',
    danger: false,
    commands: [plan],
  })
  if (!ok) return
  const err = await exec('push', api.push)
  if (err) fail(err)
  else notify('info', `${b.name} subida a ${b.upstream}.`)
}

async function publish(h: History, b: Branch) {
  const remotes = h.remotes ?? []
  if (!remotes.length) {
    return notify('error', 'Este repositorio no tiene remotos configurados. Añade uno con: git remote add origin <url>')
  }
  const r = await confirm({
    title: 'Publicar rama',
    message: `${b.name} todavía no existe en ningún remoto. Se creará allí y quedará asociada, para que Pull, Push y los contadores ↑↓ funcionen.`,
    action: 'Publicar',
    danger: false,
    choice: { label: 'Remoto', value: remotes.includes('origin') ? 'origin' : remotes[0], options: remotes.map((r) => ({ value: r, label: r })) },
    preview: (_v, _c, rem) => api.publishPlan(rem).then((c) => [c]),
  })
  if (!r) return
  const err = await exec('push', () => api.publish(r.choice))
  if (err) fail(err)
  else notify('info', `${b.name} publicada en ${r.choice}.`)
}
