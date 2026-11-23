import { describe, it, expect, vi } from 'vitest'

const messages: Record<string, string> = {
  'leases.createForm.panel.lineNames.security_deposit': 'Security deposit',
  'configuration.firstInvoice.feeNames.agency_fee': 'Agency fee',
}
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k: string) => messages[k] ?? k,
    te: (k: string) => k in messages,
    locale: { value: 'en' },
  }),
}))

import { useFeeLineLabel } from '../feeLineLabel'

describe('useFeeLineLabel', () => {
  const label = useFeeLineLabel()
  it("prefers the agency catalog's wording in the UI locale", () => {
    expect(label('agency_fee', 'Honoraires Agence', { en: 'Agency fees', fr: 'Honoraires Agence' })).toBe('Agency fees')
  })
  it('falls back to the glossary when the catalog has no label for the locale', () => {
    expect(label('agency_fee', 'Honoraires Agence', { fr: 'Honoraires Agence' })).toBe('Agency fee')
    expect(label('security_deposit', 'Caution')).toBe('Security deposit')
  })
  it('keeps the server text for custom lines', () => {
    expect(label('custom_1', 'Peinture')).toBe('Peinture')
  })
})
