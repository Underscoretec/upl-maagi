import { z } from 'zod'

import { api, ApiError, isApiError } from '@/lib/api'
import { phoneError } from '@/lib/phone'
import { CREATE_CATEGORIES } from './create'
import type { Contractor } from './types'

export const contractorKeys = { all: ['maintenance', 'contractors'] as const }

interface ApiContractor {
  id?: string
  company_name?: string
  contact_name?: string
  status?: string
  specialties?: string[] | null
  rating?: number
}

const text = (value: unknown) => (typeof value === 'string' ? value.trim() : '')

export async function listContractors(signal?: AbortSignal): Promise<Contractor[]> {
  const data = await api.get<ApiContractor[] | null>('/maintenance/contractors', { signal })
  if (data != null && !Array.isArray(data)) {
    throw new ApiError(502, 'invalid_response', 'The contractors are not a list')
  }
  return (data ?? [])
    .filter((row) => text(row?.id))
    .map((row) => ({
      id: text(row.id),
      company: text(row.company_name),
      contact: text(row.contact_name),
      status: text(row.status),
      specialties: Array.isArray(row.specialties) ? row.specialties : [],
      rating: typeof row.rating === 'number' ? row.rating : 0,
    }))
}

/** Those who may still be given work. */
export const assignable = (contractor: Contractor) =>
  !['inactive', 'suspended', 'blacklisted'].includes(contractor.status)

export const contractorName = (contractor: Contractor) => contractor.company || contractor.contact

export const BUSINESS_TYPES = ['individual', 'corporation'] as const
/** "Emergency" is a speciality the old form offered too. */
export const SPECIALTIES = [...CREATE_CATEGORIES, 'emergency'] as const

const required = 'maintenance.requests.create.required'
const name = z
  .string()
  .trim()
  .min(1, { error: required })
  .max(200, { error: 'maintenance.requests.create.tooLong' })

/** "Register a Contractor": the fields the server was seen to keep. */
export const contractorSchema = z.object({
  company_name: name,
  contact_name: name,
  business_type: z
    .string()
    .refine((v) => (BUSINESS_TYPES as readonly string[]).includes(v), { error: required }),
  email: z
    .string()
    .trim()
    .min(1, { error: required })
    .pipe(z.email({ error: 'maintenance.requests.contractor.emailInvalid' })),
  phone: z
    .string()
    .min(1, { error: required })
    .superRefine((value, ctx) => {
      const problem = value ? phoneError(value) : null
      if (problem) ctx.addIssue({ code: 'custom', message: problem })
    }),
  specialties: z
    .array(z.string())
    .min(1, { error: 'maintenance.requests.contractor.specialtyRequired' }),
  emergency_available: z.boolean(),
})
export type ContractorValues = z.infer<typeof contractorSchema>

export const createContractor = (values: ContractorValues) =>
  api.post<{ id?: string } | null>('/maintenance/contractors', values)

export function contractorErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'maintenance.requests.contractor.errors.generic'
  if (error.code === 'network_error') return 'maintenance.requests.action.errors.network'
  if (error.status === 403) return 'maintenance.requests.action.errors.forbidden'
  if (error.status === 409) return 'maintenance.requests.contractor.errors.exists'
  return 'maintenance.requests.contractor.errors.generic'
}
