import { describe, expect, it, vi } from 'vitest'
import { defineComponent, ref } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import OwnerBankAccountDrawer from '../create/OwnerBankAccountDrawer.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k, locale: ref('en') }) }))
vi.mock('@/services/bankCatalogApi', () => ({
  bankCatalogApi: { listBanks: vi.fn().mockResolvedValue([{ id: '1', short_name: 'BACI', full_name: 'Banque Atlantique', swift_code: 'ATCI' }]) },
}))

const others = ref<Array<{ value: string; label: string }>>([])
vi.mock('../../composables/usePayoutMethods', () => ({
  usePayoutMethods: () => ({ mobileProviders: ref([{ value: 'Orange Money', label: 'Orange Money' }]), otherMethods: others, loaded: ref(true) }),
}))

const SelectMenuStub = defineComponent({
  props: ['modelValue', 'options'],
  emits: ['update:modelValue'],
  template: `<select :data-testid="$attrs['data-testid']" :value="modelValue" @change="$emit('update:modelValue', $event.target.value)"><option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option></select>`,
})
const PhoneStub = defineComponent({
  props: ['modelValue'],
  emits: ['update:modelValue', 'update:valid'],
  template: `<input data-testid="payout-recipient" :value="modelValue" @input="$emit('update:modelValue', $event.target.value)" />`,
})

async function openDrawer() {
  const w = mount(OwnerBankAccountDrawer, {
    props: { open: false, ownerName: 'SCI Les Palmiers', hasAccounts: false },
    global: { stubs: { SelectMenu: SelectMenuStub, PhoneInput: PhoneStub, Teleport: true } },
  })
  await w.setProps({ open: true })
  await flushPromises()
  return w
}

describe('OwnerBankAccountDrawer', () => {
  it('starts as a bank transfer for the owner, preferred when it is the first account', async () => {
    const w = await openDrawer()
    expect((w.get('[data-testid="bank-account-holder"]').element as HTMLInputElement).value).toBe('SCI Les Palmiers')
    expect((w.get('[data-testid="bank-account-primary"]').element as HTMLInputElement).checked).toBe(true)
    expect(w.find('[data-testid="bank-account-number"]').exists()).toBe(true)
    expect(w.find('[data-testid="payout-recipient"]').exists()).toBe(false)
    // No IBAN or SWIFT fields.
    expect(w.find('#drawerIban').exists()).toBe(false)
    expect(w.find('#drawerSwift').exists()).toBe(false)
  })

  it('saves a bank account with its label', async () => {
    const w = await openDrawer()
    await w.get('[data-testid="bank-account-bank-select"]').setValue('BACI')
    await w.get('[data-testid="bank-account-number"]').setValue('CI93 5454')
    await w.get('[data-testid="bank-account-label"]').setValue('Main account')
    await w.get('[data-testid="bank-account-save"]').trigger('click')
    expect(w.emitted('save')?.[0][0]).toMatchObject({ method: 'bank', bankName: 'BACI', accountNumber: 'CI93 5454', label: 'Main account', accountHolderName: 'SCI Les Palmiers', isPrimary: true })
  })

  it('submits only the fields of the visible method after a switch', async () => {
    const w = await openDrawer()
    await w.get('[data-testid="bank-account-bank-select"]').setValue('BACI')
    await w.get('[data-testid="bank-account-number"]').setValue('CI93 5454')
    await w.get('[data-testid="payout-method-mobile_money"]').trigger('click')
    expect(w.find('[data-testid="bank-account-number"]').exists()).toBe(false)
    expect(w.find('[data-testid="bank-account-bank-select"]').exists()).toBe(false)

    // The bank values do not leak into the mobile money account.
    await w.get('[data-testid="bank-account-save"]').trigger('click')
    expect(w.emitted('save')).toBeUndefined()
    expect(w.get('[data-testid="bank-account-error"]').text()).toBe('owner.create.wizard.drawer.required_mobile_money')

    await w.get('[data-testid="payout-provider-select"]').setValue('Orange Money')
    await w.get('[data-testid="payout-recipient"]').setValue('+2250707070707')
    await w.get('[data-testid="bank-account-save"]').trigger('click')
    expect(w.emitted('save')?.[0][0]).toMatchObject({ method: 'mobile_money', bankName: 'Orange Money', accountNumber: '+2250707070707' })
  })

  it('offers Other only when the agency has configured another method', async () => {
    others.value = []
    let w = await openDrawer()
    expect(w.find('[data-testid="payout-method-other"]').exists()).toBe(false)
    expect(w.findAll('[role="radio"]')).toHaveLength(2)

    others.value = [{ value: 'Hawala', label: 'Hawala' }]
    w = await openDrawer()
    expect(w.find('[data-testid="payout-method-other"]').exists()).toBe(true)
    await w.get('[data-testid="payout-method-other"]').trigger('click')
    await w.get('[data-testid="payout-other-select"]').setValue('Hawala')
    await w.get('[data-testid="payout-other-reference"]').setValue('REF-1')
    await w.get('[data-testid="bank-account-save"]').trigger('click')
    expect(w.emitted('save')?.[0][0]).toMatchObject({ method: 'other', bankName: 'Hawala', accountNumber: 'REF-1' })
    others.value = []
  })
})
