<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <div class="modal-header">
        <h2 class="text-2xl font-semibold text-gray-900">{{ t('prospects.createNew') }}</h2>
        <button @click="$emit('close')" class="btn-close">&times;</button>
      </div>

      <form @submit.prevent="handleSubmit" class="modal-body">
        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.email') }} *</label>
          <input
            v-model="formData.email"
            type="text"
            required
            :pattern="emailPattern"
            :title="t('prospects.validation.emailInvalid', 'Please enter a valid email address')"
            @invalid.prevent="handleEmailValidation"
            @input="(e: Event) => (e.target as HTMLInputElement).setCustomValidity('')"
          />
        </div>

        <div class="form-row form-row--titled">
          <div class="form-group">
            <label for="create-prospect-salutation" class="text-gray-800 font-medium">{{ t('salutation.label') }}</label>
            <SalutationSelect id="create-prospect-salutation" v-model="formData.salutation" data-testid="prospect-salutation" />
          </div>

          <div class="form-group">
            <label class="text-gray-800 font-medium">{{ t('prospects.firstName') }} *</label>
            <input v-model="formData.first_name" type="text" required />
          </div>

          <div class="form-group">
            <label class="text-gray-800 font-medium">{{ t('prospects.lastName') }} *</label>
            <input v-model="formData.last_name" type="text" required />
          </div>
        </div>

        <div class="form-group">
          <label for="create-prospect-phone" class="text-gray-800 font-medium">{{ t('prospects.phone') }} *</label>
          <PhoneInput id="create-prospect-phone" v-model="formData.phone_number" required />
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.sourceLabel') }} *</label>
          <select v-model="formData.source" required>
            <option value="website">{{ t('prospects.source.website') }}</option>
            <option value="agent">{{ t('prospects.source.agent') }}</option>
            <option value="referral">{{ t('prospects.source.referral') }}</option>
            <option value="walk_in">{{ t('prospects.source.walk_in') }}</option>
            <option value="social_media">{{ t('prospects.source.social_media') }}</option>
            <option value="advertisement">{{ t('prospects.source.advertisement') }}</option>
            <option value="unknown">{{ t('prospects.source.unknown') }}</option>
          </select>
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.engagementTypeLabel') }}</label>
          <select v-model="formData.engagement_type" data-testid="prospect-engagement-type">
            <option value="rental">{{ t('prospects.engagementType.rental') }}</option>
            <option value="sales">{{ t('prospects.engagementType.sales') }}</option>
            <option value="tax">{{ t('prospects.engagementType.tax') }}</option>
          </select>
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.desiredMoveDate') }}</label>
          <input v-model="formData.desired_move_date" type="date" />
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.budgetRange') }}</label>
          <div class="form-row">
            <div class="form-group" style="margin-bottom: 0;">
              <label class="text-gray-800 font-medium">{{ t('prospects.budgetMin') }}</label>
              <input v-model.number="budgetMin" type="number" min="0" step="100" />
            </div>
            <div class="form-group" style="margin-bottom: 0;">
              <label class="text-gray-800 font-medium">{{ t('prospects.budgetMax') }}</label>
              <input v-model.number="budgetMax" type="number" min="0" step="100" />
            </div>
          </div>
          <p v-if="budgetMin && budgetMax && budgetMax < budgetMin" class="text-xs text-red-600 mt-1">
            {{ t('prospects.validation.budgetMaxLessThanMin', 'Maximum budget cannot be less than minimum') }}
          </p>
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.notes') }}</label>
          <textarea
            v-model="formData.notes"
            rows="3"
            :placeholder="t('prospects.notesPlaceholder')"
          ></textarea>
        </div>

        <div class="modal-footer">
          <button type="button" @click="$emit('close')" class="btn-secondary">
            {{ t('common.cancel') }}
          </button>
          <button type="submit" class="btn-primary" :disabled="loading || !isFormValid">
            {{ loading ? t('common.creating') : t('common.create') }}
          </button>
        </div>

        <div v-if="error" class="error-message">{{ error }}</div>
      </form>
    </div>
  </div>

</template>

