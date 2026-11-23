import type { TemplateField } from '@/types/template'

/**
 * Get default value for a field based on its type
 */
export function getDefaultValueForField(field: TemplateField): any {
  if (field.type === 'object' && field.props) {
    // Initialize object with empty strings for each property
    const obj: Record<string, any> = {}
    field.props.forEach((prop) => {
      obj[prop] = ''
    })
    return obj
  }

  if (field.type === 'array') {
    if (field.itemProps) {
      // Initialize array with one empty item
      const item: Record<string, any> = {}
      field.itemProps.forEach((prop) => {
        item[prop] = ''
      })
      return [item]
    } else {
      // Array without itemProps - check field name to determine structure
      const name = field.name.toLowerCase()
      if (name === 'items') {
        // Items array - return empty array (will be populated from fallback data)
        return []
      }
      // Other array fields without itemProps - likely incorrectly typed, return empty string
      return ''
    }
  }

  // Simple field - return empty string or appropriate default
  return ''
}

/**
 * Initialize form data structure from fields array
 */
export function initializeFormData(fields: TemplateField[]): Record<string, any> {
  const formData: Record<string, any> = {}

  fields.forEach((field) => {
    formData[field.name] = getDefaultValueForField(field)
  })

  return formData
}

/**
 * Sanitize template fields coming from backend extraction.
 * Filters out obvious Handlebars control/metadata tokens (e.g. "else", "!--")
 * while preserving real data fields.
 */
export function sanitizeTemplateFields(fields: TemplateField[]): TemplateField[] {
  const RESERVED_NAMES = new Set([
    'else',
    'if',
    'each',
    'with',
    'unless',
    'log',
    'lookup',
  ])

  return fields.filter((field) => {
    const raw = field.name ?? ''
    const name = raw.trim()
    if (!name) return false
    // Drop handlebars comments and block markers
    if (name.startsWith('!--')) return false
    if (name.startsWith('#') || name.startsWith('/') || name.startsWith('^')) return false
    // Drop reserved helpers / keywords
    if (RESERVED_NAMES.has(name)) return false
    // Very noisy tokens made only of punctuation
    if (/^[^a-zA-Z0-9]+$/.test(name)) return false
    return true
  })
}

/**
 * Get input type for a field based on field name and type
 */
export function getFieldInputType(field: TemplateField): string {
  const name = field.name.toLowerCase()

  // Date fields
  if (name.includes('date') || name.includes('date')) {
    return 'date'
  }

  // Number fields
  if (
    name.includes('amount') ||
    name.includes('price') ||
    name.includes('quantity') ||
    name.includes('total') ||
    name.includes('subtotal') ||
    name.includes('discount') ||
    name.includes('tax') ||
    name.includes('balance') ||
    name.includes('paid') ||
    name.includes('rent') ||
    name.includes('charge')
  ) {
    return 'number'
  }

  // Email fields
  if (name.includes('email')) {
    return 'email'
  }

  // Phone fields
  if (name.includes('phone') || name.includes('tel')) {
    return 'tel'
  }

  // URL fields
  if (name.includes('url') || name.includes('website')) {
    return 'url'
  }

  // Textarea for longer text fields
  if (
    name.includes('notes') ||
    name.includes('description') ||
    name.includes('address') ||
    name.includes('terms')
  ) {
    return 'textarea'
  }

  // Default to text
  return 'text'
}

/**
 * Validate field value
 */
export function validateFieldValue(field: TemplateField, value: any): boolean {
  if (field.required && (!value || (typeof value === 'string' && !value.trim()))) {
    return false
  }

  if (!field.validation || !value) {
    return true
  }

  const { min, max, pattern, minLength, maxLength } = field.validation

  if (typeof value === 'number') {
    if (min !== undefined && value < min) return false
    if (max !== undefined && value > max) return false
  }

  if (typeof value === 'string') {
    if (minLength !== undefined && value.length < minLength) return false
    if (maxLength !== undefined && value.length > maxLength) return false
    if (pattern && !new RegExp(pattern).test(value)) return false
  }

  return true
}

/**
 * Get formatted label for a property name
 */
export function formatPropertyLabel(propName: string): string {
  // Convert camelCase to Title Case
  return propName
    .replace(/([A-Z])/g, ' $1')
    .replace(/^./, (str) => str.toUpperCase())
    .trim()
}
