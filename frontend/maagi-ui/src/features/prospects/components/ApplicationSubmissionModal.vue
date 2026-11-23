<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <div class="modal-header">
        <h2 class="text-2xl font-semibold text-gray-900">{{ t('prospects.submitApplication') }}</h2>
        <button @click="$emit('close')" class="btn-close">&times;</button>
      </div>

      <form @submit.prevent="handleSubmit" class="modal-body">
        <!-- Property Selection (from interested properties) -->
        <div v-if="interestedProperties?.length" class="mb-6">
          <h3 class="text-lg font-semibold text-gray-900 mb-3">{{ t('prospects.applicationProperty', 'Property to Apply For') }}</h3>
          <div class="space-y-2">
            <label
              v-for="propId in interestedProperties"
              :key="propId"
              class="flex items-center gap-3 p-3 border rounded-lg cursor-pointer"
              :class="selectedPropertyId === propId ? 'border-blue-500 bg-blue-50' : 'border-gray-200 hover:border-gray-300'"
            >
              <input
                type="radio"
                :value="propId"
                v-model="selectedPropertyId"
                class="h-4 w-4 text-blue-600 flex-shrink-0"
              />
              <div class="flex-1 min-w-0">
                <p class="text-sm font-medium text-gray-900 truncate">
                  {{ propertyDetails[propId]?.title || propId }}
                  <span v-if="propertyDetails[propId]?.propertyCode" class="ml-1 text-xs font-mono text-gray-500">{{ propertyDetails[propId].propertyCode }}</span>
                </p>
                <p v-if="propertyDetails[propId]?.address || propertyDetails[propId]?.city" class="text-xs text-gray-500 truncate">
                  {{ [propertyDetails[propId]?.neighborhood, propertyDetails[propId]?.address, propertyDetails[propId]?.city].filter(Boolean).join(', ') }}
                </p>
                <div v-if="propertyDetails[propId]" class="flex items-center gap-2 mt-1 text-xs text-gray-400">
                  <span v-if="propertyDetails[propId].type">{{ propertyDetails[propId].type }}</span>
                  <span v-if="propertyDetails[propId].bedrooms">· {{ propertyDetails[propId].bedrooms }}ch</span>
                  <span v-if="propertyDetails[propId].area">· {{ propertyDetails[propId].area }} m²</span>
                </div>
              </div>
            </label>
          </div>
        </div>
        <div v-else class="bg-amber-50 border border-amber-200 rounded-lg p-3 mb-6">
          <p class="text-sm text-amber-700">
            {{ t('prospects.noInterestedProperties', 'No properties were selected during the visit phase. The application will proceed without a specific property.') }}
          </p>
        </div>

        <!-- Personal Information Section -->
        <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ t('prospects.personalInfo') }}</h3>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.dateOfBirth') }} *</label>
          <input
            v-model="formData.personal_info.date_of_birth"
            type="date"
            required
            class="form-input"
            @invalid.prevent="(e: Event) => (e.target as HTMLInputElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
            @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
          />
          <p v-if="dateOfBirth && !isValidAge" class="text-xs text-red-600 mt-1">
            {{ t('prospects.validation.invalidAge', 'Age must be between 18 and 100 years') }}
          </p>
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.numberOfChildren') }}</label>
          <input v-model.number="formData.personal_info.number_of_children" type="number" min="0" class="form-input" />
        </div>

        <!-- Previous Address -->
        <h4 class="text-md font-semibold text-gray-900 mb-3 mt-4">{{ t('prospects.previousAddress') }}</h4>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('common.street') }} *</label>
          <input
            v-model="formData.personal_info.previous_address.street"
            type="text"
            required
            class="form-input"
            @invalid.prevent="(e: Event) => (e.target as HTMLInputElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
            @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
          />
        </div>

        <div class="form-row">
          <div class="form-group">
            <label class="text-gray-800 font-medium">{{ t('common.city') }} *</label>
            <input
              v-model="formData.personal_info.previous_address.city"
              type="text"
              required
              class="form-input"
              @invalid.prevent="(e: Event) => (e.target as HTMLInputElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
              @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
            />
          </div>

          <div class="form-group">
            <label class="text-gray-800 font-medium">{{ t('common.country') }} *</label>
            <input
              v-model="formData.personal_info.previous_address.country"
              type="text"
              required
              class="form-input"
              @invalid.prevent="(e: Event) => (e.target as HTMLInputElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
              @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
            />
          </div>
        </div>

        <!-- Emergency Contact -->
        <h4 class="text-md font-semibold text-gray-900 mb-3 mt-4">{{ t('prospects.emergencyContact') }}</h4>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.contactName') }} *</label>
          <input
            v-model="formData.personal_info.emergency_contact.name"
            type="text"
            required
            class="form-input"
            @invalid.prevent="(e: Event) => (e.target as HTMLInputElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
            @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
          />
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('common.phone') }} *</label>
          <input
            v-model="formData.personal_info.emergency_contact.phone_number"
            type="tel"
            required
            class="form-input"
            @invalid.prevent="(e: Event) => (e.target as HTMLInputElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
            @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
          />
        </div>

        <!-- Employment Information Section -->
        <h3 class="text-lg font-semibold text-gray-900 mb-4 mt-6">{{ t('prospects.employmentInfo') }}</h3>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.employmentStatus') }} *</label>
          <select
            v-model="formData.employment_info.employment_status"
            required
            class="form-input"
            @invalid.prevent="(e: Event) => (e.target as HTMLSelectElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
            @change="(e: Event) => (e.target as HTMLSelectElement).setCustomValidity('')"
          >
            <option value="employed">{{ t('prospects.statusEmployed') }}</option>
            <option value="self_employed">{{ t('prospects.statusSelfEmployed') }}</option>
            <option value="unemployed">{{ t('prospects.statusUnemployed') }}</option>
            <option value="student">{{ t('prospects.statusStudent') }}</option>
            <option value="retired">{{ t('prospects.statusRetired') }}</option>
          </select>
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.yearsEmployed') }}</label>
          <input v-model.number="formData.employment_info.years_employed" type="number" min="0" step="1" class="form-input" />
        </div>

        <!-- Employer Contact -->
        <h4 class="text-md font-semibold text-gray-900 mb-3 mt-4">{{ t('prospects.employerContact') }}</h4>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.contactName') }} *</label>
          <input
            v-model="formData.employment_info.employer_contact.name"
            type="text"
            required
            class="form-input"
            :placeholder="t('prospects.employerContactPlaceholder', 'Contact name')"
            @invalid.prevent="(e: Event) => (e.target as HTMLInputElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
            @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
          />
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('common.phone') }} *</label>
          <input
            v-model="formData.employment_info.employer_contact.phone_number"
            type="tel"
            required
            class="form-input"
            @invalid.prevent="(e: Event) => (e.target as HTMLInputElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
            @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
          />
        </div>

        <div class="form-group">
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-700">{{ t('prospects.incomeVerified', 'Income verified') }}</span>
            <label class="relative inline-flex items-center cursor-pointer">
              <input type="checkbox" v-model="formData.employment_info.income_verified" class="sr-only peer" />
              <div class="w-11 h-6 bg-gray-200 peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"></div>
            </label>
          </div>
        </div>

        <!-- References Section -->
        <h3 class="text-lg font-semibold text-gray-900 mb-4 mt-6">{{ t('prospects.references') }}</h3>

        <div v-for="(reference, index) in formData.references" :key="index" class="reference-item">
          <div class="reference-header">
            <h4 class="text-md font-semibold text-gray-900">{{ t('prospects.reference') }} {{ index + 1 }}</h4>
            <button
              v-if="formData.references.length > 1"
              type="button"
              @click="removeReference(index)"
              class="text-red-600 hover:text-red-800 text-sm"
            >
              {{ t('common.delete') }}
            </button>
          </div>

          <div class="form-group">
            <label class="text-gray-800 font-medium">{{ t('prospects.referenceName') }} *</label>
            <input
              v-model="reference.name"
              type="text"
              required
              class="form-input"
              @invalid.prevent="(e: Event) => (e.target as HTMLInputElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
              @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
            />
          </div>

          <div class="form-row">
            <div class="form-group">
              <label class="text-gray-800 font-medium">{{ t('prospects.relationship') }} *</label>
              <select
                v-model="reference.relationship"
                required
                class="form-input"
                @invalid.prevent="(e: Event) => (e.target as HTMLSelectElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
                @change="(e: Event) => (e.target as HTMLSelectElement).setCustomValidity('')"
              >
                <option value="former_landlord">{{ t('prospects.relationshipFormerLandlord') }}</option>
                <option value="employer">{{ t('prospects.relationshipEmployer') }}</option>
                <option value="colleague">{{ t('prospects.relationshipColleague') }}</option>
                <option value="friend">{{ t('prospects.relationshipFriend') }}</option>
                <option value="family">{{ t('prospects.relationshipFamily') }}</option>
                <option value="other">{{ t('prospects.relationshipOther') }}</option>
              </select>
            </div>

            <div class="form-group">
              <label class="text-gray-800 font-medium">{{ t('prospects.yearsKnown') }} *</label>
              <input
                v-model.number="reference.years_known"
                type="number"
                min="0"
                step="1"
                required
                class="form-input"
                @invalid.prevent="(e: Event) => (e.target as HTMLInputElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
                @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
              />
            </div>
          </div>

          <div class="form-group">
            <label class="text-gray-800 font-medium">{{ t('common.phone') }} *</label>
            <input
              v-model="reference.phone"
              type="tel"
              required
              class="form-input"
              @invalid.prevent="(e: Event) => (e.target as HTMLInputElement).setCustomValidity(t('prospects.validation.required', 'Ce champ est obligatoire'))"
              @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
            />
          </div>
        </div>

        <button
          type="button"
          @click="addReference"
          class="btn-secondary mt-3"
        >
          + {{ t('prospects.addReference') }}
        </button>

        <!-- Consent Section -->
        <div class="consent-section">
          <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ t('prospects.consents') }}</h3>

          <label class="flex items-start gap-3 cursor-pointer group">
            <input
              v-model="formData.consent_credit_check"
              type="checkbox"
              required
              class="mt-1 h-5 w-5 rounded border-gray-300 text-blue-600 focus:ring-blue-500 cursor-pointer"
            />
            <span class="text-gray-800 font-medium flex-1">
              {{ t('prospects.consentCreditCheck') }}
              <span class="text-red-500">*</span>
            </span>
          </label>
        </div>

        <div v-if="error" class="error-message">
          <strong>Error:</strong> {{ error }}
        </div>

        <div class="modal-footer">
          <button type="button" @click="$emit('close')" class="btn-secondary">
            {{ t('common.cancel') }}
          </button>
          <button type="submit" class="btn-primary" :disabled="loading || !isFormValid">
            {{ loading ? t('common.submitting') : t('common.submit') }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useProspects } from '@/composables/useProspects'
