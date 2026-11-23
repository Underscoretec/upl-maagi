<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Page Header -->
    <div class="bg-gradient-to-r from-white to-primary-50/40 border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div class="flex items-center justify-between">
          <div>
            <h1 class="text-3xl font-bold text-gray-900">
              {{ t('admin.workflowDefinitions.title') }}
            </h1>
            <p class="mt-1 text-sm text-gray-600">
              {{ t('admin.workflowDefinitions.subtitle') }}
            </p>
          </div>
          <button
            class="inline-flex items-center gap-2 px-4 py-2 bg-primary-600 text-white text-sm font-medium rounded-lg hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 transition-colors"
            @click="openCreateModal"
          >
            <PlusIcon class="w-4 h-4" />
            {{ t('admin.workflowDefinitions.createNew') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Feedback Banner -->
      <Transition
        enter-active-class="transition-opacity duration-200"
        enter-from-class="opacity-0"
        leave-active-class="transition-opacity duration-200"
        leave-to-class="opacity-0"
      >
        <div
          v-if="feedbackMessage"
          :class="[
            'mb-6 rounded-lg px-4 py-3 flex items-center gap-3 text-sm font-medium',
            feedbackType === 'success'
              ? 'bg-green-50 border border-green-200 text-green-800'
              : 'bg-red-50 border border-red-200 text-red-800'
          ]"
        >
          <CheckCircleIcon v-if="feedbackType === 'success'" class="w-5 h-5 flex-shrink-0" />
          <ExclamationCircleIcon v-else class="w-5 h-5 flex-shrink-0" />
          {{ feedbackMessage }}
        </div>
      </Transition>

      <!-- Loading State -->
      <div v-if="isLoading" class="text-center py-16">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto mb-4"></div>
        <p class="text-gray-500 text-sm">{{ t('common.loading') }}</p>
      </div>

      <!-- Error State -->
      <div
        v-else-if="fetchError"
        class="bg-red-50 border border-red-200 rounded-lg p-6 text-center"
      >
        <ExclamationCircleIcon class="w-8 h-8 text-red-400 mx-auto mb-2" />
        <p class="text-red-700 font-medium">{{ t('admin.workflowDefinitions.messages.fetchError') }}</p>
        <button
          class="mt-4 px-4 py-2 bg-red-100 text-red-700 rounded-lg hover:bg-red-200 text-sm font-medium transition-colors"
          @click="loadDefinitions"
        >
          {{ t('common.retry') }}
        </button>
      </div>

      <!-- Empty State -->
      <div
        v-else-if="!definitions.length"
        class="bg-white rounded-xl border border-gray-200 shadow-sm p-12 text-center"
      >
        <RectangleStackIcon class="w-12 h-12 text-gray-300 mx-auto mb-4" />
        <h3 class="text-lg font-semibold text-gray-700 mb-1">
          {{ t('admin.workflowDefinitions.empty.title') }}
        </h3>
        <p class="text-sm text-gray-500">
          {{ t('admin.workflowDefinitions.empty.description') }}
        </p>
      </div>

      <!-- Table -->
      <div v-else class="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wider">
                {{ t('admin.workflowDefinitions.table.workflowType') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wider">
                {{ t('admin.workflowDefinitions.table.module') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wider">
                {{ t('admin.workflowDefinitions.table.version') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wider">
                {{ t('admin.workflowDefinitions.table.stagesCount') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wider">
                {{ t('admin.workflowDefinitions.table.status') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-semibold text-gray-500 uppercase tracking-wider">
                {{ t('admin.workflowDefinitions.table.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-100">
            <tr
              v-for="def in definitions"
              :key="def.id"
              class="hover:bg-gray-50 transition-colors"
            >
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                {{ resolveWorkflowName(def) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
                {{ resolveModule(def.module) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
                v{{ def.version }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
                {{ def.stages.length }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  :class="[
                    'inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium',
                    def.is_active
                      ? 'bg-green-100 text-green-800'
                      : 'bg-gray-100 text-gray-600'
                  ]"
                >
                  <span
                    :class="[
                      'w-1.5 h-1.5 rounded-full',
                      def.is_active ? 'bg-green-500' : 'bg-gray-400'
                    ]"
                  ></span>
                  {{ def.is_active
                    ? t('admin.workflowDefinitions.status.active')
                    : t('admin.workflowDefinitions.status.inactive') }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm">
                <div class="flex items-center justify-end gap-2">
                  <button
                    class="inline-flex items-center p-1.5 text-gray-700 bg-gray-100 rounded-md hover:bg-gray-200 transition-colors"
                    @click="openEditModal(def)"
                    :title="t('admin.workflowDefinitions.actions.edit')"
                  >
                    <PencilSquareIcon class="w-4 h-4" />
                  </button>
                  <button
                    v-if="def.is_active"
                    class="inline-flex items-center p-1.5 text-red-700 bg-red-50 rounded-md hover:bg-red-100 transition-colors"
                    @click="confirmToggleActive(def)"
                    :title="t('admin.workflowDefinitions.actions.deactivate')"
                  >
                    <NoSymbolIcon class="w-4 h-4" />
                  </button>
                  <button
                    v-else
                    class="inline-flex items-center p-1.5 text-green-700 bg-green-50 rounded-md hover:bg-green-100 transition-colors"
                    @click="confirmToggleActive(def)"
                    :title="t('admin.workflowDefinitions.actions.activate')"
                  >
                    <CheckCircleIcon class="w-4 h-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Create / Edit Modal -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition-opacity duration-200"
        enter-from-class="opacity-0"
        leave-active-class="transition-opacity duration-200"
        leave-to-class="opacity-0"
      >
        <div
          v-if="showModal"
          class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-black/50 p-4 pt-12"
          @click.self="closeModal"
        >
          <div class="relative bg-white rounded-xl shadow-2xl w-full max-w-2xl">
            <!-- Modal Header -->
            <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200">
              <h2 class="text-lg font-semibold text-gray-900">
                {{ editingId ? t('admin.workflowDefinitions.actions.edit') : t('admin.workflowDefinitions.createNew') }}
              </h2>
              <button
                class="p-1 text-gray-400 hover:text-gray-600 rounded-md"
                @click="closeModal"
              >
                <XMarkIcon class="w-5 h-5" />
              </button>
            </div>

            <!-- Modal Body -->
            <div class="px-6 py-5 space-y-5 max-h-[70vh] overflow-y-auto">
              <!-- Workflow Type -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('admin.workflowDefinitions.form.workflowType') }}
                  <span class="text-red-500">*</span>
                </label>
                <input
                  v-model="form.workflow_type"
                  type="text"
                  :placeholder="t('admin.workflowDefinitions.form.placeholder.workflowType')"
                  :disabled="!!editingId"
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent disabled:bg-gray-50 disabled:text-gray-500"
                />
              </div>

              <!-- Name -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('admin.workflowDefinitions.form.name') }}
                  <span class="text-red-500">*</span>
                </label>
                <input
                  v-model="form.name"
                  type="text"
                  :placeholder="t('admin.workflowDefinitions.form.placeholder.name')"
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                />
              </div>

              <!-- Module -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('admin.workflowDefinitions.form.module') }}
                  <span class="text-red-500">*</span>
                </label>
                <input
                  v-model="form.module"
                  type="text"
                  :placeholder="t('admin.workflowDefinitions.form.placeholder.module')"
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                />
              </div>

              <!-- Stages -->
              <div>
                <div class="flex items-center justify-between mb-2">
                  <label class="block text-sm font-medium text-gray-700">
                    {{ t('admin.workflowDefinitions.form.stages') }}
                  </label>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 text-xs font-medium text-primary-600 hover:text-primary-800"
                    @click="addStage"
                  >
                    <PlusIcon class="w-3.5 h-3.5" />
                    {{ t('admin.workflowDefinitions.form.addStage') }}
                  </button>
                </div>
                <div class="space-y-2">
                  <div
                    v-for="(stage, idx) in form.stages"
                    :key="idx"
                    class="flex items-center gap-3 bg-gray-50 rounded-lg px-3 py-2"
                  >
                    <input
                      v-model="stage.id"
                      type="text"
                      :placeholder="t('admin.workflowDefinitions.form.stageId')"
                      class="w-36 shrink-0 px-2 py-1 border border-gray-300 rounded text-xs font-mono focus:outline-none focus:ring-1 focus:ring-primary-500"
                    />
                    <span class="flex-1 text-xs font-medium text-gray-900 truncate" :title="stage.label">
                      {{ resolveLabel(stage.label) }}
                    </span>
                    <label class="flex items-center gap-1.5 text-xs text-gray-600 cursor-pointer whitespace-nowrap">
                      <input
                        v-model="stage.required"
                        type="checkbox"
                        class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                      />
                      {{ t('admin.workflowDefinitions.form.stageRequired') }}
                    </label>
                    <button
                      type="button"
                      class="text-red-400 hover:text-red-600 transition-colors"
                      @click="removeStage(idx)"
                    >
                      <TrashIcon class="w-4 h-4" />
                    </button>
                  </div>
                  <p v-if="!form.stages.length" class="text-xs text-gray-400 italic px-1">
                    {{ t('admin.workflowDefinitions.form.noStages') }}
                  </p>
                </div>
              </div>

              <!-- Universal Transitions -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('admin.workflowDefinitions.form.universalTransitions') }}
                </label>
                <TagInput v-model="form.universal_transitions" />
              </div>

              <!-- Terminal States -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('admin.workflowDefinitions.form.terminalStates') }}
                </label>
                <TagInput v-model="form.terminal_states" />
              </div>

              <!-- Reopenable States -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('admin.workflowDefinitions.form.reopenableStates') }}
                </label>
                <TagInput v-model="form.reopenable_states" />
              </div>

              <!-- Suspendable States -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('admin.workflowDefinitions.form.suspendableStates') }}
                </label>
                <TagInput v-model="form.suspendable_states" />
              </div>

              <!-- Active toggle -->
              <div class="flex items-center gap-3">
                <button
                  type="button"
                  role="switch"
                  :aria-checked="form.is_active"
                  :class="[
                    'relative inline-flex h-5 w-9 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2',
                    form.is_active ? 'bg-primary-600' : 'bg-gray-200'
                  ]"
                  @click="form.is_active = !form.is_active"
                >
                  <span
                    :class="[
                      'pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition-transform',
                      form.is_active ? 'translate-x-4' : 'translate-x-0'
                    ]"
                  ></span>
                </button>
                <span class="text-sm font-medium text-gray-700">
                  {{ t('admin.workflowDefinitions.form.isActive') }}
                </span>
              </div>

              <!-- Form Error -->
              <p v-if="formError" class="text-sm text-red-600">{{ formError }}</p>
            </div>

            <!-- Modal Footer -->
            <div class="flex items-center justify-end gap-3 px-6 py-4 border-t border-gray-200 bg-gray-50 rounded-b-xl">
              <button
                class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors"
                @click="closeModal"
              >
                {{ t('admin.workflowDefinitions.actions.cancel') }}
              </button>
              <button
                :disabled="isSaving"
                class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-60 disabled:cursor-not-allowed transition-colors"
                @click="saveDefinition"
              >
                <span
                  v-if="isSaving"
                  class="w-4 h-4 border-2 border-white/40 border-t-white rounded-full animate-spin"
                ></span>
                {{ t('admin.workflowDefinitions.actions.save') }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- Confirm Deactivate/Activate Dialog -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition-opacity duration-150"
        enter-from-class="opacity-0"
        leave-active-class="transition-opacity duration-150"
        leave-to-class="opacity-0"
      >
        <div
          v-if="confirmTarget"
          class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
          @click.self="confirmTarget = null"
        >
          <div class="bg-white rounded-xl shadow-2xl w-full max-w-sm p-6">
            <div class="flex items-start gap-3 mb-4">
              <div
                :class="[
                  'flex-shrink-0 w-10 h-10 rounded-full flex items-center justify-center',
                  confirmTarget.is_active ? 'bg-red-100' : 'bg-green-100'
                ]"
              >
                <NoSymbolIcon v-if="confirmTarget.is_active" class="w-5 h-5 text-red-600" />
                <CheckCircleIcon v-else class="w-5 h-5 text-green-600" />
              </div>
              <div>
                <h3 class="text-base font-semibold text-gray-900">
                  {{ confirmTarget.is_active
                    ? t('admin.workflowDefinitions.actions.deactivate')
                    : t('admin.workflowDefinitions.actions.activate') }}
                </h3>
                <p class="mt-1 text-sm text-gray-600">
                  {{ t('admin.workflowDefinitions.messages.deleteConfirm') }}
                </p>
              </div>
            </div>
            <div class="flex justify-end gap-3">
              <button
                class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors"
                @click="confirmTarget = null"
              >
                {{ t('admin.workflowDefinitions.actions.cancel') }}
              </button>
              <button
                :disabled="isSaving"
                :class="[
                  'inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-white rounded-lg disabled:opacity-60 disabled:cursor-not-allowed transition-colors',
                  confirmTarget.is_active
                    ? 'bg-red-600 hover:bg-red-700'
                    : 'bg-green-600 hover:bg-green-700'
                ]"
                @click="executeToggleActive"
              >
                <span
                  v-if="isSaving"
                  class="w-4 h-4 border-2 border-white/40 border-t-white rounded-full animate-spin"
                ></span>
                {{ confirmTarget.is_active
                  ? t('admin.workflowDefinitions.actions.deactivate')
                  : t('admin.workflowDefinitions.actions.activate') }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PlusIcon,
  PencilSquareIcon,
  NoSymbolIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  XMarkIcon,
  TrashIcon,
  RectangleStackIcon
} from '@heroicons/vue/24/outline'
import {
  adminWorkflowApi,
  type WorkflowDefinition,
  type StageConfig,
  type CreateWorkflowDefinitionRequest
} from '@/services/adminWorkflowApi'

// ---------------------------------------------------------------------------
// Inline TagInput sub-component (simple comma-separated tag editor)
// ---------------------------------------------------------------------------
const TagInput = {
  name: 'TagInput',
  props: {
    modelValue: {
      type: Array as () => string[],
      default: () => []
    }
  },
  emits: ['update:modelValue'],
  template: `
    <div class="flex flex-wrap gap-1.5 p-2 border border-gray-300 rounded-lg min-h-[38px] focus-within:ring-2 focus-within:ring-primary-500 focus-within:border-transparent">
      <span
        v-for="(tag, i) in modelValue"
        :key="i"
        class="inline-flex items-center gap-1 px-2 py-0.5 bg-primary-100 text-primary-800 text-xs rounded-full font-mono"
      >
        {{ tag }}
        <button type="button" class="hover:text-primary-600" @click="remove(i)">
          <svg class="w-3 h-3" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" /></svg>
        </button>
      </span>
      <input
        ref="inputEl"
        v-model="inputVal"
        type="text"
        :placeholder="t('admin.workflowDefinitions.form.tagPlaceholder')"
        class="flex-1 min-w-[120px] text-xs outline-none bg-transparent placeholder-gray-400"
        @keydown.enter.prevent="add"
        @keydown.comma.prevent="add"
        @keydown.backspace="onBackspace"
      />
    </div>
  `,
  setup(props: { modelValue: string[] }, { emit }: { emit: (event: string, value: string[]) => void }) {
    const { t } = useI18n()
    const inputVal = ref('')
    const add = () => {
      const val = inputVal.value.trim().replace(/,$/, '')
      if (val && !props.modelValue.includes(val)) {
        emit('update:modelValue', [...props.modelValue, val])
      }
      inputVal.value = ''
    }
    const remove = (i: number) => {
      const next = [...props.modelValue]
      next.splice(i, 1)
      emit('update:modelValue', next)
    }
    const onBackspace = () => {
      if (!inputVal.value && props.modelValue.length) {
        remove(props.modelValue.length - 1)
      }
    }
    return { t, inputVal, add, remove, onBackspace }
  }
}

// ---------------------------------------------------------------------------
// Main component logic
// ---------------------------------------------------------------------------
const { t, te } = useI18n()

/**
 * Resolve a stage label that may be an i18n key path (e.g. "accounts.status.active")
 * Returns the translated text if the key exists, otherwise the raw value.
 */
function resolveLabel(label: string): string {
  if (!label) return label
  if (te(label)) return t(label)
  return label
}

/**
 * Resolve a workflow definition name using an i18n key based on workflow_type.
 * Falls back to the raw name field from the DB.
 */
function resolveWorkflowName(def: WorkflowDefinition): string {
  const key = `admin.workflowDefinitions.types.${def.workflow_type}`
  if (te(key)) return t(key)
  return def.name
}

/**
 * Resolve a module name using an i18n key.
 * Falls back to the raw module string.
 */
function resolveModule(module: string): string {
  const key = `admin.workflowDefinitions.modules.${module}`
  if (te(key)) return t(key)
  return module
}

const isLoading = ref(false)
const fetchError = ref(false)
const definitions = ref<WorkflowDefinition[]>([])

const showModal = ref(false)
const editingId = ref<string | null>(null)
const isSaving = ref(false)
const formError = ref('')

const feedbackMessage = ref('')
const feedbackType = ref<'success' | 'error'>('success')
let feedbackTimer: ReturnType<typeof setTimeout> | null = null

const confirmTarget = ref<WorkflowDefinition | null>(null)

function emptyForm(): CreateWorkflowDefinitionRequest {
  return {
    workflow_type: '',
    name: '',
    module: '',
    stages: [],
    universal_transitions: [],
    terminal_states: [],
    reopenable_states: [],
    suspendable_states: [],
    is_active: true
  }
}

const form = reactive<CreateWorkflowDefinitionRequest>(emptyForm())

function showFeedback(message: string, type: 'success' | 'error') {
  if (feedbackTimer) clearTimeout(feedbackTimer)
  feedbackMessage.value = message
  feedbackType.value = type
  feedbackTimer = setTimeout(() => {
    feedbackMessage.value = ''
  }, 4000)
}

async function loadDefinitions() {
  isLoading.value = true
  fetchError.value = false
  try {
    definitions.value = await adminWorkflowApi.listAll()
  } catch {
    fetchError.value = true
  } finally {
    isLoading.value = false
  }
}

function openCreateModal() {
  editingId.value = null
  Object.assign(form, emptyForm())
  formError.value = ''
  showModal.value = true
}

function openEditModal(def: WorkflowDefinition) {
  editingId.value = def.id
  form.workflow_type = def.workflow_type
  form.name = def.name
  form.module = def.module
  form.stages = def.stages.map((s: StageConfig) => ({ ...s }))
  form.universal_transitions = [...(def.universal_transitions ?? [])]
  form.terminal_states = [...(def.terminal_states ?? [])]
  form.reopenable_states = [...(def.reopenable_states ?? [])]
  form.suspendable_states = [...(def.suspendable_states ?? [])]
  form.is_active = def.is_active
  formError.value = ''
  showModal.value = true
}

function closeModal() {
  showModal.value = false
  editingId.value = null
}

function addStage() {
  form.stages.push({ id: '', label: '', required: false })
}

function removeStage(idx: number) {
  form.stages.splice(idx, 1)
}

function validateForm(): boolean {
  if (!form.workflow_type.trim()) {
    formError.value = t('admin.workflowDefinitions.validation.workflowTypeRequired')
    return false
  }
  if (!form.name.trim()) {
    formError.value = t('admin.workflowDefinitions.validation.nameRequired')
    return false
  }
  if (!form.module.trim()) {
    formError.value = t('admin.workflowDefinitions.validation.moduleRequired')
    return false
  }
  for (const stage of form.stages) {
    if (!stage.id.trim()) {
      formError.value = t('admin.workflowDefinitions.validation.stageIdRequired')
      return false
    }
  }
  formError.value = ''
  return true
}

async function saveDefinition() {
  if (!validateForm()) return

  isSaving.value = true
  try {
    const payload: CreateWorkflowDefinitionRequest = {
      workflow_type: form.workflow_type.trim(),
      name: form.name.trim(),
      module: form.module.trim(),
      stages: form.stages.map((s) => ({ id: s.id.trim(), label: s.label.trim(), required: s.required })),
      universal_transitions: form.universal_transitions,
      terminal_states: form.terminal_states,
      reopenable_states: form.reopenable_states,
      suspendable_states: form.suspendable_states,
      is_active: form.is_active
    }

    if (editingId.value) {
      await adminWorkflowApi.update(editingId.value, payload)
      showFeedback(t('admin.workflowDefinitions.messages.updateSuccess'), 'success')
    } else {
      await adminWorkflowApi.create(payload)
      showFeedback(t('admin.workflowDefinitions.messages.createSuccess'), 'success')
    }

    closeModal()
    await loadDefinitions()
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err)
    formError.value = message || t('admin.workflowDefinitions.messages.saveError')
  } finally {
    isSaving.value = false
  }
}

function confirmToggleActive(def: WorkflowDefinition) {
  confirmTarget.value = def
}

async function executeToggleActive() {
  if (!confirmTarget.value) return
  const def = confirmTarget.value
  isSaving.value = true
  try {
    await adminWorkflowApi.update(def.id, {
      workflow_type: def.workflow_type,
      name: def.name,
      module: def.module,
      stages: def.stages,
      universal_transitions: def.universal_transitions,
      terminal_states: def.terminal_states,
      reopenable_states: def.reopenable_states,
      suspendable_states: def.suspendable_states,
      is_active: !def.is_active
    })

    const msgKey = def.is_active
      ? 'admin.workflowDefinitions.messages.deactivateSuccess'
      : 'admin.workflowDefinitions.messages.activateSuccess'
    showFeedback(t(msgKey), 'success')
    confirmTarget.value = null
    await loadDefinitions()
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err)
    showFeedback(message || t('admin.workflowDefinitions.messages.saveError'), 'error')
    confirmTarget.value = null
  } finally {
    isSaving.value = false
  }
}

onMounted(loadDefinitions)
</script>
