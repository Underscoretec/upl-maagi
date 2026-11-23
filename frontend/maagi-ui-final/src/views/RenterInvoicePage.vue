<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter, useRoute } from 'vue-router'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { eventBus } from '@/utils/event-bus'
import {
  FileText,
  Eye,
  CheckCircle,
  XCircle,
  Clock,
  AlertCircle,
  Receipt,
} from 'lucide-vue-next'
import SearchInput from '@/components/ui/SearchInput.vue'
import Button from '@/components/ui/Button.vue'
import { Pagination } from '@/components/ui/pagination'
import { leaseApi, type Lease } from '@/services/leaseApi'
import { renterApi } from '@/services/renterApi'
import type { RentalInvoice, InvoiceFilters } from '@/types/invoice'
import type { Renter } from '@/types/renter'

const { t } = useTranslation()
const router = useRouter()
const route = useRoute()
const toast = useToast()
const authStore = useAuthStore()

const invoices = ref<RentalInvoice[]>([])
const renter = ref<Renter | null>(null)
const renterLeases = ref<Lease[]>([])
const totalInvoices = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const isLoading = ref(true)

const filters = ref<InvoiceFilters>({
  status: undefined,
  renter_id: undefined,
})

const selectedStatus = ref('all')
const searchQuery = ref('')

// Match agency renter detail behavior: these are the statuses we can reliably filter at the documents level.
const statusOptions = computed(() => [
  { value: 'all', label: t('invoices.status.all') },
  { value: 'sent', label: t('invoices.status.sent') },
  { value: 'viewed', label: t('invoices.status.viewed') },
  { value: 'paid', label: t('invoices.status.paid') },
  { value: 'overdue', label: t('invoices.status.overdue') },
])

const statusIcons = {
  draft: Clock,
  sent: Clock,
  viewed: Eye,
  unpaid: Clock,
  paid: CheckCircle,
  overdue: AlertCircle,
  cancelled: XCircle,
}

const statusColors = {
  draft: 'bg-muted text-zinc-500',
  sent: 'bg-primary/10 text-primary',
  viewed: 'bg-warning/10 text-warning',
  unpaid: 'bg-amber-50 text-amber-700 dark:bg-amber-950 dark:text-amber-300',
  paid: 'bg-success/10 text-success',
  overdue: 'bg-destructive/10 text-destructive',
  cancelled: 'bg-muted text-zinc-500',
}

const getStatusIcon = (status: string) => statusIcons[status as keyof typeof statusIcons] || Clock
const getStatusColor = (status: string) =>
  statusColors[status as keyof typeof statusColors] || 'bg-muted text-zinc-500'

// Resolve signed-in renter profile, then fetch leases scoped to that renter.
const loadRenter = async () => {
  try {
    if (!authStore.user?.id) return
    // Step 1: Resolve renter profile. Prefer /me which works for any
    // authenticated renter without agency-side permissions.
    let signedInRenter: { id: string } | null = null
    try {
      signedInRenter = await renterApi.getMyRenterProfile()
    } catch (meError: any) {
      try {
        signedInRenter = await renterApi.getRenterByUserId(authStore.user.id)
      } catch (error: any) {
        if (error?.response?.status !== 403 && meError?.response?.status !== 403) {
          console.warn('Failed to resolve renter profile:', error)
        }
      }
    }

    // Step 2: Fetch leases via the renter portal endpoint (caller-scoped on
    // the backend; backend's SQL filter covers primary renter + active party
    // membership, so no client-side filter needed). Falls back to email
    // matching only when the /me endpoint isn't reachable.
    try {
      if (signedInRenter) {
        const meLeases = await renterApi.getMyLeases({ status: 'active', page: 1, limit: 100 })
        renterLeases.value = (meLeases.leases || []) as unknown as Lease[]
      } else {
        const leaseRes = await leaseApi.listLeases({ page: 1, page_size: 100 })
        const authEmail = (authStore.user?.email || '').trim().toLowerCase()
        renterLeases.value = (leaseRes.leases || []).filter((lease) => {
          const leaseEmail = (lease.renter_email || '').trim().toLowerCase()
          return !!authEmail && leaseEmail === authEmail
        })
      }
    } catch (error: any) {
      if (error?.response?.status === 403 || error?.response?.status === 404) {
        renterLeases.value = []
      } else {
        throw error
      }
    }

    const firstLease = renterLeases.value[0]
    if (firstLease?.renter_id) {
      filters.value.renter_id = firstLease.renter_id
      const nameParts = (firstLease.renter_name || '').trim().split(/\s+/)
      renter.value = {
        id: firstLease.renter_id,
        user_id: authStore.user?.id,
        first_name: nameParts[0] || '',
        last_name: nameParts.slice(1).join(' ') || '',
        email: firstLease.renter_email || authStore.user?.email || '',
        phone: firstLease.renter_phone || '',
        status: 'active',
        verification_status: 'pending',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        created_by: authStore.user?.id || '',
        updated_by: authStore.user?.id || '',
        tenant_id: authStore.user?.tenantId || '',
        metadata: {},
      } as Renter
    }
  } catch (error) {
    console.error('Failed to resolve renter from leases:', error)
  }
}

