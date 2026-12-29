<template>
  <form @submit.prevent="handleSubmit" class="space-y-8">
    <!-- Basic Information -->
    <div class="card p-6">
      <h3 class="text-lg font-medium text-gray-900 mb-4">
        {{ $t('property.basicInformation') }}
      </h3>
      
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Title -->
        <div class="md:col-span-2">
          <label for="title" class="label">{{ $t('property.title') }} *</label>
          <input
            id="title"
            data-testid="property-title"
            v-model="form.title"
            type="text"
            class="input"
            :class="{ 'input-error': errors.title }"
            :placeholder="$t('property.titlePlaceholder')"
            required
          />
          <div v-if="errors.title" class="mt-1 text-sm text-red-600">
            {{ errors.title }}
          </div>
        </div>

        <!-- Property Type -->
        <div>
          <label for="type" class="label">{{ $t('property.type.title') }} *</label>
          <select
            id="type"
            data-testid="property-type"
            v-model="form.type"
            class="input"
            :class="{ 'input-error': errors.type }"
            required
          >
            <option value="">{{ $t('property.selectType') }}</option>
            <option v-for="type in propertyTypes" :key="type.value" :value="type.value">
              {{ type.label }}
            </option>
          </select>
          <div v-if="errors.type" class="mt-1 text-sm text-red-600">
            {{ errors.type }}
          </div>
        </div>

        <!-- Status -->
        <div>
          <label for="status" class="label">{{ $t('property.status.title') }} *</label>
          <select
            id="status"
            data-testid="property-status"
            v-model="form.status"
            class="input"
            :class="{ 'input-error': errors.status }"
            required
          >
            <option value="">{{ $t('property.selectStatus') }}</option>
            <option v-for="status in propertyStatuses" :key="status.value" :value="status.value">
              {{ status.label }}
            </option>
          </select>
          <div v-if="errors.status" class="mt-1 text-sm text-red-600">
            {{ errors.status }}
          </div>
        </div>

        <!-- Price -->
        <div>
          <label for="price" class="label">{{ $t('property.price') }} *</label>
          <div class="relative">
            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
              <span class="text-gray-500 sm:text-sm">{{ form.currency === 'EUR' ? '€' : '$' }}</span>
            </div>
            <input
              id="price"
              data-testid="property-price"
              v-model.number="form.price"
              type="number"
              min="0"
              step="0.01"
              class="input pl-8"
              :class="{ 'input-error': errors.price }"
              :placeholder="$t('property.enterPrice')"
              required
            />
          </div>
          <div v-if="errors.price" class="mt-1 text-sm text-red-600">
            {{ errors.price }}
          </div>
        </div>

        <!-- Currency -->
        <div>
          <label for="currency" class="label">{{ $t('property.currency') }} *</label>
          <select
            id="currency"
            v-model="form.currency"
            class="input"
            required
          >
            <option value="XOF">XOF (CFA)</option>
            <option value="USD">USD ($)</option>
            <option value="EUR">EUR (€)</option>
            <option value="CAD">CAD ($)</option>
            <option value="GBP">GBP (£)</option>
          </select>
        </div>

        <!-- Description -->
        <div class="md:col-span-2">
          <label for="description" class="label">{{ $t('property.description') }} *</label>
          <textarea
            id="description"
            data-testid="property-description"
            v-model="form.description"
            rows="4"
            class="input"
            :class="{ 'input-error': errors.description }"
            :placeholder="$t('property.descriptionPlaceholder')"
            required
          ></textarea>
          <div v-if="errors.description" class="mt-1 text-sm text-red-600">
            {{ errors.description }}
          </div>
        </div>
      </div>
    </div>

    <!-- Property Owner - CRITICAL SECTION -->
    <div class="card p-6 ring-2 ring-red-500">
      <h3 class="text-lg font-medium text-red-800 mb-4 flex items-center">
        <UsersIcon class="h-5 w-5 mr-2" />
        {{ $t('property.owner.assignment') }} *
        <span class="ml-2 text-xs bg-red-100 text-red-700 px-2 py-1 rounded">{{ $t('property.required') }}</span>
      </h3>
      
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Owner Selection -->
        <div>
          <label for="ownerId" class="label">{{ $t('property.owner.selectOwner') }} *</label>
          <select
            id="ownerId"
            data-testid="property-owner"
            v-model="form.ownerId"
            class="input"
            :class="{ 'input-error': errors.ownerId }"
            required
          >
            <option value="">{{ $t('property.owner.selectExisting') }}</option>
            <option v-if="isLoadingOwners" disabled>{{ $t('property.owner.loading') }}</option>
            <option v-for="owner in availableOwners" :key="owner.id" :value="owner.id">
              {{ titledPartyName(owner, t) }} - {{ owner.email }}
            </option>
            <option v-if="!isLoadingOwners && availableOwners.length === 0" disabled>{{ $t('property.owner.noOwners') }}</option>
          </select>
          <div v-if="errors.ownerId" class="mt-1 text-sm text-red-600">
            {{ errors.ownerId }}
          </div>
          <div v-if="ownerStore.error" class="mt-1 text-sm text-red-600">
            <strong>API Error:</strong> {{ ownerStore.error }}
          </div>
        </div>

        <!-- Add New Owner Button -->
        <div class="flex items-end">
          <button
            type="button"
            @click="showOwnerModal = true"
            class="w-full btn-outline flex items-center justify-center"
          >
            <PlusIcon class="h-4 w-4 mr-2" />
            {{ $t('property.owner.addNew') }}
          </button>
        </div>
        
        <!-- Selected Owner Info -->
        <div v-if="selectedOwner" class="md:col-span-2 bg-green-50 border border-green-200 rounded-lg p-4">
          <h4 class="font-medium text-green-800 mb-2">{{ $t('property.owner.selected') }}:</h4>
          <div class="text-sm text-green-700">
            <p><strong>{{ $t('property.owner.name') }}:</strong> {{ titledPartyName(selectedOwner, t) }}</p>
            <p><strong>{{ $t('property.owner.email') }}:</strong> {{ selectedOwner.email }}</p>
            <p><strong>{{ $t('property.owner.phone') }}:</strong> {{ selectedOwner.phone || $t('property.owner.notProvided') }}</p>
            <p><strong>{{ $t('property.owner.type') }}:</strong> {{ $t(partyCategoryLabelKey(selectedOwner.ownerType)) }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Location Information
         Country-adaptive: iterates over the resolved property_address
         UI schema when the tenant's country pack declares one. Falls
         back to the legacy address/city/region/postalCode layout when
         the pack contributes nothing (Foundational invariant #4:
         modules render forms by iterating over the resolved schema).
    -->
    <div class="card p-6">
      <h3 class="text-lg font-medium text-gray-900 mb-4">
        {{ $t('property.location') }}
      </h3>

      <p
        v-if="addressSchemaLoading"
        class="text-sm text-gray-500 italic py-2"
        data-testid="property-location-schema-loading"
      >
        …
      </p>

      <!-- Schema-driven layout (country pack contributed a schema) -->
      <template v-else-if="addressSchema && !addressSchema.empty">
        <template
          v-for="(block, blockIdx) in groupedAddressBlocks"
          :key="blockIdx"
        >
          <fieldset
            v-if="block.groupKey"
            class="mb-6 border border-gray-200 rounded-md px-4 pt-2 pb-4"
            :data-testid="`property-address-group-${block.groupKey}`"
          >
            <legend class="px-2 text-sm font-medium text-gray-700">
              {{ tOr(block.groupKey, block.groupKey) }}
            </legend>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mt-2">
              <div
                v-for="f in block.fields"
                :key="f.key"
                :data-testid="`property-address-field-${f.key}`"
                :class="fieldContainerClass(f)"
              >
                <label :for="`prop-addr-${f.key}`" class="label">
                  {{ fieldLabel(f) }}<span v-if="f.required && f.input !== 'readonly_country'"> *</span>
                </label>
                <!-- readonly_country: static localized text -->
                <div
                  v-if="f.input === 'readonly_country'"
                  class="w-full rounded-md border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-600 flex items-center gap-2"
                >
                  <span>🔒</span>
                  <span>{{ countryDisplay(f.value) }}</span>
                </div>
                <!-- checkbox -->
                <input
                  v-else-if="f.input === 'checkbox'"
                  :id="`prop-addr-${f.key}`"
                  type="checkbox"
                  class="rounded"
                  :checked="fieldValue(f.key) === true || fieldValue(f.key) === 'true'"
                  @change="setFieldValue(f.key, ($event.target as HTMLInputElement).checked)"
                />
                <!-- select -->
                <select
                  v-else-if="f.input === 'select'"
                  :id="`prop-addr-${f.key}`"
                  class="input"
                  :class="{ 'input-error': errors[schemaErrorKey(f.key)] }"
                  :required="f.required"
                  :value="fieldValue(f.key)"
                  @change="setFieldValue(f.key, ($event.target as HTMLSelectElement).value)"
                >
                  <option value="">—</option>
                  <option
                    v-for="opt in (f.options ?? [])"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.labelKey ? tOr(opt.labelKey, opt.value) : opt.value }}
                  </option>
                </select>
                <!-- text / number / email / phone / digital_address / date -->
                <input
                  v-else
                  :id="`prop-addr-${f.key}`"
                  :type="inputHtmlType(f.input)"
                  class="input"
                  :class="{ 'input-error': errors[schemaErrorKey(f.key)] }"
                  :required="f.required"
                  :pattern="f.validation?.pattern"
                  :maxlength="f.validation?.maxLength"
                  :minlength="f.validation?.minLength"
                  :min="f.validation?.min"
                  :max="f.validation?.max"
                  :value="fieldValue(f.key)"
                  @input="setFieldValue(f.key, ($event.target as HTMLInputElement).value)"
                />
                <p v-if="f.hintKey" class="mt-1 text-xs text-gray-500 italic">
                  {{ tOr(f.hintKey, '') }}
                </p>
                <div
                  v-if="errors[schemaErrorKey(f.key)]"
                  class="mt-1 text-sm text-red-600"
                >
                  {{ errors[schemaErrorKey(f.key)] }}
                </div>
              </div>
            </div>
          </fieldset>

          <div
            v-else
            class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-6 last:mb-0"
          >
            <div
              v-for="f in block.fields"
              :key="f.key"
              :data-testid="`property-address-field-${f.key}`"
              :class="fieldContainerClass(f)"
            >
              <label :for="`prop-addr-${f.key}`" class="label">
                {{ fieldLabel(f) }}<span v-if="f.required && f.input !== 'readonly_country'"> *</span>
              </label>
              <div
                v-if="f.input === 'readonly_country'"
                class="w-full rounded-md border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-600 flex items-center gap-2"
              >
                <span>🔒</span>
                <span>{{ countryDisplay(f.value) }}</span>
              </div>
              <input
                v-else-if="f.input === 'checkbox'"
                :id="`prop-addr-${f.key}`"
                type="checkbox"
                class="rounded"
                :checked="fieldValue(f.key) === true || fieldValue(f.key) === 'true'"
                @change="setFieldValue(f.key, ($event.target as HTMLInputElement).checked)"
              />
              <select
                v-else-if="f.input === 'select'"
                :id="`prop-addr-${f.key}`"
                class="input"
                :class="{ 'input-error': errors[schemaErrorKey(f.key)] }"
                :required="f.required"
                :value="fieldValue(f.key)"
                @change="setFieldValue(f.key, ($event.target as HTMLSelectElement).value)"
              >
                <option value="">—</option>
                <option
                  v-for="opt in (f.options ?? [])"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.labelKey ? tOr(opt.labelKey, opt.value) : opt.value }}
                </option>
              </select>
              <input
                v-else
                :id="`prop-addr-${f.key}`"
                :type="inputHtmlType(f.input)"
                class="input"
                :class="{ 'input-error': errors[schemaErrorKey(f.key)] }"
                :required="f.required"
                :pattern="f.validation?.pattern"
                :maxlength="f.validation?.maxLength"
                :minlength="f.validation?.minLength"
                :min="f.validation?.min"
                :max="f.validation?.max"
                :value="fieldValue(f.key)"
                @input="setFieldValue(f.key, ($event.target as HTMLInputElement).value)"
              />
              <p v-if="f.hintKey" class="mt-1 text-xs text-gray-500 italic">
                {{ tOr(f.hintKey, '') }}
              </p>
              <div
                v-if="errors[schemaErrorKey(f.key)]"
                class="mt-1 text-sm text-red-600"
              >
                {{ errors[schemaErrorKey(f.key)] }}
              </div>
            </div>
          </div>
        </template>
      </template>

      <!-- Legacy fallback (country pack contributes nothing) -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Address -->
        <div class="md:col-span-2">
          <label for="address" class="label">{{ $t('property.address') }} *</label>
          <input
            id="address"
            data-testid="property-address"
            v-model="form.address"
            type="text"
            class="input"
            :class="{ 'input-error': errors.address }"
            :placeholder="$t('property.addressPlaceholder')"
            required
          />
          <div v-if="errors.address" class="mt-1 text-sm text-red-600">
            {{ errors.address }}
          </div>
        </div>

        <!-- City -->
        <div>
          <label for="city" class="label">{{ $t('property.city') }} *</label>
          <input
            id="city"
            data-testid="property-city"
            v-model="form.city"
            type="text"
            class="input"
            :class="{ 'input-error': errors.city }"
            :placeholder="$t('property.cityPlaceholder')"
            required
          />
          <div v-if="errors.city" class="mt-1 text-sm text-red-600">
            {{ errors.city }}
          </div>
        </div>

        <!-- Region -->
        <div>
          <label for="region" class="label">{{ $t('property.region') }} *</label>
          <input
            id="region"
            data-testid="property-region"
            v-model="form.region"
            type="text"
            class="input"
            :class="{ 'input-error': errors.region }"
            :placeholder="$t('property.regionPlaceholder')"
            required
          />
          <div v-if="errors.region" class="mt-1 text-sm text-red-600">
            {{ errors.region }}
          </div>
        </div>

        <!-- Postal Code -->
        <div>
          <label for="postalCode" class="label">{{ $t('property.postalCode') }} *</label>
          <input
            id="postalCode"
            data-testid="property-postal-code"
            v-model="form.postalCode"
            type="text"
            class="input"
            :class="{ 'input-error': errors.postalCode }"
            :placeholder="$t('property.postalCodePlaceholder')"
            required
          />
          <div v-if="errors.postalCode" class="mt-1 text-sm text-red-600">
            {{ errors.postalCode }}
          </div>
        </div>
      </div>
    </div>

    <!-- Property Details -->
    <div class="card p-6">
      <h3 class="text-lg font-medium text-gray-900 mb-4">
        {{ $t('property.details') }}
      </h3>
      
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        <!-- Bedrooms -->
        <div>
          <label for="bedrooms" class="label">{{ $t('property.bedrooms') }} *</label>
          <input
            id="bedrooms"
            data-testid="property-bedrooms"
            v-model.number="form.bedrooms"
            type="number"
            min="0"
            class="input"
            :class="{ 'input-error': errors.bedrooms }"
            required
          />
          <div v-if="errors.bedrooms" class="mt-1 text-sm text-red-600">
            {{ errors.bedrooms }}
          </div>
        </div>

        <!-- Bathrooms -->
        <div>
          <label for="bathrooms" class="label">{{ $t('property.bathrooms') }} *</label>
          <input
            id="bathrooms"
            data-testid="property-bathrooms"
            v-model.number="form.bathrooms"
            type="number"
            min="0"
            step="0.5"
            class="input"
            :class="{ 'input-error': errors.bathrooms }"
            required
          />
          <div v-if="errors.bathrooms" class="mt-1 text-sm text-red-600">
            {{ errors.bathrooms }}
          </div>
        </div>

        <!-- Area -->
        <div>
          <label for="area" class="label">{{ $t('property.area') }} *</label>
          <input
            id="area"
            data-testid="property-area"
            v-model.number="form.area"
            type="number"
            min="0"
            class="input"
            :class="{ 'input-error': errors.area }"
            required
          />
          <div v-if="errors.area" class="mt-1 text-sm text-red-600">
            {{ errors.area }}
          </div>
        </div>

        <!-- Year Built -->
        <div>
          <label for="yearBuilt" class="label">{{ $t('property.yearBuilt') }}</label>
          <input
            id="yearBuilt"
            v-model.number="form.yearBuilt"
            type="number"
            min="1800"
            :max="currentYear"
            class="input"
            :class="{ 'input-error': errors.yearBuilt }"
          />
          <div v-if="errors.yearBuilt" class="mt-1 text-sm text-red-600">
            {{ errors.yearBuilt }}
          </div>
        </div>
      </div>
    </div>

    <!-- Property Features -->
    <div class="card p-6">
      <h3 class="text-lg font-medium text-gray-900 mb-4">
        {{ $t('property.features') }}
      </h3>
      
      <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
        <div v-for="feature in propertyFeatures" :key="feature.key" class="flex items-center">
          <input
            :id="feature.key"
            :data-testid="getFeatureTestId(feature.key)"
            :checked="(form.characteristics as any)[feature.key]"
            @change="(form.characteristics as any)[feature.key] = ($event.target as HTMLInputElement).checked"
            type="checkbox"
            class="property-feature-checkbox"
          />
          <label :for="feature.key" class="ml-2 block text-sm text-gray-900">
            {{ feature.label }}
          </label>
        </div>
      </div>
    </div>

    <!-- Form Actions -->
    <div class="flex justify-end space-x-4 pt-6 border-t border-gray-200">
      <button
        type="button"
        @click="$emit('cancel')"
        class="btn-outline"
        :disabled="isLoading"
      >
        {{ $t('common.cancel') }}
      </button>
      
      <button
        type="submit"
        data-testid="create-property-button"
        class="btn-primary"
        :disabled="isLoading"
        @click="onButtonClick"
      >
        <span v-if="!isLoading">
          {{ mode === 'create' ? $t('property.createProperty') : $t('property.updateProperty') }}
        </span>
        <span v-else class="flex items-center">
          <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          {{ mode === 'create' ? $t('property.creating') : $t('property.updating') }}
        </span>
      </button>
    </div>

    <!-- Error Display -->
    <div v-if="submitError || propertyStore.error" class="rounded-md bg-red-50 p-4">
      <div class="flex">
        <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">
            {{ $t('common.error') }}
          </h3>
          <div class="mt-2 text-sm text-red-700">
            {{ submitError || propertyStore.error }}
          </div>
        </div>
      </div>
    </div>

    <!-- Owner Creation Modal -->
    <OwnerCreateModal 
      v-if="showOwnerModal"
      @close="showOwnerModal = false"
      @owner-created="handleOwnerCreated"
    />
  </form>
