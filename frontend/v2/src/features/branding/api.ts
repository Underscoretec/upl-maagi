import { api } from '@/lib/api'

/** GET /settings/brand → data (the fields the app uses). */
export interface ApiBrandSettings {
  company_name?: string
  company_tagline?: string
  company_email?: string
  company_phone?: string
  company_website?: string
  company_address?: string
  tax_id?: string
  primary_color?: string | null
  secondary_color?: string | null
  accent_color?: string | null
  logo_url?: string
  stamp_url?: string
}

/** PUT /settings/brand: only the fields sent are changed. */
export type BrandUpdate = Partial<
  Pick<
    ApiBrandSettings,
    | 'company_name'
    | 'company_tagline'
    | 'company_email'
    | 'company_phone'
    | 'company_website'
    | 'company_address'
    | 'tax_id'
  > & {
    primary_color: string
    secondary_color: string
    accent_color: string
    /** A new image, base64 without the data-URL prefix. */
    logo_base64: string
    stamp_base64: string
    /** Only to remove an image: a signed link from GET is never sent back. */
    logo_url: ''
    stamp_url: ''
  }
>

export const brandKeys = {
  current: () => ['agency', 'brand'] as const,
}

export const getBrand = (signal?: AbortSignal) =>
  api.get<ApiBrandSettings | null>('/settings/brand', { signal })

export const updateBrand = (changes: BrandUpdate) => api.put<null>('/settings/brand', changes)

/** Deletes the whole brand (details, images, colours) and stores the defaults. */
export const resetBrand = () => api.post<null>('/settings/brand/reset')