const loadInvoices = async () => {
  isLoading.value = true
  try {
    // Ensure we have renter-scoped leases (used to populate property/lease
    // metadata on each invoice row, since the /me/documents response only
    // carries lease_id + lease_number, not full property/renter info).
    if (!renterLeases.value.length) {
      await loadRenter()
    }

    const routeLeaseId =
      typeof route.query.leaseId === 'string' && route.query.leaseId
        ? route.query.leaseId
        : undefined
    const leaseIdFromRoute =
      routeLeaseId ||
      (typeof filters.value.lease_id === 'string' && filters.value.lease_id
        ? filters.value.lease_id
        : undefined)

    // Caller-scoped renter portal endpoint — backend filters documents by the
    // JWT-derived renter via the lease join, so the response never contains
    // other renters' invoices. Replaces the agency /api/v1/documents call
    // that was the source of the cross-renter data leak.
    const res = await renterApi.getMyDocuments({
      type: 'invoice',
      ...(leaseIdFromRoute ? { lease_id: leaseIdFromRoute } : {}),
      page: currentPage.value,
      limit: pageSize.value,
    })

    const leaseById = new Map(renterLeases.value.map((l) => [l.id, l]))
    const status = filters.value.status

    // Map RenterDocumentInfo → RentalInvoice for the existing UI. The /me
    // endpoint already extracts amount/currency server-side, so the legacy
    // HTML-parse path in invoiceApi.mapDocumentToInvoice is not needed.
    const mapped: RentalInvoice[] = (res.documents || []).map((d: Record<string, unknown>) => {
      const leaseId = typeof d.lease_id === 'string' ? d.lease_id : undefined
      const lease = leaseId ? leaseById.get(leaseId) : undefined
      const amount = typeof d.amount === 'number' ? d.amount : 0
      const currency = typeof d.currency === 'string' && d.currency ? d.currency : 'XOF'
      const invStatus = typeof d.status === 'string' ? d.status : 'generated'
      const docDate = typeof d.document_date === 'string' ? d.document_date : ''
      const downloadUrl = typeof d.download_url === 'string' ? d.download_url : undefined
      return {
        id: String(d.document_id ?? ''),
        invoice_number: String(d.title ?? d.lease_number ?? d.document_id ?? ''),
        lease_id: leaseId,
        property_id: lease?.property_id ?? '',
        property_title: lease?.property_name || lease?.property?.title,
        renter_id: lease?.renter_id ?? '',
        renter_name: lease?.renter_name ?? '',
        renter_email: lease?.renter_email,
        owner_id: (lease as typeof lease & { owner_id?: string })?.owner_id ?? '',
        owner_name: (lease as typeof lease & { owner_name?: string })?.owner_name ?? '',
        invoice_date: docDate,
        due_date: docDate,
        status: invStatus as RentalInvoice['status'],
        invoice_type: 'rent',
        is_first_payment: false,
        payment_terms: {} as RentalInvoice['payment_terms'],
        line_items: [],
        subtotal: amount,
        tax_amount: 0,
        total_amount: amount,
        currency,
        amount_paid: invStatus === 'paid' ? amount : 0,
        amount_due: invStatus === 'paid' ? 0 : amount,
        payment_history: [],
        country_code: '',
        generated_by: '',
        generated_at: docDate,
        created_at: docDate,
        updated_at: docDate,
        metadata: downloadUrl ? { download_url: downloadUrl } : {},
      } as RentalInvoice
    })

    const filtered = status ? mapped.filter((inv) => inv.status === status) : mapped
    filtered.sort(
      (a, b) =>
        new Date(b.generated_at || b.invoice_date).getTime() -
        new Date(a.generated_at || a.invoice_date).getTime(),
    )

    invoices.value = filtered
    totalInvoices.value = res.total ?? filtered.length
  } catch (error) {
    const status = (error as { response?: { status?: number } })?.response?.status
    if (status === 401 || status === 403 || status === 404) {
      // Renter not yet linked, or no invoices — render empty.
      invoices.value = []
      totalInvoices.value = 0
    } else {
      console.error('Failed to load invoices:', error)
      toast.error(t('invoices.toasts.loadFailed', 'Failed to load invoices'))
    }
  } finally {
    isLoading.value = false
  }
}

