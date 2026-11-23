export type FieldMapping = Record<string, string>

const baseFrenchMapping: FieldMapping = {
  'n°': 'row_number',
  code: 'code',
  propriétaire: 'owner_name',
  biens: 'property_title',
  commune: 'address_city',
  quartier: 'neighborhood',
  cité: 'address_district',
  ilot: 'lot_number',
  lot: 'lot_number',
  section: 'section',
  parcelle: 'parcel_number',
  copropriété: 'condominium',
  centre: 'center',
  'poste comptable': 'accounting_post',
  ncc: 'ncc',
  colonne1: 'column1',
  statut: 'status',
  'identifiant bien': 'property_identifier',
}

/**
 * Normalize a CSV header to a standard key we can match against.
 */
export function normalizeHeader(header: string): string {
  return header.trim().toLowerCase()
}

/**
 * Map French (or mixed) headers to English equivalents while preserving originals when unknown.
 */
export function mapFrenchToEnglishFields(headers: string[]): string[] {
  return headers.map((header) => {
    const normalized = normalizeHeader(header)
    return baseFrenchMapping[normalized] || normalized
  })
}

/**
 * Map an arbitrary row object using the provided header mapping.
 */
export function mapRowWithHeaders(
  row: Record<string, string>,
  originalHeaders: string[],
  mappedHeaders: string[],
): Record<string, string> {
  const result: Record<string, string> = {}
  originalHeaders.forEach((orig, idx) => {
    const mapped = mappedHeaders[idx] || normalizeHeader(orig)
    result[mapped] = row[orig] ?? row[normalizeHeader(orig)] ?? ''
  })
  return result
}

/**
 * Convenience helper to map a row using only its keys.
 */
export function mapRowByGuess(row: Record<string, string>): Record<string, string> {
  const keys = Object.keys(row)
  const mappedHeaders = mapFrenchToEnglishFields(keys)
  return mapRowWithHeaders(row, keys, mappedHeaders)
}
