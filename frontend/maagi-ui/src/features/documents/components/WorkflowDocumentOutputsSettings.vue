<template>
  <div class="space-y-6">
    <!-- Section header -->
    <div>
      <h2 class="text-lg font-semibold text-gray-900">
        {{ t('documents.workflowOutputs.title') }}
      </h2>
      <p class="mt-1 text-sm text-gray-500">
        {{ t('documents.workflowOutputs.description') }}
        <router-link
          to="/documents/templates"
          class="text-blue-600 hover:text-blue-700 underline"
        >
          {{ t('documents.workflowOutputs.manageTemplates', 'Manage templates') }}
        </router-link>
      </p>
    </div>

    <!-- Workflow accordion list -->
    <div class="space-y-3">
      <div
        v-for="workflow in WORKFLOW_TYPES"
        :key="workflow"
        class="bg-white border border-gray-200 rounded-lg overflow-hidden"
      >
        <!-- Accordion header -->
        <button
          type="button"
          class="w-full flex items-center justify-between px-5 py-4 text-left hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-inset focus:ring-blue-500 transition-colors"
          :aria-expanded="openWorkflows.has(workflow)"
          :aria-controls="`workflow-panel-${workflow}`"
          @click="toggleWorkflow(workflow)"
        >
          <span class="text-sm font-medium text-gray-900">
            {{ t(`documents.workflowOutputs.workflows.${workflow}`) }}
          </span>
          <ChevronDownIcon
            class="h-5 w-5 text-gray-400 transition-transform duration-200"
            :class="{ 'rotate-180': openWorkflows.has(workflow) }"
            aria-hidden="true"
          />
        </button>

        <!-- Accordion panel -->
        <div
          v-show="openWorkflows.has(workflow)"
          :id="`workflow-panel-${workflow}`"
          role="region"
        >
          <!-- Loading state -->
          <div
            v-if="loadingState[workflow]"
            class="px-5 py-8 flex items-center justify-center border-t border-gray-100"
          >
            <ArrowPathIcon class="animate-spin h-5 w-5 text-gray-400" aria-hidden="true" />
            <span class="ml-2 text-sm text-gray-500">{{ t('documents.workflowOutputs.loading', 'Loading...') }}</span>
          </div>

          <!-- Error state -->
          <div
            v-else-if="errorState[workflow]"
            class="px-5 py-6 border-t border-gray-100"
          >
            <p class="text-sm text-red-600">{{ errorState[workflow] }}</p>
            <button
              type="button"
              class="mt-2 text-sm text-blue-600 hover:text-blue-700 underline"
              @click="loadWorkflow(workflow)"
            >
              {{ t('documents.workflowOutputs.retry', 'Retry') }}
            </button>
          </div>

          <!-- Stage list -->
          <div
            v-else-if="workflowData[workflow]?.length"
            class="divide-y divide-gray-100 border-t border-gray-100"
          >
            <div
              v-for="stage in workflowData[workflow]"
              :key="stage.stage_id"
              class="px-5 py-4"
            >
              <!-- Stage label -->
              <div class="flex items-center gap-2 mb-3">
                <h3 class="text-xs font-semibold uppercase tracking-wide text-gray-500">
                  {{ t('documents.workflowOutputs.stage') }}:
                  {{ resolveStageLabel(stage.stage_label) }}
                </h3>
                <span
                  v-if="stage.required"
                  class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-orange-100 text-orange-700"
                >
                  {{ t('documents.workflowOutputs.required', 'Required') }}
                </span>
              </div>

              <!-- No outputs placeholder -->
              <p
                v-if="!stage.document_outputs?.length"
                class="text-sm text-gray-400 italic"
              >
                {{ t('documents.workflowOutputs.noOutputs') }}
              </p>

              <!-- Document output rows -->
              <div v-else class="space-y-2">
                <div
                  v-for="output in stage.document_outputs"
                  :key="output.document_type"
                  class="flex items-center gap-4 rounded-md border border-gray-100 bg-gray-50 px-3 py-2.5"
                >
                  <!-- Enabled toggle + label -->
                  <label class="flex items-center gap-2 flex-1 min-w-0 cursor-pointer">
                    <input
                      type="checkbox"
                      class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                      :checked="output.enabled"
                      :aria-label="t(`documents.workflowOutputs.documentTypes.${output.document_type}`, output.document_type)"
                      @change="handleOutputToggle(workflow, stage.stage_id, output, 'enabled', ($event.target as HTMLInputElement).checked)"
                    />
                    <span class="text-sm text-gray-800 truncate">
                      {{ t(`documents.workflowOutputs.documentTypes.${output.document_type}`, output.document_type) }}
                    </span>
                  </label>

                  <!-- Auto-send toggle -->
                  <label class="flex items-center gap-1.5 flex-shrink-0 cursor-pointer">
                    <span class="text-xs text-gray-500 whitespace-nowrap">
                      {{ t('documents.workflowOutputs.autoSend') }}:
                    </span>
                    <input
                      type="checkbox"
                      class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                      :checked="output.auto_send ?? false"
                      :disabled="!output.enabled"
                      :aria-label="`${t('documents.workflowOutputs.autoSend')} ${t(`documents.workflowOutputs.documentTypes.${output.document_type}`, output.document_type)}`"
                      @change="handleOutputToggle(workflow, stage.stage_id, output, 'auto_send', ($event.target as HTMLInputElement).checked)"
                    />
                  </label>

                  <!-- Template picker (always selectable so users can preview the choice before enabling) -->
                  <div class="flex-shrink-0">
                    <select
                      class="block text-xs border border-gray-200 rounded py-1 pl-2 pr-6 bg-white text-gray-700 focus:ring-blue-500 focus:border-blue-500"
                      :value="output.template_id ?? ''"
                      :aria-label="`${t('documents.workflowOutputs.template')} ${t(`documents.workflowOutputs.documentTypes.${output.document_type}`, output.document_type)}`"
                      @change="handleOutputToggle(workflow, stage.stage_id, output, 'template_id', ($event.target as HTMLSelectElement).value)"
                    >
                      <option value="">{{ t('documents.workflowOutputs.autoSelect') }}</option>
                      <option
                        v-for="tmpl in getTemplatesForType(output.document_type)"
                        :key="tmpl.id"
                        :value="tmpl.id"
                      >
                        {{ tmpl.name }}
                      </option>
                    </select>
                  </div>

                  <!-- Save indicator -->
                  <div class="flex-shrink-0 w-4">
                    <ArrowPathIcon
                      v-if="savingState[`${workflow}:${stage.stage_id}`]"
                      class="animate-spin h-3.5 w-3.5 text-blue-400"
                      aria-hidden="true"
                    />
                    <CheckIcon
                      v-else-if="savedState[`${workflow}:${stage.stage_id}`]"
                      class="h-3.5 w-3.5 text-green-500"
                      aria-hidden="true"
                    />
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Empty workflow state -->
          <div
            v-else
            class="px-5 py-8 border-t border-gray-100 text-center"
          >
            <p class="text-sm text-gray-400">
              {{ t('documents.workflowOutputs.noOutputs') }}
            </p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronDownIcon, ArrowPathIcon, CheckIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import {
  workflowDocumentOutputsApi,
  type StageWithOutputs,
  type DocumentOutput,
} from '@/services/workflowDocumentOutputsApi'
import { documentTemplatesApi } from '@/services/documentTemplatesApi'

