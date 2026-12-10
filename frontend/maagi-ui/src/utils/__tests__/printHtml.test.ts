import { afterEach, describe, expect, it, vi } from 'vitest'
import { printHtml } from '@/utils/printHtml'

describe('printHtml', () => {
  afterEach(() => {
    document.body.innerHTML = ''
    vi.useRealTimers()
  })

  it('prints the HTML in a hidden frame that cannot run scripts, then removes it', async () => {
    vi.useFakeTimers()
    const done = printHtml('<p>Rent notice</p>')
    const frame = document.querySelector('iframe') as HTMLIFrameElement
    expect(frame).toBeTruthy()
    expect(frame.getAttribute('sandbox')).toBe('allow-same-origin allow-modals')
    expect(frame.srcdoc).toBe('<p>Rent notice</p>')

    const print = vi.fn()
    Object.defineProperty(frame, 'contentWindow', {
      value: { print, focus: vi.fn(), addEventListener: vi.fn() },
    })
    frame.onload?.(new Event('load'))
    expect(print).toHaveBeenCalledOnce()

    vi.advanceTimersByTime(60_000)
    await done
    expect(document.querySelector('iframe')).toBeNull()
  })
})
