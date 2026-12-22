import type { Ref } from 'vue'
import { useFormValues } from 'vee-validate'
import { z } from 'zod'

import { PROPERTY_TYPES } from '../types'
import { FALLBACK_COUNTRY } from '@/features/agency/useAgencyCurrency'
import { DEFAULT_CURRENCY, validateUnits, type UnitRow } from './units'

// Messages are i18n keys; FormMessage translates them.
const V = 'properties.create.validation'

/** Types the form offers ("unknown" is for imports). */
export const CREATE_PROPERTY_TYPES = PROPERTY_TYPES.filter((type) => type !== 'unknown')

/** The backend makes these multi-unit whatever the form says (IsInherentlyMultiUnit). */
export const ALWAYS_MULTI_UNIT: readonly string[] = ['building', 'concession']

/**
 * Feature checkboxes, by group. Keys are the backend's PropertyFeatures and
 * PropertyUtilities fields; `furnished` sets furnishing, and the ones with no
 * field of their own (basement, attic) go in features.additional_features.
 */
export const FEATURE_GROUPS = {
  interior: [
    'furnished',
    'has_air_conditioning',
    'has_central_heating',
    'has_fireplace',
    'has_storage',
    'basement',
    'attic',
  ],
  exterior: [
    'has_garden',
    'has_pool',
    'has_balcony',
    'has_terrace',
    'has_elevator',
    'has_security',
    'pet_friendly',
    'accessible_design',
  ],
  utilities: ['electricity', 'water', 'gas', 'internet', 'cable_tv', 'waste_collection'],
} as const
export type FeatureKey = (typeof FEATURE_GROUPS)[keyof typeof FEATURE_GROUPS][number]

const text = (max: number) =>
  z
    .string()
    .trim()
    .max(max, { error: `${V}.tooLong` })

const isNumber = (value: string) => value !== '' && Number.isFinite(Number(value.replace(',', '.')))
/** Parse "12,5" or "12.5"; empty is undefined. */
export const toNumber = (value: string) => (value ? Number(value.replace(',', '.')) : undefined)

/** An optional whole number between min and max, typed as text. */
const wholeNumber = (min: number, max: number) =>
  text(10).refine((v) => !v || (/^\d+$/.test(v) && Number(v) >= min && Number(v) <= max), {
    error: `${V}.wholeNumber`,
  })

/** An optional decimal between min and max, typed as text. */
const decimal = (min: number, max: number, error: string) =>
  text(20).refine((v) => !v || (isNumber(v) && toNumber(v)! >= min && toNumber(v)! <= max), {
    error,
  })

const isUrl = (value: string) => {
  try {
    const url = new URL(value)
    return url.protocol === 'https:' || url.protocol === 'http:'
  } catch {
    return false
  }
}

/** Check the cross-field rules even when a field is invalid, so every error shows at once. */
const always = { when: () => true }

/**
 * The new-property form, all four steps. Numbers stay text here (as typed);
 * payload.ts converts them. Required by the backend: title, type, city,
 * country and the owner; required by the design: the area and one way to
 * locate the property.
 */
const unitRowSchema = z.object({
  key: z.string(),
  id: z.string().optional(),
  unit_number: z.string(),
  unit_type: z.string(),
  floor: z.string(),
  bedrooms: z.string(),
  bathrooms: z.string(),
  area: z.string(),
  rent: z.string(),
  status: z.string().optional(),
  error: z.string().optional(),
}) satisfies z.ZodType<UnitRow>

/**
 * The form for a currency: the units' rents may only have its decimals
 * (XOF none, EUR two).
 */
