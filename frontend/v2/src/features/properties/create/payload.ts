import type {
  ApiProperty,
  CreatePropertyPayload,
  PropertyFeaturesPayload,
  PropertyType,
  PropertyUtilitiesPayload,
  UpdatePropertyPayload,
} from '../types'
import {
  DEFAULT_COUNTRY,
  EMPTY_PROPERTY,
  stepOf,
  toNumber,
  type FeatureKey,
  type PropertyFormInput,
  type Step,
} from './schema'

const filled = (value: string) => value.trim() || undefined

const FEATURE_FLAGS = [
  'has_garden',
  'has_pool',
  'has_balcony',
  'has_terrace',
  'has_elevator',
  'has_security',
  'has_air_conditioning',
  'has_central_heating',
  'has_fireplace',
  'has_storage',
  'pet_friendly',
  'accessible_design',
] as const
const UTILITIES = [
  'electricity',
  'water',
  'gas',
  'internet',
  'cable_tv',
  'waste_collection',
] as const
/** Features with no field of their own: sent by name in additional_features. */
const ADDITIONAL = ['basement', 'attic'] as const

/**
 * The POST /properties body for the form. Works on the raw values so a draft
 * (not fully valid) can be sent too: empty fields are left out, and the
 * characteristics only go with an area (the backend ignores them without one).
 */
export function toCreatePropertyPayload(
  values: PropertyFormInput,
  options: { draft?: boolean } = {},
): CreatePropertyPayload {
  const has = (key: string) => values.features.includes(key)
  const area = toNumber(values.total_area.trim())
  const latitude = toNumber(values.latitude.trim())
  const longitude = toNumber(values.longitude.trim())
  const yearBuilt = toNumber(values.year_built.trim())
  const city = values.city.trim()

  const features = Object.fromEntries(FEATURE_FLAGS.map((key) => [key, has(key)])) as Omit<
    PropertyFeaturesPayload,
    'additional_features'
  >
  const utilities = Object.fromEntries(
    UTILITIES.map((key) => [key, has(key)]),
  ) as unknown as PropertyUtilitiesPayload

  return {
    title: values.title.trim(),
    description: filled(values.description),
    property_type: values.property_type as PropertyType,
    owner_id: filled(values.owner_id),
    ...(values.manager_id ? { manager_id: values.manager_id } : {}),
    is_multi_unit: values.unit_configuration === 'multiple',
    ...(options.draft ? { status: 'draft' as const } : {}),
    address: { street: values.street.trim(), city, country: values.country },
    city,
    country: values.country,
    neighborhood: filled(values.commune),
    address_description: filled(values.location_description),
    land_registry_ref: filled(values.cadastral_reference),
    lot_number: filled(values.lot_number),
    block: filled(values.block),
    parcel: filled(values.parcel),
    ...(latitude !== undefined && longitude !== undefined && !Number.isNaN(latitude + longitude)
      ? { gps: { latitude, longitude } }
      : {}),
    ...(area && area > 0
      ? {
          characteristics: {
            total_area: area,
            bedrooms: toNumber(values.bedrooms.trim()) ?? 0,
            bathrooms: toNumber(values.bathrooms.trim()) ?? 0,
            ...(yearBuilt ? { year_built: yearBuilt } : {}),
            furnishing: has('furnished') ? 'fully_furnished' : 'unfurnished',
            features: { ...features, additional_features: ADDITIONAL.filter(has) },
            utilities,
          },
        }
      : {}),
    landmark: filled(values.landmark),
    virtual_tour_url: filled(values.virtual_tour_url),
  }
}

/** The form's feature keys (FEATURE_GROUPS) a saved property has. */
export function propertyFeatureKeys(property: ApiProperty): FeatureKey[] {
  const c = property.characteristics
  if (!c) return []
  return [
    ...(c.furnishing && c.furnishing !== 'unfurnished' ? (['furnished'] as const) : []),
    ...FEATURE_FLAGS.filter((key) => c.features?.[key]),
    ...ADDITIONAL.filter((key) => c.features?.additional_features?.includes(key)),
    ...UTILITIES.filter((key) => c.utilities?.[key]),
  ]
}

