import { describe, it, expect, vi, beforeEach } from 'vitest'
import { generationScheduleApi } from '../generationScheduleApi'

vi.mock('../apiClient', () => ({
  apiClient: {
    get: vi.fn(),
    patch: vi.fn(),
    post: vi.fn(),
  },
  handleApiResponse: vi.fn(),
}))

describe('generationScheduleApi', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>
  let handleApiResponseMock: ReturnType<typeof vi.fn>

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('../apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
    handleApiResponseMock = mod.handleApiResponse as ReturnType<typeof vi.fn>
  })

  describe('get', () => {
    it('maps snake_case DTOs to camelCase for both knobs', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({
        renter_generation_schedule: { mode: 'absolute', absolute_day: 25 },
        owner_generation_schedule: { mode: 'relative', lead_days: 10 },
      })

      const result = await generationScheduleApi.get()

      expect(apiClientMock.get).toHaveBeenCalledWith('/settings/generation-schedules')
      expect(result.renter).toEqual({ mode: 'absolute', absoluteDay: 25, leadDays: undefined })
      expect(result.owner).toEqual({ mode: 'relative', absoluteDay: undefined, leadDays: 10 })
    })

    it('coerces an unknown mode to absolute', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({
        renter_generation_schedule: { mode: 'weekly' },
        owner_generation_schedule: { mode: 'absolute', absolute_day: 28 },
      })

      const result = await generationScheduleApi.get()
      expect(result.renter.mode).toBe('absolute')
    })
  })

  describe('update', () => {
    it('sends only the supplied knobs, mode-appropriate snake_case fields', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({
        renter_generation_schedule: { mode: 'absolute', absolute_day: 25 },
        owner_generation_schedule: { mode: 'absolute', absolute_day: 28 },
      })

      await generationScheduleApi.update({ renter: { mode: 'absolute', absoluteDay: 25 } })

      const [url, body] = apiClientMock.patch.mock.calls[0]
      expect(url).toBe('/settings/generation-schedules')
      expect(body).toEqual({ renter_generation_schedule: { mode: 'absolute', absolute_day: 25 } })
      expect(body).not.toHaveProperty('owner_generation_schedule')
      expect(body.renter_generation_schedule).not.toHaveProperty('lead_days')
    })

    it('emits lead_days (not absolute_day) for relative mode', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({
        renter_generation_schedule: { mode: 'absolute', absolute_day: 25 },
        owner_generation_schedule: { mode: 'relative', lead_days: 7 },
      })

      await generationScheduleApi.update({ owner: { mode: 'relative', leadDays: 7 } })

      const [, body] = apiClientMock.patch.mock.calls[0]
      expect(body.owner_generation_schedule).toEqual({ mode: 'relative', lead_days: 7 })
      expect(body.owner_generation_schedule).not.toHaveProperty('absolute_day')
    })
  })

  describe('run', () => {
    it('posts the period (all renters) and maps the result', async () => {
      apiClientMock.post.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ period: '2026-10', generated: 3, skipped: 1, errored: 0 })

      const res = await generationScheduleApi.run('2026-10')

      const [url, body] = apiClientMock.post.mock.calls[0]
      expect(url).toBe('/invoices/runs')
      expect(body).toEqual({ period: '2026-10' })
      expect(body).not.toHaveProperty('renter_id')
      expect(res).toEqual({ period: '2026-10', generated: 3, skipped: 1, errored: 0 })
    })

    it('includes renter_id for a single-renter run', async () => {
      apiClientMock.post.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ period: '2026-10', generated: 1, skipped: 0, errored: 0 })

      await generationScheduleApi.run('2026-10', 'renter-123')

      const [, body] = apiClientMock.post.mock.calls[0]
      expect(body).toEqual({ period: '2026-10', renter_id: 'renter-123' })
    })
  })
})
