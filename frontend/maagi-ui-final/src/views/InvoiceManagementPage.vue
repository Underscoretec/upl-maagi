<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter } from 'vue-router'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { useRolePermissions } from '@/composables/useRolePermissions'
import {
  FileText,
  Eye,
  Send,
  Receipt,
  CheckCircle,
  XCircle,
  Clock,
  AlertCircle,
  Mail,
  MessageSquare,
} from 'lucide-vue-next'
import DateTimeDisplay from '@/components/ui/DateTimeDisplay.vue'
import SearchInput from '@/components/ui/SearchInput.vue'
import { invoiceApi } from '@/services/invoiceApi'
import { propertyApi } from '@/services/propertyApi'
import { documentApi } from '@/services/documentApi'
import type { RentalInvoice, InvoiceFilters } from '@/types/invoice'
import type { Property } from '@/types'
import { isRenter } from '@/utils/userRole'
import PageHeader from '@/components/ui/PageHeader.vue'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import PermissionAwareField from '@/components/ui/PermissionAwareField.vue'

const { t } = useTranslation()
const router = useRouter()
const toast = useToast()
const authStore = useAuthStore()
const { can, record403Permission, isDenied } = useRolePermissions()

const invoices = ref<RentalInvoice[]>([])
const properties = ref<Property[]>([])
const totalInvoices = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const isLoading = ref(true)

const filters = ref<InvoiceFilters>({
  status: undefined,
  property_id: undefined,
  renter_id: undefined,
  country_code: undefined,
})

const selectedStatus = ref('all')
const selectedPropertyId = ref<string | 'all'>('all')

const searchQuery = ref('')
const isSendingReceipt = ref<string | null>(null)
const isSendingDocument = ref<string | null>(null)
const userIsRenter = computed(() => isRenter())

const statusOptions = computed(() => [
  { value: 'all', label: t('invoices.status.all') },
  { value: 'draft', label: t('invoices.status.draft') },
  { value: 'generated', label: t('invoices.status.generated', 'Generated') },
  { value: 'sent', label: t('invoices.status.sent') },
  { value: 'viewed', label: t('invoices.status.viewed') },
  { value: 'unpaid', label: t('invoices.status.unpaid') },
  { value: 'paid', label: t('invoices.status.paid') },
  { value: 'overdue', label: t('invoices.status.overdue') },
  { value: 'cancelled', label: t('invoices.status.cancelled') },
])

const statusIcons = {
  draft: Clock,
  generated: CheckCircle,
  sent: Send,
  viewed: Eye,
  unpaid: Clock,
  paid: CheckCircle,
  overdue: AlertCircle,
  cancelled: XCircle,
}

const statusColors = {
  draft: 'bg-muted text-muted-foreground',
  generated: 'bg-primary-50 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
  sent: 'bg-primary/10 text-primary',
  viewed: 'bg-warning/10 text-warning',
  unpaid: 'bg-amber-50 text-amber-700 dark:bg-amber-950 dark:text-amber-300',
  paid: 'bg-success/10 text-success',
  overdue: 'bg-destructive/10 text-destructive',
  cancelled: 'bg-muted text-muted-foreground',
}

const getStatusIcon = (status: string) => statusIcons[status as keyof typeof statusIcons] || Clock
const getStatusColor = (status: string) =>
  statusColors[status as keyof typeof statusColors] || 'bg-muted text-muted-foreground'

const loadInvoices = async () => {
  isLoading.value = true
  try {
    const response = await invoiceApi.getInvoices({
      ...filters.value,
      page: currentPage.value,
      page_size: pageSize.value,
    })

    invoices.value = response.data.invoices
    totalInvoices.value = response.data.total
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('financial:read')
    else console.error('Failed to load invoices:', error)
  } finally {
    isLoading.value = false
  }
}

const loadProperties = async () => {
  try {
    const response = await propertyApi.getProperties({ page_size: 100 })
    properties.value = response.data.properties || []
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('properties:read')
    else console.error('Failed to load properties:', error)
    properties.value = []
  }
}

const filteredInvoices = computed(() => {
  if (!searchQuery.value) return invoices.value

  const query = searchQuery.value.toLowerCase()
  return invoices.value.filter(
    (invoice) =>
      invoice.invoice_number.toLowerCase().includes(query) ||
      invoice.renter_name.toLowerCase().includes(query) ||
      invoice.property_code?.toLowerCase().includes(query) ||
      invoice.property_title?.toLowerCase().includes(query),
  )
})

