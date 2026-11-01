// View preferences remembered per machine (browser storage may be missing).
function load(key: string, fallback: boolean): boolean {
  try {
    const v = localStorage.getItem(`kraken.${key}`)
    return v === null ? fallback : v === '1'
  } catch {
    return fallback
  }
}

function loadNum(key: string, fallback: number): number {
  try {
    const v = Number(localStorage.getItem(`kraken.${key}`))
    return Number.isFinite(v) && v > 0 ? v : fallback
  } catch {
    return fallback
  }
}

function save(key: string, v: string) {
  try {
    localStorage.setItem(`kraken.${key}`, v)
  } catch {}
}

export const prefs = $state({
  hideRemotes: load('hideRemotes', false),
  splitDiff: load('splitDiff', false),
  // Pane sizes in pixels.
  sidebar: loadNum('sidebar', 210),
  detail: loadNum('detail', 520),
  console: loadNum('console', 220),
})

export function setSplitDiff(v: boolean) {
  prefs.splitDiff = v
  save('splitDiff', v ? '1' : '0')
}

export function setSize(key: 'sidebar' | 'detail' | 'console', px: number) {
  prefs[key] = Math.round(px)
  save(key, String(prefs[key]))
}

export function setHideRemotes(v: boolean) {
  prefs.hideRemotes = v
  try {
    localStorage.setItem('kraken.hideRemotes', v ? '1' : '0')
  } catch {}
}
