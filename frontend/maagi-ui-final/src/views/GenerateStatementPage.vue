<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import i18next from 'i18next'
import {
  ArrowLeft,
  ArrowRight,
  Loader2,
  Eye,
  CheckCircle,
  AlertCircle,
  FileText,
  Check,
} from 'lucide-vue-next'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import RequiredField from '@/components/ui/RequiredField.vue'
import Button from '@/components/ui/Button.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { documentApi } from '@/services/documentApi'
import { useAuthStore } from '@/stores/auth'
import { handleDocumentGenerateError, TemplateNotPublishedError } from '@/utils/documentGenerateError'
import { ownerApi } from '@/services/ownerApi'
import { propertyApi } from '@/services/propertyApi'
import { leaseApi } from '@/services/leaseApi'
import { rentalPaymentApi } from '@/services/rentalPaymentApi'
import { expenseApi } from '@/services/expenseApi'
import type { Expense } from '@/types/expense'
import { getCurrentTenant, type CurrentTenant } from '@/services/tenantApi'
import { useFavoriteTemplatesStore } from '@/stores/favoriteTemplates'
import type { Owner, Property } from '@/types'
import type { Lease } from '@/services/leaseApi'
import type { RentPayment } from '@/services/rentalPaymentApi'
import type { TemplateField } from '@/types/template'
import { sanitizeTemplateFields } from '@/utils/templateFields'
import { getOwnerDisplayName } from '@/utils/ownerDisplayName'
import { useToast } from '@/composables/useToast'

const router = useRouter()
const favoriteStore = useFavoriteTemplatesStore()
const route = useRoute()
const { t } = useTranslation()
const toast = useToast()
const authStore = useAuthStore()
const defaultTemplateForType = ref<{ id: string; name: string } | null>(null)
const DOCUMENT_TYPE = 'statement' as const

const breadcrumbItems = [
  { label: t('documents.title', 'Documents') },
  { label: t('documents.generate.title', 'Generate Document') },
  { label: t('documents.generate.statement', 'Financial Statement') },
]

// Fields we auto-fill from owner + period + tenant; the rest are "left to fill" in an extra step.
// Covers BOTH camelCase (rental statement template) and Underscore_case (tax statement template).
const AUTO_FILLED_FIELDS = new Set([
  // ── camelCase variant (rental / financial statement) ──
  'period', 'period_label', 'issue_date',
  'owner', 'locations', 'property_nature', 'tenant_count',
  'sites', 'recap',
  'recapTotalMonthlyRents', 'recapTotalRecovered', 'recapTotalDeposit',
  'recapTotalCollected', 'recapTotalUnpaid',
  'expenses', 'totalExpenses',
  // Rare optional fee + bank-remittance block. Both default cleanly from
  // owner/period data; asking the operator to fill them per-statement is
  // noise — defaults handle the 99% case and the operator can edit the
  // payload via the review step or backend if they really need to set them.
  'totalPasDePorte', 'total_pas_de_porte',
  'remittance',
  'previousBalance', 'totalRentsCollected', 'totalDeposits',
  'totalCommission', 'balanceToRemit',
  'statementDate', 'city', 'currency',
  'tenant', 'renter',
  'transactions', 'openingBalance', 'totalCharges', 'closingBalance',

  // ── Underscore_case variant (tax / generic statement) ──
  // Owner
  'Owner_name', 'Owner_code', 'Owner_address', 'Owner_email', 'Owner_phone',
  // Agency / organization
  'Agency_name', 'Agency_address', 'Agency_phone', 'Agency_email',
  // Period / document meta
  'Tax_year', 'Statement_number', 'Format_date',
  // Financial totals
  'Total_assessed', 'Total_paid', 'Total_outstanding', 'Overall_status',
  // Properties array + its sub-fields (appear flat after extraction)
  'Property_count', 'Properties',
  'Property_code', 'Property_name', 'Tax_center',
  'Assessed_amount', 'Paid_amount', 'Outstanding_amount', 'Status',
  // Installments sub-fields
  'Installments', 'Quarter', 'Due_date_str', 'Amount_due', 'Amount_paid', 'Balance',
  // Payments array + sub-fields
  'Payments', 'Payment_date_str', 'Amount', 'Payment_method', 'Reference',
  // Footer text
  'Due_message', 'Thank_you',
  // French-localized field names used by some statement templates. The
  // generator mirrors the underscore_case values into these so the template
  // can render French labels without re-asking the operator.
  'Statut', 'Solde', 'Montant', 'Mode de paiement', 'Référence',
])

// Injected by backend from Company Branding – never show as user-fillable
const SYSTEM_INJECTED_FIELDS = new Set(['brand'])

// Step management
const currentStep = ref(1)
const fieldsLeftToFill = computed(() =>
  templateFields.value.filter(
    (f) => !AUTO_FILLED_FIELDS.has(f.name) && !SYSTEM_INJECTED_FIELDS.has(f.name),
  ),
)
const hasFieldsToFillStep = computed(() => fieldsLeftToFill.value.length > 0)
const totalSteps = computed(
  () => 3 + (hasFieldsToFillStep.value ? 1 : 0) + (hasMultipleDefaults.value ? 1 : 0),
)
const stepLabels = computed(() => {
  const base: string[] = []
  if (hasMultipleDefaults.value) {
    base.push(t('documents.generate.selectTemplateStep', 'Select Template'))
  }
  base.push(
    t('statements.steps.owner', 'Select Owner'),
    t('statements.steps.period', 'Select Period'),
  )
  if (hasFieldsToFillStep.value) {
    base.push(t('statements.steps.fillTemplateFields', 'Fill template fields'))
  }
  base.push(t('statements.steps.review', 'Review & Generate'))
  return base
})
const reviewStepIndex = computed(() => totalSteps.value)

// Form data
const formData = reactive<{
  owner_id: string
  statement_type: 'monthly' | 'quarterly' | 'annual'
  period_month: number
  period_year: number
  period_start: string
  period_end: string
  templateFieldValues: Record<string, unknown>
}>({
  owner_id: '',
  statement_type: 'monthly',
  period_month: new Date().getMonth() + 1, // Current month (1-12)
  period_year: new Date().getFullYear(), // Current year
  period_start: '',
  period_end: '',
  templateFieldValues: {},
})

// Data
const owners = ref<Owner[]>([])
const selectedOwner = ref<Owner | null>(null)
const ownerProperties = ref<Property[]>([])
const ownerLeases = ref<Lease[]>([])
const leasePayments = ref<Map<string, RentPayment[]>>(new Map())
// All expenses tied to the owner's properties (any bearer type). Filtered
// down to the selected period inside `buildBaseStatementData` so the period
// picker doesn't trigger a re-fetch on every click.
const ownerExpenses = ref<Expense[]>([])
const ownerBalance = ref<{ current_balance: number; currency: string }>({ current_balance: 0, currency: 'XOF' })
const currentTenantData = ref<CurrentTenant | null>(null)
const isLoadingData = ref(true)

// Properties that will actually appear on the statement — mirrors the backend
// aggregator's gates: `IsRentalStatus()` whitelist + at least one
// active/expired lease in scope (PDF goroutine runs with
// IncludeEmptyProperties=false). Used by the Owner Information panel and the
// preview's "Nombre de biens" so both predict the PDF.
const eligibleStatementPropertyCount = computed(() => {
  const RENTAL_STATUSES = new Set([
    'available',
    'partially_rented',
    'fully_rented',
    'rented',
  ])
  return ownerProperties.value.filter((p) => {
    const s = String((p as Property & { property_status?: string }).property_status || '').toLowerCase()
    if (s && !RENTAL_STATUSES.has(s)) return false
    return ownerLeases.value.some((l) => l.property_id === p.id)
  }).length
})

// Document templates: load default first to know template + fields to show/fill (include is_default for multiple-defaults step)
type TemplateItem = { id?: string; template_id?: string; name: string; is_default?: boolean; IsDefault?: boolean }
const availableDocumentTemplates = ref<TemplateItem[]>([])
const selectedDocumentTemplateId = ref<string>('')
const defaultTemplates = computed(() =>
  availableDocumentTemplates.value.filter((t) => t.is_default || t.IsDefault),
)
const hasMultipleDefaults = computed(() => defaultTemplates.value.length > 1)
const isLoadingTemplates = ref(false)
const templateFields = ref<TemplateField[]>([])
const selectedTemplatePreview = ref<string>('')
const isLoadingPreview = ref(false)
const showPreview = ref(false)

// UI state
const isSubmitting = ref(false)
const showSuccess = ref(false)
const showError = ref(false)
const errorMessage = ref('')

const canProceed = computed(() => {
  switch (currentStep.value) {
    case 1:
      return hasMultipleDefaults.value
        ? !!selectedDocumentTemplateId.value
        : !!formData.owner_id
    case 2:
      return hasMultipleDefaults.value
        ? !!formData.owner_id
        : formData.statement_type === 'monthly'
          ? !!formData.period_month && !!formData.period_year
          : !!formData.period_start && !!formData.period_end
    case 3:
      return hasMultipleDefaults.value
        ? formData.statement_type === 'monthly'
          ? !!formData.period_month && !!formData.period_year
          : !!formData.period_start && !!formData.period_end
        : true
    default:
      return true
  }
})

