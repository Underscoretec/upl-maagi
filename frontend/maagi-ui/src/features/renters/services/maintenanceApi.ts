// Renter maintenance API client.
//
// Everything goes through the renter-scoped routes under /renters/me/maintenance: the renter's identity comes
// from the auth token only, and the server returns the signed-in renter's own requests. The agency
// /maintenance/requests routes answer 403 to renters and are never used here.
//
// There are no renter endpoints for per-request messages, emergency contacts, work orders, server-side
// validation or attachments after creation. Those methods do not touch the network and never invent data:
// they return an empty result (reads) or throw RenterMaintenanceUnavailableError (writes).

import { createApiClient, handleApiResponse, buildQueryParams } from '@/services/apiClient'
import { getDefaultCurrency, fromMinorUnits } from '@/utils/currency'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type {
  MaintenanceRequest,
  MaintenanceRequestFormData,
  MaintenanceRequestFilters,
  MaintenanceStats,
  MaintenanceRequestListResponse,
  WorkOrderListResponse,
  MaintenanceEmergencyContact,
  MaintenanceAttachment,
  MaintenanceCommunication,
  MaintenanceFormValidation
} from '@/types/maintenance'

/** The signed-in renter submitting a request (contact details only; the server sets the requestor). */
export interface MaintenanceRequester {
  id: string
  name: string
  email: string
  phone?: string
}

/** Body of POST /renters/me/maintenance (no requestor fields: the server derives them from auth). */
export interface RenterCreateMaintenancePayload {
  property_id: string
  unit_id?: string
  title: string
  description: string
  category: string
  priority: string
  location?: string
  access_instructions?: string
  contact_info?: { name?: string; email?: string; phone?: string; preferred_contact?: string }
}

/** Raised for features that have no renter endpoint yet. */
export class RenterMaintenanceUnavailableError extends Error {
  readonly code = 'MAINTENANCE_FEATURE_NOT_AVAILABLE'
  constructor(feature: string) {
    super(`${feature} is not available yet`)
    this.name = 'RenterMaintenanceUnavailableError'
  }
}

const BASE = '/renters/me/maintenance'

const moneyToMajor = (m: any): number | undefined =>
  m && typeof m.amount === 'number' ? fromMinorUnits(m.amount, m.currency || getDefaultCurrency()) : undefined

/**
 * The single raw -> view-model mapping for a MaintenanceRequestResponse. The raw snake_case keys are kept
 * (some views read them directly) and the camelCase MaintenanceRequest fields are added on top.
 */
export function toMaintenanceRequest(raw: any): MaintenanceRequest & Record<string, any> {
  const r = raw ?? {}
  const priority = r.priority
  return {
    ...r,
    id: r.id,
    propertyId: r.property_id ?? '',
    propertyName: r.property_name ?? undefined,
    unitId: r.unit_id ?? undefined,
    unitNumber: r.unit_number ?? undefined,
    tenantId: r.requestor_id ?? undefined,
    tenantName: r.contact_info?.name ?? undefined,
    tenantEmail: r.contact_info?.email ?? undefined,
    tenantPhone: r.contact_info?.phone ?? undefined,
    title: r.title ?? '',
    description: r.description ?? '',
    category: r.category,
    priority,
    status: r.status,
    urgency: priority === 'urgent' ? 'emergency' : priority === 'high' ? 'urgent' : priority === 'low' ? 'planned' : 'routine',
    location: r.location ?? '',
    reportedDate: r.requested_at ?? r.created_at ?? null,
    preferredDate: r.preferred_date ?? undefined,
    estimatedCost: moneyToMajor(r.estimated_cost),
    actualCost: moneyToMajor(r.actual_cost),
    images: [],
    workOrders: [],
    notes: [],
    assignedContractorId: r.assigned_to ?? undefined,
    completedDate: r.completed_at ?? null,
    scheduledDate: r.scheduled_date ?? null,
    lastUpdated: r.updated_at ?? r.requested_at ?? r.created_at ?? null,
    createdBy: r.requestor_id ?? '',
    tenantVisible: true,
    warrantyIssue: !!r.is_warranty_claim,
    tenantRating: r.satisfaction_rating ?? undefined,
    tenantFeedback: r.customer_feedback || undefined
  }
}

/** Builds the POST body from the modal's form data. Pure, so it needs no network. */
export function buildCreatePayload(
  formData: MaintenanceRequestFormData & { property_id?: string; unit_id?: string },
  requester?: MaintenanceRequester
): RenterCreateMaintenancePayload {
  return {
    property_id: formData.property_id ?? '',
    ...(formData.unit_id ? { unit_id: formData.unit_id } : {}),
    title: formData.title.trim(),
    description: formData.description.trim(),
    category: formData.category,
    priority: formData.priority,
    location: formData.location?.specific_location?.trim() || '',
    ...(formData.location?.access_instructions ? { access_instructions: formData.location.access_instructions } : {}),
    ...(requester
      ? {
          contact_info: {
            name: requester.name,
            email: requester.email,
            phone: requester.phone ?? '',
            preferred_contact: 'email'
          }
        }
      : {})
  }
}

