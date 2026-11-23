<template>
  <div
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="modal-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="emit('close')"
      ></div>

      <!-- This element is to trick the browser into centering the modal contents. -->
      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <!-- Modal panel -->
      <div
        class="relative inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full sm:p-6"
      >
        <!-- Header -->
        <div class="flex items-start justify-between mb-6">
          <div class="flex items-center">
            <div class="mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-primary-100 sm:mx-0 sm:h-10 sm:w-10">
              <RocketLaunchIcon class="h-6 w-6 text-primary-600" />
            </div>
            <div class="ml-4">
              <h3 class="text-lg leading-6 font-medium text-gray-900" id="modal-title">
                {{ $t('tenant.expressCreation.title') }}
              </h3>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('tenant.expressCreation.subtitle') }}
              </p>
            </div>
          </div>
          <button
            @click="emit('close')"
            class="text-gray-400 hover:text-gray-600 focus:outline-none"
          >
            <XMarkIcon class="h-6 w-6" />
          </button>
        </div>

        <!-- Progress indicator -->
        <div class="mb-6">
          <div class="flex items-center">
            <div
              v-for="(step, index) in steps"
              :key="step.key"
              class="flex items-center"
              :class="{ 'flex-1': index < steps.length - 1 }"
            >
              <div
                class="flex items-center justify-center w-8 h-8 rounded-full text-sm font-medium"
                :class="getStepClass(index)"
              >
                <CheckIcon v-if="index < currentStep" class="h-4 w-4" />
                <span v-else>{{ index + 1 }}</span>
              </div>
              <div v-if="index < steps.length - 1" class="flex-1 ml-2 mr-2">
                <div
                  class="h-0.5 rounded-full"
                  :class="index < currentStep ? 'bg-primary-600' : 'bg-gray-200'"
                ></div>
              </div>
            </div>
          </div>
          <div class="mt-2 text-sm text-gray-600">
            {{ steps[currentStep].title }}
          </div>
        </div>

        <!-- Form content -->
        <form @submit.prevent="nextStep">
          <!-- Step 1: Basic Information -->
          <div v-if="currentStep === 0" class="space-y-4">
            <div>
              <label for="organization-name" class="block text-sm font-medium text-gray-700">
                {{ $t('tenant.expressCreation.form.organizationName.label') }}
                <span class="text-red-500">*</span>
              </label>
              <input
                id="organization-name"
                v-model="formData.organization_name"
                type="text"
                required
                :placeholder="$t('tenant.expressCreation.form.organizationName.placeholder')"
                class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.organization_name }"
              />
              <p v-if="errors.organization_name" class="mt-1 text-sm text-red-600">
                {{ errors.organization_name }}
              </p>
            </div>

            <div>
              <label for="admin-email" class="block text-sm font-medium text-gray-700">
                {{ $t('tenant.expressCreation.form.adminEmail.label') }}
                <span class="text-red-500">*</span>
              </label>
              <input
                id="admin-email"
                v-model="formData.admin_email"
                type="email"
                required
                :placeholder="$t('tenant.expressCreation.form.adminEmail.placeholder')"
                class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.admin_email }"
              />
              <p v-if="errors.admin_email" class="mt-1 text-sm text-red-600">
                {{ errors.admin_email }}
              </p>
            </div>

            <div>
              <label for="plan-type" class="block text-sm font-medium text-gray-700">
                {{ $t('tenant.expressCreation.form.planType.label') }}
                <span class="text-red-500">*</span>
              </label>
              <select
                id="plan-type"
                v-model="formData.plan_type"
                required
                class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
              >
                <option value="">{{ $t('tenant.expressCreation.form.planType.placeholder') }}</option>
                <option value="starter">{{ $t('tenant.expressCreation.form.planType.options.starter') }}</option>
                <option value="pro">{{ $t('tenant.expressCreation.form.planType.options.pro') }}</option>
                <option value="enterprise">{{ $t('tenant.expressCreation.form.planType.options.enterprise') }}</option>
              </select>
              <p v-if="formData.plan_type" class="mt-1 text-sm text-gray-500">
                {{ getPlanDescription(formData.plan_type) }}
              </p>
            </div>

            <div>
              <label for="domain" class="block text-sm font-medium text-gray-700">
                {{ $t('tenant.expressCreation.form.domain.label') }}
              </label>
              <div class="mt-1 flex rounded-md shadow-sm">
                <input
                  id="domain"
                  v-model="formData.domain"
                  type="text"
                  :placeholder="suggestedDomain"
                  class="flex-1 min-w-0 block w-full px-3 py-2 rounded-none rounded-l-md border-gray-300 focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                  :class="{ 'border-red-300': errors.domain }"
                />
                <span class="inline-flex items-center px-3 rounded-r-md border border-l-0 border-gray-300 bg-gray-50 text-gray-500 sm:text-sm">
                  {{ $t('tenant.expressCreation.form.domain.suffix') }}
                </span>
              </div>
              <p v-if="!formData.domain && suggestedDomain" class="mt-1 text-sm text-gray-500">
                {{ $t('tenant.expressCreation.form.domain.autoGenerated') }}
              </p>
              <p v-if="errors.domain" class="mt-1 text-sm text-red-600">
                {{ errors.domain }}
              </p>
            </div>
          </div>

          <!-- Step 2: Template Selection -->
          <div v-if="currentStep === 1" class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-3">
                {{ $t('tenant.expressCreation.form.template.label') }}
              </label>
              <p class="text-sm text-gray-500 mb-4">
                {{ $t('tenant.expressCreation.form.template.optional') }}
              </p>

              <div class="space-y-3">
                <div
                  v-for="template in templates"
                  :key="template.id"
                  class="relative"
                >
                  <input
                    :id="`template-${template.id}`"
                    v-model="formData.template"
                    :value="template.id"
                    name="template"
                    type="radio"
                    class="sr-only"
                  />
                  <label
                    :for="`template-${template.id}`"
                    class="flex p-4 border rounded-lg cursor-pointer hover:bg-gray-50"
                    :class="{
                      'border-primary-600 ring-2 ring-primary-600': formData.template === template.id,
                      'border-gray-300': formData.template !== template.id
                    }"
                  >
                    <div class="flex-1">
                      <div class="flex items-center justify-between">
                        <div class="text-sm font-medium text-gray-900">
                          {{ template.name }}
                        </div>
                        <div
                          v-if="template.recommended"
                          class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-primary-100 text-primary-800"
                        >
                          {{ $t('navigation.badges.enhanced') }}
                        </div>
                      </div>
                      <div class="mt-1 text-sm text-gray-500">
                        {{ template.description }}
                      </div>
                      <div class="mt-2">
                        <div class="flex flex-wrap gap-1">
                          <span
                            v-for="feature in template.features.slice(0, 3)"
                            :key="feature"
                            class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-gray-100 text-gray-800"
                          >
                            {{ feature }}
                          </span>
                          <span
                            v-if="template.features.length > 3"
                            class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-gray-100 text-gray-800"
                          >
                            +{{ template.features.length - 3 }} more
                          </span>
                        </div>
                      </div>
                    </div>
                  </label>
                </div>
              </div>
            </div>

            <div>
              <label for="country" class="block text-sm font-medium text-gray-700">
                {{ $t('tenant.expressCreation.form.country.label') }}
              </label>
              <select
                id="country"
                v-model="formData.country"
                data-testid="express-country"
                class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
              >
                <option value="">{{ $t('tenant.expressCreation.form.country.none') }}</option>
                <option v-for="c in countryOptions" :key="c.code" :value="c.code">{{ c.name }}</option>
              </select>
              <p class="mt-1 text-xs text-gray-500">{{ $t('tenant.expressCreation.form.country.help') }}</p>
            </div>

            <div class="grid grid-cols-2 gap-4">
              <div>
                <label for="language" class="block text-sm font-medium text-gray-700">
                  {{ $t('tenant.expressCreation.form.language.label') }}
                </label>
                <select
                  id="language"
                  v-model="formData.language"
                  class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                >
                  <option value="fr">{{ $t('tenant.expressCreation.form.language.options.fr') }}</option>
                  <option value="en">{{ $t('tenant.expressCreation.form.language.options.en') }}</option>
                </select>
              </div>

              <div>
                <label for="currency" class="block text-sm font-medium text-gray-700">
                  {{ $t('tenant.expressCreation.form.currency.label') }}
                </label>
                <input
                  id="currency"
                  v-model="formData.currency"
                  type="text"
                  :placeholder="$t('tenant.expressCreation.form.currency.default')"
                  class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                />
              </div>
            </div>
          </div>

          <!-- Step 3: Review & Create -->
          <div v-if="currentStep === 2" class="space-y-4">
            <div>
              <h4 class="text-sm font-medium text-gray-900 mb-3">
                {{ $t('tenant.expressCreation.preview.title') }}
              </h4>
              <div class="bg-gray-50 rounded-lg p-4 space-y-3">
                <div class="flex justify-between items-center">
                  <span class="text-sm text-gray-500">{{ $t('tenant.expressCreation.preview.organization') }}:</span>
                  <span class="text-sm font-medium text-gray-900">{{ formData.organization_name }}</span>
                </div>
                <div class="flex justify-between items-center">
                  <span class="text-sm text-gray-500">{{ $t('common.nav.domain') }}:</span>
                  <span class="text-sm font-medium text-gray-900">{{ finalDomain }}.maagi.com</span>
                </div>
                <div class="flex justify-between items-center">
                  <span class="text-sm text-gray-500">{{ $t('tenant.expressCreation.preview.access') }}:</span>
                  <span class="text-sm font-medium text-gray-900">{{ formData.admin_email }}</span>
                </div>
                <div class="flex justify-between items-center">
                  <span class="text-sm text-gray-500">{{ $t('tenant.list.columns.plan') }}:</span>
                  <span class="text-sm font-medium text-gray-900">{{ getPlanName(formData.plan_type) }}</span>
                </div>
                <div v-if="selectedTemplate" class="flex justify-between items-center">
                  <span class="text-sm text-gray-500">{{ $t('tenant.templates.title') }}:</span>
                  <span class="text-sm font-medium text-gray-900">{{ selectedTemplate.name }}</span>
                </div>
              </div>
            </div>

            <div v-if="creating" class="text-center py-4">
              <div class="inline-flex items-center">
                <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-primary-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                <span class="text-sm text-gray-600">{{ $t('tenant.expressCreation.validation.processing') }}</span>
              </div>
              <div class="mt-2 text-xs text-gray-500">
                {{ $t('tenant.expressCreation.estimatedTime', { seconds: '25-30' }) }}
              </div>
            </div>
          </div>

          <!-- Footer buttons -->
          <div class="mt-6 flex items-center justify-between">
            <button
              v-if="currentStep > 0"
              type="button"
              @click="previousStep"
              :disabled="creating"
              class="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
            >
              {{ $t('common.general.back') }}
            </button>
            <div v-else></div>

            <div class="flex items-center space-x-3">
              <button
                type="button"
                @click="emit('close')"
                :disabled="creating"
                class="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
              >
                {{ $t('common.general.cancel') }}
              </button>
              <button
                type="submit"
                :disabled="!canProceed || creating"
                class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
              >
                <template v-if="currentStep < steps.length - 1">
                  {{ $t('common.general.next') }}
                </template>
                <template v-else>
                  <RocketLaunchIcon class="-ml-1 mr-2 h-4 w-4" />
                  {{ $t('tenant.expressCreation.preview.createButton') }}
                </template>
              </button>
            </div>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  RocketLaunchIcon,
  XMarkIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import { useTenantApiService } from '../services/tenantApiService'
