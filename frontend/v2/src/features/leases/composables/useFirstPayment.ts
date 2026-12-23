import { shallowRef } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useToast } from '@/composables/useToast'
import type { PaymentTarget } from '@/features/payments/types'
import { leaseKeys, listLeasePayments } from '../api'
import type { ApiLease } from '../types'

const UNPAID = ['pending', 'overdue', 'partial']

/**
 * Finds the invoice the first payment goes to, from a fresh read so a payment
 * recorded elsewhere is not asked for twice, then opens the payment dialog.
 */
export function useFirstPayment(lease: () => ApiLease) {
  const { t, locale } = useI18n()
  const toast = useToast()
  const queryClient = useQueryClient()

  const target = shallowRef<PaymentTarget | null>(null)
  const open = shallowRef(false)
  const loading = shallowRef(false)

  async function start() {
    const { id } = lease()
    loading.value = true
    try {
      const rows = await queryClient.fetchQuery({
        queryKey: leaseKeys.payments(id, locale.value),
        queryFn: ({ signal }) => listLeasePayments(id, signal),
        staleTime: 0,
      })
      // Oldest first: the first invoice.
      const due = rows
        .filter((row) => row.invoice_id && UNPAID.includes(row.status))
        .sort((a, b) => a.due_date.localeCompare(b.due_date))[0]
      if (!due) {
        toast.warning(t('leases.detail.firstPayment.noInvoice'))
        await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
        return
      }
      const remaining = due.amount_due.amount - due.amount_paid.amount
      if (due.clearance_status === 'pending' && (due.pending_amount ?? 0) >= remaining) {
        toast.warning(t('leases.detail.firstPayment.clearing'))
        return
      }
      target.value = {
        invoiceId: due.invoice_id!,
        label: due.invoice_number || due.period?.label || '—',
        remaining: { amount: Math.max(0, remaining), currency: due.amount_due.currency },
        dueDate: due.due_date,
      }
      open.value = true
    } catch {
      toast.error(t('leases.detail.firstPayment.loadError'))
    } finally {
      loading.value = false
    }
  }

  async function recorded(result?: { pending: boolean }) {
    await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
    if (result?.pending) toast.warning(t('leases.detail.firstPayment.savedPending'))
    else
      toast.success(t('leases.detail.firstPayment.success'), { testId: 'lease-payment-recorded' })
  }

  return { target, open, loading, start, recorded }
}
