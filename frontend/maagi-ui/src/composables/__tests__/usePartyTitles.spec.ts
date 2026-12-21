import { describe, it, expect, vi, beforeEach } from 'vitest'

const getEffective = vi.fn()
vi.mock('@/services/configApi', () => ({ configApi: { getEffective: (...a: unknown[]) => getEffective(...a) } }))

import { loadPartyTitles, refreshPartyTitles, resetPartyTitlesCache } from '../usePartyTitles'
import { partyTitlesShown, setPartyTitlesShown } from '@/utils/partyName'

describe('usePartyTitles', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetPartyTitlesCache()
    setPartyTitlesShown(true)
  })

  it('switches titles off when the agency turned them off, loading once', async () => {
    getEffective.mockResolvedValue({ knobs: [{ key: 'localization.party_titles', value: false }] })
    await loadPartyTitles()
    await loadPartyTitles()
    expect(partyTitlesShown.value).toBe(false)
    expect(getEffective).toHaveBeenCalledTimes(1)
  })

  it('keeps titles shown when the value is missing or the read fails', async () => {
    getEffective.mockResolvedValue({ knobs: [] })
    await loadPartyTitles()
    expect(partyTitlesShown.value).toBe(true)
    getEffective.mockRejectedValue(new Error('x'))
    await refreshPartyTitles()
    expect(partyTitlesShown.value).toBe(true)
  })

  it('refresh reads the new value', async () => {
    getEffective.mockResolvedValue({ knobs: [{ key: 'localization.party_titles', value: false }] })
    await loadPartyTitles()
    getEffective.mockResolvedValue({ knobs: [{ key: 'localization.party_titles', value: true }] })
    await refreshPartyTitles()
    expect(partyTitlesShown.value).toBe(true)
  })
})
