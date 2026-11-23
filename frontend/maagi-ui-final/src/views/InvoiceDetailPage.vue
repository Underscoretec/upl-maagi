<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Eye,
  Download,
  Send,
  Receipt,
  CheckCircle,
  XCircle,
  Clock,
  AlertCircle,
  User,
  Info,
  Home,
  ExternalLink,
} from 'lucide-vue-next'
import { invoiceApi } from '@/services/invoiceApi'
import { leaseApi } from '@/services/leaseApi'
import { documentApi } from '@/services/documentApi'
import TemplatePreview from '@/components/templates/TemplatePreview.vue'
import DateTimeDisplay from '@/components/ui/DateTimeDisplay.vue'
import Icon from '@/components/ui/Icon.vue'
import type { RentalInvoice } from '@/types/invoice'
import { isRenter } from '@/utils/userRole'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import Alert from '@/components/ui/alert/Alert.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const userIsRenter = computed(() => isRenter())

const invoice = ref<RentalInvoice | null>(null)
const documentHtml = ref('')
const isLoading = ref(true)
const error = ref<string | null>(null)

const statusIcons = {
  draft: Clock,
  sent: Send,
  viewed: Eye,
  unpaid: Clock,
  paid: CheckCircle,
  overdue: AlertCircle,
  cancelled: XCircle,
}

const statusColors = {
  draft: 'bg-zinc-100 text-zinc-800',
  sent: 'bg-primary-100 text-primary-700',
  viewed: 'bg-yellow-100 text-yellow-800',
  unpaid: 'bg-amber-100 text-amber-800',
  paid: 'bg-green-100 text-green-800',
  overdue: 'bg-red-100 text-red-800',
  cancelled: 'bg-zinc-100 text-zinc-600',
}

const getStatusIcon = (status: string) => statusIcons[status as keyof typeof statusIcons] || Clock
const getStatusColor = (status: string) =>
  statusColors[status as keyof typeof statusColors] || 'bg-zinc-100 text-zinc-800'

/** Ledger card top border by status: teal paid, rose overdue, etc. */
const ledgerBorderClass = (status: string) => {
  const map: Record<string, string> = {
    paid: 'border-t-4 border-t-primary-500',
    overdue: 'border-t-4 border-t-rose-500',
    cancelled: 'border-t-4 border-t-slate-400',
    draft: 'border-t-4 border-t-slate-300',
    sent: 'border-t-4 border-t-primary-500',
    viewed: 'border-t-4 border-t-amber-500',
    unpaid: 'border-t-4 border-t-amber-500',
  }
  return map[status] ?? 'border-t-4 border-t-slate-300'
}

const breadcrumbItems = computed(() => [
  { label: t('documents.title', 'Documents'), path: '/documents' },
  { label: t('documents.types.invoice', 'Invoices'), path: '/invoices' },
  { label: invoice.value?.invoice_number ?? t('invoices.details.title', 'Invoice'), path: '' },
])

const formatCurrency = (amount: number | unknown, currency?: string | unknown) => {
  const num = typeof amount === 'number' ? amount : 0
  const cur = typeof currency === 'string' && currency.trim() ? currency : ''
  const formatted = num.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  if (!cur) return formatted
  return `${cur} ${formatted}`
}

const formatPaymentMethod = (method: string) => {
  const methodMap: Record<string, string> = {
    cash: t('invoices.payment.methods.cash'),
    bank_transfer: t('invoices.payment.methods.bank_transfer'),
    mobile_money: t('invoices.payment.methods.mobile_money'),
    check: t('invoices.payment.methods.check'),
    card: t('invoices.payment.methods.card'),
    other: t('invoices.payment.methods.other'),
  }
  return methodMap[method] || method
}

const getLineTypeLabel = (lineType: string) => {
  const map: Record<string, string> = {
    rent: t('invoices.lineTypes.rent', 'Rent'),
    deposit: t('invoices.lineTypes.deposit', 'Deposit'),
    security: t('invoices.lineTypes.security', 'Security'),
    utilities: t('invoices.lineTypes.utilities', 'Utilities'),
    maintenance: t('invoices.lineTypes.maintenance', 'Maintenance'),
    penalty: t('invoices.lineTypes.penalty', 'Late fee'),
    other: t('invoices.lineTypes.other', 'Other'),
  }
  return map[lineType] || lineType
}

const handleDownloadPdf = async () => {
  if (!invoice.value) return
  try {
    const url = await documentApi.getDocumentPresignedURL(invoice.value.id)
    if (url) {
      window.open(url, '_blank')
    }
  } catch (err) {
    console.error('Failed to get document URL:', err)
  }
}