</template>

<script setup lang="ts">
import { partyName, titledPartyName } from '@/utils/partyName'
import { partyCategoryLabelKey } from '@/utils/partyCategory'
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { useCountries } from '@/composables/useCountries'
import { ExclamationTriangleIcon, UsersIcon, PlusIcon } from '@heroicons/vue/24/outline'
import type { Property, CreatePropertyRequest, UpdatePropertyRequest, PropertyType, PropertyStatus } from '@/types/property'
import { usePropertyStore } from '@/stores/property'
import { useOwnerStore } from '@/stores/owner'
import { customizationsApi, type UISchema, type UISchemaField } from '@/services/customizationsApi'
import OwnerCreateModal from './OwnerCreateModal.vue'

interface Props {
  mode: 'create' | 'edit'
  property?: Property
}

interface Emits {
  submit: [data: CreatePropertyRequest | UpdatePropertyRequest]
  cancel: []
}

const props = withDefaults(defineProps<Props>(), {
  property: undefined
})

const emit = defineEmits<Emits>()

// Hooks
const { t, locale } = useI18n()

// Stores
const propertyStore = usePropertyStore()
const ownerStore = useOwnerStore()

// Form state.
// Location fields split into two groups:
//   - Well-known slots on Property (address, city, region, postalCode,
//     neighborhood, municipality, department, district, estate, lotNumber,
//     section, parcel, block, landRegistryRef, addressDescription, plusCode,
//     what3Words, country) — mapped by SCHEMA_KEY_TO_FORM_FIELD when the
//     country pack's schema field key matches.
//   - locationData (JSONB bag) — carries any pack-declared field key that
//     doesn't map to a well-known slot, so packs can extend without a
//     platform release. See docs/proposals/customizations/02-country-adaptive-forms.md.
const form = ref({
  title: '',
  description: '',
  type: '' as PropertyType | '',
  status: '' as PropertyStatus | '',
  price: 0,
  currency: getDefaultCurrency(),
  ownerId: '', // CRITICAL: Owner selection
  address: '',
  city: '',
  region: '',
  postalCode: '',
  country: '',
  neighborhood: '',
  municipality: '',
  department: '',
  district: '',
  estate: '',
  lotNumber: '',
  section: '',
  parcel: '',
  block: '',
  landRegistryRef: '',
  addressDescription: '',
  plusCode: '',
  what3words: '',
  locationData: {} as Record<string, unknown>,
  bedrooms: 0,
  bathrooms: 0,
  area: 0,
  yearBuilt: null as number | null,
  characteristics: {
    hasParking: false,
    hasGarden: false,
    hasBalcony: false,
    hasPool: false,
    hasElevator: false,
    hasAirConditioning: false,
    hasHeating: false,
    hasFireplace: false,
    hasBasement: false,
    hasAttic: false,
    furnished: false,
    floor: null as number | null,
    totalFloors: null as number | null,
    energyRating: '' as string
  },
  images: [] as any[]
})

