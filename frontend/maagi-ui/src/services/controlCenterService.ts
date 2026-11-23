/**
 * Financial Control Center cockpit API — a single-call, agency-wide
 * financial cockpit aggregating collections + disbursements into KPI cards,
 * a derived 6-step cycle stepper, a cross-type priority-exceptions queue,
 * tenant-statement counters, upcoming deadlines and a month-end close
 * checklist.
 *
 * Backend: internal/modules/reporting/api/handlers/kpi_handler.go (GetControlCenter)
 * Permission: financial:view — gated on the WHOLE response (403, not a
 * zeroed/degraded 200, for a caller lacking it).
 */

import type { AxiosResponse } from 'axios'
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type { ControlCenterResponse } from '@/types/controlCenter'
import {
  EMPTY_CONTROL_CENTER_KPI,
  EMPTY_RECONCILED_RECEIPTS,
  EMPTY_EXPECTED_INCOME,
  EMPTY_RECEIVABLES,
  EMPTY_PAYABLES,
  EMPTY_STATEMENTS,
  EMPTY_MONTH_END_CLOSE,
} from '@/types/controlCenter'

export class ControlCenterService {
  private readonly baseUrl = '/reporting/control-center'

  /**
   * Fetch the Control Center cockpit for `month` ("YYYY-MM"), or the current
   * month when omitted. Coalesces possibly-null arrays (Go nil slices
   * serialize as JSON `null`) and backfills any omitted block defensively,
   * mirroring CollectionsService.list().
   */
  async getControlCenter(month?: string): Promise<ControlCenterResponse> {
    const response: AxiosResponse<ApiResponse<ControlCenterResponse>> = month
      ? await apiClient.get(this.baseUrl, { params: { month } })
      : await apiClient.get(this.baseUrl)
    const data = handleApiResponse(response)
    return {
      amount_to_pay: data?.amount_to_pay ?? EMPTY_CONTROL_CENTER_KPI,
      funds_in_transit: data?.funds_in_transit ?? EMPTY_CONTROL_CENTER_KPI,
      reconciled_receipts: data?.reconciled_receipts ?? EMPTY_RECONCILED_RECEIPTS,
      expected_income: data?.expected_income ?? EMPTY_EXPECTED_INCOME,
      receivables: {
        to_match: data?.receivables?.to_match ?? EMPTY_RECEIVABLES.to_match,
        to_reconcile: data?.receivables?.to_reconcile ?? 0,
        to_process: data?.receivables?.to_process ?? 0,
        awaiting_reconciliation: data?.receivables?.awaiting_reconciliation ?? 0,
      },
      payables: {
        ready: data?.payables?.ready ?? EMPTY_PAYABLES.ready,
        blocked: data?.payables?.blocked ?? EMPTY_PAYABLES.blocked,
        owners_ready: data?.payables?.owners_ready ?? 0,
        suppliers_ready: data?.payables?.suppliers_ready ?? 0,
        batches_awaiting_approval: data?.payables?.batches_awaiting_approval ?? 0,
      },
      cycle_stepper: data?.cycle_stepper ?? [],
      exceptions: data?.exceptions ?? [],
      exceptions_count: data?.exceptions_count ?? 0,
      upcoming_deadlines: data?.upcoming_deadlines ?? [],
      statements: data?.statements ?? EMPTY_STATEMENTS,
      month_end_close: data?.month_end_close ?? EMPTY_MONTH_END_CLOSE,
      is_current_month: data?.is_current_month ?? true,
      last_updated: data?.last_updated ?? '',
    }
  }

  /**
   * Toggle a MANUAL month-end close task (PATCH /reporting/control-center/close).
   * The backend rejects AUTO tasks and unknown keys — callers should only
   * invoke this for `month_end_close.tasks[]` entries where `auto === false`.
   */
  async toggleCloseTask(taskKey: string, done: boolean): Promise<void> {
    await apiClient.patch(`${this.baseUrl}/close`, { task_key: taskKey, done })
  }
}

export const controlCenterService = new ControlCenterService()
