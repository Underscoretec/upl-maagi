<template>
  <div class="property-basics-form">
    <div class="card p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-1">
        {{ $t('properties.wizard.steps.basics.title') }}
      </h2>
      <p class="text-sm text-gray-600 mb-6">
        {{ $t('properties.wizard.steps.basics.description') }}
      </p>

      <div class="space-y-6">
        <!-- Property Type, Title, and Multi-Unit Toggle -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <!-- Property Type -->
          <div>
            <label for="property-type" class="label">
              {{ $t('properties.wizard.basics.propertyType') }}
              <span class="text-red-500">*</span>
            </label>
            <select
              id="property-type"
              v-model="localData.type"
              class="input"
              :class="{ 'input-error': errors.type }"
              @change="markFieldTouched('type'); validateField('type')"
            >
              <option value="">{{ $t('properties.wizard.basics.selectType') }}</option>
              <option v-for="type in propertyTypes" :key="type" :value="type">
                {{ $t(`properties.types.${type}`) }}
              </option>
            </select>
            <p v-if="errors.type" class="mt-1 text-sm text-red-600">{{ errors.type }}</p>
          </div>

          <!-- Title -->
          <div>
            <label for="property-title" class="label">
              {{ $t('properties.wizard.basics.title') }}
              <span class="text-red-500">*</span>
            </label>
            <input
              id="property-title"
              v-model="localData.title"
              type="text"
              class="input"
              :class="{ 'input-error': errors.title }"
              :placeholder="$t('properties.wizard.basics.titlePlaceholder')"
              @blur="markFieldTouched('title'); validateField('title')"
            />
            <p v-if="errors.title" class="mt-1 text-sm text-red-600">{{ errors.title }}</p>
          </div>
        </div>

        <!-- Multi-Unit Toggle -->
        <div class="border-t border-gray-200 pt-6">
          <div>
            <label class="label">
              {{ $t('properties.wizard.basics.multiUnit') }}
              <span class="text-red-500">*</span>
            </label>
            <div class="flex items-center space-x-6 mt-2">
              <label
                class="inline-flex items-center cursor-pointer px-4 py-2 rounded-lg border-2 transition-colors"
                :class="localData.isMultiUnit === false ? 'border-blue-500 bg-blue-50' : 'border-gray-300 hover:border-gray-400'"
              >
                <input
                  type="radio"
                  v-model="localData.isMultiUnit"
                  :value="false"
                  class="w-5 h-5 text-blue-600 bg-white border-2 border-gray-400 focus:ring-2 focus:ring-blue-500 focus:ring-offset-1"
                />
                <span class="ml-2 text-sm font-medium" :class="localData.isMultiUnit === false ? 'text-blue-700' : 'text-gray-700'">{{ $t('properties.wizard.basics.singleUnit') }}</span>
              </label>
              <label
                class="inline-flex items-center cursor-pointer px-4 py-2 rounded-lg border-2 transition-colors"
                :class="localData.isMultiUnit === true ? 'border-blue-500 bg-blue-50' : 'border-gray-300 hover:border-gray-400'"
              >
                <input
                  type="radio"
                  v-model="localData.isMultiUnit"
                  :value="true"
                  class="w-5 h-5 text-blue-600 bg-white border-2 border-gray-400 focus:ring-2 focus:ring-blue-500 focus:ring-offset-1"
                />
                <span class="ml-2 text-sm font-medium" :class="localData.isMultiUnit === true ? 'text-blue-700' : 'text-gray-700'">{{ $t('properties.wizard.basics.multiUnitYes') }}</span>
              </label>
            </div>
            <p class="text-sm text-gray-500 mt-1">
              {{ $t('properties.wizard.basics.multiUnitHelp') }}
            </p>
          </div>
        </div>

        <!-- Description (Optional) -->
        <div>
          <label for="property-description" class="label">
            {{ $t('properties.wizard.basics.description') }}
            <span class="text-gray-400 text-xs font-normal ml-1">{{ $t('common.optional') }}</span>
          </label>
          <textarea
            id="property-description"
            v-model="localData.description"
            rows="4"
            class="input"
            :placeholder="$t('properties.wizard.basics.descriptionPlaceholder')"
          ></textarea>
        </div>

        <!-- Address Section -->
        <div class="border-t border-gray-200 pt-6">
          <h3 class="text-md font-medium text-gray-900 mb-2">
            {{ $t('properties.wizard.basics.address') }}
          </h3>
          <p class="text-sm text-gray-600 mb-4">
            {{ $t('properties.wizard.basics.addressHelp') }}
          </p>

          <!-- Country (always required; readonly when the pack pins it) -->
          <div class="mb-4">
            <label for="country" class="label">
              {{ resolveLabel('country', 'properties.wizard.basics.country') }}
              <span class="text-red-500">*</span>
            </label>
            <div
              v-if="countryFieldIsReadonly"
              data-testid="basics-country-readonly"
              class="w-full rounded-md border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-600 flex items-center gap-2"
            >
              <span>🔒</span>
              <span>{{ countryDisplay(localData.country) }}</span>
            </div>
            <template v-else>
              <input
                id="country"
                v-model="localData.country"
                type="text"
                class="input"
                :class="{ 'input-error': errors.country }"
                :placeholder="$t('properties.wizard.basics.countryPlaceholder')"
                @blur="markFieldTouched('country'); validateLocationFields()"
              />
              <p v-if="errors.country" class="mt-1 text-sm text-red-600">{{ errors.country }}</p>
            </template>
          </div>

          <!-- Street Address (Option 1) -->
          <div class="mb-4">
            <label for="street-address" class="label">
              {{ resolveLabel('address', 'properties.wizard.basics.streetAddress') }}
              <span v-if="isSchemaRequired('address')" class="text-red-500">*</span>
            </label>
            <input
              id="street-address"
              v-model="localData.address"
              type="text"
              class="input"
              :placeholder="$t('properties.wizard.basics.streetPlaceholder')"
              @blur="validateLocationFields()"
            />
            <p v-if="errors['schema.address']" class="mt-1 text-sm text-red-600">{{ errors['schema.address'] }}</p>
          </div>

          <!-- Pack-declared "landmark" field (schema-only; no hardcoded slot).
               For CI: "Repère" — the nearby reference point. Lands in the
               locationData JSONB bag (option B) since landmark is not
               semantically identical to addressDescription. -->
          <div v-if="schemaFieldByKey['landmark']" class="mb-4" data-testid="basics-schema-field-landmark">
            <label for="landmark" class="label">
              {{ resolveLabel('landmark', 'properties.wizard.basics.landmark') }}
              <span v-if="isSchemaRequired('landmark')" class="text-red-500">*</span>
            </label>
            <input
              id="landmark"
              :value="schemaFieldValue('landmark')"
              type="text"
              class="input"
              @input="setSchemaFieldValue('landmark', ($event.target as HTMLInputElement).value); validateLocationFields()"
            />
            <p v-if="resolveHint('landmark')" class="mt-1 text-xs text-gray-500 italic">
              {{ resolveHint('landmark') }}
            </p>
            <p v-if="errors['schema.landmark']" class="mt-1 text-sm text-red-600">{{ errors['schema.landmark'] }}</p>
          </div>

          <!-- City and Municipality -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
            <div>
              <label for="city" class="label">
                {{ resolveLabel('city', 'properties.wizard.basics.city') }}
                <span v-if="isSchemaRequired('city')" class="text-red-500">*</span>
              </label>
              <input
                id="city"
                v-model="localData.city"
                type="text"
                class="input"
                :placeholder="$t('properties.wizard.basics.cityPlaceholder')"
                @blur="validateLocationFields()"
              />
              <p v-if="errors['schema.city']" class="mt-1 text-sm text-red-600">{{ errors['schema.city'] }}</p>
            </div>

            <div>
              <label for="municipality" class="label">
                {{ resolveLabel('municipality', 'properties.flexibleAddress.administrative.municipality') }}
                <span v-if="isSchemaRequired('municipality')" class="text-red-500">*</span>
              </label>
              <input
                id="municipality"
                v-model="localData.municipality"
                type="text"
                class="input"
                :placeholder="$t('properties.flexibleAddress.administrative.municipalityPlaceholder')"
                @blur="validateLocationFields()"
              />
              <p v-if="errors['schema.municipality']" class="mt-1 text-sm text-red-600">{{ errors['schema.municipality'] }}</p>
            </div>
          </div>

          <!-- Cadastral Information (Option 2) -->
          <details class="mb-4">
            <summary class="cursor-pointer text-sm font-medium text-gray-700 mb-2">
              {{ $t('properties.flexibleAddress.cadastral.title') }}
            </summary>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mt-2">
              <div>
                <label for="cadastral-ref" class="label">
                  {{ $t('properties.flexibleAddress.cadastral.cadastralReference') }}
                </label>
                <input
                  id="cadastral-ref"
                  v-model="localData.cadastralReference"
                  type="text"
                  class="input"
                  :placeholder="$t('properties.flexibleAddress.cadastral.cadastralReferencePlaceholder')"
                  @blur="validateLocationFields()"
                />
              </div>

              <div>
                <label for="lot-number" class="label">
                  {{ resolveLabel('lot_number', 'properties.flexibleAddress.cadastral.lotNumber') }}
                  <span v-if="isSchemaRequired('lot_number')" class="text-red-500">*</span>
                </label>
                <input
                  id="lot-number"
                  v-model="localData.lotNumber"
                  type="text"
                  class="input"
                  :placeholder="$t('properties.flexibleAddress.cadastral.lotNumberPlaceholder')"
                  @blur="validateLocationFields()"
                />
                <p v-if="errors['schema.lot_number']" class="mt-1 text-sm text-red-600">{{ errors['schema.lot_number'] }}</p>
              </div>

              <!-- Pack-declared "block" field (CI: Îlot) — first-class
                   Property slot, so writes through to localData.block. -->
              <div v-if="schemaFieldByKey['block']" data-testid="basics-schema-field-block">
                <label for="block" class="label">
                  {{ resolveLabel('block', 'properties.flexibleAddress.cadastral.block') }}
                  <span v-if="isSchemaRequired('block')" class="text-red-500">*</span>
                </label>
                <input
                  id="block"
                  v-model="localData.block"
                  type="text"
                  class="input"
                  @blur="validateLocationFields()"
                />
                <p v-if="errors['schema.block']" class="mt-1 text-sm text-red-600">{{ errors['schema.block'] }}</p>
              </div>

              <div>
                <label for="parcel" class="label">
                  {{ resolveLabel('parcel', 'properties.flexibleAddress.cadastral.parcel') }}
                  <span v-if="isSchemaRequired('parcel')" class="text-red-500">*</span>
                </label>
                <input
                  id="parcel"
                  v-model="localData.parcel"
                  type="text"
                  class="input"
                  :placeholder="$t('properties.flexibleAddress.cadastral.parcelPlaceholder')"
                  @blur="validateLocationFields()"
                />
                <p v-if="errors['schema.parcel']" class="mt-1 text-sm text-red-600">{{ errors['schema.parcel'] }}</p>
              </div>
            </div>
          </details>

          <!-- Location Description (Option 3) -->
          <div class="mb-4">
            <label for="address-description" class="label">
              {{ $t('properties.flexibleAddress.alternative.addressDescription') }}
            </label>
            <textarea
              id="address-description"
              v-model="localData.addressDescription"
              rows="2"
              class="input"
              :placeholder="$t('properties.flexibleAddress.alternative.addressDescriptionPlaceholder')"
              @blur="validateLocationFields()"
            ></textarea>
          </div>

          <!-- Location Validation Error -->
          <div v-if="errors.location" class="mb-4 p-3 bg-red-50 border border-red-200 rounded-md">
            <p class="text-sm text-red-600">{{ errors.location }}</p>
          </div>
        </div>

        <!-- Property Details Section - Contextual based on single/multi-unit -->
        <div class="border-t border-gray-200 pt-6">
          <h3 class="text-md font-medium text-gray-900 mb-4">
            {{ localData.isMultiUnit ? $t('properties.wizard.basics.buildingDetails') : $t('properties.wizard.basics.propertyDetails') }}
          </h3>

          <!-- Multi-unit info banner -->
          <div v-if="localData.isMultiUnit" class="bg-blue-50 border border-blue-200 rounded-lg p-4 mb-4">
            <div class="flex items-start">
              <InformationCircleIcon class="h-5 w-5 text-blue-600 mr-2 mt-0.5 flex-shrink-0" />
              <p class="text-sm text-blue-800">
                {{ $t('properties.wizard.basics.multiUnitDetailsNote') }}
              </p>
            </div>
          </div>

          <!-- Single-Unit Property Details -->
          <div v-if="!localData.isMultiUnit" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
            <!-- Area -->
            <div>
              <label for="area" class="label">
                {{ $t('properties.wizard.basics.area') }} (m²)
                <span class="text-red-500">*</span>
              </label>
              <input
                id="area"
                v-model.number="localData.area"
                type="number"
                min="0"
                step="0.01"
                class="input"
                :class="{ 'input-error': errors.area }"
                :placeholder="$t('properties.wizard.basics.areaPlaceholder')"
                @blur="markFieldTouched('area'); validateField('area')"
              />
              <p v-if="errors.area" class="mt-1 text-sm text-red-600">{{ errors.area }}</p>
            </div>

            <!-- Bedrooms -->
            <div>
              <label for="bedrooms" class="label">
                {{ $t('properties.wizard.basics.bedrooms') }}
              </label>
              <input
                id="bedrooms"
                v-model.number="localData.bedrooms"
                type="number"
                min="0"
                class="input"
                :placeholder="$t('properties.wizard.basics.bedroomsPlaceholder')"
              />
            </div>

            <!-- Bathrooms -->
            <div>
              <label for="bathrooms" class="label">
                {{ $t('properties.wizard.basics.bathrooms') }}
              </label>
              <input
                id="bathrooms"
                v-model.number="localData.bathrooms"
                type="number"
                min="0"
                step="0.5"
                class="input"
                :placeholder="$t('properties.wizard.basics.bathroomsPlaceholder')"
              />
            </div>

            <!-- Year Built -->
            <div>
              <label for="year-built" class="label">
                {{ $t('properties.wizard.basics.yearBuilt') }}
              </label>
              <input
                id="year-built"
                v-model.number="localData.yearBuilt"
                type="number"
                :min="1800"
                :max="currentYear"
                class="input"
                :placeholder="currentYear.toString()"
              />
            </div>
          </div>

          <!-- Multi-Unit Building Details -->
          <div v-else class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <!-- Total Building/Land Area (Optional for multi-unit) -->
            <div>
              <label for="building-area" class="label">
                {{ $t('properties.wizard.basics.totalBuildingArea') }} (m²)
                <span class="text-gray-400 text-xs font-normal ml-1">{{ $t('common.optional') }}</span>
              </label>
              <input
                id="building-area"
                v-model.number="localData.area"
                type="number"
                min="0"
                step="0.01"
                class="input"
                :placeholder="$t('properties.wizard.basics.totalBuildingAreaPlaceholder')"
              />
              <p class="mt-1 text-xs text-gray-500">{{ $t('properties.wizard.basics.totalBuildingAreaHelp') }}</p>
            </div>

            <!-- Total Floors -->
            <div>
              <label for="total-floors" class="label">
                {{ $t('properties.wizard.basics.totalFloors') }}
              </label>
              <input
                id="total-floors"
                v-model.number="localData.totalFloors"
                type="number"
                min="1"
                max="200"
                class="input"
                :placeholder="$t('properties.wizard.basics.totalFloorsPlaceholder')"
              />
            </div>

            <!-- Year Built -->
            <div>
              <label for="year-built-multi" class="label">
                {{ $t('properties.wizard.basics.yearBuilt') }}
              </label>
              <input
                id="year-built-multi"
                v-model.number="localData.yearBuilt"
                type="number"
                :min="1800"
                :max="currentYear"
                class="input"
                :placeholder="currentYear.toString()"
              />
            </div>
          </div>
        </div>

        <!-- Optional: Coordinates for map -->
        <div class="border-t border-gray-200 pt-6">
          <h3 class="text-md font-medium text-gray-900 mb-2">
            {{ $t('properties.wizard.basics.coordinates') }}
            <span class="text-sm font-normal text-gray-500 ml-2">{{ $t('common.optional') }}</span>
          </h3>
          <p class="text-sm text-gray-600 mb-4">
            {{ $t('properties.wizard.basics.coordinatesHelp') }}
          </p>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <!-- Latitude -->
            <div>
              <label for="latitude" class="label">
                {{ $t('properties.wizard.basics.latitude') }}
              </label>
              <input
                id="latitude"
                v-model.number="coordinates.lat"
                type="number"
                step="0.000001"
                class="input"
                :placeholder="$t('properties.wizard.basics.latitudePlaceholder')"
              />
            </div>

            <!-- Longitude -->
            <div>
              <label for="longitude" class="label">
                {{ $t('properties.wizard.basics.longitude') }}
              </label>
              <input
                id="longitude"
                v-model.number="coordinates.lng"
                type="number"
                step="0.000001"
                class="input"
                :placeholder="$t('properties.wizard.basics.longitudePlaceholder')"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { InformationCircleIcon } from '@heroicons/vue/24/outline'