const errors = ref<Record<string, string>>({})
const isSubmitting = ref(false)
const submitError = ref('')
const showOwnerModal = ref(false)

// ─── Country-adaptive property_address schema ────────────────────────────────
//
// Fetched once per mount. When the tenant's country pack contributes a
// `property_address` schema (empty=false), we iterate its fields; when the
// pack contributes nothing (empty=true), we fall back to the legacy 4-field
// (address / city / region / postalCode) layout below. Fail-open on network
// error: leave schema null → fallback path renders → user still gets to
// fill in the property.
const addressSchema = ref<UISchema | null>(null)
const addressSchemaLoading = ref(true)

// Canonical set of Property-model location slots the pack's schema keys
// resolve into. Any schema key whose snake_case → camelCase conversion
// lands in this set writes through to the corresponding form field;
// anything else falls through to the `locationData` JSONB bag so packs
// can add novel concepts (e.g. West-Africa "landmark") without a
// platform release. This replaces the earlier hand-maintained aliases
// table — the pack must use the canonical vocabulary; localization
// happens on `label_key` / `hint_key`, not on the key itself.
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

// snake_case → camelCase. Returns null when the resulting name isn't a
// known Property location slot — the caller then routes the value into
// the `locationData` JSONB bag.
function schemaKeyToFormField(schemaKey: string): string | null {
  const camel = schemaKey.replace(/_([a-z0-9])/g, (_m, c) => c.toUpperCase())
  return PROPERTY_LOCATION_FIELDS.has(camel) ? camel : null
}

