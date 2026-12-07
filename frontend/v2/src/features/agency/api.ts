import { api } from '@/lib/api'

/** GET /tenants/current → data (the fields the app uses). The agency is the API's "tenant". */
export interface ApiCurrentAgency {
  id: string
  name: string
  slug?: string
  status?: string
  country?: string
}

export const getCurrentAgency = () => api.get<ApiCurrentAgency>('/tenants/current')
