<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <div class="modal-header">
        <h2 class="text-2xl font-semibold text-gray-900">{{ t('prospects.bulkImportModal.title') }}</h2>
        <button @click="$emit('close')" class="close-button">&times;</button>
      </div>

      <div class="modal-body">
        <p class="text-gray-700 mb-6">{{ t('prospects.bulkImportModal.description') }}</p>

        <!-- Template Download -->
        <div class="template-section">
          <button @click="downloadTemplate" class="btn-secondary mb-4">
            {{ t('prospects.bulkImportModal.downloadTemplate') }}
          </button>
          <p class="text-sm text-gray-600 mb-4">{{ t('prospects.bulkImportModal.templateInfo') }}</p>

          <div class="field-info">
            <p class="text-sm text-gray-700">{{ t('prospects.bulkImportModal.requiredFields') }}</p>
            <p class="text-sm text-gray-600">Optional: phone_number, source, interested_properties, tags, notes</p>
          </div>
        </div>

        <!-- File Upload -->
        <div class="upload-section">
          <div
            class="drop-zone"
            :class="{ 'drop-zone-active': isDragging }"
            @drop.prevent="handleDrop"
            @dragover.prevent="isDragging = true"
            @dragleave.prevent="isDragging = false"
          >
            <input
              type="file"
              ref="fileInput"
              accept=".csv"
              @change="handleFileSelect"
              class="file-input"
              id="file-input"
            />
            <label for="file-input" class="drop-zone-content">
              <div v-if="!selectedFile">
                <svg class="upload-icon" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
                </svg>
                <p class="text-gray-700 font-medium">{{ t('prospects.bulkImportModal.selectFile') }}</p>
                <p class="text-gray-500 text-sm mt-1">or drag and drop CSV file here</p>
              </div>
              <div v-else class="selected-file-display">
                <svg class="file-icon" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                </svg>
                <div>
                  <p class="text-gray-900 font-medium">{{ selectedFile.name }}</p>
                  <p class="text-gray-500 text-sm">{{ formatFileSize(selectedFile.size) }}</p>
                </div>
                <button @click.prevent="clearFile" class="clear-button" type="button">✕</button>
              </div>
            </label>
          </div>
        </div>

        <!-- Error Message -->
        <div v-if="error" class="error-message">
          {{ error }}
        </div>

        <!-- Success Message -->
        <div v-if="successMessage" class="success-message">
          {{ successMessage }}
        </div>

        <!-- Job Status Indicator -->
        <div v-if="currentJobId && jobStatus" class="job-status-indicator">
          <div class="status-header">
            <span class="status-label">Job Status:</span>
            <span :class="`status-badge status-${jobStatus}`">{{ jobStatus }}</span>
          </div>
          <div v-if="jobStatus === 'processing'" class="progress-bar">
            <div class="progress-bar-fill"></div>
          </div>
          <p class="text-xs text-gray-600 mt-2">Job ID: {{ currentJobId }}</p>
        </div>
      </div>

      <div class="modal-footer">
        <button @click="$emit('close')" class="btn-secondary">{{ t('common.cancel') }}</button>
        <button
          @click="handleImport"
          :disabled="!selectedFile || importing"
          class="btn-primary"
        >
          {{ importing ? t('prospects.bulkImportModal.importing') : t('common.submit') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { prospectApi } from '@/services/prospectApi'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const emit = defineEmits(['close', 'imported'])
const toast = useToast()

const fileInput = ref<HTMLInputElement | null>(null)
const selectedFile = ref<File | null>(null)
const importing = ref(false)
const error = ref<string | null>(null)
const successMessage = ref<string | null>(null)
const isDragging = ref(false)
const currentJobId = ref<string | null>(null)
const jobStatus = ref<string | null>(null)

function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]

  if (file) {
    if (!file.name.endsWith('.csv')) {
      error.value = t('prospects.bulkImportModal.validationError')
      selectedFile.value = null
      return
    }

    selectedFile.value = file
    error.value = null
    successMessage.value = null
  }
}

function clearFile() {
  selectedFile.value = null
  if (fileInput.value) {
    fileInput.value.value = ''
  }
  error.value = null
}

function handleDrop(event: DragEvent) {
  isDragging.value = false
  const files = event.dataTransfer?.files
  if (files && files.length > 0) {
    const file = files[0]
    if (file.name.endsWith('.csv')) {
      selectedFile.value = file
      error.value = null
      successMessage.value = null
    } else {
      error.value = t('prospects.bulkImportModal.validationError')
    }
  }
}

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

async function downloadTemplate() {
  try {
    const blob = await prospectApi.getImportTemplate()
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = 'prospects_import_template.csv'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)
  } catch (err: any) {
    error.value = 'Failed to download template: ' + (err.message || 'Unknown error')
  }
}