import type { ExpressTenantRequest, TenantTemplate } from '../services/tenantApiService'
import { getDefaultCurrency } from '@/utils/currency'
import { configApi } from '@/services/configApi'

const { t, locale } = useI18n()
const tenantApi = useTenantApiService()

// Emits
const emit = defineEmits<{
  close: []
  created: [tenant: any]
}>()

// State
const currentStep = ref(0)
const creating = ref(false)
const templates = ref<TenantTemplate[]>([])
const errors = ref<Record<string, string>>({})

const steps = [
  { key: 'basic', title: t('tenant.expressCreation.steps.basic') },
  { key: 'template', title: t('tenant.expressCreation.steps.template') },
  { key: 'review', title: t('tenant.expressCreation.steps.review') }
]

const formData = ref<ExpressTenantRequest>({
  organization_name: '',
  admin_email: '',
  plan_type: 'starter',
  template: 'real-estate',
  domain: '',
  language: 'fr',
  currency: getDefaultCurrency(),
  country: ''
})

// Countries with a country profile (their settings apply to the agency). The
// agency's country is set once, so it is chosen here.
const countryCodes = ref<string[]>([])
const countryOptions = computed(() => {
  let names: Intl.DisplayNames | null = null
  try {
    names = new Intl.DisplayNames([String(locale.value)], { type: 'region' })
  } catch {
    names = null
  }
  return countryCodes.value
    .map((code) => ({ code, name: names?.of(code) ?? code }))
    .sort((a, b) => a.name.localeCompare(b.name))
})
onMounted(async () => {
  try {
    const packs = await configApi.listCountries()
    countryCodes.value = [...new Set(packs.filter((p) => p.isActive).flatMap((p) => p.countries))]
    if (!formData.value.country && countryCodes.value.includes('CI')) formData.value.country = 'CI'
  } catch {
    countryCodes.value = []
  }
})

