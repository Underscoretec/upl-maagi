<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <div class="modal-header">
        <h2 class="text-2xl font-semibold text-gray-900">{{ t('prospects.convertToRenter', 'Convert to Renter') }}</h2>
        <button @click="$emit('close')" class="btn-close">&times;</button>
      </div>

      <form @submit.prevent="handleSubmit" class="modal-body">
        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.propertyId', 'Property ID') }} *</label>
          <input
            v-model="propertyId"
            type="text"
            required
            :placeholder="t('prospects.propertyIdPlaceholder', 'Enter property ID')"
          />
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.moveInDate', 'Move-in Date') }} *</label>
          <input
            v-model="moveInDate"
            type="date"
            required
          />
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.leaseId', 'Lease ID') }}</label>
          <input
            v-model="leaseId"
            type="text"
            :placeholder="t('prospects.leaseIdPlaceholder', 'Optional - link to existing lease')"
          />
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('common.notes', 'Notes') }}</label>
          <textarea
            v-model="notes"
            rows="3"
            :placeholder="t('prospects.conversionNotesPlaceholder', 'Optional notes about the conversion')"
          ></textarea>
        </div>

        <div class="modal-footer">
          <button type="button" @click="$emit('close')" class="btn-secondary">
            {{ t('common.cancel') }}
          </button>
          <button type="submit" class="btn-success" :disabled="loading || !propertyId.trim() || !moveInDate">
            {{ loading ? t('common.processing', 'Processing...') : t('prospects.convertToRenter', 'Convert to Renter') }}
          </button>
        </div>

        <div v-if="error" class="error-message">{{ error }}</div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useProspects } from '@/composables/useProspects'

const props = defineProps<{
  prospectId: string
}>()

const emit = defineEmits<{
  close: []
  converted: [prospect: any]
}>()

const { t } = useI18n()
const { convertToRenter } = useProspects()

const propertyId = ref('')
const moveInDate = ref('')
const leaseId = ref('')
const notes = ref('')
const loading = ref(false)
const error = ref<string | null>(null)

async function handleSubmit() {
  if (!propertyId.value.trim() || !moveInDate.value) {
    error.value = 'Property ID and move-in date are required'
    return
  }

  loading.value = true
  error.value = null

  try {
    const data: { property_id: string; move_in_date: string; lease_id?: string; notes?: string } = {
      property_id: propertyId.value.trim(),
      move_in_date: moveInDate.value
    }
    if (leaseId.value.trim()) {
      data.lease_id = leaseId.value.trim()
    }
    if (notes.value.trim()) {
      data.notes = notes.value.trim()
    }

    const prospect = await convertToRenter(props.prospectId, data)
    emit('converted', prospect)
  } catch (e: any) {
    error.value = e.message || 'Failed to convert prospect to renter'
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
  max-width: 500px;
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

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
}

.form-group input,
.form-group textarea {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #d1d5db;
  border-radius: 4px;
  font-size: 1rem;
  font-family: inherit;
}

.form-group textarea {
  resize: vertical;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
}

.btn-success {
  background: #059669;
  color: white;
  padding: 0.5rem 1rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
}

.btn-success:hover:not(:disabled) {
  background: #047857;
}

.btn-success:disabled {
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
