/**
 * Document template Handlebars helpers – mirrors backend handlebars_engine.go
 * so any template that works on the API also works in frontend preview.
 */
import Handlebars from 'handlebars'

function toNumber(v: unknown): number {
  if (v === null || v === undefined) return 0
  if (typeof v === 'number' && !Number.isNaN(v)) return v
  if (typeof v === 'string') {
    const n = parseFloat(v)
    return Number.isNaN(n) ? 0 : n
  }
  return Number(v)
}

/** Numeric DD/MM/YYYY (language-neutral, no month names). */
function toNumericDate(d: Date): string {
  const day = String(d.getDate()).padStart(2, '0')
  const month = String(d.getMonth() + 1).padStart(2, '0')
  const year = d.getFullYear()
  return `${day}/${month}/${year}`
}

function formatDateHelper(date: unknown, format?: string): string {
  if (date === null || date === undefined) return ''
  const d = date instanceof Date ? date : new Date(String(date))
  if (Number.isNaN(d.getTime())) return String(date ?? '')
  switch (format) {
    case 'DD/MM/YYYY':
      return d.toLocaleDateString('fr-FR')
    case 'DD/MM/YYYY HH:mm':
      return d.toLocaleString('fr-FR', { dateStyle: 'short', timeStyle: 'short' })
    case 'DD MMM YYYY':
    case 'DD MMMM YYYY':
      return toNumericDate(d)
    case 'MMMM DD, YYYY':
      return d.toLocaleDateString('en-US', { month: 'long', day: '2-digit', year: 'numeric' })
    case 'MMMM DD YYYY':
      return d.toLocaleDateString('en-US', { month: 'long', day: '2-digit', year: 'numeric' })
    case 'MM/DD/YYYY':
      return d.toLocaleDateString('en-US')
    case 'YYYY-MM-DD':
      return d.toISOString().slice(0, 10)
    default:
      return format ? d.toLocaleDateString(undefined, { day: '2-digit', month: '2-digit', year: 'numeric' }) : toNumericDate(d)
  }
}

