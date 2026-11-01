// Global error/info toasts for operations started outside a panel that can
// show its own errors (context menus, the sidebar, the operation banner).

export interface Toast {
  id: number
  kind: 'error' | 'info'
  text: string
}

export const toasts = $state<{ list: Toast[] }>({ list: [] })
let nextId = 1

export function notify(kind: Toast['kind'], text: string) {
  const id = nextId++
  toasts.list.push({ id, kind, text: text.replace(/^Error: /, '') })
  if (kind === 'info') setTimeout(() => dismiss(id), 4000)
}

export function dismiss(id: number) {
  toasts.list = toasts.list.filter((t) => t.id !== id)
}

// run executes fn and reports failures as a toast. Returns whether it worked.
export async function run(fn: () => Promise<unknown>): Promise<boolean> {
  try {
    await fn()
    return true
  } catch (e) {
    notify('error', String(e))
    return false
  }
}
