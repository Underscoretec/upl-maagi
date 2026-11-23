/**
 * Document-number reformatting helper.
 *
 * The backend emits document_number in the compact form
 *   `{PREFIX}-{SEQUENCE}-{YEAR}`   e.g. "STMT-001-2026"
 *
 * Serge's maagi-ui POC uses a richer, more scalable form
 *   `{PREFIX}-{ENTITY_CODE}-{MM-YYYY}-{SEQUENCE}`
 *   e.g. "INV-R-JJ99Z-04-2026-001"
 *
 * This helper reshapes the backend string into the POC format on the
 * frontend, using `generated_at` for the month and `related_entity` for
 * the entity code (derived from the "kind:uuid" marker). When any piece
 * of information is missing the helper degrades gracefully — at worst
 * returning the original backend string untouched.
 *
 * Pure display-only: the underlying document_number persisted on the
 * backend is not mutated.
 */

const ENTITY_PREFIX_MAP: Record<string, string> = {
  renter: 'R',
  tenant: 'R',
  owner: 'O',
  landlord: 'O',
  property: 'P',
  unit: 'U',
  lease: 'L',
  invoice: 'I',
  vendor: 'V',
}

/**
 * Parse "renter:5f3c1b9a-..." → "R-5F3C1". Returns empty string when the
 * related_entity marker is missing or malformed.
 */
function deriveEntityCode(relatedEntity?: string | null): string {
  if (!relatedEntity) return ''
  const [kind, id] = relatedEntity.split(':')
  if (!kind || !id) return ''
  const prefix = ENTITY_PREFIX_MAP[kind.toLowerCase() as keyof typeof ENTITY_PREFIX_MAP]
  if (!prefix) return ''
  // Take the last 5 chars of the id (usually a uuid segment) and uppercase.
  const shortId = id.replace(/-/g, '').slice(-5).toUpperCase()
  if (!shortId) return ''
  return `${prefix}-${shortId}`
}

/**
 * Reformat a backend `document_number` into the POC display format.
 * Returns the original string when it cannot be parsed.
 */
export function formatDocumentNumber(
  rawNumber: string | null | undefined,
  opts: { generatedAt?: string | null; relatedEntity?: string | null } = {},
): string {
  if (!rawNumber) return ''
  // Expected backend shape: PREFIX-SEQ-YEAR, e.g. "STMT-001-2026"
  const match = rawNumber.match(/^([A-Z]+)-(\d+)-(\d{4})$/i)
  if (!match || !match[1] || !match[2] || !match[3]) return rawNumber

  const prefix = match[1].toUpperCase()
  const seq = match[2]
  const year = match[3]

  // Resolve MM from generated_at. Fallback to current month so the output
  // stays well-formed; caller can choose to pass generated_at for accuracy.
  let month = ''
  if (opts.generatedAt) {
    const d = new Date(opts.generatedAt)
    if (!Number.isNaN(d.getTime())) {
      month = String(d.getUTCMonth() + 1).padStart(2, '0')
    }
  }

  const entityCode = deriveEntityCode(opts.relatedEntity)

  // Assemble pieces, skipping anything we could not derive rather than
  // emitting placeholder segments.
  const parts: string[] = [prefix]
  if (entityCode) parts.push(entityCode)
  if (month) parts.push(`${month}-${year}`)
  else parts.push(year)
  parts.push(seq)

  return parts.join('-')
}