// Computed
const suggestedDomain = computed(() => {
  if (!formData.value.organization_name) return ''
  return formData.value.organization_name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '')
    .substring(0, 30)
})

const finalDomain = computed(() => {
  return formData.value.domain || suggestedDomain.value
})

const selectedTemplate = computed(() => {
  return templates.value.find(t => t.id === formData.value.template)
})

const canProceed = computed(() => {
  if (currentStep.value === 0) {
    return formData.value.organization_name &&
           formData.value.admin_email &&
           formData.value.plan_type
  }
  return true
})

// Methods
const getStepClass = (index: number) => {
  if (index < currentStep.value) {
    return 'bg-primary-600 text-white'
  } else if (index === currentStep.value) {
    return 'bg-primary-100 text-primary-600 border-2 border-primary-600'
  } else {
    return 'bg-gray-200 text-gray-600'
  }
}

const getPlanDescription = (plan: string) => {
  const descriptions = {
    starter: t('tenant.expressCreation.form.planType.descriptions.starter'),
    pro: t('tenant.expressCreation.form.planType.descriptions.pro'),
    enterprise: t('tenant.expressCreation.form.planType.descriptions.enterprise')
  }
  return descriptions[plan as keyof typeof descriptions] || ''
}

const getPlanName = (plan: string) => {
  const names = {
    starter: t('tenant.expressCreation.form.planType.options.starter'),
    pro: t('tenant.expressCreation.form.planType.options.pro'),
    enterprise: t('tenant.expressCreation.form.planType.options.enterprise')
  }
  return names[plan as keyof typeof names] || plan
}

