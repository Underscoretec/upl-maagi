import { z } from 'zod'

import type { ApiLeaseListItem } from '@/features/leases/types'
import { api, ApiError, isApiError, toPaginated, type ApiPaginatedData } from '@/lib/api'
import { CATEGORIES } from '../display'
import { REQUEST_PRIORITIES } from './types'

/** The old form's list: "emergency" is a priority, and "other" was not offered. */
export const CREATE_CATEGORIES = CATEGORIES.filter(
  (category) => category !== 'emergency' && category !== 'other',
)

export const MAX_PHOTOS = 5
export const MAX_PHOTO_BYTES = 10 * 1024 * 1024
export const PHOTO_TYPES = ['image/jpeg', 'image/png']

const required = 'maintenance.requests.create.required'
const tooLong = 'maintenance.requests.create.tooLong'
const text = (max: number) =>
  z.string().trim().min(1, { error: required }).max(max, { error: tooLong })

export const createSchema = z.object({
  renter_id: z.string().min(1, { error: 'maintenance.requests.create.renterRequired' }),
  lease_id: z.string().min(1, { error: 'maintenance.requests.create.leaseRequired' }),
  unit_id: z.string(),
  title: text(200),
  description: text(2000),
  location: text(200),
  category: z.string().refine((v) => (CREATE_CATEGORIES as readonly string[]).includes(v), {
    error: required,
  }),
  priority: z.string().refine((v) => (REQUEST_PRIORITIES as readonly string[]).includes(v), {
    error: required,
  }),
  preferred_date: z.string(),
  emergency_contact: z.string().trim().max(50, { error: tooLong }),
  tenant_visible: z.boolean(),
  warranty: z.boolean(),
})
export type CreateValues = z.infer<typeof createSchema>

export function toCreatePayload(
  v: CreateValues,
  ctx: { propertyId: string; renter: { name: string; email: string; phone: string } },
) {
  return {
    property_id: ctx.propertyId,
    unit_id: v.unit_id || undefined,
    title: v.title,
    description: v.description,
    category: v.category,
    priority: v.priority,
    location: v.location,
    requestor_type: 'agent',
    is_warranty_claim: v.warranty,
    // The old form showed this box but did not send it; not in the API docs yet.
    tenant_visible: v.tenant_visible,
    contact_info: {
      name: ctx.renter.name,
      email: ctx.renter.email,
      // A number typed as emergency contact is the one to call.
      phone: v.emergency_contact || ctx.renter.phone,
    },
    preferred_date: v.preferred_date ? `${v.preferred_date}T00:00:00Z` : undefined,
  }
}

/** Creates the request and returns its id. */
export async function createRequest(payload: ReturnType<typeof toCreatePayload>) {
  const data = await api.post<{ id?: string } | null>('/maintenance/requests', payload)
  if (!data?.id) {
    throw new ApiError(502, 'invalid_response', 'The created request cannot be read')
  }
  return data.id
}

export function uploadPhotos(requestId: string, photos: readonly File[]) {
  const form = new FormData()
  for (const photo of photos) form.append('files', photo)
  return api.post(`/maintenance/requests/${encodeURIComponent(requestId)}/attachments`, form)
}

export async function listRenterLeases(renterId: string, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiLeaseListItem>>('/leases', {
    query: { renter_id: renterId, status: 'active', page_size: 50 },
    signal,
  })
  return toPaginated(data).items
}

export function createErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'maintenance.requests.create.errors.generic'
  if (error.code === 'network_error') return 'maintenance.requests.create.errors.network'
  if (error.status === 400) return 'maintenance.requests.create.errors.invalid'
  if (error.status === 403) return 'maintenance.requests.create.errors.forbidden'
  if (error.status === 429) return 'maintenance.requests.create.errors.rateLimited'
  return 'maintenance.requests.create.errors.generic'
}