const filteredInvoices = computed(() => {
  if (!searchQuery.value) return invoices.value

  const query = searchQuery.value.toLowerCase()
  return invoices.value.filter(
    (invoice) =>
      invoice.invoice_number.toLowerCase().includes(query) ||
      invoice.property_title?.toLowerCase().includes(query),
  )
})

const totalPages = computed(() => Math.ceil(totalInvoices.value / pageSize.value))

const paginatedInvoices = computed(() => {
  return filteredInvoices.value
})

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

const formatCurrency = (amount: number, currency?: string) => {
  const formatted = amount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  if (!currency) return formatted
  return `${currency} ${formatted}`
}

const handleInvoiceClick = (invoice: RentalInvoice) => {
  handleViewInvoiceDetail(invoice.id)
}

const handleViewDocument = (invoiceId: string) => {
  router.push(`/documents/${invoiceId}`)
}

const handleViewInvoiceDetail = (invoiceId: string) => {
  router.push(`/invoices/${invoiceId}`)
}

const handlePayInvoice = (invoice: RentalInvoice) => {
  router.push({
    path: `/payment/${invoice.id}`,
    query: {
      leaseId: route.query.leaseId as string | undefined,
      propertyId: invoice.property_id,
    },
  })
}

watch(selectedStatus, (status) => {
  filters.value.status =
    status === 'all'
      ? undefined
      : (status as 'sent' | 'viewed' | 'paid' | 'overdue')
  currentPage.value = 1
  loadInvoices()
})

// Watch for search query changes and reset to page 1
watch(searchQuery, () => {
  currentPage.value = 1
  // Note: searchQuery is handled client-side in filteredInvoices computed
})

// Watch for pagination changes
watch([currentPage, pageSize], () => {
  loadInvoices()
})

// Watch for route query params (e.g. from dashboard "Pay rent" link)
watch(
  () => route.query.leaseId,
  (leaseId) => {
    if (leaseId && typeof leaseId === 'string') {
      filters.value.lease_id = leaseId
      loadInvoices()
    }
  }
)

// Listen for invoice refresh events (e.g., after payment)
const handleInvoiceRefresh = () => {
  loadInvoices()
}

onMounted(async () => {
  await loadRenter()
  const leaseIdFromRoute = route.query.leaseId
  if (leaseIdFromRoute && typeof leaseIdFromRoute === 'string') {
    filters.value.lease_id = leaseIdFromRoute
  } else {
    // Default renter invoices view should show all invoices tied to the renter's leases.
    // Only apply lease filter when route explicitly asks for it.
    filters.value.lease_id = undefined
  }
  await loadInvoices()

  // Listen for data refresh events
  eventBus.on('data:refresh:invoices', handleInvoiceRefresh)

  // Listen for payment events
  eventBus.on('payment:received', handleInvoiceRefresh)
})

onUnmounted(() => {
  // Clean up event listeners
  eventBus.off('data:refresh:invoices', handleInvoiceRefresh)
  eventBus.off('payment:received', handleInvoiceRefresh)
})
</script>

