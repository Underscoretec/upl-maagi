<template>
  <div class="bg-white rounded-lg shadow">
    <!-- Header -->
    <div class="px-6 py-4 border-b border-gray-200">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-lg font-semibold text-gray-900">{{ $t('communication.templates.title') }}</h2>
          <p class="mt-1 text-sm text-gray-500">{{ $t('communication.templates.noTemplatesDescription') }}</p>
        </div>
        <button
          @click="showCreateModal = true"
          class="inline-flex items-center rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
        >
          <PlusIcon class="h-4 w-4 mr-2" />
          {{ $t('communication.templates.create') }}
        </button>
      </div>

      <!-- Search and Filters -->
      <div class="mt-4 flex flex-col sm:flex-row sm:items-center sm:space-x-4 space-y-2 sm:space-y-0">
        <div class="flex-1 relative">
          <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="$t('communication.templates.search')"
            class="w-full pl-10 pr-4 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            @input="onSearch"
          />
        </div>
        <select
          v-model="categoryFilter"
          class="px-4 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
        >
          <option value="">{{ $t('communication.conversations.filters.all') }} {{ $t('communication.templates.fields.category').toLowerCase() }}</option>
          <option v-for="cat in categories" :key="cat" :value="cat">
            {{ $t(`communication.templates.category.${cat}`) }}
          </option>
        </select>
      </div>
    </div>

    <!-- Templates Grid -->
    <div class="p-6">
      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="filteredTemplates.length === 0" class="text-center py-12">
        <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('communication.templates.noTemplates') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('communication.templates.noTemplatesDescription') }}</p>
        <button
          @click="showCreateModal = true"
          class="mt-4 inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-medium text-white hover:bg-blue-500"
        >
          <PlusIcon class="h-4 w-4 mr-1" />
          {{ $t('communication.templates.create') }}
        </button>
      </div>

      <!-- Templates Grid -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        <div
          v-for="template in filteredTemplates"
          :key="template.id"
          class="border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow"
        >
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <div class="flex items-center space-x-2">
                <h3 class="text-sm font-medium text-gray-900 truncate">{{ template.name }}</h3>
                <span v-if="template.isSystem" class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-purple-100 text-purple-800">
                  {{ $t('communication.templates.status.system') }}
                </span>
              </div>
              <p class="mt-1 text-xs text-gray-500">{{ template.slug }}</p>
            </div>
            <span :class="template.isActive ? 'text-green-500' : 'text-gray-400'">
              <CheckCircleIcon class="h-5 w-5" />
            </span>
          </div>

          <div class="mt-3">
            <span :class="getCategoryBadgeClass(template.category)">
              {{ $t(`communication.templates.category.${formatCategoryKey(template.category)}`) }}
            </span>
          </div>

          <p v-if="template.description" class="mt-2 text-sm text-gray-600 line-clamp-2">
            {{ template.description }}
          </p>

          <div class="mt-3 flex items-center space-x-2 text-xs text-gray-500">
            <span>{{ template.variables.length }} {{ $t('communication.templates.fields.variables').toLowerCase() }}</span>
            <span class="text-gray-300">|</span>
            <span>{{ $t('communication.templates.usageCount', { count: template.usageCount }) }}</span>
          </div>

          <!-- Tags -->
          <div v-if="template.tags.length > 0" class="mt-2 flex flex-wrap gap-1">
            <span
              v-for="tag in template.tags.slice(0, 3)"
              :key="tag"
              class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-600"
            >
              {{ tag }}
            </span>
            <span v-if="template.tags.length > 3" class="text-xs text-gray-500">
              +{{ template.tags.length - 3 }}
            </span>
          </div>

          <!-- Actions -->
          <div class="mt-4 flex items-center justify-between pt-3 border-t border-gray-100">
            <div class="flex items-center space-x-1">
              <button
                @click="$emit('preview', template)"
                class="p-1.5 text-gray-400 hover:text-gray-500 hover:bg-gray-100 rounded"
                :title="$t('communication.templates.actions.preview')"
              >
                <EyeIcon class="h-4 w-4" />
              </button>
              <button
                @click="$emit('duplicate', template)"
                class="p-1.5 text-gray-400 hover:text-gray-500 hover:bg-gray-100 rounded"
                :title="$t('communication.templates.actions.duplicate')"
              >
                <DocumentDuplicateIcon class="h-4 w-4" />
              </button>
              <button
                @click="$emit('edit', template)"
                :disabled="template.isSystem"
                class="p-1.5 text-gray-400 hover:text-gray-500 hover:bg-gray-100 rounded disabled:opacity-50 disabled:cursor-not-allowed"
                :title="$t('communication.common.edit')"
              >
                <PencilIcon class="h-4 w-4" />
              </button>
              <button
                @click="$emit('delete', template.id)"
                :disabled="template.isSystem"
                class="p-1.5 text-red-400 hover:text-red-500 hover:bg-red-50 rounded disabled:opacity-50 disabled:cursor-not-allowed"
                :title="$t('communication.common.delete')"
              >
                <TrashIcon class="h-4 w-4" />
              </button>
            </div>

            <button
              v-if="template.isActive"
              @click="$emit('deactivate', template.id)"
              class="text-xs text-orange-600 hover:text-orange-700"
            >
              {{ $t('communication.templates.actions.deactivate') }}
            </button>
            <button
              v-else
              @click="$emit('activate', template.id)"
              class="text-xs text-green-600 hover:text-green-700"
            >
              {{ $t('communication.templates.actions.activate') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div
        v-if="showCreateModal || editingTemplate"
        class="fixed inset-0 z-50 overflow-y-auto"
      >
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" @click="closeModal"></div>

          <div class="relative transform overflow-hidden rounded-lg bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-3xl">
            <form @submit.prevent="handleSubmit">
              <div class="bg-white px-6 py-4 max-h-[80vh] overflow-y-auto">
                <h3 class="text-lg font-medium text-gray-900">
                  {{ editingTemplate ? $t('communication.templates.edit') : $t('communication.templates.create') }}
                </h3>

                <div class="mt-4 space-y-4">
                  <!-- Name -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('communication.templates.fields.name') }} *
                    </label>
                    <input
                      v-model="formData.name"
                      type="text"
                      required
                      :placeholder="$t('communication.templates.fields.namePlaceholder')"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                  </div>

                  <!-- Category -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('communication.templates.fields.category') }} *
                    </label>
                    <select
                      v-model="formData.category"
                      required
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    >
                      <option v-for="cat in categories" :key="cat" :value="cat">
                        {{ $t(`communication.templates.category.${formatCategoryKey(cat)}`) }}
                      </option>
                    </select>
                  </div>

                  <!-- Subject (optional) -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('communication.templates.fields.subject') }}
                    </label>
                    <input
                      v-model="formData.subject"
                      type="text"
                      :placeholder="$t('communication.templates.fields.subjectPlaceholder')"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                  </div>

                  <!-- Content -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('communication.templates.fields.content') }} *
                    </label>
                    <p class="mt-1 text-xs text-gray-500">
                      {{ $t('communication.templates.variables.placeholder') }}
                    </p>
                    <textarea
                      v-model="formData.content"
                      rows="6"
                      required
                      :placeholder="$t('communication.templates.fields.contentPlaceholder')"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm font-mono text-sm"
                    ></textarea>
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('communication.templates.fields.description') }}
                    </label>
                    <textarea
                      v-model="formData.description"
                      rows="2"
                      :placeholder="$t('communication.templates.fields.descriptionPlaceholder')"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    ></textarea>
                  </div>

                  <!-- Content Type -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('communication.templates.fields.contentType') }}
                    </label>
                    <select
                      v-model="formData.contentType"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    >
                      <option value="text">{{ $t('communication.templates.contentType.text') }}</option>
                      <option value="html">{{ $t('communication.templates.contentType.html') }}</option>
                      <option value="markdown">{{ $t('communication.templates.contentType.markdown') }}</option>
                    </select>
                  </div>

                  <!-- Variables -->
                  <div>
                    <div class="flex items-center justify-between">
                      <label class="block text-sm font-medium text-gray-700">
                        {{ $t('communication.templates.variables.title') }}
                      </label>
                      <button
                        type="button"
                        @click="addVariable"
                        class="text-sm text-blue-600 hover:text-blue-700"
                      >
                        {{ $t('communication.templates.variables.add') }}
                      </button>
                    </div>
                    <div class="mt-2 space-y-2">
                      <div
                        v-for="(variable, index) in formData.variables"
                        :key="index"
                        class="flex items-start space-x-2 p-3 bg-gray-50 rounded-lg"
                      >
                        <div class="flex-1 grid grid-cols-4 gap-2">
                          <input
                            v-model="variable.name"
                            type="text"
                            :placeholder="$t('communication.templates.variables.name')"
                            class="col-span-1 rounded-md border-gray-300 text-sm"
                          />
                          <input
                            v-model="variable.description"
                            type="text"
                            :placeholder="$t('communication.templates.variables.description')"
                            class="col-span-2 rounded-md border-gray-300 text-sm"
                          />
                          <input
                            v-model="variable.default"
                            type="text"
                            :placeholder="$t('communication.templates.variables.default')"
                            class="col-span-1 rounded-md border-gray-300 text-sm"
                          />
                        </div>
                        <label class="flex items-center">
                          <input
                            type="checkbox"
                            v-model="variable.required"
                            class="rounded border-gray-300 text-blue-600"
                          />
                          <span class="ml-1 text-xs text-gray-500">{{ $t('communication.common.required') }}</span>
                        </label>
                        <button
                          type="button"
                          @click="removeVariable(index)"
                          class="p-1 text-red-400 hover:text-red-500"
                        >
                          <XMarkIcon class="h-4 w-4" />
                        </button>
                      </div>
                    </div>
                  </div>

                  <!-- Tags -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('communication.templates.fields.tags') }}
                    </label>
                    <input
                      v-model="tagsInput"
                      type="text"
                      placeholder="tag1, tag2, tag3"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                    <p class="mt-1 text-xs text-gray-500">Separate tags with commas</p>
                  </div>
                </div>
              </div>

              <div class="bg-gray-50 px-6 py-4 flex justify-end space-x-3">
                <button
                  type="button"
                  @click="closeModal"
                  class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
                >
                  {{ $t('communication.common.cancel') }}
                </button>
                <button
                  type="submit"
                  :disabled="submitting"
                  class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-500 disabled:opacity-50"
                >
                  {{ submitting ? $t('communication.common.saving') : $t('communication.common.save') }}
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PlusIcon,
  MagnifyingGlassIcon,
  DocumentTextIcon,
  CheckCircleIcon,
  EyeIcon,
  DocumentDuplicateIcon,
  PencilIcon,
  TrashIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import type {
  MessageTemplate,
  TemplateCategory,
  TemplateContentType,
  TemplateVariable,
  CreateTemplateRequest
} from '@/services/messagingApi'