<script setup lang="ts">
import PhoneInput from '@/shared/components/PhoneInput.vue'
import SalutationSelect from '@/components/common/SalutationSelect.vue'
import { salutationForCreate } from '@/utils/salutation'
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { useProspects } from '@/composables/useProspects'
import type { CreateProspectRequest } from '@/types/prospect'

const emit = defineEmits<{
  close: []
  created: [prospect: any]
}>()

const { t } = useI18n()
const { createProspect } = useProspects()

const emailPattern = '[a-zA-Z0-9._%+\\-]+@[a-zA-Z0-9.\\-]+\\.[a-zA-Z]{2,}'

function handleEmailValidation(e: Event) {
  const input = e.target as HTMLInputElement
  if (input.validity.patternMismatch || input.validity.valueMissing) {
    input.setCustomValidity(t('prospects.validation.emailInvalid', 'Please enter a valid email address'))
  } else {
    input.setCustomValidity('')
  }
}

const formData = ref({
  email: '',
  salutation: '',
  first_name: '',
  last_name: '',
  phone_number: '',
  source: 'website',
  engagement_type: 'rental',
  notes: '',
  desired_move_date: undefined as string | undefined,
  budget_range: undefined
})

const budgetMin = ref<number | undefined>()
const budgetMax = ref<number | undefined>()
const loading = ref(false)
const error = ref<string | null>(null)

const isFormValid = computed(() => {
  if (!formData.value.email || !formData.value.first_name || !formData.value.last_name || !formData.value.phone_number) return false
  if (budgetMin.value && budgetMax.value && budgetMax.value < budgetMin.value) return false
  return true
})

async function handleSubmit() {
  loading.value = true
  error.value = null

  try {
    const payload: any = {
      email: formData.value.email.trim(),
      salutation: salutationForCreate(formData.value.salutation),
      first_name: formData.value.first_name.trim(),
      last_name: formData.value.last_name.trim(),
      phone_number: formData.value.phone_number.trim(),
      source: formData.value.source,
      engagement_type: formData.value.engagement_type,
      notes: formData.value.notes?.trim() || undefined
    }

    // Add desired_move_date if provided - convert to ISO 8601 format
    if (formData.value.desired_move_date) {
      const date = new Date(formData.value.desired_move_date)
      date.setHours(0, 0, 0, 0) // Set to midnight local time
      payload.desired_move_date = date.toISOString() // Converts to "2025-12-01T00:00:00.000Z"
    }

    // Add budget_range with correct Money structure if both min and max are provided
    if (budgetMin.value !== undefined && budgetMax.value !== undefined) {
      payload.budget_range = {
        min: {
          amount: Number(budgetMin.value),
          currency: getDefaultCurrency()
        },
        max: {
          amount: Number(budgetMax.value),
          currency: getDefaultCurrency()
        },
        currency: getDefaultCurrency()
      }
    }

    const prospect = await createProspect(payload)
    emit('created', prospect)

    // Reset form on success
    formData.value = {
      email: '',
      salutation: '',
      first_name: '',
      last_name: '',
      phone_number: '',
      source: 'website',
      engagement_type: 'rental',
      notes: '',
      desired_move_date: undefined,
      budget_range: undefined
    }
    budgetMin.value = undefined
    budgetMax.value = undefined
  } catch (e: any) {
    console.error('Create prospect error:', e)
    error.value = e.response?.data?.message || e.message || 'Failed to create prospect'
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
  max-width: 600px;
  max-height: 90vh;
  overflow: auto;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.5rem;
  border-bottom: 1px solid #e5e7eb;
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

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem;
}

.form-row--titled {
  grid-template-columns: 8rem 1fr 1fr;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
}

.form-group input,
.form-group select,
.form-group textarea {
  width: 100%;
  padding: 0.5rem;
  border: 1px solid #d1d5db;
  border-radius: 4px;
  font-size: 1rem;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  margin-top: 2rem;
}

.error-message {
  margin-top: 1rem;
  padding: 0.75rem;
  background: #fee2e2;
  color: #991b1b;
  border-radius: 4px;
}
</style>
