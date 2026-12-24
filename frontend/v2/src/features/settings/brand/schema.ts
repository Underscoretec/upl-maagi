import { z } from 'zod'

import type { ApiBrandSettings, BrandUpdate } from '@/features/branding/api'
import { parseHex, toHex } from '@/lib/brand'
import { phoneError } from '@/lib/phone'
import type { ImageChange, ImageName } from './image'

/** Text fields and their lengths: the database's column sizes (the address has none: 500). */
export const TEXT_LIMITS = {
  company_name: 255,
  company_tagline: 255,
  company_email: 255,
  company_phone: 50,
  company_website: 255,
  company_address: 500,
  tax_id: 100,
} as const

export const COLOR_FIELDS = ['primary_color', 'secondary_color', 'accent_color'] as const
export type ColorField = (typeof COLOR_FIELDS)[number]
export type BrandField = keyof typeof TEXT_LIMITS | ColorField
export type BrandValues = Record<BrandField, string>
/** Everything the form holds. */
export type BrandFormValues = BrandValues & Record<ImageName, ImageChange>
export const NO_IMAGE_CHANGE: Record<ImageName, ImageChange> = { logo: null, stamp: null }

const FIELDS = [...(Object.keys(TEXT_LIMITS) as (keyof typeof TEXT_LIMITS)[]), ...COLOR_FIELDS]
const isColor = (field: BrandField): field is ColorField =>
  (COLOR_FIELDS as readonly string[]).includes(field)

/** "#rrggbb" for anything that reads as a hex colour, otherwise what was typed. */
export function normalizeColor(value: string): string {
  const rgb = parseHex(value)
  return rgb ? toHex(rgb) : value.trim()
}

const clean = (field: BrandField, value: string) =>
  isColor(field) ? normalizeColor(value) : value.trim()

export function brandValues(brand: ApiBrandSettings): BrandValues {
  return Object.fromEntries(
    FIELDS.map((field) => [field, clean(field, brand[field] ?? '')]),
  ) as BrandValues
}

/** Only what the person changed, ready for PUT. */
export function brandChanges(
  values: BrandValues & Partial<Record<ImageName, ImageChange>>,
  saved: BrandValues,
): BrandUpdate {
  const changes: BrandUpdate = Object.fromEntries(
    FIELDS.map((field) => [field, clean(field, values[field] ?? '')] as const).filter(
      ([field, value]) => value !== saved[field],
    ),
  )
  for (const name of ['logo', 'stamp'] as const) {
    const image = values[name]
    if (image === '') changes[`${name}_url`] = ''
    else if (image) changes[`${name}_base64`] = image.slice(image.indexOf(',') + 1)
  }
  return changes
}

function isWebAddress(value: string): boolean {
  try {
    const url = new URL(value)
    return ['http:', 'https:'].includes(url.protocol) && url.hostname.includes('.')
  } catch {
    return false
  }
}

function problem(field: BrandField, value: string): string | null {
  if (isColor(field)) {
    // The API ignores an empty colour: it cannot be cleared, only replaced.
    return parseHex(value) ? null : 'settings.brand.validation.color'
  }
  if (!value) return null
  if (value.length > TEXT_LIMITS[field]) return 'settings.brand.validation.tooLong'
  if (field === 'company_email' && !z.email().safeParse(value).success)
    return 'settings.brand.validation.email'
  if (field === 'company_website' && !isWebAddress(value))
    return 'settings.brand.validation.website'
  if (field === 'company_phone') return phoneError(value)
  return null
}

/** Whether the form would accept this value. */
export const isAcceptable = (field: BrandField, value: string) => !problem(field, value)

/**
 * A field is checked only once it differs from what is saved: an old value the
 * API accepted (a website without https…) must not block saving something else.
 */
export function brandSchema(saved: BrandValues) {
  // Files are checked when they are chosen (image.ts), so they only pass through.
  const image = z.string().nullable().default(null)
  return z
    .object({
      ...(Object.fromEntries(FIELDS.map((field) => [field, z.string().default('')])) as Record<
        BrandField,
        z.ZodDefault<z.ZodString>
      >),
      logo: image,
      stamp: image,
    })
    .superRefine((values, ctx) => {
      for (const field of FIELDS) {
        const value = clean(field, values[field])
        if (value === saved[field]) continue
        const message = problem(field, value)
        if (message) ctx.addIssue({ code: 'custom', path: [field], message })
      }
    })
}
