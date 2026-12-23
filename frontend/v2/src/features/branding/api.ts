import { api } from '@/lib/api'

/** GET /settings/brand → data (the fields the app uses). */
export interface ApiBrandSettings {
  primary_color?: string | null
  logo_url?: string
  company_name?: string
}

export const getBrand = () => api.get<ApiBrandSettings | null>('/settings/brand')