const { t } = useI18n()

// Props
const props = defineProps<{
  templates: MessageTemplate[]
  loading: boolean
}>()

// Emits
const emit = defineEmits<{
  (e: 'create', data: CreateTemplateRequest): void
  (e: 'update', id: string, data: Partial<CreateTemplateRequest>): void
  (e: 'delete', id: string): void
  (e: 'duplicate', template: MessageTemplate): void
  (e: 'preview', template: MessageTemplate): void
  (e: 'edit', template: MessageTemplate): void
  (e: 'activate', id: string): void
  (e: 'deactivate', id: string): void
  (e: 'search', query: string): void
}>()

// Constants
const categories: TemplateCategory[] = ['welcome', 'payment_reminder', 'maintenance', 'lease', 'general', 'marketing', 'emergency']

// State
const searchQuery = ref('')
const categoryFilter = ref('')
const showCreateModal = ref(false)
const editingTemplate = ref<MessageTemplate | null>(null)
const submitting = ref(false)
const tagsInput = ref('')

const formData = ref<{
  name: string
  category: TemplateCategory
  content: string
  subject: string
  description: string
  contentType: TemplateContentType
  variables: TemplateVariable[]
}>({
  name: '',
  category: 'general',
  content: '',
  subject: '',
  description: '',
  contentType: 'text',
  variables: []
})

