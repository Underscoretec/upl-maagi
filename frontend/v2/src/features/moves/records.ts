import { z } from 'zod'

import { api } from '@/lib/api'

import { KEY_ACTIONS, type KeyAction } from './types'

/**
 * Meter readings and key custody of a handover. Both are logs: the API adds to
 * them, and neither changes nor removes an entry.
 */
const E = 'moves.records.validation'
export const UNIT_MAX = 20
export const KEY_LABEL_MAX = 100
const KEY_COUNT_MAX = 999
const READING_MAX = 1e12

/**
 * What the dial says, as people write it: "14 523,5", "14523.5" and, in English,
 * "14,523". NaN when it is not a number.
 */
export function parseReading(text: string, locale: string): number {
  let cleaned = text.replace(/\s/g, '')
  // In English a comma before three digits groups thousands; in French it is decimal.
  if (!locale.startsWith('fr') && /^\d{1,3}(,\d{3})+(\.\d+)?$/.test(cleaned)) {
    cleaned = cleaned.replace(/,/g, '')
  }
  cleaned = cleaned.replace(',', '.')
  return /^\d+(\.\d+)?$/.test(cleaned) ? Number(cleaned) : Number.NaN
}

export const meterSchema = (locale: () => string) =>
  z.object({
    utility: z.string().min(1, `${E}.utility`),
    value: z.string().refine((text) => parseReading(text, locale()) <= READING_MAX, `${E}.value`),
    unit: z.string().trim().max(UNIT_MAX, `${E}.unit`),
  })
export type MeterValues = z.infer<ReturnType<typeof meterSchema>>

export const keySchema = z.object({
  label: z.string().trim().min(1, `${E}.label`).max(KEY_LABEL_MAX, `${E}.labelLong`),
  count: z.string().refine((text) => {
    const count = /^\d+$/.test(text.trim()) ? Number(text) : 0
    return count >= 1 && count <= KEY_COUNT_MAX
  }, `${E}.count`),
  action: z.enum(KEY_ACTIONS),
})
export interface KeyValues {
  label: string
  count: string
  action: KeyAction
}

const path = (id: string, suffix: string) => `/move-events/${encodeURIComponent(id)}/${suffix}`

export const addMeterReading = (id: string, values: MeterValues, locale: string) =>
  api.post<unknown>(path(id, 'meter-readings'), {
    utility: values.utility,
    value: parseReading(values.value, locale),
    unit: values.unit,
  })

export const addKeyCustody = (id: string, values: KeyValues) =>
  api.post<unknown>(path(id, 'keys'), {
    label: values.label,
    count: Number(values.count),
    action: values.action,
  })