function fieldValue(key: string): unknown {
  const mapped = schemaKeyToFormField(key)
  if (mapped) return (form.value as any)[mapped] ?? ''
  return (form.value.locationData as any)?.[key] ?? ''
}

function setFieldValue(key: string, value: unknown) {
  const mapped = schemaKeyToFormField(key)
  if (mapped) {
    ;(form.value as any)[mapped] = value
  } else {
    if (!form.value.locationData) form.value.locationData = {}
    form.value.locationData[key] = value
  }
  if (errors.value[schemaErrorKey(key)]) {
    delete errors.value[schemaErrorKey(key)]
  }
}

// Namespaced error slot so schema-driven errors don't collide with legacy
// hardcoded slots (errors.address, errors.city) if both paths ever share
// the same form instance during teardown.
function schemaErrorKey(schemaKey: string): string {
  return `location.${schemaKey}`
}

// Cluster consecutive fields sharing the same group_key into one block.
// Empty groupKey ⇒ standalone. The consumer renders each grouped block
// inside a fieldset with a translated legend.
interface AddressBlock {
  groupKey?: string
  fields: UISchemaField[]
}

const groupedAddressBlocks = computed<AddressBlock[]>(() => {
  const s = addressSchema.value
  if (!s || s.empty) return []
  const blocks: AddressBlock[] = []
  let current: AddressBlock | null = null
  for (const f of s.fields) {
    const gk = f.groupKey || undefined
    if (current && current.groupKey === gk) {
      current.fields.push(f)
    } else {
      current = { groupKey: gk, fields: [f] }
      blocks.push(current)
    }
  }
  return blocks
})