import { useTenantStore } from '@/stores/tenant'
import { customizationsApi, type UISchema, type UISchemaField } from '@/services/customizationsApi'
import { useCountries } from '@/composables/useCountries'
import type { CreatePropertyRequest } from '@/types/property'

interface Props {
  modelValue: Partial<CreatePropertyRequest>
  errors?: Record<string, string>
}

interface Emits {
  (e: 'update:modelValue', value: Partial<CreatePropertyRequest>): void
  (e: 'valid', payload: { stepId: string; isValid: boolean; errors?: Record<string, string> }): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t, locale } = useI18n()

// Local form data
const localData = ref<Partial<CreatePropertyRequest>>({
  type: props.modelValue.type || '',
  title: props.modelValue.title || '',
  description: props.modelValue.description || '',
  isMultiUnit: props.modelValue.isMultiUnit ?? false,
  ownershipModel: props.modelValue.ownershipModel || 'single_owner',
  // Address fields
  address: props.modelValue.address || '',
  city: props.modelValue.city || '',
  region: props.modelValue.region || '',
  postalCode: props.modelValue.postalCode || '',
  country: props.modelValue.country || '',
  // Flexible address fields
  municipality: props.modelValue.municipality || '',
  cadastralReference: props.modelValue.cadastralReference || '',
  lotNumber: props.modelValue.lotNumber || '',
  parcel: props.modelValue.parcel || '',
  block: (props.modelValue as any).block || '',
  addressDescription: props.modelValue.addressDescription || '',
  // JSONB bag — carries pack-declared field keys that aren't first-class
  // Property slots (e.g. CI "landmark"). Framework fallback path so packs
  // add novel concepts without a platform release.
  locationData:
    props.modelValue.locationData && typeof props.modelValue.locationData === 'object'
      ? { ...(props.modelValue.locationData as Record<string, unknown>) }
      : {},
  // Property details (single-unit)
  area: props.modelValue.area || 0,
  bedrooms: props.modelValue.bedrooms || 0,
  bathrooms: props.modelValue.bathrooms || 0,
  yearBuilt: props.modelValue.yearBuilt || new Date().getFullYear(),
  // Building details (multi-unit)
  totalFloors: props.modelValue.totalFloors || undefined
})

