import { api } from '@/lib/api'

/** GET /tenants/current → data (the fields the app uses). The agency is the API's "tenant". */
export interface ApiCurrentAgency {
  id: string
  name: string
  slug?: string
  status?: string
  country?: string
  /** ISO 4217, from the agency's settings; XOF by default (API 1.66.0). */
  currency?: string
}

export const getCurrentAgency = () => api.get<ApiCurrentAgency>('/tenants/current')
