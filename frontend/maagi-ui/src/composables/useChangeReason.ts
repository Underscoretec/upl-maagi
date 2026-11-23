import { reactive, readonly } from 'vue'

/** Bounds enforced by the justification dialog (and mirrored by the backend). */
export const CHANGE_REASON_MIN_LENGTH = 5
export const CHANGE_REASON_MAX_LENGTH = 500

export type ChangeReasonKind = 'save' | 'reset' | 'rollback' | 'delete'

export interface ChangeReasonRequest {
  /** What kind of write this is; resets/rollbacks get an explicit inheritance notice. */
  kind?: ChangeReasonKind
  /** Optional dialog title override (already localized). */
  title?: string
  /** Short, already-localized summary of what is about to change. */
  summary?: string
  /** Optional bullet lines describing the individual changes (already localized). */
  details?: string[]
  /** Optional confirm-button label override (already localized). */
  confirmLabel?: string
}

export type ChangeReasonValidation = 'ok' | 'required' | 'tooShort' | 'tooLong'

/** Pure validation: min 5 non-blank characters (after trimming), max 500. */
export function validateChangeReason(text: string | null | undefined): ChangeReasonValidation {
  const trimmed = (text ?? '').trim()
  if (trimmed.length === 0) return 'required'
  if (trimmed.length < CHANGE_REASON_MIN_LENGTH) return 'tooShort'
  if (trimmed.length > CHANGE_REASON_MAX_LENGTH) return 'tooLong'
  return 'ok'
}

export function isValidChangeReason(text: string | null | undefined): boolean {
  return validateChangeReason(text) === 'ok'
}

interface ChangeReasonState {
  open: boolean
  request: ChangeReasonRequest
}

// Module-level singleton: one dialog host (mounted once in App.vue) serves every editor.
const state = reactive<ChangeReasonState>({ open: false, request: {} })
let pending: ((reason: string | null) => void) | null = null

/** Resolve the pending request (called by the dialog host). Trims the reason. */
export function resolveChangeReason(reason: string | null): void {
  const resolve = pending
  pending = null
  state.open = false
  if (!resolve) return
  if (reason === null) {
    resolve(null)
    return
  }
  resolve(isValidChangeReason(reason) ? reason.trim() : null)
}

/**
 * Ask for a justification. Resolves with the trimmed reason, or null when the
 * user cancels (the caller MUST abort the write on null).
 */
export function requestChangeReason(request: ChangeReasonRequest = {}): Promise<string | null> {
  // A newer request supersedes an unanswered one: cancel the older.
  if (pending) pending(null)
  return new Promise<string | null>((resolve) => {
    pending = resolve
    state.request = { ...request }
    state.open = true
  })
}

export function useChangeReason() {
  return {
    state: readonly(state),
    requestChangeReason,
    resolveChangeReason,
  }
}
