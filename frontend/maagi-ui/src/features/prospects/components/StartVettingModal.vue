<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <div class="modal-header">
        <h2 class="text-2xl font-semibold text-gray-900">{{ t('prospects.startVetting', 'Start Vetting') }}</h2>
        <button @click="$emit('close')" class="btn-close">&times;</button>
      </div>

      <form @submit.prevent="handleSubmit" class="modal-body">
        <div class="info-message text-gray-900">
          {{ t('prospects.startVettingConfirm', 'This will begin the vetting process for this prospect. The prospect status will change to "In Vetting".') }}
        </div>

        <div class="form-group">
          <label class="text-gray-800 font-medium">{{ t('prospects.workflowType', 'Workflow Type') }}</label>
          <select v-model="workflowType">
            <option value="standard">{{ t('prospects.workflowStandard', 'Standard') }}</option>
            <option value="expedited">{{ t('prospects.workflowExpedited', 'Expedited') }}</option>
          </select>
        </div>

        <div class="form-group">
          <label class="flex items-center gap-2 text-gray-800 font-medium cursor-pointer">
            <input v-model="autoApprove" type="checkbox" class="rounded" />
            {{ t('prospects.autoApprove', 'Auto-approve if all checks pass') }}
          </label>
        </div>

        <div class="modal-footer">
          <button type="button" @click="$emit('close')" class="btn-secondary">
            {{ t('common.cancel') }}
          </button>
          <button type="submit" class="btn-primary" :disabled="loading">
            {{ loading ? t('common.processing', 'Processing...') : t('prospects.startVetting', 'Start Vetting') }}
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
  started: [prospect: any]
}>()

const { t } = useI18n()
const { startVetting } = useProspects()

const workflowType = ref('standard')
const autoApprove = ref(false)
const loading = ref(false)
const error = ref<string | null>(null)

async function handleSubmit() {
  loading.value = true
  error.value = null

  try {
    const prospect = await startVetting(props.prospectId, {
      workflow_type: workflowType.value,
      auto_approve: autoApprove.value
    })
    emit('started', prospect)
  } catch (e: any) {
    error.value = e.message || 'Failed to start vetting'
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

.info-message {
  padding: 1rem;
  background: #eff6ff;
  border: 1px solid #93c5fd;
  border-radius: 4px;
  margin-bottom: 1.5rem;
  font-size: 0.875rem;
}

.form-group {
  margin-bottom: 1.5rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
}

.form-group select {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #d1d5db;
  border-radius: 4px;
  font-size: 1rem;
  font-family: inherit;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
}

.btn-primary {
  background: #4f46e5;
  color: white;
  padding: 0.5rem 1rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
}

.btn-primary:hover:not(:disabled) {
  background: #4338ca;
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
