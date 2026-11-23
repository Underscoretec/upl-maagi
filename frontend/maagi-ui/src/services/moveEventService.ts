/**
 * Move-ins / Move-outs (handover) API.
 * Backend: /api/v1/move-events (rental module). Read gated move:view, writes move:manage.
 */

import type { AxiosResponse } from 'axios'
import { apiClient, handleApiResponse } from './apiClient'
import { changeReasonHeaders } from '@/utils/changeReasonHeader'
import type { ApiResponse } from '@/types/api'
import type {
  CreateMoveEventRequest,
  DepositSettlement,
  KeyCustody,
  KeyCustodyRequest,
  ListMoveEventsResponse,
  MoveEventSummary,
  MeterReading,
  MeterReadingRequest,
  MoveEvent,
  MoveEventDetail,
  MoveInspectionTemplate,
  InspectionTemplateEditor,
  ConditionReport,
  SaveConditionReportRequest,
  SignConditionReportRequest,
  LeaseSettlement,
  SaveSettlementRequest,
  ChargeScheduleItem,
  ChargeScheduleEditor,
} from '@/types/moveEvent'

/** Coalesce a raw template payload's sections to arrays. */
function normalizeTemplate(d: Partial<MoveInspectionTemplate> | undefined, furnished = false): MoveInspectionTemplate {
  return {
    furnished: d?.furnished ?? furnished,
    condition_scale: d?.condition_scale ?? [],
    meters: d?.meters ?? [],
    rooms: (d?.rooms ?? []).map((r) => ({ ...r, items: r.items ?? [] })),
  }
}

export interface ListMoveEventsParams {
  direction?: string
  status?: string
  leaseId?: string
  from?: string
  to?: string
  page?: number
  pageSize?: number
}

export class MoveEventService {
  private readonly baseUrl = '/move-events'

  async list(params: ListMoveEventsParams = {}): Promise<ListMoveEventsResponse> {
    const response: AxiosResponse<ApiResponse<ListMoveEventsResponse>> = await apiClient.get(this.baseUrl, {
      params: {
        direction: params.direction || undefined,
        status: params.status || undefined,
        lease_id: params.leaseId || undefined,
        from: params.from || undefined,
        to: params.to || undefined,
        page: params.page ?? 1,
        page_size: params.pageSize ?? 20,
      },
    })
    const data = handleApiResponse(response)
    return {
      items: data?.items ?? [],
      total: data?.total ?? 0,
      page: data?.page ?? 1,
      page_size: data?.page_size ?? 20,
    }
  }

  async summary(): Promise<MoveEventSummary> {
    const response: AxiosResponse<ApiResponse<MoveEventSummary>> = await apiClient.get(`${this.baseUrl}/summary`)
    const d = handleApiResponse(response)
    return {
      scheduled_move_ins: d?.scheduled_move_ins ?? 0,
      scheduled_move_outs: d?.scheduled_move_outs ?? 0,
      in_progress: d?.in_progress ?? 0,
      completed_recent: d?.completed_recent ?? 0,
      overdue: d?.overdue ?? 0,
    }
  }

  /** Resolve the configurable inspection template (rooms/items/scale/meters). */
  async inspectionTemplate(furnished = false): Promise<MoveInspectionTemplate> {
    const response: AxiosResponse<ApiResponse<MoveInspectionTemplate>> = await apiClient.get(
      `${this.baseUrl}/inspection-template`,
      { params: { furnished: furnished ? 'true' : undefined } },
    )
    return normalizeTemplate(handleApiResponse(response) as MoveInspectionTemplate, furnished)
  }

  /** Load the editor payload: effective + raw L2 override + platform default. */
  async inspectionTemplateOverride(furnished = false): Promise<InspectionTemplateEditor> {
    const response: AxiosResponse<ApiResponse<InspectionTemplateEditor>> = await apiClient.get(
      `${this.baseUrl}/inspection-template/override`,
      { params: { furnished: furnished ? 'true' : undefined } },
    )
    const d = handleApiResponse(response) as InspectionTemplateEditor
    return {
      effective: normalizeTemplate(d?.effective, furnished),
      override: normalizeTemplate(d?.override, furnished),
      default: normalizeTemplate(d?.default, furnished),
      has_override: d?.has_override ?? false,
    }
  }

  /** Persist the tenant's L2 override (only non-empty sections are stored custom). */
  async saveInspectionTemplateOverride(
    tpl: MoveInspectionTemplate,
    reason: string,
  ): Promise<InspectionTemplateEditor> {
    const response: AxiosResponse<ApiResponse<InspectionTemplateEditor>> = await apiClient.put(
      `${this.baseUrl}/inspection-template/override`,
      { ...tpl, reason },
      { headers: changeReasonHeaders(reason) },
    )
    const d = handleApiResponse(response) as InspectionTemplateEditor
    return {
      effective: normalizeTemplate(d?.effective, tpl.furnished),
      override: normalizeTemplate(d?.override, tpl.furnished),
      default: normalizeTemplate(d?.default, tpl.furnished),
      has_override: d?.has_override ?? false,
    }
  }

