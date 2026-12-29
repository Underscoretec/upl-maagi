import Handlebars from 'handlebars'

/*
 * The browser's copy of the backend's template rendering, for the live preview:
 * the same Handlebars language and the same helpers, written to give the same
 * text as internal/modules/documents/infrastructure/rendering/handlebars_engine.go
 * (registerHelpers, formatDateHelper, formatCurrencyHelper, buildTemplateData).
 * The PDF is always made by the backend; this only shows what it will look like.
 */

/** Go's toFloat64: numbers as they are, strings read as a number, anything else 0. */
function toFloat(value: unknown): number {
  if (typeof value === 'number') return Number.isFinite(value) ? value : 0
  if (typeof value === 'string') {
    const parsed = Number.parseFloat(value)
    return Number.isFinite(parsed) ? parsed : 0
  }
  return 0
}

/** formatNumberHelper: grouped, fixed decimals; French or English. */
export function goFormatNumber(value: unknown, decimals: number, locale: string): string {
  const digits = Math.max(0, Math.trunc(toFloat(decimals)))
  return new Intl.NumberFormat(locale === 'fr' ? 'fr-FR' : 'en-US', {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  }).format(toFloat(value))
}

/** localeForCurrency */
const localeForCurrency = (currency: string) =>
  currency === 'XOF' || currency === 'XAF' || currency === 'CFA' ? 'fr' : 'en'

/** formatCurrencyHelper: the amount as sent (not divided), then the currency's sign. */
export function goFormatCurrency(amount: unknown, currency: unknown, locale?: string): string {
  const code = typeof currency === 'string' ? currency : ''
  const noDecimals = code === 'XOF' || code === 'CFA'
  const formatted = goFormatNumber(amount, noDecimals ? 0 : 2, locale ?? localeForCurrency(code))
  if (noDecimals) return `${formatted} FCFA`
  if (code === 'EUR') return `€${formatted}`
  if (code === 'USD') return `$${formatted}`
  if (code === 'GBP') return `£${formatted}`
  if (code === '') return formatted
  return `${formatted} ${code}`
}

const MONTHS = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
]
const DAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
const pad = (value: number, size = 2) => String(value).padStart(size, '0')

/** The date parts in UTC, as Go's time.Parse returns them for these inputs. */
function parseGoDate(value: string): Date | null {
  const iso = /^\d{4}-\d{2}-\d{2}(?:[T ]\d{2}:\d{2}(?::\d{2}(?:\.\d+)?)?)?(Z|[+-]\d{2}:\d{2})?$/
  if (iso.test(value)) {
    const date = new Date(/[T ]/.test(value) ? value.replace(' ', 'T') : `${value}T00:00:00Z`)
    if (!Number.isNaN(date.getTime())) return date
  }
  // "02/01/2006" is tried before "01/02/2006": a slash date is day first.
  const slash = /^(\d{2})\/(\d{2})\/(\d{4})$/.exec(value)
  if (slash) {
    const [, a, b, year] = slash
    const [day, month] = Number(b) <= 12 ? [Number(a), Number(b)] : [Number(b), Number(a)]
    return new Date(Date.UTC(Number(year), month - 1, day))
  }
  return null
}

/** Go's Time.Format for the layout elements templates use. */
function goLayout(date: Date, layout: string): string {
  const tokens: [string, () => string][] = [
    ['January', () => MONTHS[date.getUTCMonth()]!],
    ['Monday', () => DAYS[date.getUTCDay()]!],
    ['2006', () => String(date.getUTCFullYear()).padStart(4, '0')],
    ['Jan', () => MONTHS[date.getUTCMonth()]!.slice(0, 3)],
    ['Mon', () => DAYS[date.getUTCDay()]!.slice(0, 3)],
    ['15', () => pad(date.getUTCHours())],
    ['01', () => pad(date.getUTCMonth() + 1)],
    ['02', () => pad(date.getUTCDate())],
    ['04', () => pad(date.getUTCMinutes())],
    ['05', () => pad(date.getUTCSeconds())],
    ['06', () => pad(date.getUTCFullYear() % 100)],
    ['1', () => String(date.getUTCMonth() + 1)],
    ['2', () => String(date.getUTCDate())],
  ]
  let out = ''
  let rest = layout
  outer: while (rest) {
    for (const [token, value] of tokens) {
      if (rest.startsWith(token)) {
        out += value()
        rest = rest.slice(token.length)
        continue outer
      }
    }
    out += rest[0]
    rest = rest.slice(1)
  }
  return out
}