const coordinates = ref({
  lat: null as number | null,
  lng: null as number | null
})

const errors = ref<Record<string, string>>({})

// Track which fields the user has interacted with
const touchedFields = ref<Set<string>>(new Set())

// ─── Country-adaptive property_address schema ────────────────────────────────
//
// Merge mode: pack-declared keys reshape the matching hardcoded input
// (label + hint + required flag come from the pack). Net-new pack fields
// (e.g. CI's "landmark", "block") render as inline additions next to
// their conceptual siblings. Fields the pack DOESN'T declare stay
// hardcoded so the wizard's 5-option "at least one location identifier"
// validation still works — schema.required layers on top as a stricter
// constraint.
const addressSchema = ref<UISchema | null>(null)
const addressSchemaLoading = ref(true)

// Canonical Property location slots (camelCase). Schema keys whose
// snake_case → camelCase form lands in this set writes through to the
// corresponding form field; anything else falls through to locationData.
const PROPERTY_LOCATION_FIELDS = new Set<string>([
  'address',
  'city',
  'region',
  'postalCode',
  'country',
  'neighborhood',
  'municipality',
  'department',
  'district',
  'estate',
  'lotNumber',
  'section',
  'parcel',
  'block',
  'landRegistryRef',
  'addressDescription',
  'plusCode',
  'what3words',
])

