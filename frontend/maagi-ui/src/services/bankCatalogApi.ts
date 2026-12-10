import { apiClient, handleApiResponse } from './apiClient'

export interface BankCatalogEntry {
  id: string
  country: string
  short_name: string
  full_name: string
  swift_code?: string
  active: boolean
}

class BankCatalogApiService {
  /** The banks of the agency's own country (the API decides the country). */
  async listBanks(): Promise<BankCatalogEntry[]> {
    const response = await apiClient.get('/banks')
    const data = handleApiResponse(response)
    return (data as any)?.items ?? data ?? []
  }

  /** Search the banks of the agency's own country. */
  async searchBanks(query: string): Promise<BankCatalogEntry[]> {
    const params = new URLSearchParams({ q: query })
    const response = await apiClient.get(`/banks/search?${params}`)
    const data = handleApiResponse(response)
    return (data as any)?.items ?? data ?? []
  }
}

export const bankCatalogApi = new BankCatalogApiService()
