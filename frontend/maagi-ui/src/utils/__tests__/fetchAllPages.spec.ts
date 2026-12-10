import { describe, it, expect, vi } from 'vitest'
import { fetchAllPages } from '../fetchAllPages'

describe('fetchAllPages', () => {
  it('pages until it has the total', async () => {
    const data = Array.from({ length: 237 }, (_, i) => i)
    const fetchPage = vi.fn(async (page: number, size: number) => ({ items: data.slice((page - 1) * size, page * size), total: data.length }))
    const all = await fetchAllPages(fetchPage)
    expect(all).toHaveLength(237)
    expect(fetchPage).toHaveBeenCalledTimes(3)
    expect(fetchPage).toHaveBeenNthCalledWith(1, 1, 100)
  })

  it('stops on an empty page even if the total is off', async () => {
    const fetchPage = vi.fn(async (page: number) => ({ items: page === 1 ? [1, 2] : [], total: 10 }))
    expect(await fetchAllPages(fetchPage)).toEqual([1, 2])
    expect(fetchPage).toHaveBeenCalledTimes(2)
  })

  it('never loops past maxPages', async () => {
    const fetchPage = vi.fn(async () => ({ items: [1], total: Number.MAX_SAFE_INTEGER }))
    await fetchAllPages(fetchPage, 1, 5)
    expect(fetchPage).toHaveBeenCalledTimes(5)
  })
})
