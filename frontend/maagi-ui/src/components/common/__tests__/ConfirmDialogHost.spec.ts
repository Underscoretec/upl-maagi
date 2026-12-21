import { describe, it, expect, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enCommon from '@/locales/enhanced/en/common.json'
import ConfirmDialogHost from '../ConfirmDialogHost.vue'
import { confirmDialog, promptDialog, resolveDialog } from '@/composables/useConfirmDialog'

function mountHost() {
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { common: enCommon } } })
  return mount(ConfirmDialogHost, { global: { plugins: [i18n], stubs: { Teleport: true } } })
}

describe('ConfirmDialogHost', () => {
  afterEach(() => resolveDialog(null))

  it('asks, and resolves true on confirm', async () => {
    const wrapper = mountHost()
    const answer = confirmDialog({ message: 'Delete the BHCI account?', tone: 'danger' })
    await flushPromises()
    expect(wrapper.find('[data-testid="confirm-dialog"]').text()).toContain('Delete the BHCI account?')
    expect(wrapper.find('[data-testid="confirm-dialog-confirm"]').text()).toBe('Delete')
    expect(wrapper.find('[data-testid="confirm-dialog-confirm"]').classes()).toContain('btn-danger')
    await wrapper.find('form').trigger('submit')
    expect(await answer).toBe(true)
    await flushPromises()
    expect(wrapper.find('[data-testid="confirm-dialog"]').exists()).toBe(false)
  })

  it('resolves false on cancel', async () => {
    const wrapper = mountHost()
    const answer = confirmDialog({ message: 'Reset branding?' })
    await flushPromises()
    expect(wrapper.find('[data-testid="confirm-dialog-confirm"]').text()).toBe('Confirm')
    await wrapper.find('[data-testid="confirm-dialog-cancel"]').trigger('click')
    expect(await answer).toBe(false)
  })

  it('prompts for text, and needs an answer', async () => {
    const wrapper = mountHost()
    const answer = promptDialog({ message: 'Your full name', confirmLabel: 'Sign' })
    await flushPromises()
    const ok = wrapper.find('[data-testid="confirm-dialog-confirm"]')
    expect(ok.attributes('disabled')).toBeDefined()
    await wrapper.find('[data-testid="confirm-dialog-input"]').setValue('  Aya Koné ')
    await wrapper.find('form').trigger('submit')
    expect(await answer).toBe('Aya Koné')
  })

  it('a new question cancels the one still open', async () => {
    mountHost()
    const first = confirmDialog({ message: 'First?' })
    const second = confirmDialog({ message: 'Second?' })
    expect(await first).toBe(false)
    resolveDialog('')
    expect(await second).toBe(true)
  })
})