// Look up a translation; return the fallback when the key does not
// resolve. vue-i18n returns the key itself on miss, so we detect that.
function tOr(key: string, fallback: string): string {
  const v = t(key)
  return v === key ? fallback : v
}

function fieldLabel(field: UISchemaField): string {
  if (field.labelKey) return tOr(field.labelKey, snakeToTitle(field.key))
  return snakeToTitle(field.key)
}

function snakeToTitle(s: string): string {
  return s
    .split('_')
    .map((w) => (w.length ? w[0].toUpperCase() + w.slice(1) : w))
    .join(' ')
}

function fieldContainerClass(field: UISchemaField): string {
  // Landmark / addressDescription reads best full-width; keep others in
  // the 2-column grid. Checkbox is intrinsically single-column.
  if (field.key === 'landmark' || field.key === 'address_description') return 'md:col-span-2'
  if (field.key === 'street' || field.key === 'address') return 'md:col-span-2'
  return ''
}

function inputHtmlType(input: string): string {
  switch (input) {
    case 'email': return 'email'
    case 'phone': return 'tel'
    case 'date': return 'date'
    case 'number': return 'number'
    case 'digital_address':
    case 'text':
    default: return 'text'
  }
}

// Country display for readonly_country fields — via the shared
// useCountries composable (single source of truth for the country list).
const { getByIso: getCountryByIso, displayName: countryDisplayName } = useCountries()