function schemaKeyToFormField(schemaKey: string): string | null {
  const camel = schemaKey.replace(/_([a-z0-9])/g, (_m, c) => c.toUpperCase())
  return PROPERTY_LOCATION_FIELDS.has(camel) ? camel : null
}

const schemaFieldByKey = computed<Record<string, UISchemaField>>(() => {
  const s = addressSchema.value
  if (!s || s.empty) return {}
  return Object.fromEntries(s.fields.map(f => [f.key, f]))
})

// Look up an i18n key; return the fallback when it doesn't resolve.
// vue-i18n returns the key itself on miss, so we detect that.
function tOr(key: string | undefined, fallback: string): string {
  if (!key) return fallback
  const v = t(key)
  return v === key ? fallback : v
}

// Resolves the display label. Prefer the pack's label_key when declared;
// fall back to the hardcoded wizard translation key otherwise.
function resolveLabel(schemaKey: string, fallbackI18nKey: string): string {
  const f = schemaFieldByKey.value[schemaKey]
  if (f?.labelKey) return tOr(f.labelKey, t(fallbackI18nKey))
  return t(fallbackI18nKey)
}

function resolveHint(schemaKey: string): string | undefined {
  const f = schemaFieldByKey.value[schemaKey]
  if (!f?.hintKey) return undefined
  const v = tOr(f.hintKey, '')
  return v || undefined
}

