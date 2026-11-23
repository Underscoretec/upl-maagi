<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useToast } from '@/composables/useToast'
import { FileText, Loader2, X, Check, Plus, Trash2 } from 'lucide-vue-next'
import { Sheet } from '@/components/ui/sheet'
import { documentApi } from '@/services/documentApi'
import { handleDocumentGenerateError, TemplateNotPublishedError } from '@/utils/documentGenerateError'
import { propertyApi } from '@/services/propertyApi'
import { ownerApi } from '@/services/ownerApi'
import { leaseApi, getLeaseDisplayLabel, type Lease } from '@/services/leaseApi'
import { useAuthStore } from '@/stores/auth'
import type { CreateInvoiceInput } from '@/types/invoice'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import DatePicker from '@/components/ui/DatePicker.vue'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { TemplateField } from '@/types/template'

type TemplateItem = { id?: string; template_id?: string; name: string; is_default?: boolean; IsDefault?: boolean; is_system_template?: boolean }

interface Props {
  isOpen: boolean
  renterId: string
  renterName: string
  /** Renter email for invoice recipient (optional) */
  renterEmail?: string
  /** Renter phone for invoice recipient (optional) */
  renterPhone?: string
  /** Renter code for invoice template (e.g. R-X4TE3) */
  renterCode?: string
  leases: Lease[]
}

const props = defineProps<Props>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'success'): void }>()

const router = useRouter()
const toast = useToast()
const { t, i18next } = useTranslation()
const numLocale = 'fr-FR' // Always use space separators
const authStore = useAuthStore()

const isSubmitting = ref(false)
const error = ref<string | null>(null)

// Template selection (same flow as Generate Invoice page / document generate)
const invoiceTemplates = ref<TemplateItem[]>([])
const selectedDocumentTemplateId = ref('')
const isLoadingTemplates = ref(false)
/** Fields from the default invoice template – used to show additional-field inputs that match the template's items shape */
const invoiceTemplateFields = ref<TemplateField[]>([])
const step = ref<'template' | 'form' | 'preview'>('form')
const previewHtml = ref('')
const isLoadingPreview = ref(false)
const pendingGeneratePayload = ref<Parameters<typeof documentApi.generateDocument>[0] | null>(null)

const today = (): string => new Date().toISOString().split('T')[0] ?? ''

/** Template-driven: each row has one string value per itemProp (label, description, quantity, rent, total, etc.) */
type AdditionalFieldRow = Record<string, string>

/** Item property names the template expects for data.items – from template API or fallback. Drives UI and payload. */
const ITEM_PROPS_FALLBACK = ['label', 'description', 'quantity', 'unit_price', 'total', 'rent', 'charges', 'penalties'] as const
const NUMERIC_ITEM_PROPS = new Set(['quantity', 'rent', 'charges', 'penalties', 'total', 'totalAmount', 'unit_price'])

/** Item props extracted from the selected template's HTML ({{this.xxx}} inside {{#each data.items}}). */
const templateHtmlItemProps = ref<string[]>([])

const itemProps = computed(() => {
  // 1. Prefer props extracted from the actual template HTML (most accurate)
  if (templateHtmlItemProps.value.length > 0) {
    return templateHtmlItemProps.value
  }
  // 2. Use API-provided itemProps if they include numeric columns
  const itemsField = invoiceTemplateFields.value.find((f) => f.name === 'items')
  const props = itemsField?.itemProps ?? []
  if (Array.isArray(props) && props.length > 0) {
    const hasNumeric = props.some((p) => NUMERIC_ITEM_PROPS.has(p))
    if (hasNumeric) return props as string[]
  }
  // 3. Full fallback — covers both simple (label/qty/unit_price/total) and
  //    rental-style (label/rent/charges/penalties/total) templates
  return [...ITEM_PROPS_FALLBACK]
})

/**
 * Extract item property names from template HTML by finding {{this.xxx}}
 * references inside {{#each data.items}} blocks. This is more reliable than
 * the API's field extraction which often only captures the first prop.
 */
