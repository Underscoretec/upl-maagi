import { z } from 'zod'

import { toDay, toTimestamp, todayUtc } from './display'
import {
  COMMISSION_TYPES,
  ENGAGEMENT_TYPES,
  TIER_MODES,
  type ApiEngagement,
  type CommissionPayload,
  type CommissionType,
  type CreateEngagementPayload,
  type EngagementType,
  type UpdateEngagementPayload,
} from './types'

// Messages are i18n keys; FormMessage translates them.

/** "1 500", "1 500,5", "1500.5" → a number; NaN when it is not one. */
export function parseNumber(text: string): number {
  const cleaned = text
    .trim()
    .replace(/[\s\u00a0\u202f]/g, '')
    .replace(',', '.')
  return cleaned === '' ? Number.NaN : Number(cleaned)
}

const isDay = (value: string) => /^\d{4}-\d{2}-\d{2}$/.test(value)
const isRate = (text: string) => {
  const n = parseNumber(text)
  return Number.isFinite(n) && n >= 0 && n <= 100
}

/**
 * The commission types a service offers. Tax engagements take a fixed yearly
 * fee (the backend charges it once a year); an older tax engagement that
 * still has a percentage keeps it as an option until changed.
 */
export function commissionTypesFor(
  service: EngagementType,
  current?: CommissionType,
): readonly CommissionType[] {
  if (service !== 'tax') return COMMISSION_TYPES
  return current === 'percent' ? ['fixed', 'percent'] : ['fixed']
}

/** One band of a tiered commission, as typed. The last band's limit is ignored (open-ended). */
const tierRow = z.object({ up_to: z.string(), rate: z.string() })

/** Always check the dependent rules, even when another field is invalid, so every error shows at once. */
const always = { when: () => true }

/**
 * The engagement form (new and edit). Mirrors the backend's rules
 * (ValidateCommission, CloseOn) so the user sees them before saving.
 */
export const engagementFormSchema = z
  .object({
    property_id: z.string().min(1, { error: 'engagements.validation.propertyRequired' }),
    engagement_type: z.enum(ENGAGEMENT_TYPES),
    start_date: z
      .string()
      .min(1, { error: 'engagements.validation.startRequired' })
      .refine((value) => !value || isDay(value), { error: 'engagements.validation.dateInvalid' }),
    end_mode: z.enum(['open', 'date']),
    end_date: z.string(),
    commission_type: z.enum(COMMISSION_TYPES),
    commission_rate: z.string(),
    commission_amount: z.string(),
    tiers: z.array(tierRow),
    tier_mode: z.enum(TIER_MODES),
    /** Editing a running engagement's commission: the day it applies from. */
    effective_from: z.string(),
    notes: z.string().trim().max(2000, { error: 'engagements.validation.tooLong' }),
  })
  .superRefine((v, ctx) => {
    const issue = (path: (string | number)[], message: string) =>
      ctx.addIssue({ code: 'custom', path, message })

    if (v.end_mode === 'date') {
      if (!v.end_date) issue(['end_date'], 'engagements.validation.endRequired')
      else if (!isDay(v.end_date)) issue(['end_date'], 'engagements.validation.dateInvalid')
      else if (v.start_date && v.end_date < v.start_date) {
        issue(['end_date'], 'engagements.validation.endBeforeStart')
      }
    }

    if (v.commission_type === 'percent' && !isRate(v.commission_rate)) {
      issue(['commission_rate'], 'engagements.validation.rateInvalid')
    }
    if (v.commission_type === 'fixed') {
      const amount = parseNumber(v.commission_amount)
      if (!Number.isFinite(amount) || amount < 0) {
        issue(['commission_amount'], 'engagements.validation.amountInvalid')
      }
    }
    if (v.commission_type === 'tiered') {
      if (v.tiers.length === 0) issue(['tiers'], 'engagements.validation.tiersRequired')
      let previous = 0
      v.tiers.forEach((tier, i) => {
        if (!isRate(tier.rate)) issue(['tiers', i, 'rate'], 'engagements.validation.rateInvalid')
        if (i === v.tiers.length - 1) return // open-ended
        const limit = parseNumber(tier.up_to)
        if (!Number.isFinite(limit) || limit <= 0) {
          issue(['tiers', i, 'up_to'], 'engagements.validation.limitInvalid')
        } else if (limit <= previous) {
          issue(['tiers', i, 'up_to'], 'engagements.validation.limitNotAscending')
        } else {
          previous = limit
        }
      })
    }
    if (v.effective_from && !isDay(v.effective_from)) {
      issue(['effective_from'], 'engagements.validation.dateInvalid')
    }
  }, always)

export type EngagementFormInput = z.input<typeof engagementFormSchema>
export type EngagementFormValues = z.output<typeof engagementFormSchema>

/** Two empty bands: "up to …", then the open-ended rest. */
export const emptyTiers = () => [
  { up_to: '', rate: '' },
  { up_to: '', rate: '' },
]