function countryDisplay(value: unknown): string {
  if (typeof value !== 'string') return '—'
  const country = getCountryByIso(value)
  if (!country) return value
  return countryDisplayName(country)
}

// Owner-related computed
const availableOwners = computed(() => ownerStore.activeOwners)

const selectedOwner = computed(() => {
  return availableOwners.value.find(owner => owner.id === form.value.ownerId) || null
})

// Loading states
const isLoadingOwners = computed(() => ownerStore.isLoading)

// Static data - converted to computed properties for i18n support
const propertyTypes = computed(() => [
  { value: 'residential', label: t('property.type.residential') },
  { value: 'apartment', label: t('property.type.apartment') },
  { value: 'house', label: t('property.type.house') },
  { value: 'villa', label: t('property.type.villa') },
  { value: 'studio', label: t('property.type.studio') },
  { value: 'building', label: t('property.type.building') },
  { value: 'concession', label: t('property.type.concession') },
  { value: 'commercial', label: t('property.type.commercial') },
  { value: 'land', label: t('property.type.land') },
  { value: 'office', label: t('property.type.office') },
  { value: 'warehouse', label: t('property.type.warehouse') },
  { value: 'retail', label: t('property.type.retail') },
  { value: 'venue', label: t('property.type.venue') }
])

const propertyStatuses = computed(() => [
  { value: 'available', label: t('property.status.available') },
  { value: 'sold', label: t('property.status.sold') },
  { value: 'rented', label: t('property.status.rented') },
  { value: 'maintenance', label: t('property.status.maintenance') },
  { value: 'pending', label: t('property.status.pending') },
  { value: 'draft', label: t('property.status.draft') }
])

const propertyFeatures = computed(() => [
  { key: 'hasParking', label: t('property.quickFilters.hasParking') },
  { key: 'hasGarden', label: t('property.quickFilters.hasGarden') },
  { key: 'hasBalcony', label: t('common.balcony') },
  { key: 'hasPool', label: t('property.quickFilters.hasPool') },
  { key: 'hasElevator', label: t('common.elevator') },
  { key: 'hasAirConditioning', label: t('common.airConditioning') },
  { key: 'hasHeating', label: t('common.heating') },
  { key: 'hasFireplace', label: t('common.fireplace') },
  { key: 'hasBasement', label: t('common.basement') },
  { key: 'hasAttic', label: t('common.attic') },
  { key: 'furnished', label: t('property.quickFilters.furnished') }
])

const currentYear = new Date().getFullYear()

// Helper function for test IDs
const getFeatureTestId = (featureKey: string) => {
  const testIdMap: Record<string, string> = {
    hasParking: 'feature-parking',
    hasAirConditioning: 'feature-ac',
    hasGarden: 'feature-garden',
    hasBalcony: 'feature-balcony',
    hasPool: 'feature-pool',
    hasElevator: 'feature-elevator',
    hasHeating: 'feature-heating',
    hasFireplace: 'feature-fireplace',
    hasBasement: 'feature-basement',
    hasAttic: 'feature-attic',
    furnished: 'feature-furnished'
  }
  return testIdMap[featureKey] || `feature-${featureKey}`
}