function spaceGrouped(value: number): string {
  const intPart = Math.round(value).toString()
  return intPart.replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

function formatCurrencyHelper(amount: unknown, currency?: string): string {
  const num = toNumber(amount)
  const formatted = spaceGrouped(num)
  if (!currency) return formatted
  if (currency === 'XOF' || currency === 'CFA' || currency === 'XAF') return `${formatted} FCFA`
  if (currency === 'EUR') return `€${formatted}`
  if (currency === 'USD') return `$${formatted}`
  if (currency === 'GBP') return `£${formatted}`
  return `${formatted} ${currency}`
}

function formatNumberHelper(number: unknown, decimals: number): string {
  const value = toNumber(number)
  const fixed = value.toFixed(decimals)
  const parts = fixed.split('.')
  const grouped = (parts[0] ?? '').replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return parts[1] !== undefined ? `${grouped}.${parts[1]}` : grouped
}

const tMap: Record<string, Record<string, string>> = {
  en: {
    invoice: 'Invoice',
    date: 'Date',
    due_date: 'Due Date',
    bill_to: 'Bill To',
    description: 'Description',
    quantity: 'Quantity',
    unit_price: 'Unit Price',
    total: 'Total',
    subtotal: 'Subtotal',
    tax: 'Tax',
    discount: 'Discount',
    phone: 'Phone',
    email: 'Email',
    notes: 'Notes',
    payment_terms: 'Payment Terms',
  },
  fr: {
    invoice: 'Facture',
    date: 'Date',
    due_date: "Date d'échéance",
    bill_to: 'Facturer à',
    description: 'Description',
    quantity: 'Quantité',
    unit_price: 'Prix unitaire',
    total: 'Total',
    subtotal: 'Sous-total',
    tax: 'Taxe',
    discount: 'Remise',
    phone: 'Téléphone',
    email: 'E-mail',
    notes: 'Notes',
    payment_terms: 'Conditions de paiement',
  },
}

function translateHelper(key: string, locale: string): string {
  const map = tMap[locale as keyof typeof tMap] ?? tMap.en ?? {}
  return (map as Record<string, string>)[key] ?? key
}

export function registerDocumentHandlebarsHelpers(): void {
  Handlebars.registerHelper('formatDate', (date: unknown, format?: string) =>
    formatDateHelper(date, format),
  )
  Handlebars.registerHelper('format_date', (date: unknown, format?: string) =>
    formatDateHelper(date, format),
  )

  Handlebars.registerHelper('formatCurrency', (amount: unknown, currency: unknown) => {
    const cur = typeof currency === 'string' ? currency : 'XOF'
    return formatCurrencyHelper(amount, cur)
  })

  Handlebars.registerHelper(
    'formatNumber',
    (number: unknown, decimals: number) => {
      return formatNumberHelper(number, decimals)
    },
  )

  Handlebars.registerHelper('t', (key: string, options?: Handlebars.HelperOptions) => {
    const locale = options?.hash?.locale === 'fr' ? 'fr' : 'en'
    return translateHelper(key, locale)
  })

  const booleanHelper = (predicate: (a: unknown, b: unknown) => boolean) =>
    function (this: unknown, a: unknown, b: unknown, options?: Handlebars.HelperOptions) {
      const result = predicate(a, b)
      if (options && typeof options.fn === 'function') {
        return result ? options.fn(this) : options.inverse?.(this)
      }
      return result
    }

  Handlebars.registerHelper(
    'eq',
    booleanHelper((a, b) => String(a) === String(b)),
  )
  Handlebars.registerHelper(
    'ne',
    booleanHelper((a, b) => String(a) !== String(b)),
  )
  Handlebars.registerHelper(
    'gt',
    booleanHelper((a, b) => toNumber(a) > toNumber(b)),
  )
  Handlebars.registerHelper(
    'gte',
    booleanHelper((a, b) => toNumber(a) >= toNumber(b)),
  )
  Handlebars.registerHelper(
    'lt',
    booleanHelper((a, b) => toNumber(a) < toNumber(b)),
  )
  Handlebars.registerHelper(
    'lte',
    booleanHelper((a, b) => toNumber(a) <= toNumber(b)),
  )

  Handlebars.registerHelper('uppercase', (s: string) =>
    typeof s === 'string' ? s.toUpperCase() : '',
  )
  Handlebars.registerHelper('lowercase', (s: string) =>
    typeof s === 'string' ? s.toLowerCase() : '',
  )
  Handlebars.registerHelper('capitalize', (s: string) => {
    if (typeof s !== 'string' || s === '') return ''
    return s.charAt(0).toUpperCase() + s.slice(1).toLowerCase()
  })
  Handlebars.registerHelper('trim', (s: string) => (typeof s === 'string' ? s.trim() : ''))

  Handlebars.registerHelper('length', (arr: unknown): number => {
    if (Array.isArray(arr)) return arr.length
    if (typeof arr === 'object' && arr !== null && !Array.isArray(arr))
      return Object.keys(arr).length
    return 0
  })

  Handlebars.registerHelper('join', (arr: unknown, separator: string): string => {
    if (Array.isArray(arr)) return arr.map(String).join(separator ?? '')
    return ''
  })

  Handlebars.registerHelper('add', (a: unknown, b: unknown) => toNumber(a) + toNumber(b))
  Handlebars.registerHelper('subtract', (a: unknown, b: unknown) => toNumber(a) - toNumber(b))
  Handlebars.registerHelper('multiply', (a: unknown, b: unknown) => toNumber(a) * toNumber(b))
  Handlebars.registerHelper('divide', (a: unknown, b: unknown) => {
    const den = toNumber(b)
    return den === 0 ? 0 : toNumber(a) / den
  })
}

/** Variable names commonly used per document type (for template builder UI) */
export function getVariablesByDocumentType(documentType: string): string[] {
  const base = [
    'data.period',
    'data.issue_date',
    'data.owner',
    'data.brand',
    'data.locations',
    'data.summary',
    'data.remittance',
    'data.expenses',
  ]
  const byType: Record<string, string[]> = {
    statement: base,
    invoice: [
      'data.invoiceNumber',
      'data.invoiceDate',
      'data.dueDate',
      'data.renter',
      'data.items',
      'data.total',
      'data.currency',
    ],
    receipt: [
      'data.receiptNumber',
      'data.paymentDate',
      'data.paymentAmount',
      'data.renter',
      'data.property',
      'data.currency',
    ],
    lease: [
      'data.startDate',
      'data.endDate',
      'data.monthlyRent',
      'data.renterName',
      'data.propertyAddress',
      'data.currency',
    ],
    notice: ['data.terminationDate', 'data.reason', 'data.lease', 'data.renter'],
    letter: ['data.recipient', 'data.subject', 'data.body'],
  }
  return byType[documentType] ?? base
}

/** Helper metadata for template builder variable palette */
export const commonHelpers = [
  {
    name: 'formatDate',
    description: 'Format date',
    example: '{{formatDate data.date "DD MMM YYYY"}}',
  },
  {
    name: 'formatCurrency',
    description: 'Format currency',
    example: '{{formatCurrency data.amount data.currency}}',
  },
  { name: 'formatNumber', description: 'Format number', example: '{{formatNumber data.value 2}}' },
  { name: 'uppercase', description: 'Uppercase', example: '{{uppercase data.name}}' },
  { name: 'lowercase', description: 'Lowercase', example: '{{lowercase data.name}}' },
  { name: 'eq', description: 'Equals', example: '{{#if (eq data.status "active")}}...{{/if}}' },
  { name: 'each', description: 'Loop', example: '{{#each data.items}}...{{/each}}' },
]
