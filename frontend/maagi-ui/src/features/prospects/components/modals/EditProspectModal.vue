<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <div class="modal-header">
        <h2 class="text-2xl font-semibold text-gray-900">{{ t('prospects.editProspect') }}</h2>
        <button @click="$emit('close')" class="btn-close">&times;</button>
      </div>

      <form @submit.prevent="handleSubmit" class="modal-body">
        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.email') }}</label>
          <input v-model="prospect.email" type="email" disabled class="input-disabled" />
          <p class="help-text text-gray-600 text-sm">{{ t('prospects.emailNotEditable') }}</p>
        </div>

        <div class="form-row form-row--titled">
          <div class="form-group">
            <label for="edit-prospect-salutation" class="text-gray-800 font-medium">{{ t('salutation.label') }}</label>
            <SalutationSelect id="edit-prospect-salutation" v-model="formData.salutation" data-testid="prospect-salutation" />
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
          <label for="edit-prospect-phone" class="text-gray-800 font-medium">{{ t('prospects.phone') }}</label>
          <PhoneInput id="edit-prospect-phone" v-model="formData.phone_number" />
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
          <button type="submit" class="btn-primary" :disabled="loading">
            {{ loading ? t('common.updating') : t('common.update') }}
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
import { salutationForUpdate, salutationFromApi } from '@/utils/salutation'
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { useProspects } from '@/composables/useProspects'
import type { Prospect, UpdateProspectRequest } from '@/types/prospect'

const props = defineProps<{
  prospect: Prospect
}>()

const emit = defineEmits<{
  close: []
  updated: [prospect: Prospect]
}>()

const { t } = useI18n()
const { updateProspect } = useProspects()

const formData = ref<UpdateProspectRequest>({
  salutation: '',
  first_name: '',
  last_name: '',
  phone_number: '',
  engagement_type: 'rental',
  desired_move_date: undefined,
  budget_range: undefined,
  notes: ''
})

const budgetMin = ref<number | undefined>()
const budgetMax = ref<number | undefined>()
const loading = ref(false)
const error = ref<string | null>(null)

// Pre-fill form with existing prospect data
onMounted(() => {
  formData.value = {
    salutation: salutationFromApi(props.prospect.salutation),
    first_name: props.prospect.first_name,
    last_name: props.prospect.last_name,
    phone_number: props.prospect.phone_number,
    engagement_type: props.prospect.engagement_type || 'rental',
    desired_move_date: props.prospect.desired_move_date,
    notes: props.prospect.notes,
    interested_properties: props.prospect.interested_properties
  }

  // Pre-fill budget range if exists
  if (props.prospect.budget_range) {
    budgetMin.value = props.prospect.budget_range.min.amount
    budgetMax.value = props.prospect.budget_range.max.amount
  }
})

async function handleSubmit() {
  loading.value = true
  error.value = null

  try {
    // Build budget range if both values are provided
    if (budgetMin.value !== undefined && budgetMax.value !== undefined) {
      formData.value.budget_range = {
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
    } else {
      formData.value.budget_range = undefined
    }

    // '' clears the stored title; the field is always sent so the form is the source of truth.
    formData.value.salutation = salutationForUpdate(formData.value.salutation)
    const updatedProspect = await updateProspect(props.prospect.id, formData.value)
    emit('updated', updatedProspect)
  } catch (e: any) {
    error.value = e.message || 'Failed to update prospect'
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

.input-disabled {
  background-color: #f3f4f6;
  cursor: not-allowed;
}

.help-text {
  margin-top: 0.25rem;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  margin-top: 2rem;
}

.btn-primary {
  background: #3b82f6;
  color: white;
  padding: 0.5rem 1rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
}

.btn-primary:hover:not(:disabled) {
  background: #2563eb;
}

.btn-primary:disabled {
  background: #9ca3af;
  cursor: not-allowed;
}

.btn-secondary {
  background: #f3f4f6;
  color: #374151;
  padding: 0.5rem 1rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
}

.btn-secondary:hover {
  background: #e5e7eb;
}

.error-message {
  margin-top: 1rem;
  padding: 0.75rem;
  background: #fee2e2;
  color: #991b1b;
  border-radius: 4px;
}
</style>