  /** Clear the tenant's L2 override (full inherit). */
  async resetInspectionTemplateOverride(
    reason: string,
    furnished = false,
  ): Promise<InspectionTemplateEditor> {
    const response: AxiosResponse<ApiResponse<InspectionTemplateEditor>> = await apiClient.delete(
      `${this.baseUrl}/inspection-template/override`,
      {
        params: { furnished: furnished ? 'true' : undefined },
        data: { reason },
        headers: changeReasonHeaders(reason),
      },
    )
    const d = handleApiResponse(response) as InspectionTemplateEditor
    return {
      effective: normalizeTemplate(d?.effective, furnished),
      override: normalizeTemplate(d?.override, furnished),
      default: normalizeTemplate(d?.default, furnished),
      has_override: d?.has_override ?? false,
    }
  }

  async create(req: CreateMoveEventRequest): Promise<MoveEvent> {
    const response: AxiosResponse<ApiResponse<MoveEvent>> = await apiClient.post(this.baseUrl, req)
    return handleApiResponse(response) as MoveEvent
  }

  async get(id: string): Promise<MoveEventDetail> {
    const response: AxiosResponse<ApiResponse<MoveEventDetail>> = await apiClient.get(`${this.baseUrl}/${id}`)
    const d = handleApiResponse(response) as MoveEventDetail
    // Go nil slices serialize as JSON null — coalesce so the UI can safely iterate.
    d.condition_reports = d.condition_reports ?? []
    d.meter_readings = d.meter_readings ?? []
    d.key_custody = d.key_custody ?? []
    d.condition_reports.forEach((r) => { r.items = r.items ?? []; r.signatures = r.signatures ?? [] })
    return d
  }

  /** Record a party's (renter|agency) signature on the entry/exit report. */
  async signConditionReport(id: string, req: SignConditionReportRequest): Promise<ConditionReport> {
    const response: AxiosResponse<ApiResponse<ConditionReport>> = await apiClient.post(`${this.baseUrl}/${id}/condition-report/sign`, req)
    const r = handleApiResponse(response) as ConditionReport
    r.items = r.items ?? []
    r.signatures = r.signatures ?? []
    return r
  }

  /** action: start | complete_inspection | complete | cancel; or field edits (no action). */
  async update(id: string, body: Record<string, unknown>): Promise<MoveEvent> {
    const response: AxiosResponse<ApiResponse<MoveEvent>> = await apiClient.patch(`${this.baseUrl}/${id}`, body)
    return handleApiResponse(response) as MoveEvent
  }

  async saveConditionReport(id: string, req: SaveConditionReportRequest): Promise<ConditionReport> {
    const response: AxiosResponse<ApiResponse<ConditionReport>> = await apiClient.put(`${this.baseUrl}/${id}/condition-report`, req)
    return handleApiResponse(response) as ConditionReport
  }

  async addMeterReading(id: string, req: MeterReadingRequest): Promise<MeterReading> {
    const response: AxiosResponse<ApiResponse<MeterReading>> = await apiClient.post(`${this.baseUrl}/${id}/meter-readings`, req)
    return handleApiResponse(response) as MeterReading
  }

  async addKeyCustody(id: string, req: KeyCustodyRequest): Promise<KeyCustody> {
    const response: AxiosResponse<ApiResponse<KeyCustody>> = await apiClient.post(`${this.baseUrl}/${id}/keys`, req)
    return handleApiResponse(response) as KeyCustody
  }

  /** Upload a condition-report photo (files module) and return its id + a display URL. */
  async uploadConditionPhoto(moveEventId: string, file: File): Promise<{ id: string; url: string }> {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('entity_type', 'move_event')
    fd.append('entity_id', moveEventId)
    fd.append('category', 'property_inspection')
    fd.append('process_image', 'true')
    const response: AxiosResponse<ApiResponse<{ file?: { id?: string; storage_url?: string }; thumbnail_url?: string }>> =
      await apiClient.post('/files', fd)
    const data = handleApiResponse(response)
    const f = data?.file ?? {}
    return { id: f.id || '', url: data?.thumbnail_url || f.storage_url || '' }
  }

  /** Upload a signature image/PDF (drawn capture or a scanned signed document). */
  async uploadSignature(moveEventId: string, file: File): Promise<string> {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('entity_type', 'move_event')
    fd.append('entity_id', moveEventId)
    fd.append('category', 'property_inspection')
    const response: AxiosResponse<ApiResponse<{ file?: { id?: string } }>> = await apiClient.post('/files', fd)
    const data = handleApiResponse(response)
    return data?.file?.id || ''
  }

