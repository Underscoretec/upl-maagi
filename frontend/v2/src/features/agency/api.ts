import { api } from '@/lib/api'

/** GET /tenants/current → data (the fields the app uses). The agency is the API's "tenant". */
export interface ApiCurrentAgency {
  id: string
  name: string
  slug?: string
  status?: string
  /** ISO 3166-1 alpha-2; absent while the agency has none set. */
  country?: string
  /** ISO 4217, from the agency's settings (the API defaults it to XOF). */
  currency?: string
}

export const getCurrentAgency = () => api.get<ApiCurrentAgency>('/tenants/current')