function extractItemPropsFromHtml(html: string): string[] {
  // Find content between {{#each data.items}} and {{/each}}
  const eachRegex = /\{\{#each\s+data\.items\}\}([\s\S]*?)\{\{\/each\}\}/gi
  const match = eachRegex.exec(html)
  if (!match?.[1]) return []
  const block = match[1]
  // Extract all {{this.propName}} references
  const propRegex = /\{\{(?:.*?\s)?this\.(\w+)(?:\s|\})/g
  const props = new Set<string>()
  let m: RegExpExecArray | null
  while ((m = propRegex.exec(block)) !== null) {
    if (m[1]) props.add(m[1])
  }
  // Map display-only keys (*Num, *Formatted) back to their base names (rentNum → rent)
  // so the additional-fields form uses the real editable keys
  const displaySuffix = /^(.+?)(Num|Formatted)$/
  const resolved = new Set<string>()
  for (const p of props) {
    const m2 = displaySuffix.exec(p)
    if (m2?.[1]) {
      resolved.add(m2[1]) // rentNum → rent
    } else {
      resolved.add(p)
    }
  }
  return resolved.size > 0 ? [...resolved] : [...props]
}

function parseAmount(v: string | number | undefined): number {
  if (v === undefined || v === null) return 0
  if (typeof v === 'number' && Number.isFinite(v)) return v
  const n = Number.parseFloat(String(v).replace(/\s/g, '').replace(',', '.'))
  return Number.isFinite(n) ? n : 0
}

/** Human-readable label for an item prop (for UI). */
function getItemPropLabel(prop: string): string {
  const key = `renters.invoice.itemProp.${prop}` as const
  const translated = t(key)
  if (translated !== key) return translated
  return prop.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())
}

const form = ref<{
  lease_id: string
  invoice_date: string
  due_date: string
  description: string
  amount: number
  invoice_type: CreateInvoiceInput['invoice_type']
  country_code: string
}>({
  lease_id: '',
  invoice_date: today(),
  due_date: '',
  description: 'Rent',
  amount: 0,
  invoice_type: 'rent',
  country_code: 'SN',
})

const additionalFields = ref<AdditionalFieldRow[]>([])

function toCamelCase(str: string): string {
  const s = str.trim().replace(/\s+/g, ' ')
  if (!s) return ''
  return s
    .split(' ')
    .map((part, i) => {
      const lower = part.toLowerCase().replace(/[^a-z0-9]/gi, '')
      if (!lower) return ''
      return i === 0 ? lower : lower.charAt(0).toUpperCase() + lower.slice(1)
    })
    .join('')
}

function addAdditionalField() {
  const props = itemProps.value
  const row = Object.fromEntries(props.map((p) => [p, '']))
  // Default quantity to 1 so total auto-calculates from unit_price
  if ('quantity' in row) row.quantity = '1'
  additionalFields.value.push(row)
}

/** Total for a generic row: always computed from rent+charges+penalties or quantity × unit_price. */
function additionalRowTotal(row: AdditionalFieldRow): number {
  const rcp = parseAmount(row.rent) + parseAmount(row.charges) + parseAmount(row.penalties)
  if (rcp > 0) return rcp
  // Fallback: quantity × unit_price
  const qty = parseAmount(row.quantity) || 1
  const unitP = parseAmount(row.unit_price)
  return unitP > 0 ? qty * unitP : 0
}

/** Props that are auto-calculated and should be read-only */
const AUTO_CALC_PROPS = new Set(['total', 'totalAmount'])

// Auto-calculate total in additional field rows (always keep in sync)
watch(additionalFields, (rows) => {
  for (const row of rows) {
    const computed = additionalRowTotal(row)
    if (computed > 0) {
      row.total = String(computed)
      if ('totalAmount' in row) row.totalAmount = String(computed)
    }
  }
}, { deep: true })

function removeAdditionalField(index: number) {
  additionalFields.value.splice(index, 1)
}

/** Whether row has a label (first text-like prop). */
function rowLabel(row: AdditionalFieldRow): string {
  const label = row.label ?? row.description ?? row.name ?? ''
  return String(label).trim()
}

const invoiceDate = computed({
  get: () => form.value.invoice_date || today(),
  set: (v: string) => { form.value.invoice_date = v },
})

const dueDate = computed({
  get: () => form.value.due_date,
  set: (v: string) => { form.value.due_date = v },
})

const selectedLease = computed(() =>
  props.leases.find((l) => l.id === form.value.lease_id),
)

const isRentInvoice = computed(() => form.value.invoice_type === 'rent')

/** Total monthly amount the renter actually owes — base rent + monthly recurring fees.
 *  Backend exposes this as `lease.total_monthly_charges`; falls back to bare rent when not set. */
function leaseTotalMonthly(lease: Lease | undefined): number {
  return lease?.total_monthly_charges?.amount ?? lease?.monthly_rent?.amount ?? 0
}

/** For rent: use lease total_monthly_charges (rent + recurring fees);
 *  for other types (deposit, maintenance, penalty, other): use entered amount */
const effectiveAmount = computed(() => {
  if (form.value.invoice_type === 'rent') {
    const total = leaseTotalMonthly(selectedLease.value)
    if (total > 0) return total
  }
  return form.value.amount
})

/** Space-grouped string for displaying amounts (350000 → "350 000"). */
function fmtSpaced(n: number): string {
  return Math.round(n).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

/** "loyer 350 000 + 10 000 de charges" — only renders when fees are bundled into the rent total. */
const rentPlusFeesSubtitle = computed<string>(() => {
  const baseRent = selectedLease.value?.monthly_rent?.amount
  if (!baseRent || baseRent === effectiveAmount.value) return ''
  const fees = effectiveAmount.value - baseRent
  if (fees <= 0) return ''
  return t('renters.invoice.rentPlusFees', {
    rent: fmtSpaced(baseRent),
    fees: fmtSpaced(fees),
    defaultValue: 'rent {{rent}} + {{fees}} in fees',
  })
})

const canSubmit = computed(() => {
  const hasLease = !!form.value.lease_id && !!selectedLease.value
  const hasDates = !!form.value.invoice_date && !!form.value.due_date
  const hasDescription = !!form.value.description.trim()
  const hasAmount = isRentInvoice.value
    ? leaseTotalMonthly(selectedLease.value) > 0
    : form.value.amount > 0
  return hasLease && hasDates && hasDescription && hasAmount
})

// Auto-calculate due date: +7 days when invoice date is selected (enterprise standard)
watch(
  () => form.value.invoice_date,
  (d) => {
    if (!d) return
    const invDate = new Date(d)
    invDate.setDate(invDate.getDate() + 7)
    form.value.due_date = invDate.toISOString().split('T')[0] ?? ''
  },
)
async function loadInvoiceTemplates() {
  isLoadingTemplates.value = true
  invoiceTemplates.value = []
  selectedDocumentTemplateId.value = ''
  try {
    const [defaultResult, listResponse] = await Promise.all([
      documentApi.getDefaultTemplateWithFields('invoice').catch(() => ({ template: null, fields: [] })),
      documentApi.listTemplates('invoice'),
    ])
    invoiceTemplateFields.value = defaultResult.fields ?? []
    // Extract actual item columns from the template HTML (more reliable than API field extraction)
    const tplHtml = (defaultResult.template as { html_template?: string })?.html_template ?? ''
    if (tplHtml) {
      const extracted = extractItemPropsFromHtml(tplHtml)
      templateHtmlItemProps.value = extracted
    }
    const templates = (listResponse.templates ?? listResponse.Templates ?? []) as TemplateItem[]
    // Only list default template(s) for invoice on generate flow, not all templates.
    // Prefer custom (non-system) defaults over system defaults — if a user created
    // their own template and set it as default, hide the system one.
    const defaultsOnly = templates.filter((t) => t.is_default === true || t.IsDefault === true)
    const customDefaults = defaultsOnly.filter((t) => t.is_system_template === false)
    invoiceTemplates.value = customDefaults.length > 0 ? customDefaults : defaultsOnly
    const defaultTpl = defaultResult.template
    if (defaultTpl) {
      const id = defaultTpl.id ?? (defaultTpl as { template_id?: string }).template_id ?? ''
      if (id) selectedDocumentTemplateId.value = id
    }
    if (!selectedDocumentTemplateId.value && defaultsOnly.length) {
      const fallback = defaultsOnly[0]
      selectedDocumentTemplateId.value = fallback?.id ?? fallback?.template_id ?? ''
    }
  } catch (err) {
    console.warn('Failed to load invoice templates:', err)
  } finally {
    isLoadingTemplates.value = false
  }
}

watch(
  () => props.isOpen,
  (open) => {
    if (open) {
      error.value = null
      step.value = 'form'
      previewHtml.value = ''
      pendingGeneratePayload.value = null
      additionalFields.value = []
      form.value.lease_id = props.leases[0]?.id ?? ''
      form.value.invoice_date = today()
      form.value.due_date = ''
      form.value.description = t('invoices.type.rent', 'Rent')
      form.value.amount = leaseTotalMonthly(selectedLease.value)
      form.value.invoice_type = 'rent'
      form.value.country_code = 'SN'
      loadInvoiceTemplates().then(() => {
        // Show template step only when multiple default templates exist (user needs to choose).
        // When exactly one, it's already auto-selected — go straight to form.
        if (invoiceTemplates.value.length > 1) {
          step.value = 'template'
        }
      })
    }
  },
)
watch(selectedLease, (lease) => {
  const total = leaseTotalMonthly(lease)
  if (total > 0 && form.value.invoice_type === 'rent') {
    form.value.amount = total
  } else if (total > 0 && form.value.amount === 0) {
    form.value.amount = total
  }
}, { immediate: true })

watch(() => form.value.invoice_type, (type) => {
  // `rent` was removed from the invoice_type union recently. Compare via
  // string cast so the runtime guard still works for any legacy data.
  const t0 = String(type)
  if (t0 === 'rent') {
    const total = leaseTotalMonthly(selectedLease.value)
    if (total > 0) {
      form.value.description = t('invoices.type.rent', 'Rent')
      form.value.amount = total
    }
  } else {
    form.value.description = t(`invoices.type.${type}`, type === 'deposit' ? 'Deposit' : type === 'maintenance' ? 'Maintenance' : type === 'penalty' ? 'Penalty' : 'Other')
  }
})

/** Format address for document template */
function formatAddressForDoc(addr: unknown): string {
  if (typeof addr === 'string') return addr.trim()
  if (addr && typeof addr === 'object') {
    const o = addr as Record<string, unknown>
    const parts = [o.street, o.city, o.country].filter((v) => typeof v === 'string' && v)
    return parts.length ? (parts as string[]).join(', ') : ''
  }
  return ''
}

const FRENCH_MONTHS = ['Janvier', 'Février', 'Mars', 'Avril', 'Mai', 'Juin', 'Juillet', 'Août', 'Septembre', 'Octobre', 'Novembre', 'Décembre']
/** Format YYYY-MM to "Mars 2026" for template period */
function formatPeriodForTemplate(monthStr: string): string {
  if (!monthStr || monthStr.length < 7) return monthStr
  const parts = monthStr.split('-')
  const y = Number(parts[0])
  const m = parts[1] !== undefined ? Number(parts[1]) : NaN
  if (Number.isNaN(y) || Number.isNaN(m) || m < 1 || m > 12) return monthStr
  return `${FRENCH_MONTHS[m - 1]} ${y}`
}

/** French number-to-words for invoice totals. Handles 0 up to ~999 999 999 999.
 *  Examples: 360 000 → "trois cent soixante mille",
 *            1 000 390 000 → "un milliard trois cent quatre-vingt-dix mille". */
function numberToWordsFrench(n: number): string {
  const abs = Math.floor(Math.abs(n))
  if (abs === 0) return 'zéro'
  const ones = ['', 'un', 'deux', 'trois', 'quatre', 'cinq', 'six', 'sept', 'huit', 'neuf']
  const teens = ['dix', 'onze', 'douze', 'treize', 'quatorze', 'quinze', 'seize', 'dix-sept', 'dix-huit', 'dix-neuf']
  const tens = ['', '', 'vingt', 'trente', 'quarante', 'cinquante', 'soixante', 'soixante', 'quatre-vingt', 'quatre-vingt']
  function upTo99(x: number): string {
    if (x === 0) return ''
    if (x < 10) return ones[x] ?? ''
    if (x < 20) return teens[x - 10] ?? ''
    if (x < 70) return (tens[Math.floor(x / 10)] ?? '') + (x % 10 === 0 ? '' : '-' + (ones[x % 10] ?? ''))
    if (x < 80) return 'soixante-' + upTo99(x - 60)
    if (x === 80) return 'quatre-vingts'
    if (x < 100) return 'quatre-vingt-' + upTo99(x - 80)
    return ''
  }
  function upTo999(x: number): string {
    if (x === 0) return ''
    if (x < 100) return upTo99(x)
    const h = Math.floor(x / 100)
    const r = x % 100
    // "cent" takes a final 's' only when plural AND not followed by another number (e.g. "deux cents" but "deux cent un").
    const cent = h === 1 ? 'cent' : upTo99(h) + (r === 0 ? ' cents' : ' cent')
    return r === 0 ? cent : cent + ' ' + upTo99(r)
  }
  // Build by scale. "mille" is invariable; "million" and "milliard" are nouns and take 's' when plural.
  const parts: string[] = []
  const billions = Math.floor(abs / 1_000_000_000)
  const millions = Math.floor((abs % 1_000_000_000) / 1_000_000)
  const thousands = Math.floor((abs % 1_000_000) / 1000)
  const rest = abs % 1000
  if (billions > 0) {
    parts.push((billions === 1 ? 'un' : upTo999(billions)) + ' ' + (billions === 1 ? 'milliard' : 'milliards'))
  }
  if (millions > 0) {
    parts.push((millions === 1 ? 'un' : upTo999(millions)) + ' ' + (millions === 1 ? 'million' : 'millions'))
  }
  if (thousands > 0) {
    parts.push(thousands === 1 ? 'mille' : upTo999(thousands) + ' mille')
  }
  if (rest > 0) parts.push(upTo999(rest))
  return parts.join(' ')
}

/** Build invoice data and generate payload (shared by preview and submit). Uses lease invoice-preview from backend when available. */
async function buildInvoicePayload(): Promise<{
  dataToUse: Record<string, unknown>
  generatePayload: Parameters<typeof documentApi.generateDocument>[0]
}> {
  if (!selectedLease.value) throw new Error('No lease selected')
  const lease = selectedLease.value
  let ownerId = lease.landlord_id || (lease as unknown as { owner_id?: string }).owner_id
  if (!ownerId && lease.property_id) {
    const property = await propertyApi.getPropertyById(lease.property_id)
    ownerId = property?.owner_id ?? ''
  }
  if (!ownerId) throw new Error(t('invoices.errors.ownerRequired', 'Property owner is required for this lease.'))

  const invoiceDate =
    form.value.invoice_date.includes('T') ? form.value.invoice_date.split('T')[0] : form.value.invoice_date
  const month = form.value.invoice_date.slice(0, 7)

  // Localize the rent line ourselves — backend's i18n may return English ("Rent for May 2026")
  // which then renders in the PDF regardless of `language: 'fr'`. Build the French label here.
  const localizeLineDescription = (raw: string, category: string | undefined, periodLabel: string): string => {
    const lang = (i18next?.language || 'fr').slice(0, 2)
    if (lang === 'en') return raw || 'Line item'
    if (category === 'rent') return `Loyer ${periodLabel}`
    // Backend ships English strings like "Unpaid balance Sep 2023 - Apr 2026" — translate the prefix.
    if (raw && /^Unpaid balance\b/i.test(raw)) return raw.replace(/^Unpaid balance/i, 'Impayés')
    if (raw && /^Maintenance\b/i.test(raw)) return raw.replace(/^Maintenance/i, 'Entretien')
    return raw || 'Ligne'
  }

  let items: Array<{ name: string; quantity: number; unitPrice: number; taxAmount: number; totalAmount: number; category?: string }>
  let total: number
  let currency = 'XOF'
  let dueDate: string

  const previewPeriodLabel = formatPeriodForTemplate(month)

  const preview = await leaseApi.getLeaseInvoicePreview(lease.id, month).catch(() => null)
  if (preview?.items?.length && preview.subtotal_amount != null && preview.total_amount != null) {
    items = preview.items.map((it) => {
      const unitPrice = it.unit_price?.amount ?? 0
      const category = (it as { category?: string }).category
      return {
        name: localizeLineDescription(it.description, category, previewPeriodLabel),
        quantity: it.quantity,
        unitPrice,
        taxAmount: 0,
        totalAmount: it.quantity * unitPrice,
        category,
      }
    })
    total = preview.total_amount.amount
    currency = preview.total_amount.currency || currency
    dueDate = (preview.due_date
      ? (preview.due_date.includes('T') ? preview.due_date.split('T')[0] : preview.due_date.slice(0, 10))
      : (form.value.due_date ? (form.value.due_date.includes('T') ? form.value.due_date.split('T')[0] : form.value.due_date) : '')) ?? ''
  } else {
    const amount = effectiveAmount.value
    items = [
      {
        name: form.value.description.trim(),
        quantity: 1,
        unitPrice: amount,
        taxAmount: 0,
        totalAmount: amount,
        category: form.value.invoice_type === 'rent' ? 'rent' : 'fee',
      },
    ]
    total = amount
    dueDate = (form.value.due_date ? (form.value.due_date.includes('T') ? form.value.due_date.split('T')[0] : form.value.due_date) : '') ?? ''
  }

  const invoiceNumber = `INV-${new Date().getFullYear()}-${String(Date.now()).slice(-6)}`

  let ownerData: { name: string; companyName?: string; phone?: string; email?: string; ownerCode?: string }
  try {
    const owner = await ownerApi.getOwnerById(ownerId)
    ownerData = {
      name: [owner?.first_name, owner?.last_name].filter(Boolean).join(' ').trim() || 'Property Owner',
      companyName: owner?.company_name,
      phone: owner?.phone,
      email: owner?.email,
      ownerCode: (owner as { owner_code?: string })?.owner_code,
    }
  } catch {
    ownerData = { name: 'Property Owner' }
  }

  const renterData = {
    name: props.renterName,
    email: props.renterEmail ?? '',
    phone: props.renterPhone ?? '',
  }

  // Fetch full property once for template-shaped data (city, type) and for propertyData
  let propertyData: { title: string; property_code?: string; address: string }
  let propertyCity = 'Abidjan'
  let propertyType = 'Appartement'
  if (lease.property) {
    const addr = (lease.property as { address?: unknown }).address
    propertyData = {
      title: lease.property.title,
      property_code: (lease.property as { property_code?: string }).property_code,
      address: formatAddressForDoc(addr) || (lease.property.title ?? ''),
    }
    if (addr && typeof addr === 'object' && 'city' in addr && typeof (addr as { city?: string }).city === 'string') {
      propertyCity = (addr as { city: string }).city
    }
    propertyType = (lease.property as { property_type?: string }).property_type || propertyType
  } else {
    propertyData = { title: lease.property_id, address: '' }
  }
  if (lease.property_id && (!lease.property || !lease.property.title)) {
    try {
      const property = await propertyApi.getPropertyById(lease.property_id)
      if (property?.title) {
        propertyData = {
          title: property.title,
          property_code: (property as { property_code?: string }).property_code,
          address: formatAddressForDoc((property as { address?: unknown }).address) || property.title,
        }
        const addr = (property as { address?: { city?: string } }).address
        if (addr?.city) propertyCity = addr.city
        propertyType = (property as { property_type?: string }).property_type || propertyType
      }
    } catch {
      // keep propertyData as-is
    }
  }
  if (!propertyData.address) propertyData.address = propertyData.title

  // Correspondent (left box)
  const user = authStore.user
  const correspondent = user
    ? {
        name: [user.firstName, user.lastName].filter(Boolean).join(' ').trim() || user.email || 'User',
        email: user.email ?? '',
        phone: user.phone ?? '',
      }
    : { name: '', email: '', phone: '' }

  /** Format number with space thousands separator */
  function fmtNum(n: number): string {
    return Math.round(n).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  }
  function fmtCur(n: number, cur: string): string {
    const formatted = fmtNum(n)
    if (cur === 'XOF' || cur === 'CFA') return `${formatted} FCFA`
    if (cur === 'EUR') return `€${formatted}`
    if (cur === 'USD') return `$${formatted}`
    return `${formatted} ${cur}`
  }

  // Map any line to a generic item so any template finds the keys it expects (label, description, quantity, unit_price, total, rent, charges, penalties, etc.)
  // Buckets the value into rent / charges / penalties columns based on the line's category
  // so the PDF's three-column layout (LOYER / CHARGES / PÉNALITÉS) reflects what each charge actually is.
  function toGenericItem(
    source: { name?: string; quantity?: number; unitPrice?: number; totalAmount?: number; category?: string } | Record<string, string>,
    cur: string,
  ): Record<string, unknown> {
    const isLeaseLine = 'unitPrice' in source && typeof (source as { quantity?: number }).quantity === 'number'
    const name = isLeaseLine ? (source as { name: string }).name : (rowLabel(source as AdditionalFieldRow) || (source as Record<string, string>).label || (source as Record<string, string>).description)
    const qty = isLeaseLine ? (source as { quantity: number }).quantity : parseAmount((source as Record<string, string>).quantity) || 1
    const unitP = isLeaseLine ? (source as { unitPrice: number }).unitPrice : parseAmount((source as Record<string, string>).unit_price) || additionalRowTotal(source as AdditionalFieldRow) || 0
    const tot = isLeaseLine ? (source as { totalAmount: number }).totalAmount : additionalRowTotal(source as AdditionalFieldRow)
    const lineTotal = isLeaseLine ? (source as { totalAmount: number }).totalAmount : 0
    const category = isLeaseLine ? (source as { category?: string }).category : ''
    // Bucket the line's amount into the right column. 'rent' goes into rent; 'penalty' into penalties;
    // 'fee' / 'maintenance' / 'amenity' (or anything non-rent) into charges. Manual rows still use their explicit fields.
    const isPenalty = category === 'penalty'
    const isCharge = category && category !== 'rent' && category !== 'penalty'
    const r = isLeaseLine
      ? (category === 'rent' || !category ? lineTotal : 0)
      : parseAmount((source as Record<string, string>).rent)
    const c = isLeaseLine
      ? (isCharge ? lineTotal : 0)
      : parseAmount((source as Record<string, string>).charges)
    const p = isLeaseLine
      ? (isPenalty ? lineTotal : 0)
      : parseAmount((source as Record<string, string>).penalties)
    const totalVal = tot || (r + c + p) || unitP * qty
    // Derive unit_price from total/qty when not explicitly set (so any template shape works)
    const effectiveUnitP = unitP || (qty > 0 ? Math.round(totalVal / qty) : totalVal)
    // For lease lines we bucket explicitly by category, so r/c/p reflect the right column already
    // (zero is meaningful — don't fall back to totalVal). For manual rows the user fills the
    // columns explicitly too, but the original fallback to totalVal kept BC for label-only rows.
    const rentDisplay = isLeaseLine ? r : (r || (c + p > 0 ? 0 : totalVal))
    return {
      label: name,
      description: name,
      quantity: qty,
      unit_price: { amount: effectiveUnitP, currency: cur },
      total: totalVal,
      totalAmount: totalVal,
      rent: rentDisplay,
      charges: c,
      penalties: p,
      // Pre-formatted strings (space-grouped, no commas) for templates
      unitPriceFormatted: fmtCur(effectiveUnitP, cur),
      totalFormatted: fmtCur(totalVal, cur),
      rentFormatted: fmtCur(rentDisplay, cur),
      chargesFormatted: fmtCur(c, cur),
      penaltiesFormatted: fmtCur(p, cur),
      // Number-only (no currency suffix)
      rentNum: fmtNum(rentDisplay),
      chargesNum: fmtNum(c),
      penaltiesNum: fmtNum(p),
      totalNum: fmtNum(totalVal),
    }
  }

  const templateItems: Record<string, unknown>[] = items.map((it) => toGenericItem(it, currency))
  let additionalTotal = 0
  for (const row of additionalFields.value) {
    if (rowLabel(row)) {
      templateItems.push(toGenericItem(row, currency))
      additionalTotal += additionalRowTotal(row)
    }
  }
  // Include additional field amounts in the invoice total
  const grandTotal = total + additionalTotal
  // Sum rent/charges/penalties columns from all items for the template's total row
  let totalRent = 0
  let totalCharges = 0
  let totalPenalties = 0
  for (const item of templateItems) {
    totalRent += Number(item.rent ?? 0)
    totalCharges += Number(item.charges ?? 0)
    totalPenalties += Number(item.penalties ?? 0)
  }
  const totalInWords = `${numberToWordsFrench(grandTotal)} francs CFA`
  const period = formatPeriodForTemplate(month)
  const leaseStart = lease.start_date ? String(lease.start_date).slice(0, 10) : ''
  const leaseEnd = lease.end_date ? String(lease.end_date).slice(0, 10) : ''
  const durationMonths = leaseStart && leaseEnd
    ? Math.max(1, Math.round((new Date(leaseEnd).getTime() - new Date(leaseStart).getTime()) / (30.44 * 24 * 60 * 60 * 1000)))
    : 12
  const duration = `${durationMonths} mois`
  const monthlyRent = lease.monthly_rent?.amount ?? total
  const penaltyRate = lease.lease_terms?.late_fee_percentage ?? 5
  const penaltyAmount = Math.round((monthlyRent * (penaltyRate / 100)))

  // Template-shaped property (Facture / Avis d'échéance) – template expects data.property.ownerCode, .type, .location, etc.
  const propertyTemplate = {
    ...propertyData,
    ownerCode: ownerData.ownerCode ?? '',
    type: propertyType,
    location: propertyData.address,
    duration,
    contractCode: lease.lease_number ?? lease.id.slice(0, 8),
    startDate: leaseStart,
    startDateShort: fmtDateShort(leaseStart),
    monthlyRent,
    charges: 0,
    paymentMode: 'Virement bancaire',
  }

  // Template-shaped tenant (Facture uses data.tenant)
  const tenantTemplate = {
    code: props.renterCode || (lease as unknown as { renter_code?: string }).renter_code || '',
    name: props.renterName,
    phone: props.renterPhone ?? '',
  }

  // Title built with POC naming convention: "{Type} - {Entity} - {Period}"
  // e.g. "Rental Invoice - John Doe - 2026-04". Falls back to preview title
  // only if neither renter nor month is known.
  const invoiceTitle = (() => {
    const typeLabel = 'Rental Invoice'
    const entityLabel = props.renterName || preview?.renter_id || ''
    const periodLabel = month || preview?.month || ''
    if (entityLabel && periodLabel) return `${typeLabel} - ${entityLabel} - ${periodLabel}`
    return preview?.title ?? `${typeLabel}${periodLabel ? ` - ${periodLabel}` : ''}`
  })()

  // Pre-formatted dates for templates where formatDate helper may not be available
  function fmtDateLong(dateStr: string): string {
    if (!dateStr) return ''
    const d = new Date(dateStr)
    if (Number.isNaN(d.getTime())) return dateStr
    return d.toLocaleDateString('en-US', { month: 'long', day: '2-digit', year: 'numeric' })
  }
  function fmtDateShort(dateStr: string): string {
    if (!dateStr) return ''
    const d = new Date(dateStr)
    if (Number.isNaN(d.getTime())) return dateStr
    return d.toLocaleDateString('fr-FR') // DD/MM/YYYY
  }

  const dataToUse: Record<string, unknown> = {
    invoiceNumber,
    invoiceDate,
    invoiceDateLong: fmtDateLong(invoiceDate ?? ''),
    invoiceDateShort: fmtDateShort(invoiceDate ?? ''),
    dueDate,
    dueDateLong: fmtDateLong(dueDate ?? ''),
    dueDateShort: fmtDateShort(dueDate ?? ''),
    status: 'unpaid',
    isPaid: false,
    currency,
    subtotal: grandTotal,
    taxAmount: 0,
    total: grandTotal,
    amountPaid: 0,
    balanceDue: grandTotal,
    owner: ownerData,
    renter: renterData,
    property: propertyTemplate,
    lease_id: lease.id,
    correspondent,
    // Template-shaped fields for Facture / Avis d'échéance (data.tenant, data.period, data.property, data.items)
    tenant: tenantTemplate,
    period,
    city: propertyCity,
    totalRent,
    totalCharges,
    totalPenalties,
    totalInWords,
    // Pre-formatted totals (space-grouped) for templates that use {{data.totalFormatted}} etc.
    totalFormatted: fmtCur(grandTotal, currency),
    subtotalFormatted: fmtCur(grandTotal, currency),
    totalRentFormatted: fmtCur(totalRent, currency),
    totalChargesFormatted: fmtCur(totalCharges, currency),
    totalPenaltiesFormatted: fmtCur(totalPenalties, currency),
    monthlyRentFormatted: fmtCur(monthlyRent, currency),
    penaltyAmountFormatted: fmtCur(penaltyAmount, currency),
    // Number-only versions (no currency suffix) — use in tables where currency is shown once in header
    totalNum: fmtNum(grandTotal),
    subtotalNum: fmtNum(grandTotal),
    totalRentNum: fmtNum(totalRent),
    totalChargesNum: fmtNum(totalCharges),
    totalPenaltiesNum: fmtNum(totalPenalties),
    monthlyRentNum: fmtNum(monthlyRent),
    penaltyAmountNum: fmtNum(penaltyAmount),
    // Currency code for showing once in header
    currencyLabel: currency === 'XOF' || currency === 'CFA' ? 'FCFA' : currency,
    signatureTitle: 'Service Comptabilité',
    penaltyRate,
    penaltyAmount,
    items: templateItems,
    // Lease-preview / generic invoice shape so templates using description, unit_price, subtotal_amount, total_amount work
    title: invoiceTitle,
    subtotal_amount: { amount: grandTotal, currency },
    total_amount: { amount: grandTotal, currency },
    ...(preview?.property_id && { property_id: preview.property_id }),
    ...(preview?.unit_id && { unit_id: preview.unit_id }),
    ...(preview?.renter_id && { renter_id: preview.renter_id }),
    ...(preview?.month && { month: preview.month }),
  }

  const additionalFieldsList = additionalFields.value
    .filter((row) => rowLabel(row))
    .map((row) => {
      const out: Record<string, unknown> = {}
      for (const prop of itemProps.value) {
        const val = row[prop]
        if (NUMERIC_ITEM_PROPS.has(prop)) out[prop] = parseAmount(val)
        else out[prop] = val ?? ''
      }
      if (!('total' in out) || (out.total as number) === 0) {
        out.total = additionalRowTotal(row)
        out.totalAmount = out.total
      }
      return out
    })
  if (additionalFieldsList.length > 0) {
    dataToUse.additionalFields = additionalFieldsList
  }
  for (const row of additionalFields.value) {
    const label = rowLabel(row)
    if (!label) continue
    const key = toCamelCase(label)
    if (key) dataToUse[key] = String(additionalRowTotal(row))
  }

  // Use the user's UI language for the rendered document (matches PoC which hardcodes 'fr').
  // Falls back to 'fr' since most templates target Côte d'Ivoire.
  const docLanguage = (i18next?.language || 'fr').slice(0, 2) === 'en' ? 'en' : 'fr'

  const generatePayload: Parameters<typeof documentApi.generateDocument>[0] = {
    document_type: 'invoice',
    language: docLanguage,
    // Top-level `title` is persisted by the backend as document.title.
    // Must match POC format: "{Type} - {Entity} - {Period}".
    title: invoiceTitle,
    data: dataToUse,
    related_entity: `lease:${lease.id}`,
  }
  if (selectedDocumentTemplateId.value) {
    generatePayload.template_id = selectedDocumentTemplateId.value
  }
  return { dataToUse, generatePayload }
}

async function handlePreview() {
  if (!canSubmit.value || !selectedLease.value) return
  const templateId =
    selectedDocumentTemplateId.value ||
    (invoiceTemplates.value[0] && (invoiceTemplates.value[0].id ?? invoiceTemplates.value[0].template_id))
  if (!templateId) {
    toast.error(t('renters.invoice.noTemplate', 'Select an invoice template first.'))
    return
  }
  error.value = null
  isLoadingPreview.value = true
  try {
    const { dataToUse, generatePayload } = await buildInvoicePayload()
    pendingGeneratePayload.value = generatePayload
    const previewLanguage = (i18next?.language || 'fr').slice(0, 2) === 'en' ? 'en' : 'fr'
    const result = await documentApi.previewTemplate(templateId, { data: dataToUse }, previewLanguage)
    previewHtml.value = result.html || ''
    step.value = 'preview'
  } catch (err: unknown) {
    if (err instanceof TemplateNotPublishedError) {
      handleDocumentGenerateError(err, { toast, router, t })
      return
    }
    const msg = (err as { message?: string })?.message || t('invoices.errors.createFailed', 'Failed to preview invoice')
    error.value = msg
    toast.error(msg)
  } finally {
    isLoadingPreview.value = false
  }
}

async function handleSubmit() {
  if (!canSubmit.value || !selectedLease.value) return
  isSubmitting.value = true
  error.value = null
  try {
    const { generatePayload } = await buildInvoicePayload()
    await documentApi.generateDocument(generatePayload)
    emit('success')
    emit('close')
  } catch (err: unknown) {
    if (err instanceof TemplateNotPublishedError) {
      handleDocumentGenerateError(err, { toast, router, t })
      return
    }
    const msg = (err as { response?: { data?: { message?: string } }; message?: string })?.response?.data?.message
      || (err as Error)?.message
      || t('invoices.errors.createFailed', 'Failed to create invoice')
    error.value = msg
  } finally {
    isSubmitting.value = false
  }
}

async function handleGenerateFromPreview() {
  if (!pendingGeneratePayload.value) return
  isSubmitting.value = true
  error.value = null
  try {
    await documentApi.generateDocument(pendingGeneratePayload.value)
    pendingGeneratePayload.value = null
    previewHtml.value = ''
    step.value = 'form'
    emit('success')
    emit('close')
  } catch (err: unknown) {
    if (err instanceof TemplateNotPublishedError) {
      handleDocumentGenerateError(err, { toast, router, t })
      return
    }
    const msg = (err as { response?: { data?: { message?: string } }; message?: string })?.response?.data?.message
      || (err as Error)?.message
      || t('invoices.errors.createFailed', 'Failed to create invoice')
    error.value = msg
  } finally {
    isSubmitting.value = false
  }
}

function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Sheet
    :open="isOpen"
    direction="right"
    size="half"
    @update:open="(v: boolean) => { if (!v) emit('close') }"
  >
    <div class="flex h-full flex-col w-full">
      <!-- Header: breadcrumb-style context + muted icon (enterprise design language) -->
      <div class="flex shrink-0 items-center justify-between border-b border-slate-200 px-4 py-3">
        <div class="min-w-0 flex items-center gap-2">
          <FileText class="w-5 h-5 shrink-0 text-slate-400" aria-hidden="true" />
          <div>
            <h2 id="generate-invoice-title" class="text-lg font-semibold text-slate-900">
              {{ t('renters.invoice.generateFor', 'Generate Invoice for') }} <strong class="font-semibold text-slate-900">{{ renterName }}</strong>
            </h2>
            <p class="text-xs text-slate-500 mt-0.5 truncate">
              {{ t('renters.invoice.generateDescription', 'Create an invoice for this renter. Lease and amount are required.') }}
            </p>
          </div>
        </div>
        <button
          type="button"
          class="ml-2 rounded-lg p-2 text-slate-500 hover:bg-slate-100 hover:text-slate-700 shrink-0 transition-colors"
          aria-label="Close"
          @click="close()"
        >
          <X class="h-5 w-5" />
        </button>
      </div>

      <!-- Content -->
      <div class="flex-1 overflow-y-auto p-12">
        <p v-if="leases.length === 0" class="text-sm text-[#64748B] py-4">
          {{ t('renters.invoice.noLeases', 'This renter has no leases. Add a lease first to generate invoices.') }}
        </p>

        <!-- Step 1: Select template (when multiple default templates, same flow as document generate) -->
        <template v-else-if="step === 'template'">
          <h3 class="text-sm font-semibold text-[#0F172A] mb-2">
            {{ t('documents.generate.selectTemplateStep', 'Select Template') }}
          </h3>
          <p class="text-xs text-[#64748B] mb-4">
            {{ t('documents.generate.multipleDefaultsHint', 'More than one default template is set. Choose which one to use for this document.') }}
          </p>
          <div v-if="isLoadingTemplates" class="flex items-center justify-center py-8">
            <Loader2 class="w-8 h-8 animate-spin text-[#64748B]" />
          </div>
          <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-3 mb-4">
            <button
              v-for="tpl in invoiceTemplates"
              :key="tpl.id ?? tpl.template_id"
              type="button"
              :aria-pressed="selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')"
              @click="selectedDocumentTemplateId = tpl.id ?? tpl.template_id ?? ''"
              :class="[
                'relative flex flex-col items-center text-center rounded-xl border-2 p-4 transition-all min-h-[120px]',
                'hover:border-primary-500 hover:bg-primary-50/30',
                selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')
                  ? 'border-primary-600 bg-primary-50/50 ring-2 ring-primary-600 ring-offset-2'
                  : 'border-[#E2E8F0] bg-white',
              ]"
            >
              <div
                :class="[
                  'flex items-center justify-center w-10 h-10 rounded-lg mb-2',
                  selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')
                    ? 'bg-primary-600 text-white'
                    : 'bg-[#F1F5F9] text-[#64748B]',
                ]"
              >
                <FileText class="h-5 w-5" />
              </div>
              <span class="text-sm font-semibold text-[#0F172A] line-clamp-2">
                {{ tpl.name || t('documents.noTemplateSelected', 'Untitled Template') }}
              </span>
              <span v-if="tpl.is_default || tpl.IsDefault" class="text-xs text-[#64748B] mt-0.5">
                {{ t('documents.defaultTemplate.isDefault', 'Default') }}
              </span>
              <span
                v-if="selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')"
                class="absolute top-2 right-2 flex h-5 w-5 items-center justify-center rounded-full bg-primary-600 text-white"
                aria-hidden="true"
              >
                <Check class="h-3 w-3" />
              </span>
            </button>
          </div>
          <div class="flex justify-end gap-2 pt-2 border-t border-[#E2E8F0]">
            <button type="button" @click="close" class="px-4 py-2 rounded-md border border-[#E2E8F0] hover:bg-[#F8FAFC] text-[#0F172A]">
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              :disabled="!selectedDocumentTemplateId"
              @click="step = 'form'"
              class="px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50 inline-flex items-center gap-2"
            >
              {{ t('common.buttons.continue', 'Continue') }}
            </button>
          </div>
        </template>

        <form v-else-if="step === 'form'" @submit.prevent="handleSubmit" class="space-y-5">
          <!-- Lease selector: human-readable label + technical ID pill -->
          <div class="space-y-2">
            <Label for="lease">{{ t('renters.invoice.lease', 'Lease') }}</Label>
            <!-- Single lease: show as static text -->
            <div v-if="leases.length === 1" class="flex items-center gap-2 w-full px-3 py-2 rounded-2xl border border-zinc-200 bg-zinc-50 text-sm text-zinc-900">
              <span class="truncate">{{ selectedLease ? getLeaseDisplayLabel(selectedLease) : '—' }}</span>
            </div>
            <!-- Multiple leases: show dropdown -->
            <Select v-else :model-value="form.lease_id" @update:model-value="(val) => form.lease_id = String(val)" required>
              <SelectTrigger id="lease" class="flex items-center gap-2 w-full">
                <SelectValue :placeholder="t('renters.invoice.selectLease', 'Select a lease')">
                  <template v-if="selectedLease">
                    <span class="truncate">{{ getLeaseDisplayLabel(selectedLease) }}</span>
                  </template>
                </SelectValue>
              </SelectTrigger>
              <SelectContent>
                <SelectItem
                  v-for="l in leases"
                  :key="l.id"
                  :value="l.id"
                  class="flex items-center justify-between gap-2"
                >
                  <span class="truncate">{{ getLeaseDisplayLabel(l) }}</span>
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <!-- Row: Invoice Date + Due Date (side-by-side for better scanning) -->
          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-2">
              <Label for="invoice_date">{{ t('invoices.form.invoiceDate', 'Invoice date') }}</Label>
              <DatePicker
                id="invoice_date"
                v-model="invoiceDate"
                :placeholder="t('invoices.form.selectInvoiceDate', 'Select date')"
              />
            </div>
            <div class="space-y-2">
              <Label for="due_date">{{ t('invoices.form.dueDate', 'Due date') }}</Label>
              <DatePicker
                id="due_date"
                v-model="dueDate"
                :placeholder="t('invoices.form.selectDueDate', 'Select date')"
              />
            </div>
          </div>

          <div class="space-y-2">
            <Label for="invoice_type">{{ t('invoices.form.type', 'Type') }}</Label>
            <Select v-model="form.invoice_type">
              <SelectTrigger id="invoice_type">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="rent">{{ t('invoices.type.rent', 'Rent') }}</SelectItem>
                <SelectItem value="deposit">{{ t('invoices.type.deposit', 'Deposit') }}</SelectItem>
                <SelectItem value="maintenance">{{ t('invoices.type.maintenance', 'Maintenance') }}</SelectItem>
                <SelectItem value="penalty">{{ t('invoices.type.penalty', 'Penalty') }}</SelectItem>
                <SelectItem value="other">{{ t('invoices.type.other', 'Other') }}</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <!-- Amount: bold numeric + currency suffix; rent = read-only/suggested from lease -->
          <div class="space-y-2">
            <Label for="amount">{{ t('invoices.form.amount', 'Amount') }}</Label>
            <div
              v-if="isRentInvoice"
              class="rounded-lg border border-slate-200 bg-slate-50 px-4 py-3 flex items-baseline gap-2"
              role="status"
              aria-label="Amount from lease"
            >
              <span class="text-xl font-bold text-slate-900 tabular-nums">
                {{ effectiveAmount > 0 ? effectiveAmount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') : '—' }}
              </span>
              <span class="text-sm font-normal text-slate-500">F CFA</span>
              <span class="ml-2 text-xs text-slate-400">{{ t('renters.invoice.fromLease', 'from lease') }}</span>
              <!-- Subtitle when recurring fees are bundled in: makes the breakdown explicit
                   so users understand why this differs from base rent -->
              <span
                v-if="rentPlusFeesSubtitle"
                class="ml-2 text-[11px] text-slate-500 tabular-nums"
              >
                ({{ rentPlusFeesSubtitle }})
              </span>
            </div>
            <div v-else class="relative flex items-center">
              <Input
                id="amount"
                v-model.number="form.amount"
                type="number"
                min="1"
                step="1"
                class="pr-16 text-lg font-semibold tabular-nums"
                :placeholder="t('renters.invoice.amountPlaceholder', '0')"
              />
              <span class="absolute right-3 text-sm font-normal text-slate-500 pointer-events-none">F CFA</span>
            </div>
          </div>

          <!-- Description: textarea for multi-line notes (late fees, utility adjustments) -->
          <div class="space-y-2">
            <Label for="description">{{ t('invoices.details.lineItemsColumns.description', 'Description') }}</Label>
            <textarea
              id="description"
              v-model="form.description"
              rows="3"
              class="w-full rounded-lg border border-slate-200 px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent resize-y min-h-[80px]"
              :placeholder="isRentInvoice ? t('renters.invoice.descriptionPlaceholder', 'e.g. Rent - January 2026') : t('renters.invoice.extraDescriptionPlaceholder', 'e.g. Maintenance - February 2026')"
            />
          </div>

          <!-- Additional fields: optional key/value pairs merged into document data (e.g. {{data.reference}}) -->
          <div class="space-y-3 rounded-lg border border-slate-200 bg-slate-50/50 p-4">
            <div class="flex items-center justify-between">
              <Label class="text-sm font-medium text-slate-700">
                {{ t('renters.invoice.additionalFields', 'Additional fields') }}
              </Label>
              <button
                type="button"
                @click="addAdditionalField"
                class="inline-flex items-center gap-1.5 px-2.5 py-1.5 text-xs font-medium text-primary-700 bg-primary-50 hover:bg-primary-100 rounded-md transition-colors"
              >
                <Plus class="w-3.5 h-3.5" />
                {{ t('renters.invoice.addField', 'Add field') }}
              </button>
            </div>
            <p class="text-xs text-slate-500">
              {{ t('renters.invoice.additionalFieldsHintGeneric', 'Columns match the selected template. Each row is added to the invoice table with the same structure as the template\'s items.') }}
            </p>
            <div v-if="additionalFields.length > 0" class="space-y-3">
              <div
                v-for="(row, idx) in additionalFields"
                :key="idx"
                class="rounded-lg border border-slate-200 bg-white p-3 space-y-2"
              >
                <div class="flex flex-wrap items-end gap-2">
                  <template v-for="prop in itemProps" :key="prop">
                    <div class="space-y-1 min-w-[100px] flex-1" :class="prop === 'label' || prop === 'description' ? 'min-w-[160px]' : ''">
                      <Label class="text-xs text-slate-500">{{ getItemPropLabel(prop) }}</Label>
                      <!-- Total is auto-calculated, show read-only -->
                      <div
                        v-if="AUTO_CALC_PROPS.has(prop)"
                        class="tabular-nums w-full h-[44px] flex items-center px-4 rounded-2xl border border-border bg-zinc-50 text-sm font-medium text-zinc-700"
                      >
                        {{ additionalRowTotal(row) > 0 ? additionalRowTotal(row).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') : '0' }}
                      </div>
                      <Input
                        v-else
                        v-model="row[prop]"
                        :type="NUMERIC_ITEM_PROPS.has(prop) ? 'number' : 'text'"
                        :min="NUMERIC_ITEM_PROPS.has(prop) ? 0 : undefined"
                        step="1"
                        class="tabular-nums w-full"
                        :placeholder="NUMERIC_ITEM_PROPS.has(prop) ? '0' : ''"
                      />
                    </div>
                  </template>
                  <div class="flex items-end gap-1 shrink-0">
                    <span v-if="additionalRowTotal(row) > 0" class="text-xs text-slate-500 pb-2">{{ additionalRowTotal(row).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') }} F CFA</span>
                    <button
                      type="button"
                      aria-label="Remove field"
                      class="p-2 rounded-md text-slate-500 hover:bg-slate-200 hover:text-slate-700 transition-colors"
                      @click="removeAdditionalField(idx)"
                    >
                      <Trash2 class="w-4 h-4" />
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <p v-if="error" class="text-sm text-red-600">{{ error }}</p>

          <!-- Action bar: Preview + Generate + Cancel -->
          <div class="flex items-center justify-end gap-3 pt-4 border-t border-slate-200">
            <button
              type="button"
              @click="close"
              class="px-4 py-2.5 rounded-lg text-sm font-medium text-slate-600 hover:bg-slate-100 hover:text-slate-900 transition-colors"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              :disabled="!canSubmit || isLoadingPreview"
              class="px-4 py-2.5 rounded-lg text-sm font-medium border border-slate-300 bg-white text-slate-700 hover:bg-slate-50 disabled:opacity-50 inline-flex items-center gap-2"
              @click="handlePreview"
            >
              <Loader2 v-if="isLoadingPreview" class="w-4 h-4 animate-spin" />
              {{ t('common.buttons.preview', 'Preview') }}
            </button>
            <button
              type="submit"
              :disabled="!canSubmit || isSubmitting"
              class="px-5 py-2.5 rounded-lg text-sm font-semibold bg-primary-700 text-white hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed inline-flex items-center gap-2 transition-colors"
            >
              <Loader2 v-if="isSubmitting" class="w-4 h-4 animate-spin" />
              {{ isSubmitting ? t('common.labels.loading', 'Creating...') : t('renters.invoice.generate', 'Generate invoice') }}
            </button>
          </div>
        </form>

        <!-- Step: Preview invoice before generating -->
        <template v-else-if="step === 'preview'">
          <h3 class="text-sm font-semibold text-[#0F172A] mb-2">
            {{ t('renters.invoice.previewTitle', 'Invoice preview') }}
          </h3>
          <p class="text-xs text-[#64748B] mb-4">
            {{ t('renters.invoice.previewDescription', 'Review the invoice below, then generate or go back to edit.') }}
          </p>
          <div class="rounded-lg border border-slate-200 bg-white overflow-hidden mb-4" style="min-height: 400px;">
            <iframe
              v-if="previewHtml"
              :srcdoc="previewHtml"
              class="w-full border-0"
              style="height: 70vh; min-height: 400px;"
              title="Invoice preview"
            />
          </div>
          <div class="flex items-center justify-end gap-3 pt-4 border-t border-slate-200">
            <button
              type="button"
              @click="step = 'form'; previewHtml = ''; pendingGeneratePayload = null"
              class="px-4 py-2.5 rounded-lg text-sm font-medium text-slate-600 hover:bg-slate-100 hover:text-slate-900 transition-colors"
            >
              {{ t('common.buttons.back', 'Back') }}
            </button>
            <button
              type="button"
              :disabled="isSubmitting"
              class="px-5 py-2.5 rounded-lg text-sm font-semibold bg-primary-700 text-white hover:bg-primary-700 disabled:opacity-50 inline-flex items-center gap-2"
              @click="handleGenerateFromPreview"
            >
              <Loader2 v-if="isSubmitting" class="w-4 h-4 animate-spin" />
              {{ isSubmitting ? t('common.labels.loading', 'Creating...') : t('renters.invoice.generate', 'Generate invoice') }}
            </button>
          </div>
        </template>
      </div>
    </div>
  </Sheet>
</template>