/** A new engagement: today, open-ended, a rental at a percentage (tax: a fixed fee). */
export function emptyEngagementForm(
  values: { property_id?: string; engagement_type?: EngagementType } = {},
  today = todayUtc(),
): EngagementFormInput {
  const type = values.engagement_type ?? 'rental'
  return {
    property_id: values.property_id ?? '',
    engagement_type: type,
    start_date: today,
    end_mode: 'open',
    end_date: '',
    commission_type: type === 'tax' ? 'fixed' : 'percent',
    commission_rate: '',
    commission_amount: '',
    tiers: emptyTiers(),
    tier_mode: 'flat_by_band',
    effective_from: today,
    notes: '',
  }
}

const text = (value: number | null | undefined) =>
  value === null || value === undefined ? '' : String(value)

const asCommissionType = (value?: string): CommissionType =>
  (COMMISSION_TYPES as readonly string[]).includes(value ?? '')
    ? (value as CommissionType)
    : 'percent'

/** A saved engagement as form values. */
export function engagementToFormValues(e: ApiEngagement, today = todayUtc()): EngagementFormInput {
  const tiers = (e.commission_tiers ?? []).map((tier) => ({
    up_to: text(tier.up_to),
    rate: text(tier.rate),
  }))
  const type = (ENGAGEMENT_TYPES as readonly string[]).includes(e.engagement_type)
    ? (e.engagement_type as EngagementType)
    : 'rental'
  return {
    property_id: e.property_id,
    engagement_type: type,
    start_date: toDay(e.start_date),
    end_mode: e.end_date ? 'date' : 'open',
    end_date: toDay(e.end_date),
    commission_type: asCommissionType(e.commission_type),
    commission_rate: text(e.commission_rate),
    commission_amount: text(e.commission_amount),
    tiers: tiers.length > 0 ? tiers : emptyTiers(),
    tier_mode: e.commission_tier_mode === 'progressive' ? 'progressive' : 'flat_by_band',
    effective_from: today,
    notes: e.notes ?? '',
  }
}

/** The commission fields of the chosen type only; the last band is open-ended. */
export function commissionPayload(values: EngagementFormValues): CommissionPayload {
  if (values.commission_type === 'fixed') {
    return { commission_type: 'fixed', commission_amount: parseNumber(values.commission_amount) }
  }
  if (values.commission_type === 'tiered') {
    const last = values.tiers.length - 1
    return {
      commission_type: 'tiered',
      commission_tier_mode: values.tier_mode,
      commission_tiers: values.tiers.map((tier, i) => ({
        up_to: i === last ? null : parseNumber(tier.up_to),
        rate: parseNumber(tier.rate),
      })),
    }
  }
  return { commission_type: 'percent', commission_rate: parseNumber(values.commission_rate) }
}

/** POST /engagements for the form's values. The owner is the property's (set by the server). */
export function toCreatePayload(values: EngagementFormValues): CreateEngagementPayload {
  return {
    property_id: values.property_id,
    engagement_type: values.engagement_type,
    start_date: toTimestamp(values.start_date),
    ...(values.end_mode === 'date' ? { end_date: toTimestamp(values.end_date) } : {}),
    ...(values.notes ? { notes: values.notes } : {}),
    ...commissionPayload(values),
  }
}

/**
 * PATCH /engagements/{id} for the form's values. The commission is sent only
 * when it changed: each change is recorded as a new commission rule (on a
 * running engagement, from `effective_from`). An end date removed sends null.
 */
export function toUpdatePayload(
  values: EngagementFormValues,
  original: ApiEngagement,
): UpdateEngagementPayload {
  const changed = commissionChanged(values, original)
  const running = original.status === 'active' || original.status === 'paused'
  // A running engagement's start date is locked (ENGAGEMENT_START_DATE_LOCKED):
  // send it only when it was edited, never as a copy of the saved one.
  const startDate = toTimestamp(values.start_date)
  const startChanged = !original.start_date || toDay(original.start_date) !== values.start_date
  return {
    ...(!running || startChanged ? { start_date: startDate } : {}),
    end_date:
      values.end_mode === 'date'
        ? toTimestamp(values.end_date)
        : original.end_date
          ? null
          : undefined,
    notes: values.notes,
    ...(changed ? commissionPayload(values) : {}),
    ...(changed && running && values.effective_from
      ? { commission_effective_from: toTimestamp(values.effective_from) }
      : {}),
  }
}

/** True when the form's commission differs from the saved one (the form's input and output have the same shape). */
export function commissionChanged(values: EngagementFormInput, original: ApiEngagement): boolean {
  const now = commissionPayload(values as EngagementFormValues)
  const before = commissionPayload(engagementToFormValues(original) as EngagementFormValues)
  return JSON.stringify(now) !== JSON.stringify(before)
}

/**
 * Closing: the last day of the engagement. Not in the future, not before it
 * started (the backend refuses both).
 */
export const closeEngagementSchema = (start: string | undefined, today: string) =>
  z.object({
    end_date: z
      .string()
      .min(1, { error: 'engagements.validation.endRequired' })
      .refine((value) => !value || isDay(value), { error: 'engagements.validation.dateInvalid' })
      .refine((value) => !value || value <= today, { error: 'engagements.close.future' })
      .refine((value) => !value || !start || value >= start, {
        error: 'engagements.validation.endBeforeStart',
      }),
  })
