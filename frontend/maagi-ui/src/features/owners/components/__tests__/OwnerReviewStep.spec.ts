import { describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { mount } from '@vue/test-utils'
import OwnerReviewStep from '../create/OwnerReviewStep.vue'
import { createEmptyForm, emptyBankAccount } from '../../utils/ownerWizard'

const messages: Record<string, string> = {
  'owner.create.wizard.review.email': 'Email',
  'owner.create.wizard.review.phone': 'Phone',
  'owner.create.wizard.review.bankTitle': 'Payout accounts',
  'owner.payout.method.bank': 'Bank transfer',
  'owner.payout.method.mobile_money': 'Mobile money',
  'owner.create.wizard.drawer.preferredBadge': 'Preferred',
  'owner.nationalId': 'National ID',
  'salutation.short.mrs': 'Mrs',
  'common.optional': 'optional',
}
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => messages[k] ?? k, te: () => false, locale: ref('en') }) }))
vi.mock('@/composables/usePostalAddressSchema', () => ({
  usePostalAddressSchema: () => ({ formatLines: (f: Record<string, string>) => [f.line1, f.locality].filter(Boolean), asks: () => true }),
}))
vi.mock('@/composables/usePhoneDefaults', () => ({ usePhoneDefaults: () => ({ defaults: ref({ country: 'CI' }) }) }))
vi.mock('@/composables/useTaxNumberField', () => ({ useTaxNumberField: () => ({ label: ref('Taxpayer account number (NCC)') }) }))
vi.mock('@/composables/useRepresentativeCapacities', () => ({
  useRepresentativeCapacities: () => ({ options: ref([{ value: 'gerant', label: 'Manager' }]), available: ref(true) }),
}))
vi.mock('../../composables/useOwnerWizardLabels', () => ({
  useOwnerWizardLabels: () => ({ categoryLabel: ref('Company'), legalFormLabel: ref('SCI'), kindLabel: ref('Property-letting SCI') }),
}))
vi.mock('@/utils/salutation', () => ({ withSalutation: (s: string, n: string, t: (k: string) => string) => (s ? `${t(`salutation.short.${s}`)} ${n}` : n) }))

const mountReview = (patch: Partial<ReturnType<typeof createEmptyForm>> = {}) =>
  mount(OwnerReviewStep, {
    props: { form: { ...createEmptyForm(), ownerType: 'company', companyName: 'SCI Les Palmiers', ...patch }, ownerName: 'SCI Les Palmiers', categoryOptions: [] },
    global: { stubs: { OwnerBankAccountDrawer: true } },
  })

describe('OwnerReviewStep', () => {
  it('shows the representative with the capacity, a short email label and the phone with flag and grouping', () => {
    const w = mountReview({
      managerSalutation: 'mrs',
      managerName: 'Aya Koné',
      managerCapacity: 'gerant',
      email: 'contact@example.com',
      phone: '+2250712345678',
      secondaryPhone: '+2250101020304',
    })
    expect(w.get('[data-testid="owner-review-representative"]').text()).toBe('Mrs Aya Koné · Manager')
    expect(w.text()).toContain('Email')
    expect(w.text()).not.toContain('Email Address')
    expect(w.get('[data-testid="owner-review-phone"]').text()).toMatch(/^🇨🇮 \+225 07 12 34 5678$/)
    expect(w.get('[data-testid="owner-review-secondary-phone"]').text()).toContain('+225')
  })

  it('gives the postal address its edit button with the pencil', () => {
    const w = mountReview({ postalAddress: { fields: { line1: '01 BP 2456', locality: 'Abidjan 01' }, line: '' } })
    const edit = w.get('[data-testid="owner-review-edit-postal-address"]')
    expect(edit.find('svg').exists()).toBe(true)
    expect(w.get('[data-testid="owner-review-postal-address"]').text()).toContain('01 BP 2456')
  })

  it('names the identity document holder for an organisation', () => {
    const w = mountReview({ managerName: 'Aya Koné', nationalId: 'CI0099887' })
    expect(w.get('[data-testid="owner-review-national-id"]').element.parentElement?.textContent).toContain('National ID — Aya Koné')
    expect(w.get('[data-testid="owner-review-national-id"]').text()).toBe('••••9887')
  })

  it('lists payout accounts as masked destinations under "Payout accounts" and removes one', async () => {
    const form = createEmptyForm()
    form.ownerType = 'company'
    form.bankAccounts = [
      { ...emptyBankAccount(), bankName: 'BACI', accountNumber: '0000 5454', label: 'Main account', isPrimary: true, accountHolderName: 'SCI' },
      { ...emptyBankAccount(), method: 'mobile_money', bankName: 'Orange Money', accountNumber: '+2250707070707', accountHolderName: 'SCI' },
    ]
    const w = mount(OwnerReviewStep, { props: { form, ownerName: 'SCI', categoryOptions: [] }, global: { stubs: { OwnerBankAccountDrawer: true } } })
    expect(w.get('#review-bank-heading').text()).toContain('Payout accounts')
    expect(w.get('[data-testid="bank-account-summary-0"]').text()).toBe('Bank transfer · BACI · ••••5454 · Main account · Preferred')
    expect(w.get('[data-testid="bank-account-summary-1"]').text()).toBe('Mobile money · Orange Money · ••••0707')
    await w.get('[data-testid="bank-account-remove-0"]').trigger('click')
    expect(form.bankAccounts).toHaveLength(1)
    // The preference passes to the remaining account.
    expect(form.bankAccounts[0].isPrimary).toBe(true)
  })
})