const totalPages = computed(() => Math.ceil(totalInvoices.value / pageSize.value))

const paginatedInvoices = computed(() => {
  return filteredInvoices.value
})

const formatCurrency = (amount: number, currency?: string) => {
  const formatted = amount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  if (!currency) return formatted
  return `${currency} ${formatted}`
}

const handleInvoiceClick = (invoice: RentalInvoice) => {
  // Navigate to unified document detail page
  router.push(`/documents/${invoice.id}`)
}

// Standalone generate-invoice handler removed — the CTA is hidden (see template comment).
// Invoices are generated from lease or renter detail pages, which carry proper context.

const handleSendDocument = async (invoiceId: string) => {
  if (isSendingDocument.value) return
  isSendingDocument.value = invoiceId

  // Prompt for recipient email
  const recipient = prompt(t('invoices.toasts.recipientPrompt', 'Enter recipient email address:'))
  if (!recipient || !recipient.trim()) {
    toast.error(t('invoices.toasts.recipientRequired', 'Recipient email is required'))
    isSendingDocument.value = null
    return
  }

  // Basic email validation
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!emailRegex.test(recipient.trim())) {
    toast.error(t('common.errors.invalidEmail', 'Please enter a valid email address'))
    isSendingDocument.value = null
    return
  }

  try {
    await documentApi.sendDocument(invoiceId, recipient.trim())
    toast.success(t('invoices.toasts.documentSent', 'Document sent successfully'))
    await loadInvoices() // Refresh the list
  } catch (error: any) {
    console.error('Failed to send document:', error)
    const errorMessage = error?.response?.data?.message || error?.response?.data?.details || error?.message || t('documents.errors.sendFailed', 'Failed to send document')
    toast.error(errorMessage)
  } finally {
    isSendingDocument.value = null
  }
}

const handleViewDocument = (invoiceId: string) => {
  router.push(`/documents/${invoiceId}`)
}

const handleSendReceiptEmail = async (invoiceId: string) => {
  isSendingReceipt.value = invoiceId
  try {
    await invoiceApi.sendReceiptEmail(invoiceId)
    toast.success(t('invoices.toasts.receiptEmailSent', 'Receipt sent via email successfully'))
  } catch (error: any) {
    console.error('Failed to send receipt via email:', error)
    toast.error(error.message || t('invoices.toasts.receiptEmailFailed', 'Failed to send receipt via email'))
  } finally {
    isSendingReceipt.value = null
  }
}

const handleSendReceiptSMS = async (invoiceId: string) => {
  isSendingReceipt.value = invoiceId
  try {
    await invoiceApi.sendReceiptSMS(invoiceId)
    toast.success(t('invoices.toasts.receiptSmsSent', 'Receipt sent via SMS successfully'))
  } catch (error: any) {
    console.error('Failed to send receipt via SMS:', error)
    toast.error(error.message || t('invoices.toasts.receiptSmsFailed', 'Failed to send receipt via SMS'))
  } finally {
    isSendingReceipt.value = null
  }
}

const handleSendReceiptWhatsApp = async (invoiceId: string) => {
  isSendingReceipt.value = invoiceId
  try {
    await invoiceApi.sendReceiptWhatsApp(invoiceId)
    toast.success(t('invoices.toasts.receiptWhatsappSent', 'Receipt sent via WhatsApp successfully'))
  } catch (error: any) {
    console.error('Failed to send receipt via WhatsApp:', error)
    toast.error(error.message || t('invoices.toasts.receiptWhatsappFailed', 'Failed to send receipt via WhatsApp'))
  } finally {
    isSendingReceipt.value = null
  }
}

watch(selectedStatus, (status) => {
  filters.value.status =
    status === 'all'
      ? undefined
      : (status as 'draft' | 'sent' | 'viewed' | 'paid' | 'overdue' | 'cancelled')
  loadInvoices()
})

watch(selectedPropertyId, (propertyId) => {
  filters.value.property_id = propertyId === 'all' ? undefined : propertyId
  loadInvoices()
})

