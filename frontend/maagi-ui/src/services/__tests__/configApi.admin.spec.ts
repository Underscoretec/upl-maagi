import { describe, it, expect, vi, beforeEach } from 'vitest'
import { configApi } from '../configApi'

// Covers the platform + country admin methods added for the control-plane
// Configuration surface (regulatory L1 cutover). The self-service methods are
// exercised elsewhere; here we pin the wire mapping (snake_case ↔ camelCase),
// the set/clear semantics (value omitted = clear), and URL shapes.

vi.mock('@/services/apiClient', () => ({
  apiClient: { get: vi.fn(), patch: vi.fn(), post: vi.fn() },
  handleApiResponse: vi.fn(),
}))

describe('configApi — platform defaults (admin)', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>
  let handleApiResponseMock: ReturnType<typeof vi.fn>

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('@/services/apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
    handleApiResponseMock = mod.handleApiResponse as ReturnType<typeof vi.fn>
  })

  it('getPlatform maps knobs + baseline header', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      layer: 'platform',
      count: 2,
      knobs: [
        { key: 'localization.default_currency', type: 'string', group: 'financial', value: 'XOF', origin: 'inherited' },
        { key: 'billing.late_fee.enabled', type: 'bool', group: 'financial', value: true, origin: 'override', impact: 'high' },
      ],
      baseline_version: 7,
      baseline_fingerprint: 'abc123',
      baseline_matches_recorded: false,
    })

    const out = await configApi.getPlatform()

    expect(apiClientMock.get).toHaveBeenCalledWith('/admin/config/platform')
    expect(out.knobs).toHaveLength(2)
    expect(out.knobs[0]).toMatchObject({ key: 'localization.default_currency', origin: 'inherited', value: 'XOF' })
    expect(out.knobs[1]).toMatchObject({ origin: 'override', impact: 'high' })
    expect(out.baselineVersion).toBe(7)
    expect(out.baselineFingerprint).toBe('abc123')
    expect(out.baselineMatchesRecorded).toBe(false)
  })

  it('getPlatform tolerates a missing knobs array', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({ layer: 'platform', count: 0 })
    const out = await configApi.getPlatform()
    expect(out.knobs).toEqual([])
  })

  it('setPlatformOverride sends key + typed value + reason', async () => {
    apiClientMock.patch.mockResolvedValue({})
    await configApi.setPlatformOverride('billing.late_fee.enabled', true, 'enable late fees')
    const [url, body] = apiClientMock.patch.mock.calls[0]
    expect(url).toBe('/admin/config/platform')
    expect(body).toEqual({ key: 'billing.late_fee.enabled', value: true, reason: 'enable late fees' })
  })

  it('clearPlatformOverride omits value (clear semantics)', async () => {
    apiClientMock.patch.mockResolvedValue({})
    await configApi.clearPlatformOverride('billing.late_fee.enabled')
    const [url, body] = apiClientMock.patch.mock.calls[0]
    expect(url).toBe('/admin/config/platform')
    expect(body).toEqual({ key: 'billing.late_fee.enabled', reason: undefined })
    expect('value' in body).toBe(false)
  })
})

