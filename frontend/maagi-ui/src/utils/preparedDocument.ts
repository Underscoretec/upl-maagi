/**
 * Loads a document whose PDF may still be rendering.
 *
 * A PDF rendered on first access is a background job: the API waits a moment
 * for it, then answers 503 (document_preparing, or the renderer is busy). The
 * loader is called again until the PDF is ready or `waitMs` has passed; the
 * last error is then thrown.
 */

export interface PreparedDocumentOptions {
  /** How long to keep trying, in ms. */
  waitMs?: number
  /** How long to wait between attempts, in ms. */
  pollMs?: number
  /** Called once, when the first attempt finds the PDF still being prepared. */
  onPreparing?: () => void
}

const DEFAULT_WAIT_MS = 60_000
const DEFAULT_POLL_MS = 3_000

/** Whether an API error means "the PDF is not ready yet, try again". */
export function isDocumentPreparing(err: unknown): boolean {
  const e = err as { status?: number; response?: { status?: number } } | null
  return (e?.status ?? e?.response?.status) === 503
}

export async function loadPreparedDocument<T>(
  load: () => Promise<T>,
  options: PreparedDocumentOptions = {},
): Promise<T> {
  const waitMs = options.waitMs ?? DEFAULT_WAIT_MS
  const pollMs = options.pollMs ?? DEFAULT_POLL_MS
  const deadline = Date.now() + waitMs
  let notified = false
  for (;;) {
    try {
      return await load()
    } catch (err) {
      if (!isDocumentPreparing(err) || Date.now() + pollMs > deadline) throw err
      if (!notified) {
        notified = true
        options.onPreparing?.()
      }
      await new Promise((resolve) => setTimeout(resolve, pollMs))
    }
  }
}