function isSchemaRequired(schemaKey: string): boolean {
  return !!schemaFieldByKey.value[schemaKey]?.required
}

// Country readonly detection — when the pack declares
// input=readonly_country with a server-supplied value, we swap the
// editable input for a locked display and let the schema seed
// localData.country in onMounted.
const countryFieldIsReadonly = computed(() => {
  const f = schemaFieldByKey.value['country']
  return f?.input === 'readonly_country'
})

// Country display — shared useCountries composable (single source of
// truth; consolidated from 3 identical duplicates).
const { getByIso: getCountryByIso, displayName: countryDisplayName } = useCountries()
function countryDisplay(code: string | undefined): string {
  if (!code) return '—'
  const country = getCountryByIso(code)
  if (!country) return code
  return countryDisplayName(country)
}

// Field-value accessors for schema-only (net-new) inputs — routes to the
// Property slot when the key matches, else to the locationData bag.
function schemaFieldValue(schemaKey: string): unknown {
  const mapped = schemaKeyToFormField(schemaKey)
  if (mapped) return (localData.value as any)[mapped] ?? ''
  return (localData.value.locationData as Record<string, unknown> | undefined)?.[schemaKey] ?? ''
}
function setSchemaFieldValue(schemaKey: string, value: unknown) {
  const mapped = schemaKeyToFormField(schemaKey)
  if (mapped) {
    ;(localData.value as any)[mapped] = value
  } else {
    if (!localData.value.locationData) localData.value.locationData = {}
    ;(localData.value.locationData as Record<string, unknown>)[schemaKey] = value
  }
}

