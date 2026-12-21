import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

const { get, toast } = vi.hoisted(() => ({ get: vi.fn(), toast: { success: vi.fn(), error: vi.fn() } }))
vi.mock('@/services/apiClient', () => ({
  createApiClient: () => ({ get }),
  handleApiResponse: (r: { data: { data: unknown } }) => r.data.data,
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => toast }))
vi.mock('@/i18n/enhancedI18n', () => ({ translate: (key: string) => key }))
vi.mock('@/utils/apiErrorMessage', () => ({ apiErrorMessage: (_e: unknown, _t: unknown, k: string) => k }))

import {
  DocumentRenderFailedError,
  DocumentStillPreparingError,
  resetDocumentRenderWatches,
  waitForDocumentReady,
} from '@/services/documentRender'

function revisions(...revs: Array<{ revision: number; status: string; failure_code?: string }>) {
  return { data: { data: { revisions: revs } } }
}

describe('waitForDocumentReady', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    get.mockReset()
    toast.success.mockReset()
    toast.error.mockReset()
    resetDocumentRenderWatches()
  })
  afterEach(() => {
    resetDocumentRenderWatches()
    vi.useRealTimers()
  })

  it('resolves once the revision is ready', async () => {
    get.mockResolvedValueOnce(revisions({ revision: 2, status: 'rendering' }))
    get.mockResolvedValueOnce(revisions({ revision: 2, status: 'ready' }))
    const done = waitForDocumentReady({ documentId: 'd1', revision: 2 })
    await vi.advanceTimersByTimeAsync(3000)
    await vi.advanceTimersByTimeAsync(3000)
    await expect(done).resolves.toBeUndefined()
    expect(get).toHaveBeenCalledWith('/documents/d1/revisions')
  })

  it('rejects with the failure code when the render failed', async () => {
    get.mockResolvedValue(revisions({ revision: 1, status: 'failed', failure_code: 'render_template_error' }))
    const done = waitForDocumentReady({ documentId: 'd1', revision: 1 })
    const assertion = expect(done).rejects.toEqual(new DocumentRenderFailedError('render_template_error'))
    await vi.advanceTimersByTimeAsync(3000)
    await assertion
  })

  it('stops the screen waiting after its timeout, then tells the user by toast', async () => {
    get.mockResolvedValue(revisions({ revision: 1, status: 'rendering' }))
    const done = waitForDocumentReady({ documentId: 'd1', documentNumber: 'AV-1', revision: 1 }, 5000)
    const assertion = expect(done).rejects.toBeInstanceOf(DocumentStillPreparingError)
    await vi.advanceTimersByTimeAsync(5000)
    await assertion
    expect(toast.success).not.toHaveBeenCalled()

    get.mockResolvedValue(revisions({ revision: 1, status: 'ready' }))
    await vi.advanceTimersByTimeAsync(3000)
    expect(toast.success).toHaveBeenCalledTimes(1)
    expect(toast.success.mock.calls[0][2].action.label).toBe('documents.rendering.download')
  })

  it('waits for the latest revision when the revision is unknown', async () => {
    get.mockResolvedValue(revisions({ revision: 3, status: 'ready' }, { revision: 2, status: 'failed' }))
    const done = waitForDocumentReady({ documentId: 'd1' })
    await vi.advanceTimersByTimeAsync(3000)
    await expect(done).resolves.toBeUndefined()
  })
})
