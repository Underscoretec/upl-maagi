/** "Show" reads the full numbers from the server (which records it); "Hide" masks them again locally. */
import { describe, it, expect, vi, beforeEach } from 'vitest'

const api = vi.hoisted(() => ({ getDetails: vi.fn() }))
vi.mock('@/services/paymentDestinationApi', () => ({ paymentDestinationApi: api }))

import { useAccountReveal } from '../useAccountReveal'

describe('useAccountReveal', () => {
  beforeEach(() => { api.getDetails.mockReset() })

  it('shows an account in full on demand and hides it without asking the server', async () => {
    api.getDetails.mockResolvedValue({ account_number: '003395090008' })
    const r = useAccountReveal()
    expect(r.isRevealed('a1')).toBe(false)

    await r.toggle('a1')
    expect(api.getDetails).toHaveBeenCalledWith('a1')
    expect(r.isRevealed('a1')).toBe(true)
    expect(r.revealed.a1.account_number).toBe('003395090008')

    await r.toggle('a1')
    expect(r.isRevealed('a1')).toBe(false)
    expect(api.getDetails).toHaveBeenCalledTimes(1)
  })

  it('keeps the account masked when the server refuses', async () => {
    api.getDetails.mockRejectedValue(new Error('403'))
    const r = useAccountReveal()
    expect(await r.show('a1')).toBe(false)
    expect(r.isRevealed('a1')).toBe(false)
    expect(r.failedId.value).toBe('a1')
  })
})
