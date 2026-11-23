import { describe, it, expect, vi, beforeEach } from 'vitest'
import { accountingSettingsApi } from '../accountingSettingsApi'

vi.mock('../apiClient', () => ({
  apiClient: {
    get: vi.fn(),
    patch: vi.fn(),
  },
  handleApiResponse: vi.fn(),
}))

describe('accountingSettingsApi', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>
  let handleApiResponseMock: ReturnType<typeof vi.fn>

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('../apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
    handleApiResponseMock = mod.handleApiResponse as ReturnType<typeof vi.fn>
  })

  // ── getAccountingSettings ──────────────────────────────────────────────────

  describe('getAccountingSettings', () => {
    it('reads owner_statement_attribution_mode from tenant settings', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({
        settings: { accounting: { owner_statement_attribution_mode: 'deposit' } }
      })

      const result = await accountingSettingsApi.getAccountingSettings()

      expect(apiClientMock.get).toHaveBeenCalledWith('/tenants/current')
      expect(result.attributionMode).toBe('deposit')
    })

    it('defaults to clearance when settings.accounting is absent', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ settings: {} })

      const result = await accountingSettingsApi.getAccountingSettings()

      expect(result.attributionMode).toBe('clearance')
    })

    it('defaults to clearance when settings is absent', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({})

      const result = await accountingSettingsApi.getAccountingSettings()

      expect(result.attributionMode).toBe('clearance')
    })

    it('defaults to clearance for an unknown raw value', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({
        settings: { accounting: { owner_statement_attribution_mode: 'unexpected_value' } }
      })

      const result = await accountingSettingsApi.getAccountingSettings()

      expect(result.attributionMode).toBe('clearance')
    })
  })

  // ── updateAccountingSettings ──────────────────────────────────────────────

  describe('updateAccountingSettings', () => {
    it('sends snake_case attribution_mode in the request body', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({
        accounting: { attribution_mode: 'deposit' }
      })

      await accountingSettingsApi.updateAccountingSettings('deposit')

      const [url, body] = apiClientMock.patch.mock.calls[0]
      expect(url).toBe('/settings/accounting-settings')
      expect(body).toEqual({ attribution_mode: 'deposit' })
      expect(body).not.toHaveProperty('attributionMode')
    })

    it('returns camelCase attributionMode from the response', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({
        accounting: { attribution_mode: 'clearance' }
      })

      const result = await accountingSettingsApi.updateAccountingSettings('clearance')

      expect(result.attributionMode).toBe('clearance')
    })

    it('propagates errors from handleApiResponse so callers can read the error code', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockImplementation(() => {
        const err = new Error('TENANT_INVALID_ATTRIBUTION_MODE') as any
        err.code = 'TENANT_INVALID_ATTRIBUTION_MODE'
        throw err
      })

      await expect(accountingSettingsApi.updateAccountingSettings('deposit')).rejects.toMatchObject({
        code: 'TENANT_INVALID_ATTRIBUTION_MODE'
      })
    })
  })
})
