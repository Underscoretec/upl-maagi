/**
 * Payment links: a renter pays a lease balance from a secure link (SMS,
 * WhatsApp, email) without signing in. The token in the URL is the credential.
 *
 *   GET  /public/payment-links/:token                       summary
 *   POST /public/payment-links/:token/payments              start a payment
 *   GET  /public/payment-links/:token/payments/:payment_id  the link's payment
 *   GET  /public/payment-links/:token/payments/:payment_id/receipt  its PDF receipt
 *   POST /payment-links                                     agency: issue + send
 *
 * Amounts are in MINOR units — format with src/utils/currency.ts.
 */
import type { AxiosRequestConfig } from 'axios'
import { apiClient } from '@/services/apiClient'
import type { RenterLeasePaymentSummary } from '@/types/payments'

export type PaymentLinkStatus = 'active' | 'used' | 'revoked' | 'expired'

export interface PublicLinkPayment {
  id: string
  status: string
  provider: string
  amount: number
  currency: string
  redirect_url?: string
  payment_data?: Record<string, unknown>
  /** Set once the receipt is issued; its PDF then downloads through the link. */
  receipt_number?: string
}

export interface PublicPaymentLinkSummary {
  status: PaymentLinkStatus
  expires_at: string
  agency_name: string
  renter_first_name: string
  property_label: string
  balance?: RenterLeasePaymentSummary
  allow_partial: boolean
  allow_overpay: boolean
  providers: string[]
  saved?: { provider: string; phone_masked?: string; alias_masked?: string }
  payment?: PublicLinkPayment
}

export interface StartLinkPaymentInput {
  provider: string
  phone?: string
  payer_alias?: string
  use_saved?: boolean
  amount?: number
}

export type PaymentLinkChannel = 'email' | 'sms' | 'whatsapp' | 'none'

/** The agency's view of a link (never the token). */
export interface PaymentLinkView {
  id: string
  state: PaymentLinkStatus
  channel: PaymentLinkChannel
  sent_to?: string
  created_at: string
  expires_at: string
  opened_at?: string | null
  used_at?: string | null
  payment_id?: string | null
  /** The link went out with a rent notice (not sent by hand). */
  with_rent_notice?: boolean
}

export interface IssuedPaymentLink {
  id: string
  url: string
  expires_at: string
  channel: string
  sent_to?: string
}

// Public calls carry no session: the token in the path is the credential, and a
// signed-in agent's token must not be sent along.
const PUBLIC: AxiosRequestConfig & { skipAuth: boolean; skipAuthRedirect: boolean } = {
  skipAuth: true,
  skipAuthRedirect: true,
}

export const paymentLinkApi = {
  async get(token: string): Promise<PublicPaymentLinkSummary> {
    const res = await apiClient.get(`/public/payment-links/${encodeURIComponent(token)}`, PUBLIC)
    return res.data?.data
  },
  async startPayment(token: string, input: StartLinkPaymentInput): Promise<PublicLinkPayment> {
    const res = await apiClient.post(`/public/payment-links/${encodeURIComponent(token)}/payments`, input, PUBLIC)
    return res.data?.data
  },
  async getPayment(token: string, paymentId: string): Promise<PublicLinkPayment> {
    const res = await apiClient.get(
      `/public/payment-links/${encodeURIComponent(token)}/payments/${encodeURIComponent(paymentId)}`,
      PUBLIC
    )
    return res.data?.data
  },
  /** The PDF receipt of the link's completed payment. */
  async downloadReceipt(token: string, paymentId: string): Promise<Blob> {
    const res = await apiClient.get(
      `/public/payment-links/${encodeURIComponent(token)}/payments/${encodeURIComponent(paymentId)}/receipt`,
      { ...PUBLIC, responseType: 'blob' }
    )
    return res.data as Blob
  },
  /** Agency: issue a link for a lease and send it, or just return it ("none"). */
  async issue(leaseId: string, channel: PaymentLinkChannel): Promise<IssuedPaymentLink> {
    const res = await apiClient.post('/payment-links', { lease_id: leaseId, channel })
    return res.data?.data
  },
  /** Agency: the lease's recent links, newest first. */
  async list(leaseId: string): Promise<PaymentLinkView[]> {
    const res = await apiClient.get('/payment-links', { params: { lease_id: leaseId } })
    return res.data?.data?.items ?? []
  },
  /** Agency: withdraw an active link. */
  async revoke(linkId: string): Promise<void> {
    await apiClient.patch(`/payment-links/${encodeURIComponent(linkId)}`, { action: 'revoke' })
  },
}

export default paymentLinkApi
