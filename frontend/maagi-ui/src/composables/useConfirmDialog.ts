import { reactive, readonly } from 'vue'

/**
 * In-app replacement for window.confirm / window.prompt. One host (ConfirmDialogHost, mounted
 * once in App.vue) serves every screen; callers await the answer:
 *
 *   if (!(await confirmDialog({ message: t('x.confirmDelete'), tone: 'danger' }))) return
 *   const url = await promptDialog({ message: t('x.signPrompt') })
 *
 * Native dialogs are blocked in some browsers and embedded views, look foreign to the app, and
 * cannot be translated or styled; never use them.
 */
export interface ConfirmDialogRequest {
  /** Already-localized question or statement. */
  message: string
  /** Optional already-localized title (defaults to a generic "Please confirm"). */
  title?: string
  /** Confirm button label (defaults to "Confirm", or "Delete" for the danger tone). */
  confirmLabel?: string
  cancelLabel?: string
  /** danger: a destructive action (red button). */
  tone?: 'default' | 'danger'
}

export interface PromptDialogRequest extends ConfirmDialogRequest {
  /** Label of the text field (defaults to the message only). */
  inputLabel?: string
  placeholder?: string
  initialValue?: string
  /** The answer must not be blank (default true). */
  required?: boolean
}

interface DialogState {
  open: boolean
  kind: 'confirm' | 'prompt'
  request: PromptDialogRequest
}

const state = reactive<DialogState>({ open: false, kind: 'confirm', request: { message: '' } })
let pending: ((answer: string | null) => void) | null = null

function ask(kind: DialogState['kind'], request: PromptDialogRequest): Promise<string | null> {
  // A second request while one is open answers the first as cancelled.
  if (pending) resolveDialog(null)
  state.kind = kind
  state.request = request
  state.open = true
  return new Promise(resolve => {
    pending = resolve
  })
}

/** Ask the user to confirm. Resolves true when they confirm, false when they cancel or close. */
export async function confirmDialog(request: ConfirmDialogRequest): Promise<boolean> {
  return (await ask('confirm', request)) !== null
}

/** Ask the user for a line of text. Resolves with the trimmed text, or null when cancelled. */
export async function promptDialog(request: PromptDialogRequest): Promise<string | null> {
  const answer = await ask('prompt', request)
  return answer === null ? null : answer.trim()
}

/** Called by the host: null cancels, a string confirms (the prompt's text, '' for a confirm). */
export function resolveDialog(answer: string | null): void {
  const resolve = pending
  pending = null
  state.open = false
  resolve?.(answer)
}

export function useConfirmDialogState() {
  return readonly(state)
}
