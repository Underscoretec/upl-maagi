import { describe, it, expect } from 'vitest'
import { defineComponent, h } from 'vue'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/accounts.json'
import fr from '@/locales/enhanced/fr/accounts.json'
import { useLedgerEntryLabel, type LabelledLedgerEntry } from '../useLedgerEntryLabel'

function labelIn(locale: string, entry: LabelledLedgerEntry): string {
  const i18n = createI18n({ legacy: false, locale, messages: { en: { accounts: en }, fr: { accounts: fr } } })
  let out = ''
  mount(defineComponent({ setup() { out = useLedgerEntryLabel().ledgerEntryLabel(entry); return () => h('div') } }),
    { global: { plugins: [i18n] } })
  return out
}

const creditCommission: LabelledLedgerEntry = {
  accountType: 'agency', entryType: 'credit', sourceType: 'renter_credit_application',
  description: 'Agency commission — invoice settled from renter credit — Credit applied to invoice #INV-R-FTR84-2026-2532'
}

describe('useLedgerEntryLabel', () => {
  it('labels an entry from its kind and keeps the invoice reference', () => {
    expect(labelIn('fr', creditCommission)).toBe(
      "Commission de l'agence sur une facture réglée par avoir — INV-R-FTR84-2026-2532")
    expect(labelIn('en', creditCommission)).toBe(
      'Agency commission on an invoice paid from renter credit — INV-R-FTR84-2026-2532')
  })

  it('tells the two sides of a credit application apart by direction', () => {
    expect(labelIn('en', { ...creditCommission, entryType: 'debit' })).toContain('Renter credit used to pay an invoice')
  })

  it('translates entries stored in French into English', () => {
    expect(labelIn('en', {
      accountType: 'agency', entryType: 'payment', sourceType: 'agency_period_payout',
      description: 'Sortie de caisse — versement au propriétaire (import historique)',
      metadata: { period_start: '2026-05-01', period_end: '2026-05-31' }
    })).toBe('Paid out to owner — 2026-05-01 → 2026-05-31')
  })

  it('labels the yearly tax management fee on both sides with the period it covers', () => {
    const fee = {
      sourceType: 'engagement_tax_fee', entryType: 'debit',
      description: 'Agency fee charged to the owner — Frais de gestion fiscale 2026',
      metadata: { period_start: '2026-03-01', period_end: '2026-12-31' }
    }
    expect(labelIn('fr', { ...fee, accountType: 'owner' }))
      .toBe('Frais de gestion fiscale facturés au propriétaire — 2026-03-01 → 2026-12-31')
    expect(labelIn('en', { ...fee, accountType: 'agency', entryType: 'credit' }))
      .toBe('Tax management fee earned — 2026-03-01 → 2026-12-31')
  })

  it('shows the stored description for an unknown kind', () => {
    expect(labelIn('fr', { accountType: 'agency', sourceType: 'something_new', description: 'As stored' })).toBe('As stored')
    expect(labelIn('fr', { description: 'No source' })).toBe('No source')
  })
})
