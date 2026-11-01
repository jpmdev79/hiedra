// A single app-wide dialog that shows the exact git commands an operation
// will run before running them. It can also ask for a value (e.g. a branch
// name), in which case the commands are previewed live as the user types.

export interface ConfirmRequest {
  title: string
  message: string
  action: string // confirm button label
  danger?: boolean // red confirm button (default true)
  commands?: string[]
  // Optional text input; preview() re-renders the commands from it.
  input?: { label: string; value: string; placeholder?: string }
  checkbox?: { label: string; checked: boolean }
  preview?: (value: string, checked: boolean) => string[]
}

export interface ConfirmResult {
  value: string
  checked: boolean
}

export const dialog = $state<{
  req: ConfirmRequest | null
  value: string
  checked: boolean
  resolve: ((r: ConfirmResult | false) => void) | null
}>({ req: null, value: '', checked: false, resolve: null })

export function confirm(req: ConfirmRequest): Promise<ConfirmResult | false> {
  dialog.resolve?.(false) // a newer request replaces any pending one
  return new Promise((resolve) => {
    dialog.req = req
    dialog.value = req.input?.value ?? ''
    dialog.checked = req.checkbox?.checked ?? false
    dialog.resolve = resolve
  })
}

export function answer(ok: boolean) {
  dialog.resolve?.(ok ? { value: dialog.value.trim(), checked: dialog.checked } : false)
  dialog.req = null
  dialog.resolve = null
}
