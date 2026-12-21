import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import enPC from '@/locales/enhanced/en/paymentCenter.json'
import frPC from '@/locales/enhanced/fr/paymentCenter.json'
import enD from '@/locales/enhanced/en/disbursement.json'
import frD from '@/locales/enhanced/fr/disbursement.json'
import type { Disbursement, DisbursementPaymentsSummary } from '@/services/disbursementApi'

const listPayments = vi.fn()
const addPayment = vi.fn()
vi.mock('@/services/disbursementApi', () => ({
  disbursementApi: {
    listPayments: (...a: unknown[]) => listPayments(...a),
    addPayment: (...a: unknown[]) => addPayment(...a),
  },
}))
vi.mock('@/services/apiClient', () => ({
  apiClient: {
    get: vi.fn().mockResolvedValue({
      items: [
        { code: 'cash', label_en: 'Cash', label_fr: 'Espèces', sort_order: 1, settles_async: false, requires_fields: [] },
        { code: 'wave', label_en: 'Wave', label_fr: 'Wave', sort_order: 2, settles_async: false, requires_fields: [] },
      ],
    }),
  },
  handleApiResponse: (r: unknown) => r,
}))
const toastSuccess = vi.fn()
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: toastSuccess, error: vi.fn() }) }))

import DisbursementPaymentsSection from '../DisbursementPaymentsSection.vue'
import { paymentErrorKey, DISBURSEMENT_PAYMENT_ERROR_CODES } from '../disbursementPaymentErrors'

function makeI18n(locale = 'en') {
  return createI18n({
    legacy: false,
    locale,
    messages: {
      en: { paymentCenter: enPC, disbursement: enD },
      fr: { paymentCenter: frPC, disbursement: frD },
    },
  })
}

function disb(status: Disbursement['status'] = 'pending_signature'): Disbursement {
  return {
    id: 'd1', tenantId: 't', payeeType: 'owner', payeeId: 'o1', payeeSnapshot: {},
    amount: { amount: 100000, currency: 'XOF' }, method: 'bank_transfer',
    destinationId: null, destinationSnapshot: null, referencePeriodStart: null, referencePeriodEnd: null,
    linkedArtefactType: null, linkedArtefactId: null, status, notes: '',
    pendingSignatureAt: null, depositedAt: null, depositDocumentId: null, confirmedAt: null,
    confirmationDocumentId: null, validatedAt: null, validatedBy: null, cancelledAt: null,
    cancelReason: null, failedAt: null, failureReason: null, createdAt: '', updatedAt: '',
  }
}

function summary(over: Partial<DisbursementPaymentsSummary> = {}): DisbursementPaymentsSummary {
  return {
    payments: [{
      id: 'p1', disbursementId: 'd1', amount: { amount: 40000, currency: 'XOF' }, channel: 'wave',
      channelDetail: 'Orange', recipientType: 'third_party', recipientName: 'Awa', paidAt: '2026-11-10T00:00:00Z',
      reference: 'REF-1', documentId: null, transactionId: null, createdAt: '',
    }],
    paid: { amount: 40000, currency: 'XOF' },
    remaining: { amount: 60000, currency: 'XOF' },
    ...over,
  }
}

async function mountSection(status: Disbursement['status'], sum: DisbursementPaymentsSummary, locale = 'en') {
  listPayments.mockResolvedValue(sum)
  const w = mount(DisbursementPaymentsSection, {
    props: { disbursement: disb(status) },
    global: { plugins: [makeI18n(locale)] },
  })
  await flushPromises()
  return w
}

