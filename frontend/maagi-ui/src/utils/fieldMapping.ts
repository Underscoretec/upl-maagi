/**
 * Field Mapping Utility
 * Handles field mapping suggestions and definitions for CSV imports
 * Includes French-to-English mappings for Ivory Coast tax spreadsheets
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
 * Tax record field definitions
 */
export const TAX_RECORD_FIELDS: FieldDefinition[] = [
  // Owner identification (at least one required)
  {
    name: 'owner_code',
    label: 'Owner Code',
    labelFr: 'Code Propriétaire',
    required: false, // Not strictly required if owner_name is provided
    type: 'string',
    description: 'Unique identifier for the property owner. Preferred for matching.'
  },
  {
    name: 'owner_name',
    label: 'Owner Name',
    labelFr: 'Propriétaire',
    required: false, // Can be used for matching if owner_code not available
    type: 'string',
    description: 'Name of the property owner. Used for matching if owner_code not provided.'
  },
  {
    name: 'property_code',
    label: 'Property Code',
    labelFr: 'Code Bien',
    required: false,
    type: 'string',
    description: 'Unique property code (e.g., PR-A1B2C3) for precise property matching. Overrides property_ref if both provided.'
  },
  {
    name: 'property_ref',
    label: 'Property Reference',
    labelFr: 'Bien',
    required: false,
    type: 'string',
    description: 'Property reference or identifier (legacy field, prefer property_code)'
  },

  // Location
  {
    name: 'municipality',
    label: 'Municipality',
    labelFr: 'Commune',
    required: false,
    type: 'string',
    description: 'Municipality or city'
  },
  {
    name: 'neighborhood',
    label: 'Neighborhood',
    labelFr: 'Quartier',
    required: false,
    type: 'string',
    description: 'Neighborhood or district'
  },

  // Tax account information
  {
    name: 'tax_account_number',
    label: 'Tax Account Number',
    labelFr: 'Compte Contribuable',
    required: false,
    type: 'string',
    description: 'Tax registration number (e.g., NCC in Ivory Coast)'
  },
  {
    name: 'tax_center',
    label: 'Tax Center',
    labelFr: "Centre d'imposition",
    required: false,
    type: 'string',
    description: 'Tax center or office'
  },
  {
    name: 'accounting_post',
    label: 'Accounting Post',
    labelFr: 'Poste Comptable',
    required: false,
    type: 'string',
    description: 'Accounting office'
  },

  // Financial information
  {
    name: 'previous_arrears',
    label: 'Previous Arrears',
    labelFr: 'Arriérés',
    required: false,
    type: 'number',
    description: 'Outstanding balance from previous years'
  },
  {
    name: 'penalties',
    label: 'Penalties',
    labelFr: 'Pénalité',
    required: false,
    type: 'number',
    description: 'Late payment penalties'
  },
  {
    name: 'annual_tax',
    label: 'Annual Tax',
    labelFr: 'Montant Impôt',
    required: false,
    type: 'number',
    description: 'Annual property tax amount'
  },
  {
    name: 'total_due',
    label: 'Total Due',
    labelFr: 'Total dû',
    required: false,
    type: 'number',
    description: 'Total amount due'
  },
  {
    name: 'total_paid',
    label: 'Total Paid',
    labelFr: 'Total Versé',
    required: false,
    type: 'number',
    description: 'Total amount paid'
  },
  {
    name: 'balance',
    label: 'Balance',
    labelFr: 'Reste à payer',
    required: false,
    type: 'number',
    description: 'Remaining balance'
  },
  {
    name: 'tax_year',
    label: 'Tax Year',
    labelFr: 'Année fiscale',
    required: false,
    type: 'number',
    description: 'Tax year'
  },

  // Monthly payments
  {
    name: 'month_01',
    label: 'January',
    labelFr: 'Janv.',
    required: false,
    type: 'number',
    description: 'January payment'
  },
  {
    name: 'month_02',
    label: 'February',
    labelFr: 'Fév.',
    required: false,
    type: 'number',
    description: 'February payment'
  },
  {
    name: 'month_03',
    label: 'March',
    labelFr: 'Mars',
    required: false,
    type: 'number',
    description: 'March payment'
  },
  {
    name: 'month_04',
    label: 'April',
    labelFr: 'Avr.',
    required: false,
    type: 'number',
    description: 'April payment'
  },
  {
    name: 'month_05',
    label: 'May',
    labelFr: 'Mai',
    required: false,
    type: 'number',
    description: 'May payment'
  },
  {
    name: 'month_06',
    label: 'June',
    labelFr: 'Juin',
    required: false,
    type: 'number',
    description: 'June payment'
  },
  {
    name: 'month_07',
    label: 'July',
    labelFr: 'Juil.',
    required: false,
    type: 'number',
    description: 'July payment'
  },
  {
    name: 'month_08',
    label: 'August',
    labelFr: 'Août',
    required: false,
    type: 'number',
    description: 'August payment'
  },
  {
    name: 'month_09',
    label: 'September',
    labelFr: 'Sept.',
    required: false,
    type: 'number',
    description: 'September payment'
  },
  {
    name: 'month_10',
    label: 'October',
    labelFr: 'Oct.',
    required: false,
    type: 'number',
    description: 'October payment'
  },
  {
    name: 'month_11',
    label: 'November',
    labelFr: 'Nov.',
    required: false,
    type: 'number',
    description: 'November payment'
  },
  {
    name: 'month_12',
    label: 'December',
    labelFr: 'Déc.',
    required: false,
    type: 'number',
    description: 'December payment'
  },

  // Additional fields
  {
    name: 'notes',
    label: 'Notes',
    labelFr: 'Notes',
    required: false,
    type: 'string',
    description: 'Additional notes or comments about the tax record'
  },
  {
    name: 'action_items',
    label: 'Action Items',
    labelFr: 'Actions à faire',
    required: false,
    type: 'string',
    description: 'Action items or follow-up tasks'
  }
]

