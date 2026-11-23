<template>
  <div :class="embedded ? 'workflow-settings-view' : 'workflow-settings-view min-h-screen bg-gray-50'">
    <!-- Page Header (hidden when embedded inside the Configuration shell) -->
    <div v-if="!embedded" class="bg-gradient-to-r from-white to-primary-50/40 border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div class="flex items-center gap-4 mb-2">
          <button
            class="text-gray-500 hover:text-gray-700"
            data-testid="back-to-configuration"
            @click="router.push({ name: 'agency-configuration' })"
          >
            <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
            </svg>
          </button>
          <h1 class="text-3xl font-bold text-gray-900 flex items-center gap-3">
            <svg class="w-8 h-8 text-primary-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-3 7h3m-3 4h3m-6-4h.01M9 16h.01" />
            </svg>
            {{ t('configuration.workflows.settingsTitle') }}
          </h1>
        </div>
        <p class="text-sm text-gray-600 ml-9">
          {{ t('configuration.workflows.settingsSubtitle') }}
        </p>
      </div>
    </div>

    <!-- Main Content -->
    <div :class="embedded ? '' : 'max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8'">
      <!-- Loading State -->
      <div v-if="isLoading" class="text-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto mb-4"></div>
        <p class="text-gray-500">{{ t('configuration.workflows.loading') }}</p>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-lg p-6 text-center">
        <p class="text-red-600">{{ error }}</p>
        <button
          class="mt-4 px-4 py-2 bg-red-100 text-red-700 rounded hover:bg-red-200"
          @click="loadWorkflows"
        >
          {{ t('configuration.workflows.retry') }}
        </button>
      </div>

      <!-- Workflow Cards -->
      <div v-else class="space-y-6">
        <div
          v-for="workflow in workflows"
          :key="workflow.definition.workflow_type"
          class="bg-white shadow rounded-lg overflow-hidden"
          :data-testid="`workflow-card-${workflow.definition.workflow_type}`"
        >
          <!-- Workflow Header -->
          <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
            <div class="flex items-center gap-3">
              <h3 class="text-lg font-semibold text-gray-900">{{ workflow.definition.name }}</h3>
              <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-600">
                {{ workflow.definition.module }}
              </span>
            </div>
            <div class="flex items-center gap-3">
              <span class="text-sm text-gray-500">
                {{ workflow.effective?.active_stages?.length || 0 }}/{{ workflow.definition.stages.length }} {{ t('configuration.workflows.stagesActive') }}
              </span>
              <button
                class="px-4 py-2 bg-primary-600 text-white text-sm font-medium rounded-md hover:bg-primary-700 disabled:opacity-50"
                :disabled="workflow.saving"
                :data-testid="`save-workflow-${workflow.definition.workflow_type}`"
                @click="saveWorkflow(workflow)"
              >
                {{ workflow.saving ? t('configuration.workflows.saving') : t('configuration.workflows.save') }}
              </button>
            </div>
          </div>

          <!-- Stage Toggles -->
          <div class="px-6 py-4">
            <div class="space-y-3">
              <div
                v-for="stage in workflow.definition.stages"
                :key="stage.id"
              >
                <!-- Stage toggle row -->
                <div
                  class="flex items-center justify-between py-2 px-3 rounded-lg"
                  :class="stage.required ? 'bg-gray-50' : 'hover:bg-gray-50'"
                  :data-testid="`stage-${workflow.definition.workflow_type}-${stage.id}`"
                >
                  <div class="flex items-center gap-3">
                    <span class="text-sm font-medium text-gray-900">{{ t(stage.label, stage.label) }}</span>
                    <span
                      v-if="stage.required"
                      class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-700"
                      data-testid="required-badge"
                    >
                      {{ t('configuration.workflows.required') }}
                    </span>
                  </div>
                  <label class="relative inline-flex items-center cursor-pointer" :class="{ 'opacity-50 cursor-not-allowed': stage.required }">
                    <input
                      type="checkbox"
                      class="sr-only peer"
                      :checked="isStageEnabled(workflow, stage.id)"
                      :disabled="stage.required"
                      :data-testid="`toggle-${workflow.definition.workflow_type}-${stage.id}`"
                      @change="toggleStage(workflow, stage.id)"
                    >
                    <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
                  </label>
                </div>

                <!-- Document output rows (inline expansion) -->
                <div
                  v-if="getStageOutputs(workflow, stage.id)?.length"
                  class="ml-8 mb-2 space-y-1.5"
                >
                  <div
                    v-for="output in getStageOutputs(workflow, stage.id)"
                    :key="output.document_type"
                    class="flex items-center gap-4 px-3 py-2 rounded-md bg-gray-50 border border-gray-100"
                    :class="{ 'opacity-40 pointer-events-none': !isStageEnabled(workflow, stage.id) }"
                  >
                    <!-- Enabled toggle (smaller than stage toggle) -->
                    <label class="relative inline-flex items-center cursor-pointer flex-shrink-0">
                      <input
                        type="checkbox"
                        class="sr-only peer"
                        :checked="output.enabled"
                        @change="toggleOutput(workflow, stage.id, output.document_type, 'enabled')"
                      >
                      <div class="w-9 h-5 bg-gray-200 peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-blue-600"></div>
                    </label>

                    <!-- Document type label -->
                    <span class="text-sm text-gray-700 flex-1 min-w-0 truncate">
                      {{ t(`documents.workflowOutputs.documentTypes.${output.document_type}`, output.document_type) }}
                    </span>

                    <!-- Auto-send toggle -->
                    <div class="flex items-center gap-1.5 flex-shrink-0">
                      <span class="text-xs text-gray-500">{{ t('documents.workflowOutputs.autoSend') }}</span>
                      <label class="relative inline-flex items-center cursor-pointer">
                        <input
                          type="checkbox"
                          class="sr-only peer"
                          :checked="output.auto_send ?? false"
                          :disabled="!output.enabled"
                          @change="toggleOutput(workflow, stage.id, output.document_type, 'auto_send')"
                        >
                        <div class="w-9 h-5 bg-gray-200 peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-blue-600 disabled:opacity-50"></div>
                      </label>
                    </div>

                    <!-- Template picker -->
                    <select
                      class="text-xs border border-gray-200 rounded py-1 pl-2 pr-6 bg-white text-gray-700 focus:ring-blue-500 focus:border-blue-500 flex-shrink-0"
                      :value="output.template_id ?? ''"
                      @change="updateOutputTemplate(workflow, stage.id, output.document_type, ($event.target as HTMLSelectElement).value)"
                    >
                      <option value="">{{ t('documents.workflowOutputs.autoSelect', 'Auto') }}</option>
                      <option
                        v-for="tmpl in getTemplatesForType(output.document_type)"
                        :key="tmpl.id"
                        :value="tmpl.id"
                      >
                        {{ tmpl.name }}
                      </option>
                    </select>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Success Toast -->
          <div
            v-if="workflow.saved"
            class="px-6 py-3 bg-green-50 border-t border-green-100 text-sm text-green-700"
            data-testid="save-success"
          >
            {{ t('configuration.workflows.saveSuccess') }}
          </div>
        </div>

        <!-- Manage templates link -->
        <div class="mt-4 text-center">
          <router-link
            to="/documents/templates"
            class="text-sm text-blue-600 hover:text-blue-700 underline"
          >
            {{ t('documents.workflowOutputs.manageTemplates', 'Manage templates') }}
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useToast } from '@/composables/useToast'
import { useRouter } from 'vue-router'
import { workflowConfigApi } from '@/services/workflowConfigApi'
import type { WorkflowDefinitionSummary, EffectiveWorkflowResponse, DocumentOutput } from '@/services/workflowConfigApi'
import { documentTemplatesApi } from '@/services/documentTemplatesApi'
import { requestChangeReason } from '@/composables/useChangeReason'