describe('DisbursementPaymentsSection', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    listPayments.mockReset()
    addPayment.mockReset()
    toastSuccess.mockReset()
  })

  it('renders the payment list and totals', async () => {
    const w = await mountSection('pending_signature', summary())
    expect(w.find('[data-testid="payment-row-p1"]').text()).toContain('Wave')
    expect(w.find('[data-testid="payment-row-p1"]').text()).toContain('Orange')
    expect(w.find('[data-testid="payment-row-p1"]').text()).toContain('Awa')
    expect(w.find('[data-testid="payment-row-p1"]').text()).toContain('REF-1')
    expect(w.find('[data-testid="payments-paid"]').text()).toMatch(/40[\s, ]000/)
    expect(w.find('[data-testid="payments-remaining"]').text()).toMatch(/60[\s, ]000/)
    expect(w.text()).toContain('Still to pay')
  })

  it('falls back to the channel code and tolerates a null list', async () => {
    const w = await mountSection('pending_signature', summary({
      payments: null as unknown as [],
    }))
    expect(w.find('[data-testid="payments-empty"]').exists()).toBe(true)
  })

  it('shows French labels', async () => {
    const w = await mountSection('pending_signature', summary(), 'fr')
    expect(w.text()).toContain('Reste à payer')
    expect(w.text()).toContain('Ajouter un paiement')
  })

  it('hides Add payment when not pending_signature', async () => {
    const w = await mountSection('deposited', summary())
    expect(w.find('[data-testid="payment-add-button"]').exists()).toBe(false)
  })

  it('hides Add payment when nothing remains', async () => {
    const w = await mountSection('pending_signature', summary({ remaining: { amount: 0, currency: 'XOF' } }))
    expect(w.find('[data-testid="payment-add-button"]').exists()).toBe(false)
  })

  it('prefills the remaining amount and posts the right payload', async () => {
    addPayment.mockResolvedValue({ payment: {}, disbursement: {} })
    const w = await mountSection('pending_signature', summary())
    await w.find('[data-testid="payment-add-button"]').trigger('click')
    expect((w.find('[data-testid="payment-amount"]').element as HTMLInputElement).value).toBe('60000')
    expect((w.find('[data-testid="payment-recipient-type"]').element as HTMLSelectElement).value).toBe('owner')

    await w.find('[data-testid="payment-amount"]').setValue('25000')
    await w.find('[data-testid="payment-channel"]').setValue('wave')
    await w.find('[data-testid="payment-channel-detail"]').setValue('Orange')
    await w.find('[data-testid="payment-recipient-type"]').setValue('third_party')
    await w.find('[data-testid="payment-recipient-name"]').setValue('Awa')
    await w.find('[data-testid="payment-paid-at"]').setValue('2026-11-20')
    await w.find('[data-testid="payment-reference"]').setValue('R-9')
    await w.find('[data-testid="payment-form"]').trigger('submit')
    await flushPromises()

    expect(addPayment).toHaveBeenCalledWith('d1', {
      amount: { amount: 25000, currency: 'XOF' },
      channel: 'wave',
      channelDetail: 'Orange',
      recipientType: 'third_party',
      recipientName: 'Awa',
      paidAt: '2026-11-20',
      reference: 'R-9',
    })
    expect(toastSuccess).toHaveBeenCalledWith('Payment recorded')
    expect(w.emitted('changed')).toHaveLength(1)
    expect(listPayments).toHaveBeenCalledTimes(2)
  })

  it('requires a channel', async () => {
    const w = await mountSection('pending_signature', summary())
    await w.find('[data-testid="payment-add-button"]').trigger('click')
    await w.find('[data-testid="payment-form"]').trigger('submit')
    expect(addPayment).not.toHaveBeenCalled()
    expect(w.find('[data-testid="payment-form-error"]').text()).toBe('Select how the payment was made.')
  })

  it('shows a localized message for a backend error code', async () => {
    addPayment.mockRejectedValue(Object.assign(new Error('x'), { code: 'PAYMENT_EXCEEDS_REMAINING' }))
    const w = await mountSection('pending_signature', summary())
    await w.find('[data-testid="payment-add-button"]').trigger('click')
    await w.find('[data-testid="payment-channel"]').setValue('cash')
    await w.find('[data-testid="payment-form"]').trigger('submit')
    await flushPromises()
    const msg = w.find('[data-testid="payment-form-error"]').text()
    expect(msg).toBe('This payment is more than the amount still to pay.')
    expect(msg).not.toContain('PAYMENT_EXCEEDS_REMAINING')
  })
})

describe('paymentErrorKey', () => {
  it('has an en and fr message for every code', () => {
    for (const code of DISBURSEMENT_PAYMENT_ERROR_CODES) {
      expect(paymentErrorKey({ code })).toBe(`paymentCenter.errors.${code}`)
      expect((enPC.errors as Record<string, string>)[code]).toBeTruthy()
      expect((frPC.errors as Record<string, string>)[code]).toBeTruthy()
    }
  })
  it('falls back to the generic message', () => {
    expect(paymentErrorKey({ code: 'WHATEVER' })).toBe('paymentCenter.errors.unknown')
    expect(paymentErrorKey(new Error('boom'))).toBe('paymentCenter.errors.unknown')
    expect(paymentErrorKey(null)).toBe('paymentCenter.errors.unknown')
  })
})
