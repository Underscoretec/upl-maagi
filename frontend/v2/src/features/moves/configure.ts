import { z } from 'zod'

import { isAmount, toMinor } from '@/features/leases/create/schema'
import { currencyDigits } from '@/features/properties/create/units'
import { api, ApiError, isApiError } from '@/lib/api'

/**
 * The agency's own inspection checklist and standard charges (move:configure):
 * each is an override of what the country pack and platform give.
 */
export const SECTIONS = ['meters', 'scale', 'rooms'] as const
export type Section = (typeof SECTIONS)[number]

export interface Entry {
  code: string
  label: string
}
export interface Meter extends Entry {
  unit: string
}
export interface Room extends Entry {
  items: Entry[]
}
export interface Checklist {
  meters: Meter[]
  scale: Entry[]
  rooms: Room[]
}
export interface ChecklistEditor {
  /** What handovers use now. */
  effective: Checklist
  /** The agency's own sections; an empty one is inherited. */
  override: Checklist
}
export interface ChecklistValues extends Checklist {
  custom: Record<Section, boolean>
}

export interface Charge {
  code: string
  label: string
  /** Minor units. */
  amount: number
  currency: string
}
export interface ChargeEditor {
  effective: Charge[]
  override: Charge[]
}
export interface ChargeRow {
  code: string
  label: string
  /** Major units, as typed. */
  amount: string
  /** The row's own currency; '' is the agency's. */
  currency: string
}

export const configureKeys = {
  checklist: () => ['moves', 'configure', 'checklist'] as const,
  charges: () => ['moves', 'configure', 'charges'] as const,
}

const CHECKLIST = '/move-events/inspection-template/override'
const CHARGES = '/move-events/charge-schedule/override'

const text = (value: unknown) => (typeof value === 'string' ? value.trim() : '')
type Raw = Record<string, unknown>
const rows = (value: unknown): Raw[] =>
  Array.isArray(value) ? value.filter((row): row is Raw => !!row && typeof row === 'object') : []
const unreadable = () => new ApiError(502, 'invalid_response', 'The configuration cannot be read')

const entry = (raw: Raw): Entry => ({
  code: text(raw.code) || text(raw.key),
  label: text(raw.label),
})

function toChecklist(raw: unknown): Checklist {
  const data = (raw ?? {}) as Raw
  return {
    meters: rows(data.meters).map((row) => ({ ...entry(row), unit: text(row.unit) })),
    scale: rows(data.condition_scale).map(entry),
    rooms: rows(data.rooms).map((row) => ({ ...entry(row), items: rows(row.items).map(entry) })),
  }
}

/** An answer without both halves is an error: saving over it could wipe the agency's own. */
function toChecklistEditor(data: { effective?: unknown; override?: unknown } | null) {
  if (!data?.effective || !data.override) throw unreadable()
  return { effective: toChecklist(data.effective), override: toChecklist(data.override) }
}

export const getChecklistEditor = async (signal?: AbortSignal): Promise<ChecklistEditor> =>
  toChecklistEditor(await api.get(CHECKLIST, { signal }))

/** The reason goes in the body and, as plain ASCII, in the header, as the old page sent it. */
const reasonHeaders = (reason: string) => ({
  'X-Change-Reason': reason
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/[\r\n]+/g, ' ')
    .replace(/[^\x20-\x7e]/g, '?'),
})

const optional = (value: string) => value.trim() || undefined

/** Only the customised sections are sent; an empty one is inherited. */
export function checklistPayload({ custom, meters, scale, rooms }: ChecklistValues) {
  const item = (row: Entry) => ({ key: row.code.trim(), label: optional(row.label) })
  return {
    meters: custom.meters
      ? meters.map((row) => ({
          code: row.code.trim(),
          unit: optional(row.unit),
          label: optional(row.label),
        }))
      : [],
    condition_scale: custom.scale
      ? scale.map((row) => ({ code: row.code.trim(), label: optional(row.label) }))
      : [],
    rooms: custom.rooms
      ? rooms.map((room) => ({ ...item(room), items: room.items.map(item) }))
      : [],
  }
}

export const saveChecklist = (values: ChecklistValues, reason: string) =>
  api.put<unknown>(
    CHECKLIST,
    { ...checklistPayload(values), reason },
    { headers: reasonHeaders(reason) },
  )

export const resetChecklist = (reason: string) =>
  api.delete<unknown>(CHECKLIST, { body: { reason }, headers: reasonHeaders(reason) })

/** A plain copy: query data is a proxy, which structuredClone refuses. */
export const copy = <T>(value: T): T => JSON.parse(JSON.stringify(value)) as T

/** A section's starting rows: the agency's own, else what it inherits. */
export function sectionRows<S extends Section>(editor: ChecklistEditor, section: S): Checklist[S] {
  const own = editor.override[section]
  return copy(own.length ? own : editor.effective[section])
}

export function checklistValues(editor: ChecklistEditor): ChecklistValues {
  return {
    custom: {
      meters: editor.override.meters.length > 0,
      scale: editor.override.scale.length > 0,
      rooms: editor.override.rooms.length > 0,
    },
    meters: sectionRows(editor, 'meters'),
    scale: sectionRows(editor, 'scale'),
    rooms: sectionRows(editor, 'rooms'),
  }
}

const E = 'moves.configure.validation'
export const CODE_MAX = 100
export const UNIT_MAX = 20

const code = z.string()
const label = z.string().max(CODE_MAX, `${E}.tooLong`)
const entrySchema = z.object({ code, label })