const loadInvoice = async () => {
  isLoading.value = true
  error.value = null

  try {
    const invoiceId = route.params.id as string
    if (!invoiceId) {
      error.value = t('invoices.details.errors.invoiceIdRequired')
      return
    }

    const invoiceData = await invoiceApi.getInvoiceById(invoiceId)

    // Ensure we have valid invoice data
    if (!invoiceData || typeof invoiceData !== 'object') {
      error.value = t('invoices.details.errors.invalidInvoiceData')
      console.error('Invalid invoice data:', invoiceData)
      return
    }

    // Log for debugging

    const inv = invoiceData as RentalInvoice

    // Enrich with lease/property data if property info is missing
    if ((!inv.property_title || inv.property_title === 'N/A') && inv.lease_id) {
      try {
        const lease = await leaseApi.getLeaseById(inv.lease_id)
        if (lease) {
          inv.property_title = lease.property?.title || lease.property_name || inv.property_title
          inv.property_code = lease.property_code || inv.property_code
          if (!inv.property_id) inv.property_id = lease.property_id
          // Enrich renter/owner names if they're empty or objects
          if (!inv.renter_name && lease.renter_name) inv.renter_name = lease.renter_name
          if (!inv.owner_name && (lease as unknown as Record<string, unknown>).owner_name) inv.owner_name = String((lease as unknown as Record<string, unknown>).owner_name)
        }
      } catch (leaseErr) {
        console.warn('Could not enrich invoice with lease data:', leaseErr)
      }
    }

    // Safety: ensure all displayed fields are strings, not objects
    if (inv.renter_name && typeof inv.renter_name === 'object') inv.renter_name = JSON.stringify(inv.renter_name)
    if (inv.owner_name && typeof inv.owner_name === 'object') inv.owner_name = JSON.stringify(inv.owner_name)

    invoice.value = inv

    // Fetch raw document to get html_content for template preview
    try {
      const doc = await documentApi.getDocument(invoiceId)
      if (doc?.html_content) {
        documentHtml.value = doc.html_content
      }
    } catch (docErr) {
      console.warn('Could not fetch document HTML preview:', docErr)
    }
  } catch (err: unknown | Error) {
    console.error('Failed to load invoice:', err)
    error.value = err instanceof Error ? err.message : t('invoices.details.errors.failedToLoad')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadInvoice()
})
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
      <PageHeader
        :title="invoice?.invoice_number ?? t('invoices.details.title', 'Invoice')"
        :breadcrumbs="breadcrumbItems"
      />

      <Alert v-if="error && !isLoading" variant="destructive">
        <AlertCircle class="w-4 h-4" />
        <div class="ml-2">{{ error }}</div>
      </Alert>

      <div v-if="invoice && !isLoading" class="space-y-4">
        <!-- Sticky action bar + status cluster -->
        <div class="sticky -top-6 z-10 -mx-4 px-4 sm:-mx-6 sm:px-6 lg:-mx-8 lg:px-8 pt-6 pb-3 bg-white/95 backdrop-blur border-b border-border flex flex-wrap items-center justify-between gap-4">
          <div class="flex items-center gap-3 flex-wrap">
            <span class="text-lg font-semibold text-foreground">{{ invoice.invoice_number }}</span>
            <div class="flex items-center gap-2">
              <Badge class="bg-primary-100 text-primary-700 border-0">{{ t('documents.types.invoice', 'Invoice') }}</Badge>
              <Badge :class="getStatusColor(invoice.status)">
                <component :is="getStatusIcon(invoice.status)" class="w-3 h-3 mr-1" />
                {{ t(`invoices.status.${invoice.status}`) }}
              </Badge>
            </div>
          </div>
          <div class="flex items-center gap-2 flex-wrap">
            <button
              type="button"
              class="inline-flex items-center gap-2 px-3 py-1.5 text-sm font-medium rounded-md border border-input bg-background hover:bg-accent hover:text-accent-foreground transition-colors"
              @click="handleDownloadPdf"
            >
              <Download class="w-4 h-4" />
              {{ t('invoices.details.actions.downloadPdf', 'Download PDF') }}
            </button>
            <template v-if="!userIsRenter">
              <button
                v-if="invoice.status === 'draft' || invoice.status === 'generated' || invoice.status === 'unpaid'"
                type="button"
                class="inline-flex items-center gap-2 px-3 py-1.5 text-sm font-medium rounded-md bg-primary hover:bg-primary-700 text-white transition-colors"
              >
                <Send class="w-4 h-4" />
                {{ t('invoices.details.actions.send', 'Send') }}
              </button>
            </template>
            <template v-else>
              <button
                v-if="invoice.amount_due > 0 && invoice.status !== 'paid' && invoice.status !== 'cancelled'"
                type="button"
                class="inline-flex items-center gap-2 px-3 py-1.5 text-sm font-medium rounded-md bg-primary hover:bg-primary-700 text-white transition-colors"
                @click="router.push({ path: `/payment/${invoice.id}`, query: { propertyId: invoice.property_id } })"
              >
                <Receipt class="w-4 h-4" />
                {{ t('invoices.details.actions.pay', 'Pay') }}
              </button>
            </template>
          </div>
        </div>

        <!-- Document Passport: main (left) + sidebar (right) -->
        <div class="flex flex-col lg:flex-row gap-6">
          <main class="flex-1 min-w-0 order-2 lg:order-1 space-y-4">
            <!-- Rendered document template preview -->
            <TemplatePreview
              v-if="documentHtml"
              :template-html="documentHtml"
              :is-rendered="true"
              :show-refresh="false"
              class="min-h-[500px]"
            />

            <!-- Fallback: structured view when no HTML content available -->
            <template v-else>
              <!-- Line Items -->
              <Card>
                <CardHeader>
                  <CardTitle>{{ t('invoices.details.lineItems') }}</CardTitle>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>{{ t('invoices.details.lineItemsColumns.description') }}</TableHead>
                        <TableHead class="text-center">{{ t('invoices.details.lineItemsColumns.quantity') }}</TableHead>
                        <TableHead class="text-right">{{ t('invoices.details.lineItemsColumns.unitPrice') }}</TableHead>
                        <TableHead class="text-right">{{ t('invoices.details.lineItemsColumns.total') }}</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      <TableRow v-for="(item, index) in (invoice.line_items || [])" :key="index">
                        <TableCell class="font-medium">
                          <span v-if="item.line_type" class="text-xs uppercase tracking-wider text-muted-foreground mr-2">{{ getLineTypeLabel(item.line_type) }}</span>
                          {{ item.description }}
                        </TableCell>
                        <TableCell class="text-center tabular-nums">{{ item.quantity }}</TableCell>
                        <TableCell class="text-right tabular-nums">{{ formatCurrency(item.unit_price, invoice.currency) }}</TableCell>
                        <TableCell class="text-right font-medium tabular-nums">{{ formatCurrency(item.total, invoice.currency) }}</TableCell>
                      </TableRow>
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>

              <!-- Ledger card -->
              <Card :class="['overflow-hidden', ledgerBorderClass(invoice.status)]">
                <CardContent class="pt-6 space-y-3">
                  <div class="flex justify-between text-sm">
                    <span class="text-muted-foreground">{{ t('invoices.details.subtotal') }}</span>
                    <span class="font-medium tabular-nums">{{ formatCurrency(invoice.subtotal, invoice.currency) }}</span>
                  </div>
                  <div class="flex justify-between text-sm">
                    <span class="text-muted-foreground">{{ t('invoices.details.tax') }}</span>
                    <span class="font-medium tabular-nums">{{ formatCurrency(invoice.tax_amount, invoice.currency) }}</span>
                  </div>
                  <div class="flex justify-between items-baseline pt-2 border-t border-border">
                    <span class="text-muted-foreground font-medium">{{ t('invoices.details.total') }}</span>
                    <span class="text-2xl font-semibold tabular-nums text-foreground">{{ formatCurrency(invoice.total_amount, invoice.currency) }}</span>
                  </div>
                  <div class="flex justify-between text-sm pt-1">
                    <span class="text-muted-foreground">{{ t('invoices.details.amountPaid') }}</span>
                    <span class="font-medium tabular-nums text-green-600">{{ formatCurrency(invoice.amount_paid, invoice.currency) }}</span>
                  </div>
                  <div class="flex justify-between text-sm">
                    <span class="text-muted-foreground">{{ t('invoices.details.amountDue') }}</span>
                    <span
                      class="font-medium tabular-nums"
                      :class="invoice.amount_due > 0 ? 'text-rose-600' : 'text-green-600'"
                    >
                      {{ formatCurrency(invoice.amount_due, invoice.currency) }}
                    </span>
                  </div>
                </CardContent>
              </Card>

              <Card v-if="invoice.notes">
                <CardHeader>
                  <CardTitle>{{ t('invoices.details.notes') }}</CardTitle>
                </CardHeader>
                <CardContent>
                  <p class="text-sm text-muted-foreground whitespace-pre-wrap">{{ invoice.notes }}</p>
                </CardContent>
              </Card>
            </template>
          </main>

          <!-- Sidebar: metadata + related -->
          <aside class="w-full lg:w-80 xl:w-96 shrink-0 order-1 lg:order-2 space-y-4 lg:border-l lg:pl-6 lg:bg-slate-50 lg:py-4 lg:rounded-r-lg lg:border-slate-200">
            <div v-if="!userIsRenter && (invoice.property_title || invoice.property_code)" class="space-y-3">
              <h3 class="text-sm font-semibold text-foreground flex items-center gap-2">
                <Icon icon="mdi:home-outline" :size="18" />
                {{ t('invoices.details.propertyInfo') }}
              </h3>
              <dl class="space-y-2 text-sm">
                <div v-if="invoice.property_title">
                  <dt class="text-muted-foreground">{{ t('invoices.details.propertyTitle') }}</dt>
                  <dd class="font-medium">{{ invoice.property_title }}</dd>
                </div>
                <div v-if="invoice.property_code">
                  <dt class="text-muted-foreground">{{ t('invoices.details.propertyCode') }}</dt>
                  <dd class="font-medium">{{ invoice.property_code }}</dd>
                </div>
              </dl>
              <Button v-if="invoice.property_id" variant="default" size="sm" class="gap-1.5 mt-2 w-full sm:w-auto" @click="router.push(`/properties/${invoice.property_id}`)">
                <ExternalLink class="h-3.5 w-3.5" />
                {{ t('documents.detail.openProperty', 'Open Property') }}
              </Button>
            </div>

            <div v-if="!userIsRenter" class="space-y-3 pt-3 border-t border-slate-200">
              <h3 class="text-sm font-semibold text-foreground flex items-center gap-2">
                <User class="h-4 w-4 text-muted-foreground" />
                {{ t('invoices.details.billingInfo') }}
              </h3>
              <dl class="space-y-2 text-sm">
                <div v-if="invoice.renter_name">
                  <dt class="text-muted-foreground">{{ t('invoices.details.renterLabel') }}</dt>
                  <dd class="font-medium">{{ typeof invoice.renter_name === 'string' ? invoice.renter_name : '' }}</dd>
                  <dd v-if="invoice.renter_email" class="text-xs text-muted-foreground">{{ invoice.renter_email }}</dd>
                </div>
                <div v-if="invoice.owner_name">
                  <dt class="text-muted-foreground">{{ t('invoices.details.ownerLabel') }}</dt>
                  <dd class="font-medium">{{ typeof invoice.owner_name === 'string' ? invoice.owner_name : '' }}</dd>
                  <dd v-if="invoice.owner_email" class="text-xs text-muted-foreground">{{ invoice.owner_email }}</dd>
                </div>
              </dl>
            </div>

            <div class="space-y-3 pt-3 border-t border-slate-200">
              <h3 class="text-sm font-semibold text-foreground">Dates</h3>
              <dl class="space-y-2 text-sm">
                <div>
                  <dt class="text-muted-foreground">{{ t('invoices.details.invoiceDate') }}</dt>
                  <dd class="font-medium"><DateTimeDisplay :value="invoice.invoice_date" /></dd>
                </div>
                <div>
                  <dt class="text-muted-foreground">{{ t('invoices.details.dueDate') }}</dt>
                  <dd class="font-medium"><DateTimeDisplay :value="invoice.due_date" /></dd>
                </div>
                <div v-if="invoice.is_first_payment">
                  <Badge variant="default" class="gap-1">
                    <Info class="w-3 h-3" />
                    {{ t('invoices.details.firstPayment') }}
                  </Badge>
                </div>
              </dl>
            </div>

            <div class="pt-3 border-t border-slate-200">
              <h3 class="text-sm font-semibold text-foreground flex items-center gap-2 mb-3">
                <Receipt class="h-4 w-4 text-muted-foreground" />
                {{ t('invoices.details.paymentHistory') }}
              </h3>
              <div v-if="invoice.payment_history && invoice.payment_history.length > 0" class="space-y-2">
                <div
                  v-for="payment in invoice.payment_history"
                  :key="payment.id"
                  class="flex items-center justify-between p-2 bg-white rounded-lg border border-slate-200 text-sm"
                >
                  <div>
                    <p class="font-medium tabular-nums">{{ formatCurrency(payment.amount, payment.currency) }}</p>
                    <p class="text-xs text-muted-foreground">{{ formatPaymentMethod(payment.payment_method) }}</p>
                    <DateTimeDisplay :value="payment.payment_date" class="text-xs" />
                  </div>
                  <Badge :class="payment.status === 'confirmed' ? 'bg-green-100 text-green-800' : 'bg-yellow-100 text-yellow-800'">
                    {{ t(`invoices.details.paymentStatus.${payment.status}`) }}
                  </Badge>
                </div>
              </div>
              <p v-else class="text-sm text-muted-foreground">{{ t('invoices.details.noPayments') }}</p>
            </div>
          </aside>
        </div>
      </div>
    </div>
  </div>
</template>