export const makePropertyFormSchema = (currency: string) =>
  z
    .object({
      // Step 1: description and address
      property_type: z
        .string()
        // Any type the backend knows: a saved property may be "unknown" (imports).
        .refine((v) => (PROPERTY_TYPES as readonly string[]).includes(v), {
          error: `${V}.typeRequired`,
        }),
      title: text(200).min(1, { error: `${V}.titleRequired` }),
      unit_configuration: z.enum(['single', 'multiple']),
      description: text(2000),
      total_area: text(20).refine((v) => isNumber(v) && toNumber(v)! > 0, {
        error: `${V}.areaRequired`,
      }),
      bedrooms: wholeNumber(0, 100),
      bathrooms: wholeNumber(0, 100),
      year_built: wholeNumber(1800, new Date().getFullYear() + 5),
      latitude: decimal(-90, 90, `${V}.latitude`),
      longitude: decimal(-180, 180, `${V}.longitude`),
      country: z.string().length(2),
      street: text(200),
      city: text(100).min(1, { error: `${V}.cityRequired` }),
      landmark: text(200),
      commune: text(100),
      location_description: text(500),
      cadastral_reference: text(100),
      lot_number: text(50),
      block: text(50),
      parcel: text(50),
      // Step 2: owner
      owner_id: z.string().min(1, { error: `${V}.ownerRequired` }),
      // '' for none. Only ids the picker offers (the agency's staff) can be set.
      manager_id: z.string().max(64),
      // Step 3: features and photos (the photos themselves live outside the form)
      features: z.array(z.string()),
      virtual_tour_url: text(500).refine((v) => !v || isUrl(v), { error: `${V}.url` }),
      // Step "units" (multi-unit properties): the table's rows, as typed
      units: z.array(unitRowSchema),
      // Step 4
      confirmed: z.boolean(),
    })
    .refine((v) => !!v.latitude === !!v.longitude, {
      path: ['longitude'],
      error: `${V}.coordinatesPair`,
      ...always,
    })
    .refine(
      (v) =>
        !!(
          v.street ||
          v.cadastral_reference ||
          v.location_description ||
          (v.latitude && v.longitude)
        ),
      { path: ['street'], error: `${V}.locationRequired`, ...always },
    )
    .refine(
      (v) => !ALWAYS_MULTI_UNIT.includes(v.property_type) || v.unit_configuration === 'multiple',
      {
        path: ['unit_configuration'],
        error: `${V}.multiUnitType`,
        ...always,
      },
    )
    .refine((v) => v.confirmed, { path: ['confirmed'], error: `${V}.confirm`, ...always })
    // The units' own rules (units.ts), on each cell; only when the property has several.
    .superRefine((v, ctx) => {
      if (v.unit_configuration !== 'multiple') return
      const errors = validateUnits(v.units, currency)
      v.units.forEach((row, index) => {
        for (const [field, message] of Object.entries(errors[row.key] ?? {})) {
          ctx.addIssue({ code: 'custom', path: ['units', index, field], message })
        }
      })
    }, always)

/** The schema's shape, for types and for the default currency. */
export const propertyFormSchema = makePropertyFormSchema(DEFAULT_CURRENCY)

export type PropertyFormInput = z.input<typeof propertyFormSchema>
export type PropertyFormValues = z.output<typeof propertyFormSchema>
export type PropertyFormField = keyof PropertyFormInput

/** Country of a form before the agency's own is known (PropertyForm sets it from GET /tenants/current). */
export const DEFAULT_COUNTRY = FALLBACK_COUNTRY

export const EMPTY_PROPERTY: PropertyFormInput = {
  property_type: '',
  title: '',
  unit_configuration: 'single',
  description: '',
  total_area: '',
  bedrooms: '',
  bathrooms: '',
  year_built: '',
  latitude: '',
  longitude: '',
  country: DEFAULT_COUNTRY,
  street: '',
  city: '',
  landmark: '',
  commune: '',
  location_description: '',
  cadastral_reference: '',
  lot_number: '',
  block: '',
  parcel: '',
  owner_id: '',
  manager_id: '',
  features: [],
  virtual_tour_url: '',
  units: [],
  confirmed: false,
}

/** Every step; "units" only shows for a multi-unit property (see stepsFor). */
export const STEPS = ['description', 'owner', 'features', 'units', 'review'] as const
export type Step = (typeof STEPS)[number]

/** The fields each step checks before moving on. */
export const STEP_FIELDS: Record<Step, PropertyFormField[]> = {
  description: [
    'property_type',
    'title',
    'unit_configuration',
    'description',
    'total_area',
    'bedrooms',
    'bathrooms',
    'year_built',
    'latitude',
    'longitude',
    'street',
    'city',
    'landmark',
    'commune',
    'location_description',
    'cadastral_reference',
    'lot_number',
    'block',
    'parcel',
  ],
  owner: ['owner_id', 'manager_id'],
  features: ['virtual_tour_url'],
  // The rows' cells are checked one by one (unitFields), not as one field.
  units: [],
  review: ['confirmed'],
}

/** The steps a property goes through: the units step only when it has several. */
export const stepsFor = (unitConfiguration: string): Step[] =>
  STEPS.filter((step) => step !== 'units' || unitConfiguration === 'multiple')

/** The step a field is on (to show a server error where it belongs). */
export function stepOf(field: string): Step {
  return STEPS.find((step) => (STEP_FIELDS[step] as string[]).includes(field)) ?? 'description'
}

/**
 * The form's values inside a step. vee-validate types them as partial; the
 * form starts from EMPTY_PROPERTY, so every field is always there.
 */
export const usePropertyFormValues = () =>
  useFormValues<PropertyFormInput>() as unknown as Readonly<Ref<PropertyFormInput>>