  /** Resolve a (presigned) display URL for a stored file id. */
  async photoUrl(fileId: string): Promise<string> {
    const response: AxiosResponse<ApiResponse<{ url?: string } | string>> = await apiClient.get(`/files/${fileId}/url`)
    const data = handleApiResponse(response)
    if (typeof data === 'string') return data
    return (data as { url?: string })?.url || ''
  }

  // ── Final settlement (solde de tout compte), keyed by the move-out ──────────────

  /** Load or draft the move-out settlement. */
  async getSettlement(moveEventId: string): Promise<LeaseSettlement> {
    const response: AxiosResponse<ApiResponse<LeaseSettlement>> = await apiClient.get(`${this.baseUrl}/${moveEventId}/settlement`)
    const d = handleApiResponse(response) as LeaseSettlement
    d.lines = d.lines ?? []
    return d
  }

  /** Persist the settlement lines. */
  async saveSettlement(moveEventId: string, req: SaveSettlementRequest): Promise<LeaseSettlement> {
    const response: AxiosResponse<ApiResponse<LeaseSettlement>> = await apiClient.put(`${this.baseUrl}/${moveEventId}/settlement`, req)
    const d = handleApiResponse(response) as LeaseSettlement
    d.lines = d.lines ?? []
    return d
  }

  /** Barème editor: effective + raw L2 override. */
  async getChargeScheduleEditor(): Promise<ChargeScheduleEditor> {
    const response: AxiosResponse<ApiResponse<ChargeScheduleEditor>> = await apiClient.get(`${this.baseUrl}/charge-schedule/override`)
    const d = handleApiResponse(response) as ChargeScheduleEditor
    return { effective: d?.effective ?? [], override: d?.override ?? [] }
  }

  /** Save the tenant's L2 barème override. */
  async saveChargeScheduleOverride(items: ChargeScheduleItem[]): Promise<ChargeScheduleEditor> {
    const response: AxiosResponse<ApiResponse<ChargeScheduleEditor>> = await apiClient.put(`${this.baseUrl}/charge-schedule/override`, { items })
    const d = handleApiResponse(response) as ChargeScheduleEditor
    return { effective: d?.effective ?? [], override: d?.override ?? [] }
  }

  /** Clear the tenant's L2 barème override. */
  async resetChargeScheduleOverride(): Promise<ChargeScheduleEditor> {
    const response: AxiosResponse<ApiResponse<ChargeScheduleEditor>> = await apiClient.delete(`${this.baseUrl}/charge-schedule/override`)
    const d = handleApiResponse(response) as ChargeScheduleEditor
    return { effective: d?.effective ?? [], override: d?.override ?? [] }
  }

  /** Spin up a maintenance work order for a settlement line ("create repairs"). */
  async createSettlementRepair(moveEventId: string, lineId: string): Promise<LeaseSettlement> {
    const response: AxiosResponse<ApiResponse<LeaseSettlement>> = await apiClient.post(`${this.baseUrl}/${moveEventId}/settlement/lines/${lineId}/repair`, {})
    const d = handleApiResponse(response) as LeaseSettlement
    d.lines = d.lines ?? []
    return d
  }

  /** Resolved standard-charge schedule (barème) for pre-filling restoration lines. */
  async chargeSchedule(): Promise<ChargeScheduleItem[]> {
    const response: AxiosResponse<ApiResponse<ChargeScheduleItem[]>> = await apiClient.get(`${this.baseUrl}/charge-schedule`)
    return (handleApiResponse(response) as ChargeScheduleItem[]) ?? []
  }

  /** Finalize the settlement (emits the settlement event). */
  async finalizeSettlement(moveEventId: string): Promise<LeaseSettlement> {
    const response: AxiosResponse<ApiResponse<LeaseSettlement>> = await apiClient.post(`${this.baseUrl}/${moveEventId}/settlement/finalize`, {})
    const d = handleApiResponse(response) as LeaseSettlement
    d.lines = d.lines ?? []
    return d
  }

  /**
   * Agent-initiated deposit settlement for a move-out: computes (read-only, no
   * posting) the lease's deposit settlement via the existing lease endpoint. The
   * lease must be terminated — otherwise the API returns a precondition error the
   * caller surfaces. Deductions/finalize stay in the lease settlement flow.
   */
  async calculateDepositSettlement(leaseId: string): Promise<DepositSettlement> {
    const response: AxiosResponse<ApiResponse<DepositSettlement>> = await apiClient.post(`/leases/${leaseId}/settlement/calculate`, {})
    return handleApiResponse(response) as DepositSettlement
  }
}

export const moveEventService = new MoveEventService()
