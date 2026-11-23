import type { PaymentMethodRequiredField } from '@/types/payments'
import type {
  PaymentMethodCatalogSource,
  PaymentMethodCatalogPutEntry,
} from '@/services/paymentMethodCatalogApi'

/**
 * Editor's working-copy row shape. Wire-identical to
 * customizations.PaymentMethodWithProvenance (the GET response) plus nothing
 * extra — reset-pending state is tracked separately by the component (a
 * Set<code>), not on the row, so this stays a pure data shape that's easy to
 * unit test independent of any UI concern.
 */
export interface PaymentMethodCatalogRow {
  code: string
  label_en: string
  label_fr: string
  sort_order: number
  settles_async: boolean
  requires_fields: PaymentMethodRequiredField[]
  enabled: boolean
  source: PaymentMethodCatalogSource
}

/**
 * Renumbers sort_order for the whole list using a step of 10 (matches the
 * backend seed data step — see 20260816140018_seed_payment_methods_country_pack.sql),
 * leaving headroom for future manual insertions. Returns a new array; does
 * not mutate the input.
 */
export function renumberSortOrder(rows: PaymentMethodCatalogRow[]): PaymentMethodCatalogRow[] {
  return rows.map((row, idx) => ({ ...row, sort_order: (idx + 1) * 10 }))
}

/** Moves the row at `idx` up one position and renumbers. No-op at the top / out of range. */
export function moveRowUp(rows: PaymentMethodCatalogRow[], idx: number): PaymentMethodCatalogRow[] {
  if (idx <= 0 || idx >= rows.length) return rows
  const next = [...rows]
  const tmp = next[idx - 1]
  next[idx - 1] = next[idx]
  next[idx] = tmp
  return renumberSortOrder(next)
}

/** Moves the row at `idx` down one position and renumbers. No-op at the bottom / out of range. */
export function moveRowDown(rows: PaymentMethodCatalogRow[], idx: number): PaymentMethodCatalogRow[] {
  if (idx < 0 || idx >= rows.length - 1) return rows
  const next = [...rows]
  const tmp = next[idx + 1]
  next[idx + 1] = next[idx]
  next[idx] = tmp
  return renumberSortOrder(next)
}

/**
 * True when a `default`-sourced row has diverged from the baseline snapshot
 * captured at load time — enabled toggled, either label edited, or its
 * position (sort_order) changed via reorder.
 */
export function isRowDirty(row: PaymentMethodCatalogRow, baseline: PaymentMethodCatalogRow): boolean {
  return (
    row.enabled !== baseline.enabled ||
    row.label_en !== baseline.label_en ||
    row.label_fr !== baseline.label_fr ||
    row.sort_order !== baseline.sort_order
  )
}

/**
 * Resolves what source badge a row should display *in the current editing
 * session* — which can differ from the server-reported `row.source` the
 * moment the user edits a pristine `default` row (it becomes an in-progress
 * override before it's ever saved).
 */
export function displaySource(
  row: PaymentMethodCatalogRow,
  baselineByCode: Map<string, PaymentMethodCatalogRow>
): PaymentMethodCatalogSource {
  if (row.source !== 'default') return row.source
  const baseline = baselineByCode.get(row.code)
  if (!baseline) return row.source
  return isRowDirty(row, baseline) ? 'override' : 'default'
}

/**
 * Builds the PUT /settings/payment-method-catalog payload — every row
 * that represents a tenant override:
 *
 *  - `custom` and `override` rows are ALWAYS included. PUT is a full-replace
 *    of the tenant's L2 list, so omitting an existing override would
 *    silently drop it and revert the method to its L0/L1 baseline the
 *    instant the user saves ANY unrelated change.
 *  - `default` rows are included ONLY when the user changed something
 *    (enable/disable, relabel, or reorder) relative to the baseline
 *    snapshot captured at load time. Sending pristine defaults would freeze
 *    them at their current inherited values (L2 shadowing), silently
 *    preventing a future country-pack label/availability change from ever
 *    reaching this tenant again.
 *
 * `excludedCodes` lets the caller drop rows the user flagged with "Reset to
 * inherited" this session — omitting them from the payload is exactly what
 * removes the tenant's L2 override for that code.
 */
export function buildPaymentMethodCatalogPayload(
  rows: PaymentMethodCatalogRow[],
  baselineByCode: Map<string, PaymentMethodCatalogRow>,
  excludedCodes: ReadonlySet<string> = new Set()
): PaymentMethodCatalogPutEntry[] {
  return rows
    .filter((row) => !excludedCodes.has(row.code))
    .filter((row) => {
      if (row.source !== 'default') return true
      const baseline = baselineByCode.get(row.code)
      if (!baseline) return true
      return isRowDirty(row, baseline)
    })
    .map(({ code, label_en, label_fr, sort_order, settles_async, requires_fields, enabled }) => ({
      code,
      label_en,
      label_fr,
      sort_order,
      settles_async,
      requires_fields,
      enabled,
    }))
}