async function handleImport() {
  if (!selectedFile.value) {
    error.value = t('prospects.bulkImportModal.validationError')
    return
  }

  importing.value = true
  error.value = null
  successMessage.value = null

  try {
    // Import prospects using the file directly
    const result = await prospectApi.bulkImport(selectedFile.value)

    // Extract job ID from response
    currentJobId.value = result.job_id
    jobStatus.value = 'pending'

    // Show toast notification
    toast.info(
      `Processing ${selectedFile.value.name}. You'll be notified when complete.`,
      'Import Started'
    )

    // Close modal immediately - App.vue global handler will show completion notifications
    importing.value = false
    emit('close')
  } catch (err: any) {
    error.value = t('prospects.bulkImportModal.errorMessage', {
      error: err.response?.data?.error || err.message
    })
    importing.value = false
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
  max-width: 600px;
  width: 90%;
  max-height: 90vh;
  overflow-y: auto;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.5rem;
  border-bottom: 1px solid #e5e7eb;
}

.close-button {
  background: none;
  border: none;
  font-size: 2rem;
  color: #6b7280;
  cursor: pointer;
  padding: 0;
  width: 2rem;
  height: 2rem;
  display: flex;
  align-items: center;
  justify-content: center;
}

.close-button:hover {
  color: #374151;
}

.modal-body {
  padding: 1.5rem;
}

.template-section {
  margin-bottom: 2rem;
  padding: 1rem;
  background: #f9fafb;
  border-radius: 4px;
}

.field-info {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid #e5e7eb;
}

.upload-section {
  margin: 2rem 0;
}

.drop-zone {
  border: 2px dashed #d1d5db;
  border-radius: 8px;
  padding: 2rem;
  text-align: center;
  transition: all 0.3s ease;
  background: #f9fafb;
  cursor: pointer;
}

.drop-zone:hover {
  border-color: #3b82f6;
  background: #eff6ff;
}

.drop-zone-active {
  border-color: #3b82f6;
  background: #dbeafe;
  transform: scale(1.02);
}

.drop-zone-content {
  display: block;
  cursor: pointer;
}

.file-input {
  display: none;
}

.upload-icon {
  width: 3rem;
  height: 3rem;
  margin: 0 auto 1rem;
  color: #6b7280;
}

.selected-file-display {
  display: flex;
  align-items: center;
  gap: 1rem;
  justify-content: center;
}

.file-icon {
  width: 2rem;
  height: 2rem;
  color: #3b82f6;
  flex-shrink: 0;
}

.clear-button {
  background: none;
  border: none;
  color: #6b7280;
  font-size: 1.25rem;
  cursor: pointer;
  padding: 0.25rem 0.5rem;
}

.clear-button:hover {
  color: #374151;
}

.error-message {
  margin-top: 1rem;
  padding: 1rem;
  background: #fee2e2;
  color: #991b1b;
  border-radius: 4px;
  font-weight: 500;
}

.success-message {
  margin-top: 1rem;
  padding: 1rem;
  background: #d1fae5;
  color: #065f46;
  border-radius: 4px;
  font-weight: 500;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  padding: 1.5rem;
  border-top: 1px solid #e5e7eb;
}

.btn-primary,
.btn-secondary {
  padding: 0.5rem 1rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
  transition: background 0.2s;
}

.btn-primary {
  background: #3b82f6;
  color: white;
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
}

.btn-secondary:hover {
  background: #e5e7eb;
}

.job-status-indicator {
  margin-top: 1rem;
  padding: 1rem;
  background: #f9fafb;
  border-radius: 4px;
  border: 1px solid #e5e7eb;
}

.status-header {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  margin-bottom: 0.5rem;
}

.status-label {
  font-weight: 600;
  color: #374151;
  font-size: 0.875rem;
}

.status-badge {
  display: inline-block;
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.875rem;
  font-weight: 500;
  text-transform: uppercase;
}

.status-pending {
  background: #dbeafe;
  color: #1e40af;
}

.status-processing {
  background: #fef3c7;
  color: #92400e;
}

.status-completed {
  background: #d1fae5;
  color: #065f46;
}

.status-failed {
  background: #fee2e2;
  color: #991b1b;
}

.progress-bar {
  width: 100%;
  height: 8px;
  background: #e5e7eb;
  border-radius: 4px;
  overflow: hidden;
  margin-top: 0.75rem;
}

.progress-bar-fill {
  height: 100%;
  background: linear-gradient(90deg, #3b82f6, #2563eb);
  animation: progress-animation 2s ease-in-out infinite;
  width: 100%;
}

@keyframes progress-animation {
  0% {
    transform: translateX(-100%);
  }
  100% {
    transform: translateX(100%);
  }
}
</style>
