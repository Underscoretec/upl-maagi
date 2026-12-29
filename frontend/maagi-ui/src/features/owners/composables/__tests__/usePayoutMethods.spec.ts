import { describe, expect, it } from 'vitest'
import type { PaymentMethodCatalogEntry } from '@/services/paymentMethodCatalogApi'
import { payoutOptionsFromCatalog } from '../usePayoutMethods'

const entry = (code: string, extra: Partial<PaymentMethodCatalogEntry> = {}): PaymentMethodCatalogEntry => ({
  code,
  label_en: code.toUpperCase(),
  label_fr: `${code}-fr`,
  sort_order: 0,
  settles_async: false,
  requires_fields: [],
  enabled: true,
  source: 'default',
  ...extra,
})

describe('payoutOptionsFromCatalog', () => {
  it('lists the enabled mobile money providers in the language of the screen', () => {
    const catalog = [entry('cash'), entry('orange_money'), entry('wave', { enabled: false }), entry('mtn_momo')]
    expect(payoutOptionsFromCatalog(catalog, false).providers.map((p) => p.label)).toEqual(['ORANGE_MONEY', 'MTN_MOMO'])
    expect(payoutOptionsFromCatalog(catalog, true).providers[0].label).toBe('orange_money-fr')
  })

  it('offers "Other" only for a method the agency configured itself', () => {
    expect(payoutOptionsFromCatalog([entry('cash'), entry('other'), entry('check')], false).others).toEqual([])
    const custom = entry('hawala', { source: 'custom' })
    expect(payoutOptionsFromCatalog([custom, entry('cash')], false).others).toEqual([{ value: 'HAWALA', label: 'HAWALA' }])
    expect(payoutOptionsFromCatalog([{ ...custom, enabled: false }], false).others).toEqual([])
  })
})
