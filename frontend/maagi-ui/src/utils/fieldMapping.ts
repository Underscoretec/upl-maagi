/**
 * Field Mapping Utility
 * Handles field mapping suggestions and definitions for CSV imports
 * Includes French and English aliases for the tax opening position template
 */

export interface FieldDefinition {
  name: string
  label: string
  labelFr: string
  required: boolean
  type: 'string' | 'number' | 'date' | 'boolean'
  description?: string
}

export interface FieldMapping {
  sourceHeader: string
  targetField: string
  confidence: 'high' | 'medium' | 'low'
  autoDetected: boolean
}

/**
 * The tax opening position template (property tax redesign P0.4e): one row per taxable asset of an owner and
 * fiscal year. An agency maps its own sheet onto it.
 */
export const TAX_OPENING_FIELDS: FieldDefinition[] = [
  { name: 'owner_code', label: 'Owner code', labelFr: 'Code propriétaire', required: false, type: 'string', description: 'The owner\'s code; owner_code or legacy_owner_id is required.' },
  { name: 'legacy_owner_id', label: 'Legacy owner ID', labelFr: 'ID propriétaire (ancien système)', required: false, type: 'string', description: 'The owner\'s id in the previous system.' },
  { name: 'property_code', label: 'Property code', labelFr: 'Code bien', required: false, type: 'string', description: 'The property code; optional when the owner has a single property.' },
  { name: 'legacy_property_id', label: 'Legacy property ID', labelFr: 'ID bien (ancien système)', required: false, type: 'string', description: 'The property\'s id in the previous system.' },
  { name: 'fiscal_year', label: 'Fiscal year', labelFr: 'Exercice', required: true, type: 'number', description: 'The fiscal year; it must be open.' },
  { name: 'taxpayer_account', label: 'Taxpayer account', labelFr: 'Compte contribuable', required: false, type: 'string', description: 'As printed on the notice, without spaces (1234567A).' },
  { name: 'taxpayer_type', label: 'Taxpayer type', labelFr: 'Catégorie du contribuable', required: false, type: 'string', description: 'individual, individual_enterprise or legal_entity.' },
  { name: 'accounting_post', label: 'Accounting post', labelFr: 'Poste comptable', required: false, type: 'string', description: 'The post the notice is paid at.' },
  { name: 'cadastral_reference', label: 'Cadastral reference', labelFr: 'Référence cadastrale', required: false, type: 'string', description: 'Parcel or lot; tells several lots of one property apart.' },
  { name: 'article_number', label: 'Article number', labelFr: 'Numéro d\'article', required: false, type: 'string', description: 'The tax office key on the notice, receipts and account statement.' },
  { name: 'notice_number', label: 'Notice number', labelFr: 'Numéro de l\'avis', required: false, type: 'string', description: 'The notice number as printed.' },
  { name: 'notice_date', label: 'Notice date', labelFr: 'Date de l\'avis', required: false, type: 'date', description: 'YYYY-MM-DD.' },
  { name: 'estimated_total', label: 'Estimated total', labelFr: 'Montant communiqué', required: false, type: 'number', description: 'The amount communicated to the owner before the notice.' },
  { name: 'previous_year_total', label: 'Previous year total', labelFr: 'Impôt de l\'année précédente', required: false, type: 'number', description: 'Last year\'s tax.' },
  { name: 'notice_total', label: 'Notice total', labelFr: 'Montant de l\'avis', required: false, type: 'number', description: 'The tax assessed on the notice.' },
  { name: 'instalment_terms', label: 'Instalment terms', labelFr: 'Échéancier', required: false, type: 'string', description: 'individual (4) or legal_entity (2).' },
  { name: 'arrears', label: 'Arrears', labelFr: 'Arriérés', required: false, type: 'number', description: 'Owed for earlier years at the start of the year.' },
  { name: 'penalties', label: 'Penalties', labelFr: 'Pénalités', required: false, type: 'number', description: 'Penalties of the year.' },
  { name: 'paid_to_date', label: 'Paid to date', labelFr: 'Montant réglé', required: false, type: 'number', description: 'Paid towards the arrears and the year (arrears first).' },
  { name: 'paid_to_date_on', label: 'Paid to date on', labelFr: 'Date du montant réglé', required: false, type: 'date', description: 'YYYY-MM-DD.' },
  { name: 'balance', label: 'Balance', labelFr: 'Reste à payer', required: false, type: 'number', description: 'Check: arrears + notice + penalties - paid to date.' },
  { name: 'internal_notes', label: 'Internal notes', labelFr: 'Notes internes', required: false, type: 'string', description: 'The agency\'s internal note (not shown to the owner).' },
]