/** Extra features typed as free text (not one the form offers), e.g. "rooftop". */
export function otherFeatures(property: ApiProperty): string[] {
  const known: readonly string[] = ADDITIONAL
  return (property.characteristics?.features?.additional_features ?? []).filter(
    (feature) => !!feature.trim() && !known.includes(feature),
  )
}

/** The form's starting values for a property from GET /properties/{id}. */
export function propertyToFormValues(property: ApiProperty): PropertyFormInput {
  const c = property.characteristics ?? { total_area: 0, bedrooms: 0, bathrooms: 0 }
  const text = (value: unknown) => (value === null || value === undefined ? '' : String(value))
  const features: string[] = propertyFeatureKeys(property)
  return {
    ...EMPTY_PROPERTY,
    property_type: property.property_type,
    title: property.title ?? '',
    unit_configuration: property.is_multi_unit ? 'multiple' : 'single',
    description: property.description ?? '',
    total_area: c.total_area ? String(c.total_area) : '',
    bedrooms: c.bedrooms ? String(c.bedrooms) : '',
    bathrooms: c.bathrooms ? String(c.bathrooms) : '',
    year_built: text(c.year_built),
    latitude: property.gps ? String(property.gps.latitude) : '',
    longitude: property.gps ? String(property.gps.longitude) : '',
    country: property.country || property.address?.country || DEFAULT_COUNTRY,
    street: property.address?.street ?? '',
    city: property.city || property.address?.city || '',
    landmark: property.landmark ?? '',
    commune: property.neighborhood ?? '',
    location_description: property.address_description ?? '',
    cadastral_reference: property.land_registry_ref ?? '',
    lot_number: property.lot_number ?? '',
    block: property.block ?? '',
    parcel: property.parcel ?? '',
    owner_id: property.owner_id ?? '',
    manager_id: property.manager_id ?? '',
    features,
    virtual_tour_url: property.virtual_tour_url ?? '',
  }
}

/**
 * The PUT /properties/{id} body. Text fields are always sent (an emptied one
 * is cleared). The characteristics start from the property's own, so what the
 * form does not show (floors, parking, condition, other extra features) is
 * kept; the furnishing keeps its level (semi or fully) when still "furnished".
 */
export function toUpdatePropertyPayload(
  values: PropertyFormInput,
  property: ApiProperty,
): UpdatePropertyPayload {
  const has = (key: string) => values.features.includes(key)
  const before = property.characteristics ?? { total_area: 0, bedrooms: 0, bathrooms: 0 }
  const latitude = toNumber(values.latitude.trim())
  const longitude = toNumber(values.longitude.trim())
  const yearBuilt = toNumber(values.year_built.trim())
  const city = values.city.trim()
  const otherExtras = (before.features?.additional_features ?? []).filter(
    (name) => !(ADDITIONAL as readonly string[]).includes(name),
  )
  const furnishing = has('furnished')
    ? before.furnishing && before.furnishing !== 'unfurnished'
      ? before.furnishing
      : 'fully_furnished'
    : 'unfurnished'

  return {
    // The API assigns or changes a manager; it cannot remove one (an empty value is ignored).
    ...(values.manager_id && values.manager_id !== (property.manager_id ?? '')
      ? { manager_id: values.manager_id }
      : {}),
    title: values.title.trim(),
    description: values.description.trim(),
    address: { street: values.street.trim(), city, country: values.country },
    city,
    country: values.country,
    neighborhood: values.commune.trim(),
    address_description: values.location_description.trim(),
    land_registry_ref: values.cadastral_reference.trim(),
    lot_number: values.lot_number.trim(),
    block: values.block.trim(),
    parcel: values.parcel.trim(),
    ...(latitude !== undefined && longitude !== undefined && !Number.isNaN(latitude + longitude)
      ? { gps: { latitude, longitude } }
      : {}),
    characteristics: {
      ...before,
      total_area: toNumber(values.total_area.trim()) ?? 0,
      bedrooms: toNumber(values.bedrooms.trim()) ?? 0,
      bathrooms: toNumber(values.bathrooms.trim()) ?? 0,
      year_built: yearBuilt ?? null,
      furnishing,
      features: {
        ...before.features,
        ...Object.fromEntries(FEATURE_FLAGS.map((key) => [key, has(key)])),
        additional_features: [...otherExtras, ...ADDITIONAL.filter(has)],
      },
      utilities: {
        ...before.utilities,
        ...Object.fromEntries(UTILITIES.map((key) => [key, has(key)])),
      },
    },
    landmark: values.landmark.trim(),
    virtual_tour_url: values.virtual_tour_url.trim(),
  }
}

