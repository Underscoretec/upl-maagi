<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeft, Ban, CircleAlert, CircleCheck, Eye, Send } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'

import { Alert, AlertDescription } from '@/components/ui/alert'
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api/errors'
import { formatDate, formatMoney, formatNumber } from '@/lib/format'
import { cancelInvoice, getInvoice, invoiceErrorKey, invoiceKeys } from '../api'
import InvoiceMarkPaidDialog from '../components/InvoiceMarkPaidDialog.vue'
import InvoicePreviewDialog from '../components/InvoicePreviewDialog.vue'
import InvoiceSendDialog from '../components/InvoiceSendDialog.vue'
import RentNoticeCard from '../components/RentNoticeCard.vue'
import {
  balanceOf,
  canCancel,
  canMarkPaid,
  canSend,
  clientName,
  externalIdOf,
  invoiceStatusLabel,
  invoiceStatusVariant,
  paidOf,
  paymentMethodLabel,
  showsTax,
} from '../display'

/**
 * One invoice (old app: InvoiceDetailView): who it is for and its dates, the
 * rent notice issued for its period, its lines and totals, the payments applied
 * and what is still due, its notes. With financial:update it can be sent by
 * email, marked paid by hand or cancelled; every result is told by toast.
 */
const props = defineProps<{ id: string }>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()
const OUTCOME = { testId: 'invoice-outcome' }

const canManage = computed(() => auth.can('financial:update'))

const query = useQuery({
  queryKey: computed(() => invoiceKeys.detail(props.id)),
  queryFn: ({ signal }) => getInvoice(props.id, signal),
})
const invoice = computed(() => query.data.value ?? null)

const loadErrorKey = computed(() => {
  const error = query.error.value
  if (!error) return null
  // A mangled id in the link is answered 400: no such invoice either.
  if (isApiError(error) && (error.status === 404 || error.status === 400))
    return 'invoices.detail.notFound'
  return invoiceErrorKey(error, te)
})

const money = (amount: number) =>
  invoice.value ? formatMoney({ amount, currency: invoice.value.currency }, locale.value) : '—'
const date = (iso?: string) => (iso ? formatDate(iso, locale.value) : '')

const paid = computed(() => (invoice.value ? paidOf(invoice.value) : 0))
const balance = computed(() => (invoice.value ? balanceOf(invoice.value) : 0))
const tax = computed(() => (invoice.value ? showsTax(invoice.value) : false))
const externalId = computed(() => (invoice.value ? externalIdOf(invoice.value) : ''))

const facts = computed(() => {
  const i = invoice.value
  if (!i) return []
  return [
    { id: 'client', label: t('invoices.detail.client'), value: clientName(t, i) },
    { id: 'email', label: t('invoices.detail.email'), value: i.client_email ?? '' },
    { id: 'issued', label: t('invoices.detail.issued'), value: date(i.issue_date) },
    { id: 'due', label: t('invoices.detail.due'), value: date(i.due_date) },
    { id: 'sent', label: t('invoices.detail.sent'), value: date(i.sent_date) },
    { id: 'paid', label: t('invoices.detail.paidOn'), value: date(i.paid_date) },
    { id: 'external', label: t('invoices.detail.externalId'), value: externalId.value },
  ].filter((fact) => fact.value)
})

/* ---------------- actions ---------------- */

const showPreview = ref(false)
const showSend = ref(false)
const showMarkPaid = ref(false)
const showCancel = ref(false)

const cancel = useMutation({
  mutationFn: () => cancelInvoice(props.id),
  onSuccess: async () => {
    await queryClient.invalidateQueries({ queryKey: invoiceKeys.all })
    toast.success(
      t('invoices.cancel.done', { number: invoice.value?.invoice_number ?? '' }),
      OUTCOME,
    )
    showCancel.value = false
  },
  onError: (error) => toast.error(t(invoiceErrorKey(error, te, 'invoices.cancel.failed')), OUTCOME),
})
</script>

