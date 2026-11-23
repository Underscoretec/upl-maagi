/**
 * Unit tests for MagicLinkAuth component
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import MagicLinkAuth from '../MagicLinkAuth.vue'
import { useMagicLink } from '@/composables/useMagicLink'

// Mock the composable
vi.mock('@/composables/useMagicLink', () => ({
  useMagicLink: vi.fn()
}))

// Mock i18n
const mockT = (key: string) => key

describe('MagicLinkAuth', () => {
  let mockIsRequesting: any
  let mockError: any
  let mockSuccessMessage: any
  let mockRequestMagicLink: any
  let mockClearMessages: any

  beforeEach(() => {
    mockIsRequesting = ref(false)
    mockError = ref(null)
    mockSuccessMessage = ref(null)
    mockRequestMagicLink = vi.fn().mockResolvedValue(undefined)
    mockClearMessages = vi.fn()

    vi.mocked(useMagicLink).mockReturnValue({
      isRequesting: mockIsRequesting,
      error: mockError,
      successMessage: mockSuccessMessage,
      requestMagicLink: mockRequestMagicLink,
      clearMessages: mockClearMessages
    })
  })

  it('should render the component correctly', () => {
    const wrapper = mount(MagicLinkAuth, {
      global: {
        mocks: {
          $t: mockT
        }
      }
    })

    expect(wrapper.find('h2').text()).toContain('onboarding.magicLink.title')
    expect(wrapper.find('input[type="email"]').exists()).toBe(true)
    expect(wrapper.find('button[type="submit"]').exists()).toBe(true)
  })

  it('should validate email input', async () => {
    const wrapper = mount(MagicLinkAuth, {
      global: {
        mocks: {
          $t: mockT
        }
      }
    })

    const input = wrapper.find('input[type="email"]')
    const button = wrapper.find('button[type="submit"]')

    // Empty email should disable button
    expect(button.attributes('disabled')).toBe('')

    // Invalid email
    await input.setValue('invalid-email')
    expect(button.attributes('disabled')).toBe('')

    // Valid email
    await input.setValue('test@example.com')
    expect(button.attributes('disabled')).toBeUndefined()
  })

  it('should submit form with valid email', async () => {
    const wrapper = mount(MagicLinkAuth, {
      global: {
        mocks: {
          $t: mockT
        }
      }
    })

    const input = wrapper.find('input[type="email"]')
    await input.setValue('test@example.com')

    const form = wrapper.find('form')
    await form.trigger('submit.prevent')

    expect(mockRequestMagicLink).toHaveBeenCalledWith('test@example.com')
  })

  it('should display loading state during request', () => {
    mockIsRequesting.value = true

    const wrapper = mount(MagicLinkAuth, {
      global: {
        mocks: {
          $t: mockT
        }
      }
    })

    const button = wrapper.find('button[type="submit"]')
    expect(button.attributes('disabled')).toBe('')
    expect(button.attributes('aria-busy')).toBe('true')
    expect(button.text()).toContain('onboarding.magicLink.sending')
  })

  it('should display success message when provided', () => {
    mockSuccessMessage.value = 'Magic link sent successfully'

    const wrapper = mount(MagicLinkAuth, {
      global: {
        mocks: {
          $t: mockT
        }
      }
    })

    expect(wrapper.find('[role="alert"][aria-live="polite"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Magic link sent successfully')
  })

  it('should display error message when provided', () => {
    mockError.value = 'Failed to send magic link'

    const wrapper = mount(MagicLinkAuth, {
      global: {
        mocks: {
          $t: mockT
        }
      }
    })

    expect(wrapper.find('[role="alert"][aria-live="assertive"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Failed to send magic link')
  })

  it('should clear messages when email changes', async () => {
    const wrapper = mount(MagicLinkAuth, {
      global: {
        mocks: {
          $t: mockT
        }
      }
    })

    const input = wrapper.find('input[type="email"]')
    await input.setValue('test@example.com')
    await wrapper.vm.$nextTick() // Wait for watchers to execute
    await input.setValue('new@example.com')
    await wrapper.vm.$nextTick() // Wait for watchers to execute again

    expect(mockClearMessages).toHaveBeenCalled()
  })

  it('should meet accessibility requirements', () => {
    const wrapper = mount(MagicLinkAuth, {
      global: {
        mocks: {
          $t: mockT
        }
      }
    })

    const input = wrapper.find('input[type="email"]')
    expect(input.attributes('id')).toBe('email')
    expect(input.attributes('autocomplete')).toBe('email')
    expect(input.attributes('required')).toBeDefined()

    const label = wrapper.find('label[for="email"]')
    expect(label.exists()).toBe(true)
  })
})
