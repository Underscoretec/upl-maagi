import { effectScope, nextTick, ref } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { toast } from 'vue-sonner'

import { keepOpenOnToast, useToast } from '../composables/useToast'

afterEach(() => vi.restoreAllMocks())

describe('useToast', () => {
  it('keeps problems on screen and lets successes leave', () => {
    const success = vi.spyOn(toast, 'success')
    const warning = vi.spyOn(toast, 'warning')
    const error = vi.spyOn(toast, 'error')
    useToast().success('Saved')
    useToast().warning('Partly saved')
    useToast().error('Not saved')
    expect(success).toHaveBeenCalledWith('Saved', { duration: 5000 })
    expect(warning).toHaveBeenCalledWith('Partly saved', { duration: Infinity })
    expect(error).toHaveBeenCalledWith('Not saved', { duration: Infinity })
  })

  it("follows a page's notice state and clears it when the toast goes", async () => {
    const success = vi.spyOn(toast, 'success')
    const saved = ref(false)
    const scope = effectScope()
    scope.run(() =>
      useToast().follow(
        saved,
        () => ({ message: 'Saved' }),
        () => (saved.value = false),
      ),
    )
    expect(success).not.toHaveBeenCalled()

    for (const times of [1, 2]) {
      saved.value = true
      await nextTick()
      expect(success).toHaveBeenCalledTimes(times)
      success.mock.lastCall![1]!.onAutoClose!({ id: times })
      await nextTick()
      expect(saved.value).toBe(false)
    }
    scope.stop()
  })

  it('dismisses every toast at sign-out', () => {
    const dismiss = vi.spyOn(toast, 'dismiss')
    useToast().clear()
    expect(dismiss).toHaveBeenCalledWith()
  })

  it('stops a click on a toast from closing a dialog, and nothing else', () => {
    document.body.innerHTML = '<ol data-sonner-toaster><li><button></button></li></ol><p></p>'
    const clicked = (selector: string) => {
      const event = new Event('pointerdown', { cancelable: true })
      document.querySelector(selector)!.addEventListener('pointerdown', keepOpenOnToast)
      document.querySelector(selector)!.dispatchEvent(event)
      return event.defaultPrevented
    }
    expect(clicked('button')).toBe(true)
    expect(clicked('p')).toBe(false)
    document.body.innerHTML = ''
  })
})
