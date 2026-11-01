// View preferences remembered per machine (browser storage may be missing).
function load(key: string, fallback: boolean): boolean {
  try {
    const v = localStorage.getItem(`kraken.${key}`)
    return v === null ? fallback : v === '1'
  } catch {
    return fallback
  }
}

export const prefs = $state({ hideRemotes: load('hideRemotes', false) })

export function setHideRemotes(v: boolean) {
  prefs.hideRemotes = v
  try {
    localStorage.setItem('kraken.hideRemotes', v ? '1' : '0')
  } catch {}
}