import { propertyApi } from '@/services/propertyApi'
import type { ReferenceSubmission } from '@/types/prospect'

const props = defineProps<{
  prospectId: string
  interestedProperties?: string[]
}>()

const emit = defineEmits<{
  close: []
  submitted: [prospect: any]
}>()

const { t } = useI18n()
const { submitApplication } = useProspects()

const formData = ref({
  personal_info: {
    date_of_birth: '',
    number_of_children: 0,
    previous_address: {
      street: '',
      city: '',
      country: ''
    },
    emergency_contact: {
      name: '',
      phone_number: ''
    }
  },
  employment_info: {
    employment_status: 'employed',
    employer_contact: {
      name: '',
      phone_number: ''
    },
    income_verified: false,
    years_employed: 0
  },
  references: [
    {
      name: '',
      relationship: 'former_landlord',
      phone: '',
      years_known: 0
    }
  ] as ReferenceSubmission[],
  consent_credit_check: false
})

const loading = ref(false)
const error = ref<string | null>(null)

const dateOfBirth = computed(() => formData.value.personal_info.date_of_birth)

const isValidAge = computed(() => {
  if (!dateOfBirth.value) return false
  const dob = new Date(dateOfBirth.value)
  const age = Math.floor((Date.now() - dob.getTime()) / (365.25 * 24 * 60 * 60 * 1000))
  return age >= 18 && age <= 100
})

