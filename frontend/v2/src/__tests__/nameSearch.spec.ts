import { afterEach, describe, expect, it, vi } from 'vitest'

import { isNameSearch, listProspects, matchesName } from '@/features/prospects/api'
import { api } from '@/lib/api'

afterEach(() => vi.restoreAllMocks())

const person = (n: number, first_name = 'Awa', last_name = 'Koné') => ({
  id: `p${n}`,
  first_name,
  last_name,
  email: `p${n}@example.com`,
})

describe('prospect name search', () => {
  it('leaves emails and phone numbers to the server', () => {
    expect(isNameSearch('awa@example.com')).toBe(false)
    expect(isNameSearch('+225 07 00')).toBe(false)
    expect(isNameSearch('   ')).toBe(false)
    expect(isNameSearch('Koné')).toBe(true)
  })

  it('matches every word in any order, without accents', () => {
    expect(matchesName(person(1), 'kone awa')).toBe(true)
    expect(matchesName(person(1), 'awa yao')).toBe(false)
  })

  it('reads every page of the other filters and pages the matches', async () => {
    const first = Array.from({ length: 100 }, (_, i) => person(i, 'Yao', 'Brou'))
    first[0] = person(0)
    const get = vi
      .spyOn(api, 'get')
      .mockResolvedValueOnce({ prospects: first })
      .mockResolvedValueOnce({ prospects: [person(101)] })
    const result = await listProspects({ page: 1, search: 'awa', status: 'approved' })
    expect(get).toHaveBeenCalledTimes(2)
    expect(get.mock.calls[1]![1]).toMatchObject({ query: { page: 2, status: 'approved' } })
    expect(result).toMatchObject({ total: 2, hasNext: false, truncated: false })
  })

  it('stops after ten pages and says so', async () => {
    const full = Array.from({ length: 100 }, (_, i) => person(i))
    const get = vi.spyOn(api, 'get').mockResolvedValue({ prospects: full })
    const result = await listProspects({ page: 1, search: 'awa' })
    expect(get).toHaveBeenCalledTimes(10)
    expect(result.truncated).toBe(true)
    expect(result.hasNext).toBe(true)
  })
})
