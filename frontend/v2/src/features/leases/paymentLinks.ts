import { api, isApiError } from '@/lib/api'

/**
 * Secure links a renter pays a lease's balance with, without signing in
 * (payment_link_handler.go). The API checks financial:read / create / update.
 */
export const LINK_CHANNELS = ['none', 'email', 'sms', 'whatsapp'] as const
export type LinkChannel = (typeof LINK_CHANNELS)[number]

/** A link as the agency sees it: never its token. */
export interface PaymentLink {
  id: string
  state: string
  channel: string
  sent_to?: string
  created_at: string
  expires_at: string
  opened_at?: string | null
  used_at?: string | null
}

/** `url` holds the token: it is returned once, shown, and kept nowhere. */
export interface IssuedPaymentLink {
  id: string
  url: string
  sent_to?: string
}

export async function listPaymentLinks(leaseId: string, signal?: AbortSignal) {
  const data = await api.get<{ items?: PaymentLink[] | null }>('/payment-links', {
    query: { lease_id: leaseId },
    signal,
  })
  return data.items ?? []
}

export function issuePaymentLink(leaseId: string, channel: LinkChannel) {
  return api.post<IssuedPaymentLink>('/payment-links', { lease_id: leaseId, channel })
}

export function revokePaymentLink(linkId: string) {
  return api.patch(`/payment-links/${encodeURIComponent(linkId)}`, { action: 'revoke' })
}

const CODES: Record<string, string> = {
  payment_link_channel_unavailable: 'channel',
  payment_link_no_recipient: 'recipient',
  payment_link_delivery_failed: 'delivery',
  payment_link_lease_not_found: 'changed',
  payment_link_not_found: 'changed',
  network_error: 'network',
}

export function paymentLinkErrorKey(error: unknown): string {
  const E = 'leases.detail.payLink.errors'
  if (!isApiError(error)) return `${E}.generic`
  if (error.status === 403) return `${E}.forbidden`
  if (error.status === 503) return `${E}.unavailable`
  return `${E}.${CODES[error.code] ?? 'generic'}`
}