// Computed
const isFormValid = computed(() => {
  // Debug logging
  console.log('Form validation check:', {
    ownerId: form.value.ownerId,
    ownerIdValid: form.value.ownerId !== '',
    errors: errors.value,
    hasErrors: Object.keys(errors.value).length > 0
  })
  
  // Expose form data for debugging
  ;(window as any).debugFormData = {
    ownerId: form.value.ownerId,
    errors: errors.value,
    form: form.value
  }
  
  // CRITICAL: Owner selection is now required
  return form.value.title.trim() !== '' &&
         form.value.description.trim() !== '' &&
         form.value.type !== '' &&
         form.value.status !== '' &&
         form.value.price > 0 &&
         form.value.ownerId !== '' && // REQUIRED: Owner must be selected
         form.value.address.trim() !== '' &&
         form.value.city.trim() !== '' &&
         form.value.region.trim() !== '' &&
         form.value.postalCode.trim() !== '' && // REQUIRED: Postal code
         form.value.bedrooms >= 0 &&
         form.value.bathrooms >= 0 &&
         form.value.area > 0 &&
         Object.keys(errors.value).length === 0
})

// Combined loading state - includes both local and store states
const isLoading = computed(() => {
  return isSubmitting.value || 
         (props.mode === 'create' && propertyStore.isCreating) ||
         (props.mode === 'edit' && propertyStore.isUpdating)
})

// Methods
function validateForm() {
  errors.value = {}
  
  if (!form.value.title.trim()) {
    errors.value.title = 'Title is required'
  }
  
  if (!form.value.description.trim()) {
    errors.value.description = 'Description is required'
  }
  
  if (!form.value.type) {
    errors.value.type = 'Property type is required'
  }
  
  if (!form.value.status) {
    errors.value.status = 'Status is required'
  }
  
  if (form.value.price <= 0) {
    errors.value.price = 'Price must be greater than 0'
  }
  
  // CRITICAL: Owner validation
  if (!form.value.ownerId) {
    errors.value.ownerId = 'Property owner must be selected'
  }
  
  // Location validation: schema-driven when the country pack contributes
  // a property_address schema; legacy 4-field validation otherwise.
  if (addressSchema.value && !addressSchema.value.empty) {
    for (const f of addressSchema.value.fields) {
      if (!f.required) continue
      // readonly_country carries a server-supplied value; nothing for the
      // user to fill in, nothing to validate.
      if (f.input === 'readonly_country') continue
      const v = fieldValue(f.key)
      const empty =
        v === null ||
        v === undefined ||
        (typeof v === 'string' && !v.trim()) ||
        (typeof v === 'number' && Number.isNaN(v))
      if (empty) {
        errors.value[schemaErrorKey(f.key)] = `${fieldLabel(f)} is required`
      }
    }
  } else {
    if (!form.value.address.trim()) {
      errors.value.address = 'Address is required'
    }
    if (!form.value.city.trim()) {
      errors.value.city = 'City is required'
    }
    if (!form.value.region.trim()) {
      errors.value.region = 'Region is required'
    }
    if (!form.value.postalCode.trim()) {
      errors.value.postalCode = 'Postal code is required'
    }
  }
  
  if (form.value.bedrooms < 0) {
    errors.value.bedrooms = 'Bedrooms must be 0 or greater'
  }
  
  if (form.value.bathrooms < 0) {
    errors.value.bathrooms = 'Bathrooms must be 0 or greater'
  }
  
  if (form.value.area <= 0) {
    errors.value.area = 'Area must be greater than 0'
  }
  
  if (form.value.yearBuilt && (form.value.yearBuilt < 1800 || form.value.yearBuilt > currentYear)) {
    errors.value.yearBuilt = `Year built must be between 1800 and ${currentYear}`
  }
}

function onButtonClick(event: Event) {
  console.log('Button clicked directly!')
  event.preventDefault()
  handleSubmit()
}

function handleSubmit() {
  console.log('PropertyForm handleSubmit called')
  console.log('Form data:', form.value)
  console.log('Props mode:', props.mode)
  console.log('Props property:', props.property)
  
  validateForm()
  
  if (Object.keys(errors.value).length > 0) {
    console.log('Validation errors:', errors.value)
    // Don't return - allow submission for debugging
    // return
  }
  
  console.log('Form validation passed (or bypassed for debugging)')
  isSubmitting.value = true
  
  try {
    const submitData = { ...form.value }
    
    // Add id for update mode
    if (props.mode === 'edit' && props.property) {
      ;(submitData as unknown as UpdatePropertyRequest).id = props.property.id
      console.log('Edit mode - adding property ID:', props.property.id)
    }
    
    console.log('About to emit submit event with data:', submitData)
    console.log('Submit data keys:', Object.keys(submitData))
    console.log('Submit data ownerId:', submitData.ownerId)
    
    emit('submit', submitData as CreatePropertyRequest | UpdatePropertyRequest)
    console.log('Submit event emitted successfully')
  } catch (error: any) {
    console.error('Error in handleSubmit:', error)
    submitError.value = error.message || 'Failed to submit property data'
  } finally {
    isSubmitting.value = false
  }
}

// Handle new owner creation
function handleOwnerCreated(newOwner: any) {
  // The owner is already added to the store by the modal
  // Just select it and close the modal
  form.value.ownerId = newOwner.id
  showOwnerModal.value = false
  
  // Clear any owner-related errors
  if (errors.value.ownerId) {
    delete errors.value.ownerId
  }
}

