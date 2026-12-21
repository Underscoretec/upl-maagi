import { describe, it, expect } from 'vitest'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/expenses.json'
import fr from '@/locales/enhanced/fr/expenses.json'
import {
  STATEMENT_LINE_ERROR_CODES,
  buildStatementLinePayload,
  emptyStatementLineForm,
  extractErrorCode,
  purposesForBearer,
  statementLineErrorMessage,
} from '../statementLine'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { expenses: en }, fr: { expenses: fr } } })
const t = (k: string) => i18n.global.t(k)

function apiError(code: string) {
  return { response: { data: { error: code } } }
}

describe('purposesForBearer', () => {
  it('offers the five owner-share purposes for owner and passthrough', () => {
    for (const b of ['owner', 'passthrough'] as const) {
      expect(purposesForBearer(b)).toEqual([
        'owner_cost', 'paid_on_owner_behalf', 'renter_refund', 'reserve_held', 'rent_received_by_owner',
      ])
    }
  })
  it('offers none for agency and renter (default implied)', () => {
    expect(purposesForBearer('agency')).toEqual([])
    expect(purposesForBearer('renter')).toEqual([])
    expect(purposesForBearer(null)).toEqual([])
  })
})

describe('buildStatementLinePayload', () => {
  it('sends only non-empty values', () => {
    expect(buildStatementLinePayload(emptyStatementLineForm(), 'owner')).toEqual({})
  })

  it('carries all seven fields for an owner expense', () => {
    const form = {
      purpose: 'paid_on_owner_behalf', funded_by: 'agency_advance', channel: 'wave',
      channel_detail: ' Wave ', payment_reference: 'TX-1', recipient_type: 'third_party', recipient_name: 'Mme Kone',
    } as const
    expect(buildStatementLinePayload({ ...form }, 'owner')).toEqual({
      purpose: 'paid_on_owner_behalf', funded_by: 'agency_advance', channel: 'wave',
      channel_detail: 'Wave', payment_reference: 'TX-1', recipient_type: 'third_party', recipient_name: 'Mme Kone',
    })
  })

  it('drops purpose and funded_by for agency and renter bearers', () => {
    const form = { ...emptyStatementLineForm(), purpose: 'owner_cost' as const, funded_by: 'owner_funds' as const, channel: 'cash' }
    expect(buildStatementLinePayload(form, 'agency')).toEqual({ channel: 'cash' })
    expect(buildStatementLinePayload(form, 'renter')).toEqual({ channel: 'cash' })
  })

  it('omits recipient_name when no recipient type is chosen', () => {
    const form = { ...emptyStatementLineForm(), recipient_name: 'Someone' }
    expect(buildStatementLinePayload(form, 'owner')).toEqual({})
  })
})

describe('error code mapping', () => {
  it('extracts the backend code', () => {
    expect(extractErrorCode(apiError('invalid_purpose'))).toBe('invalid_purpose')
    expect(extractErrorCode(new Error('x'))).toBeNull()
  })

  it.each([...STATEMENT_LINE_ERROR_CODES])('maps %s to a translated message in en and fr', (code) => {
    const msg = statementLineErrorMessage(apiError(code), t)
    expect(msg).toBeTruthy()
    expect(msg).not.toContain('expenses.errors')
    i18n.global.locale.value = 'fr'
    const frMsg = statementLineErrorMessage(apiError(code), t)
    i18n.global.locale.value = 'en'
    expect(frMsg).toBeTruthy()
    expect(frMsg).not.toContain('expenses.errors')
    expect(frMsg).not.toBe(msg)
  })

  it('returns null for unrelated errors', () => {
    expect(statementLineErrorMessage(apiError('expense_not_found'), t)).toBeNull()
    expect(statementLineErrorMessage(new Error('boom'), t)).toBeNull()
  })
})
