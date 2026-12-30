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
  business_type?: string
  email?: string
  phone?: string
  emergency_available?: boolean
  completed_jobs?: number
  total_jobs_completed?: number
  notes?: string
  created_at?: string
}

const text = (value: unknown) => (typeof value === 'string' ? value.trim() : '')
const number = (value: unknown) =>
  typeof value === 'number' && Number.isFinite(value) && value > 0 ? value : 0

const toContractor = (row: ApiContractor): Contractor => ({
  id: text(row.id),
  company: text(row.company_name),
  contact: text(row.contact_name),
  status: text(row.status),
  specialties: Array.isArray(row.specialties) ? row.specialties.filter((s) => text(s)) : [],
  rating: number(row.rating),
  businessType: text(row.business_type),
  email: text(row.email),
  phone: text(row.phone),
  emergency: row.emergency_available === true,
  completedJobs: number(row.total_jobs_completed) || number(row.completed_jobs),
  notes: text(row.notes),
  createdAt: text(row.created_at),
})

const BATCH = 100
const MAX_BATCHES = 10

/**
 * Every contractor. The server sends a bare list with no total, so a full
 * batch asks for the next one, until nothing new comes.
 */
export async function listContractors(signal?: AbortSignal): Promise<Contractor[]> {
  const found = new Map<string, Contractor>()
  for (let page = 1; page <= MAX_BATCHES; page++) {
    const data = await api.get<ApiContractor[] | null>('/maintenance/contractors', {
      query: { page, page_size: BATCH },
      signal,
    })
    if (data != null && !Array.isArray(data)) {
      throw new ApiError(502, 'invalid_response', 'The contractors are not a list')
    }
    const before = found.size
    for (const row of data ?? []) {
      if (text(row?.id) && !found.has(text(row.id))) found.set(text(row.id), toContractor(row))
    }
    if ((data?.length ?? 0) < BATCH || found.size === before) break
  }
  return [...found.values()]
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
  notes: z.string().trim().max(1000, { error: 'maintenance.contractors.form.notesTooLong' }),
})
export type ContractorValues = z.infer<typeof contractorSchema>

export const createContractor = ({ notes, ...values }: ContractorValues) =>
  api.post<{ id?: string } | null>('/maintenance/contractors', {
    ...values,
    ...(notes && { notes }),
  })

const contractorPath = (id: string) => `/maintenance/contractors/${encodeURIComponent(id)}`

export const contractorValues = (contractor?: Contractor): ContractorValues => ({
  company_name: contractor?.company ?? '',
  contact_name: contractor?.contact ?? '',
  business_type: contractor?.businessType ?? '',
  email: contractor?.email ?? '',
  phone: contractor?.phone ?? '',
  specialties: [...(contractor?.specialties ?? [])],
  emergency_available: contractor?.emergency ?? false,
  notes: contractor?.notes ?? '',
})

/** PATCH with only what was changed, so nothing else on the record is touched. */
export function updateContractor(contractor: Contractor, values: ContractorValues) {
  const before = contractorValues(contractor)
  const changed = Object.fromEntries(
    Object.entries(values).filter(
      ([key, value]) =>
        JSON.stringify(value) !== JSON.stringify(before[key as keyof ContractorValues]),
    ),
  )
  return api.patch<{ id?: string } | null>(contractorPath(contractor.id), changed)
}

export const CONTRACTOR_STATUSES = ['active', 'inactive', 'suspended', 'pending'] as const
export type ContractorAction = 'activate' | 'deactivate' | 'suspend'

/** The server says "pending"; the old app also knew "pending_approval". */
export const contractorStatus = (status: string) =>
  status === 'pending_approval' ? 'pending' : status

/** What the old page offered for each status; none for blacklisted or declined. */
export function contractorActions(status: string): ContractorAction[] {
  switch (contractorStatus(status)) {
    case 'active':
      return ['deactivate', 'suspend']
    case 'pending':
      return ['activate', 'suspend']
    case 'inactive':
    case 'suspended':
      return ['activate']
    default:
      return []
  }
}

export const contractorVariant = (status: string) =>
  ({
    active: 'tag-success' as const,
    pending: 'tag-warning' as const,
    suspended: 'tag-danger' as const,
    declined: 'tag-danger' as const,
    blacklisted: 'tag-danger' as const,
  })[contractorStatus(status)] ?? ('muted' as const)

/** The API requires a reason to deactivate or suspend. */
export const changeContractorStatus = (id: string, action: ContractorAction, reason: string) =>
  api.patch<unknown>(contractorPath(id), { action, ...(action !== 'activate' && { reason }) })

export function contractorLoadErrorKey(error: unknown): string {
  const E = 'maintenance.contractors.errors'
  if (!isApiError(error)) return `${E}.generic`
  if (error.code === 'network_error') return `${E}.network`
  if (error.status === 403) return `${E}.forbidden`
  if (error.status === 429) return `${E}.rateLimited`
  return `${E}.generic`
}

export function contractorStatusErrorKey(error: unknown): string {
  const E = 'maintenance.contractors.errors'
  if (!isApiError(error)) return `${E}.notChanged`
  if (error.code === 'network_error') return `${E}.network`
  if (error.status === 400 || error.status === 409) return `${E}.refused`
  if (error.status === 403) return 'maintenance.requests.action.errors.forbidden'
  if (error.status === 404) return `${E}.notFound`
  if (error.status === 429) return `${E}.rateLimited`
  return `${E}.notChanged`
}

export function contractorErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'maintenance.requests.contractor.errors.generic'
  if (error.code === 'network_error') return 'maintenance.requests.action.errors.network'
  if (error.status === 403) return 'maintenance.requests.action.errors.forbidden'
  if (error.status === 404) return 'maintenance.contractors.errors.notFound'
  if (error.status === 409) return 'maintenance.requests.contractor.errors.exists'
  if (error.status === 429) return 'maintenance.contractors.errors.rateLimited'
  return 'maintenance.requests.contractor.errors.generic'
}