// Constants
const currentYear = new Date().getFullYear()

const propertyTypes = [
  'building',
  'house',
  'villa',
  'commercial',
  'office',
  'warehouse',
  'retail',
  'land',
  'concession',
  'venue'
]

// Validation
// Mark a field as touched
const markFieldTouched = (fieldName: string) => {
  touchedFields.value.add(fieldName)
}

// Handle multi-unit toggle change
const handleMultiUnitChange = () => {
  // Reset ownership model when toggling multi-unit
  if (!localData.value.isMultiUnit) {
    localData.value.ownershipModel = 'single_owner'
  }
}

// Flexible address validation
const validateLocationFields = () => {
  // Country is always required
  if (!localData.value.country?.trim()) {
    errors.value.country = t('properties.flexibleAddress.validation.countryRequired')
    errors.value.location = t('properties.flexibleAddress.validation.countryRequired')
    return false
  } else {
    delete errors.value.country
  }

  // Check if ANY of the location options is satisfied:
  // Option 1: Street address
  const hasStreetAddress = localData.value.address?.trim()

  // Option 2: Cadastral reference
  const hasCadastralRef = localData.value.cadastralReference?.trim()

  // Option 3: (Lot number OR parcel) AND municipality
  const hasLotOrParcel = localData.value.lotNumber?.trim() || localData.value.parcel?.trim()
  const hasMunicipality = localData.value.municipality?.trim()
  const hasLotWithMunicipality = hasLotOrParcel && hasMunicipality

  // Option 4: GPS coordinates (latitude AND longitude)
  const hasGPS = coordinates.value.lat != null && !isNaN(coordinates.value.lat) &&
                 coordinates.value.lng != null && !isNaN(coordinates.value.lng)

  // Option 5: Address description (with optional city/municipality for context)
  const hasAddressDescription = localData.value.addressDescription?.trim()
  const hasCityOrMunicipality = localData.value.city?.trim() || hasMunicipality
  const hasDescriptionWithContext = hasAddressDescription && hasCityOrMunicipality

  // Validate: at least ONE option must be satisfied
  const isLocationValid = hasStreetAddress || hasCadastralRef || hasLotWithMunicipality ||
                         hasGPS || hasAddressDescription

  if (!isLocationValid) {
    errors.value.location = t('properties.flexibleAddress.validation.requiresLocation')
    return false
  } else {
    delete errors.value.location
  }

  // Schema.required layers on top of the 5-option check. Pack-declared
  // required fields are HARD requirements — the operator can satisfy
  // the 5-option flexibility rule AND still fail here if a pack-required
  // field is empty. This preserves the wizard's flexibility while
  // honoring the pack's authority.
  const s = addressSchema.value
  let schemaValid = true
  if (s && !s.empty) {
    for (const f of s.fields) {
      const errKey = `schema.${f.key}`
      delete errors.value[errKey]
      if (!f.required) continue
      if (f.input === 'readonly_country') continue // server-supplied, always OK
      const v = schemaFieldValue(f.key)
      const empty = v == null || (typeof v === 'string' && !v.trim())
      if (empty) {
        const label = resolveLabel(f.key, f.key)
        errors.value[errKey] = `${label} — ${t('properties.flexibleAddress.validation.requiresLocation') || 'required'}`
        schemaValid = false
      }
    }
  }
  return schemaValid
}