// Calculate period dates based on statement type. Each type seeds the
// Period Start / Period End fields so the operator doesn't have to remember
// to widen the window manually (e.g. switching to Annual but leaving the
// monthly preset of June 1–30 yields no expense matches outside that month).
// The operator can still tweak the dates afterwards via the date pickers.
const isoDate = (d: Date): string => {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}
const calculatePeriodDates = () => {
  const year = formData.period_year
  const month = formData.period_month
  if (formData.statement_type === 'monthly') {
    const firstDay = new Date(year, month - 1, 1)
    const lastDay = new Date(year, month, 0)
    formData.period_start = isoDate(firstDay)
    formData.period_end = isoDate(lastDay)
    return
  }
  if (formData.statement_type === 'quarterly') {
    // Quarter index from current `period_month`: months 1–3 = Q1, 4–6 = Q2,
    // 7–9 = Q3, 10–12 = Q4. Snap to the quarter that contains period_month
    // so toggling between Monthly and Quarterly stays in the operator's mental
    // ballpark instead of jumping to Q1.
    const qStartMonth = Math.floor((month - 1) / 3) * 3 // 0, 3, 6, 9
    const firstDay = new Date(year, qStartMonth, 1)
    const lastDay = new Date(year, qStartMonth + 3, 0)
    formData.period_start = isoDate(firstDay)
    formData.period_end = isoDate(lastDay)
    return
  }
  if (formData.statement_type === 'annual') {
    formData.period_start = isoDate(new Date(year, 0, 1))
    formData.period_end = isoDate(new Date(year, 11, 31))
    return
  }
}

watch(
  () => [formData.statement_type, formData.period_month, formData.period_year],
  () => {
    calculatePeriodDates()
  },
  { immediate: true },
)

watch(
  () => formData.owner_id,
  async (ownerId) => {
    if (!ownerId) {
      selectedOwner.value = null
      ownerProperties.value = []
      ownerLeases.value = []
      leasePayments.value = new Map()
      ownerBalance.value = { current_balance: 0, currency: 'XOF' }
      ownerExpenses.value = []
      return
    }

    try {
      const [owner, propertiesResponse] = await Promise.all([
        ownerApi.getOwnerById(ownerId),
        propertyApi.getPropertiesByOwner(ownerId, 1, 500),
      ])
      selectedOwner.value = owner
      const data = propertiesResponse.data as { properties?: Property[] } | Property[]
      ownerProperties.value = Array.isArray(data) ? data : (data?.properties ?? [])

      // Fetch leases for each property (active/expired only, like the assembler)
      const allLeases: Lease[] = []
      for (const prop of ownerProperties.value) {
        try {
          const result = await leaseApi.listLeases({ property_id: prop.id, page_size: 100 })
          const active = (result.leases || []).filter(
            (l) => l.status === 'active' || l.status === 'expired',
          )
          allLeases.push(...active)
        } catch {
          // Skip properties with no leases
        }
      }
      ownerLeases.value = allLeases

      // Fetch payments for each lease
      const paymentsMap = new Map<string, RentPayment[]>()
      await Promise.all(
        allLeases.map(async (lease) => {
          try {
            const result = await rentalPaymentApi.getPaymentsByLease(lease.id)
            paymentsMap.set(lease.id, result.payments || [])
          } catch {
            paymentsMap.set(lease.id, [])
          }
        }),
      )
      leasePayments.value = paymentsMap

      // Fetch owner balance
      try {
        const balance = await ownerApi.getOwnerBalance(ownerId)
        ownerBalance.value = {
          current_balance: balance?.total_balance?.amount ?? 0,
          currency: balance?.total_balance?.currency ?? 'XOF',
        }
      } catch {
        ownerBalance.value = { current_balance: 0, currency: 'XOF' }
      }

      // Fetch expenses tied to ANY of the owner's properties — this is the
      // DÉPENSES table that was rendering as "Total: 0 FCFA" before. We pull
      // by property_id (one request per property) because the backend's
      // `bearer_id` filter only catches expenses billed directly to the
      // owner entity, while most operational expenses (maintenance, repairs)
      // are tied to the property record. Dedupe is implicit — each property
      // owns its expenses.
      try {
        const all: Expense[] = []
        await Promise.all(
          ownerProperties.value.map(async (prop) => {
            try {
              const res = await expenseApi.listExpenses({ property_id: prop.id }, 1, 500)
              all.push(...(res.expenses || []))
            } catch {
              // Expense module may be denied or property has none — non-fatal.
            }
          }),
        )
        ownerExpenses.value = all
      } catch {
        ownerExpenses.value = []
      }

    } catch (error) {
      console.error('Failed to load owner data:', error)
      toast.error({
        key: 'statements.errors.loadOwner',
        fallback: 'Failed to load owner information',
      })
    }
  },
)

// Load initial data: default template + fields first (so we know which fields to show), then owners
onMounted(async () => {
  await loadDocumentTemplates()

  isLoadingData.value = true
  try {
    const [ownersResponse, tenant] = await Promise.all([
      ownerApi.getOwners({ page: 1, page_size: 100 }),
      getCurrentTenant().catch((err) => {
        console.error('Failed to load tenant info:', err)
        return null
      }),
    ])
    owners.value = ownersResponse.owners || []
    currentTenantData.value = tenant
  } catch (error) {
    console.error('Failed to load owners:', error)
    toast.error({
      key: 'statements.errors.loadOwners',
      fallback: 'Failed to load owners',
    })
  } finally {
    isLoadingData.value = false
  }

  const ownerIdFromQuery = route.query.ownerId
  if (ownerIdFromQuery && typeof ownerIdFromQuery === 'string' && ownerIdFromQuery.trim()) {
    formData.owner_id = ownerIdFromQuery.trim()
  }
})

