// A single app-wide confirmation dialog that shows the exact git commands an
// operation will run before it runs them.

export interface ConfirmRequest {
  title: string
  message: string
  commands: string[]
  action: string // confirm button label
}

export const dialog = $state<{ req: ConfirmRequest | null; resolve: ((ok: boolean) => void) | null }>({
  req: null,
  resolve: null,
})

export function confirm(req: ConfirmRequest): Promise<boolean> {
  dialog.resolve?.(false) // a newer request replaces any pending one
  return new Promise((resolve) => {
    dialog.req = req
    dialog.resolve = resolve
  })
}

export function answer(ok: boolean) {
  dialog.resolve?.(ok)
  dialog.req = null
  dialog.resolve = null
}
