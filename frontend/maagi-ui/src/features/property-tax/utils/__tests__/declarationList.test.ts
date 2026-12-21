import { describe, it, expect, vi } from 'vitest'

const mockGet = vi.fn()
vi.mock('@/services/apiClient', async () => {
  const actual = await vi.importActual<typeof import('@/services/apiClient')>('@/services/apiClient')
  return {
    createApiClient: () => ({ get: mockGet, post: vi.fn(), patch: vi.fn(), delete: vi.fn() }),
    handleApiResponse: (response: { data: { data: unknown } }) => response.data.data,
    buildQueryParams: actual.buildQueryParams
  }
})
vi.mock('@/utils/currency', () => ({ getDefaultCurrency: () => 'XOF' }))

const { declarationListParams, mapTaxDeclaration, propertyTaxApi } = await import('@/services/propertyTaxApi')

describe('declarationListParams', () => {
  it('maps the screen query to snake_case and leaves empty filters out', () => {
    expect(declarationListParams({ year: 2026, page: 2, pageSize: 20, search: '  ', status: '', quarter: '', taxCenter: '', legalStatus: '' }))
      .toEqual({ year: 2026, page: 2, page_size: 20, search: undefined, status: undefined, quarter: undefined, tax_center: undefined, legal_status: undefined, owner_code: undefined })
    expect(declarationListParams({ year: 2025, page: 1, pageSize: 50, search: ' Kouamé ', status: 'overdue', quarter: 3, taxCenter: 'Plateau', legalStatus: 'none', ownerCode: 'OWN-A' }))
      .toEqual({ year: 2025, page: 1, page_size: 50, search: 'Kouamé', status: 'overdue', quarter: '3', tax_center: 'Plateau', legal_status: 'none', owner_code: 'OWN-A' })
  })
})

describe('mapTaxDeclaration', () => {
  it('reads the API fields the screen needs', () => {
    const d = mapTaxDeclaration({
      id: 'd1',
      tax_account_id: 'a1',
      owner_name: 'SCI Zébu',
      owner_salutation: '',
      owner_code: 'OWN-B',
      owner_declaration_count: 3,
      payment_status: 'overdue',
      has_legal_proceeding: true,
      legal_proceeding_type: 'collection',
      declaration_number: 'D-1',
      declared_amount: { amount: 400001, currency: 'XOF' },
      previous_arrears: { amount: 5000, currency: 'XOF' },
      balance: { amount: 0, currency: 'XOF' },
      status: 'submitted',
      installments: [{ id: 'i1', status: 'pending', due_date: '2026-03-15T00:00:00Z', amount: { amount: 100000, currency: 'XOF' }, paid_amount: { amount: 0, currency: 'XOF' } }]
    })
    expect(d).toMatchObject({
      id: 'd1',
      taxAccountId: 'a1',
      ownerName: 'SCI Zébu',
      ownerSalutation: '',
      ownerCode: 'OWN-B',
      ownerDeclarationCount: 3,
      paymentStatus: 'overdue',
      hasLegalProceeding: true,
      legalProceedingType: 'collection',
      declarationNumber: 'D-1',
      previousArrears: 5000,
      quarterlyAmount: { amount: 100000, currency: 'XOF' }
    })
    expect(d.installments?.[0]).toMatchObject({ quarter: 1, due_date: '2026-03-15T00:00:00Z' })
  })
})

describe('propertyTaxApi.listDeclarationsPage', () => {
  it('sends the filters and reads the envelope, counts and tax centres', async () => {
    mockGet.mockResolvedValueOnce({
      data: {
        data: {
          items: [{ id: 'd1', owner_name: 'A', balance: { amount: 0, currency: 'XOF' }, status: 'draft', installments: null }],
          total: 41, page: 3, page_size: 20, total_pages: 3, has_next: false, has_previous: true,
          status_counts: { paid: 1, partial: 2, due: 3, overdue: 4 },
          tax_centers: ['Plateau']
        }
      }
    })
    const res = await propertyTaxApi.listDeclarationsPage({ year: 2026, page: 3, pageSize: 20, status: 'paid', search: 'kou' })
    const url: string = mockGet.mock.calls[0][0]
    expect(url).toContain('/tax/declarations?')
    const qs = new URLSearchParams(url.split('?')[1])
    expect(Object.fromEntries(qs)).toEqual({ year: '2026', page: '3', page_size: '20', status: 'paid', search: 'kou' })
    expect(res.total).toBe(41)
    expect(res.page).toBe(3)
    expect(res.statusCounts).toEqual({ paid: 1, partial: 2, due: 3, overdue: 4 })
    expect(res.taxCenters).toEqual(['Plateau'])
    expect(res.declarations[0]).toMatchObject({ id: 'd1', ownerName: 'A', installments: [] })
  })

  it('keeps listDeclarations working for the older callers (page_size capped at 100, owner filter)', async () => {
    mockGet.mockResolvedValueOnce({ data: { data: { items: [], total: 0, page: 1, page_size: 100 } } })
    const res = await propertyTaxApi.listDeclarations({ year: 2026, limit: 1000, ownerCode: 'OWN-A' })
    const qs = new URLSearchParams(String(mockGet.mock.calls.at(-1)?.[0]).split('?')[1])
    expect(Object.fromEntries(qs)).toEqual({ year: '2026', page: '1', page_size: '100', owner_code: 'OWN-A' })
    expect(res).toEqual({ data: { declarations: [] }, total: 0 })
  })
})