const validateField = (fieldName: string, showErrors = true) => {
  // Only show errors if the field has been touched or showErrors is explicitly true
  const shouldShowError = showErrors && touchedFields.value.has(fieldName)

  switch (fieldName) {
    case 'type':
      if (!localData.value.type) {
        if (shouldShowError) errors.value.type = t('properties.wizard.validation.typeRequired')
      } else {
        delete errors.value.type
      }
      break

    case 'title':
      if (!localData.value.title || localData.value.title.trim().length < 3) {
        if (shouldShowError) errors.value.title = t('properties.wizard.validation.titleRequired')
      } else {
        delete errors.value.title
      }
      break

    case 'country':
      if (!localData.value.country?.trim()) {
        if (shouldShowError) errors.value.country = t('properties.flexibleAddress.validation.countryRequired')
      } else {
        delete errors.value.country
      }
      break

    case 'area':
      // Area is required only for single-unit properties
      if (!localData.value.isMultiUnit && (!localData.value.area || localData.value.area <= 0)) {
        if (shouldShowError) errors.value.area = t('properties.wizard.validation.areaRequired')
      } else {
        delete errors.value.area
      }
      break
  }
}

const validateForm = () => {
  // Validate required fields (description is now optional)
  const requiredFields = ['type', 'title', 'country', 'area']
  requiredFields.forEach(field => validateField(field, true))

  // Validate flexible address fields
  const isLocationValid = validateLocationFields()

  // Area is required only for single-unit properties
  const isAreaValid = localData.value.isMultiUnit || (localData.value.area ?? 0) > 0

  const isValid = Object.keys(errors.value).length === 0 &&
    localData.value.type !== '' &&
    (localData.value.title?.trim().length ?? 0) >= 3 &&
    localData.value.country !== '' &&
    isLocationValid &&
    isAreaValid

  emit('valid', {
    stepId: 'basics',
    isValid,
    errors: errors.value
  })

  return isValid
}

