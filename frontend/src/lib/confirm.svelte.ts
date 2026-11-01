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
  input?: { label: string; value: string; placeholder?: string; optional?: boolean }
  checkbox?: { label: string; checked: boolean }
  // Second text field, shown only while the checkbox is ticked.
  extra?: { label: string; placeholder?: string }
  // Optional single choice (e.g. pull mode), rendered as radio buttons.
  choice?: { label: string; value: string; options: { value: string; label: string; hint?: string }[] }
  // Commands for the current input; may ask the backend (async) so the
  // preview is exactly what will run.
  preview?: (value: string, checked: boolean, choice: string, extra: string) => string[] | Promise<string[]>
}

export interface ConfirmResult {
  value: string
  checked: boolean
  choice: string
  extra: string
}

export const dialog = $state<{
  req: ConfirmRequest | null
  value: string
  checked: boolean
  choice: string
  extra: string
  resolve: ((r: ConfirmResult | false) => void) | null
}>({ req: null, value: '', checked: false, choice: '', extra: '', resolve: null })

export function confirm(req: ConfirmRequest): Promise<ConfirmResult | false> {
  dialog.resolve?.(false) // a newer request replaces any pending one
  return new Promise((resolve) => {
    dialog.req = req
    dialog.value = req.input?.value ?? ''
    dialog.checked = req.checkbox?.checked ?? false
    dialog.choice = req.choice?.value ?? ''
    dialog.extra = ''
    dialog.resolve = resolve
  })
}

export function answer(ok: boolean) {
  dialog.resolve?.(ok ? { value: dialog.value.trim(), checked: dialog.checked, choice: dialog.choice, extra: dialog.extra.trim() } : false)
  dialog.req = null
  dialog.resolve = null
}
