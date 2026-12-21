<template>
  <div class="property-review-form">
    <div class="card p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-1">
        {{ $t('properties.wizard.steps.review.title') }}
      </h2>
      <p class="text-sm text-gray-600 mb-6">
        {{ $t('properties.wizard.steps.review.description') }}
      </p>

      <div class="space-y-6">
        <!-- Property Basics -->
        <div class="border border-gray-200 rounded-lg p-5">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-md font-semibold text-gray-900">
              {{ $t('properties.wizard.steps.basics.title') }}
            </h3>
            <button
              type="button"
              @click="$emit('edit-step', 0)"
              class="text-sm text-blue-600 hover:text-blue-800 font-medium"
            >
              {{ $t('common.edit') }}
            </button>
          </div>

          <dl class="grid grid-cols-1 md:grid-cols-2 gap-x-4 gap-y-3 text-sm">
            <div>
              <dt class="text-gray-600">{{ $t('properties.wizard.basics.propertyType') }}</dt>
              <dd class="mt-1 font-medium text-gray-900">
                {{ $t(`properties.types.${formData.type}`) }}
              </dd>
            </div>

            <div>
              <dt class="text-gray-600">{{ $t('properties.wizard.basics.title') }}</dt>
              <dd class="mt-1 font-medium text-gray-900">{{ formData.title }}</dd>
            </div>

            <div class="md:col-span-2">
              <dt class="text-gray-600">{{ $t('properties.wizard.basics.description') }}</dt>
              <dd class="mt-1 text-gray-900">{{ formData.description }}</dd>
            </div>

            <div class="md:col-span-2">
              <dt class="text-gray-600">{{ $t('properties.wizard.basics.address') }}</dt>
              <dd class="mt-1 text-gray-900">
                {{ formData.address }}, {{ formData.city }}, {{ formData.region }}
                <span v-if="formData.postalCode">{{ formData.postalCode }}</span>
              </dd>
            </div>

            <div>
              <dt class="text-gray-600">{{ $t('properties.wizard.basics.area') }}</dt>
              <dd class="mt-1 font-medium text-gray-900">{{ formData.area }} m²</dd>
            </div>

            <div>
              <dt class="text-gray-600">{{ $t('properties.wizard.basics.bedrooms') }}</dt>
              <dd class="mt-1 font-medium text-gray-900">{{ formData.bedrooms }}</dd>
            </div>

            <div>
              <dt class="text-gray-600">{{ $t('properties.wizard.basics.bathrooms') }}</dt>
              <dd class="mt-1 font-medium text-gray-900">{{ formData.bathrooms }}</dd>
            </div>

            <div>
              <dt class="text-gray-600">{{ $t('properties.wizard.basics.yearBuilt') }}</dt>
              <dd class="mt-1 font-medium text-gray-900">{{ formData.yearBuilt }}</dd>
            </div>
          </dl>
        </div>

        <!-- Owner Information -->
        <div class="border border-gray-200 rounded-lg p-5">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-md font-semibold text-gray-900">
              {{ $t('properties.wizard.steps.owner.title') }}
            </h3>
            <button
              v-if="!preselectedOwnerId"
              type="button"
              @click="$emit('edit-step', 1)"
              class="text-sm text-blue-600 hover:text-blue-800 font-medium"
            >
              {{ $t('common.edit') }}
            </button>
          </div>

          <div v-if="selectedOwner" class="flex items-start">
            <div class="flex-shrink-0">
              <div class="h-12 w-12 rounded-full bg-blue-100 flex items-center justify-center">
                <UserIcon class="h-7 w-7 text-blue-600" />
              </div>
            </div>
            <dl class="ml-4 space-y-2 text-sm">
              <div>
                <dt class="text-gray-600">{{ $t('properties.wizard.owner.name') }}</dt>
                <dd class="mt-1 font-medium text-gray-900">
                  {{ titledPartyName(selectedOwner, t) }}
                </dd>
              </div>
              <div v-if="selectedOwner.companyName">
                <dt class="text-gray-600">{{ $t('properties.wizard.owner.company') }}</dt>
                <dd class="mt-1 font-medium text-gray-900">{{ selectedOwner.companyName }}</dd>
              </div>
              <div>
                <dt class="text-gray-600">{{ $t('properties.wizard.owner.email') }}</dt>
                <dd class="mt-1 text-gray-900">{{ selectedOwner.email }}</dd>
              </div>
              <div v-if="selectedOwner.phone">
                <dt class="text-gray-600">{{ $t('properties.wizard.owner.phone') }}</dt>
                <dd class="mt-1 text-gray-900">{{ selectedOwner.phone }}</dd>
              </div>
            </dl>
          </div>

          <div v-else class="text-sm text-gray-500">
            {{ $t('properties.wizard.review.noOwnerSelected') }}
          </div>
        </div>

        <!-- Features & Amenities -->
        <div class="border border-gray-200 rounded-lg p-5">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-md font-semibold text-gray-900">
              {{ $t('properties.wizard.steps.features.title') }}
            </h3>
            <button
              type="button"
              @click="$emit('edit-step', 2)"
              class="text-sm text-blue-600 hover:text-blue-800 font-medium"
            >
              {{ $t('common.edit') }}
            </button>
          </div>

          <div v-if="selectedFeatures.length > 0" class="space-y-3">
            <div>
              <dt class="text-sm text-gray-600 mb-2">{{ $t('properties.wizard.features.selectedFeatures') }}</dt>
              <dd class="flex flex-wrap gap-2">
                <span
                  v-for="feature in selectedFeatures"
                  :key="feature"
                  class="inline-flex items-center px-3 py-1 rounded-full text-xs font-medium bg-blue-100 text-blue-800"
                >
                  <CheckIcon class="h-3 w-3 mr-1" />
                  {{ getFeatureLabel(feature) }}
                </span>
              </dd>
            </div>

            <div v-if="formData.images && formData.images.length > 0">
              <dt class="text-sm text-gray-600 mb-2">{{ $t('properties.wizard.features.photos') }}</dt>
              <dd>
                <div class="grid grid-cols-4 md:grid-cols-6 gap-2">
                  <div
                    v-for="(image, index) in previewImages"
                    :key="index"
                    class="relative aspect-square"
                  >
                    <img
                      :src="image"
                      :alt="`Property photo ${index + 1}`"
                      class="w-full h-full object-cover rounded-lg border border-gray-200"
                    />
                    <div
                      v-if="index === 0"
                      class="absolute top-1 left-1 px-1.5 py-0.5 bg-blue-600 text-white text-xs font-medium rounded"
                    >
                      {{ $t('properties.wizard.features.primary') }}
                    </div>
                  </div>
                </div>
                <p class="mt-2 text-xs text-gray-500">
                  {{ formData.images.length }} {{ $t('properties.wizard.features.photosUploaded') }}
                </p>
              </dd>
            </div>
          </div>

          <div v-else class="text-sm text-gray-500">
            {{ $t('properties.wizard.review.noFeaturesSelected') }}
          </div>
        </div>

        <!-- Terms and Conditions -->
        <div class="border-t border-gray-200 pt-6">
          <div class="flex items-start">
            <div class="flex items-center h-5">
              <input
                id="accept-terms"
                v-model="acceptTerms"
                type="checkbox"
                class="h-5 w-5 rounded border-2 border-gray-400 text-blue-600 focus:ring-2 focus:ring-blue-500 focus:ring-offset-1 checked:bg-blue-600 checked:border-blue-600"
              />
            </div>
            <div class="ml-3 text-sm">
              <label for="accept-terms" class="font-medium text-gray-700">
                {{ $t('properties.wizard.review.acceptTerms') }}
              </label>
              <p class="text-gray-500">
                {{ $t('properties.wizard.review.termsDescription') }}
              </p>
            </div>
          </div>
          <p v-if="errors.terms" class="mt-2 text-sm text-red-600">{{ errors.terms }}</p>
        </div>

        <!-- Submission Notice -->
        <div class="bg-blue-50 border border-blue-200 rounded-lg p-4">
          <div class="flex">
            <InformationCircleIcon class="h-5 w-5 text-blue-600 mr-2 flex-shrink-0 mt-0.5" />
            <div class="text-sm text-blue-800">
              <p class="font-medium mb-1">{{ $t('properties.wizard.review.readyToSubmit') }}</p>
              <p>{{ $t('properties.wizard.review.submitDescription') }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  UserIcon,
  CheckIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import { useOwnerStore } from '@/stores/owner'
import type { CreatePropertyRequest } from '@/types/property'

interface Props {
  modelValue: Partial<CreatePropertyRequest>
  errors?: Record<string, string>
  preselectedOwnerId?: string
}

interface Emits {
  (e: 'update:modelValue', value: Partial<CreatePropertyRequest>): void
  (e: 'valid', payload: { stepId: string; isValid: boolean; errors?: Record<string, string> }): void
  (e: 'edit-step', stepIndex: number): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
const ownerStore = useOwnerStore()

// Local state
const acceptTerms = ref(false)
const errors = ref<Record<string, string>>({})

// Computed
const formData = computed(() => props.modelValue)

const selectedOwner = computed(() => {
  if (!formData.value.ownerId) return null
  return ownerStore.owners.find(o => o.id === formData.value.ownerId) || null
})

const selectedFeatures = computed(() => {
  if (!formData.value.characteristics) return []

  return Object.entries(formData.value.characteristics)
    .filter(([_, value]) => value === true)
    .map(([key]) => key)
})

const previewImages = computed(() => {
  if (!formData.value.images || formData.value.images.length === 0) return []

  return (formData.value.images as any[]).map(img => {
    if (img instanceof File) {
      return URL.createObjectURL(img)
    }
    return img.url || ''
  })
})

// Methods
function getFeatureLabel(featureKey: string): string {
  // Map feature keys to translation keys
  const featureMap: Record<string, string> = {
    hasParking: 'properties.features.exterior.parking',
    hasGarden: 'properties.features.exterior.garden',
    hasPool: 'properties.features.exterior.pool',
    hasBalcony: 'properties.features.interior.balcony',
    hasElevator: 'properties.features.accessibility.elevator',
    hasAirConditioning: 'properties.features.interior.airConditioning',
    hasHeating: 'properties.features.interior.heating',
    hasFireplace: 'properties.features.interior.fireplace',
    hasBasement: 'properties.features.interior.basement',
    hasAttic: 'properties.features.interior.attic',
    furnished: 'properties.features.interior.furnished',
    hasDisabilityAccess: 'properties.features.accessibility.disabilityAccess',
    hasSecurity: 'properties.features.accessibility.security',
    hasPetFriendly: 'properties.features.accessibility.petFriendly'
  }

  return t(featureMap[featureKey] || featureKey)
}

function validateForm() {
  errors.value = {}

  if (!acceptTerms.value) {
    errors.value.terms = t('properties.wizard.validation.termsRequired')
  }

  const isValid = acceptTerms.value

  emit('valid', {
    stepId: 'review',
    isValid,
    errors: errors.value
  })

  return isValid
}

// Watch for changes
watch(acceptTerms, () => {
  validateForm()
})

// Initialize
onMounted(() => {
  validateForm()
})
</script>