const isFormValid = computed(() => {
  if (!dateOfBirth.value || !isValidAge.value) return false
  return true
})

const selectedPropertyId = ref<string>('')
const propertyDetails = ref<Record<string, any>>({})

onMounted(async () => {
  if (props.interestedProperties?.length) {
    for (const propId of props.interestedProperties) {
      try {
        const prop = await propertyApi.getProperty(propId)
        propertyDetails.value[propId] = prop
      } catch {
        // ignore individual property fetch errors
      }
    }
    if (props.interestedProperties.length === 1) {
      selectedPropertyId.value = props.interestedProperties[0]
    }
  }
})

function addReference() {
  formData.value.references.push({
    name: '',
    relationship: 'former_landlord',
    phone: '',
    years_known: 0
  })
}

function removeReference(index: number) {
  formData.value.references.splice(index, 1)
}

async function handleSubmit() {
  loading.value = true
  error.value = null

  try {
    // Convert date to ISO 8601 format
    const date = new Date(formData.value.personal_info.date_of_birth)
    date.setHours(0, 0, 0, 0)

    const payload = {
      personal_info: {
        date_of_birth: date.toISOString(),
        number_of_children: Number(formData.value.personal_info.number_of_children) || 0,
        previous_address: {
          street: formData.value.personal_info.previous_address.street.trim(),
          city: formData.value.personal_info.previous_address.city.trim(),
          country: formData.value.personal_info.previous_address.country.trim()
        },
        emergency_contact: {
          name: formData.value.personal_info.emergency_contact.name.trim(),
          phone_number: formData.value.personal_info.emergency_contact.phone_number.trim()
        }
      },
      employment_info: {
        employment_status: formData.value.employment_info.employment_status,
        employer_contact: {
          name: formData.value.employment_info.employer_contact.name.trim(),
          phone_number: formData.value.employment_info.employer_contact.phone_number.trim()
        },
        income_verified: Boolean(formData.value.employment_info.income_verified),
        years_employed: Number(formData.value.employment_info.years_employed) || 0
      },
      references: formData.value.references.map(ref => ({
        name: ref.name.trim(),
        relationship: ref.relationship,
        phone: ref.phone.trim(),
        years_known: Number(ref.years_known) || 0
      })),
      consent_credit_check: Boolean(formData.value.consent_credit_check)
    }

    console.log('Submitting application payload:', JSON.stringify(payload, null, 2))

    const prospect = await submitApplication(props.prospectId, payload)
    console.log('Application submitted successfully:', prospect)
    emit('submitted', prospect)
  } catch (e: any) {
    console.error('Application submission error:', e)

    let errorMessage = 'Failed to submit application'

    if (e.response?.data?.message) {
      errorMessage = e.response.data.message
    } else if (e.response?.data?.error) {
      errorMessage = e.response.data.error
    } else if (e.message) {
      errorMessage = e.message
    }

    if (e.response?.data?.errors) {
      const validationErrors = Object.entries(e.response.data.errors)
        .map(([field, msgs]) => `${field}: ${Array.isArray(msgs) ? msgs.join(', ') : msgs}`)
        .join('; ')
      errorMessage += ` - ${validationErrors}`
    }

    error.value = errorMessage
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  border-radius: 8px;
  width: 90%;
  max-width: 800px;
  max-height: 90vh;
  overflow: auto;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.5rem;
  border-bottom: 1px solid #e5e7eb;
  position: sticky;
  top: 0;
  background: white;
  z-index: 10;
}

.modal-header h2 {
  margin: 0;
}

.btn-close {
  background: none;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  color: #6b7280;
}

.modal-body {
  padding: 1.5rem;
}

.form-group {
  margin-bottom: 1.5rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
}

.form-input,
.form-group input,
.form-group select {
  width: 100%;
  padding: 0.5rem;
  border: 1px solid #d1d5db;
  border-radius: 4px;
  font-size: 1rem;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem;
}

.reference-item {
  padding: 1.5rem;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  margin-bottom: 1rem;
  background: #f9fafb;
}

.reference-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}

.consent-section {
  margin-top: 2rem;
  padding-top: 1.5rem;
  border-top: 1px solid #e5e7eb;
}

input[type="checkbox"] {
  flex-shrink: 0;
  accent-color: #2563eb;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  margin-top: 2rem;
  padding-top: 1.5rem;
  border-top: 1px solid #e5e7eb;
  position: sticky;
  bottom: 0;
  background: white;
}

.error-message {
  margin-top: 1rem;
  padding: 0.75rem;
  background: #fee2e2;
  color: #991b1b;
  border-radius: 4px;
}

.btn-primary {
  background: #2563eb;
  color: white;
  padding: 0.5rem 1.5rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
}

.btn-primary:hover:not(:disabled) {
  background: #1d4ed8;
}

.btn-primary:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-secondary {
  background: white;
  color: #374151;
  padding: 0.5rem 1.5rem;
  border: 1px solid #d1d5db;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
}

.btn-secondary:hover {
  background: #f3f4f6;
}
</style>