// Build complete statement data from frontend (mirrors backend OwnerStatementAssembler)
const buildBaseStatementData = (): Record<string, unknown> => {
  calculatePeriodDates()
  const periodStart = formData.period_start
  const periodEnd = formData.period_end

  const periodDate = periodStart ? new Date(periodStart + 'T12:00:00') : new Date()
  const periodLabel = `${String(periodDate.getMonth() + 1).padStart(2, '0')}/${periodDate.getFullYear()}`
  const issueDateStr = periodEnd
    ? new Date(periodEnd + 'T12:00:00').toLocaleDateString('fr-FR', { day: '2-digit', month: '2-digit', year: 'numeric' })
    : new Date().toLocaleDateString('fr-FR', { day: '2-digit', month: '2-digit', year: 'numeric' })

  const props = ownerProperties.value
  const owner = selectedOwner.value

  // French month labels — mirror backend aggregator (FrenchMonthShort) so the
  // preview matches the PDF verbatim. Short labels go in the "Mois recouvrés"
  // tenant column (e.g. "Juil-2026"); long labels are kept for any other
  // legacy display fields.
  const frenchMonthsShort: Record<number, string> = {
    1: 'Janv', 2: 'Fev', 3: 'Mars', 4: 'Avr',
    5: 'Mai', 6: 'Juin', 7: 'Juil', 8: 'Aout',
    9: 'Sept', 10: 'Oct', 11: 'Nov', 12: 'Dec',
  }
  const frenchMonths: Record<number, string> = {
    1: 'Janvier', 2: 'Février', 3: 'Mars', 4: 'Avril',
    5: 'Mai', 6: 'Juin', 7: 'Juillet', 8: 'Août',
    9: 'Septembre', 10: 'Octobre', 11: 'Novembre', 12: 'Décembre',
  }
  const periodMonth = frenchMonths[periodDate.getMonth() + 1] || ''
  // Backend assembler emits `period` as "DD/MM/YYYY au DD/MM/YYYY".
  const fmtDayMonthYear = (d: Date | null): string => {
    if (!d) return ''
    const day = String(d.getDate()).padStart(2, '0')
    const mon = String(d.getMonth() + 1).padStart(2, '0')
    return `${day}/${mon}/${d.getFullYear()}`
  }
  const pStartDate = periodStart ? new Date(periodStart + 'T00:00:00') : null
  const pEndDate = periodEnd ? new Date(periodEnd + 'T23:59:59') : null
  // Backend PDF goroutine passes `Data: {"period": "2006-01"}` — that YYYY-MM
  // is what the template actually renders (the assembler's "DD/MM/YYYY au
  // DD/MM/YYYY" label is overridden by Data). Match that so the preview
  // predicts the PDF instead of contradicting it.
  const periodYearMonth = pStartDate
    ? `${pStartDate.getFullYear()}-${String(pStartDate.getMonth() + 1).padStart(2, '0')}`
    : ''
  const periodRangeLabel = pStartDate && pEndDate
    ? `${fmtDayMonthYear(pStartDate)} au ${fmtDayMonthYear(pEndDate)}`
    : periodMonth
  const statementDate = issueDateStr
  // Prefer the owner's own city; fall back to Abidjan only when missing.
  // The backend currently hardcodes "Abidjan" (owner_statement_service.go:1284) —
  // that's a backend question (owner address vs. organization location vs.
  // hardcode). The preview shows the most accurate value we have.
  const city = owner?.address?.city || 'Abidjan'
  const currency = ownerBalance.value.currency || 'XOF'

  // Backend `IsRentalStatus()` whitelist used by the per-property loop below.
  const RENTAL_PROPERTY_STATUSES = new Set([
    'available',
    'partially_rented',
    'fully_rented',
    'rented',
  ])

  // Build owner info (matches assembler shape). `propertyCount` is patched
  // below to mirror the backend's `countUniqueProperties(RentalIncomes)` —
  // properties dropped by the rental-status / empty-lease filters never
  // appear on the PDF, so "Nombre de biens" should match what survives.
  const ownerName = owner ? getOwnerDisplayName(owner) : ''
  const ownerData = {
    name: ownerName || owner?.email || '',
    code: owner?.owner_code || 'N/A',
    phone: owner?.phone || '',
    email: owner?.email || '',
    propertyCount: 0,
  }

  // Parse period dates for payment filtering
  const pStart = periodStart ? new Date(periodStart + 'T00:00:00') : null
  const pEnd = periodEnd ? new Date(periodEnd + 'T23:59:59') : null

  // Commission rate — mirror the backend, which reads
  // owner.DefaultCommissionValue and treats DefaultCommissionType "percentage"
  // as a percent of recovered cash. Fall back to 10% only when the owner has
  // no rate configured, so a misconfigured owner doesn't render as 0%.
  const commissionType = owner?.default_commission_type || 'percentage'
  const commissionRate =
    commissionType === 'percentage' && typeof owner?.default_commission_value === 'number'
      ? owner.default_commission_value
      : 10

  // Build sites (properties with tenants and payment data)
  const sites: Record<string, unknown>[] = []
  let totalMonthlyRents = 0
  let totalRecovered = 0
  const totalDeposit = 0
  let totalUnpaid = 0
  let totalCommission = 0

  // RENTAL_PROPERTY_STATUSES (declared above) is also the gate for entering
  // the per-property loop — properties outside this set never make it onto
  // the PDF, so they shouldn't appear in the preview either.
  for (const property of props) {
    const status = String(
      (property as Property & { property_status?: string }).property_status || '',
    ).toLowerCase()
    if (status && !RENTAL_PROPERTY_STATUSES.has(status)) continue

    // Find leases for this property
    const propertyLeases = ownerLeases.value.filter((l) => l.property_id === property.id)
    // Backend aggregator drops empty-tenant properties (PDF path runs with
    // IncludeEmptyProperties=false). Match that here.
    if (propertyLeases.length === 0) continue

    const tenants: Record<string, unknown>[] = []
    let siteMonthlyRent = 0
    let siteArrears = 0
    let siteRentDue = 0
    let siteRecovered = 0
    let siteCommission = 0
    let siteUnpaid = 0

    let tenantNumber = 1
    for (const lease of propertyLeases) {
      const renterName = lease.renter_name || 'Locataire inconnu'
      const monthlyRent = lease.monthly_rent?.amount ?? 0
      const payments = leasePayments.value.get(lease.id) || []

      // Calculate arrears (overdue payments before the period)
      let arrears = 0
      for (const payment of payments) {
        const dueDate = payment.due_date ? new Date(payment.due_date) : null
        if (dueDate && pStart && dueDate < pStart && payment.status !== 'paid') {
          const remaining = (payment.amount_due?.amount ?? 0) - (payment.amount_paid?.amount ?? 0)
          arrears += Math.max(0, remaining)
        }
      }

      // Rent due — mirror backend aggregator: sum rent_payment.amount_due for
      // payments whose due_date falls inside the statement period. We do NOT
      // synthesize from lease cadence, even when payment rows are missing,
      // so the preview tracks whatever the PDF will render. (If payment rows
      // haven't been materialized yet, both will read 0 — that's the trade-off
      // and a backend decision per Serge.)
      let rentDue = 0
      let amountRecovered = 0
      let monthsRecovered = 0
      // Collect distinct paid-months keyed by "YYYY-MM" so we can emit the
      // backend's "Juil-2026 - Aout-2026" format (FrenchMonthShort + year).
      const monthsRecoveredKeys = new Set<string>()

      for (const payment of payments) {
        const dueDate = payment.due_date ? new Date(payment.due_date) : null
        if (!dueDate || !pStart || !pEnd) continue
        if (dueDate < pStart || dueDate > pEnd) continue

        rentDue += payment.amount_due?.amount ?? 0

        if (payment.status === 'paid') {
          amountRecovered += payment.amount_paid?.amount ?? 0
          monthsRecovered++
          const ym = `${dueDate.getFullYear()}-${String(dueDate.getMonth() + 1).padStart(2, '0')}`
          monthsRecoveredKeys.add(ym)
        }
      }

      const commission = Math.round(amountRecovered * commissionRate / 100)
      const unpaid = rentDue - amountRecovered

      siteMonthlyRent += monthlyRent
      siteArrears += arrears
      siteRentDue += rentDue
      siteRecovered += amountRecovered
      siteCommission += commission
      siteUnpaid += unpaid

      // Match backend aggregator format exactly: "Juil-2026 - Aout-2026"
      // (FrenchMonthShort + "-" + year, joined with " - ").
      const monthsRecoveredLabel = (() => {
        if (monthsRecoveredKeys.size === 0) return String(monthsRecovered)
        const sorted = Array.from(monthsRecoveredKeys).sort()
        return sorted
          .map((ym) => {
            const parts = ym.split('-')
            const yearStr = parts[0] ?? ''
            const monStr = parts[1] ?? ''
            const monNum = parseInt(monStr, 10)
            return `${frenchMonthsShort[monNum] || monStr}-${yearStr}`
          })
          .join(' - ')
      })()

      tenants.push({
        number: tenantNumber,
        name: renterName,
        monthlyRent,
        arrears,
        rentDue,
        amountRecovered,
        // `monthsRecovered` used by templates as a display field — provide
        // a localized label while keeping a numeric count for compatibility.
        monthsRecovered: monthsRecoveredLabel,
        monthsRecoveredCount: monthsRecovered,
        agencyCommission: commission,
        unpaidAmount: unpaid,
      })
      tenantNumber++
    }

    // Build site name (matches assembler pattern)
    const neighborhood = (property as Property & { neighborhood?: string }).neighborhood
    let siteName = property.title || property.property_code || 'Bien'
    if (neighborhood) {
      siteName = `${siteName} - ${neighborhood}`
    } else if (property.address && typeof property.address === 'object' && 'city' in property.address) {
      const addr = property.address as { city?: string }
      if (addr.city) siteName = `${siteName} - ${addr.city}`
    }

    sites.push({
      name: siteName,
      tenants,
      totalMonthlyRent: siteMonthlyRent,
      totalArrears: siteArrears,
      totalRentDue: siteRentDue,
      totalRecovered: siteRecovered,
      totalCommission: siteCommission,
      totalUnpaid: siteUnpaid,
    })

    totalMonthlyRents += siteMonthlyRent
    totalRecovered += siteRecovered
    totalUnpaid += siteUnpaid
    totalCommission += siteCommission
  }

  // Mirror backend `countUniqueProperties(RentalIncomes)` — count only
  // properties that survived both filters and made it into the statement.
  ownerData.propertyCount = sites.length

  // Build recap (summary per site, matches assembler)
  const recap = sites.map((site) => ({
    site: site.name,
    monthlyRents: site.totalMonthlyRent,
    rentsRecovered: site.totalRecovered,
    deposit: 0,
    totalCollected: site.totalRecovered,
    totalUnpaid: site.totalUnpaid,
  }))

  // Balance calculations (matches assembler)
  const previousBalance = ownerBalance.value.current_balance
  const balanceToRemit = previousBalance + totalRecovered + totalDeposit - totalCommission

  // Property nature and tenant count for metadata
  const propertyNatureLabels: Record<string, string> = {
    residential: 'Résidentiel', apartment: 'Appartement', house: 'Maison',
    commercial: 'Commercial', land: 'Terrain', office: 'Bureau',
    warehouse: 'Entrepôt', retail: 'Commerce',
  }
  const property_nature = props.length > 0
    ? props.map((p) => p.title || p.property_code || (p.property_type && propertyNatureLabels[p.property_type]) || 'Bien')
        .filter(Boolean).join(', ') || '—'
    : '—'

  const tenant_count = props.length > 0
    ? String(props.reduce((sum, p) => {
        const u = (p as Property & { total_units?: number }).total_units
        return sum + (typeof u === 'number' && u > 0 ? u : 1)
      }, 0))
    : '0'

  const remittance = {
    mode: '—',
    bank_name: owner?.bank_accounts?.[0]?.bank_name || '—',
    references: owner?.bank_accounts?.[0]?.account_number || '—',
    deposit_date: issueDateStr,
  }

  // Build transaction rows for the "Statement of Account" table.
  // We create debit rows from the LEASES (expected rent) regardless of whether
  // RentPayment records exist, then add credit rows from actual payments.
  const transactions: Record<string, unknown>[] = []
  let totalDebits = 0
  let totalCredits = 0

  for (const property of props) {
    const propertyLeases = ownerLeases.value.filter((l) => l.property_id === property.id)
    for (const lease of propertyLeases) {
      const renterName = lease.renter_name || 'Locataire'
      const propLabel = property.title || property.property_code || ''
      const monthlyRent = lease.monthly_rent?.amount ?? 0

      // Determine how many months of this lease fall within the period
      const leaseStart = lease.start_date ? new Date(lease.start_date + 'T00:00:00') : null
      const leaseEnd = lease.end_date ? new Date(lease.end_date + 'T23:59:59') : null

      if (monthlyRent > 0 && pStart && pEnd) {
        const overlapStart = leaseStart && leaseStart > pStart ? leaseStart : pStart
        const overlapEnd = leaseEnd && leaseEnd < pEnd ? leaseEnd : pEnd

        if (overlapStart <= overlapEnd) {
          // Walk month-by-month through the overlap and create a rent charge per month
          const cursor = new Date(overlapStart)
          cursor.setDate(1) // start of month
          while (cursor <= overlapEnd) {
            const monthStart = new Date(cursor.getFullYear(), cursor.getMonth(), 1)
            const monthEnd = new Date(cursor.getFullYear(), cursor.getMonth() + 1, 0, 23, 59, 59)

            if (monthEnd >= overlapStart && monthStart <= overlapEnd) {
              const dueDateStr = new Date(cursor.getFullYear(), cursor.getMonth(), lease.lease_terms?.payment_day || 1)
                .toISOString().split('T')[0]

              totalDebits += monthlyRent
              transactions.push({
                date: dueDateStr,
                reference: propLabel,
                description: `Loyer – ${renterName}`,
                type: 'rent',
                debit: monthlyRent,
                credit: null,
                balance: 0,
              })
            }
            cursor.setMonth(cursor.getMonth() + 1)
          }
        }
      }

      // Add credit rows from actual payment records
      const payments = leasePayments.value.get(lease.id) || []
      for (const payment of payments) {
        const dueDate = payment.due_date ? new Date(payment.due_date) : null
        if (!dueDate || !pStart || !pEnd) continue
        if (dueDate < pStart || dueDate > pEnd) continue

        const amountPaid = payment.amount_paid?.amount ?? 0
        if (amountPaid > 0) {
          totalCredits += amountPaid
          transactions.push({
            date: payment.paid_date || payment.due_date,
            reference: payment.external_transaction_id || propLabel,
            description: `Paiement – ${renterName}`,
            type: 'credit',
            debit: null,
            credit: amountPaid,
            balance: 0,
          })
        }

        const lateFee = payment.late_fee_amount?.amount ?? 0
        if (lateFee > 0) {
          totalDebits += lateFee
          transactions.push({
            date: payment.due_date,
            reference: propLabel,
            description: `Pénalité de retard – ${renterName}`,
            type: 'debit',
            debit: lateFee,
            credit: null,
            balance: 0,
          })
        }
      }
    }
  }

  // Commission deduction (debit)
  if (totalCommission > 0) {
    totalDebits += totalCommission
    transactions.push({
      date: periodEnd || new Date().toISOString().slice(0, 10),
      reference: 'Commission',
      description: `Commission agence (${commissionRate}%)`,
      type: 'debit',
      debit: totalCommission,
      credit: null,
      balance: 0,
    })
  }

  // Sort transactions chronologically
  transactions.sort((a, b) => String(a.date || '').localeCompare(String(b.date || '')))

  // Compute running balance in sorted order
  let runningBalance = previousBalance
  for (const txn of transactions) {
    if (typeof txn.debit === 'number' && txn.debit > 0) runningBalance -= txn.debit
    if (typeof txn.credit === 'number' && txn.credit > 0) runningBalance += txn.credit
    txn.balance = runningBalance
  }

  const openingBalance = previousBalance
  const closingBalance = runningBalance

  // Expense filter for the selected period. We filter by `incurred_date` —
  // when the cost was actually booked — matching the PoC's behavior and
  // what the operator expects ("show me what hit the books in May 2026").
  // Only `approved`/`paid` count toward the statement; `draft`,
  // `pending_approval`, `rejected`, and `voided` are excluded so an
  // un-reviewed expense doesn't quietly deduct from the owner's net.
  const STATEMENT_VISIBLE_EXPENSE_STATUSES: ReadonlyArray<string> = ['approved', 'paid']
  const pStartTs = periodStart ? new Date(periodStart + 'T00:00:00').getTime() : -Infinity
  const pEndTs = periodEnd ? new Date(periodEnd + 'T23:59:59').getTime() : Infinity
  const amountOf = (e: Expense): number => {
    // Backend returns both minor units (`amount`) and major units
    // (`amount_major`). For XOF/XAF the two are equal; for USD/EUR they
    // differ by 100x. The PDF shows whole currency units, so prefer
    // `amount_major` and only fall back when missing on legacy records.
    const m = e.total_amount ?? e.amount
    if (!m) return 0
    return (m as { amount_major?: number; amount: number }).amount_major ?? m.amount
  }
  const expensesForPeriod = ownerExpenses.value
    .filter((e) => STATEMENT_VISIBLE_EXPENSE_STATUSES.includes(e.status))
    .filter((e) => {
      if (!e.incurred_date) return false
      const ts = new Date(e.incurred_date).getTime()
      return ts >= pStartTs && ts <= pEndTs
    })
    .sort((a, b) => (a.incurred_date || '').localeCompare(b.incurred_date || ''))
  const expensesTotal = expensesForPeriod.reduce((sum, e) => sum + amountOf(e), 0)

  const primarySite = sites[0] as { name?: unknown; tenants?: any[] } | undefined
  const primaryTenant = primarySite && Array.isArray(primarySite.tenants) ? primarySite.tenants[0] : undefined

  return {
    // Period metadata — the backend PDF goroutine renders `period` as the
    // raw YYYY-MM option ("2026-06"). Match that exactly. The date-range
    // label is still available as `period_range` for any template that
    // wants the human form.
    period: periodYearMonth,
    period_range: periodRangeLabel,
    period_month: periodMonth,
    period_label: periodLabel,
    issue_date: issueDateStr,
    statementDate,
    city,
    currency,
    property_nature,
    tenant_count,
    // Owner info (matches assembler shape)
    owner: ownerData,
    // Sites with tenant financial details
    sites,
    // Recap summary per site
    recap,
    recapTotalMonthlyRents: totalMonthlyRents,
    recapTotalRecovered: totalRecovered,
    recapTotalDeposit: totalDeposit,
    recapTotalCollected: totalRecovered + totalDeposit,
    recapTotalUnpaid: totalUnpaid,
    // Expenses for the period — assembled client-side from /expenses
    // filtered to the owner's properties, then narrowed to approved/paid
    // statuses and the selected period. The DÉPENSES table on the PDF
    // reads from this array; the total feeds the recap.
    expenses: expensesForPeriod.map((e) => ({
      id: e.id,
      date: e.incurred_date
        ? new Date(e.incurred_date).toLocaleDateString('fr-FR', { day: '2-digit', month: '2-digit', year: 'numeric' })
        : '',
      description: e.description || e.subcategory || e.category || '',
      category: e.category,
      amount: amountOf(e),
      currency: e.total_amount?.currency ?? e.amount?.currency ?? currency,
    })),
    totalExpenses: expensesTotal,
    // Balance calculations
    previousBalance,
    totalRentsCollected: totalRecovered,
    totalDeposits: totalDeposit,
    totalCommission,
    balanceToRemit,
    // Remittance info
    remittance,
    // Statement of Account table data
    transactions,
    openingBalance,
    totalCharges: totalDebits,
    closingBalance,
    // Tenant = the organization / agency from the tenant endpoint
    tenant: {
      name: currentTenantData.value?.company_info?.legal_name
        || currentTenantData.value?.name
        || '',
      code: currentTenantData.value?.company_info?.tax_id
        || currentTenantData.value?.slug
        || '',
      phone: currentTenantData.value?.company_info?.phone || '',
      email: currentTenantData.value?.company_info?.email || '',
      address: currentTenantData.value?.company_info?.address
        ? [
            currentTenantData.value.company_info.address.street,
            currentTenantData.value.company_info.address.city,
            currentTenantData.value.company_info.address.country,
          ].filter(Boolean).join(', ')
        : '',
    },
    renter: primaryTenant
      ? {
          name: primaryTenant.name,
          code: primaryTenant.code || '',
          property: primarySite && typeof primarySite.name === 'string'
            ? (primarySite.name as string)
            : property_nature,
        }
      : undefined,

    // ── Underscore_case variants for tax / generic statement templates ──
    Owner_name: ownerData.name,
    Owner_code: ownerData.code,
    Owner_address: owner?.address
      ? [owner.address.street, owner.address.city, owner.address.region, owner.address.country]
          .filter(Boolean).join(', ')
      : '',
    Owner_email: ownerData.email,
    Owner_phone: ownerData.phone,

    Agency_name: currentTenantData.value?.company_info?.legal_name
      || currentTenantData.value?.name || '',
    Agency_address: currentTenantData.value?.company_info?.address
      ? [
          currentTenantData.value.company_info.address.street,
          currentTenantData.value.company_info.address.city,
          currentTenantData.value.company_info.address.country,
        ].filter(Boolean).join(', ')
      : '',
    Agency_phone: currentTenantData.value?.company_info?.phone || '',
    Agency_email: currentTenantData.value?.company_info?.email || '',

    Tax_year: String(periodDate.getFullYear()),
    Statement_number: `STM-${String(periodDate.getFullYear())}-${String(periodDate.getMonth() + 1).padStart(2, '0')}-${(ownerData.code || '').replace(/\s/g, '')}`,
    Format_date: issueDateStr,

    Total_assessed: totalMonthlyRents,
    Total_paid: totalRecovered,
    Total_outstanding: totalUnpaid,
    Overall_status: totalUnpaid <= 0 ? 'Paid' : totalRecovered > 0 ? 'Partial' : 'Unpaid',

    Property_count: props.length,
    Properties: props.map((p) => {
      const pLeases = ownerLeases.value.filter((l) => l.property_id === p.id)
      let pAssessed = 0; let pPaid = 0
      const installments: Record<string, unknown>[] = []
      const pPaymentRows: Record<string, unknown>[] = []

      for (const lease of pLeases) {
        const payments = leasePayments.value.get(lease.id) || []
        for (const pay of payments) {
          const dueDate = pay.due_date ? new Date(pay.due_date) : null
          if (!dueDate || !pStart || !pEnd || dueDate < pStart || dueDate > pEnd) continue
          const due = pay.amount_due?.amount ?? 0
          const paid = pay.amount_paid?.amount ?? 0
          pAssessed += due; pPaid += paid
          const qMonth = dueDate.getMonth()
          const quarter = qMonth < 3 ? 'Q1' : qMonth < 6 ? 'Q2' : qMonth < 9 ? 'Q3' : 'Q4'
          installments.push({
            Quarter: quarter,
            Due_date_str: dueDate.toLocaleDateString('fr-FR', { day: '2-digit', month: '2-digit', year: 'numeric' }),
            Amount_due: due,
            Amount_paid: paid,
            Balance: due - paid,
            // French aliases — same value, second key — so templates using
            // either naming convention render correctly.
            Solde: due - paid,
          })
          if (paid > 0) {
            const paymentMethod = pay.payment_method || '—'
            const reference = pay.external_transaction_id || '—'
            pPaymentRows.push({
              Payment_date_str: pay.paid_date
                ? new Date(pay.paid_date).toLocaleDateString('fr-FR', { day: '2-digit', month: '2-digit', year: 'numeric' })
                : '—',
              Amount: paid,
              Payment_method: paymentMethod,
              Reference: reference,
              // French aliases for templates that use localized field names.
              Montant: paid,
              'Mode de paiement': paymentMethod,
              'Référence': reference,
            })
          }
        }
      }

      const statusEn = pAssessed - pPaid <= 0 ? 'Paid' : pPaid > 0 ? 'Partial' : 'Unpaid'
      const statusFr = pAssessed - pPaid <= 0 ? 'Payé' : pPaid > 0 ? 'Partiel' : 'Impayé'
      return {
        Property_code: p.property_code || '',
        Property_name: p.title || p.property_code || '',
        Tax_center: (p.address && typeof p.address === 'object' && 'city' in p.address)
          ? (p.address as { city?: string }).city || '—'
          : '—',
        Assessed_amount: pAssessed,
        Paid_amount: pPaid,
        Outstanding_amount: Math.max(0, pAssessed - pPaid),
        Status: statusEn,
        Statut: statusFr,
        Installments: installments,
        Payments: pPaymentRows,
      }
    }),

    Due_message: totalUnpaid > 0
      ? `An outstanding amount of ${totalUnpaid.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')} ${currency} is due. Please settle at your earliest convenience.`
      : 'All amounts for this period have been settled. Thank you.',
    Thank_you: 'Thank you for your continued trust in our services.',
  }
}

