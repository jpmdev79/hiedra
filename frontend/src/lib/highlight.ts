// Syntax highlighting for the UI. The work happens in a worker so large
// files don't freeze the window; if the worker can't start, it runs here.
import type { Tok } from './hlcore'
export type { Tok } from './hlcore'
export { langFor } from './lang'

type Pending = (r: Tok[][][] | null) => void

let worker: Worker | null = null
let broken = false
let nextId = 0
const pending = new Map<number, Pending>()

function startWorker(): Worker | null {
  if (worker || broken) return worker
  try {
    worker = new Worker(new URL('./highlight.worker.ts', import.meta.url), { type: 'module' })
    worker.onmessage = (e: MessageEvent<{ id: number; result: Tok[][][] | null; error?: string }>) => {
      if (e.data.error) console.warn('highlight:', e.data.error)
      pending.get(e.data.id)?.(e.data.result)
      pending.delete(e.data.id)
    }
    worker.onerror = (e) => {
      // The worker failed to load: finish what it had in hand without
      // colours and run later requests on this thread.
      console.warn('highlight worker unavailable:', e.message)
      broken = true
      worker = null
      for (const done of pending.values()) done(null)
      pending.clear()
    }
  } catch {
    broken = true
  }
  return worker
}

// Small results are cached: the same diff is often shown again (switching
// commits back and forth, re-renders after a refresh).
const cache = new Map<string, Tok[][][] | null>()
const CACHE_ITEMS = 64
const CACHE_KEY_MAX = 64 * 1024

// Highlights each code string as lang; resolves to null (show plain text)
// for unknown languages, oversized input or any failure.
export function highlight(lang: string | null, codes: string[]): Promise<Tok[][][] | null> {
  if (!lang) return Promise.resolve(null)
  const key = lang + '\0' + codes.join('\0\0')
  const small = key.length <= CACHE_KEY_MAX
  if (small && cache.has(key)) return Promise.resolve(cache.get(key)!)
  const remember = (r: Tok[][][] | null) => {
    if (small) {
      if (cache.size >= CACHE_ITEMS) cache.delete(cache.keys().next().value!)
      cache.set(key, r)
    }
    return r
  }
  const w = startWorker()
  if (!w) {
    return import('./hlcore')
      .then((m) => m.tokenize(lang, codes))
      .catch(() => null)
      .then(remember)
  }
  return new Promise<Tok[][][] | null>((resolve) => {
    const id = ++nextId
    pending.set(id, resolve)
    w.postMessage({ id, lang, codes })
  }).then(remember)
}
