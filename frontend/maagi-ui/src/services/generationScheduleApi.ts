import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

// generationScheduleApi — config reorg axis D. Reads/patches the two per-tenant
// generation-schedule knobs (when renter invoices and owner statements generate):
// absolute day-of-month, or relative days-before-due.

export type GenerationMode = 'absolute' | 'relative'

export interface GenerationSchedule {
  mode: GenerationMode
  absoluteDay?: number // 1..28 (absolute mode)
  leadDays?: number // 0..90 (relative mode)
}

export interface GenerationSchedules {
  renter: GenerationSchedule
  owner: GenerationSchedule
}

interface ScheduleDTO {
  mode: string
  absolute_day?: number
  lead_days?: number
}

interface SchedulesResponse {
  renter_generation_schedule: ScheduleDTO
  owner_generation_schedule: ScheduleDTO
}

export interface InvoiceRunResult {
  period: string
  generated: number
  skipped: number
  errored: number
}

interface InvoiceRunResponse {
  period: string
  generated: number
  skipped: number
  errored: number
}

function fromDTO(d: ScheduleDTO): GenerationSchedule {
  return {
    mode: d.mode === 'relative' ? 'relative' : 'absolute',
    absoluteDay: d.absolute_day,
    leadDays: d.lead_days,
  }
}

function toDTO(s: GenerationSchedule): ScheduleDTO {
  return s.mode === 'absolute'
    ? { mode: 'absolute', absolute_day: s.absoluteDay }
    : { mode: 'relative', lead_days: s.leadDays }
}

class GenerationScheduleApiService {
  async get(): Promise<GenerationSchedules> {
    const response = await apiClient.get<ApiResponse<SchedulesResponse>>(
      '/settings/generation-schedules',
    )
    const data = handleApiResponse(response)
    return {
      renter: fromDTO(data.renter_generation_schedule),
      owner: fromDTO(data.owner_generation_schedule),
    }
  }

  async update(patch: {
    renter?: GenerationSchedule
    owner?: GenerationSchedule
  }, reason: string): Promise<GenerationSchedules> {
    const body: Record<string, ScheduleDTO | string> = { reason }
    if (patch.renter) body.renter_generation_schedule = toDTO(patch.renter)
    if (patch.owner) body.owner_generation_schedule = toDTO(patch.owner)
    const response = await apiClient.patch<ApiResponse<SchedulesResponse>>(
      '/settings/generation-schedules',
      body,
    )
    const data = handleApiResponse(response)
    return {
      renter: fromDTO(data.renter_generation_schedule),
      owner: fromDTO(data.owner_generation_schedule),
    }
  }

  // run forces an idempotent renter-invoice generation for `period` (YYYY-MM) —
  // the whole tenant, or a single renter when renterId is given.
  async run(period: string, renterId?: string): Promise<InvoiceRunResult> {
    const body: { period: string; renter_id?: string } = { period }
    if (renterId) body.renter_id = renterId
    const response = await apiClient.post<ApiResponse<InvoiceRunResponse>>(
      '/invoices/runs',
      body,
    )
    const data = handleApiResponse(response)
    return {
      period: data.period,
      generated: data.generated,
      skipped: data.skipped,
      errored: data.errored,
    }
  }
}

export const generationScheduleApi = new GenerationScheduleApiService()
