<template>
  <div class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex min-h-screen items-end justify-center px-4 pt-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        @click="$emit('cancel')"
      ></div>

      <!-- Modal panel -->
      <div class="inline-block transform overflow-hidden rounded-lg bg-white px-4 pt-5 pb-4 text-left align-bottom shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 sm:align-middle">
        <div class="sm:flex sm:items-start">
          <div class="mt-3 text-center sm:mt-0 sm:text-left w-full">
            <h3 class="text-lg font-medium leading-6 text-gray-900">
              {{ t('property.documents.edit.title') }}
            </h3>
            
            <form @submit.prevent="handleSubmit" class="mt-6 space-y-4">
              <!-- Document Name -->
              <div>
                <label for="document-name" class="block text-sm font-medium text-gray-700">
                  {{ t('property.documents.edit.name') }}
                </label>
                <input
                  id="document-name"
                  v-model="form.name"
                  type="text"
                  required
                  class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                  :placeholder="t('property.documents.edit.namePlaceholder')"
                />
                <p v-if="errors.name" class="mt-1 text-sm text-red-600">{{ errors.name }}</p>
              </div>

              <!-- Document Type -->
              <div>
                <label for="document-type" class="block text-sm font-medium text-gray-700">
                  {{ t('property.documents.edit.type') }}
                </label>
                <select
                  id="document-type"
                  v-model="form.type"
                  required
                  class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                >
                  <option value="legal">{{ t('property.documents.types.legal') }}</option>
                  <option value="financial">{{ t('property.documents.types.financial') }}</option>
                  <option value="technical">{{ t('property.documents.types.technical') }}</option>
                  <option value="photos">{{ t('property.documents.types.photos') }}</option>
                  <option value="other">{{ t('property.documents.types.other') }}</option>
                </select>
                <p v-if="errors.type" class="mt-1 text-sm text-red-600">{{ errors.type }}</p>
              </div>

              <!-- Description -->
              <div>
                <label for="document-description" class="block text-sm font-medium text-gray-700">
                  {{ t('property.documents.edit.description') }}
                </label>
                <textarea
                  id="document-description"
                  v-model="form.description"
                  rows="3"
                  class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                  :placeholder="t('property.documents.edit.descriptionPlaceholder')"
                ></textarea>
                <p v-if="errors.description" class="mt-1 text-sm text-red-600">{{ errors.description }}</p>
              </div>

              <!-- Tags -->
              <div>
                <label for="document-tags" class="block text-sm font-medium text-gray-700">
                  {{ t('property.documents.edit.tags') }}
                </label>
                <div class="mt-1">
                  <input
                    id="document-tags"
                    v-model="newTag"
                    type="text"
                    class="block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    :placeholder="t('property.documents.edit.tagsPlaceholder')"
                    @keydown.enter.prevent="addTag"
                    @keydown.comma.prevent="addTag"
                  />
                  <div v-if="form.tags.length > 0" class="mt-2 flex flex-wrap gap-2">
                    <span
                      v-for="(tag, index) in form.tags"
                      :key="index"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-100 text-primary-800"
                    >
                      {{ tag }}
                      <button
                        type="button"
                        @click="removeTag(index)"
                        class="ml-1 inline-flex items-center justify-center w-4 h-4 rounded-full text-primary-400 hover:bg-primary-200 hover:text-primary-500 focus:outline-none"
                      >
                        <XMarkIcon class="w-3 h-3" />
                      </button>
                    </span>
                  </div>
                </div>
                <p class="mt-1 text-sm text-gray-500">{{ t('property.documents.edit.tagsHelp') }}</p>
              </div>

              <!-- Access Level -->
              <div>
                <label for="document-access" class="block text-sm font-medium text-gray-700">
                  {{ t('property.documents.edit.accessLevel') }}
                </label>
                <select
                  id="document-access"
                  v-model="form.accessLevel"
                  class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                >
                  <option value="private">{{ t('property.documents.access.private') }}</option>
                  <option value="team">{{ t('property.documents.access.team') }}</option>
                  <option value="public">{{ t('property.documents.access.public') }}</option>
                </select>
                <p class="mt-1 text-sm text-gray-500">{{ t('property.documents.edit.accessHelp') }}</p>
              </div>

              <!-- Expiry Date (for certain document types) -->
              <div v-if="form.type === 'legal' || form.type === 'technical'">
                <label for="document-expiry" class="block text-sm font-medium text-gray-700">
                  {{ t('property.documents.edit.expiryDate') }}
                </label>
                <input
                  id="document-expiry"
                  v-model="form.expiryDate"
                  type="date"
                  class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                />
                <p class="mt-1 text-sm text-gray-500">{{ t('property.documents.edit.expiryHelp') }}</p>
              </div>

              <!-- Actions -->
              <div class="mt-6 flex justify-end space-x-3">
                <button
                  type="button"
                  @click="$emit('cancel')"
                  class="inline-flex justify-center rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 shadow-sm hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
                >
                  {{ t('common.cancel') }}
                </button>
                <button
                  type="submit"
                  :disabled="isSubmitting"
                  class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
                >
                  {{ isSubmitting ? t('common.saving') : t('common.save') }}
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { XMarkIcon } from '@heroicons/vue/20/solid'
import type { PropertyDocument, DocumentType } from '@/types/property'

interface Props {
  document: PropertyDocument
}

interface Emits {
  (e: 'save', document: PropertyDocument): void
  (e: 'cancel'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

// Form data
const form = reactive({
  name: '',
  type: 'other' as DocumentType,
  description: '',
  tags: [] as string[],
  accessLevel: 'private' as 'private' | 'team' | 'public',
  expiryDate: ''
})

const newTag = ref('')
const isSubmitting = ref(false)
const errors = reactive({
  name: '',
  type: '',
  description: ''
})

// Methods
function addTag() {
  const tag = newTag.value.trim()
  if (tag && !form.tags.includes(tag)) {
    form.tags.push(tag)
    newTag.value = ''
  }
}

function removeTag(index: number) {
  form.tags.splice(index, 1)
}

function validateForm(): boolean {
  // Reset errors
  Object.keys(errors).forEach(key => {
    errors[key as keyof typeof errors] = ''
  })

  let isValid = true

  if (!form.name.trim()) {
    errors.name = t('property.documents.edit.errors.nameRequired')
    isValid = false
  }

  if (!form.type) {
    errors.type = t('property.documents.edit.errors.typeRequired')
    isValid = false
  }

  return isValid
}

async function handleSubmit() {
  if (!validateForm()) {
    return
  }

  isSubmitting.value = true

  try {
    const updatedDocument: PropertyDocument = {
      ...props.document,
      name: form.name,
      type: form.type,
      description: form.description,
      tags: form.tags,
      accessLevel: form.accessLevel,
      expiryDate: form.expiryDate || undefined,
      updatedAt: new Date().toISOString()
    }

    emit('save', updatedDocument)
  } catch (error) {
    console.error('Failed to save document:', error)
  } finally {
    isSubmitting.value = false
  }
}

// Initialize form with document data
onMounted(() => {
  form.name = props.document.name
  form.type = props.document.type
  form.description = props.document.description || ''
  form.tags = [...(props.document.tags || [])]
  form.accessLevel = props.document.accessLevel || 'private'
  form.expiryDate = props.document.expiryDate || ''
})
</script>