// Single source for preview + generate: base data + user-filled template fields
const buildStatementData = (): Record<string, unknown> => {
  const base = buildBaseStatementData()
  for (const f of fieldsLeftToFill.value) {
    const val = formData.templateFieldValues[f.name]
    if (val !== undefined && val !== null) {
      base[f.name] = val
    }
  }
  return base
}

// Ensure templateFieldValues has defaults for each "left to fill" field (so form has something to bind)
const ensureTemplateFieldValuesInit = () => {
  const base = buildBaseStatementData()
  for (const f of fieldsLeftToFill.value) {
    if (formData.templateFieldValues[f.name] === undefined) {
      const v = base[f.name]
      formData.templateFieldValues[f.name] = typeof v === 'object' && v !== null ? { ...(v as object) } : v
    }
  }
}

// Load default template + fields first, then template list (so we know which fields to show/fill)
const loadDocumentTemplates = async () => {
  isLoadingTemplates.value = true
  defaultTemplateForType.value = null
  templateFields.value = []
  try {
    const { template: defaultTemplate, fields } = await documentApi.getDefaultTemplateWithFields(DOCUMENT_TYPE)
    if (defaultTemplate) {
      const id = defaultTemplate.id ?? defaultTemplate.template_id ?? ''
      const name = defaultTemplate.name ?? ''
      defaultTemplateForType.value = { id, name }
      selectedDocumentTemplateId.value = id
      templateFields.value = sanitizeTemplateFields(fields || [])
    }

    const response = await documentApi.listTemplates(DOCUMENT_TYPE)
    const templates = (response.templates || response.Templates || []) as TemplateItem[]
    availableDocumentTemplates.value = favoriteStore.sortWithFavoritesFirst(templates)
    if (!defaultTemplate && templates.length) {
      const fallback = templates.find((t: any) => t.is_default || t.IsDefault) || templates[0]
      if (fallback) selectedDocumentTemplateId.value = fallback.id || fallback.template_id || ''
    }
    if (selectedDocumentTemplateId.value && selectedOwner.value) {
      await loadTemplatePreview(selectedDocumentTemplateId.value)
    }
  } catch (error: any) {
    console.error('Failed to load document templates:', error)
  } finally {
    isLoadingTemplates.value = false
  }
}