<template>
  <div class="bg-zinc-50 text-zinc-900">
    <div class="max-w-[1920px] mx-auto space-y-8">
      <!-- Page header: normal design (renter-specific copy) -->
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 class="text-2xl font-semibold tracking-tight text-zinc-900">{{ t('renters.invoices.pageTitle', 'My Invoices') }}</h1>
          <p class="text-sm text-zinc-500 mt-1">{{ t('renters.invoices.pageDescription', 'View and manage your invoices') }}</p>
        </div>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-2xl border border-zinc-200 bg-white text-sm font-medium text-zinc-700 hover:bg-zinc-50 transition-colors"
          @click="router.push('/renter-dashboard')"
        >
          {{ t('renters.dashboard.title', 'My Dashboard') }}
        </button>
      </div>

      <!-- Stats: executive cards -->
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div class="bg-white rounded-2xl border border-zinc-100 shadow-sm p-5">
          <div class="flex items-end justify-between">
            <div>
              <p class="text-xs text-zinc-500 font-medium mb-1">{{ t('invoices.stats.totalInvoices') }}</p>
              <div v-if="isLoading" class="h-10 w-16 bg-zinc-100 rounded animate-pulse" />
              <h3 v-else class="text-3xl font-semibold tracking-tighter text-zinc-900">{{ totalInvoices }}</h3>
            </div>
            <div class="w-10 h-10 bg-primary-100 rounded-xl flex items-center justify-center text-primary">
              <FileText class="w-6 h-6" />
            </div>
          </div>
        </div>
        <div class="bg-white rounded-2xl border border-zinc-100 shadow-sm p-5">
          <div class="flex items-end justify-between">
            <div>
              <p class="text-xs text-zinc-500 font-medium mb-1">{{ t('invoices.stats.paid') }}</p>
              <div v-if="isLoading" class="h-10 w-16 bg-zinc-100 rounded animate-pulse" />
              <h3 v-else class="text-3xl font-semibold tracking-tighter text-primary">{{ invoices.filter((i) => i.status === 'paid').length }}</h3>
            </div>
            <div class="w-10 h-10 bg-primary-100 rounded-xl flex items-center justify-center text-primary">
              <CheckCircle class="w-6 h-6" />
            </div>
          </div>
        </div>
        <div class="bg-white rounded-2xl border border-zinc-100 shadow-sm p-5">
          <div class="flex items-end justify-between">
            <div>
              <p class="text-xs text-zinc-500 font-medium mb-1">{{ t('invoices.stats.outstanding') }}</p>
              <div v-if="isLoading" class="h-10 w-16 bg-zinc-100 rounded animate-pulse" />
              <h3 v-else class="text-3xl font-semibold tracking-tighter text-amber-600">{{ invoices.filter((i) => ['sent', 'viewed', 'unpaid', 'overdue'].includes(i.status)).length }}</h3>
            </div>
            <div class="w-10 h-10 bg-amber-100 rounded-xl flex items-center justify-center text-amber-600">
              <AlertCircle class="w-6 h-6" />
            </div>
          </div>
        </div>
        <div class="bg-white rounded-2xl border border-zinc-100 shadow-sm p-5">
          <div class="flex items-end justify-between">
            <div>
              <p class="text-xs text-zinc-500 font-medium mb-1">{{ t('invoices.stats.totalAmount') }}</p>
              <div v-if="isLoading" class="h-10 w-24 bg-zinc-100 rounded animate-pulse" />
              <h3 v-else class="text-2xl font-semibold text-zinc-900 tracking-tighter truncate">
                {{ formatCurrency(invoices.reduce((sum, i) => sum + i.total_amount, 0), invoices[0]?.currency) }}
              </h3>
            </div>
            <div class="w-10 h-10 bg-primary-100 rounded-xl flex items-center justify-center text-primary">
              <Receipt class="w-6 h-6" />
            </div>
          </div>
        </div>
      </div>

      <!-- Filters -->
      <div class="bg-white rounded-3xl border border-zinc-100 shadow-sm overflow-hidden">
        <div class="px-6 py-4 border-b border-zinc-100 bg-zinc-50/50">
          <div class="flex flex-col md:flex-row gap-4">
            <div class="flex-1">
              <SearchInput
                v-model="searchQuery"
                :placeholder="t('invoices.list.searchPlaceholder', 'Search invoices...')"
                @search="() => {}"
                @clear="() => {}"
              />
            </div>
            <div class="w-full md:w-[200px]">
              <select
                v-model="selectedStatus"
                class="w-full px-4 py-2.5 border border-zinc-200 rounded-2xl focus:ring-2 focus:ring-primary/20 focus:border-primary bg-zinc-50 text-zinc-900"
              >
                <option v-for="option in statusOptions" :key="option.value" :value="option.value">
                  {{ option.label }}
                </option>
              </select>
            </div>
          </div>
        </div>

      <!-- Invoices Table -->
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead class="bg-zinc-50/80 border-b border-zinc-100">
            <tr>
              <th
                class="px-6 py-3 text-left text-[10px] font-bold text-zinc-500 uppercase tracking-wider"
              >
                {{ t('invoices.list.columns.invoiceNumber') }}
              </th>
              <th class="px-6 py-3 text-left text-[10px] font-bold text-zinc-500 uppercase tracking-wider">{{ t('invoices.list.columns.property') }}</th>
              <th class="px-6 py-3 text-left text-[10px] font-bold text-zinc-500 uppercase tracking-wider">{{ t('invoices.list.columns.amount') }}</th>
              <th class="px-6 py-3 text-left text-[10px] font-bold text-zinc-500 uppercase tracking-wider">{{ t('invoices.list.columns.status') }}</th>
              <th class="px-6 py-3 text-left text-[10px] font-bold text-zinc-500 uppercase tracking-wider">{{ t('invoices.list.columns.dueDate') }}</th>
              <th class="px-6 py-3 text-left text-[10px] font-bold text-zinc-500 uppercase tracking-wider">{{ t('invoices.list.columns.actions') }}</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-zinc-100">
            <template v-if="isLoading">
              <tr v-for="i in 5" :key="i">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-20 bg-zinc-100 rounded animate-pulse"></div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-32 bg-zinc-100 rounded animate-pulse"></div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-16 bg-zinc-100 rounded animate-pulse"></div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-16 bg-zinc-100 rounded animate-pulse"></div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-20 bg-zinc-100 rounded animate-pulse"></div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-24 bg-zinc-100 rounded animate-pulse"></div>
                </td>
              </tr>
            </template>

            <template v-else-if="paginatedInvoices.length === 0">
              <tr>
                <td colspan="6" class="px-6 py-12 text-center">
                  <FileText class="w-12 h-12 text-zinc-300 mx-auto mb-4" />
                  <p class="text-zinc-500">{{ t('invoices.list.noInvoices', 'No invoices found') }}</p>
                </td>
              </tr>
            </template>

            <tr
              v-for="invoice in paginatedInvoices"
              :key="invoice.id"
              class="hover:bg-zinc-50/50 transition-colors cursor-pointer"
              @click="handleInvoiceClick(invoice)"
            >
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-zinc-900">
                {{ invoice.invoice_number }}
              </td>
              <td class="px-6 py-4 text-sm text-zinc-900 min-w-0 max-w-[200px]">
                <div class="min-w-0 space-y-0.5">
                  <p class="font-medium truncate block" :title="invoice.property_title || 'N/A'">{{ invoice.property_title || 'N/A' }}</p>
                  <p class="text-sm text-zinc-500 truncate block" :title="invoice.property_code">{{ invoice.property_code }}</p>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-zinc-900">
                {{ formatCurrency(invoice.total_amount, invoice.currency) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getStatusColor(invoice.status)"
                >
                  <component :is="getStatusIcon(invoice.status)" class="w-3 h-3 mr-1" />
                  {{ t(`invoices.status.${invoice.status}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-zinc-900">
                {{ formatDate(invoice.due_date) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-zinc-500">
                <div class="flex items-center gap-2">
                  <button
                    class="p-1 text-zinc-500 hover:text-zinc-900 transition-colors"
                    @click.stop="handleViewInvoiceDetail(invoice.id)"
                    :title="t('invoices.list.actions.viewDetails', 'View invoice details and line items')"
                  >
                    <Eye class="w-4 h-4" />
                  </button>
                  <Button
                    v-if="invoice.amount_due > 0 && invoice.status !== 'paid' && invoice.status !== 'cancelled'"
                    size="sm"
                    variant="default"
                    class="gap-1"
                    @click.stop="handlePayInvoice(invoice)"
                  >
                    <Receipt class="w-3 h-3" />
                    {{ t('invoices.list.actions.pay', 'Pay') }}
                  </Button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div class="border-t border-zinc-100 px-6 py-4">
        <Pagination
          v-if="!isLoading"
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :total-items="totalInvoices"
        />
      </div>
      </div>
    </div>
  </div>
</template>

