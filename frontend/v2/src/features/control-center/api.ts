import { api } from '@/lib/api'
import { isApiError } from '@/lib/api/errors'
import type { ControlCenter, CountedMoney, MonthEndClose } from './types'

export const controlCenterKeys = {
  all: ['control-center'] as const,
  month: (month: string) => ['control-center', month] as const,
}

const counted = (value: Partial<CountedMoney> | undefined): CountedMoney => ({
  amount: value?.amount ?? 0,
  count: value?.count ?? 0,
  currency: value?.currency ?? '',
})

/**
 * The month's cockpit (GET /reporting/control-center, financial:view on the
 * whole answer). `month` is YYYY-MM, '' for this month. Go sends nil slices as
 * null and a missing block counts as empty, as in the old app.
 */
export async function getControlCenter(
  month: string,
  signal?: AbortSignal,
): Promise<ControlCenter> {
  const data = await api.get<Partial<ControlCenter> | null>('/reporting/control-center', {
    query: { month: month || undefined },
    signal,
  })
  const close = data?.month_end_close
  return {
    expected_income: {
      amount: data?.expected_income?.amount ?? 0,
      currency: data?.expected_income?.currency ?? '',
    },
    reconciled_receipts: {
      ...counted(data?.reconciled_receipts),
      rate_percent: data?.reconciled_receipts?.rate_percent ?? 0,
    },
    funds_in_transit: counted(data?.funds_in_transit),
    amount_to_pay: counted(data?.amount_to_pay),
    receivables: {
      to_match: counted(data?.receivables?.to_match),
      to_reconcile: data?.receivables?.to_reconcile ?? 0,
      to_process: data?.receivables?.to_process ?? 0,
      awaiting_reconciliation: data?.receivables?.awaiting_reconciliation ?? 0,
    },
    payables: {
      ready: counted(data?.payables?.ready),
      blocked: counted(data?.payables?.blocked),
      owners_ready: data?.payables?.owners_ready ?? 0,
      suppliers_ready: data?.payables?.suppliers_ready ?? 0,
      batches_awaiting_approval: data?.payables?.batches_awaiting_approval ?? 0,
    },
    cycle_stepper: data?.cycle_stepper ?? [],
    exceptions: data?.exceptions ?? [],
    exceptions_count: data?.exceptions_count ?? 0,
    upcoming_deadlines: data?.upcoming_deadlines ?? [],
    statements: {
      owner_verified: data?.statements?.owner_verified ?? 0,
      owner_to_correct: data?.statements?.owner_to_correct ?? 0,
      owner_errors: data?.statements?.owner_errors ?? 0,
      renter_total: data?.statements?.renter_total ?? 0,
      renter_delivered: data?.statements?.renter_delivered ?? 0,
      renter_errors: data?.statements?.renter_errors ?? 0,
    },
    month_end_close: {
      enabled: close?.enabled ?? true,
      period_month: close?.period_month ?? '',
      percent_complete: close?.percent_complete ?? 0,
      tasks: close?.tasks ?? [],
    },
    is_current_month: data?.is_current_month ?? true,
    last_updated: data?.last_updated ?? '',
  }
}

/**
 * Ticks or unticks a month-end task done by hand, for this month
 * (PATCH /reporting/control-center/close, financial:view). The backend refuses
 * the automatic tasks.
 */
export async function toggleCloseTask(taskKey: string, done: boolean): Promise<MonthEndClose> {
  return api.patch<MonthEndClose>('/reporting/control-center/close', { task_key: taskKey, done })
}

/** The message for a failed read or tick. */
export function controlCenterErrorKey(error: unknown, fallback: string): string {
  if (isApiError(error)) {
    if (error.status === 403) return 'controlCenter.errors.forbidden'
    if (error.status === 503) return 'controlCenter.errors.closeUnavailable'
    if (error.code === 'network_error') return 'controlCenter.errors.network'
  }
  return fallback
}