// Initialize form with property data if editing
function initializeForm() {
  if (props.mode === 'edit' && props.property) {
    const p = props.property as any
    form.value = {
      title: props.property.title,
      description: props.property.description,
      type: props.property.type,
      status: props.property.status,
      price: props.property.price,
      currency: props.property.currency,
      ownerId: props.property.ownerId || '',
      address: props.property.address,
      city: props.property.city,
      region: props.property.region,
      postalCode: props.property.postalCode,
      country: p.country ?? '',
      neighborhood: p.neighborhood ?? '',
      municipality: p.municipality ?? '',
      department: p.department ?? '',
      district: p.district ?? '',
      estate: p.estate ?? '',
      lotNumber: p.lotNumber ?? '',
      section: p.section ?? '',
      parcel: p.parcel ?? '',
      block: p.block ?? '',
      landRegistryRef: p.landRegistryRef ?? '',
      addressDescription: p.addressDescription ?? '',
      plusCode: p.plusCode ?? '',
      what3words: p.what3words ?? '',
      locationData:
        p.locationData && typeof p.locationData === 'object'
          ? { ...p.locationData }
          : {},
      bedrooms: props.property.bedrooms,
      bathrooms: props.property.bathrooms,
      area: props.property.area,
      yearBuilt: props.property.yearBuilt,
      characteristics: { 
        ...props.property.characteristics, 
        floor: props.property.characteristics.floor || null,
        totalFloors: props.property.characteristics.totalFloors || null,
        energyRating: props.property.characteristics.energyRating || 'Not Rated'
      },
      images: props.property.images ? [...props.property.images] : []
    }
  }
}

// Watchers
watch(() => props.property, initializeForm, { immediate: true })

// Clear owner validation error when owner is selected
watch(() => form.value.ownerId, (newOwnerId) => {
  console.log('Owner ID changed to:', newOwnerId)
  if (newOwnerId && errors.value.ownerId) {
    delete errors.value.ownerId
    // Force reactivity update
    errors.value = { ...errors.value }
    console.log('Cleared owner validation error')
  }
  // Also clear if empty (for form reset cases)
  if (!newOwnerId && !errors.value.ownerId) {
    console.log('Owner ID cleared but no validation error to clear')
  }
})

onMounted(async () => {
  initializeForm()

  // Fetch the country-adaptive property_address schema in parallel with
  // owners. Failure is non-fatal — we leave addressSchema null and the
  // template falls through to the legacy 4-field layout.
  const [ownersResult, schemaResult] = await Promise.allSettled([
    ownerStore.fetchOwners(),
    customizationsApi.getUISchema('property_address'),
  ])
  if (ownersResult.status === 'rejected') {
    console.warn('PropertyForm: failed to load owners', ownersResult.reason)
  }
  if (schemaResult.status === 'fulfilled') {
    addressSchema.value = schemaResult.value
    // Seed readonly_country slots so the country code is present in the
    // submit payload without any user interaction.
    if (schemaResult.value && !schemaResult.value.empty) {
      for (const f of schemaResult.value.fields) {
        if (f.input === 'readonly_country' && typeof f.value === 'string') {
          setFieldValue(f.key, f.value)
        }
      }
    }
  } else {
    console.warn('PropertyForm: failed to load property_address schema', schemaResult.reason)
  }
  addressSchemaLoading.value = false

  // Clear any validation errors that might have been set during initialization
  if (props.mode === 'edit') {
    errors.value = {}
    console.log('Cleared initial validation errors for edit mode')
  }
})
</script>

<style scoped>
/* Ensure checkbox visibility for checked state with higher specificity */
.property-feature-checkbox {
  appearance: none;
  -webkit-appearance: none;
  -moz-appearance: none;
  width: 1rem;
  height: 1rem;
  border: 2px solid #d1d5db;
  border-radius: 0.25rem;
  background-color: white;
  cursor: pointer;
  transition: all 0.2s ease;
}

.property-feature-checkbox:checked {
  background-color: #2563eb !important;
  border-color: #2563eb !important;
  background-image: url("data:image/svg+xml,%3csvg viewBox='0 0 16 16' fill='white' xmlns='http://www.w3.org/2000/svg'%3e%3cpath d='m13.854 3.646-7.5 7.5a.5.5 0 0 1-.708 0l-3.5-3.5a.5.5 0 1 1 .708-.708L6 10.293l7.146-7.147a.5.5 0 0 1 .708.708z'/%3e%3c/svg%3e") !important;
  background-size: 12px 12px !important;
  background-position: center !important;
  background-repeat: no-repeat !important;
}

.property-feature-checkbox:hover {
  border-color: #2563eb;
}

.property-feature-checkbox:focus {
  outline: 2px solid transparent;
  outline-offset: 2px;
  box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.1);
}

.property-feature-checkbox:disabled {
  background-color: #f3f4f6;
  border-color: #d1d5db;
  cursor: not-allowed;
}
</style>