/** Codes are required and unique in their list; a custom section has at least one row. */
export const checklistSchema = z
  .object({
    custom: z.object({ meters: z.boolean(), scale: z.boolean(), rooms: z.boolean() }),
    meters: z.array(entrySchema.extend({ unit: z.string().max(UNIT_MAX, `${E}.tooLong`) })),
    scale: z.array(entrySchema),
    rooms: z.array(entrySchema.extend({ items: z.array(entrySchema) })),
  })
  .superRefine((values, context) => {
    const issue = (path: (string | number)[], message: string) =>
      context.addIssue({ code: 'custom', path, message: `${E}.${message}` })
    const codes = (list: Entry[], path: (string | number)[]) => {
      const seen = new Set<string>()
      list.forEach((row, index) => {
        const value = row.code.trim()
        const at = [...path, index, 'code']
        if (!value) issue(at, 'code')
        else if (value.length > CODE_MAX) issue(at, 'tooLong')
        else if (seen.has(value)) issue(at, 'duplicate')
        seen.add(value)
      })
    }
    for (const section of SECTIONS) {
      if (!values.custom[section]) continue
      if (!values[section].length) issue([section], 'empty')
      codes(values[section], [section])
    }
    if (values.custom.rooms) {
      values.rooms.forEach((room, index) => {
        if (!room.items.length) issue(['rooms', index, 'items'], 'noItems')
        codes(room.items, ['rooms', index, 'items'])
      })
    }
  })

export const REASON_MIN = 5
export const REASON_MAX = 500
export const reasonSchema = z.object({
  reason: z.string().trim().min(REASON_MIN, `${E}.reason`).max(REASON_MAX, `${E}.tooLong`),
})

function toCharge(raw: Raw): Charge {
  const money = (raw.default_amount ?? {}) as Raw
  if (typeof money.amount !== 'number' || !text(money.currency)) throw unreadable()
  return {
    code: text(raw.code),
    label: text(raw.label),
    amount: money.amount,
    currency: text(money.currency),
  }
}

export async function getChargeEditor(signal?: AbortSignal): Promise<ChargeEditor> {
  const data = await api.get<{ effective?: unknown; override?: unknown } | null>(CHARGES, {
    signal,
  })
  if (!data || data.effective === undefined || data.override === undefined) throw unreadable()
  return {
    effective: rows(data.effective).map(toCharge),
    override: rows(data.override).map(toCharge),
  }
}

export const chargeRow = (charge: Charge): ChargeRow => ({
  code: charge.code,
  label: charge.label,
  amount: String(charge.amount / toMinor('1', charge.currency)),
  currency: charge.currency,
})

/**
 * A typed amount as `toMinor` reads it. In English "30,000" is thirty thousand. A
 * separator before three digits is refused ('') rather than saved as 30: always in
 * a currency with no decimals, and in French also in one with two.
 */
export function typedAmount(text: string, currency: string, locale: string): string {
  let cleaned = text.replace(/\s/g, '')
  if (!locale.startsWith('fr') && /^\d{1,3}(,\d{3})+(\.\d+)?$/.test(cleaned)) {
    cleaned = cleaned.replace(/,/g, '')
  }
  const digits = currencyDigits(currency)
  const grouped = /[.,]\d{3}$/.test(cleaned)
  return grouped && (!digits || (locale.startsWith('fr') && digits < 3)) ? '' : cleaned
}

export const chargePayload = (items: ChargeRow[], currency: string, locale: string) =>
  items.map((row) => {
    const own = row.currency || currency
    return {
      code: row.code.trim(),
      label: row.label.trim(),
      default_amount: {
        amount: toMinor(typedAmount(row.amount, own, locale), own),
        currency: own,
      },
    }
  })

export const saveCharges = (items: ChargeRow[], currency: string, locale: string) =>
  api.put<unknown>(CHARGES, { items: chargePayload(items, currency, locale) })

export const resetCharges = () => api.delete<unknown>(CHARGES)

const AMOUNT_MAX = 1e12
export const chargesSchema = (currency: () => string, locale: () => string) =>
  z
    .object({
      items: z.array(
        z.object({
          code,
          label,
          amount: z.string(),
          currency: z.string(),
        }),
      ),
    })
    .superRefine(({ items }, context) => {
      const seen = new Set<string>()
      items.forEach((row, index) => {
        const issue = (field: string, message: string) =>
          context.addIssue({
            code: 'custom',
            path: ['items', index, field],
            message: `${E}.${message}`,
          })
        const value = row.code.trim()
        if (!value) issue('code', 'code')
        else if (value.length > CODE_MAX) issue('code', 'tooLong')
        else if (seen.has(value)) issue('code', 'duplicate')
        seen.add(value)
        const own = row.currency || currency()
        const amount = typedAmount(row.amount, own, locale())
        if (!isAmount(amount, own, true) || toMinor(amount, own) > AMOUNT_MAX) {
          issue('amount', 'amount')
        }
      })
    })

/** The words for a configuration that did not load or save. */
export function configureErrorKey(error: unknown, doing: 'load' | 'save'): string {
  const E = 'moves.configure.errors'
  if (!isApiError(error)) return `${E}.${doing}`
  if (error.code === 'network_error') return `${E}.network`
  if (error.status === 400) return `${E}.invalid`
  if (error.status === 403) return `${E}.forbidden`
  if (error.status === 429) return 'moves.errors.rateLimited'
  if (error.status === 503) return `${E}.unavailable`
  return `${E}.${doing}`
}