/**
 * Common header aliases (French → English)
 * Keys are lowercase normalized versions
 */
const HEADER_ALIASES: Record<string, string[]> = {
  // Owner code
  owner_code: [
    'code propriétaire',
    'code proprietaire',
    'code proprio',
    'owner code',
    'owner_code',
    'ownercode',
    'propriétaire code',
    'proprietaire code'
  ],

  // Owner name
  owner_name: [
    'propriétaire',
    'proprietaire',
    'nom propriétaire',
    'nom proprietaire',
    'owner name',
    'owner_name',
    'ownername',
    'nom',
    'name'
  ],

  // Property code (for precise property matching)
  property_code: [
    'property_code',
    'property code',
    'propertycode',
    'code propriété',
    'code propriete',
    'code_propriete',
    'code bien',
    'code_bien',
    'property id',
    'property_id'
  ],

  // Property reference (legacy)
  property_ref: [
    'bien',
    'property',
    'property ref',
    'property_ref',
    'référence bien',
    'reference bien',
    'ref bien'
  ],

  // Location
  municipality: ['commune', 'municipality', 'ville', 'city'],
  neighborhood: ['quartier', 'neighborhood', 'district', 'zone'],

  // Tax account
  tax_account_number: [
    'ncc',
    'compte contribuable',
    'numéro contribuable',
    'numero contribuable',
    'tax account',
    'tax_account_number',
    'tax id',
    'tax_id'
  ],
  tax_center: [
    "centre d'imposition",
    'centre imposition',
    'centre fiscal',
    'tax center',
    'tax_center'
  ],
  accounting_post: [
    'poste comptable',
    'accounting post',
    'accounting_post',
    'poste',
    'comptable'
  ],

  // Financial
  previous_arrears: ['arriérés', 'arrieres', 'arrears', 'previous_arrears', 'arrérages', 'arriérés impôts', 'arrieres impots', 'arrears tax'],
  penalties: ['pénalité', 'penalite', 'penalty', 'penalties', 'pénalités', 'penalites'],
  annual_tax: [
    'montant impôt',
    'montant impot',
    'impôt annuel',
    'impot annuel',
    'annual tax',
    'annual_tax',
    'taxe annuelle',
    'impot'
  ],
  total_due: ['total dû', 'total du', 'total due', 'total_due', 'montant total', 'total impôts dûs', 'total impots dus', 'total impôts', 'total impots'],
  total_paid: ['total versé', 'total verse', 'total paid', 'total_paid', 'versements'],
  balance: [
    'reste à payer',
    'reste a payer',
    'balance',
    'solde',
    'restant',
    'remaining'
  ],
  tax_year: ['année', 'annee', 'year', 'tax_year', 'exercice', 'année fiscale'],

  // Months - support both full and abbreviated
  month_01: ['janvier', 'janv', 'janv.', 'jan', 'january'],
  month_02: ['février', 'fevrier', 'fév', 'fev', 'fév.', 'feb', 'february'],
  month_03: ['mars', 'mar', 'march'],
  month_04: ['avril', 'avr', 'avr.', 'apr', 'april'],
  month_05: ['mai', 'may'],
  month_06: ['juin', 'jun', 'june'],
  month_07: ['juillet', 'juil', 'juil.', 'jul', 'july'],
  month_08: ['août', 'aout', 'aoû', 'aou', 'aug', 'august'],
  month_09: ['septembre', 'sept', 'sept.', 'sep', 'september'],
  month_10: ['octobre', 'oct', 'oct.', 'october'],
  month_11: ['novembre', 'nov', 'nov.', 'november'],
  month_12: ['décembre', 'decembre', 'déc', 'dec', 'déc.', 'december'],

  // Additional fields - notes/observations (including common typos)
  notes: ['notes', 'note', 'remarques', 'remarque', 'observations', 'observation', 'obsevations', 'obsevation', 'commentaires', 'commentaire', 'comments', 'comment'],
  action_items: ['action items', 'action_items', 'actions', 'actions à faire', 'actions a faire', 'actions à mener', 'actions a mener', 'tâches', 'taches', 'to do', 'todo', 'à faire', 'a faire', 'follow up', 'follow-up', 'suivi']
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
      return TAX_RECORD_FIELDS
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