/** Local validation (there is no server-side validate endpoint). */
export function validateMaintenanceFormData(
  formData: MaintenanceRequestFormData & { property_id?: string }
): MaintenanceFormValidation {
  const errors: Record<string, string[]> = {}
  const warnings: string[] = []
  if (!formData.property_id) errors.property = ['Property is required']
  if (!formData.title?.trim()) errors.title = ['Title is required']
  if (!formData.description?.trim()) errors.description = ['Description is required']
  if (!formData.category) errors.category = ['Category is required']
  if (!formData.priority) errors.priority = ['Priority is required']
  if (formData.is_emergency && formData.priority !== 'urgent') {
    warnings.push('Emergency requests should typically have urgent priority')
  }
  return { is_valid: Object.keys(errors).length === 0, errors, warnings }
}

class RenterMaintenanceApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({ timeout: 30000 })
  }

  /** The signed-in renter's own requests (server-scoped). Errors propagate. */
  async getMyMaintenanceRequests(filters: MaintenanceRequestFilters = {}): Promise<MaintenanceRequestListResponse> {
    const page = filters.page || 1
    const limit = filters.limit || 100
    const params: Record<string, any> = { page, limit }
    if (filters.status?.length) params.status = filters.status.join(',')
    const response = await this.client.get<ApiResponse<any>>(`${BASE}?${buildQueryParams(params)}`)
    const data = handleApiResponse(response) ?? {}
    const requests = ((data.items ?? []) as any[]).map(toMaintenanceRequest)
    return {
      requests,
      pagination: {
        page: data.page ?? page,
        limit: data.limit ?? limit,
        total: data.total ?? requests.length,
        total_pages: data.total_pages ?? Math.ceil((data.total ?? requests.length) / limit)
      },
      filters
    }
  }

  async getMaintenanceRequest(requestId: string): Promise<MaintenanceRequest> {
    const response = await this.client.get<ApiResponse<any>>(`${BASE}/${requestId}`)
    return toMaintenanceRequest(handleApiResponse(response))
  }

  /** Create a request from the modal's form data. Errors propagate (no fake success). */
  async createMaintenanceRequest(formData: MaintenanceRequestFormData, requester: MaintenanceRequester): Promise<MaintenanceRequest> {
    const f = formData as MaintenanceRequestFormData & { property_id?: string; unit_id?: string }
    const validation = validateMaintenanceFormData(f)
    if (!validation.is_valid) {
      throw new Error(`Validation failed: ${Object.values(validation.errors).flat().join(', ')}`)
    }
    return this.submitRequest(buildCreatePayload(f, requester), formData.attachments)
  }

  /** POST /renters/me/maintenance, JSON or multipart (`before_images[i]`, `contact_info.<k>`) when photos are attached. */
  async submitRequest(payload: RenterCreateMaintenancePayload, photos: File[] = []): Promise<MaintenanceRequest> {
    if (photos.length > 0) {
      const form = new FormData()
      Object.entries(payload).forEach(([key, value]) => {
        if (key === 'contact_info' && value && typeof value === 'object') {
          Object.entries(value).forEach(([k, v]) => form.append(`contact_info.${k}`, String(v ?? '')))
        } else if (value !== undefined && value !== null) {
          form.append(key, String(value))
        }
      })
      photos.forEach((file, i) => form.append(`before_images[${i}]`, file))
      const response = await this.client.post<ApiResponse<any>>(BASE, form, {
        headers: { 'Content-Type': 'multipart/form-data' },
        timeout: 60000
      })
      return toMaintenanceRequest(handleApiResponse(response))
    }
    const response = await this.client.post<ApiResponse<any>>(BASE, payload)
    return toMaintenanceRequest(handleApiResponse(response))
  }

  /** Cancel one of the renter's own requests (409 when it is no longer cancellable). */
  async cancelMaintenanceRequest(requestId: string, reason?: string): Promise<MaintenanceRequest> {
    const response = await this.client.patch<ApiResponse<any>>(`${BASE}/${requestId}`, { action: 'cancel', reason: reason ?? '' })
    return toMaintenanceRequest(handleApiResponse(response))
  }

  /** Rate a completed request (1-5). */
  async rateMaintenanceRequest(requestId: string, rating: number, feedback?: string): Promise<MaintenanceRequest> {
    const response = await this.client.put<ApiResponse<any>>(`${BASE}/${requestId}/rating`, { rating, feedback: feedback ?? '' })
    return toMaintenanceRequest(handleApiResponse(response))
  }

  /** Renters cannot edit a submitted request; only cancel and rate exist. */
  async updateMaintenanceRequest(_requestId: string, _updates: Partial<MaintenanceRequestFormData>): Promise<MaintenanceRequest> {
    throw new RenterMaintenanceUnavailableError('Editing a maintenance request')
  }

  async addCommunication(_requestId: string, _message: string, _attachments?: File[]): Promise<MaintenanceCommunication> {
    throw new RenterMaintenanceUnavailableError('Request messages')
  }

  /** No per-request messages endpoint for renters: honest empty result. */
  async getCommunications(_requestId: string): Promise<MaintenanceCommunication[]> {
    return []
  }

  /** No renter work-order endpoint: honest empty result. */
  async getMyWorkOrders(_requestId?: string): Promise<WorkOrderListResponse> {
    return { work_orders: [], pagination: { page: 1, limit: 0, total: 0, total_pages: 0 } }
  }

  /** No renter emergency-contacts endpoint: honest empty result. */
  async getEmergencyContacts(): Promise<MaintenanceEmergencyContact[]> {
    return []
  }

  async uploadAttachments(
    _requestId: string,
    _files: File[],
    _onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void
  ): Promise<MaintenanceAttachment[]> {
    throw new RenterMaintenanceUnavailableError('Adding photos after submitting')
  }

  /** Local validation only. */
  async validateMaintenanceRequest(formData: MaintenanceRequestFormData): Promise<MaintenanceFormValidation> {
    return validateMaintenanceFormData(formData as MaintenanceRequestFormData & { property_id?: string })
  }

  /** Statistics computed from the renter's own requests. Errors propagate. */
  async getMaintenanceStats(timeRange: '6m' | '12m' | '24m' = '12m'): Promise<MaintenanceStats> {
    const { requests } = await this.getMyMaintenanceRequests({ limit: 100 })

    const activeStatuses = ['submitted', 'reviewing', 'assessing', 'approved', 'assigned', 'scheduled', 'in_progress', 'on_hold', 'follow_up']
    const pendingStatuses = ['submitted', 'reviewing', 'assessing']

    const now = new Date()
    const monthsAgo = parseInt(timeRange.replace('m', ''))
    const startDate = new Date(now.getFullYear(), now.getMonth() - monthsAgo, 1)
    const filtered = requests.filter((r) => new Date(r.reportedDate) >= startDate)

    const currentMonth = new Date(now.getFullYear(), now.getMonth(), 1)
    const completedThisMonth = filtered.filter(
      (r) => r.status === 'completed' && r.completedDate && new Date(r.completedDate) >= currentMonth
    ).length

    const completed = filtered.filter((r) => r.status === 'completed' && r.completedDate)
    const avgCompletionTime = completed.length
      ? Math.round(
          completed.reduce((sum, r) => sum + (new Date(r.completedDate!).getTime() - new Date(r.reportedDate).getTime()) / 3600000, 0) /
            completed.length
        )
      : 0

    const rated = filtered.filter((r) => r.tenantRating && r.tenantRating > 0)
    const avgRating = rated.length ? rated.reduce((s, r) => s + (r.tenantRating || 0), 0) / rated.length : 0

    const tally = (key: 'category' | 'status') => {
      const map = new Map<string, number>()
      filtered.forEach((r) => map.set(r[key], (map.get(r[key]) || 0) + 1))
      return Array.from(map.entries()).map(([k, count]) => ({
        [key]: k,
        count,
        percentage: filtered.length ? (count / filtered.length) * 100 : 0
      }))
    }

    return {
      total_requests: filtered.length,
      pending_requests: filtered.filter((r) => pendingStatuses.includes(r.status)).length,
      in_progress_requests: filtered.filter((r) => activeStatuses.includes(r.status) && !pendingStatuses.includes(r.status)).length,
      completed_requests: completedThisMonth,
      emergency_requests: filtered.filter((r) => r.urgency === 'emergency').length,
      average_completion_time: avgCompletionTime,
      satisfaction_rating: avgRating,
      total_cost_this_month: { amount: 0, currency: getDefaultCurrency() },
      total_cost_this_year: { amount: 0, currency: getDefaultCurrency() },
      requests_by_category: tally('category') as MaintenanceStats['requests_by_category'],
      requests_by_status: tally('status') as MaintenanceStats['requests_by_status'],
      monthly_trends: []
    }
  }
}

export const renterMaintenanceApi = new RenterMaintenanceApiService()
export default renterMaintenanceApi
