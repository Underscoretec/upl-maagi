import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref, nextTick } from 'vue'
import { mount } from '@vue/test-utils'
import { defineComponent } from 'vue'

const previewFirstInvoice = vi.fn()
vi.mock('@/services/configApi', () => ({
  configApi: { previewFirstInvoice: (...a: unknown[]) => previewFirstInvoice(...a) },
}))

import { useLeaseProformaPreview } from '../useLeaseProformaPreview'
import type { PreviewOptions } from '../createLeaseTerms'

const opts = (rent: number): PreviewOptions => ({
  rent,
  currency: 'XOF',
  leaseType: 'residential',
  depositMonths: 2,
  prepaidMonths: 2,
})

function setup(initial: PreviewOptions | null) {
  const options = ref<PreviewOptions | null>(initial)
  let api!: ReturnType<typeof useLeaseProformaPreview>
  mount(
    defineComponent({
      setup() {
        api = useLeaseProformaPreview(options, 300)
        return () => null
      },
    }),
  )
  return { options, api }
}

describe('useLeaseProformaPreview', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    previewFirstInvoice.mockReset()
    previewFirstInvoice.mockResolvedValue({ totalMinor: 1, lines: [] })
  })
  afterEach(() => vi.useRealTimers())

  it('debounces rapid changes into one call', async () => {
    const { options, api } = setup(opts(100000))
    options.value = opts(110000)
    await nextTick()
    options.value = opts(120000)
    await nextTick()
    await vi.advanceTimersByTimeAsync(299)
    expect(previewFirstInvoice).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(2)
    expect(previewFirstInvoice).toHaveBeenCalledTimes(1)
    expect(previewFirstInvoice.mock.calls[0][0].rent).toBe(120000)
    expect(api.preview.value).toEqual({ totalMinor: 1, lines: [] })
  })

  it('does not call the backend without a rent', async () => {
    setup(opts(0))
    await vi.advanceTimersByTimeAsync(400)
    expect(previewFirstInvoice).not.toHaveBeenCalled()
  })

  it('flags a failed preview', async () => {
    previewFirstInvoice.mockRejectedValue(new Error('boom'))
    const { api } = setup(opts(100000))
    await vi.advanceTimersByTimeAsync(400)
    expect(api.failed.value).toBe(true)
    expect(api.preview.value).toBeNull()
  })
})
