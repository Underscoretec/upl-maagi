import { describe, expect, it } from 'vitest'
import { emptyBankAccount, payoutAccountBody } from '../ownerWizard'
import { describePayoutAccount, payoutAccountFromWire, payoutRowFromDraft } from '../payoutAccounts'

const messages: Record<string, string> = {
  'owner.payout.method.bank': 'Bank transfer',
  'owner.payout.method.mobile_money': 'Mobile money',
  'owner.create.wizard.drawer.preferredBadge': 'Preferred',
}
const t = (k: string) => messages[k] ?? k

describe('payout accounts', () => {
  it('describes a bank account as a masked destination', () => {
    const row = payoutRowFromDraft({ ...emptyBankAccount(), bankName: 'BACI', accountNumber: 'CI93 0000 5454', label: 'Main account', isPrimary: true })
    expect(describePayoutAccount(row, t)).toBe('Bank transfer · BACI · ••••5454 · Main account · Preferred')
  })

  it('describes a mobile money account without a label or preference', () => {
    const row = payoutRowFromDraft({ ...emptyBankAccount(), method: 'mobile_money', bankName: 'Orange Money', accountNumber: '+2250707070707' })
    expect(describePayoutAccount(row, t)).toBe('Mobile money · Orange Money · ••••0707')
  })

  it('reads a masked row of the API', () => {
    const row = payoutAccountFromWire({ id: 'a1', account_type: 'mobile_money', bank_name: 'Wave', account_number_last4: '1234', label: 'Pocket', is_primary: true, account_name: 'Aya' })
    expect(row).toEqual({ id: 'a1', method: 'mobile_money', provider: 'Wave', holder: 'Aya', last4: '1234', label: 'Pocket', isPrimary: true })
    expect(payoutAccountFromWire({ id: 'b' }).method).toBe('bank')
  })

  it('builds the API body with the method as account_type and the label only when given', () => {
    const body = payoutAccountBody({ ...emptyBankAccount(), method: 'mobile_money', bankName: ' Wave ', accountHolderName: 'Aya', accountNumber: '+2250101', label: ' ' })
    expect(body).toMatchObject({ accountType: 'mobile_money', bankName: 'Wave', accountNumber: '+2250101', label: undefined, isPrimary: false })
  })
})