const { t } = useI18n()
const toast = useToast()

// Template catalog — loaded once, keyed by document_type
interface TemplateSummary { id: string; name: string; document_type: string }
const allTemplates = ref<TemplateSummary[]>([])

onMounted(async () => {
  try {
    const response = await documentTemplatesApi.listTemplates({ limit: 200 })
    allTemplates.value = (response.templates || [])
      .filter((t: any) => t.is_active)
      .map((t: any) => ({ id: t.id, name: t.name, document_type: t.document_type }))
  } catch {
    // Non-critical — dropdown falls back to auto-select only
  }
})

// Related document types — proposal_invoice and invoice templates are interchangeable
const RELATED_TYPES: Record<string, string[]> = {
  proposal_invoice: ['proposal_invoice', 'invoice'],
  invoice: ['invoice', 'proposal_invoice'],
}

function getTemplatesForType(documentType: string): TemplateSummary[] {
  const types = RELATED_TYPES[documentType] || [documentType]
  return allTemplates.value.filter(t => types.includes(t.document_type))
}

// The three supported workflow types
const WORKFLOW_TYPES = ['prospect_to_renter', 'lease_lifecycle', 'maintenance_request'] as const
type WorkflowType = typeof WORKFLOW_TYPES[number]

// Which accordions are open
const openWorkflows = ref<Set<WorkflowType>>(new Set())

