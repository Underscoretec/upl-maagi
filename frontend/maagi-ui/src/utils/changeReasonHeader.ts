/** Name of the request header that carries a configuration-change justification. */
export const CHANGE_REASON_HEADER = 'X-Change-Reason'

/**
 * Build the justification header. HTTP header values must be single-byte, so
 * accents are stripped and any remaining non-ASCII character becomes '?'. Callers
 * that also have a JSON body should send the exact text there as `reason`.
 */
export function changeReasonHeaders(reason: string): Record<string, string> {
  const ascii = reason
    .trim()
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/[\r\n]+/g, ' ')
    .replace(/[^\x20-\x7e]/g, '?')
  return { [CHANGE_REASON_HEADER]: ascii }
}
