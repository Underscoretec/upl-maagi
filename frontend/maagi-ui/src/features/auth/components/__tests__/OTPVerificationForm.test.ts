/**
 * OTPVerificationForm — phone sign-in after a correct code.
 *
 * Pins: a phone shared by several accounts shows the choice (name, agency,
 * role) and opens the chosen account with the code already entered; a correct
 * code that opens no account says why in the reader's language.
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount } from '@vue/test-utils'

import en from '@/locales/enhanced/en/auth.json'

const verifyOTP = vi.fn()

vi.mock('@/services/otp.service', () => ({
  otpService: {
    sendOTP: vi.fn().mockResolvedValue({}),
    verifyOTP: (...args: unknown[]) => verifyOTP(...args),
    resendOTP: vi.fn(),
    getExpiryRemaining: () => 300,
    getResendCooldownRemaining: () => 60,
    clearSession: vi.fn()
  }
}))

vi.mock('@/services/authDiscovery.service', () => ({
  authDiscoveryService: { formatPhoneNumber: (p: string) => p }
}))

import OTPVerificationForm from '../OTPVerificationForm.vue'

const accounts = [
  { user_id: 'u-fouad', first_name: 'Fouad', last_name: 'Bittar', tenant_id: 't1', tenant_name: 'KCRA Homes', user_role: 'Renter', user_role_slug: 'renter' },
  { user_id: 'u-fadi', first_name: 'Fadi', last_name: 'Bittar', tenant_id: 't1', tenant_name: 'KCRA Homes', user_role: 'Renter', user_role_slug: 'renter' }
]

async function mountAndEnterCode() {
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { auth: en } } })
  const wrapper = mount(OTPVerificationForm, {
    props: { phoneNumber: '+2250707070909' },
    global: { plugins: [i18n] }
  })
  await flushPromises()
  const inputs = wrapper.findAll('input')
  for (const [i, digit] of '443463'.split('').entries()) {
    await inputs[i].setValue(digit)
  }
  await flushPromises()
  return wrapper
}

describe('OTPVerificationForm', () => {
  beforeEach(() => {
    verifyOTP.mockReset()
  })

  it('lets the person choose among accounts sharing the phone, then opens the chosen one', async () => {
    verifyOTP
      .mockResolvedValueOnce({ success: false, accounts })
      .mockResolvedValueOnce({ success: true, user: { id: 'u-fadi' }, accessToken: 'tok' })

    const wrapper = await mountAndEnterCode()

    const choice = wrapper.find('[data-testid="otp-account-choice"]')
    expect(choice.exists()).toBe(true)
    expect(choice.text()).toContain('Choose an account')
    expect(wrapper.find('[data-testid="otp-account-u-fadi"]').text()).toContain('Fadi Bittar')
    expect(wrapper.find('[data-testid="otp-account-u-fadi"]').text()).toContain('KCRA Homes · Renter')

    await wrapper.find('[data-testid="otp-account-u-fadi"]').trigger('click')
    await flushPromises()

    expect(verifyOTP).toHaveBeenLastCalledWith('443463', 'u-fadi')
    expect(wrapper.emitted('verified')?.[0]?.[0]).toMatchObject({ success: true, user: { id: 'u-fadi' } })
  })

  it('says why a correct code opens no account', async () => {
    verifyOTP.mockResolvedValueOnce({ success: false, errorCode: 'no_account_for_phone', message: 'No account uses this phone number.' })

    const wrapper = await mountAndEnterCode()

    expect(wrapper.find('[data-testid="otp-account-choice"]').exists()).toBe(false)
    expect(wrapper.text()).toContain(en.otp.errors.no_account_for_phone)
    expect(wrapper.emitted('verified')).toBeUndefined()
  })
})
