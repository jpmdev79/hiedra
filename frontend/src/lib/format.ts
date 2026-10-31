// Lane colours, indexed by Row.color modulo length.
export const palette = [
  '#3fb6ff', '#ff6b9a', '#7ee081', '#ffb347',
  '#b48cff', '#3fe0d0', '#ff7a59', '#e6d35a',
]

export const laneColor = (i: number) => palette[i % palette.length]

const dateFmt = new Intl.DateTimeFormat('es', {
  day: '2-digit', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit',
})
const relFmt = new Intl.RelativeTimeFormat('es', { numeric: 'auto' })

export const fullDate = (unix: number) => dateFmt.format(unix * 1000)

export function relativeDate(unix: number): string {
  const secs = unix - Date.now() / 1000
  const steps: [Intl.RelativeTimeFormatUnit, number][] = [
    ['year', 31536000], ['month', 2592000], ['week', 604800],
    ['day', 86400], ['hour', 3600], ['minute', 60],
  ]
  for (const [unit, size] of steps) {
    if (Math.abs(secs) >= size) return relFmt.format(Math.round(secs / size), unit)
  }
  return relFmt.format(0, 'second')
}

export const shortHash = (h: string) => h.slice(0, 7)
