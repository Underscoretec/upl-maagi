import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key }),
}))

import ChangeReasonDialog from '../ChangeReasonDialog.vue'
import { requestChangeReason } from '@/composables/useChangeReason'

function q<T extends Element>(sel: string): T | null {
  return document.body.querySelector<T>(sel)
}

async function open(request = {}) {
  const wrapper = mount(ChangeReasonDialog, { attachTo: document.body })
  const result = requestChangeReason(request)
  await flushPromises()
  return { wrapper, result }
}

afterEach(() => {
  document.body.innerHTML = ''
})

describe('ChangeReasonDialog', () => {
  it('disables Confirm until the reason has at least 5 non-blank characters', async () => {
    const { wrapper, result } = await open({ summary: 'Update the fee catalog' })
    const confirm = q<HTMLButtonElement>('[data-testid="reason-confirm"]')!
    const textarea = q<HTMLTextAreaElement>('textarea')!
    expect(q('[data-testid="reason-summary"]')?.textContent).toContain('Update the fee catalog')
    expect(confirm.disabled).toBe(true)

    textarea.value = '    ab   '
    textarea.dispatchEvent(new Event('input'))
    await flushPromises()
    expect(confirm.disabled).toBe(true)

    textarea.value = 'Agency policy changed'
    textarea.dispatchEvent(new Event('input'))
    await flushPromises()
    expect(confirm.disabled).toBe(false)

    confirm.click()
    await expect(result).resolves.toBe('Agency policy changed')
    wrapper.unmount()
  })

  it('caps the text area at 500 characters', async () => {
    const { wrapper, result } = await open()
    expect(q<HTMLTextAreaElement>('textarea')!.maxLength).toBe(500)
    q<HTMLButtonElement>('[data-testid="reason-cancel"]')!.click()
    await result
    wrapper.unmount()
  })

  it('cancel aborts: the promise resolves null', async () => {
    const { wrapper, result } = await open()
    q<HTMLButtonElement>('[data-testid="reason-cancel"]')!.click()
    await expect(result).resolves.toBeNull()
    wrapper.unmount()
  })

  it('warns that a reset reverts to the inherited value', async () => {
    const { wrapper, result } = await open({ kind: 'reset' })
    expect(q('[data-testid="reason-inherit-note"]')).not.toBeNull()
    q<HTMLButtonElement>('[data-testid="reason-cancel"]')!.click()
    await result
    wrapper.unmount()
  })

  it('does not show the inherited-value note for a plain save', async () => {
    const { wrapper, result } = await open({ kind: 'save' })
    expect(q('[data-testid="reason-inherit-note"]')).toBeNull()
    q<HTMLButtonElement>('[data-testid="reason-cancel"]')!.click()
    await result
    wrapper.unmount()
  })
})