const validateStep = (step: number) => {
  errors.value = {}

  if (step === 0) {
    if (!formData.value.organization_name) {
      errors.value.organization_name = t('tenant.expressCreation.form.organizationName.required')
    } else if (formData.value.organization_name.length < 2) {
      errors.value.organization_name = t('tenant.expressCreation.form.organizationName.minLength')
    } else if (formData.value.organization_name.length > 100) {
      errors.value.organization_name = t('tenant.expressCreation.form.organizationName.maxLength')
    }

    if (!formData.value.admin_email) {
      errors.value.admin_email = t('tenant.expressCreation.form.adminEmail.required')
    } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(formData.value.admin_email)) {
      errors.value.admin_email = t('tenant.expressCreation.form.adminEmail.invalid')
    }

    const domain = finalDomain.value
    if (domain && domain.length < 3) {
      errors.value.domain = t('tenant.expressCreation.form.domain.minLength')
    } else if (domain && domain.length > 30) {
      errors.value.domain = t('tenant.expressCreation.form.domain.maxLength')
    } else if (domain && !/^[a-z0-9-]+$/.test(domain)) {
      errors.value.domain = t('tenant.expressCreation.form.domain.invalid')
    }
  }

  return Object.keys(errors.value).length === 0
}

const nextStep = async () => {
  if (!validateStep(currentStep.value)) {
    return
  }

  if (currentStep.value < steps.length - 1) {
    currentStep.value++
  } else {
    await createTenant()
  }
}

const previousStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const createTenant = async () => {
  creating.value = true

  try {
    // Set final domain
    if (!formData.value.domain) {
      formData.value.domain = suggestedDomain.value
    }

    const response = await tenantApi.createTenantExpress(formData.value)

    emit('created', response)
  } catch (error: any) {
    console.error('Failed to create tenant:', error)
    // Handle error - could show notification
  } finally {
    creating.value = false
  }
}

const loadTemplates = async () => {
  try {
    templates.value = await tenantApi.getTenantTemplates()
  } catch (error) {
    console.error('Failed to load templates:', error)
  }
}

// Auto-fill domain when organization name changes
watch(() => formData.value.organization_name, () => {
  if (!formData.value.domain) {
    // Clear any existing domain error when name changes
    if (errors.value.domain) {
      delete errors.value.domain
    }
  }
})

onMounted(() => {
  loadTemplates()
})
</script>