// Load template preview using the same data we will send to generate (so preview = final)
const loadTemplatePreview = async (templateId: string) => {
  if (!templateId) {
    selectedTemplatePreview.value = ''
    showPreview.value = false
    return
  }

  isLoadingPreview.value = true
  showPreview.value = true

  try {
    const data = buildStatementData()
    const response = await documentApi.previewTemplate(templateId, { data })
    selectedTemplatePreview.value = response.html || ''
  } catch (error: any) {
    console.error('Failed to load template preview:', error)
    selectedTemplatePreview.value = ''
  } finally {
    isLoadingPreview.value = false
  }
}

watch(
  () => [selectedDocumentTemplateId.value, selectedOwner.value, formData.period_start, formData.period_end],
  () => {
    if (selectedDocumentTemplateId.value && selectedOwner.value) {
      loadTemplatePreview(selectedDocumentTemplateId.value)
    }
  },
)

// When user picks a different template (e.g. on step 3), fetch its fields so we know what the template expects
watch(selectedDocumentTemplateId, async (id) => {
  if (!id || defaultTemplateForType.value?.id === id) return
  try {
    const full = await documentApi.getTemplate(id)
    templateFields.value = sanitizeTemplateFields(full.fields || [])
  } catch {
    templateFields.value = []
  }
})

const fillStepIndex = computed(() =>
  hasFieldsToFillStep.value ? (hasMultipleDefaults.value ? 4 : 3) : -1,
)
const nextStep = () => {
  if (currentStep.value < totalSteps.value && canProceed.value) {
    const next = currentStep.value + 1
    if (fillStepIndex.value >= 0 && next === fillStepIndex.value) {
      ensureTemplateFieldValuesInit()
    }
    currentStep.value = next
    if (currentStep.value === reviewStepIndex.value && selectedDocumentTemplateId.value) {
      loadTemplatePreview(selectedDocumentTemplateId.value)
    }
  }
}

const prevStep = () => {
  if (currentStep.value > 1) {
    currentStep.value--
  }
}