// When embedded inside the Configuration shell's Workflows tab, the page
// header/padding are dropped so it sits flush in the tab (standalone route use
// keeps the full chrome).
defineProps<{ embedded?: boolean }>()

const { t } = useI18n()
const router = useRouter()
const toast = useToast()

interface WorkflowState {
  definition: WorkflowDefinitionSummary
  effective: EffectiveWorkflowResponse | null
  overrides: Record<string, boolean>
  documentOutputOverrides: Record<string, DocumentOutput[]>
  saving: boolean
  saved: boolean
}

interface TemplateSummary {
  id: string
  name: string
  document_type: string
}

const workflows = ref<WorkflowState[]>([])
const isLoading = ref(true)
const error = ref<string | null>(null)
const allTemplates = ref<TemplateSummary[]>([])

// Related document types for template dropdown
const RELATED_TYPES: Record<string, string[]> = {
  proposal_invoice: ['proposal_invoice', 'invoice'],
  invoice: ['invoice', 'proposal_invoice'],
}

function getTemplatesForType(documentType: string): TemplateSummary[] {
  const types = RELATED_TYPES[documentType] || [documentType]
  return allTemplates.value.filter(t => types.includes(t.document_type))
}

onMounted(async () => {
  loadWorkflows()
  try {
    const response = await documentTemplatesApi.listTemplates({ limit: 200 })
    allTemplates.value = (response.templates || [])
      .filter((t: any) => t.is_active)
      .map((t: any) => ({ id: t.id, name: t.name, document_type: t.document_type }))
  } catch {
    // Non-critical
  }
})

