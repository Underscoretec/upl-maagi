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
  async listBanks(country: string = 'CI'): Promise<BankCatalogEntry[]> {
    const response = await apiClient.get(`/banks?country=${country}`)
    const data = handleApiResponse(response)
    return (data as any)?.items ?? data ?? []
  }

  async searchBanks(query: string, country?: string): Promise<BankCatalogEntry[]> {
    const params = new URLSearchParams({ q: query })
    if (country) params.set('country', country)
    const response = await apiClient.get(`/banks/search?${params}`)
    const data = handleApiResponse(response)
    return (data as any)?.items ?? data ?? []
  }
}

export const bankCatalogApi = new BankCatalogApiService()