/**
 * Common header aliases (French and English), most specific first: a header matches the first field whose alias it
 * equals, then contains.
 */
const HEADER_ALIASES: Record<string, string[]> = {
  owner_code: ['code proprietaire', 'code proprio', 'owner code', 'owner_code', 'ownercode'],
  legacy_owner_id: ['legacy_owner_id', 'legacy owner id', 'id proprietaire', 'id proprio'],
  property_code: ['property_code', 'property code', 'code bien', 'code propriete'],
  legacy_property_id: ['legacy_property_id', 'legacy property id', 'id bien', 'id propriete'],
  fiscal_year: ['fiscal_year', 'fiscal year', 'exercice', 'annee fiscale', 'annee', 'year'],
  taxpayer_account: ['taxpayer_account', 'compte contribuable', 'numero contribuable', 'taxpayer account', 'tax account'],
  taxpayer_type: ['taxpayer_type', 'categorie contribuable', 'taxpayer type'],
  accounting_post: ['accounting_post', 'poste comptable', 'accounting post', 'recette'],
  cadastral_reference: ['cadastral_reference', 'reference cadastrale', 'parcelle', 'lot ilot', 'cadastre'],
  article_number: ['article_number', 'numero d article', 'numero article', 'article'],
  notice_number: ['notice_number', 'numero avis', 'numero de l avis', 'notice number'],
  notice_date: ['notice_date', 'date avis', 'date de l avis', 'notice date'],
  estimated_total: ['estimated_total', 'communique', 'estimation', 'estimated'],
  previous_year_total: ['previous_year_total', 'impot annee precedente', 'impot n 1', 'previous year'],
  notice_total: ['notice_total', 'montant de l avis', 'impot reel', 'reel', 'montant impot', 'notice total'],
  instalment_terms: ['instalment_terms', 'echeancier', 'instalment terms'],
  arrears: ['arrears', 'arrieres anterieurs', 'arrieres', 'arrerages'],
  penalties: ['penalties', 'penalites', 'penalite', 'penalty'],
  paid_to_date: ['paid_to_date', 'montant regle', 'total verse', 'total paid', 'regle'],
  paid_to_date_on: ['paid_to_date_on', 'date reglement', 'date de reglement', 'paid on'],
  balance: ['balance', 'reste a payer', 'solde', 'remaining'],
  internal_notes: ['internal_notes', 'observations', 'observation', 'notes', 'remarques', 'commentaires', 'comments']
}

/**
 * Normalize a header string for comparison
 */
function normalizeHeader(header: string): string {
  return header
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '') // Remove diacritics
    .replace(/[^a-z0-9]/g, ' ')
    .trim()
    .replace(/\s+/g, ' ')
}

/**
 * Find the best matching target field for a source header
 * @param sourceHeader - The header from the CSV file
 * @returns The target field name and confidence level, or null if no match
 */
export function findFieldMatch(
  sourceHeader: string
): { field: string; confidence: 'high' | 'medium' | 'low' } | null {
  const normalized = normalizeHeader(sourceHeader)

  // Check for exact or near-exact matches
  for (const [field, aliases] of Object.entries(HEADER_ALIASES)) {
    for (const alias of aliases) {
      const normalizedAlias = normalizeHeader(alias)

      // Exact match
      if (normalized === normalizedAlias) {
        return { field, confidence: 'high' }
      }

      // Contains match (for compound headers like "Montant Impôt 2024")
      if (normalized.includes(normalizedAlias) || normalizedAlias.includes(normalized)) {
        return { field, confidence: 'medium' }
      }
    }
  }

  // Check if it starts with a known field pattern
  for (const [field, aliases] of Object.entries(HEADER_ALIASES)) {
    for (const alias of aliases) {
      const normalizedAlias = normalizeHeader(alias)
      if (normalized.startsWith(normalizedAlias) || normalizedAlias.startsWith(normalized)) {
        return { field, confidence: 'low' }
      }
    }
  }

  return null
}