const handleComplete = async () => {
  if (!selectedOwner.value) {
    toast.error({
      key: 'statements.errors.noOwner',
      fallback: 'Please select an owner',
    })
    return
  }

  isSubmitting.value = true
  showError.value = false

  try {
    // Backend-driven assembly (PoC parity). `POST /owners/:id/statements`
    // computes sites + tenants + recap + expenses + previousBalance +
    // remittance + balanceToRemit server-side AND asynchronously renders the
    // PDF. The response comes back with `document_path: ""` — the PDF link
    // populates a few seconds later when the renderer finishes. The detail
    // page subscribes to that event, so we navigate the operator straight
    // there.
    const ownerId = selectedOwner.value.id
    // Send `currency` explicitly — the backend assembler uses it to scope
    // which expenses/rental_incomes get attached to the statement record.
    // Without it the totals still compute but the line-item arrays come back
    // empty, which makes the PDF's DÉPENSES table render zero rows
    // (PoC parity: this is what their request sends).
    const statementCurrency = ownerBalance.value.currency || 'XOF'
    const statement = await ownerApi.generateStatement(ownerId, {
      period_start: formData.period_start,
      period_end: formData.period_end,
      statement_type: formData.statement_type,
      currency: statementCurrency,
    })

    showSuccess.value = true
    toast.success({
      key: 'statements.generate.success',
      fallback: 'Statement generated — preparing the PDF…',
    })
    // After generate, poll for the PDF (owner-scoped endpoint) and open it inline
    // when ready. This avoids redirecting the operator to the statement detail page.
    try {
      await waitForPdfAndOpen(ownerId, statement.id)
    } catch (pollErr) {
      console.warn('PDF polling failed or timed out:', pollErr)
      // Keep user on the generate page; they can view the statement later.
      toast.info({ key: 'statements.generate.pending', fallback: 'PDF is being prepared. It may take a few moments.' })
    }
  } catch (err: unknown) {
    console.error('Failed to generate statement:', err)
    showError.value = true
    if (err instanceof TemplateNotPublishedError) {
      handleDocumentGenerateError(err, { toast, router, t })
      errorMessage.value = t('documents.messages.templateNotPublished', 'This template has no published version. Go to Administration > Templates and publish a version before generating.')
      return
    }
    const errAny = err as { response?: { data?: { message?: string; details?: string } }; message?: string }
    const errorMsg = errAny?.response?.data?.message || errAny?.message || 'Failed to generate statement'
    const errorDetails = errAny?.response?.data?.details || ''

    if (errorMsg.includes('template not found') || errorDetails.includes('template not found')) {
      errorMessage.value = t(
        'statements.errors.noTemplate',
        'No statement template available. Please create a template first in Documents > Templates.',
      )
    } else {
      errorMessage.value = errorMsg
    }

    toast.error({
      key: 'statements.generate.error',
      fallback: errorMessage.value,
    })
  } finally {
    isSubmitting.value = false
  }
}

// Poll for the generated PDF and open it when ready. Tries the owner-scoped
// PDF endpoint first, then falls back to polling the statement record for a
// `document_path` and downloading via the documents API.
async function waitForPdfAndOpen(ownerId: string, statementId: string) {
  const maxAttempts = 15
  const intervalMs = 1000
  const token = (authStore as any).accessToken || (authStore as any).access_token || null
  const headers: Record<string, string> = {}
  if (token) headers.Authorization = `Bearer ${token}`

  for (let attempt = 0; attempt < maxAttempts; attempt++) {
    try {
      // Try the owner-scoped PDF endpoint which may block/stream when ready.
      const pdfResp = await fetch(`/api/v1/owners/${ownerId}/statements/${statementId}/pdf?inline=true`, {
        credentials: 'include',
        headers,
      })
      if (pdfResp.ok) {
        const blob = await pdfResp.blob()
        const url = URL.createObjectURL(blob)
        window.open(url, '_blank', 'noopener,noreferrer')
        return
      }

      // If PDF endpoint not ready, check statement record for document_path
      const stmt = await ownerApi.getStatement(ownerId, statementId)
      const docPath = stmt?.document_path || ''
      const match = docPath.match(/documents\/([^/]+)/)
      if (match && match[1]) {
        const documentId = match[1]
        try {
          // Try same-origin document download
          const dlHeaders: Record<string, string> = {}
          if (token) dlHeaders.Authorization = `Bearer ${token}`
          const resp = await fetch(`/api/v1/documents/${documentId}/download`, {
            credentials: 'include',
            headers: dlHeaders,
          })
          if (resp.ok) {
            const blob = await resp.blob()
            const url = URL.createObjectURL(blob)
            window.open(url, '_blank', 'noopener,noreferrer')
            return
          }
          // Try presigned fallback via API client
          try {
            const presigned = await documentApi.getDocumentDownloadUrl(documentId)
            if (presigned) {
              window.open(presigned, '_blank', 'noopener,noreferrer')
              return
            }
          } catch (e) {
            // continue to retry
          }
        } catch (err) {
          // continue polling
        }
      }
    } catch (err) {
      // ignore and retry
    }

    // Wait before next attempt
    await new Promise((resolve) => setTimeout(resolve, intervalMs))
  }

  throw new Error('PDF not ready')
}

function humanizeProp(prop: string): string {
  return prop
    .replace(/_/g, ' ')
    .replace(/([a-z])([A-Z])/g, '$1 $2')
    .replace(/^\w/, (c) => c.toUpperCase())
}

/** Translate a template field/prop name using statements.fieldLabels.*, falling back to humanized English. */
function translateFieldName(name: string): string {
  if (!name) return ''
  // Normalize: try exact, camelCase, and snake_case variants
  const key = `statements.fieldLabels.${name}`
  const translated = t(key, '')
  if (translated && translated !== key) return translated
  // Try camelCase (e.g. "total_amount" -> "totalAmount")
  const camel = name.replace(/_([a-z])/g, (_, c) => c.toUpperCase())
  if (camel !== name) {
    const camelKey = `statements.fieldLabels.${camel}`
    const camelTr = t(camelKey, '')
    if (camelTr && camelTr !== camelKey) return camelTr
  }
  return humanizeProp(name)
}

/** Translate a composite field label like "Remittance" (object field) — uses name or label as key. */
function translateFieldLabel(field: { name: string; label?: string }): string {
  // Prefer translated field name; fall back to provided label or humanized name
  const byName = translateFieldName(field.name)
  if (byName && byName !== humanizeProp(field.name)) return byName
  return field.label || humanizeProp(field.name)
}

function getTemplateFieldProp(fieldName: string, prop: string): string {
  const obj = formData.templateFieldValues[fieldName] as Record<string, string> | undefined
  return obj?.[prop] ?? ''
}
function setTemplateFieldProp(fieldName: string, prop: string, value: string): void {
  const obj = formData.templateFieldValues[fieldName] as Record<string, string> | undefined
  if (obj) {
    obj[prop] = value
  } else {
    formData.templateFieldValues[fieldName] = { [prop]: value }
  }
}

const monthOptions = computed(() => {
  const locale = (i18next.language || 'en').toLowerCase().startsWith('fr') ? 'fr-FR' : 'en-US'
  return Array.from({ length: 12 }, (_, i) => {
    const label = new Date(2000, i, 1).toLocaleDateString(locale, { month: 'long' })
    return {
      value: String(i + 1),
      label: label.charAt(0).toUpperCase() + label.slice(1),
    }
  })
})

const yearOptions = Array.from({ length: 10 }, (_, i) => {
  const year = new Date().getFullYear() - i
  return { value: String(year), label: String(year) }
})

// Computed properties to convert between string (for v-model) and number (for formData)
const periodMonthString = computed({
  get: () => String(formData.period_month),
  set: (val: string) => {
    formData.period_month = parseInt(val) || 1
    calculatePeriodDates()
  },
})

const periodYearString = computed({
  get: () => String(formData.period_year),
  set: (val: string) => {
    formData.period_year = parseInt(val) || new Date().getFullYear()
    calculatePeriodDates()
  },
})
</script>