// Per-workflow data / loading / error
const workflowData = reactive<Record<string, StageWithOutputs[]>>({})
const loadingState = reactive<Record<string, boolean>>({})
const errorState = reactive<Record<string, string | null>>({})

// Per-stage save feedback: key = `${workflow}:${stageId}`
const savingState = reactive<Record<string, boolean>>({})
const savedState = reactive<Record<string, boolean>>({})

// Debounce timers keyed by stage
const saveTimers: Record<string, ReturnType<typeof setTimeout>> = {}
// Saved-indicator timers
const clearTimers: Record<string, ReturnType<typeof setTimeout>> = {}

// Resolve a stage label — it may be an i18n key or a plain string
function resolveStageLabel(label: string): string {
  // Try to look up as a translation key first; fall back to the raw value
  const resolved = t(label, label)
  return resolved || label
}

function toggleWorkflow(workflow: WorkflowType) {
  if (openWorkflows.value.has(workflow)) {
    openWorkflows.value.delete(workflow)
  } else {
    openWorkflows.value.add(workflow)
    if (!workflowData[workflow]) {
      loadWorkflow(workflow)
    }
  }
}

async function loadWorkflow(workflow: WorkflowType) {
  loadingState[workflow] = true
  errorState[workflow] = null
  try {
    workflowData[workflow] = await workflowDocumentOutputsApi.getWorkflowOutputs(workflow)
  } catch (err) {
    errorState[workflow] = err instanceof Error ? err.message : 'Failed to load workflow outputs'
  } finally {
    loadingState[workflow] = false
  }
}

function handleOutputToggle(
  workflow: WorkflowType,
  stageId: string,
  output: DocumentOutput,
  field: keyof DocumentOutput,
  value: boolean | string
) {
  // Mutate the output in place so the UI updates immediately
  const stages = workflowData[workflow]
  if (!stages) return
  const stage = stages.find((s) => s.stage_id === stageId)
  if (!stage) return
  const target = stage.document_outputs.find((o) => o.document_type === output.document_type)
  if (!target) return

  ;(target as any)[field] = value

  // When disabling an output, also clear auto_send
  if (field === 'enabled' && value === false) {
    target.auto_send = false
  }

  scheduleSave(workflow, stageId, stage.document_outputs)
}

function scheduleSave(workflow: WorkflowType, stageId: string, outputs: DocumentOutput[]) {
  const key = `${workflow}:${stageId}`

  // Cancel any pending save for this stage
  if (saveTimers[key]) clearTimeout(saveTimers[key])
  // Cancel the "saved" indicator clear timer
  if (clearTimers[key]) clearTimeout(clearTimers[key])
  savedState[key] = false

  saveTimers[key] = setTimeout(() => {
    persistStage(workflow, stageId, outputs)
  }, 600)
}

async function persistStage(workflow: WorkflowType, stageId: string, outputs: DocumentOutput[]) {
  const key = `${workflow}:${stageId}`
  savingState[key] = true
  try {
    await workflowDocumentOutputsApi.updateStageOutputs(workflow, stageId, outputs)
    savedState[key] = true
    toast.success(t('documents.workflowOutputs.saved'))
    // Hide the checkmark after 2 s
    clearTimers[key] = setTimeout(() => {
      savedState[key] = false
    }, 2000)
  } catch (err) {
    toast.error(t('documents.workflowOutputs.saveFailed'))
  } finally {
    savingState[key] = false
  }
}
</script>
