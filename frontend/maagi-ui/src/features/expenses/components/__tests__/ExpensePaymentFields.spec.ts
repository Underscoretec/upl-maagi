import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { defineComponent, ref } from 'vue'
import en from '@/locales/enhanced/en/expenses.json'
import fr from '@/locales/enhanced/fr/expenses.json'

vi.mock('@/services/apiClient', () => ({
  apiClient: { get: vi.fn() },
  handleApiResponse: (r: unknown) => r,
}))
import { apiClient } from '@/services/apiClient'
import ExpensePaymentFields from '../ExpensePaymentFields.vue'
import { emptyStatementLineForm, type StatementLineForm } from '../../utils/statementLine'
import type { ExpenseBearerType } from '../../types/expense'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { expenses: en }, fr: { expenses: fr } } })

function mountFields(bearer: ExpenseBearerType | null, extra: { vendorId?: string | null; vendorName?: string } = {}) {
  const form = ref<StatementLineForm>(emptyStatementLineForm())
  const bearerRef = ref(bearer)
  const extraRef = ref(extra)
  const Host = defineComponent({
    components: { ExpensePaymentFields },
    setup: () => ({ form, bearerRef, extraRef }),
    template: '<ExpensePaymentFields v-model="form" :bearer-type="bearerRef" :vendor-id="extraRef.vendorId" :vendor-name="extraRef.vendorName" />',
  })
  const w = mount(Host, { global: { plugins: [i18n] } })
  return { w, form, bearerRef, extraRef }
}

describe('ExpensePaymentFields', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.mocked(apiClient.get).mockResolvedValue({
      items: [
        { code: 'cash', label_en: 'Cash', label_fr: 'Espèces', sort_order: 1, settles_async: false, requires_fields: [] },
        { code: 'wave', label_en: 'Wave', label_fr: 'Wave', sort_order: 2, settles_async: false, requires_fields: [] },
      ],
    })
  })

  it('lists the owner-share purposes for an owner bearer', async () => {
    const { w, form } = mountFields('owner')
    await flushPromises()
    const opts = w.findAll('[data-testid="expense-purpose"] option').map((o) => o.text())
    expect(opts).toEqual([
      'Owner cost', "Paid on the owner's behalf", 'Refund to a renter', 'Reserve held', 'Rent received by the owner',
    ])
    expect(form.value.purpose).toBe('owner_cost')
    expect(form.value.funded_by).toBe('owner_funds')
    expect(w.find('[data-testid="expense-funded-by"]').exists()).toBe(true)
  })

  it('hides purpose and funded-by for an agency bearer', async () => {
    const { w, form } = mountFields('agency')
    await flushPromises()
    expect(w.find('[data-testid="expense-purpose"]').exists()).toBe(false)
    expect(w.find('[data-testid="expense-funded-by"]').exists()).toBe(false)
    expect(form.value.purpose).toBe('')
    expect(form.value.funded_by).toBe('')
  })

  it('follows the bearer when it changes', async () => {
    const { w, form, bearerRef } = mountFields('owner')
    form.value.funded_by = 'agency_loan'
    bearerRef.value = 'renter'
    await flushPromises()
    expect(w.find('[data-testid="expense-purpose"]').exists()).toBe(false)
    expect(form.value.funded_by).toBe('')
    bearerRef.value = 'passthrough'
    await flushPromises()
    expect(w.find('[data-testid="expense-purpose"]').exists()).toBe(true)
  })

  it('offers the agency payment methods as channels', async () => {
    const { w } = mountFields('owner')
    await flushPromises()
    const opts = w.findAll('[data-testid="expense-channel"] option').map((o) => o.text())
    expect(opts).toEqual(['Not specified', 'Cash', 'Wave'])
  })

  it('prefills the recipient as the picked vendor, and clears it when unpicked', async () => {
    const { form, extraRef, w } = mountFields('owner')
    extraRef.value = { vendorId: 'v1', vendorName: 'Plomberie Abidjan' }
    await flushPromises()
    expect(form.value.recipient_type).toBe('vendor')
    expect(form.value.recipient_name).toBe('Plomberie Abidjan')
    expect((w.get('[data-testid="expense-recipient-name"]').element as HTMLInputElement).value).toBe('Plomberie Abidjan')
    extraRef.value = { vendorId: null, vendorName: '' }
    await flushPromises()
    expect(form.value.recipient_type).toBe('')
  })

  it('does not override a recipient the user chose themselves', async () => {
    const { form, extraRef } = mountFields('owner')
    form.value.recipient_type = 'third_party'
    form.value.recipient_name = 'Mme Kone'
    extraRef.value = { vendorId: 'v1', vendorName: 'Plomberie Abidjan' }
    await flushPromises()
    expect(form.value.recipient_type).toBe('third_party')
    expect(form.value.recipient_name).toBe('Mme Kone')
  })

  it('shows French labels', async () => {
    i18n.global.locale.value = 'fr'
    const { w } = mountFields('owner')
    await flushPromises()
    const opts = w.findAll('[data-testid="expense-funded-by"] option').map((o) => o.text())
    i18n.global.locale.value = 'en'
    expect(opts).toEqual(["Fonds du propriétaire", "Avance de l'agence", "Prêt de l'agence"])
  })
})
