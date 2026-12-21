<template>
  <div class="h-full flex flex-col bg-white">
    <!-- Header -->
    <div class="px-6 py-4 border-b border-gray-200">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-lg font-medium text-gray-900">{{ t('communication.templates.title') }}</h2>
          <p class="text-sm text-gray-500">{{ t('communication.templates.noTemplatesDescription') }}</p>
        </div>
        <button
          @click="showCreateModal = true"
          class="inline-flex items-center px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
        >
          <svg class="-ml-1 mr-2 h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          {{ t('communication.templates.new') }}
        </button>
      </div>

      <!-- Filters -->
      <div class="mt-4 flex items-center space-x-4">
        <div class="flex-1">
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="t('communication.templates.search')"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
          />
        </div>
        <select
          v-model="selectedCategory"
          class="rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
        >
          <option value="">{{ t('communication.announcements.priority.all') }}</option>
          <option value="welcome">{{ t('communication.templates.category.welcome') }}</option>
          <option value="payment_reminder">{{ t('communication.templates.category.paymentReminder') }}</option>
          <option value="maintenance">{{ t('communication.templates.category.maintenance') }}</option>
          <option value="lease">{{ t('communication.templates.category.lease') }}</option>
          <option value="general">{{ t('communication.templates.category.general') }}</option>
          <option value="marketing">{{ t('communication.templates.category.marketing') }}</option>
          <option value="emergency">{{ t('communication.templates.category.emergency') }}</option>
        </select>
      </div>
    </div>

    <!-- Templates List -->
    <div class="flex-1 overflow-auto p-6">
      <div v-if="loading" class="flex items-center justify-center h-full">
        <svg class="animate-spin h-8 w-8 text-blue-600" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
      </div>

      <div v-else-if="filteredTemplates.length === 0" class="text-center py-12">
        <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
        </svg>
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('communication.templates.noTemplates') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ t('communication.templates.noTemplatesDescription') }}</p>
      </div>

      <div v-else class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="template in filteredTemplates"
          :key="template.id"
          class="bg-white border border-gray-200 rounded-lg shadow-sm hover:shadow-md transition-shadow cursor-pointer"
          @click="selectTemplate(template)"
        >
          <div class="p-4">
            <div class="flex items-start justify-between">
              <div class="flex-1">
                <h3 class="text-sm font-medium text-gray-900">{{ template.name }}</h3>
                <span :class="getCategoryBadgeClass(template.category)" class="mt-1 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium">
                  {{ formatCategory(template.category) }}
                </span>
              </div>
              <div class="flex items-center space-x-1">
                <span v-if="template.isActive" class="h-2 w-2 rounded-full bg-green-400" title="Active"></span>
                <span v-else class="h-2 w-2 rounded-full bg-gray-300" title="Inactive"></span>
              </div>
            </div>

            <p v-if="template.description" class="mt-2 text-sm text-gray-500 line-clamp-2">
              {{ template.description }}
            </p>

            <div class="mt-3 text-xs text-gray-400">
              <span v-if="template.variables?.length">{{ template.variables.length }} {{ t('communication.templates.fields.variables').toLowerCase() }}</span>
              <span v-if="template.variables?.length && template.usageCount"> · </span>
              <span v-if="template.usageCount">{{ t('communication.templates.usageCount', template.usageCount) }}</span>
            </div>
          </div>

          <div class="px-4 py-3 bg-gray-50 border-t border-gray-100 flex justify-between">
            <button
              @click.stop="previewTemplate(template)"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ t('communication.templates.actions.preview') }}
            </button>
            <div class="flex space-x-3">
              <button
                @click.stop="editTemplate(template)"
                class="text-sm text-gray-600 hover:text-gray-800"
              >
                {{ t('communication.common.edit') }}
              </button>
              <button
                @click.stop="duplicateTemplate(template)"
                class="text-sm text-gray-600 hover:text-gray-800"
              >
                {{ t('communication.templates.actions.duplicate') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showCreateModal || showEditModal" class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:p-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="closeModals"></div>

          <div class="relative bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:max-w-2xl sm:w-full">
            <form @submit.prevent="saveTemplate">
              <div class="bg-white px-6 pt-5 pb-4">
                <h3 class="text-lg font-medium text-gray-900 mb-4">
                  {{ showEditModal ? t('communication.templates.edit') : t('communication.templates.create') }}
                </h3>

                <div class="space-y-4">
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.templates.fields.name') }}</label>
                      <input
                        v-model="templateForm.name"
                        type="text"
                        required
                        :placeholder="t('communication.templates.fields.namePlaceholder')"
                        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.templates.fields.category') }}</label>
                      <select
                        v-model="templateForm.category"
                        required
                        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                      >
                        <option value="welcome">{{ t('communication.templates.category.welcome') }}</option>
                        <option value="payment_reminder">{{ t('communication.templates.category.paymentReminder') }}</option>
                        <option value="maintenance">{{ t('communication.templates.category.maintenance') }}</option>
                        <option value="lease">{{ t('communication.templates.category.lease') }}</option>
                        <option value="general">{{ t('communication.templates.category.general') }}</option>
                        <option value="marketing">{{ t('communication.templates.category.marketing') }}</option>
                        <option value="emergency">{{ t('communication.templates.category.emergency') }}</option>
                      </select>
                    </div>
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.templates.fields.subject') }}</label>
                    <input
                      v-model="templateForm.subject"
                      type="text"
                      :placeholder="t('communication.templates.fields.subjectPlaceholder')"
                      class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.templates.fields.description') }}</label>
                    <input
                      v-model="templateForm.description"
                      type="text"
                      :placeholder="t('communication.templates.fields.descriptionPlaceholder')"
                      class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ t('communication.templates.fields.content') }}
                      <span class="text-gray-400 font-normal ml-2">{{ t('communication.templates.variables.placeholder') }}</span>
                    </label>
                    <textarea
                      v-model="templateForm.content"
                      rows="8"
                      required
                      :placeholder="t('communication.templates.fields.contentPlaceholder')"
                      class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm font-mono"
                    ></textarea>
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.templates.fields.tags') }}</label>
                    <input
                      v-model="templateForm.tagsInput"
                      type="text"
                      :placeholder="t('communication.templates.tagsPlaceholder')"
                      class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                  </div>

                  <div class="flex items-center">
                    <input
                      v-model="templateForm.isActive"
                      type="checkbox"
                      class="h-4 w-4 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
                    />
                    <label class="ml-2 block text-sm text-gray-700">{{ t('communication.templates.status.active') }}</label>
                  </div>
                </div>
              </div>

              <div class="bg-gray-50 px-6 py-3 flex justify-end space-x-3">
                <button
                  type="button"
                  @click="closeModals"
                  class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
                >
                  {{ t('communication.common.cancel') }}
                </button>
                <button
                  type="submit"
                  :disabled="saving"
                  class="px-4 py-2 text-sm font-medium text-white bg-blue-600 border border-transparent rounded-md hover:bg-blue-700 disabled:opacity-50"
                >
                  {{ saving ? t('communication.common.saving') : (showEditModal ? t('communication.common.save') : t('communication.common.create')) }}
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Preview Modal -->
    <Teleport to="body">
      <div v-if="showPreviewModal && selectedTemplate" class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:p-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="showPreviewModal = false"></div>

          <div class="relative bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:max-w-2xl sm:w-full">
            <div class="bg-white px-6 pt-5 pb-4">
              <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('communication.templates.preview.title') }}: {{ selectedTemplate.name }}</h3>

              <!-- Variable Inputs -->
              <div v-if="selectedTemplate.variables?.length" class="mb-4 p-4 bg-gray-50 rounded-lg">
                <h4 class="text-sm font-medium text-gray-700 mb-2">{{ t('communication.templates.preview.enterVariables') }}</h4>
                <div class="grid grid-cols-2 gap-3">
                  <div v-for="variable in selectedTemplate.variables" :key="variable.name">
                    <label class="block text-xs text-gray-500">{{ variable.name }}</label>
                    <input
                      v-model="previewVariables[variable.name]"
                      type="text"
                      :placeholder="variable.default || variable.description"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                  </div>
                </div>
              </div>

              <!-- Rendered Preview -->
              <div class="bg-white border border-gray-200 rounded-lg p-4">
                <div v-if="selectedTemplate.subject" class="mb-2 pb-2 border-b border-gray-200">
                  <span class="text-xs text-gray-500">{{ t('communication.templates.fields.subject') }}:</span>
                  <p class="font-medium text-gray-900">{{ renderContent(selectedTemplate.subject) }}</p>
                </div>
                <pre class="whitespace-pre-wrap text-sm text-gray-700 font-sans">{{ renderContent(selectedTemplate.content) }}</pre>
              </div>
            </div>

            <div class="bg-gray-50 px-6 py-3 flex justify-between">
              <button
                @click="useTemplate"
                class="px-4 py-2 text-sm font-medium text-white bg-blue-600 border border-transparent rounded-md hover:bg-blue-700"
              >
                {{ t('communication.templates.useTemplate') }}
              </button>
              <button
                @click="showPreviewModal = false"
                class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
              >
                {{ t('communication.common.close') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { messagingApi, type MessageTemplate, type TemplateCategory } from '@/services/messagingApi'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()

const emit = defineEmits<{
  useTemplate: [template: MessageTemplate, renderedContent: string]
}>()

// State
const templates = ref<MessageTemplate[]>([])
const loading = ref(false)
const saving = ref(false)
const searchQuery = ref('')
const selectedCategory = ref('')
const selectedTemplate = ref<MessageTemplate | null>(null)

// Modals
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showPreviewModal = ref(false)

// Form
const templateForm = ref({
  name: '',
  category: 'general' as TemplateCategory,
  subject: '',
  description: '',
  content: '',
  tagsInput: '',
  isActive: true
})

// Preview variables
const previewVariables = ref<Record<string, string>>({})

// Computed
const filteredTemplates = computed(() => {
  let result = templates.value

  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(t =>
      matchesSearch(t.name, query) ||
      matchesSearch(t.description, query) ||
      matchesSearch(t.content, query)
    )
  }

  if (selectedCategory.value) {
    result = result.filter(t => t.category === selectedCategory.value)
  }

  return result
})

// Methods
const loadTemplates = async () => {
  loading.value = true
  try {
    const response = await messagingApi.listTemplates({ limit: 100 })
    templates.value = response.items
  } catch (error) {
    console.error('Failed to load templates:', error)
  } finally {
    loading.value = false
  }
}

const selectTemplate = (template: MessageTemplate) => {
  selectedTemplate.value = template
  // Initialize preview variables with defaults
  previewVariables.value = {}
  template.variables?.forEach(v => {
    previewVariables.value[v.name] = v.default || ''
  })
  showPreviewModal.value = true
}

const previewTemplate = (template: MessageTemplate) => {
  selectTemplate(template)
}

const editTemplate = (template: MessageTemplate) => {
  selectedTemplate.value = template
  templateForm.value = {
    name: template.name,
    category: template.category,
    subject: template.subject || '',
    description: template.description || '',
    content: template.content,
    tagsInput: template.tags?.join(', ') || '',
    isActive: template.isActive
  }
  showEditModal.value = true
}

const duplicateTemplate = async (template: MessageTemplate) => {
  try {
    const newName = `${template.name} (Copy)`
    await messagingApi.duplicateTemplate(template.id, newName)
    await loadTemplates()
    toast.success(t('communication.templates.success.duplicated'))
  } catch (error: any) {
    console.error('Failed to duplicate template:', error)
    toast.error(error.message || t('communication.templates.errors.createFailed'), 'Error')
  }
}

const saveTemplate = async () => {
  saving.value = true
  try {
    const data = {
      name: templateForm.value.name,
      category: templateForm.value.category,
      subject: templateForm.value.subject || undefined,
      description: templateForm.value.description || undefined,
      content: templateForm.value.content,
      tags: templateForm.value.tagsInput.split(',').map(t => t.trim()).filter(t => t),
      contentType: 'text' as const
    }

    if (showEditModal.value && selectedTemplate.value) {
      await messagingApi.updateTemplate(selectedTemplate.value.id, data)
      // Handle active state separately
      if (data.isActive !== selectedTemplate.value.isActive) {
        if (templateForm.value.isActive) {
          await messagingApi.activateTemplate(selectedTemplate.value.id)
        } else {
          await messagingApi.deactivateTemplate(selectedTemplate.value.id)
        }
      }
      toast.success(t('communication.templates.success.updated'))
    } else {
      await messagingApi.createTemplate(data)
      toast.success(t('communication.templates.success.created'))
    }

    await loadTemplates()
    closeModals()
  } catch (error: any) {
    console.error('Failed to save template:', error)
    toast.error(error.message || t('communication.templates.errors.createFailed'), 'Error')
  } finally {
    saving.value = false
  }
}

const closeModals = () => {
  showCreateModal.value = false
  showEditModal.value = false
  selectedTemplate.value = null
  templateForm.value = {
    name: '',
    category: 'general',
    subject: '',
    description: '',
    content: '',
    tagsInput: '',
    isActive: true
  }
}

const renderContent = (content: string): string => {
  let rendered = content
  for (const [key, value] of Object.entries(previewVariables.value)) {
    const regex = new RegExp(`\\{\\{\\s*${key}\\s*\\}\\}`, 'g')
    rendered = rendered.replace(regex, value || `{{${key}}}`)
  }
  return rendered
}

const useTemplate = () => {
  if (selectedTemplate.value) {
    const renderedContent = renderContent(selectedTemplate.value.content)
    emit('useTemplate', selectedTemplate.value, renderedContent)
    showPreviewModal.value = false
  }
}

const formatCategory = (category: string): string => {
  const categoryKey = category === 'payment_reminder' ? 'paymentReminder' : category
  return t(`communication.templates.category.${categoryKey}`)
}

const getCategoryBadgeClass = (category: string): string => {
  const classes: Record<string, string> = {
    welcome: 'bg-green-100 text-green-800',
    payment_reminder: 'bg-yellow-100 text-yellow-800',
    maintenance: 'bg-orange-100 text-orange-800',
    lease: 'bg-blue-100 text-blue-800',
    general: 'bg-gray-100 text-gray-800',
    marketing: 'bg-purple-100 text-purple-800',
    emergency: 'bg-red-100 text-red-800'
  }
  return classes[category] || 'bg-gray-100 text-gray-800'
}

// Load templates on mount
onMounted(() => {
  loadTemplates()
})
</script>

<style scoped>
.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
