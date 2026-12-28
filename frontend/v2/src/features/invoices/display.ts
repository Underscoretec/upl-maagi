import type { BadgeVariants } from '@/components/ui/badge'
import { titledName } from '@/features/payouts/display'
import type { Invoice } from './types'

type Translate = (key: string, ...args: unknown[]) => string
type Has = (key: string) => boolean

/** The status badge of an invoice (old app: InvoiceStatusBadge colours). */
export function invoiceStatusVariant(status: string): NonNullable<BadgeVariants['variant']> {
  switch (status) {
    case 'paid':
      return 'success'
    case 'partial':
      return 'warning'
    case 'overdue':
    case 'disputed':
      return 'destructive'
    case 'sent':
    case 'viewed':
      return 'info'
    case 'refunded':
      return 'violet'
    default:
      return 'muted'
  }
}

/** A known status by its label, an unknown one as sent. */
export function invoiceStatusLabel(t: Translate, te: Has, status: string): string {
  const key = `invoices.status.${status}`
  return te(key) ? t(key) : status
}

export function paymentMethodLabel(t: Translate, te: Has, method: string | undefined): string {
  if (!method) return '—'
  const key = `invoices.methods.${method}`
  return te(key) ? t(key) : method
}

/** The renter (or other client) as titled in the old list. */
export function clientName(
  t: Translate,
  invoice: Pick<Invoice, 'client_name' | 'client_salutation'>,
) {
  return titledName(t, invoice.client_name, invoice.client_salutation) || '—'
}

/* ---------------- what can be done, as the old detail page ---------------- */

/**
 * Sent by email while still a draft: the backend sends only drafts ("Only draft
 * invoices can be sent"). The old page offered it until cancelled, and was refused.
 */
export const canSend = (status: string) => status === 'draft'
/** Settled by hand while money is still due. */
export const canMarkPaid = (status: string) => !['paid', 'cancelled', 'refunded'].includes(status)
/** Cancelled while nothing settled it. */
export const canCancel = (status: string) => !['paid', 'cancelled', 'refunded'].includes(status)

/** What was paid: the stored figure, else the payments applied. */
export function paidOf(invoice: Invoice): number {
  if (typeof invoice.paid_amount === 'number') return invoice.paid_amount
  return (invoice.allocations ?? []).reduce((sum, a) => sum + (a.amount || 0), 0)
}

/**
 * What is still due, never below zero. Nothing once cancelled: the backend keeps
 * the old outstanding_amount on a cancelled invoice.
 */
export function balanceOf(invoice: Invoice): number {
  if (invoice.status === 'cancelled') return 0
  if (typeof invoice.outstanding_amount === 'number') return Math.max(0, invoice.outstanding_amount)
  return Math.max(0, invoice.total_amount - paidOf(invoice))
}

/** Tax row and column only where invoices carry tax. */
export function showsTax(invoice: Invoice): boolean {
  if (typeof invoice.show_tax_line === 'boolean') return invoice.show_tax_line
  return invoice.tax_amount !== 0 || invoice.tax_rate !== 0
}

/** An identifier from the system the invoice came from, when its metadata names one. */
export function externalIdOf(invoice: Invoice): string {
  for (const [key, value] of Object.entries(invoice.metadata ?? {})) {
    if (/legacy|external/i.test(key) && value !== null && value !== undefined && value !== '')
      return String(value)
  }
  return ''
}