describe('configApi — country profiles (admin)', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>
  let handleApiResponseMock: ReturnType<typeof vi.fn>

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('@/services/apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
    handleApiResponseMock = mod.handleApiResponse as ReturnType<typeof vi.fn>
  })

  it('listCountries maps the pack summaries', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      count: 2,
      countries: [
        { profile_id: 'CI', name: 'CI', region: 'west_africa', countries: ['CI'], is_active: true, sets: ['payment_profile', 'fee_catalog'] },
        { profile_id: 'west_africa', name: 'west_africa', region: 'west_africa', countries: ['CI', 'SN'], is_active: true, sets: [] },
      ],
    })

    const out = await configApi.listCountries()
    expect(apiClientMock.get).toHaveBeenCalledWith('/admin/config/countries')
    expect(out).toHaveLength(2)
    expect(out[0]).toMatchObject({ profileId: 'CI', isActive: true, sets: ['payment_profile', 'fee_catalog'] })
    expect(out[1].countries).toEqual(['CI', 'SN'])
  })

  it('getCountryRaw maps the raw profile incl. null config → {}', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      country_code: 'CI', region: 'west_africa', currency: 'XOF', legal_system: 'civil', language: 'fr',
      version: 4, config: { defaults: { currency: 'XOF' }, tax: { vat: 18 } },
    })

    const out = await configApi.getCountryRaw('CI')
    expect(apiClientMock.get).toHaveBeenCalledWith('/admin/config/countries/CI/raw')
    expect(out).toMatchObject({ countryCode: 'CI', currency: 'XOF', legalSystem: 'civil', language: 'fr', version: 4 })
    expect(out.config.tax).toEqual({ vat: 18 })
  })

  it('getCountryRaw coalesces a null config to an empty object', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({ country_code: 'CI', region: 'west_africa', version: 1, config: null })
    const out = await configApi.getCountryRaw('CI')
    expect(out.config).toEqual({})
  })

  it('setCountrySection sends section + value + reason', async () => {
    apiClientMock.patch.mockResolvedValue({})
    await configApi.setCountrySection('CI', 'tax', { vat: 18 }, 'set VAT')
    const [url, body] = apiClientMock.patch.mock.calls[0]
    expect(url).toBe('/admin/config/countries/CI')
    expect(body).toEqual({ section: 'tax', value: { vat: 18 }, reason: 'set VAT' })
  })

  it('clearCountrySection omits value', async () => {
    apiClientMock.patch.mockResolvedValue({})
    await configApi.clearCountrySection('CI', 'tax')
    const [url, body] = apiClientMock.patch.mock.calls[0]
    expect(url).toBe('/admin/config/countries/CI')
    expect(body).toEqual({ section: 'tax', reason: undefined })
    expect('value' in body).toBe(false)
  })

  it('getCountryHistory maps versions newest-first wire', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      country: 'CI', count: 1,
      versions: [
        { version: 2, change_kind: 'rollback', reason: 'oops', changed_by: 'u-1', rolled_back_from: 1, created_at: '2026-11-01T00:00:00Z' },
      ],
    })

    const out = await configApi.getCountryHistory('CI')
    expect(apiClientMock.get).toHaveBeenCalledWith('/admin/config/countries/CI/history')
    expect(out[0]).toMatchObject({ version: 2, changeKind: 'rollback', changedBy: 'u-1', rolledBackFrom: 1 })
  })

  it('rollbackCountry posts to_version + reason', async () => {
    apiClientMock.post.mockResolvedValue({})
    await configApi.rollbackCountry('CI', 1, 'restore')
    const [url, body] = apiClientMock.post.mock.calls[0]
    expect(url).toBe('/admin/config/countries/CI/rollback')
    expect(body).toEqual({ to_version: 1, reason: 'restore' })
  })

  it('encodes the country code in the URL', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({ country_code: 'a/b', region: '', version: 1, config: {} })
    await configApi.getCountryRaw('a/b')
    expect(apiClientMock.get).toHaveBeenCalledWith('/admin/config/countries/a%2Fb/raw')
  })

  it('previewCountryFirstInvoice: rules-only omits rent + maps the wire shape', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      billing_role: 'first', scope: 'country', lease_type: 'residential', rules_only: true,
      monthly_rent_minor: 0, currency: 'XOF', deposit_months: 2, prepaid_months: 0,
      profile_rules: [{ name: 'due_day', value: 5, level: 'country' }],
      fee_rules: [{ code: 'agency_fee', kind: 'fixed', amount: '50000', level: 'country', in_fee_codes: true, applied: false }],
      lines: [], total_minor: 0,
    })

    const out = await configApi.previewCountryFirstInvoice('CI', { leaseType: 'residential' })
    const [url] = apiClientMock.get.mock.calls[0]
    expect(url).toBe('/admin/config/countries/CI/first-invoice?lease_type=residential')
    expect(out).toMatchObject({ scope: 'country', rulesOnly: true, depositMonths: 2 })
    expect(out.profileRules[0]).toEqual({ name: 'due_day', value: 5, level: 'country' })
    expect(out.feeRules[0]).toMatchObject({ code: 'agency_fee', inFeeCodes: true, applied: false })
  })

  it('previewCountryFirstInvoice: includes a positive rent + maps computed lines', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      scope: 'country', rules_only: false, currency: 'XOF',
      profile_rules: [], fee_rules: [],
      lines: [{ code: 'deposit', description: 'Deposit', kind: 'deposit', quantity: 2, unit_price_minor: 150000, total_minor: 300000 }],
      total_minor: 300000,
    })

    const out = await configApi.previewCountryFirstInvoice('CI', { rent: 150000, currency: 'XOF' })
    const [url] = apiClientMock.get.mock.calls[0]
    expect(url).toContain('rent=150000')
    expect(url).toContain('currency=XOF')
    expect(out.totalMinor).toBe(300000)
    expect(out.lines[0]).toMatchObject({ code: 'deposit', quantity: 2, unitPriceMinor: 150000, totalMinor: 300000 })
  })

  it('previewCountryFirstInvoice: drops a non-positive rent (rules-only)', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({ scope: 'country', rules_only: true, profile_rules: [], fee_rules: [], lines: [] })
    await configApi.previewCountryFirstInvoice('CI', { rent: 0 })
    const [url] = apiClientMock.get.mock.calls[0]
    expect(url).toBe('/admin/config/countries/CI/first-invoice')
  })
})