<template>
  <div class="mx-auto grid w-full max-w-5xl grid-cols-1 gap-5 py-2" data-testid="invoice-detail">
    <div>
      <Button as-child variant="ghost" size="sm" class="-ml-2 text-muted-foreground">
        <RouterLink :to="{ name: 'agency.invoices' }" data-testid="invoice-back">
          <ArrowLeft />
          {{ t('invoices.detail.back') }}
        </RouterLink>
      </Button>
    </div>

    <div v-if="query.isPending.value" class="grid gap-4" data-testid="invoice-loading">
      <Skeleton class="h-8 w-72" />
      <Skeleton class="h-32 w-full rounded-xl" />
      <Skeleton class="h-56 w-full rounded-xl" />
    </div>

    <Alert v-else-if="loadErrorKey" variant="destructive" role="alert" data-testid="invoice-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(loadErrorKey) }}
        <Button
          v-if="loadErrorKey !== 'invoices.detail.notFound'"
          variant="outline"
          size="sm"
          @click="query.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <template v-else-if="invoice">
      <header class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-3">
            <h1 class="text-2xl font-semibold" data-testid="invoice-number">
              {{ invoice.invoice_number }}
            </h1>
            <Badge :variant="invoiceStatusVariant(invoice.status)" data-testid="invoice-status">
              {{ invoiceStatusLabel(t, te, invoice.status) }}
            </Badge>
          </div>
          <p v-if="invoice.title" class="mt-1 text-sm text-muted-foreground">{{ invoice.title }}</p>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <Button
            variant="outline"
            shape="pill"
            data-testid="invoice-preview"
            @click="showPreview = true"
          >
            <Eye />
            {{ t('invoices.actions.preview') }}
          </Button>
          <template v-if="canManage">
            <Button
              v-if="canSend(invoice.status)"
              variant="outline"
              shape="pill"
              data-testid="invoice-send"
              @click="showSend = true"
            >
              <Send />
              {{ t('invoices.actions.send') }}
            </Button>
            <Button
              v-if="canMarkPaid(invoice.status)"
              variant="outline"
              shape="pill"
              data-testid="invoice-mark-paid"
              @click="showMarkPaid = true"
            >
              <CircleCheck />
              {{ t('invoices.actions.markPaid') }}
            </Button>
            <Button
              v-if="canCancel(invoice.status)"
              variant="outline-destructive"
              shape="pill"
              data-testid="invoice-cancel"
              @click="showCancel = true"
            >
              <Ban />
              {{ t('invoices.actions.cancel') }}
            </Button>
          </template>
        </div>
      </header>

      <Card class="py-0" data-testid="invoice-summary">
        <CardContent class="p-5">
          <dl class="grid grid-cols-1 gap-4 sm:grid-cols-2 md:grid-cols-3">
            <div v-for="fact in facts" :key="fact.id" :data-testid="`invoice-fact-${fact.id}`">
              <dt class="text-xs font-medium text-muted-foreground uppercase">{{ fact.label }}</dt>
              <dd class="mt-1 text-sm break-words" :class="fact.id === 'external' && 'font-mono'">
                {{ fact.value }}
              </dd>
            </div>
          </dl>
        </CardContent>
      </Card>

      <RentNoticeCard :invoice-id="invoice.id" :can-manage="canManage" />

      <Card class="gap-0 overflow-hidden py-0" data-testid="invoice-lines">
        <CardHeader class="border-b px-5 py-4">
          <CardTitle class="text-sm">{{ t('invoices.detail.lines') }}</CardTitle>
        </CardHeader>
        <Table>
          <TableHeader>
            <TableRow class="hover:bg-transparent">
              <TableHead class="pl-5">{{ t('invoices.detail.description') }}</TableHead>
              <TableHead class="text-right">{{ t('invoices.detail.quantity') }}</TableHead>
              <TableHead class="text-right">{{ t('invoices.detail.unitPrice') }}</TableHead>
              <TableHead v-if="tax" class="text-right">{{
                t('invoices.detail.taxRate')
              }}</TableHead>
              <TableHead class="pr-5 text-right">{{ t('invoices.detail.lineTotal') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="invoice.items.length === 0">
              <TableCell :colspan="tax ? 5 : 4" class="py-6 text-center text-muted-foreground">
                {{ t('invoices.detail.noLines') }}
              </TableCell>
            </TableRow>
            <TableRow
              v-for="(item, i) in invoice.items"
              :key="item.id || i"
              :data-testid="`invoice-line-${i}`"
            >
              <TableCell class="pl-5 whitespace-normal">{{ item.description }}</TableCell>
              <TableCell class="text-right tabular-nums">
                {{ formatNumber(item.quantity, locale) }}
              </TableCell>
              <TableCell class="text-right whitespace-nowrap tabular-nums">
                {{ money(item.unit_price) }}
              </TableCell>
              <TableCell v-if="tax" class="text-right tabular-nums">
                {{ item.tax_rate ? `${formatNumber(item.tax_rate, locale)} %` : '—' }}
              </TableCell>
              <TableCell class="pr-5 text-right font-medium whitespace-nowrap tabular-nums">
                {{ money(item.total_price) }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <dl class="ml-auto grid w-full max-w-xs gap-1 border-t bg-muted/40 px-5 py-4 text-sm">
          <div class="flex justify-between text-muted-foreground">
            <dt>{{ t('invoices.detail.subtotal') }}</dt>
            <dd class="tabular-nums">{{ money(invoice.subtotal_amount) }}</dd>
          </div>
          <div v-if="tax" class="flex justify-between text-muted-foreground">
            <dt>
              {{ t('invoices.detail.tax') }}
              <template v-if="invoice.tax_rate"
                >({{ formatNumber(invoice.tax_rate, locale) }} %)</template
              >
            </dt>
            <dd class="tabular-nums">{{ money(invoice.tax_amount) }}</dd>
          </div>
          <div class="flex justify-between border-t pt-1 text-base font-semibold">
            <dt>{{ t('invoices.detail.total') }}</dt>
            <dd class="tabular-nums" data-testid="invoice-total">
              {{ money(invoice.total_amount) }}
            </dd>
          </div>
        </dl>
      </Card>

      <Card class="gap-0 overflow-hidden py-0" data-testid="invoice-payments">
        <CardHeader class="flex flex-row items-center justify-between border-b px-5 py-4">
          <CardTitle class="text-sm">{{ t('invoices.detail.payments') }}</CardTitle>
          <span class="text-xs text-muted-foreground">
            {{ t('invoices.detail.paymentsCount', (invoice.allocations ?? []).length) }}
          </span>
        </CardHeader>
        <Table v-if="(invoice.allocations ?? []).length">
          <TableHeader>
            <TableRow class="hover:bg-transparent">
              <TableHead class="pl-5">{{ t('invoices.detail.paymentDate') }}</TableHead>
              <TableHead>{{ t('invoices.detail.paymentMethod') }}</TableHead>
              <TableHead>{{ t('invoices.detail.paymentReference') }}</TableHead>
              <TableHead class="pr-5 text-right">{{
                t('invoices.detail.paymentAmount')
              }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="a in invoice.allocations"
              :key="a.id"
              :data-testid="`invoice-payment-${a.id}`"
            >
              <TableCell class="pl-5 whitespace-nowrap">{{ date(a.applied_at) }}</TableCell>
              <TableCell>{{ paymentMethodLabel(t, te, a.method) }}</TableCell>
              <TableCell class="font-mono text-xs">{{ a.receipt_ref || '—' }}</TableCell>
              <TableCell class="pr-5 text-right font-medium whitespace-nowrap tabular-nums">
                {{
                  formatMoney(
                    { amount: a.amount, currency: a.currency || invoice.currency },
                    locale,
                  )
                }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <p v-else class="px-5 py-6 text-center text-sm text-muted-foreground">
          {{ t('invoices.detail.noPayments') }}
        </p>
        <dl class="ml-auto grid w-full max-w-xs gap-1 border-t bg-muted/40 px-5 py-4 text-sm">
          <div class="flex justify-between text-muted-foreground">
            <dt>{{ t('invoices.detail.paid') }}</dt>
            <dd class="tabular-nums" data-testid="invoice-paid">{{ money(paid) }}</dd>
          </div>
          <div
            class="flex justify-between border-t pt-1 text-base font-semibold"
            :class="balance > 0 && 'text-destructive'"
          >
            <dt>{{ t('invoices.detail.balance') }}</dt>
            <dd class="tabular-nums" data-testid="invoice-balance">{{ money(balance) }}</dd>
          </div>
        </dl>
      </Card>

      <Card v-if="invoice.notes || invoice.terms" class="py-0" data-testid="invoice-notes">
        <CardContent class="grid grid-cols-1 gap-6 p-5 sm:grid-cols-2">
          <div v-if="invoice.notes">
            <h2 class="mb-1 text-xs font-medium text-muted-foreground uppercase">
              {{ t('invoices.detail.notes') }}
            </h2>
            <p class="text-sm whitespace-pre-line">{{ invoice.notes }}</p>
          </div>
          <div v-if="invoice.terms">
            <h2 class="mb-1 text-xs font-medium text-muted-foreground uppercase">
              {{ t('invoices.detail.terms') }}
            </h2>
            <p class="text-sm whitespace-pre-line">{{ invoice.terms }}</p>
          </div>
        </CardContent>
      </Card>

      <InvoicePreviewDialog
        v-if="showPreview"
        v-model:open="showPreview"
        :invoice-id="invoice.id"
        :number="invoice.invoice_number"
      />
      <InvoiceSendDialog v-model:open="showSend" :invoice="invoice" />
      <InvoiceMarkPaidDialog v-model:open="showMarkPaid" :invoice="invoice" :balance="balance" />

      <AlertDialog
        :open="showCancel"
        @update:open="(value) => (cancel.isPending.value ? null : (showCancel = value))"
      >
        <AlertDialogContent data-testid="invoice-cancel-dialog">
          <AlertDialogHeader>
            <AlertDialogTitle>{{ t('invoices.cancel.title') }}</AlertDialogTitle>
            <AlertDialogDescription>
              {{ t('invoices.cancel.description', { number: invoice.invoice_number }) }}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel class="rounded-full" :disabled="cancel.isPending.value">
              {{ t('invoices.cancel.keep') }}
            </AlertDialogCancel>
            <Button
              variant="destructive"
              class="rounded-full"
              :disabled="cancel.isPending.value"
              data-testid="invoice-cancel-confirm"
              @click="cancel.mutate()"
            >
              <Spinner v-if="cancel.isPending.value" />
              {{ t('invoices.cancel.confirm') }}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </template>
  </div>
</template>