<template>
  <div class="bg-zinc-50">
    <!-- Header -->
    <div class="sticky -top-6 z-10 bg-white border-b border-zinc-200 -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 pt-6 pb-4">
      <PageHeader
        :title="t('statements.generate.title', 'Generate Owner Statement')"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <Button variant="ghost" size="sm" @click="router.push('/documents/generate')">
            <ArrowLeft class="h-4 w-4 mr-2" />
            {{ t('common.buttons.back', 'Back') }}
          </Button>
        </template>
      </PageHeader>
    </div>

    <!-- Main Content -->
    <div class="max-w-4xl mx-auto px-6 py-8">
      <!-- Progress Steps -->
      <div class="mb-8">
        <div class="flex items-center justify-between">
          <div
            v-for="(step, index) in stepLabels"
            :key="index"
            class="flex items-center flex-1"
          >
            <div class="flex items-center">
              <div
                :class="[
                  'flex items-center justify-center w-10 h-10 rounded-full border-2 transition-colors',
                  currentStep > index + 1
                    ? 'bg-primary-600 border-primary text-white'
                    : currentStep === index + 1
                      ? 'bg-primary-600 border-primary text-white'
                      : 'bg-white border-zinc-300 text-zinc-500',
                ]"
              >
                <CheckCircle v-if="currentStep > index + 1" class="h-6 w-6" />
                <span v-else class="font-semibold">{{ index + 1 }}</span>
              </div>
              <div class="ml-3 hidden sm:block">
                <div
                  :class="[
                    'text-sm font-medium',
                    currentStep >= index + 1 ? 'text-zinc-900' : 'text-zinc-500',
                  ]"
                >
                  {{ step }}
                </div>
              </div>
            </div>
            <div
              v-if="index < stepLabels.length - 1"
              :class="[
                'flex-1 h-0.5 mx-4',
                currentStep > index + 1 ? 'bg-primary-600' : 'bg-zinc-300',
              ]"
            />
          </div>
        </div>
      </div>

      <!-- Step Content -->
      <div class="bg-white rounded-lg shadow-sm border border-zinc-200 p-6">
        <Transition name="step-fade" mode="out-in">
          <div :key="currentStep">
          <!-- Step 1a: Select Template (only when multiple defaults) – card grid -->
          <div v-if="hasMultipleDefaults && currentStep === 1" class="space-y-6">
            <div>
              <h2 class="text-xl font-semibold text-zinc-900">
                {{ t('documents.generate.selectTemplateStep', 'Select Template') }}
              </h2>
              <p class="mt-1 text-sm text-muted-foreground">
                {{ t('documents.generate.multipleDefaultsHint', 'More than one default template is set. Choose which one to use for this document.') }}
              </p>
            </div>
            <div v-if="isLoadingTemplates" class="flex items-center justify-center py-12">
              <Loader2 class="h-8 w-8 animate-spin text-primary-600" />
            </div>
            <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <button
                v-for="tpl in defaultTemplates"
                :key="tpl.id ?? tpl.template_id"
                type="button"
                :aria-pressed="selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')"
                @click="selectedDocumentTemplateId = tpl.id ?? tpl.template_id ?? ''"
                :class="[
                  'relative flex flex-col items-center text-center rounded-xl border-2 p-6 transition-all min-h-[160px]',
                  'hover:border-primary-500 hover:shadow-lg hover:bg-primary-50/30',
                  selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')
                    ? 'border-primary-600 bg-primary-50/50 shadow-md ring-2 ring-primary-600 ring-offset-2'
                    : 'border-zinc-200 bg-white',
                ]"
              >
                <div
                  :class="[
                    'flex items-center justify-center w-14 h-14 rounded-xl mb-4',
                    selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')
                      ? 'bg-primary-600 text-white'
                      : 'bg-zinc-100 text-zinc-600',
                  ]"
                >
                  <FileText class="h-7 w-7" />
                </div>
                <span class="text-base font-semibold text-zinc-900 line-clamp-2">
                  {{ tpl.name || t('documents.noTemplateSelected', 'Untitled Template') }}
                </span>
                <span
                  v-if="selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')"
                  class="absolute top-3 right-3 flex h-7 w-7 items-center justify-center rounded-full bg-primary-600 text-white"
                  aria-hidden="true"
                >
                  <Check class="h-4 w-4" />
                </span>
              </button>
            </div>
          </div>

          <!-- Step 1 / 2: Select Owner -->
          <div v-if="currentStep === (hasMultipleDefaults ? 2 : 1)" class="space-y-6">
            <h2 class="text-xl font-semibold text-zinc-900">
              {{ t('statements.steps.owner', 'Select Owner') }}
            </h2>

            <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('statements.form.owner', 'Owner') }}
                <RequiredField :required="true" />
              </label>
              <SearchableSelect
                v-model="formData.owner_id"
                :options="
                  owners.map((o) => ({
                    value: o.id,
                    label:
                      getOwnerDisplayName(o) +
                      (o.owner_code ? ` (${o.owner_code})` : '') +
                      (o.email ? ` — ${o.email}` : ''),
                  }))
                "
                :placeholder="t('statements.form.ownerPlaceholder', 'Search and select an owner')"
                :loading="isLoadingData"
              />
            </div>

            <div v-if="selectedOwner" class="mt-6 p-4 bg-zinc-50 rounded-xl border border-zinc-100">
              <h3 class="text-sm font-medium text-zinc-900 mb-3">
                {{ t('statements.ownerInfo', 'Owner Information') }}
              </h3>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 text-sm">
                <div class="flex flex-col">
                  <span class="text-[10px] font-medium text-zinc-400 uppercase">{{ t('common.name', 'Name') }}</span>
                  <span class="font-medium text-zinc-900 truncate">
                    {{ getOwnerDisplayName(selectedOwner) }}
                  </span>
                </div>
                <div
                  v-if="selectedOwner.owner_type === 'individual' && selectedOwner.company_name"
                  class="flex flex-col"
                >
                  <span class="text-[10px] font-medium text-zinc-400 uppercase">{{ t('common.company', 'Company') }}</span>
                  <span class="font-medium text-zinc-900 truncate">{{ selectedOwner.company_name }}</span>
                </div>
                <div class="flex flex-col">
                  <span class="text-[10px] font-medium text-zinc-400 uppercase">{{ t('common.email', 'Email') }}</span>
                  <span class="font-medium text-zinc-900 truncate">{{ selectedOwner.email }}</span>
                </div>
                <div class="flex flex-col">
                  <span class="text-[10px] font-medium text-zinc-400 uppercase">{{ t('common.phone', 'Phone') }}</span>
                  <span class="font-medium text-zinc-900">{{ selectedOwner.phone }}</span>
                </div>
                <div v-if="eligibleStatementPropertyCount > 0" class="flex flex-col">
                  <span class="text-[10px] font-medium text-zinc-400 uppercase">{{ t('statements.propertiesCount', 'Properties') }}</span>
                  <span class="font-medium text-zinc-900">{{ eligibleStatementPropertyCount }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 2 / 3: Select Period -->
          <div v-if="currentStep === (hasMultipleDefaults ? 3 : 2)" class="space-y-6">
            <h2 class="text-xl font-semibold text-zinc-900">
              {{ t('statements.steps.period', 'Select Period') }}
            </h2>

            <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('statements.form.statementType', 'Statement Type') }}
                <RequiredField :required="true" />
              </label>
              <div class="grid grid-cols-3 gap-4">
                <button
                  v-for="type in ['monthly', 'quarterly', 'annual']"
                  :key="type"
                  @click="formData.statement_type = type as any"
                  :class="[
                    'px-4 py-3 border rounded-lg text-sm font-medium transition-colors',
                    formData.statement_type === type
                      ? 'bg-primary-600 text-white border-primary'
                      : 'bg-white text-zinc-700 border-zinc-300 hover:bg-zinc-50',
                  ]"
                >
                  {{ t(`statements.types.${type}`, type.charAt(0).toUpperCase() + type.slice(1)) }}
                </button>
              </div>
            </div>

            <div v-if="formData.statement_type === 'monthly'" class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('statements.form.month', 'Month') }}
                  <RequiredField :required="true" />
                </label>
                <SearchableSelect
                  v-model="periodMonthString"
                  :options="monthOptions"
                  :placeholder="t('statements.form.monthPlaceholder', 'Select month')"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('statements.form.year', 'Year') }}
                  <RequiredField :required="true" />
                </label>
                <SearchableSelect
                  v-model="periodYearString"
                  :options="yearOptions"
                  :placeholder="t('statements.form.yearPlaceholder', 'Select year')"
                />
              </div>
            </div>

            <div v-else class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('statements.form.periodStart', 'Period Start') }}
                  <RequiredField :required="true" />
                </label>
                <DatePicker
                  v-model="formData.period_start"
                  :placeholder="t('statements.form.selectPeriodStart', 'Select period start')"
                  :max="formData.period_end || undefined"
                  required
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('statements.form.periodEnd', 'Period End') }}
                  <RequiredField :required="true" />
                </label>
                <DatePicker
                  v-model="formData.period_end"
                  :placeholder="t('statements.form.selectPeriodEnd', 'Select period end')"
                  :min="formData.period_start || undefined"
                  required
                />
              </div>
            </div>

            <div v-if="formData.period_start && formData.period_end" class="p-4 bg-primary-50 rounded-lg">
              <p class="text-sm text-primary-700">
                {{ t('statements.periodInfo', 'Period') }}:
                <strong>{{ formData.period_start }}</strong> to
                <strong>{{ formData.period_end }}</strong>
              </p>
            </div>
          </div>

          <!-- Step 3 (optional): Fill template fields left to fill -->
          <div v-if="hasFieldsToFillStep && currentStep === (hasMultipleDefaults ? 4 : 3)" class="space-y-6">
            <h2 class="text-xl font-semibold text-zinc-900">
              {{ t('statements.steps.fillTemplateFields', 'Fill template fields') }}
            </h2>
            <p class="text-sm text-muted-foreground">
              {{ t('statements.fillTemplateFieldsHint', 'The template expects these fields. Fill in what you need; the rest will use defaults.') }}
            </p>
            <div class="space-y-4">
              <template v-for="f in fieldsLeftToFill" :key="f.name">
                <!-- Object (e.g. remittance, summary): show nested inputs -->
                <div v-if="f.type === 'object' && f.props?.length" class="rounded-lg border border-border p-4 space-y-3">
                  <p class="text-sm font-medium text-foreground">{{ translateFieldLabel(f) }}</p>
                  <div class="grid gap-3 sm:grid-cols-2">
                    <template v-for="prop in f.props" :key="prop">
                      <div>
                        <label class="block text-xs font-medium text-muted-foreground mb-1">{{ translateFieldName(prop) }}</label>
                        <input
                          :value="getTemplateFieldProp(f.name, prop)"
                          type="text"
                          class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                          :placeholder="translateFieldName(prop)"
                          @input="setTemplateFieldProp(f.name, prop, ($event.target as HTMLInputElement).value)"
                        />
                      </div>
                    </template>
                  </div>
                </div>
                <!-- Array: placeholder for now (template may use empty list) -->
                <div v-else-if="f.type === 'array'" class="rounded-lg border border-border p-3">
                  <p class="text-sm font-medium text-foreground">{{ translateFieldLabel(f) }}</p>
                  <p class="text-xs text-muted-foreground mt-1">{{ t('statements.fillTemplateFields.arrayHint', 'Uses default values from owner/period.') }}</p>
                </div>
                <!-- String/number: single input -->
                <div v-else>
                  <label class="block text-sm font-medium text-foreground mb-1">{{ translateFieldLabel(f) }}</label>
                  <input
                    v-model="formData.templateFieldValues[f.name]"
                    :type="f.type === 'number' ? 'number' : 'text'"
                    class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                    :placeholder="translateFieldLabel(f)"
                  />
                </div>
              </template>
            </div>
          </div>

          <!-- Review & Generate (last step) -->
          <div v-if="currentStep === reviewStepIndex" :key="reviewStepIndex" class="space-y-6">
            <h2 class="text-xl font-semibold text-zinc-900">
              {{ t('statements.steps.review', 'Review & Generate') }}
            </h2>

            <!-- Template: loaded upfront so we know which fields to fill; preview shows how data fits -->
            <div v-if="defaultTemplateForType" class="flex items-center gap-2 text-sm text-muted-foreground">
              {{ t('documents.defaultTemplate.usingForThis', 'Using template') }}: <strong class="text-foreground">{{ defaultTemplateForType.name }}</strong>.
              <router-link to="/administration/templates" class="text-primary hover:underline">{{ t('documents.defaultTemplate.changeInDocuments', 'Change in Documents') }}</router-link>
            </div>
            <div v-else class="space-y-2">
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('statements.form.template', 'Statement Template') }}
              </label>
              <SearchableSelect
                v-model="selectedDocumentTemplateId"
                :options="
                  availableDocumentTemplates.map((t) => ({
                    value: t.id || t.template_id || '',
                    label: t.name || 'Untitled Template',
                  }))
                "
                :placeholder="t('statements.form.templatePlaceholder', 'Select a template (optional)')"
                :loading="isLoadingTemplates"
              />
              <p class="text-xs text-muted-foreground mt-1">
                {{ t('documents.defaultTemplate.setOnceHint', 'Set a default template in Documents → Templates to skip this step next time.') }}
              </p>
            </div>

            <!-- Template fields: what this template expects (from default or selected template) -->
            <div v-if="templateFields.length > 0" class="rounded-lg border border-border bg-muted/30 p-3">
              <p class="text-sm font-medium text-foreground mb-2">
                {{ t('statements.templateFields', 'Template fields') }}
              </p>
              <p class="text-xs text-muted-foreground mb-2">
                {{ t('statements.templateFieldsHint', 'The preview below shows how your selections (owner, period) fill these fields.') }}
              </p>
              <div class="flex flex-wrap gap-2">
                <span
                  v-for="f in templateFields"
                  :key="f.name"
                  class="inline-flex items-center rounded-md bg-muted px-2 py-1 text-xs font-medium text-muted-foreground"
                >
                  {{ translateFieldLabel(f) }}
                </span>
              </div>
            </div>

            <!-- Preview: same data as will be used for generation.
                 Frontend now mirrors backend assembler rules (property/lease
                 filtering, period date-range format, FrenchMonthShort months),
                 so this preview faithfully predicts the PDF. -->
            <div v-if="showPreview" class="mt-6">
              <div class="flex items-center justify-between mb-4">
                <h3 class="text-lg font-semibold text-zinc-900">
                  {{ t('statements.preview', 'Preview') }}
                </h3>
                <Button
                  variant="outline"
                  size="sm"
                  @click="loadTemplatePreview(selectedDocumentTemplateId)"
                  :disabled="isLoadingPreview || !selectedDocumentTemplateId"
                >
                  <Eye class="h-4 w-4 mr-2" />
                  {{ t('common.buttons.refresh', 'Refresh Preview') }}
                </Button>
              </div>

              <div
                v-if="isLoadingPreview"
                class="flex items-center justify-center p-12 border border-zinc-200 rounded-lg bg-zinc-50"
              >
                <Loader2 class="h-6 w-6 animate-spin text-primary-600 mr-2" />
                <span class="text-zinc-600">{{ t('statements.loadingPreview', 'Loading preview...') }}</span>
              </div>

              <div
                v-else-if="selectedTemplatePreview"
                class="border border-zinc-200 rounded-lg overflow-hidden"
              >
                <iframe
                  :srcdoc="selectedTemplatePreview"
                  class="w-full h-[600px] border-0"
                  frameborder="0"
                />
              </div>

              <div
                v-else
                class="p-12 border border-zinc-200 rounded-lg bg-zinc-50 text-center text-zinc-500"
              >
                {{ t('statements.noPreview', 'No preview available') }}
              </div>
            </div>

            <!-- Summary -->
            <div class="mt-6 p-4 bg-zinc-50 rounded-lg">
              <h3 class="text-sm font-medium text-zinc-900 mb-3">
                {{ t('statements.summaryTitle', 'Summary') }}
              </h3>
              <div class="space-y-2 text-sm">
                <div class="flex justify-between">
                  <span class="text-zinc-600">{{ t('statements.summary.owner', 'Owner') }}:</span>
                  <span class="font-medium">
                    {{ selectedOwner ? getOwnerDisplayName(selectedOwner) : '' }}
                  </span>
                </div>
                <div class="flex justify-between">
                  <span class="text-zinc-600">{{ t('statements.summary.type', 'Type') }}:</span>
                  <span class="font-medium">
                    {{ t(`statements.types.${formData.statement_type}`, formData.statement_type) }}
                  </span>
                </div>
                <div class="flex justify-between">
                  <span class="text-zinc-600">{{ t('statements.summary.period', 'Period') }}:</span>
                  <span class="font-medium">
                    {{ formData.period_start }} to {{ formData.period_end }}
                  </span>
                </div>
              </div>
            </div>
          </div>
          </div>
        </Transition>
      </div>

      <!-- Navigation Buttons -->
      <div class="mt-6 flex items-center justify-between">
        <Button
          variant="outline"
          :disabled="currentStep === 1"
          @click="prevStep"
        >
          <ArrowLeft class="h-4 w-4 mr-2" />
          {{ t('common.buttons.previous', 'Previous') }}
        </Button>

        <div class="flex gap-3">
          <Button
            v-if="currentStep < totalSteps"
            :disabled="!canProceed"
            @click="nextStep"
          >
            {{ t('common.buttons.next', 'Next') }}
            <ArrowRight class="h-4 w-4 ml-2" />
          </Button>

          <Button
            v-else
            :disabled="!canProceed || isSubmitting"
            @click="handleComplete"
          >
            <Loader2
              v-if="isSubmitting"
              class="h-4 w-4 mr-2 animate-spin"
            />
            <CheckCircle v-else class="h-4 w-4 mr-2" />
            {{ t('statements.generate.button', 'Generate Statement') }}
          </Button>
        </div>
      </div>
    </div>

    <!-- Success Modal -->
    <div
      v-if="showSuccess"
      class="fixed inset-0 bg-zinc-900/80 flex items-center justify-center z-50"
      @click="showSuccess = false"
    >
      <div
        class="bg-white rounded-lg p-6 max-w-md w-full mx-4"
        @click.stop
      >
        <div class="flex items-center justify-center w-12 h-12 bg-green-100 rounded-full mx-auto mb-4">
          <CheckCircle class="h-6 w-6 text-green-600" />
        </div>
        <h3 class="text-lg font-semibold text-zinc-900 text-center mb-2">
          {{ t('statements.generate.success', 'Statement Generated!') }}
        </h3>
        <p class="text-sm text-zinc-600 text-center mb-4">
          {{ t('statements.generate.successMessage', 'The statement has been generated successfully.') }}
        </p>
        <Button class="w-full" @click="router.push('/documents')">
          {{ t('common.buttons.viewDocuments', 'View Documents') }}
        </Button>
      </div>
    </div>

    <!-- Error Modal -->
    <div
      v-if="showError"
      class="fixed inset-0 bg-zinc-900/70 flex items-center justify-center z-50"
      @click="showError = false"
    >
      <div
        class="bg-white rounded-lg p-6 max-w-md w-full mx-4"
        @click.stop
      >
        <div class="flex items-center justify-center w-12 h-12 bg-red-100 rounded-full mx-auto mb-4">
          <AlertCircle class="h-6 w-6 text-red-600" />
        </div>
        <h3 class="text-lg font-semibold text-zinc-900 text-center mb-2">
          {{ t('statements.generate.error', 'Generation Failed') }}
        </h3>
        <p class="text-sm text-zinc-600 text-center mb-4">
          {{ errorMessage }}
        </p>
        <Button class="w-full" @click="showError = false">
          {{ t('common.buttons.close', 'Close') }}
        </Button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.step-fade-enter-active,
.step-fade-leave-active {
  transition: opacity 0.3s ease;
}

.step-fade-enter-from,
.step-fade-leave-to {
  opacity: 0;
}
</style>

