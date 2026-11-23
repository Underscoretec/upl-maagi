<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { PlusCircle, Landmark, Users, Building2, BookOpen, X } from 'lucide-vue-next'
import Fuse from 'fuse.js'
import { useAccountStore } from '@/stores/accountStore'
import { propertyApi } from '@/services/propertyApi'
import { leaseApi, getLeaseDisplayLabel } from '@/services/leaseApi'
import type { Lease } from '@/services/leaseApi'
import { accountApi } from '@/services/accountApi'
import { ownerApi } from '@/services/ownerApi'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import type { Property } from '@/types/property'
import type { RenterAccount, OwnerAccount } from '@/types/account'
import { toast } from '@/utils/toast'
import { formatMoneyFromMinor, majorToMinor } from '@/utils/accountMoney'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'

/** Format amount from minor units without currency symbol */
function formatAmountFromMinor(minorUnits: number): string {
  const major = minorUnits / 100
  return String(Math.round(major)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}
import Button from '@/components/ui/Button.vue'
import { Sheet } from '@/components/ui/sheet'
import { Accordion } from '@/components/ui/accordion'
import DatePicker from '@/components/ui/DatePicker.vue'

const props = withDefaults(
  defineProps<{
    /** When `agency`, mount loads agency account + stats + `/accounts/agency/ledger` first (finance ledger route). */
    defaultTab?: 'renter' | 'owner' | 'agency'
  }>(),
  { defaultTab: 'renter' },
)

const router = useRouter()
const route = useRoute()
const { t } = useTranslation()
const store = useAccountStore()

const activeTab = ref<'renter' | 'owner' | 'agency'>(props.defaultTab)
const properties = ref<Property[]>([])
const selectedPropertyId = ref('')

// Load properties for renter filter dropdown
async function loadProperties() {
  try {
    const res = await propertyApi.getProperties({ page: 1, page_size: 100 })
    const list = res.data?.properties ?? []
    properties.value = Array.isArray(list) ? list : []
  } catch {
    properties.value = []
  }
}

function toSingleQueryValue(v: unknown): string {
  if (v == null) return ''
  if (Array.isArray(v)) return (v[0] != null ? String(v[0]) : '')
  return String(v)
}

// Sync from route.query.property_id (deep link from property detail)
function applyPropertyIdFromRoute() {
  const q = toSingleQueryValue(route.query.property_id)
  if (q) {
    store.setRenterPropertyFilter(q)
    selectedPropertyId.value = q
    activeTab.value = 'renter'
  } else {
    selectedPropertyId.value = store.renterPropertyId || ''
  }
}

onMounted(async () => {
  await loadProperties()
  applyPropertyIdFromRoute()
  agencyLedgerFromDateInput.value = store.agencyLedgerFromDate
  agencyLedgerToDateInput.value = store.agencyLedgerToDate
  if (activeTab.value === 'renter') {
    await Promise.all([store.fetchRenterAccounts(), store.fetchRenterStats()])
  } else if (activeTab.value === 'owner') {
    await Promise.all([store.fetchOwnerAccounts(), store.fetchOwnerStats(), hydrateOwnerCache()])
  } else if (activeTab.value === 'agency') {
    await Promise.all([store.fetchAgencyAccount(), store.fetchAgencyStats(), store.fetchAgencyLedger()])
  }
})

watch(activeTab, async (tab) => {
  if (tab === 'renter') {
    await Promise.all([store.fetchRenterAccounts(), store.fetchRenterStats()])
  } else if (tab === 'owner') {
    await Promise.all([store.fetchOwnerAccounts(), store.fetchOwnerStats(), hydrateOwnerCache()])
  } else if (tab === 'agency') {
    await Promise.all([store.fetchAgencyAccount(), store.fetchAgencyStats(), store.fetchAgencyLedger()])
  }
})

watch(selectedPropertyId, (v) => {
  store.setRenterPropertyFilter(v || '')
  if (activeTab.value === 'renter') {
    store.fetchRenterAccounts()
  }
})

watch(
  () => route.query.property_id,
  (q) => {
    const id = toSingleQueryValue(q)
    if (id) {
      store.setRenterPropertyFilter(id)
      selectedPropertyId.value = id
      activeTab.value = 'renter'
      store.fetchRenterAccounts().then(() => store.fetchRenterStats())
    }
  },
)

const renterStatusOptions = computed(() => [
  { value: '', label: t('accounts.filters.allStatuses', 'All statuses') },
  { value: 'current', label: t('accounts.renterStatus.current', 'Current') },
  { value: 'in_arrears', label: t('accounts.renterStatus.in_arrears', 'In arrears') },
  { value: 'settling', label: t('accounts.renterStatus.settling', 'Settling') },
  { value: 'awaiting_payment', label: t('accounts.renterStatus.awaiting_payment', 'Awaiting payment') },
  { value: 'awaiting_refund', label: t('accounts.renterStatus.awaiting_refund', 'Awaiting refund') },
  { value: 'in_collections', label: t('accounts.renterStatus.in_collections', 'In collections') },
  { value: 'settled', label: t('accounts.renterStatus.settled', 'Settled') },
  { value: 'written_off', label: t('accounts.renterStatus.written_off', 'Written off') },
])

const ownerStatusOptions = computed(() => [
  { value: '', label: t('accounts.filters.allStatuses', 'All statuses') },
  { value: 'active', label: t('accounts.ownerStatus.active', 'Active') },
  { value: 'pending_payout', label: t('accounts.ownerStatus.pending_payout', 'Pending payout') },
  { value: 'payout_processing', label: t('accounts.ownerStatus.payout_processing', 'Payout processing') },
  { value: 'overpaid', label: t('accounts.ownerStatus.overpaid', 'Overpaid') },
  { value: 'suspended', label: t('accounts.ownerStatus.suspended', 'Suspended') },
  { value: 'closed', label: t('accounts.ownerStatus.closed', 'Closed') },
])

const statusOptions = computed(() =>
  activeTab.value === 'renter' ? renterStatusOptions.value : ownerStatusOptions.value,
)

const selectedStatus = ref('')
const searchQuery = ref('')
watch(selectedStatus, (v) => {
  if (activeTab.value === 'renter') {
    store.setRenterStatusFilter(v)
    store.fetchRenterAccounts()
  } else {
    store.setOwnerStatusFilter(v)
    store.fetchOwnerAccounts()
  }
})

function goToDetail(type: 'renter' | 'owner', id: string) {
  router.push({ name: 'account-detail', params: { type, id } })
}

// Status badge classes matching app design patterns
function getStatusBadgeClass(status: string): string {
  const map: Record<string, string> = {
    current: 'bg-zinc-50 text-primary border-primary/20',
    active: 'bg-zinc-50 text-primary border-primary/20',
    settled: 'bg-zinc-50 text-primary border-primary/20',
    in_arrears: 'bg-red-50 text-red-600 border-red-600/20',
    in_collections: 'bg-red-50 text-red-600 border-red-600/20',
    written_off: 'bg-red-50 text-red-600 border-red-600/20',
    suspended: 'bg-red-50 text-red-600 border-red-600/20',
    settling: 'bg-amber-50 text-amber-500 border-amber-500/20',
    awaiting_payment: 'bg-amber-50 text-amber-500 border-amber-500/20',
    awaiting_refund: 'bg-amber-50 text-amber-500 border-amber-500/20',
    pending_payout: 'bg-amber-50 text-amber-500 border-amber-500/20',
    payout_processing: 'bg-primary-50 text-primary-700 border-primary-200',
    overpaid: 'bg-amber-50 text-amber-500 border-amber-500/20',
    closed: 'bg-zinc-50 text-zinc-500 border-zinc-200',
  }
  return map[status] ?? 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

function getLedgerEntryBadgeClass(entryType: string): string {
  const map: Record<string, string> = {
    payment: 'bg-zinc-50 text-primary border-primary/20',
    credit: 'bg-zinc-50 text-primary border-primary/20',
    income: 'bg-zinc-50 text-primary border-primary/20',
    refund: 'bg-primary-50 text-primary-700 border-primary-200',
    charge: 'bg-amber-50 text-amber-500 border-amber-500/20',
    debit: 'bg-amber-50 text-amber-500 border-amber-500/20',
    expense: 'bg-amber-50 text-amber-500 border-amber-500/20',
    write_off: 'bg-red-50 text-red-600 border-red-600/20',
  }
  return map[entryType] ?? 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

// Stats cards (renter)
const renterStatsCards = computed(() => {
  const stats = store.renterStats
  if (!stats) return []
  const totalOutstanding = stats.total_outstanding?.amount ?? 0
  const currency = stats.total_outstanding?.currency ?? ''
  return [
    { label: t('accounts.stats.totalOutstanding', 'Total outstanding'), value: totalOutstanding, currency, isMoney: true },
    ...Object.entries(stats.counts_by_status || {}).map(([status, count]) => ({
      label: t(`accounts.renterStatus.${status}`, status),
      value: count,
      currency: '',
      isMoney: false,
    })),
  ].filter((c) => c.label)
})

// Stats cards (owner)
const ownerStatsCards = computed(() => {
  const stats = store.ownerStats
  if (!stats) return []
  const totalOwed = stats.total_owed?.amount ?? 0
  const currency = stats.total_owed?.currency ?? ''
  return [
    { label: t('accounts.stats.totalOwed', 'Total owed to owners'), value: totalOwed, currency, isMoney: true },
    ...Object.entries(stats.counts_by_status || {}).map(([status, count]) => ({
      label: t(`accounts.ownerStatus.${status}`, status),
      value: count,
      currency: '',
      isMoney: false,
    })),
  ].filter((c) => c.label)
})

const statsCards = computed(() => {
  if (activeTab.value === 'renter') return renterStatsCards.value
  if (activeTab.value === 'owner') return ownerStatsCards.value
  return agencyStatsCards.value
})


const isLoading = computed(() =>
  activeTab.value === 'renter' ? store.isLoadingRenters : store.isLoadingOwners,
)
const accounts = computed(() =>
  activeTab.value === 'renter' ? store.renterAccounts : store.ownerAccounts,
)
const displayedAccounts = computed(() => {
  const q = searchQuery.value.trim()
  if (!q) return accounts.value

  if (activeTab.value === 'renter') {
    const fuse = new Fuse(accounts.value as RenterAccount[], {
      keys: [
        { name: 'renter_name', weight: 0.6 },
        { name: 'renter_email', weight: 0.3 },
        { name: 'renter_phone', weight: 0.1 },
      ],
      threshold: 0.4,
      ignoreLocation: true,
      minMatchCharLength: 1,
    })
    return fuse.search(q).map((r) => r.item)
  }

  // Owner tab — enrich rows with cached owner display info before fuzzy matching
  // since the backend often returns OwnerAccount without owner_name populated.
  const enriched = (accounts.value as OwnerAccount[]).map((a) => {
    const cached = a.owner_id ? ownerCache.value.get(a.owner_id) : undefined
    return {
      account: a,
      name: a.owner_name || cached?.name || '',
      email: a.owner_email || cached?.email || '',
      phone: a.owner_phone || cached?.phone || '',
    }
  })
  const fuse = new Fuse(enriched, {
    keys: [
      { name: 'name', weight: 0.6 },
      { name: 'email', weight: 0.3 },
      { name: 'phone', weight: 0.1 },
    ],
    threshold: 0.4,
    ignoreLocation: true,
    minMatchCharLength: 1,
  })
  return fuse.search(q).map((r) => r.item.account)
})
const totalCount = computed(() =>
  activeTab.value === 'renter' ? store.renterTotalCount : store.ownerTotalCount,
)
const currentPage = computed(() =>
  activeTab.value === 'renter' ? store.renterPage : store.ownerPage,
)
const totalPages = computed(() =>
  activeTab.value === 'renter' ? store.renterTotalPages : store.ownerTotalPages,
)

function setPage(p: number) {
  if (activeTab.value === 'renter') {
    store.setRenterPage(p)
    store.fetchRenterAccounts()
  } else {
    store.setOwnerPage(p)
    store.fetchOwnerAccounts()
  }
}

function getRenterIdentity(acc: RenterAccount) {
  return acc.renter_name || acc.renter_email || acc.id
}

/**
 * Owner-id → display info cache.
 *
 * Backend OwnerAccount rows often come back without owner_name/email
 * populated. Rather than show a UUID, we hydrate from `/owners` and look
 * up by `owner_id`. The cache is populated lazily on owner-tab activation
 * and on the open-owner modal mount, so it's a single fetch.
 */
const ownerCache = ref<Map<string, { name: string; email?: string; phone?: string }>>(new Map())

function getOwnerIdentity(acc: OwnerAccount) {
  if (acc.owner_name) return acc.owner_name
  const cached = acc.owner_id ? ownerCache.value.get(acc.owner_id) : undefined
  if (cached?.name) return cached.name
  if (acc.owner_email) return acc.owner_email
  if (cached?.email) return cached.email
  return acc.id
}

async function hydrateOwnerCache() {
  if (ownerCache.value.size > 0) return
  try {
    const { owners } = await ownerApi.getOwners({ page: 1, page_size: 200 })
    const map = new Map<string, { name: string; email?: string; phone?: string }>()
    for (const o of owners || []) {
      const isCompany = ['company', 'trust', 'partnership'].includes(o.owner_type)
      const name = (isCompany && o.company_name
        ? o.company_name
        : `${o.first_name || ''} ${o.last_name || ''}`.trim()) || ''
      if (!name) continue
      map.set(o.id, { name, email: o.email, phone: o.phone })
    }
    ownerCache.value = map
  } catch {
    // Non-blocking; UI falls back to email or id.
  }
}

const breadcrumbs = computed(() => [
  { label: t('accounts.title', 'Accounts'), path: '/accounts' },
])

const selectedPropertyTitle = computed(() => {
  if (!selectedPropertyId.value) return ''
  const p = properties.value.find((x) => x.id === selectedPropertyId.value)
  if (!p) return selectedPropertyId.value
  if (p.title) return p.title
  if (p.address && typeof p.address === 'object' && 'city' in p.address) return (p.address as { city?: string }).city ?? p.id
  return p.city ?? p.id
})

const isFilteredByProperty = computed(() => !!store.renterPropertyId && activeTab.value === 'renter')

const heroTitle = computed(() => {
  if (isFilteredByProperty.value && selectedPropertyTitle.value) {
    return t('accounts.titleForProperty', 'Accounts · {{property}}', { property: selectedPropertyTitle.value })
  }
  return t('accounts.title', 'Accounts')
})

function clearPropertyFilter() {
  selectedPropertyId.value = ''
  store.setRenterPropertyFilter('')
  router.replace({ query: { ...route.query, property_id: undefined } })
  store.fetchRenterAccounts().then(() => store.fetchRenterStats())
}

// --- Agency tab ---
const showAgencyIncomeModal = ref(false)
const showAgencyExpenseModal = ref(false)
const agencyIncomeAmount = ref('')
const agencyIncomeDescription = ref('')
const agencyIncomeCategory = ref('income')
const agencyExpenseAmount = ref('')
const agencyExpenseDescription = ref('')
const agencyExpenseCategory = ref('expense')
const isSubmittingAgency = ref(false)
const agencyLedgerFromDateInput = ref('')
const agencyLedgerToDateInput = ref('')

const agencyBalanceDisplay = computed(() => {
  const acc = store.agencyAccount
  const stats = store.agencyStats
  if (acc?.balance) return { amount: acc.balance.amount, currency: acc.balance.currency ?? acc.currency ?? 'XOF' }
  if (stats?.balance) return { amount: stats.balance.amount, currency: stats.balance.currency ?? 'XOF' }
  return { amount: 0, currency: 'XOF' }
})

const agencyStatsCards = computed(() => {
  const stats = store.agencyStats
  const balance = agencyBalanceDisplay.value
  const cards = [
    { label: t('accounts.agency.balance', 'Agency balance'), value: balance.amount, currency: balance.currency, isMoney: true },
  ]
  if (stats?.total_income?.amount != null) {
    cards.push({ label: t('accounts.agency.totalIncome', 'Total income'), value: stats.total_income.amount, currency: stats.total_income.currency ?? balance.currency, isMoney: true })
  }
  if (stats?.total_expense?.amount != null) {
    cards.push({ label: t('accounts.agency.totalExpense', 'Total expense'), value: stats.total_expense.amount, currency: stats.total_expense.currency ?? balance.currency, isMoney: true })
  }
  return cards
})

async function submitAgencyIncome() {
  const amountRaw = agencyIncomeAmount.value
  const amountStr = typeof amountRaw === 'string' ? amountRaw.trim() : (amountRaw != null && amountRaw !== '' ? String(amountRaw) : '')
  const descRaw = agencyIncomeDescription.value
  const desc = typeof descRaw === 'string' ? descRaw.trim() : (descRaw != null ? String(descRaw) : '')
  if (!amountStr || !desc) {
    toast.error(t('accounts.agency.enterAmountAndDescription', 'Enter amount and description.'))
    return
  }
  const amountMajor = parseFloat(amountStr)
  if (Number.isNaN(amountMajor) || amountMajor <= 0) {
    toast.error(t('accounts.ledger.enterAmount', 'Enter a valid amount.'))
    return
  }
  isSubmittingAgency.value = true
  try {
    const currency = store.agencyAccount?.currency ?? 'XOF'
    await store.postAgencyIncome({
      amount: majorToMinor(amountMajor, currency),
      currency,
      category: agencyIncomeCategory.value || undefined,
      description: desc,
    })
    toast.success(t('accounts.agency.incomePosted', 'Income posted.'))
    showAgencyIncomeModal.value = false
    agencyIncomeAmount.value = ''
    agencyIncomeDescription.value = ''
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : String(e))
  } finally {
    isSubmittingAgency.value = false
  }
}

async function submitAgencyExpense() {
  const amountRaw = agencyExpenseAmount.value
  const amountStr = typeof amountRaw === 'string' ? amountRaw.trim() : (amountRaw != null && amountRaw !== '' ? String(amountRaw) : '')
  const descRaw = agencyExpenseDescription.value
  const desc = typeof descRaw === 'string' ? descRaw.trim() : (descRaw != null ? String(descRaw) : '')
  if (!amountStr || !desc) {
    toast.error(t('accounts.agency.enterAmountAndDescription', 'Enter amount and description.'))
    return
  }
  const amountMajor = parseFloat(amountStr)
  if (Number.isNaN(amountMajor) || amountMajor <= 0) {
    toast.error(t('accounts.ledger.enterAmount', 'Enter a valid amount.'))
    return
  }
  isSubmittingAgency.value = true
  try {
    const currency = store.agencyAccount?.currency ?? 'XOF'
    await store.postAgencyExpense({
      amount: majorToMinor(amountMajor, currency),
      currency,
      category: agencyExpenseCategory.value || undefined,
      description: desc,
    })
    toast.success(t('accounts.agency.expensePosted', 'Expense posted.'))
    showAgencyExpenseModal.value = false
    agencyExpenseAmount.value = ''
    agencyExpenseDescription.value = ''
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : String(e))
  } finally {
    isSubmittingAgency.value = false
  }
}

function applyAgencyLedgerDateRange() {
  store.setAgencyLedgerDateRange(agencyLedgerFromDateInput.value, agencyLedgerToDateInput.value)
  void store.fetchAgencyLedger()
}

function clearAgencyLedgerDateRange() {
  agencyLedgerFromDateInput.value = ''
  agencyLedgerToDateInput.value = ''
  store.setAgencyLedgerDateRange('', '')
  void store.fetchAgencyLedger()
}

function setAgencyLedgerPage(p: number) {
  store.setAgencyLedgerPage(p)
  store.fetchAgencyLedger()
}

const agencyLedgerTotalPages = computed(() => {
  const size = store.agencyLedgerPageSize
  const total = store.agencyLedgerTotal
  return Math.max(1, Math.ceil(total / size))
})

// --- Open financial renter account (links lease → ledger) — side sheet + paginated lease list ---
const OPEN_RENTER_PAGE_SIZE = 15
const showOpenRenterSheet = ref(false)
const openRenterSheetLeases = ref<Lease[]>([])
const openRenterSheetTotal = ref(0)
const openRenterSheetPage = ref(1)
const openRenterSearchDraft = ref('')
const appliedOpenRenterSearch = ref('')
const loadingOpenRenterSheet = ref(false)
const openingLeaseId = ref('')
const selectedLeaseIds = ref<Set<string>>(new Set())
const isBulkOpening = ref(false)

// --- Open owner financial account ---
// Opens an OwnerAccount (the financial-side ledger) for an existing owner
// profile. Without this, expenses with bearer_type=owner can't post — the
// backend rejects with "OwnerAccount not found" because the ledger lookup
// at posting time fails. Mirrors the renter flow but simpler: pick an
// owner, set currency + optional commission, submit.
const showOpenOwnerModal = ref(false)
const isOpeningOwnerAccount = ref(false)
const ownerPickerOptions = ref<{ value: string; label: string }[]>([])
const isLoadingOwnerPicker = ref(false)
const newOwnerAccount = ref({
  owner_id: '',
  currency: 'XOF',
  commission_rate: '',
})

async function loadOwnerPickerOptions() {
  isLoadingOwnerPicker.value = true
  try {
    const { owners } = await ownerApi.getOwners({ page: 1, page_size: 200 })
    // Drop owners who already have an OwnerAccount — keeping them in the
    // picker would just produce a "already exists" 400 on submit.
    const accountedOwnerIds = new Set(
      (store.ownerAccounts || []).map((a) => a.owner_id).filter(Boolean) as string[],
    )
    // Also seed the display cache from the same response — saves a second
    // request and means submitOpenOwnerAccount can attach owner_name to
    // the create payload immediately.
    const cache = new Map(ownerCache.value)
    const options: { value: string; label: string }[] = []
    for (const o of owners || []) {
      const isCompany = ['company', 'trust', 'partnership'].includes(o.owner_type)
      const name = (isCompany && o.company_name
        ? o.company_name
        : `${o.first_name || ''} ${o.last_name || ''}`.trim()) || o.id.slice(0, 8)
      cache.set(o.id, { name, email: o.email, phone: o.phone })
      if (accountedOwnerIds.has(o.id)) continue
      const code = o.owner_code ? ` (${o.owner_code})` : ''
      const email = o.email ? ` — ${o.email}` : ''
      options.push({ value: o.id, label: `${name}${code}${email}` })
    }
    ownerCache.value = cache
    ownerPickerOptions.value = options
  } catch (err) {
    console.error('Failed to load owners for account picker:', err)
    ownerPickerOptions.value = []
  } finally {
    isLoadingOwnerPicker.value = false
  }
}

async function openOpenOwnerModal() {
  newOwnerAccount.value = { owner_id: '', currency: 'XOF', commission_rate: '' }
  showOpenOwnerModal.value = true
  await loadOwnerPickerOptions()
}

async function submitOpenOwnerAccount() {
  if (!newOwnerAccount.value.owner_id) return
  isOpeningOwnerAccount.value = true
  try {
    const rate = newOwnerAccount.value.commission_rate.trim()
    // Pull the picked owner's display info from our cache so the resulting
    // OwnerAccount row has owner_name/owner_email populated. Without these
    // the table falls back to the account UUID, which is unreadable.
    const picked = ownerCache.value.get(newOwnerAccount.value.owner_id)
    await accountApi.createOwnerAccount({
      owner_id: newOwnerAccount.value.owner_id,
      currency: newOwnerAccount.value.currency || 'XOF',
      ...(rate ? { commission_rate: Number(rate) } : {}),
      ...(picked?.name ? { owner_name: picked.name } : {}),
      ...(picked?.email ? { owner_email: picked.email } : {}),
      ...(picked?.phone ? { owner_phone: picked.phone } : {}),
    })
    toast.success(t('accounts.openOwner.success', 'Owner account opened.'))
    showOpenOwnerModal.value = false
    await store.fetchOwnerAccounts()
  } catch (err) {
    const msg = err instanceof Error ? err.message : t('accounts.openOwner.failed', 'Failed to open owner account.')
    toast.error(msg)
  } finally {
    isOpeningOwnerAccount.value = false
  }
}

const existingLeaseIds = computed(() => new Set(store.renterAccounts.map((a) => a.lease_id)))

const openRenterTotalPages = computed(() =>
  Math.max(1, Math.ceil(openRenterSheetTotal.value / OPEN_RENTER_PAGE_SIZE)),
)

const openRenterPageSummaryText = computed(() =>
  t('accounts.openRenter.pageSummary', 'Page {{page}} of {{totalPages}} · {{total}} leases', {
    page: openRenterSheetPage.value,
    totalPages: openRenterTotalPages.value,
    total: openRenterSheetTotal.value,
  }),
)

function isLeaseEligibleForOpenAccount(l: Lease): boolean {
  const allowed = new Set<Lease['status']>(['active', 'pending'])
  const rid = l.renter_id != null ? String(l.renter_id).trim() : ''
  if (!rid) return false
  if (!allowed.has(l.status)) return false
  if (existingLeaseIds.value.has(l.id)) return false
  return true
}

function openRenterEligibilityLabel(l: Lease): string {
  if (existingLeaseIds.value.has(l.id)) {
    return t('accounts.openRenter.statusHasAccount', 'Already open')
  }
  const rid = l.renter_id != null ? String(l.renter_id).trim() : ''
  if (!rid) return t('accounts.openRenter.statusNoRenter', 'No renter')
  const allowed = new Set<Lease['status']>(['active', 'pending'])
  if (!allowed.has(l.status)) {
    return t('accounts.openRenter.statusLeaseNotActive', 'Not active / pending')
  }
  return t('accounts.openRenter.statusEligible', 'Ready to open')
}

const eligibleLeases = computed(() =>
  openRenterSheetLeases.value.filter((l) => isLeaseEligibleForOpenAccount(l)),
)

const allEligibleSelected = computed(() =>
  eligibleLeases.value.length > 0 && eligibleLeases.value.every((l) => selectedLeaseIds.value.has(l.id)),
)

const selectedEligibleCount = computed(() =>
  eligibleLeases.value.filter((l) => selectedLeaseIds.value.has(l.id)).length,
)

function toggleLeaseSelection(leaseId: string) {
  const next = new Set(selectedLeaseIds.value)
  if (next.has(leaseId)) next.delete(leaseId)
  else next.add(leaseId)
  selectedLeaseIds.value = next
}

function toggleSelectAll() {
  if (allEligibleSelected.value) {
    const next = new Set(selectedLeaseIds.value)
    for (const l of eligibleLeases.value) next.delete(l.id)
    selectedLeaseIds.value = next
  } else {
    const next = new Set(selectedLeaseIds.value)
    for (const l of eligibleLeases.value) next.add(l.id)
    selectedLeaseIds.value = next
  }
}

async function bulkOpenAccounts() {
  const ids = eligibleLeases.value.filter((l) => selectedLeaseIds.value.has(l.id)).map((l) => l.id)
  if (!ids.length) return
  isBulkOpening.value = true
  let opened = 0
  let failed = 0
  for (const id of ids) {
    try {
      await submitOpenRenterAccountForLease(id)
      opened++
    } catch {
      failed++
    }
  }
  isBulkOpening.value = false
  selectedLeaseIds.value = new Set()
  if (opened > 0) {
    toast.success(t('accounts.openRenter.bulkSuccess', '{{count}} account(s) opened successfully.', { count: opened }))
  }
  if (failed > 0) {
    toast.error(t('accounts.openRenter.bulkFailed', '{{count}} account(s) failed to open.', { count: failed }))
  }
}

const bulkOpenLabel = computed(() => {
  if (isBulkOpening.value) return t('common.labels.loading', 'Loading...')
  if (selectedEligibleCount.value > 0)
    return t('accounts.openRenter.bulkOpenCount', 'Open {{count}} account(s)', {
      count: selectedEligibleCount.value,
    })
  return t('accounts.openRenter.bulkOpenNone', 'Open accounts')
})

async function loadOpenRenterSheetPage() {
  loadingOpenRenterSheet.value = true
  try {
    const res = await leaseApi.listLeases({
      page: openRenterSheetPage.value,
      page_size: OPEN_RENTER_PAGE_SIZE,
      search: appliedOpenRenterSearch.value.trim() || undefined,
      sort_by: 'startDate',
      sort_order: 'desc',
    })
    openRenterSheetLeases.value = res.leases
    openRenterSheetTotal.value = res.total
  } catch {
    openRenterSheetLeases.value = []
    openRenterSheetTotal.value = 0
    toast.error(t('accounts.openRenter.loadLeasesError', 'Could not load leases.'))
  } finally {
    loadingOpenRenterSheet.value = false
  }
}

function extractApiError(e: unknown): string {
  if (e && typeof e === 'object' && 'response' in e) {
    const data = (e as { response?: { data?: { message?: string; error?: string } } }).response?.data
    if (data?.message) return data.message
    if (data?.error) return String(data.error)
  }
  if (e instanceof Error) return e.message
  return String(e)
}

async function openOpenRenterSheet() {
  showOpenRenterSheet.value = true
  openRenterSheetPage.value = 1
  appliedOpenRenterSearch.value = ''
  openRenterSearchDraft.value = ''
  selectedLeaseIds.value = new Set()
  try {
    await store.fetchRenterAccounts()
    await loadOpenRenterSheetPage()
  } catch {
    toast.error(t('accounts.openRenter.loadLeasesError', 'Could not load leases.'))
  }
}

function applyOpenRenterSearch() {
  appliedOpenRenterSearch.value = openRenterSearchDraft.value
  openRenterSheetPage.value = 1
  void loadOpenRenterSheetPage()
}

function setOpenRenterSheetPage(p: number) {
  const next = Math.min(Math.max(1, p), openRenterTotalPages.value)
  openRenterSheetPage.value = next
  void loadOpenRenterSheetPage()
}

async function submitOpenRenterAccountForLease(leaseId: string) {
  const row = openRenterSheetLeases.value.find((x) => x.id === leaseId)
  if (!row || !isLeaseEligibleForOpenAccount(row)) {
    toast.error(
      t(
        'accounts.openRenter.cannotOpenThisLease',
        'This lease cannot be opened. It must be active or pending, have a renter, and not already have a financial account.',
      ),
    )
    return
  }
  openingLeaseId.value = leaseId
  try {
    const lease = await leaseApi.getLeaseById(leaseId)
    const rid = lease.renter_id != null ? String(lease.renter_id).trim() : ''
    if (!rid) {
      toast.error(t('accounts.openRenter.noRenterOnLease', 'This lease has no renter assigned.'))
      return
    }
    const prop = await propertyApi.getPropertyById(lease.property_id)
    const ownerId = prop.owner_id != null ? String(prop.owner_id).trim() : ''
    if (!ownerId) {
      toast.error(t('accounts.openRenter.noOwnerOnProperty', 'Property has no owner.'))
      return
    }
    const currency =
      lease.security_deposit?.currency ||
      lease.monthly_rent?.currency ||
      prop.purchase_price?.currency ||
      'XOF'
    await accountApi.createRenterAccount({
      renter_id: rid,
      lease_id: lease.id,
      property_id: lease.property_id,
      owner_id: ownerId,
      unit_id: lease.unit_id || undefined,
      security_deposit: lease.security_deposit?.amount ?? 0,
      currency,
      renter_name: lease.renter_name || undefined,
      renter_email: lease.renter_email || undefined,
      renter_phone: lease.renter_phone || undefined,
    })
    toast.success(t('accounts.openRenter.success', 'Financial renter account opened.'))
    await Promise.all([store.fetchRenterAccounts(), store.fetchRenterStats()])
    await loadOpenRenterSheetPage()
  } catch (e: unknown) {
    toast.error(extractApiError(e))
  } finally {
    openingLeaseId.value = ''
  }
}

const tabNavClass = (tab: 'renter' | 'owner' | 'agency') =>
  [
    'inline-flex items-center gap-2 rounded-md px-3 py-2 text-sm font-medium transition-all',
    activeTab.value === tab
      ? 'bg-background text-foreground shadow-sm border border-border'
      : 'text-muted-foreground hover:text-foreground border border-transparent',
  ].join(' ')
</script>

<template>
  <div class="bg-background text-foreground">
    <div class="max-w-[1600px] mx-auto space-y-4">
      <Breadcrumb :items="breadcrumbs" />

      <!-- Page hero -->
      <header
        class="rounded-xl border border-border bg-card px-5 py-6 sm:px-6 sm:py-7 flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between"
      >
        <div class="space-y-2 min-w-0">
          <p class="text-xs font-medium text-muted-foreground">
            {{ t('accounts.heroCategory', 'Finance') }}
          </p>
          <h1 class="text-2xl sm:text-3xl font-semibold tracking-tight">
            {{ heroTitle }}
          </h1>
          <p class="text-sm text-muted-foreground max-w-2xl leading-relaxed">
            {{ t('accounts.description', 'Renter and owner ledgers, balances, and settlement.') }}
          </p>
        </div>
        <div v-if="activeTab === 'agency'" class="flex flex-wrap items-center gap-2 shrink-0">
          <!-- Open renter / owner account CTAs intentionally hidden — account
               opening is an internal-only action and is no longer surfaced to
               end users on this page. Agency post-income / post-expense CTAs
               remain because they are user-facing finance actions. -->
          <Button size="sm" @click="showAgencyIncomeModal = true">
            {{ t('accounts.agency.postIncome', 'Post income') }}
          </Button>
          <Button size="sm" variant="outline" @click="showAgencyExpenseModal = true">
            {{ t('accounts.agency.postExpense', 'Post expense') }}
          </Button>
        </div>
      </header>

      <!-- Tabs -->
      <nav
        class="inline-flex flex-wrap items-center gap-1 rounded-lg border border-border bg-muted/40 p-1"
        aria-label="Account type"
      >
        <button type="button" :class="tabNavClass('renter')" @click="activeTab = 'renter'">
          <Users class="w-4 h-4 opacity-70" />
          {{ t('accounts.tabs.renters', 'Renter accounts') }}
        </button>
        <button type="button" :class="tabNavClass('owner')" @click="activeTab = 'owner'">
          <Building2 class="w-4 h-4 opacity-70" />
          {{ t('accounts.tabs.owners', 'Owner accounts') }}
        </button>
        <button type="button" :class="tabNavClass('agency')" @click="activeTab = 'agency'">
          <Landmark class="w-4 h-4 opacity-70" />
          {{ t('accounts.tabs.agency', 'Agency') }}
        </button>
      </nav>

      <!-- Agency account header card -->
      <div
        v-if="activeTab === 'agency' && store.isLoadingAgency && !store.agencyAccount"
        class="rounded-xl border border-border bg-card overflow-hidden"
      >
        <div class="px-6 py-4 border-b border-border bg-muted/30">
          <div class="h-5 w-48 bg-muted rounded animate-pulse" />
        </div>
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-4 px-5 py-4">
          <div v-for="i in 4" :key="i" class="h-10 bg-muted rounded animate-pulse" />
        </div>
      </div>
      <div v-else-if="activeTab === 'agency' && store.agencyAccount" class="rounded-xl border border-border bg-card overflow-hidden">
        <div class="px-6 py-4 border-b border-border bg-muted/30">
          <div class="flex items-center justify-between gap-3">
            <h3 class="text-base font-semibold text-foreground">{{ t('accounts.agency.accountName', store.agencyAccount.name || '—') }}</h3>
            <span class="inline-flex items-center rounded-full px-2.5 py-1 text-xs font-medium" :class="store.agencyAccount.status === 'active' ? 'bg-primary-100 text-primary-700 dark:bg-primary-700/40 dark:text-primary-300' : 'bg-muted text-muted-foreground'">
              {{ t(`accounts.agencyStatus.${store.agencyAccount.status}`, store.agencyAccount.status) }}
            </span>
          </div>
        </div>
        <div class="grid grid-cols-2 sm:grid-cols-4 divide-x divide-border">
          <div class="px-5 py-4">
            <p class="text-xs font-medium text-muted-foreground uppercase tracking-wide">{{ t('accounts.agency.currency', 'Currency') }}</p>
            <p class="mt-1 text-sm font-semibold text-foreground">{{ store.agencyAccount.currency || '—' }}</p>
          </div>
          <div class="px-5 py-4">
            <p class="text-xs font-medium text-muted-foreground uppercase tracking-wide">{{ t('accounts.balance', 'Balance') }}</p>
            <p class="mt-1 text-sm font-semibold text-foreground">{{ formatMoneyFromMinor(store.agencyAccount.balance?.amount ?? 0, store.agencyAccount.balance?.currency ?? store.agencyAccount.currency ?? 'XOF') }}</p>
          </div>
          <div class="px-5 py-4">
            <p class="text-xs font-medium text-muted-foreground uppercase tracking-wide">{{ t('accounts.agency.fiscalYearStart', 'Fiscal year start') }}</p>
            <p class="mt-1 text-sm font-semibold text-foreground">{{ store.agencyAccount.fiscal_year_start != null ? new Date(2000, store.agencyAccount.fiscal_year_start - 1).toLocaleString(undefined, { month: 'long' }) : '—' }}</p>
          </div>
          <div class="px-5 py-4">
            <p class="text-xs font-medium text-muted-foreground uppercase tracking-wide">{{ t('accounts.agency.openedAt', 'Opened') }}</p>
            <p class="mt-1 text-sm font-semibold text-foreground">{{ store.agencyAccount.opened_at ? new Date(store.agencyAccount.opened_at).toLocaleDateString() : '—' }}</p>
          </div>
        </div>
      </div>

      <!-- Stats cards -->
      <div v-if="statsCards.length > 0" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
        <div
          v-for="(card, i) in statsCards.slice(0, 4)"
          :key="i"
          class="rounded-xl border border-border bg-card p-5"
        >
          <p class="text-xs font-medium text-muted-foreground uppercase tracking-wide">{{ card.label }}</p>
          <p class="text-2xl font-semibold tabular-nums text-foreground mt-2">
            {{ (card as { isMoney?: boolean }).isMoney && card.currency ? formatMoneyFromMinor(card.value, card.currency) : card.value }}
          </p>
        </div>
      </div>

      <!-- Context when filtered by property -->
      <div
        v-if="isFilteredByProperty && selectedPropertyTitle"
        class="flex flex-wrap items-center gap-2 rounded-xl border border-border bg-muted/30 px-4 py-3 text-sm"
      >
        <span class="text-muted-foreground">{{ t('accounts.filteredByProperty', 'Property:') }}</span>
        <span class="font-medium text-foreground">{{ selectedPropertyTitle }}</span>
        <button
          type="button"
          class="ml-auto text-xs font-medium text-primary hover:underline transition-colors"
          @click="clearPropertyFilter"
        >
          {{ t('accounts.clearPropertyFilter', 'Clear filter') }}
        </button>
      </div>

      <!-- Filters (renter / owner only) -->
      <div v-if="activeTab !== 'agency'" class="rounded-xl border border-border bg-card p-4">
        <div class="flex flex-wrap items-center gap-3">
          <div class="flex-1 min-w-[220px] max-w-md">
            <input
              v-model="searchQuery"
              type="search"
              :placeholder="activeTab === 'renter'
                ? t('accounts.searchRenterPlaceholder', 'Search by renter name, email, or phone…')
                : t('accounts.searchOwnerPlaceholder', 'Search by owner name, email, or phone…')"
              :aria-label="t('accounts.searchAriaLabel', 'Search accounts')"
              class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
            />
          </div>
          <select
            v-model="selectedStatus"
            class="rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
          >
            <option
              v-for="opt in statusOptions"
              :key="opt.value"
              :value="opt.value"
            >
              {{ opt.label }}
            </option>
          </select>
          <template v-if="activeTab === 'renter'">
            <label class="sr-only" for="accounts-property-filter">{{ t('accounts.filterByProperty', 'Filter by property') }}</label>
            <select
              id="accounts-property-filter"
              v-model="selectedPropertyId"
              class="rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
            >
              <option value="">{{ t('accounts.filters.allProperties', 'All properties') }}</option>
              <option
                v-for="p in properties"
                :key="p.id"
                :value="p.id"
              >
                {{ p.title || p.city || p.id }}
              </option>
            </select>
          </template>
        </div>
      </div>

      <!-- Table (renter / owner) -->
      <div v-if="activeTab !== 'agency'" class="rounded-xl border border-border bg-card overflow-hidden">
        <!-- Loading skeleton -->
        <div v-if="isLoading" class="divide-y divide-border">
          <div class="bg-muted/40 px-6 py-3">
            <div class="h-3 w-24 bg-muted rounded animate-pulse"></div>
          </div>
          <div v-for="i in 5" :key="i" class="flex items-center gap-4 px-6 py-4">
            <div class="h-4 w-32 bg-muted rounded animate-pulse"></div>
            <div class="h-4 w-20 bg-muted rounded animate-pulse"></div>
            <div class="h-4 w-24 bg-muted rounded animate-pulse ml-auto"></div>
          </div>
        </div>

        <template v-else>
          <table class="w-full text-sm">
            <thead class="bg-muted/40 border-b border-border">
              <tr>
                <th class="w-[30%] min-w-[140px] text-left py-3 px-6 text-xs font-semibold text-muted-foreground uppercase tracking-wide">
                  {{ activeTab === 'renter' ? t('accounts.identity', 'Renter') : t('accounts.ownerIdentity', 'Owner') }}
                </th>
                <th class="w-[15%] min-w-[100px] text-left py-3 px-6 text-xs font-semibold text-muted-foreground uppercase tracking-wide">
                  {{ t('accounts.statusColumn', 'Status') }}
                </th>
                <th class="w-[20%] min-w-[100px] text-right py-3 px-6 text-xs font-semibold text-muted-foreground uppercase tracking-wide">
                  {{ t('accounts.balance', 'Balance') }}
                </th>
                <th class="w-[20%] min-w-[100px] text-right py-3 px-6 text-xs font-semibold text-muted-foreground uppercase tracking-wide hidden sm:table-cell">
                  {{ activeTab === 'renter' ? t('accounts.securityDeposit', 'Security deposit') : t('accounts.commission', 'Commission') }}
                </th>
                <th class="w-[15%] min-w-[80px] text-right py-3 px-6 text-xs font-semibold text-muted-foreground uppercase tracking-wide"></th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr
                v-for="acc in displayedAccounts"
                :key="acc.id"
                class="hover:bg-muted/40 transition-colors group cursor-pointer"
                @click="goToDetail(activeTab as 'renter' | 'owner', acc.id)"
              >
                <td class="py-3 px-6">
                  <span class="font-medium text-foreground">
                    {{ activeTab === 'renter' ? getRenterIdentity(acc as RenterAccount) : getOwnerIdentity(acc as OwnerAccount) }}
                  </span>
                </td>
                <td class="py-3 px-6">
                  <span
                    :class="getStatusBadgeClass(activeTab === 'renter' ? (acc as RenterAccount).status : (acc as OwnerAccount).status)"
                    class="inline-flex items-center px-2 py-0.5 rounded-md text-xs font-medium border whitespace-nowrap"
                  >
                    {{ activeTab === 'renter' ? t(`accounts.renterStatus.${(acc as RenterAccount).status}`, (acc as RenterAccount).status) : t(`accounts.ownerStatus.${(acc as OwnerAccount).status}`, (acc as OwnerAccount).status) }}
                  </span>
                </td>
                <td class="py-3 px-6 text-right font-medium text-foreground tabular-nums">
                  {{ formatMoneyFromMinor((acc as RenterAccount).balance?.amount ?? 0, (acc as RenterAccount).balance?.currency ?? acc.currency ?? '') }}
                </td>
                <td class="py-3 px-6 text-right text-muted-foreground tabular-nums hidden sm:table-cell">
                  <template v-if="activeTab === 'renter'">
                    {{ formatMoneyFromMinor((acc as RenterAccount).security_deposit_held?.amount ?? 0, (acc as RenterAccount).security_deposit_held?.currency ?? '') }}
                  </template>
                  <template v-else>
                    {{ (acc as OwnerAccount).commission_rate != null ? `${(acc as OwnerAccount).commission_rate}%` : '—' }}
                  </template>
                </td>
                <td class="py-3 px-6 text-right">
                  <button
                    type="button"
                    class="sm:opacity-0 sm:group-hover:opacity-100 text-xs font-medium text-primary hover:underline transition-all"
                    @click.stop="goToDetail(activeTab as 'renter' | 'owner', acc.id)"
                  >
                    {{ t('common.buttons.viewDetails', 'View Details') }}
                  </button>
                </td>
              </tr>
              <tr v-if="displayedAccounts.length === 0">
                <td colspan="5" class="py-16 px-6 text-center">
                  <div class="max-w-md mx-auto space-y-4">
                    <div
                      class="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-muted text-muted-foreground"
                    >
                      <BookOpen class="w-7 h-7" />
                    </div>
                    <p class="text-foreground font-medium">{{ t('accounts.noAccounts', 'No accounts found.') }}</p>
                    <p class="text-sm text-muted-foreground leading-relaxed">
                      {{
                        activeTab === 'renter'
                          ? t(
                              'accounts.emptyRenterHint',
                              'Open a financial account for an active lease so rent payments can post to the ledger.',
                            )
                          : t(
                              'accounts.emptyOwnerHint',
                              'Owner accounts appear when created for your property owners.',
                            )
                      }}
                    </p>
                    <!-- Empty-state Open renter / owner CTAs hidden — see hero comment. -->

                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </template>

        <!-- Pagination -->
        <div
          v-if="totalPages > 1"
          class="flex items-center justify-between border-t border-border px-6 py-4 bg-muted/20"
        >
          <div class="text-sm text-muted-foreground">
            <span class="hidden sm:inline">
              {{ (currentPage - 1) * 10 + 1 }}–{{ Math.min(currentPage * 10, totalCount) }}
              {{ t('accounts.of', 'of') }} {{ totalCount }}
            </span>
            <span class="sm:hidden font-medium">{{ currentPage }} / {{ totalPages }}</span>
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="px-3 py-1.5 text-sm border border-border rounded-md hover:bg-muted/60 disabled:opacity-50 disabled:cursor-not-allowed text-muted-foreground hover:text-foreground transition-colors"
              :disabled="currentPage <= 1"
              @click="setPage(currentPage - 1)"
            >
              {{ t('common.buttons.previous', 'Previous') }}
            </button>
            <button
              type="button"
              class="px-3 py-1.5 text-sm border border-border rounded-md hover:bg-muted/60 disabled:opacity-50 disabled:cursor-not-allowed text-muted-foreground hover:text-foreground transition-colors"
              :disabled="currentPage >= totalPages"
              @click="setPage(currentPage + 1)"
            >
              {{ t('common.buttons.next', 'Next') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Agency tab: ledger (GET /accounts/agency/ledger — not gated on agency account fetch) -->
      <div v-else class="space-y-4">
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h2 class="text-lg font-semibold text-foreground">
              {{ t('accounts.agencyLedgerSection', 'Agency ledger') }}
            </h2>
            <p class="text-sm text-muted-foreground mt-0.5">
              {{ t('accounts.agencyLedgerSubtitle', 'Income, expenses, and agency account movements.') }}
            </p>
          </div>
          <div class="w-full sm:w-auto min-w-[320px]">
            <Accordion
              :title="t('accounts.ledger.dateRangeFilter', 'Date range filter')"
              :default-open="false"
            >
              <div class="pt-3 flex items-end gap-2 flex-wrap">
                <div>
                  <label class="block text-[11px] font-medium text-muted-foreground mb-1 uppercase ">
                    {{ t('common.labels.from', 'From') }}
                  </label>
                  <DatePicker v-model="agencyLedgerFromDateInput" />
                </div>
                <div>
                  <label class="block text-[11px] font-medium text-muted-foreground mb-1 uppercase ">
                    {{ t('common.labels.to', 'To') }}
                  </label>
                  <DatePicker v-model="agencyLedgerToDateInput" />
                </div>
                <Button size="sm" class="h-9" @click="applyAgencyLedgerDateRange">
                  {{ t('common.buttons.apply', 'Apply') }}
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  class="h-9"
                  :disabled="!agencyLedgerFromDateInput && !agencyLedgerToDateInput"
                  @click="clearAgencyLedgerDateRange"
                >
                  {{ t('common.buttons.clear', 'Clear') }}
                </Button>
              </div>
            </Accordion>
          </div>
        </div>
        <div class="rounded-xl border border-border bg-card overflow-hidden">
          <div v-if="store.isLoadingAgencyLedger" class="p-8 text-center text-muted-foreground">
            <div class="animate-spin rounded-full h-8 w-8 border-2 border-muted border-t-primary mx-auto mb-3"></div>
            <p class="text-sm">{{ t('common.labels.loading', 'Loading...') }}</p>
          </div>
          <template v-else>
            <table class="w-full text-sm">
              <thead class="bg-muted/40 border-b border-border">
                <tr>
                  <th class="w-[20%] text-left py-3 px-6 text-xs font-semibold text-muted-foreground uppercase tracking-wide hidden sm:table-cell">
                    {{ t('accounts.ledger.date', 'Date') }}
                  </th>
                  <th class="w-[15%] text-left py-3 px-6 text-xs font-semibold text-muted-foreground uppercase tracking-wide">
                    {{ t('accounts.ledger.type', 'Type') }}
                  </th>
                  <th class="w-[40%] text-left py-3 px-6 text-xs font-semibold text-muted-foreground uppercase tracking-wide hidden md:table-cell">
                    {{ t('accounts.ledger.description', 'Description') }}
                  </th>
                  <th class="w-[25%] text-right py-3 px-6 text-xs font-semibold text-muted-foreground uppercase tracking-wide">
                    {{ t('accounts.ledger.amount', 'Amount') }}
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-border">
                <tr
                  v-for="entry in store.agencyLedgerEntries"
                  :key="entry.id"
                  class="transition-colors"
                  :class="['payment', 'credit', 'refund', 'income'].includes(entry.entry_type)
                    ? 'bg-primary-500/[0.06] dark:bg-primary-700/20 hover:bg-primary-500/[0.1]'
                    : 'bg-rose-500/[0.06] dark:bg-rose-950/15 hover:bg-rose-500/[0.1]'"
                >
                  <td class="py-3 px-6 text-muted-foreground text-sm hidden sm:table-cell">
                    {{ entry.occurred_at ? new Date(entry.occurred_at).toLocaleDateString() : '—' }}
                  </td>
                  <td class="py-3 px-6">
                    <span
                      :class="getLedgerEntryBadgeClass(entry.entry_type)"
                      class="inline-flex items-center px-2 py-0.5 rounded-md text-xs font-medium border whitespace-nowrap"
                    >
                      {{ t(`accounts.ledger.entryType.${entry.entry_type}`, entry.entry_type) }}
                    </span>
                  </td>
                  <td class="py-3 px-6 text-foreground hidden md:table-cell">{{ entry.description || '—' }}</td>
                  <td
                    class="py-3 px-6 text-right font-medium tabular-nums"
                    :class="['payment', 'credit', 'refund', 'income'].includes(entry.entry_type)
                      ? 'text-primary dark:text-primary-400'
                      : 'text-rose-600 dark:text-rose-400'"
                  >
                    {{ ['payment', 'credit', 'refund', 'income'].includes(entry.entry_type) ? '+' : '-' }}{{ formatAmountFromMinor(Math.abs(entry.amount?.amount ?? 0)) }}
                  </td>
                </tr>
                <tr v-if="store.agencyLedgerEntries.length === 0">
                  <td colspan="4" class="py-16 text-center text-muted-foreground">
                    <Landmark class="w-12 h-12 mx-auto mb-3 opacity-40" />
                    <p class="font-medium text-foreground">{{ t('accounts.ledger.noEntries', 'No ledger entries.') }}</p>
                  </td>
                </tr>
              </tbody>
            </table>
            <div
              v-if="agencyLedgerTotalPages > 1"
              class="flex items-center justify-between border-t border-border px-6 py-4 bg-muted/20"
            >
              <div class="text-sm text-muted-foreground">
                <span class="hidden sm:inline">
                  {{ (store.agencyLedgerPage - 1) * store.agencyLedgerPageSize + 1 }}–{{ Math.min(store.agencyLedgerPage * store.agencyLedgerPageSize, store.agencyLedgerTotal) }}
                  {{ t('accounts.of', 'of') }} {{ store.agencyLedgerTotal }}
                </span>
                <span class="sm:hidden font-medium">{{ store.agencyLedgerPage }} / {{ agencyLedgerTotalPages }}</span>
              </div>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  class="px-3 py-1.5 text-sm border border-border rounded-md hover:bg-muted/60 disabled:opacity-50 disabled:cursor-not-allowed text-muted-foreground hover:text-foreground transition-colors"
                  :disabled="store.agencyLedgerPage <= 1"
                  @click="setAgencyLedgerPage(store.agencyLedgerPage - 1)"
                >
                  {{ t('common.buttons.previous', 'Previous') }}
                </button>
                <button
                  type="button"
                  class="px-3 py-1.5 text-sm border border-border rounded-md hover:bg-muted/60 disabled:opacity-50 disabled:cursor-not-allowed text-muted-foreground hover:text-foreground transition-colors"
                  :disabled="store.agencyLedgerPage >= agencyLedgerTotalPages"
                  @click="setAgencyLedgerPage(store.agencyLedgerPage + 1)"
                >
                  {{ t('common.buttons.next', 'Next') }}
                </button>
              </div>
            </div>
          </template>
        </div>
      </div>

      <!-- Agency: Post income modal -->
      <Teleport to="body">
        <div
          v-if="showAgencyIncomeModal"
          class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
          role="dialog"
          aria-modal="true"
          aria-labelledby="agency-income-title"
          @click.self="showAgencyIncomeModal = false"
        >
          <div class="bg-card border border-border rounded-xl shadow-xl max-w-md w-full" @click.stop>
            <div class="p-5 border-b border-border">
              <h2 id="agency-income-title" class="text-lg font-semibold text-foreground">{{ t('accounts.agency.postIncome', 'Post income') }}</h2>
              <p class="text-sm text-muted-foreground mt-1">{{ t('accounts.ledger.amountHint', 'Amount in major units (e.g. 50.00).') }}</p>
            </div>
            <div class="p-5 space-y-4">
              <div>
                <label class="block text-sm font-medium text-foreground mb-1.5">{{ t('accounts.ledger.amount', 'Amount') }} ({{ agencyBalanceDisplay.currency }})</label>
                <input
                  v-model="agencyIncomeAmount"
                  type="number"
                  step="0.01"
                  min="0"
                  class="w-full rounded-lg border border-border bg-muted/50 px-3 py-2.5 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                  placeholder="0.00"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-foreground mb-1.5">{{ t('accounts.ledger.description', 'Description') }}</label>
                <input
                  v-model="agencyIncomeDescription"
                  type="text"
                  class="w-full rounded-lg border border-border bg-muted/50 px-3 py-2.5 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                  :placeholder="t('accounts.agency.descriptionPlaceholder', 'Description...')"
                />
              </div>
            </div>
            <div class="p-5 border-t border-border flex justify-end gap-2">
              <Button type="button" variant="outline" @click="showAgencyIncomeModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
              <Button type="button" :disabled="isSubmittingAgency" @click.prevent="submitAgencyIncome">{{ t('common.buttons.submit', 'Submit') }}</Button>
            </div>
          </div>
        </div>

        <!-- Agency: Post expense modal -->
        <div
          v-if="showAgencyExpenseModal"
          class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
          role="dialog"
          aria-modal="true"
          aria-labelledby="agency-expense-title"
          @click.self="showAgencyExpenseModal = false"
        >
          <div class="bg-card border border-border rounded-xl shadow-xl max-w-md w-full" @click.stop>
            <div class="p-5 border-b border-border">
              <h2 id="agency-expense-title" class="text-lg font-semibold text-foreground">{{ t('accounts.agency.postExpense', 'Post expense') }}</h2>
              <p class="text-sm text-muted-foreground mt-1">{{ t('accounts.ledger.amountHint', 'Amount in major units (e.g. 50.00).') }}</p>
            </div>
            <div class="p-5 space-y-4">
              <div>
                <label class="block text-sm font-medium text-foreground mb-1.5">{{ t('accounts.ledger.amount', 'Amount') }} ({{ agencyBalanceDisplay.currency }})</label>
                <input
                  v-model="agencyExpenseAmount"
                  type="number"
                  step="0.01"
                  min="0"
                  class="w-full rounded-lg border border-border bg-muted/50 px-3 py-2.5 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                  placeholder="0.00"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-foreground mb-1.5">{{ t('accounts.ledger.description', 'Description') }}</label>
                <input
                  v-model="agencyExpenseDescription"
                  type="text"
                  class="w-full rounded-lg border border-border bg-muted/50 px-3 py-2.5 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                  :placeholder="t('accounts.agency.descriptionPlaceholder', 'Description...')"
                />
              </div>
            </div>
            <div class="p-5 border-t border-border flex justify-end gap-2">
              <Button type="button" variant="outline" @click="showAgencyExpenseModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
              <Button type="button" :disabled="isSubmittingAgency" @click.prevent="submitAgencyExpense">{{ t('common.buttons.submit', 'Submit') }}</Button>
            </div>
          </div>
        </div>

        <!-- Open financial renter account — side sheet with selectable lease list -->
        <Sheet v-model:open="showOpenRenterSheet" direction="right" size="half">
          <div
            class="flex flex-col h-full bg-card text-foreground"
            role="dialog"
            aria-modal="true"
            aria-labelledby="open-renter-sheet-title"
            @click.stop
          >
            <!-- Header -->
            <div class="p-5 border-b border-border shrink-0">
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0 space-y-1">
                  <h2 id="open-renter-sheet-title" class="text-lg font-semibold">
                    {{ t('accounts.openRenter.sheetTitle', 'Open renter financial account') }}
                  </h2>
                  <p class="text-sm text-muted-foreground leading-relaxed">
                    {{ t('accounts.openRenter.sheetSubtitle', 'Select leases to open financial accounts for.') }}
                  </p>
                </div>
                <button
                  type="button"
                  class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-foreground shrink-0"
                  :aria-label="t('common.buttons.close', 'Close')"
                  @click="showOpenRenterSheet = false"
                >
                  <X class="w-5 h-5" />
                </button>
              </div>
              <!-- Bulk action bar -->
              <div class="flex items-center gap-3 mt-4">
                <Button
                  type="button"
                  :disabled="selectedEligibleCount === 0 || isBulkOpening"
                  @click.prevent="bulkOpenAccounts"
                  class="shrink-0"
                >
                  <PlusCircle class="w-4 h-4 mr-1.5" />
                  {{ bulkOpenLabel }}
                </Button>
                <input
                  v-model="openRenterSearchDraft"
                  type="search"
                  class="flex-1 min-w-0 rounded-md border border-input bg-background px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-ring"
                  :placeholder="t('accounts.openRenter.searchPlaceholder', 'Search by lease, property, or renter...')"
                  @keyup.enter="applyOpenRenterSearch"
                />
                <Button type="button" variant="secondary" class="shrink-0" @click="applyOpenRenterSearch">
                  {{ t('accounts.openRenter.search', 'Search') }}
                </Button>
              </div>
            </div>

            <!-- Lease list -->
            <div class="flex-1 min-h-0 overflow-auto">
              <div v-if="loadingOpenRenterSheet" class="flex flex-col items-center py-12 text-muted-foreground">
                <div class="animate-spin rounded-full h-8 w-8 border-2 border-muted border-t-primary mb-3" />
                <p class="text-sm">{{ t('common.labels.loading', 'Loading...') }}</p>
              </div>
              <template v-else>
                <div v-if="openRenterSheetLeases.length === 0" class="text-sm text-muted-foreground py-8 text-center px-4">
                  {{ t('accounts.openRenter.emptyPage', 'No leases found.') }}
                </div>
                <div v-else>
                  <!-- Select all row -->
                  <label
                    class="flex items-center gap-3 px-5 py-3 bg-muted/30 border-b border-border cursor-pointer hover:bg-muted/50 transition-colors"
                    :class="{ 'opacity-50 cursor-not-allowed': eligibleLeases.length === 0 }"
                  >
                    <input
                      type="checkbox"
                      class="w-4 h-4 rounded border-border text-primary focus:ring-primary/30 accent-primary"
                      :checked="allEligibleSelected"
                      :disabled="eligibleLeases.length === 0"
                      @change="toggleSelectAll"
                    />
                    <span class="text-xs font-semibold text-muted-foreground uppercase tracking-wide">
                      {{ t('accounts.openRenter.selectAll', 'Select all eligible') }}
                      <span v-if="eligibleLeases.length > 0" class="text-foreground">({{ eligibleLeases.length }})</span>
                    </span>
                    <span class="ml-auto text-xs text-muted-foreground">
                      {{ openRenterPageSummaryText }}
                    </span>
                  </label>
                  <!-- Lease rows -->
                  <div class="divide-y divide-border">
                    <label
                      v-for="l in openRenterSheetLeases"
                      :key="l.id"
                      class="flex items-start gap-3 px-5 py-3.5 transition-colors"
                      :class="[
                        isLeaseEligibleForOpenAccount(l) ? 'cursor-pointer hover:bg-muted/30' : 'opacity-50 cursor-not-allowed',
                        selectedLeaseIds.has(l.id) ? 'bg-primary/5' : '',
                      ]"
                    >
                      <input
                        type="checkbox"
                        class="w-4 h-4 mt-0.5 rounded border-border text-primary focus:ring-primary/30 accent-primary shrink-0"
                        :checked="selectedLeaseIds.has(l.id)"
                        :disabled="!isLeaseEligibleForOpenAccount(l)"
                        @change="toggleLeaseSelection(l.id)"
                      />
                      <div class="flex-1 min-w-0">
                        <div class="flex items-center gap-2 flex-wrap">
                          <p class="text-sm font-semibold text-foreground">
                            {{ l.property_name || l.property_code || '—' }}
                          </p>
                          <span
                            class="inline-flex items-center rounded-full px-2 py-0.5 text-[10px] font-bold uppercase tracking-wide"
                            :class="{
                              'bg-primary-100 text-primary-700': l.status === 'active',
                              'bg-amber-100 text-amber-700': l.status === 'pending',
                              'bg-slate-100 text-slate-500': l.status !== 'active' && l.status !== 'pending',
                            }"
                          >
                            {{ l.status }}
                          </span>
                          <span
                            v-if="existingLeaseIds.has(l.id)"
                            class="inline-flex items-center rounded-full bg-primary-100 text-primary-700 px-2 py-0.5 text-[10px] font-bold uppercase tracking-wide"
                          >
                            {{ t('accounts.openRenter.statusHasAccount', 'Already open') }}
                          </span>
                        </div>
                        <p class="text-xs text-muted-foreground mt-0.5 truncate">
                          {{ getLeaseDisplayLabel(l) }}
                        </p>
                        <p v-if="l.renter_name" class="text-xs text-muted-foreground mt-0.5">
                          {{ l.renter_name }}
                        </p>
                      </div>
                      <!-- Individual open button (for quick single open) -->
                      <Button
                        v-if="isLeaseEligibleForOpenAccount(l)"
                        type="button"
                        size="sm"
                        variant="outline"
                        class="shrink-0 self-center"
                        :disabled="openingLeaseId === l.id || isBulkOpening"
                        @click.prevent.stop="submitOpenRenterAccountForLease(l.id)"
                      >
                        {{
                          openingLeaseId === l.id
                            ? t('common.labels.loading', 'Loading...')
                            : t('accounts.openRenter.open', 'Open')
                        }}
                      </Button>
                    </label>
                  </div>
                </div>
              </template>
            </div>

            <!-- Footer -->
            <div
              class="p-4 border-t border-border flex flex-wrap items-center justify-between gap-2 shrink-0 bg-muted/20"
            >
              <Button type="button" variant="outline" @click="showOpenRenterSheet = false">
                {{ t('common.buttons.close', 'Close') }}
              </Button>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  class="px-3 py-1.5 text-sm border border-border rounded-md hover:bg-muted/60 disabled:opacity-50"
                  :disabled="openRenterSheetPage <= 1 || loadingOpenRenterSheet"
                  @click="setOpenRenterSheetPage(openRenterSheetPage - 1)"
                >
                  {{ t('common.buttons.previous', 'Previous') }}
                </button>
                <span class="text-xs text-muted-foreground tabular-nums">
                  {{ openRenterSheetPage }} / {{ openRenterTotalPages }}
                </span>
                <button
                  type="button"
                  class="px-3 py-1.5 text-sm border border-border rounded-md hover:bg-muted/60 disabled:opacity-50"
                  :disabled="openRenterSheetPage >= openRenterTotalPages || loadingOpenRenterSheet"
                  @click="setOpenRenterSheetPage(openRenterSheetPage + 1)"
                >
                  {{ t('common.buttons.next', 'Next') }}
                </button>
              </div>
            </div>
          </div>
        </Sheet>
      </Teleport>

      <!--
        Open owner account modal — small dialog instead of a side sheet
        because there's nothing to filter / paginate; the user just picks
        an owner from the list of those without a financial account yet.
      -->
      <Teleport to="body">
        <div
          v-if="showOpenOwnerModal"
          class="fixed inset-0 z-[100] flex items-center justify-center bg-zinc-900/40 backdrop-blur-sm"
          role="dialog"
          aria-modal="true"
          @click.self="showOpenOwnerModal = false"
        >
          <div class="bg-card border border-border rounded-2xl shadow-xl max-w-md w-full mx-4 p-6">
            <div class="flex items-start justify-between mb-4">
              <div>
                <h2 class="text-base font-bold text-foreground mb-1">
                  {{ t('accounts.openOwner.title', 'Open an owner financial account') }}
                </h2>
                <p class="text-sm text-muted-foreground">
                  {{
                    t(
                      'accounts.openOwner.subtitle',
                      'A financial account is required before any expense or commission can post against an owner.',
                    )
                  }}
                </p>
              </div>
              <button
                type="button"
                class="text-muted-foreground hover:text-foreground"
                :aria-label="t('common.close', 'Close')"
                @click="showOpenOwnerModal = false"
              >
                <X class="w-4 h-4" />
              </button>
            </div>

            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium text-foreground mb-1.5">
                  {{ t('accounts.openOwner.owner', 'Owner') }}
                  <span class="text-destructive">*</span>
                </label>
                <SearchableSelect
                  v-model="newOwnerAccount.owner_id"
                  :options="ownerPickerOptions"
                  :placeholder="t('accounts.openOwner.selectOwner', 'Select an owner...')"
                  :search-placeholder="t('accounts.openOwner.searchOwner', 'Search owners...')"
                  :loading="isLoadingOwnerPicker"
                />
                <p
                  v-if="!isLoadingOwnerPicker && ownerPickerOptions.length === 0"
                  class="text-xs text-amber-700 mt-1"
                >
                  {{
                    t(
                      'accounts.openOwner.allHaveAccounts',
                      'All owners already have a financial account.',
                    )
                  }}
                </p>
              </div>

              <div class="grid grid-cols-2 gap-3">
                <div>
                  <label class="block text-sm font-medium text-foreground mb-1.5">
                    {{ t('accounts.openOwner.currency', 'Currency') }}
                  </label>
                  <select
                    v-model="newOwnerAccount.currency"
                    class="w-full px-3 py-2 border border-border rounded-md text-sm bg-background"
                  >
                    <option value="XOF">XOF</option>
                    <option value="XAF">XAF</option>
                    <option value="EUR">EUR</option>
                    <option value="USD">USD</option>
                  </select>
                </div>
                <div>
                  <label class="block text-sm font-medium text-foreground mb-1.5">
                    {{ t('accounts.openOwner.commission', 'Commission %') }}
                  </label>
                  <input
                    v-model="newOwnerAccount.commission_rate"
                    type="number"
                    min="0"
                    step="0.01"
                    class="w-full px-3 py-2 border border-border rounded-md text-sm bg-background"
                    :placeholder="t('accounts.openOwner.commissionPlaceholder', 'Optional')"
                  />
                </div>
              </div>
            </div>

            <div class="mt-6 flex justify-end gap-2">
              <Button variant="outline" size="sm" @click="showOpenOwnerModal = false">
                {{ t('common.cancel', 'Cancel') }}
              </Button>
              <Button
                size="sm"
                :disabled="!newOwnerAccount.owner_id || isOpeningOwnerAccount"
                @click="submitOpenOwnerAccount"
              >
                {{
                  isOpeningOwnerAccount
                    ? t('common.labels.loading', 'Loading…')
                    : t('accounts.openOwner.submit', 'Open account')
                }}
              </Button>
            </div>
          </div>
        </div>
      </Teleport>
    </div>
  </div>
</template>
