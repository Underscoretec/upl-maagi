/**
 * Reads an error of the tax endpoints: its code and details, whether the client turned it into an error
 * object (code, details) or the raw response is still attached. The screens show a sentence for the code,
 * never the code itself.
 */
export interface TaxApiError {
  code: string
  details: Record<string, unknown>
}

export function taxApiError(err: unknown): TaxApiError {
  const e = err as {
    code?: unknown
    details?: unknown
    response?: { data?: { code?: unknown; details?: unknown; message?: unknown } }
  } | null
  const body = e?.response?.data
  const code =
    (typeof e?.code === 'string' && e.code.startsWith('tax.') ? e.code : '') ||
    (typeof body?.code === 'string' ? body.code : '') ||
    (typeof body?.message === 'string' && body.message.startsWith('tax.') ? body.message : '')
  // The client keeps the whole body as the details; the body's own details are one level down.
  const raw = body?.details ?? (e?.details as { details?: unknown } | undefined)?.details ?? e?.details
  const details = raw && typeof raw === 'object' ? (raw as Record<string, unknown>) : {}
  return { code, details }
}