/**
 * Suggest field mappings for an array of CSV headers
 * @param headers - Array of CSV headers
 * @param entityType - Type of import (currently only 'tax_records' is supported)
 * @returns Array of suggested mappings
 */
export function suggestMapping(
  headers: string[],
  entityType: string = 'tax_records'
): FieldMapping[] {
  const mappings: FieldMapping[] = []
  const usedTargetFields = new Set<string>()

  // Sort headers by likely importance (shorter names often more meaningful)
  const sortedHeaders = [...headers].sort((a, b) => a.length - b.length)

  // First pass: find high confidence matches
  for (const header of sortedHeaders) {
    const match = findFieldMatch(header)
    if (match && match.confidence === 'high' && !usedTargetFields.has(match.field)) {
      mappings.push({
        sourceHeader: header,
        targetField: match.field,
        confidence: match.confidence,
        autoDetected: true
      })
      usedTargetFields.add(match.field)
    }
  }

  // Second pass: medium confidence
  for (const header of sortedHeaders) {
    if (mappings.some((m) => m.sourceHeader === header)) continue

    const match = findFieldMatch(header)
    if (match && match.confidence === 'medium' && !usedTargetFields.has(match.field)) {
      mappings.push({
        sourceHeader: header,
        targetField: match.field,
        confidence: match.confidence,
        autoDetected: true
      })
      usedTargetFields.add(match.field)
    }
  }

  // Third pass: low confidence (only if not already mapped)
  for (const header of sortedHeaders) {
    if (mappings.some((m) => m.sourceHeader === header)) continue

    const match = findFieldMatch(header)
    if (match && !usedTargetFields.has(match.field)) {
      mappings.push({
        sourceHeader: header,
        targetField: match.field,
        confidence: match.confidence,
        autoDetected: true
      })
      usedTargetFields.add(match.field)
    }
  }

  // Add remaining headers without mapping
  for (const header of headers) {
    if (!mappings.some((m) => m.sourceHeader === header)) {
      mappings.push({
        sourceHeader: header,
        targetField: '',
        confidence: 'low',
        autoDetected: false
      })
    }
  }

  // Reorder to match original header order
  return headers.map(
    (header) => mappings.find((m) => m.sourceHeader === header)!
  )
}

/**
 * Get available fields for an entity type
 * @param entityType - Type of import
 * @returns Array of field definitions
 */
export function getAvailableFields(entityType: string): FieldDefinition[] {
  switch (entityType) {
    case 'tax_records':
      return TAX_OPENING_FIELDS
    default:
      return []
  }
}

/**
 * Check if all required fields have been mapped
 * @param mapping - Current mapping configuration (sourceHeader -> targetField)
 * @param entityType - Type of import
 * @returns Object with validation result and missing fields
 */
export function validateRequiredMappings(
  mapping: Record<string, string>,
  entityType: string
): { valid: boolean; missingFields: string[] } {
  const fields = getAvailableFields(entityType)
  const requiredFields = fields.filter((f) => f.required)
  const mappedTargets = new Set(Object.values(mapping).filter(Boolean))

  const missingFields = requiredFields
    .filter((f) => !mappedTargets.has(f.name))
    .map((f) => f.label)

  return {
    valid: missingFields.length === 0,
    missingFields
  }
}

/**
 * Check if headers match the expected template exactly
 * Used to determine if mapping step can be skipped
 * @param headers - CSV headers
 * @param entityType - Type of import
 */
export function headersMatchTemplate(headers: string[], entityType: string): boolean {
  const fields = getAvailableFields(entityType)
  const expectedHeaders = new Set(fields.map((f) => f.name))

  // All CSV headers should match expected field names
  return headers.every((h) => expectedHeaders.has(h))
}

/**
 * Convert a mapping object to the format expected by the backend
 * @param mapping - Mapping from source headers to target fields
 */
export function formatMappingForBackend(
  mapping: Record<string, string>
): { source: string; target: string }[] {
  return Object.entries(mapping)
    .filter(([, target]) => target) // Only include mapped fields
    .map(([source, target]) => ({ source, target }))
}