// Computed
const filteredTemplates = computed(() => {
  let filtered = props.templates

  if (categoryFilter.value) {
    filtered = filtered.filter(t => t.category === categoryFilter.value)
  }

  if (searchQuery.value.trim()) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(t =>
      matchesSearch(t.name, query) ||
      matchesSearch(t.description, query) ||
      t.tags.some(tag => matchesSearch(tag, query))
    )
  }

  return filtered
})

// Methods
function onSearch() {
  emit('search', searchQuery.value)
}

function closeModal() {
  showCreateModal.value = false
  editingTemplate.value = null
  resetForm()
}

function resetForm() {
  formData.value = {
    name: '',
    category: 'general',
    content: '',
    subject: '',
    description: '',
    contentType: 'text',
    variables: []
  }
  tagsInput.value = ''
}

function addVariable() {
  formData.value.variables.push({
    name: '',
    description: '',
    default: '',
    required: false
  })
}

function removeVariable(index: number) {
  formData.value.variables.splice(index, 1)
}

async function handleSubmit() {
  submitting.value = true

  try {
    const tags = tagsInput.value
      .split(',')
      .map(t => t.trim())
      .filter(t => t.length > 0)

    const data: CreateTemplateRequest = {
      name: formData.value.name,
      category: formData.value.category,
      content: formData.value.content,
      subject: formData.value.subject || undefined,
      description: formData.value.description || undefined,
      contentType: formData.value.contentType,
      variables: formData.value.variables.filter(v => v.name.trim()),
      tags
    }

    if (editingTemplate.value) {
      emit('update', editingTemplate.value.id, data)
    } else {
      emit('create', data)
    }

    closeModal()
  } finally {
    submitting.value = false
  }
}

function getCategoryBadgeClass(category: TemplateCategory): string {
  const base = 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium'
  switch (category) {
    case 'welcome': return `${base} bg-green-100 text-green-800`
    case 'payment_reminder': return `${base} bg-yellow-100 text-yellow-800`
    case 'maintenance': return `${base} bg-orange-100 text-orange-800`
    case 'lease': return `${base} bg-blue-100 text-blue-800`
    case 'marketing': return `${base} bg-purple-100 text-purple-800`
    case 'emergency': return `${base} bg-red-100 text-red-800`
    default: return `${base} bg-gray-100 text-gray-800`
  }
}

function formatCategoryKey(category: TemplateCategory): string {
  switch (category) {
    case 'payment_reminder': return 'paymentReminder'
    default: return category
  }
}
</script>
