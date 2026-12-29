/**
 * The tax status register (property tax redesign P0.5a): GET /tax/register. Wire is snake_case; amounts in minor
 * units of each row's currency.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import { normalizeRegister, type Register, type RegisterFilter } from '@/features/property-tax/utils/taxRegister'

export interface RegisterQuery {
  fiscal_year: number
  accounting_post?: string
  owner_id?: string
  flag?: RegisterFilter
  search?: string
}

export async function getTaxRegister(q: RegisterQuery): Promise<Register> {
  const response = await apiClient.get<ApiResponse<Register>>('/tax/register', {
    params: {
      fiscal_year: q.fiscal_year,
      accounting_post: q.accounting_post || undefined,
      owner_id: q.owner_id || undefined,
      flag: q.flag || undefined,
      search: q.search?.trim() || undefined
    }
  })
  return normalizeRegister(handleApiResponse(response), q.fiscal_year)
}