// Watch for changes and emit updates
watch(localData, (newValue) => {
  // Merge with existing modelValue to preserve data from other steps
  emit('update:modelValue', { ...props.modelValue, ...newValue })
  validateForm()
}, { deep: true })

// Re-validate when GPS coordinates change
watch(coordinates, () => {
  validateForm()
}, { deep: true })

// Initialize validation on mount
onMounted(async () => {
  // Pre-populate country from agency settings (already fetched at app startup)
  if (!localData.value.country) {
    const tenantStore = useTenantStore()
    const agencyCountry = tenantStore.companyCountry
    if (agencyCountry) {
      localData.value.country = agencyCountry
    }
  }

  // Fetch the country-adaptive property_address schema. Failure is
  // non-fatal — the addressSchema stays null and every resolveLabel /
  // isSchemaRequired call falls back to the hardcoded wizard behaviour.
  try {
    const s = await customizationsApi.getUISchema('property_address')
    addressSchema.value = s
    // If the pack declares country as readonly_country with a value,
    // it's the authoritative source — override the tenantStore seed.
    if (s && !s.empty) {
      const countryField = s.fields.find(
        f => f.key === 'country' && f.input === 'readonly_country' && typeof f.value === 'string',
      )
      if (countryField && typeof countryField.value === 'string') {
        localData.value.country = countryField.value
      }
    }
  } catch (e) {
    console.warn('PropertyBasicsForm: failed to load property_address schema', e)
  } finally {
    addressSchemaLoading.value = false
  }

  // Check if form is valid without setting error messages
  // This ensures buttons are properly disabled but errors don't show until user interacts
  const isLocationValid = validateLocationFields()

  // Area is required only for single-unit properties
  const isAreaValid = localData.value.isMultiUnit || (localData.value.area ?? 0) > 0

  const isValid =
    localData.value.type !== '' &&
    (localData.value.title?.trim().length ?? 0) >= 3 &&
    localData.value.country !== '' &&
    isLocationValid &&
    isAreaValid

  emit('valid', {
    stepId: 'basics',
    isValid,
    errors: {}
  })
})
</script>
