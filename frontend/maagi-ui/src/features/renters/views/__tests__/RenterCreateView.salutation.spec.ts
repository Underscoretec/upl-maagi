import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const { createRenter, push } = vi.hoisted(() => ({
  createRenter: vi.fn(),
  push: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push }),
}))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key, te: () => true }),
}))
vi.mock('@/services/renterService', () => ({
  renterService: { createRenter },
}))

import { chooseSelectOption } from '@/test-utils/selectMenu'
import RenterCreateView from '../RenterCreateView.vue'

function mountView() {
  return mount(RenterCreateView, {
    attachTo: document.body,
    global: {
      mocks: { $t: (key: string) => key },
      stubs: {
        'router-link': { template: '<a><slot /></a>' },
        PhoneInput: {
          props: ['modelValue'],
          emits: ['update:modelValue'],
          template: '<input class="phone-stub" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
        },
      },
    },
  })
}

describe('RenterCreateView title (salutation)', () => {
  afterEach(() => {
    document.body.innerHTML = ''
  })

  beforeEach(() => {
    createRenter.mockReset()
    createRenter.mockResolvedValue({ id: 'r-1' })
    push.mockReset()
  })

  it('sends the title chosen for an individual renter', async () => {
    const w = mountView()
    const inputs = w.findAll('input[type="text"]')
    await inputs[0].setValue('Affoué')
    await inputs[1].setValue('Kouamé')
    await w.find('.phone-stub').setValue('+2250701020304')
    await chooseSelectOption('renter-salutation', 'mrs')
    await w.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(createRenter).toHaveBeenCalledTimes(1)
    expect(createRenter.mock.calls[0][0]).toMatchObject({
      renter_type: 'individual',
      first_name: 'Affoué',
      last_name: 'Kouamé',
      salutation: 'mrs',
    })
  })

  it('omits the title when none is chosen', async () => {
    const w = mountView()
    const inputs = w.findAll('input[type="text"]')
    await inputs[0].setValue('Affoué')
    await inputs[1].setValue('Kouamé')
    await w.find('.phone-stub').setValue('+2250701020304')
    await w.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(createRenter.mock.calls[0][0]).not.toHaveProperty('salutation')
  })

  it('puts the title next to the contact person for a company renter', async () => {
    const w = mountView()
    // switch to the company type
    await w.find('[data-testid="renter-category-select"]').setValue('company')
    expect(w.find('[data-testid="renter-salutation"]').exists()).toBe(false)
    expect(w.find('[data-testid="renter-contact-salutation"]').exists()).toBe(true)

    const inputs = w.findAll('input[type="text"]')
    await inputs[0].setValue('SCI Kncig')
    await w.find('.phone-stub').setValue('+2250701020304')
    await chooseSelectOption('renter-contact-salutation', 'mr')
    await w.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(createRenter.mock.calls[0][0]).toMatchObject({
      renter_type: 'company',
      company_name: 'SCI Kncig',
      salutation: 'mr',
    })
  })
})