/** A message key, and the field (and its step) when the error belongs to one. */
export interface PropertyErrorTarget {
  key: string
  field?: string
  step?: Step
}

/** Fields a `validation.<field>` code (400) can name, with their message. */
const VALIDATION_FIELDS: Record<string, { field: string; key: string }> = {
  title: { field: 'title', key: 'properties.create.validation.titleRequired' },
  property_type: { field: 'property_type', key: 'properties.create.validation.typeRequired' },
  owner_id: { field: 'owner_id', key: 'properties.create.validation.ownerRequired' },
  total_area: { field: 'total_area', key: 'properties.create.validation.areaRequired' },
  latitude: { field: 'latitude', key: 'properties.create.validation.latitude' },
  longitude: { field: 'longitude', key: 'properties.create.validation.longitude' },
}

/**
 * Where a failed POST or PUT /properties belongs. A `validation.<field>` code
 * (400) goes to its field (and step); `property_draft_incomplete` is a message
 * for the whole form. Older rule failures came as a 500 whose `details` is the
 * domain error text, matched below as a fallback. The backend's own text is
 * never shown.
 */
export function propertyErrorTarget(
  status: number,
  code: string,
  details: unknown,
): PropertyErrorTarget {
  if (code === 'entitlement.quota_exceeded') return { key: 'properties.create.errors.quota' }
  if (status === 403) return { key: 'properties.create.errors.forbidden' }
  if (code === 'network_error') return { key: 'properties.create.errors.network' }
  if (status === 404) return { key: 'properties.edit.errors.notFound' }

  if (status === 400 && code === 'property_draft_incomplete') {
    return { key: 'properties.create.errors.draftIncomplete' }
  }
  if (status === 400 && code.startsWith('validation.')) {
    const known = VALIDATION_FIELDS[code.slice('validation.'.length)]
    if (known) return { ...known, step: stepOf(known.field) }
    return { key: 'properties.create.errors.invalid' }
  }

  const text = typeof details === 'string' ? details.toLowerCase() : ''
  const V = 'properties.create.validation'
  const FIELD_ERRORS: [match: string, field: string, key: string][] = [
    // gin's binding errors (400): "Key: 'CreatePropertyRequest.City' Error:…"
    ["createpropertyrequest.title'", 'title', `${V}.titleRequired`],
    ["createpropertyrequest.propertytype'", 'property_type', `${V}.typeRequired`],
    ["createpropertyrequest.city'", 'city', `${V}.cityRequired`],
    // Domain rules (500)
    ['owner id is required', 'owner_id', `${V}.ownerRequired`],
    ['property title is required', 'title', `${V}.titleRequired`],
    ['property type is required', 'property_type', `${V}.typeRequired`],
    ['total area', 'total_area', `${V}.areaRequired`],
  ]
  for (const [match, field, key] of FIELD_ERRORS) {
    if (text.includes(match)) return { field, key, step: stepOf(field) }
  }
  return { key: 'properties.create.errors.generic' }
}
