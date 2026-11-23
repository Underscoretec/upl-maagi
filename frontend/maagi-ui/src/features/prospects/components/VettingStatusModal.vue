<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <div class="modal-header">
        <h2 class="text-2xl font-semibold text-gray-900">{{ t('prospects.vettingStatus') }}</h2>
        <button @click="$emit('close')" class="btn-close">&times;</button>
      </div>

      <div class="modal-body">
        <div v-if="loading" class="loading text-gray-800">{{ t('common.loading') }}</div>
        <div v-else-if="error" class="error-message">{{ error }}</div>
        <div v-else-if="vettingData" class="vetting-details">
          <div class="status-overview">
            <h3 class="text-lg font-semibold text-gray-900">{{ t('prospects.overallStatus') }}</h3>
            <div class="status-badge" :class="`status-${vettingData.status}`">
              {{ t(`prospects.vettingStatuses.${vettingData.status}`, vettingData.status) }}
            </div>
            <div v-if="vettingData.overall_score" class="score text-gray-900">
              {{ t('prospects.score') }}: {{ vettingData.overall_score }} / {{ vettingData.pass_threshold }}
            </div>
            <div v-if="vettingData.passed !== undefined" class="result text-gray-900">
              {{ vettingData.passed ? t('prospects.passed') : t('prospects.failed') }}
            </div>
          </div>

          <div class="vetting-steps">
            <h3 class="text-lg font-semibold text-gray-900">{{ t('prospects.vettingSteps') }}</h3>
            <div v-for="(step, index) in vettingData.steps" :key="index" class="step-item">
              <div class="step-header">
                <span class="step-name text-gray-900">{{ step.step_name }}</span>
                <span class="step-status" :class="`status-${step.status}`">
                  {{ t(`prospects.vettingStatuses.${step.status}`, step.status) }}
                </span>
              </div>
              <div v-if="step.result" class="step-result" :class="`result-${step.result}`">
                {{ t(`prospects.result.${step.result}`) }}
                <span v-if="step.score"> ({{ step.score }})</span>
              </div>
              <div v-if="step.notes" class="step-notes text-gray-700">{{ step.notes }}</div>
              <div v-if="step.completed_at" class="step-completed text-gray-600">
                {{ t('prospects.completed') }}: {{ formatDateTime(step.completed_at) }}
              </div>
            </div>
          </div>

          <div v-if="vettingData.completed_at" class="completed-info text-gray-700">
            {{ t('prospects.vettingCompleted') }}: {{ formatDateTime(vettingData.completed_at) }}
          </div>
        </div>
      </div>

      <div class="modal-footer">
        <button @click="$emit('close')" class="btn-primary">
          {{ t('common.close') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useProspects } from '@/composables/useProspects'
import { formatDateTime as _formatDateTime } from '@/utils/date'
import type { VettingStatus } from '@/types/prospect'

const props = defineProps<{
  prospectId: string
}>()

defineEmits<{
  close: []
}>()

const { t, locale } = useI18n()
const { fetchVettingStatus } = useProspects()

const vettingData = ref<VettingStatus | null>(null)
const loading = ref(false)
const error = ref<string | null>(null)

onMounted(async () => {
  loading.value = true
  try {
    vettingData.value = await fetchVettingStatus(props.prospectId)
  } catch (e: any) {
    error.value = e.message || t('prospects.vettingFetchError', 'Failed to fetch vetting status')
  } finally {
    loading.value = false
  }
})

const formatDateTime = (date: string) => _formatDateTime(date, locale.value)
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
  max-width: 700px;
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
  font-size: 1.25rem;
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

.status-overview {
  text-align: center;
  padding: 1.5rem;
  background: #f9fafb;
  border-radius: 8px;
  margin-bottom: 2rem;
}

.status-overview h3 {
  margin: 0 0 1rem;
}

.status-badge {
  display: inline-block;
  padding: 0.5rem 1rem;
  border-radius: 20px;
  font-weight: 600;
  margin-bottom: 1rem;
}

.status-pending { background: #fef3c7; color: #92400e; }
.status-in_progress { background: #dbeafe; color: #1e40af; }
.status-completed { background: #d1fae5; color: #065f46; }
.status-failed { background: #fee2e2; color: #991b1b; }

.score {
  font-size: 1.25rem;
  font-weight: 600;
  margin: 0.5rem 0;
}

.result {
  font-weight: 500;
}

.vetting-steps h3 {
  margin-bottom: 1rem;
}

.step-item {
  padding: 1rem;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  margin-bottom: 1rem;
}

.step-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.5rem;
}

.step-name {
  font-weight: 600;
}

.step-status {
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.875rem;
}

.step-result {
  margin: 0.5rem 0;
  font-weight: 500;
}

.result-pass { color: #065f46; }
.result-fail { color: #991b1b; }

.step-notes {
  font-size: 0.875rem;
  color: #6b7280;
  margin: 0.5rem 0;
}

.step-completed {
  font-size: 0.75rem;
  color: #9ca3af;
}

.completed-info {
  margin-top: 2rem;
  text-align: center;
  font-size: 0.875rem;
  color: #6b7280;
}

.modal-footer {
  padding: 1.5rem;
  border-top: 1px solid #e5e7eb;
  display: flex;
  justify-content: flex-end;
}

.loading {
  text-align: center;
  padding: 2rem;
}

.error-message {
  padding: 1rem;
  background: #fee2e2;
  color: #991b1b;
  border-radius: 4px;
}
</style>
