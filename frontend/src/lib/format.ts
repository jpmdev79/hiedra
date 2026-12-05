import { isLight } from './prefs.svelte'
import { i18n } from './i18n.svelte'

// Lane colours, indexed by Row.color modulo length; darker shades on light backgrounds.
const darkPalette = [
  '#3fb6ff', '#ff6b9a', '#7ee081', '#ffb347',
  '#b48cff', '#3fe0d0', '#ff7a59', '#e6d35a',
]
const lightPalette = [
  '#0969da', '#d0367a', '#1a7f37', '#c26a00',
  '#8250df', '#0f8b8d', '#d4471f', '#9a7d00',
]

export function laneColor(i: number) {
  const p = isLight() ? lightPalette : darkPalette
  return p[i % p.length]
}

// Formatters for the interface language, made once per language.
const fmts: Record<string, { date: Intl.DateTimeFormat; rel: Intl.RelativeTimeFormat; time: Intl.DateTimeFormat }> = {}
function fmt() {
  return (fmts[i18n.lang] ??= {
    date: new Intl.DateTimeFormat(i18n.lang, {
      day: '2-digit', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit',
    }),
    rel: new Intl.RelativeTimeFormat(i18n.lang, { numeric: 'auto' }),
    time: new Intl.DateTimeFormat(i18n.lang, { hour: '2-digit', minute: '2-digit', second: '2-digit' }),
  })
}

export const fullDate = (unix: number) => fmt().date.format(unix * 1000)

// Time of day with seconds, from milliseconds.
export const clockTime = (ms: number) => fmt().time.format(ms)

export function relativeDate(unix: number): string {
  const secs = unix - Date.now() / 1000
  const steps: [Intl.RelativeTimeFormatUnit, number][] = [
    ['year', 31536000], ['month', 2592000], ['week', 604800],
    ['day', 86400], ['hour', 3600], ['minute', 60],
  ]
  for (const [unit, size] of steps) {
    if (Math.abs(secs) >= size) return fmt().rel.format(Math.round(secs / size), unit)
  }
  return fmt().rel.format(0, 'second')
}

export const shortHash = (h: string) => h.slice(0, 7)