onMounted(() => {
  loadInvoices()
  loadProperties()
})
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <!-- LockOverlay removed (issue #477) — trust backend access control -->
    <PageHeader
      :title="t('invoices.title')"
      :description="t('invoices.description')"
      :breadcrumbs="[{ label: t('invoices.title') }]"
    >
      <!--
        Standalone "Generate invoice" CTA intentionally hidden.
        Invoices must be generated from a lease (preferred) or from a renter
        detail page — those flows carry the required lease/renter context.
        The standalone /documents/generate/invoice path still exists for
        deep-linking but is no longer advertised from this page.
      -->
    </PageHeader>

    <!-- Stats Cards -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
      <div class="bg-card rounded-lg shadow-sm border">
        <div class="p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-muted-foreground mb-1">{{ t('invoices.stats.totalInvoices') }}</p>
              <div v-if="isLoading" class="h-8 w-16 bg-muted rounded animate-pulse"></div>
              <p v-else class="text-2xl font-bold text-foreground">{{ totalInvoices }}</p>
            </div>
            <FileText class="w-10 h-10 text-primary" />
          </div>
        </div>
      </div>

      <div class="bg-card rounded-lg shadow-sm border">
        <div class="p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-muted-foreground mb-1">{{ t('invoices.stats.paid') }}</p>
              <div v-if="isLoading" class="h-8 w-16 bg-muted rounded animate-pulse"></div>
              <p v-else class="text-2xl font-bold text-success">
                {{ invoices.filter((i) => i.status === 'paid').length }}
              </p>
            </div>
            <CheckCircle class="w-10 h-10 text-success" />
          </div>
        </div>
      </div>

      <div class="bg-card rounded-lg shadow-sm border">
        <div class="p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-muted-foreground mb-1">{{ t('invoices.stats.outstanding') }}</p>
              <div v-if="isLoading" class="h-8 w-16 bg-muted rounded animate-pulse"></div>
              <p v-else class="text-2xl font-bold text-warning">
                {{
                  invoices.filter((i) => ['sent', 'viewed', 'unpaid', 'overdue'].includes(i.status)).length
                }}
              </p>
            </div>
            <AlertCircle class="w-10 h-10 text-warning" />
          </div>
        </div>
      </div>

      <div class="bg-card rounded-lg shadow-sm border">
        <div class="p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-muted-foreground mb-1">{{ t('invoices.stats.totalAmount') }}</p>
              <div v-if="isLoading" class="h-8 w-24 bg-muted rounded animate-pulse"></div>
              <p v-else class="text-xl font-bold text-foreground">
                {{
                  formatCurrency(
                    invoices.reduce((sum, i) => sum + i.total_amount, 0),
                    invoices[0]?.currency,
                  )
                }}
              </p>
            </div>
            <Receipt class="w-10 h-10 text-accent" />
          </div>
        </div>
      </div>
    </div>

    <!-- Filters -->
    <div class="bg-card rounded-lg shadow-sm border mb-6">
      <div class="p-4">
        <div class="flex flex-col md:flex-row gap-4">
          <!-- Search -->
          <div class="flex-1">
            <SearchInput
              v-model="searchQuery"
              :placeholder="t('invoices.list.searchPlaceholder')"
              @search="() => {}"
              @clear="() => {}"
            />
          </div>

          <!-- Status Filter -->
          <div class="w-full md:w-[200px]">
            <select
              v-model="selectedStatus"
              class="w-full px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-background text-foreground"
            >
              <option v-for="option in statusOptions" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
          </div>

          <!-- Property Filter (locked state when no access to property list) -->
          <div class="w-full md:w-[200px]">
            
              <select
                v-model="selectedPropertyId"
                class="w-full px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-background text-foreground"
              >
                <option value="all">{{ t('invoices.list.filters.allProperties') }}</option>
                <option v-for="property in properties" :key="property.id" :value="property.id">
                  {{ property.title }}
                </option>
              </select>
          </div>
        </div>
      </div>
    </div>

    <!-- Invoices Table -->
    <div class="bg-card rounded-xl border border-slate-200 dark:border-slate-700 shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-slate-50 dark:bg-slate-800/50 border-b border-slate-200 dark:border-slate-700">
            <tr>
              <th
                class="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider"
              >
                {{ t('invoices.list.columns.invoiceNumber') }}
              </th>
              <th
                class="hidden md:table-cell px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider"
              >
                {{ t('invoices.list.columns.property') }}
              </th>
              <th
                v-if="!userIsRenter"
                class="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider"
              >
                {{ t('invoices.list.columns.renter') }}
              </th>
              <th
                class="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider"
              >
                {{ t('invoices.list.columns.amount') }}
              </th>
              <th
                class="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider"
              >
                {{ t('invoices.list.columns.status') }}
              </th>
              <th
                class="hidden sm:table-cell px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider"
              >
                {{ t('invoices.list.columns.dueDate') }}
              </th>
              <th
                class="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider"
              >
                {{ t('invoices.list.columns.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-200 dark:divide-slate-700">
            <template v-if="isLoading">
              <tr v-for="i in 5" :key="i">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-20 bg-muted rounded animate-pulse"></div>
                </td>
                <td class="hidden md:table-cell px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-32 bg-muted rounded animate-pulse"></div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-24 bg-muted rounded animate-pulse"></div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-16 bg-muted rounded animate-pulse"></div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-16 bg-muted rounded animate-pulse"></div>
                </td>
                <td class="hidden sm:table-cell px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-20 bg-muted rounded animate-pulse"></div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="h-4 w-24 bg-muted rounded animate-pulse"></div>
                </td>
              </tr>
            </template>

            <template v-else-if="paginatedInvoices.length === 0">
              <tr>
                <td :colspan="userIsRenter ? 6 : 7" class="px-6 py-12 text-center">
                  <FileText class="w-12 h-12 text-muted-foreground mx-auto mb-4" />
                  <p class="text-muted-foreground">{{ t('invoices.list.noInvoices') }}</p>
                </td>
              </tr>
            </template>

            <tr
              v-for="invoice in paginatedInvoices"
              :key="invoice.id"
              class="cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-800/30 transition-colors"
              @click="handleInvoiceClick(invoice)"
            >
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-foreground">
                {{ invoice.invoice_number }}
              </td>
              <td class="hidden md:table-cell px-6 py-4 text-sm text-foreground min-w-0 max-w-[200px]">
                <div class="min-w-0 space-y-0.5">
                  <p class="font-medium truncate block" :title="invoice.property_title || 'N/A'">{{ invoice.property_title || 'N/A' }}</p>
                  <p class="text-sm text-muted-foreground truncate block" :title="invoice.property_code">{{ invoice.property_code }}</p>
                </div>
              </td>
              <td v-if="!userIsRenter" class="px-6 py-4 text-sm text-foreground min-w-0 max-w-[180px]">
                <span class="truncate block" :title="invoice.renter_name">{{ invoice.renter_name }}</span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-foreground">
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
              <td class="hidden sm:table-cell px-6 py-4 whitespace-nowrap">
                <DateTimeDisplay :value="invoice.due_date" />
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-muted-foreground">
                <div class="flex items-center gap-2">
                  <button
                    class="p-1 text-muted-foreground hover:text-foreground transition-colors"
                    @click.stop="handleViewDocument(invoice.id)"
                    :title="t('invoices.list.actions.view', 'View Document')"
                  >
                    <Eye class="w-4 h-4" />
                  </button>
                  <button
                    v-if="invoice.status === 'draft'"
                    class="p-1 text-muted-foreground hover:text-foreground transition-colors"
                    @click.stop="handleSendDocument(invoice.id)"
                    :disabled="isSendingDocument === invoice.id"
                    :class="[
                      isSendingDocument === invoice.id && 'opacity-50 cursor-not-allowed',
                    ]"
                    :title="t('invoices.list.actions.send', 'Send Document')"
                  >
                    <Send class="w-4 h-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div
        v-if="!isLoading && totalPages > 1"
        class="px-6 py-4 border-t border-border flex items-center justify-between"
      >
        <div class="hidden sm:block text-sm text-muted-foreground">
          {{ t('invoices.list.pagination.showing', {
            from: (currentPage - 1) * pageSize + 1,
            to: Math.min(currentPage * pageSize, totalInvoices),
            total: totalInvoices
          }) }}
        </div>
        <div class="sm:hidden text-sm text-muted-foreground">
          {{ currentPage }} / {{ totalPages }}
        </div>
        <div class="flex gap-2">
          <button
            class="px-3 py-1 text-sm border border-input rounded-md hover:bg-accent hover:text-accent-foreground disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            :disabled="currentPage === 1"
            @click="
              () => {
                currentPage--
                loadInvoices()
              }
            "
          >
            {{ t('invoices.list.pagination.previous') }}
          </button>
          <button
            class="px-3 py-1 text-sm border border-input rounded-md hover:bg-accent hover:text-accent-foreground disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            :disabled="currentPage === totalPages"
            @click="
              () => {
                currentPage++
                loadInvoices()
              }
            "
          >
            {{ t('invoices.list.pagination.next') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