/** formatDateHelper: the named formats, or a Go layout. An unreadable date prints as sent. */
export function goFormatDate(value: unknown, format: unknown): string {
  const layoutName = typeof format === 'string' && format ? format : 'DD MMM YYYY'
  let date: Date | null = null
  if (value instanceof Date) date = value
  else if (typeof value === 'string') date = parseGoDate(value)
  else return value === undefined || value === null ? '' : String(value)
  // Go formats its zero time for a string it cannot read.
  if (!date) {
    // Date.UTC reads years below 100 as 19xx, so the year is set apart.
    date = new Date(Date.UTC(2000, 0, 1))
    date.setUTCFullYear(1)
  }
  const named: Record<string, string> = {
    'DD/MM/YYYY': '02/01/2006',
    'DD/MM/YYYY HH:mm': '02/01/2006 15:04',
    'MM/DD/YYYY': '01/02/2006',
    'YYYY-MM-DD': '2006-01-02',
    'DD MMM YYYY': '02 Jan 2006',
    'DD MMMM YYYY': '02 January 2006',
    full: 'Monday, January 2, 2006',
  }
  return goLayout(date, named[layoutName] ?? layoutName)
}

/** translateHelper: the backend's small fixed list; any other key prints as itself. */
const TRANSLATIONS: Record<string, Record<string, string>> = {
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

type HelperOptions = Handlebars.HelperOptions
/** Handlebars passes the options object last; a helper called with fewer arguments gets it early. */
const isOptions = (value: unknown): value is HelperOptions =>
  !!value && typeof value === 'object' && 'hash' in value && 'data' in value
const arg = (value: unknown) => (isOptions(value) ? undefined : value)
const hashLocale = (options: unknown) =>
  isOptions(options) && typeof options.hash.locale === 'string' ? options.hash.locale : undefined
const text = (value: unknown) =>
  typeof value === 'string' ? value : value == null ? '' : String(value)
const sameText = (a: unknown, b: unknown) => text(arg(a)) === text(arg(b))

let instance: typeof Handlebars | null = null

/** One Handlebars with the backend's helpers. */
export function templateEngine(): typeof Handlebars {
  if (instance) return instance
  const hb = Handlebars.create()
  const date = (value: unknown, format: unknown) => goFormatDate(arg(value), arg(format))
  hb.registerHelper('formatDate', date)
  hb.registerHelper('format_date', date)
  hb.registerHelper('formatCurrency', (amount: unknown, currency: unknown, options: unknown) =>
    goFormatCurrency(arg(amount), arg(currency) ?? '', hashLocale(options)),
  )
  hb.registerHelper('formatNumber', (value: unknown, decimals: unknown, options: unknown) =>
    goFormatNumber(arg(value), toFloat(arg(decimals)), hashLocale(options) ?? 'en'),
  )
  hb.registerHelper('t', (key: unknown, options: unknown) => {
    const name = text(arg(key))
    return TRANSLATIONS[hashLocale(options) ?? 'en']?.[name] ?? name
  })
  hb.registerHelper('eq', (a: unknown, b: unknown) => sameText(a, b))
  hb.registerHelper('ne', (a: unknown, b: unknown) => !sameText(a, b))
  hb.registerHelper('gt', (a: unknown, b: unknown) => toFloat(arg(a)) > toFloat(arg(b)))
  hb.registerHelper('gte', (a: unknown, b: unknown) => toFloat(arg(a)) >= toFloat(arg(b)))
  hb.registerHelper('lt', (a: unknown, b: unknown) => toFloat(arg(a)) < toFloat(arg(b)))
  hb.registerHelper('lte', (a: unknown, b: unknown) => toFloat(arg(a)) <= toFloat(arg(b)))
  const upper = (value: unknown) => text(arg(value)).toUpperCase()
  hb.registerHelper('uppercase', upper)
  hb.registerHelper('upperCase', upper)
  hb.registerHelper('lowercase', (value: unknown) => text(arg(value)).toLowerCase())
  hb.registerHelper('capitalize', (value: unknown) => {
    const s = text(arg(value))
    return s ? s[0]!.toUpperCase() + s.slice(1).toLowerCase() : ''
  })
  hb.registerHelper('trim', (value: unknown) => text(arg(value)).trim())
  hb.registerHelper('length', (value: unknown) => {
    const v = arg(value)
    if (Array.isArray(v)) return v.length
    if (v && typeof v === 'object') return Object.keys(v).length
    return 0
  })
  hb.registerHelper('join', (value: unknown, separator: unknown) => {
    const v = arg(value)
    return Array.isArray(v) ? v.map(text).join(text(arg(separator))) : ''
  })
  hb.registerHelper('add', (a: unknown, b: unknown) => toFloat(arg(a)) + toFloat(arg(b)))
  hb.registerHelper('subtract', (a: unknown, b: unknown) => toFloat(arg(a)) - toFloat(arg(b)))
  hb.registerHelper('multiply', (a: unknown, b: unknown) => toFloat(arg(a)) * toFloat(arg(b)))
  hb.registerHelper('divide', (a: unknown, b: unknown) => {
    const d = toFloat(arg(b))
    return d === 0 ? 0 : toFloat(arg(a)) / d
  })
  instance = hb
  return hb
}

/** The brand as GET /settings/brand sends it (snake case). */
export type BrandingValues = Record<string, unknown>

/** buildTemplateData: the root every template reads. */
export function buildContext(input: {
  data: Record<string, unknown>
  branding: BrandingValues
  agency?: Record<string, unknown>
  language: string
  /**
   * Generation metadata the backend flattens at the root
   * (document_generation_render.go): document_number, generated_at…
   */
  meta?: Record<string, unknown>
}): Record<string, unknown> {
  const { data, branding, language } = input
  const b = branding
  const brandingContext: Record<string, unknown> = { ...b }
  const camel: Record<string, string> = {
    companyName: 'company_name',
    companyTagline: 'company_tagline',
    companyEmail: 'company_email',
    companyPhone: 'company_phone',
    companyWebsite: 'company_website',
    companyAddress: 'company_address',
    taxId: 'tax_id',
    logoUrl: 'logo_url',
    logoWidth: 'logo_width',
    logoHeight: 'logo_height',
    stampUrl: 'stamp_url',
    stampWidth: 'stamp_width',
    stampHeight: 'stamp_height',
    primaryColor: 'primary_color',
    secondaryColor: 'secondary_color',
    accentColor: 'accent_color',
    textColor: 'text_color',
    backgroundColor: 'background_color',
    primaryFont: 'primary_font',
    secondaryFont: 'secondary_font',
    fontSize: 'font_size',
    pageSize: 'page_size',
    pageOrientation: 'page_orientation',
    watermarkEnabled: 'watermark_enabled',
    watermarkText: 'watermark_text',
    watermarkOpacity: 'watermark_opacity',
    footerText: 'footer_text',
    footerFontSize: 'footer_font_size',
    address: 'company_address',
    phone: 'company_phone',
    email: 'company_email',
    website: 'company_website',
  }
  for (const [alias, key] of Object.entries(camel)) brandingContext[alias] = b[key]

  const root: Record<string, unknown> = { ...data, data }
  root.branding = brandingContext
  if (input.agency) {
    const own = data.agency
    const agency = { ...input.agency, ...(own && typeof own === 'object' ? own : {}) }
    if (own && typeof own === 'object') root.data = { ...data, agency }
    root.agency = agency
  }
  root.brand = brandingContext
  for (const [key, value] of Object.entries(input.meta ?? {})) {
    if (!(key in root)) root[key] = value
  }
  root.language = language
  // metadata.* resolves only when the data itself has a "metadata" key.
  return root
}

export type RenderResult = { html: string; error?: undefined } | { error: string; html?: undefined }

/** TemplateVersion.RenderableHTML: the CSS goes into a style element before </head>. */
export function withCss(html: string, css?: string): string {
  const style = css?.trim()
  if (!style) return html
  const tag = `<style>\n${style}\n</style>\n`
  const at = html.toLowerCase().indexOf('</head>')
  return at >= 0 ? html.slice(0, at) + tag + html.slice(at) : tag + html
}

/** Renders a template, or says why it cannot be read. */
export function renderTemplate(
  html: string,
  css: string | undefined,
  context: Record<string, unknown>,
): RenderResult {
  try {
    const template = templateEngine().compile(withCss(html, css), { noEscape: false })
    return { html: template(context) }
  } catch (error) {
    return { error: error instanceof Error ? error.message : String(error) }
  }
}

/** Only checks that the template can be read; nothing is rendered. */
export function checkTemplate(html: string): string | null {
  try {
    templateEngine().precompile(html)
    return null
  } catch (error) {
    return error instanceof Error ? error.message : String(error)
  }
}
