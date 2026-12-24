import { api, ApiError } from '@/lib/api'
import { isRenterId } from './api'

/**
 * The people who act for a renter. These calls are what the current MAAGI app
 * sends; the dev API docs do not list them yet.
 */
export const REPRESENTATIVE_ROLES = [
  'legal_representative',
  'authorized_signatory',
  'contact',
] as const
export type RepresentativeRole = (typeof REPRESENTATIVE_ROLES)[number]

export interface ApiRepresentative {
  id: string
  role: RepresentativeRole | string
  salutation?: string | null
  full_name: string
  phone?: string | null
  email?: string | null
  is_primary?: boolean
  effective_from?: string | null
  effective_to?: string | null
  verification_status?: string
}

export interface RepresentativePayload {
  role: string
  salutation?: string
  full_name: string
  phone?: string
  email?: string
  is_primary?: boolean
  effective_from?: string
  effective_to?: string
}

function path(renterId: string, repId?: string) {
  if (!isRenterId(renterId) || (repId !== undefined && !isRenterId(repId))) {
    throw new ApiError(400, 'invalid_id', 'Invalid id')
  }
  return `/renters/${renterId}/representatives${repId ? `/${repId}` : ''}`
}

export const representativeKey = (renterId: string) => ['renter-representatives', renterId] as const

export async function listRepresentatives(renterId: string, signal?: AbortSignal) {
  const data = await api.get<{ representatives?: ApiRepresentative[] | null }>(path(renterId), {
    signal,
  })
  return data?.representatives ?? []
}
export async function createRepresentative(renterId: string, payload: RepresentativePayload) {
  await api.post(path(renterId), payload)
}
export async function updateRepresentative(
  renterId: string,
  repId: string,
  payload: Partial<RepresentativePayload> | { action: 'verify' | 'reject' },
) {
  await api.patch(path(renterId, repId), payload)
}
export async function removeRepresentative(renterId: string, repId: string) {
  await api.delete(path(renterId, repId))
}