async function loadWorkflows() {
  isLoading.value = true
  error.value = null

  try {
    const defs = await workflowConfigApi.listWorkflows()

    const states: WorkflowState[] = []
    for (const def of defs) {
      let effective: EffectiveWorkflowResponse | null = null
      try {
        effective = await workflowConfigApi.getEffectiveWorkflow(def.workflow_type)
      } catch {
        // Graceful degradation
      }

      // Build initial overrides from effective vs all stages
      const overrides: Record<string, boolean> = {}
      if (effective) {
        const activeIds = new Set(effective.active_stages.map(s => s.id))
        for (const stage of def.stages) {
          overrides[stage.id] = activeIds.has(stage.id)
        }
      } else {
        for (const stage of def.stages) {
          overrides[stage.id] = true
        }
      }

      // Build document output overrides from effective workflow stage data
      const documentOutputOverrides: Record<string, DocumentOutput[]> = {}
      if (effective) {
        for (const stage of effective.active_stages) {
          if (stage.document_outputs?.length) {
            documentOutputOverrides[stage.id] = [...stage.document_outputs]
          }
        }
        // Also include outputs from all_stages not yet captured (disabled stages)
        for (const stage of effective.all_stages) {
          if (stage.document_outputs?.length && !documentOutputOverrides[stage.id]) {
            documentOutputOverrides[stage.id] = [...stage.document_outputs]
          }
        }
      }

      states.push({
        definition: def,
        effective,
        overrides,
        documentOutputOverrides,
        saving: false,
        saved: false,
      })
    }

    workflows.value = states
  } catch (err) {
    error.value = 'Failed to load workflow configurations'
    console.error('Failed to load workflows:', err)
  } finally {
    isLoading.value = false
  }
}

function isStageEnabled(workflow: WorkflowState, stageId: string): boolean {
  return workflow.overrides[stageId] !== false
}

function toggleStage(workflow: WorkflowState, stageId: string) {
  workflow.overrides[stageId] = !workflow.overrides[stageId]
  workflow.saved = false
}

function getStageOutputs(workflow: WorkflowState, stageId: string): DocumentOutput[] | undefined {
  return workflow.documentOutputOverrides[stageId]
}

function toggleOutput(
  workflow: WorkflowState,
  stageId: string,
  documentType: string,
  field: 'enabled' | 'auto_send'
) {
  const outputs = workflow.documentOutputOverrides[stageId]
  if (!outputs) return
  const output = outputs.find(o => o.document_type === documentType)
  if (!output) return
  if (field === 'enabled') {
    output.enabled = !output.enabled
    if (!output.enabled) output.auto_send = false
  } else {
    output.auto_send = !output.auto_send
  }
  workflow.saved = false
}

function updateOutputTemplate(
  workflow: WorkflowState,
  stageId: string,
  documentType: string,
  templateId: string
) {
  const outputs = workflow.documentOutputOverrides[stageId]
  if (!outputs) return
  const output = outputs.find(o => o.document_type === documentType)
  if (!output) return
  output.template_id = templateId || undefined
  workflow.saved = false
}

async function saveWorkflow(workflow: WorkflowState) {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.workflowSave', { name: workflow.definition.name }),
  })
  if (!reason) return
  workflow.saving = true
  workflow.saved = false

  try {
    // Only send overrides for optional stages
    const enabledStages: Record<string, boolean> = {}
    for (const stage of workflow.definition.stages) {
      if (!stage.required) {
        enabledStages[stage.id] = workflow.overrides[stage.id] !== false
      }
    }

    // Include document output overrides only for stages that have outputs
    const docOverrides: Record<string, DocumentOutput[]> = {}
    for (const [stageId, outputs] of Object.entries(workflow.documentOutputOverrides)) {
      if (outputs.length > 0) {
        docOverrides[stageId] = outputs
      }
    }

    await workflowConfigApi.saveOverrides(
      workflow.definition.workflow_type,
      enabledStages,
      Object.keys(docOverrides).length > 0 ? docOverrides : undefined,
      reason
    )

    // Refresh effective workflow
    try {
      workflow.effective = await workflowConfigApi.getEffectiveWorkflow(workflow.definition.workflow_type)
    } catch {
      // Non-critical
    }

    workflow.saved = true
    toast.success(t('configuration.workflows.saveSuccess', 'Workflow settings saved'))
    setTimeout(() => {
      workflow.saved = false
    }, 3000)
  } catch (err) {
    console.error('Failed to save workflow overrides:', err)
    toast.error(t('configuration.workflows.saveFailed', 'Failed to save workflow settings'))
    error.value = 'Failed to save workflow overrides'
  } finally {
    workflow.saving = false
  }
}
</script>
