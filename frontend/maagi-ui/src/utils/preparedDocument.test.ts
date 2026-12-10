import { describe, it, expect, vi, afterEach } from 'vitest'
import { loadPreparedDocument } from './preparedDocument'

const preparing = Object.assign(new Error('The PDF is being prepared'), { status: 503 })

describe('loadPreparedDocument', () => {
  afterEach(() => vi.useRealTimers())

  it('asks again while the PDF is being prepared', async () => {
    vi.useFakeTimers()
    const load = vi.fn().mockRejectedValueOnce(preparing).mockResolvedValueOnce('pdf')
    const onPreparing = vi.fn()
    const result = loadPreparedDocument(load, { pollMs: 3000, onPreparing })
    await vi.advanceTimersByTimeAsync(3000)
    await expect(result).resolves.toBe('pdf')
    expect(load).toHaveBeenCalledTimes(2)
    expect(onPreparing).toHaveBeenCalledTimes(1)
  })

  it('gives up after the wait', async () => {
    vi.useFakeTimers()
    const load = vi.fn().mockRejectedValue(preparing)
    const result = loadPreparedDocument(load, { waitMs: 6000, pollMs: 3000 })
    const settled = expect(result).rejects.toBe(preparing)
    await vi.advanceTimersByTimeAsync(9000)
    await settled
  })

  it('does not retry other errors', async () => {
    const notFound = Object.assign(new Error('Not found'), { status: 404 })
    const load = vi.fn().mockRejectedValue(notFound)
    await expect(loadPreparedDocument(load)).rejects.toBe(notFound)
    expect(load).toHaveBeenCalledTimes(1)
  })
})
