<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import Button from '@/components/ui/Button.vue'
import {
  workflowConfigApi,
  type WorkflowDefinitionSummary,
  type EffectiveWorkflowResponse,
} from '@/services/workflowConfigApi'
import {
  workflowDocumentOutputsApi,
  type StageWithOutputs,
  type DocumentOutput,
} from '@/services/workflowDocumentOutputsApi'
import { documentApi } from '@/services/documentApi'
import { humanizeStageId, resolveWorkflowStageLabel } from '@/utils/workflowLabels'
import { FileText, GitBranch, Loader2, Lock, RefreshCw, AlertCircle } from 'lucide-vue-next'

const { t } = useTranslation()
const toast = useToast()
const authStore = useAuthStore()

interface WorkflowState {
  definition: WorkflowDefinitionSummary
  effective: EffectiveWorkflowResponse | null
  overrides: Record<string, boolean>
  /** Optional stages only — for dirty detection */
  baselineOptional: Record<string, boolean>
  /** Document outputs keyed by stage id. Empty array if stage has none. */
  outputsByStage: Record<string, DocumentOutput[]>
  /** JSON snapshot of outputs at last save — for dirty detection. */
  outputsBaseline: Record<string, string>
  /** Stage ids with pending output edits — saved on Save click. */
  dirtyOutputStages: Set<string>
  saving: boolean
}

interface TemplateSummary {
  id: string
  name: string
  document_type: string
}

const allTemplates = ref<TemplateSummary[]>([])

/** Document types that share template pools (proposal_invoice + invoice). */
const RELATED_TYPES: Record<string, string[]> = {
  proposal_invoice: ['proposal_invoice', 'invoice'],
  invoice: ['invoice', 'proposal_invoice'],
}

function templatesForType(documentType: string): TemplateSummary[] {
  const types = RELATED_TYPES[documentType] || [documentType]
  return allTemplates.value.filter((tpl) => types.includes(tpl.document_type))
}

const workflows = ref<WorkflowState[]>([])
const isLoading = ref(true)
const loadError = ref<string | null>(null)
const accessDenied = ref(false)

const breadcrumbItems = computed(() => [
  { label: t('common.settings.title', 'Settings'), to: { name: 'settings' } },
  { label: t('common.settings.workflows.title', 'Workflows') },
])

function snapshotOptional(
  def: WorkflowDefinitionSummary,
  overrides: Record<string, boolean>,
): Record<string, boolean> {
  const snap: Record<string, boolean> = {}
  for (const stage of def.stages) {
    if (!stage.required) {
      snap[stage.id] = overrides[stage.id] !== false
    }
  }
  return snap
}

function isWorkflowDirty(w: WorkflowState): boolean {
  for (const id of Object.keys(w.baselineOptional)) {
    const on = w.overrides[id] !== false
    if (on !== w.baselineOptional[id]) return true
  }
  if (w.dirtyOutputStages.size > 0) return true
  return false
}

function outputsForStage(w: WorkflowState, stageId: string): DocumentOutput[] {
  return w.outputsByStage[stageId] || []
}

function markOutputsDirty(w: WorkflowState, stageId: string) {
  const current = JSON.stringify(w.outputsByStage[stageId] || [])
  if (current === w.outputsBaseline[stageId]) {
    w.dirtyOutputStages.delete(stageId)
  } else {
    w.dirtyOutputStages.add(stageId)
  }
}

function setOutputField(
  w: WorkflowState,
  stageId: string,
  documentType: string,
  field: 'enabled' | 'auto_send' | 'template_id',
  value: boolean | string,
) {
  const list = w.outputsByStage[stageId]
  if (!list) return
  const target = list.find((o) => o.document_type === documentType)
  if (!target) return
  if (field === 'template_id') {
    target.template_id = (value as string) || undefined
  } else if (field === 'enabled') {
    target.enabled = value as boolean
    if (!value) target.auto_send = false
  } else if (field === 'auto_send') {
    target.auto_send = value as boolean
  }
  markOutputsDirty(w, stageId)
}

function activeStageCount(w: WorkflowState): number {
  return w.definition.stages.filter((s) => w.overrides[s.id] !== false).length
}

function stageSummaryLabel(w: WorkflowState): string {
  return t('common.settings.workflows.stageSummary', {
    active: activeStageCount(w),
    total: w.definition.stages.length,
    defaultValue: '{{active}} of {{total}} stages active',
  })
}

function workflowDisplayTitle(def: WorkflowDefinitionSummary): string {
  const key = `common.settings.workflows.types.${def.workflow_type}`
  const out = t(key, { defaultValue: def.name })
  return typeof out === 'string' && out ? out : def.name
}

function moduleDisplayName(module: string): string {
  const key = `common.settings.workflows.modules.${module}`
  const out = t(key, { defaultValue: module })
  return typeof out === 'string' && out ? out : module
}

function stageLabel(stage: { id: string; label: string }): string {
  return resolveWorkflowStageLabel(
    (key, opts) => t(key, opts),
    stage.label,
    stage.id,
  )
}

/** Translate a raw state id (e.g. "cancelled") used in the transition rules
 *  section. Tries the matching stage's i18n label first; otherwise tries a
 *  generic translation key, and finally humanizes the id. */
function transitionStateLabel(w: WorkflowState, stateId: string): string {
  const stage = w.definition.stages.find((s) => s.id === stateId)
  if (stage) return stageLabel(stage)
  const key = `common.settings.workflows.states.${stateId}`
  const out = t(key, { defaultValue: '' })
  if (typeof out === 'string' && out) return out
  return humanizeStageId(stateId)
}

function isStageEnabled(w: WorkflowState, stageId: string): boolean {
  return w.overrides[stageId] !== false
}

function documentTypeLabel(documentType: string): string {
  const key = `common.settings.workflows.documentTypes.${documentType}`
  const out = t(key, { defaultValue: documentType })
  return typeof out === 'string' && out ? out : documentType
}

function toggleStage(w: WorkflowState, stageId: string) {
  const stage = w.definition.stages.find((s) => s.id === stageId)
  if (!stage || stage.required) return
  w.overrides[stageId] = !isStageEnabled(w, stageId)
}

async function loadTemplates() {
  try {
    const res = await documentApi.listTemplates()
    allTemplates.value = (res.templates || [])
      .filter((tpl) => tpl.is_active !== false)
      .map((tpl) => ({
        id: (tpl.id || tpl.template_id) as string,
        name: tpl.name,
        document_type: tpl.document_type as string,
      }))
      .filter((t) => t.id && t.document_type)
  } catch {
    // Non-critical — picker falls back to "auto-select" only.
    allTemplates.value = []
  }
}

async function loadOutputsFor(workflowType: string): Promise<{
  outputsByStage: Record<string, DocumentOutput[]>
  baseline: Record<string, string>
}> {
  const outputsByStage: Record<string, DocumentOutput[]> = {}
  const baseline: Record<string, string> = {}
  try {
    const stages: StageWithOutputs[] = await workflowDocumentOutputsApi.getWorkflowOutputs(workflowType)
    for (const s of stages) {
      // Clone so edits don't mutate baseline.
      const cloned = (s.document_outputs || []).map((o) => ({ ...o }))
      outputsByStage[s.stage_id] = cloned
      baseline[s.stage_id] = JSON.stringify(cloned)
    }
  } catch {
    // Workflow has no output config yet; leave maps empty.
  }
  return { outputsByStage, baseline }
}

async function loadWorkflows() {
  isLoading.value = true
  loadError.value = null
  accessDenied.value = false

  try {
    const [defs] = await Promise.all([workflowConfigApi.listWorkflows(), loadTemplates()])
    const states: WorkflowState[] = []

    for (const def of defs) {
      let effective: EffectiveWorkflowResponse | null = null
      try {
        effective = await workflowConfigApi.getEffectiveWorkflow(def.workflow_type)
      } catch {
        // Graceful degradation (matches maagi-ui)
      }

      const overrides: Record<string, boolean> = {}
      if (effective) {
        const activeIds = new Set(effective.active_stages.map((s) => s.id))
        for (const stage of def.stages) {
          overrides[stage.id] = activeIds.has(stage.id)
        }
      } else {
        for (const stage of def.stages) {
          overrides[stage.id] = true
        }
      }

      const { outputsByStage, baseline } = await loadOutputsFor(def.workflow_type)

      const baselineOptional = snapshotOptional(def, overrides)
      states.push({
        definition: def,
        effective,
        overrides,
        baselineOptional,
        outputsByStage,
        outputsBaseline: baseline,
        dirtyOutputStages: new Set<string>(),
        saving: false,
      })
    }

    workflows.value = states
  } catch (err: unknown) {
    const status = (err as { response?: { status?: number } })?.response?.status
    if (status === 403) {
      authStore.record403Permission('agency:configure')
      accessDenied.value = true
      workflows.value = []
    } else {
      loadError.value = t('common.settings.workflows.loadError', 'Failed to load workflow configuration')
      console.error('Failed to load workflows:', err)
    }
  } finally {
    isLoading.value = false
  }
}

async function saveWorkflow(w: WorkflowState) {
  w.saving = true
  try {
    const enabledStages: Record<string, boolean> = {}
    for (const stage of w.definition.stages) {
      if (!stage.required) {
        enabledStages[stage.id] = w.overrides[stage.id] !== false
      }
    }

    await workflowConfigApi.saveOverrides(w.definition.workflow_type, enabledStages)

    // Persist any dirty document output stages (Design A: single Save handles both).
    const dirtyStageIds = Array.from(w.dirtyOutputStages)
    if (dirtyStageIds.length > 0) {
      await Promise.all(
        dirtyStageIds.map((stageId) =>
          workflowDocumentOutputsApi.updateStageOutputs(
            w.definition.workflow_type,
            stageId,
            w.outputsByStage[stageId] || [],
          ),
        ),
      )
      // Refresh baseline so dirty detection resets.
      for (const stageId of dirtyStageIds) {
        w.outputsBaseline[stageId] = JSON.stringify(w.outputsByStage[stageId] || [])
      }
      w.dirtyOutputStages.clear()
    }

    try {
      w.effective = await workflowConfigApi.getEffectiveWorkflow(w.definition.workflow_type)
    } catch {
      // non-critical
    }

    w.baselineOptional = snapshotOptional(w.definition, w.overrides)
    toast.success({
      key: 'common.settings.workflows.saveSuccess',
      fallback: 'Workflow settings saved',
    })
  } catch (err: unknown) {
    const status = (err as { response?: { status?: number } })?.response?.status
    if (status === 403) {
      authStore.record403Permission('agency:configure')
      toast.error({
        key: 'common.settings.workflows.saveDenied',
        fallback: 'You do not have permission to update workflow settings',
      })
    } else {
      toast.error({
        key: 'common.settings.workflows.saveError',
        fallback: 'Failed to save workflow settings',
      })
      console.error('Failed to save workflow overrides:', err)
    }
  } finally {
    w.saving = false
  }
}

onMounted(() => {
  loadWorkflows()
})
</script>

<template>
  <div class="min-w-0">
    <Breadcrumb class="mb-4" :items="breadcrumbItems" />

    <PageTitle
      :title="t('common.settings.workflows.title', 'Workflows')"
      :description="t('common.settings.workflows.subtitle', 'Choose which optional stages apply to prospects, leases, and maintenance for your agency. Required steps cannot be turned off.')"
      size="md"
    />

    <!-- Loading -->
    <div
      v-if="isLoading"
      class="flex flex-col items-center justify-center py-20 rounded-xl border border-zinc-100 bg-white shadow-sm"
    >
      <Loader2 class="w-10 h-10 text-primary animate-spin mb-3" stroke-width="1.5" />
      <p class="text-sm text-zinc-500">
        {{ t('common.settings.workflows.loading', 'Loading workflows…') }}
      </p>
    </div>

    <!-- Access denied -->
    <div
      v-else-if="accessDenied"
      class="flex gap-4 p-6 rounded-xl border border-amber-200 bg-amber-50/80 text-amber-950"
      role="alert"
    >
      <AlertCircle class="w-6 h-6 shrink-0 text-amber-700" stroke-width="1.5" />
      <div>
        <p class="font-medium">
          {{ t('common.settings.workflows.accessDenied', 'You do not have access to workflow configuration.') }}
        </p>
        <p class="text-sm mt-1 text-amber-900/80">
          {{
            t(
              'common.settings.workflows.accessDeniedHint',
              'Ask an agency administrator to grant configuration access, or switch to an agency tenant.',
            )
          }}
        </p>
      </div>
    </div>

    <!-- Error -->
    <div
      v-else-if="loadError"
      class="flex flex-col items-center gap-4 py-16 px-6 rounded-xl border border-red-200 bg-red-50/50"
    >
      <p class="text-sm text-red-800 text-center">{{ loadError }}</p>
      <Button variant="outline" type="button" @click="loadWorkflows">
        <RefreshCw class="w-4 h-4" stroke-width="1.5" />
        {{ t('common.settings.workflows.retry', 'Retry') }}
      </Button>
    </div>

    <!-- Workflow cards -->
    <div v-else class="space-y-6">
      <p
        v-if="workflows.length === 0"
        class="text-sm text-zinc-500 py-8 text-center border border-dashed border-zinc-200 rounded-xl bg-zinc-50"
      >
        {{ t('common.settings.workflows.empty', 'No workflow definitions are available.') }}
      </p>

      <article
        v-for="w in workflows"
        :key="w.definition.workflow_type"
        class="rounded-xl border border-zinc-100 bg-white shadow-sm overflow-hidden"
      >
        <header
          class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4 px-6 py-5 border-b border-zinc-100 bg-zinc-50"
        >
          <div class="flex gap-4 min-w-0">
            <div
              class="w-12 h-12 rounded-xl flex items-center justify-center shrink-0 bg-primary-50 text-primary"
              aria-hidden
            >
              <GitBranch class="w-6 h-6" stroke-width="1.5" />
            </div>
            <div class="min-w-0">
              <h2 class="text-lg font-semibold text-zinc-900 truncate">
                {{ workflowDisplayTitle(w.definition) }}
              </h2>
              <p class="text-xs font-medium uppercase tracking-wide text-zinc-500 mt-0.5">
                {{ moduleDisplayName(w.definition.module) }}
                <span class="font-normal normal-case text-zinc-400">
                  · v{{ w.definition.version }} · {{ w.definition.workflow_type }}
                </span>
              </p>
              <p class="text-sm text-zinc-500 mt-2">
                {{ stageSummaryLabel(w) }}
              </p>
            </div>
          </div>
          <Button
            type="button"
            :disabled="w.saving || !isWorkflowDirty(w)"
            class="shrink-0 self-start sm:self-center"
            @click="saveWorkflow(w)"
          >
            <Loader2 v-if="w.saving" class="w-4 h-4 animate-spin" stroke-width="1.5" />
            <span v-if="w.saving">{{ t('common.settings.workflows.saving', 'Saving…') }}</span>
            <span v-else>{{ t('common.settings.workflows.save', 'Save changes') }}</span>
          </Button>
        </header>

        <details
          v-if="w.effective"
          class="group border-b border-zinc-100 bg-white px-6 py-3 text-sm"
        >
          <summary
            class="cursor-pointer list-none font-medium text-zinc-900 marker:content-none [&::-webkit-details-marker]:hidden flex items-center gap-2"
          >
            <span class="text-zinc-500 group-open:rotate-90 transition-transform inline-block">›</span>
            {{ t('common.settings.workflows.transitionRules', 'Transition rules (resolved)') }}
          </summary>
          <div class="mt-4 grid gap-4 sm:grid-cols-2">
            <div v-if="(w.effective.universal_transitions?.length ?? 0) > 0">
              <p class="text-xs font-semibold uppercase tracking-wide text-zinc-500">
                {{ t('common.settings.workflows.universalTransitions', 'Universal transitions') }}
              </p>
              <div class="mt-2 flex flex-wrap gap-1.5">
                <span
                  v-for="x in w.effective.universal_transitions"
                  :key="'u-' + x"
                  class="rounded-md bg-zinc-100 px-2 py-0.5 text-xs text-zinc-700"
                >
                  {{ transitionStateLabel(w, x) }}
                </span>
              </div>
            </div>
            <div v-if="(w.effective.terminal_states?.length ?? 0) > 0">
              <p class="text-xs font-semibold uppercase tracking-wide text-zinc-500">
                {{ t('common.settings.workflows.terminalStates', 'Terminal states') }}
              </p>
              <div class="mt-2 flex flex-wrap gap-1.5">
                <span
                  v-for="x in w.effective.terminal_states"
                  :key="'t-' + x"
                  class="rounded-md bg-primary-50 px-2 py-0.5 text-xs text-primary"
                >
                  {{ transitionStateLabel(w, x) }}
                </span>
              </div>
            </div>
            <div v-if="(w.effective.reopenable_states?.length ?? 0) > 0">
              <p class="text-xs font-semibold uppercase tracking-wide text-zinc-500">
                {{ t('common.settings.workflows.reopenableStates', 'Reopenable states') }}
              </p>
              <div class="mt-2 flex flex-wrap gap-1.5">
                <span
                  v-for="x in w.effective.reopenable_states"
                  :key="'r-' + x"
                  class="rounded-md bg-amber-50 px-2 py-0.5 text-xs text-amber-950"
                >
                  {{ transitionStateLabel(w, x) }}
                </span>
              </div>
            </div>
            <div v-if="(w.effective.suspendable_states?.length ?? 0) > 0">
              <p class="text-xs font-semibold uppercase tracking-wide text-zinc-500">
                {{ t('common.settings.workflows.suspendableStates', 'Suspendable states') }}
              </p>
              <div class="mt-2 flex flex-wrap gap-1.5">
                <span
                  v-for="x in w.effective.suspendable_states"
                  :key="'s-' + x"
                  class="rounded-md bg-sky-50 px-2 py-0.5 text-xs text-sky-950"
                >
                  {{ transitionStateLabel(w, x) }}
                </span>
              </div>
            </div>
          </div>
        </details>

        <!-- Stage pipeline -->
        <div class="px-6 py-6">
          <ol class="relative space-y-0">
            <li
              v-for="(stage, index) in w.definition.stages"
              :key="stage.id"
              class="flex gap-4"
            >
              <div class="flex flex-col items-center w-8 shrink-0">
                <div
                  :class="[
                    'w-8 h-8 rounded-full flex items-center justify-center text-xs font-semibold border-2',
                    isStageEnabled(w, stage.id)
                      ? 'bg-primary text-white border-primary'
                      : 'bg-white text-zinc-400 border-zinc-200',
                  ]"
                >
                  {{ index + 1 }}
                </div>
                <div
                  v-if="index < w.definition.stages.length - 1"
                  class="w-0.5 flex-1 min-h-[12px] my-1 bg-zinc-200"
                  aria-hidden
                />
              </div>
              <div
                class="flex-1 min-w-0"
                :class="index < w.definition.stages.length - 1 ? 'pb-6' : ''"
              >
                <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
                  <div>
                    <div class="flex items-center gap-2 flex-wrap">
                      <span class="font-medium text-zinc-900">{{ stageLabel(stage) }}</span>
                      <span
                        v-if="stage.required"
                        class="inline-flex items-center gap-1 text-xs font-medium text-zinc-500 bg-zinc-100 px-2 py-0.5 rounded-md"
                      >
                        <Lock class="w-3 h-3" stroke-width="2" />
                        {{ t('common.settings.workflows.required', 'Required') }}
                      </span>
                    </div>
                  </div>

                  <label
                    v-if="!stage.required"
                    class="relative inline-flex items-center cursor-pointer select-none shrink-0"
                  >
                    <span class="mr-3 text-sm text-zinc-500">
                      {{ t('common.settings.workflows.includeStage', 'Include stage') }}
                    </span>
                    <input
                      type="checkbox"
                      class="peer sr-only"
                      :checked="isStageEnabled(w, stage.id)"
                      @change="toggleStage(w, stage.id)"
                    />
                    <span
                      class="relative inline-block h-6 w-11 shrink-0 rounded-full bg-zinc-200 transition-colors peer-focus-visible:ring-2 peer-focus-visible:ring-primary peer-focus-visible:ring-offset-2 peer-checked:bg-primary peer-checked:[&>.toggle-thumb]:translate-x-5"
                    >
                      <span
                        class="toggle-thumb absolute left-0.5 top-0.5 block h-5 w-5 rounded-full bg-white shadow-sm transition-transform"
                      />
                    </span>
                  </label>
                </div>

                <!-- Document outputs (inline expansion) — shown only for stages
                     with configured outputs. Greyed out when stage is disabled. -->
                <div
                  v-if="outputsForStage(w, stage.id).length > 0"
                  class="mt-3 rounded-lg border border-zinc-100 bg-zinc-50/60 p-3 space-y-2"
                  :class="{ 'opacity-50 pointer-events-none': !isStageEnabled(w, stage.id) }"
                >
                  <div
                    v-for="output in outputsForStage(w, stage.id)"
                    :key="output.document_type + (output.template_id || '')"
                    class="grid grid-cols-1 sm:grid-cols-[auto_1fr_auto_auto] items-center gap-3 rounded-md bg-white border border-zinc-100 px-3 py-2"
                  >
                    <!-- Enable toggle + icon -->
                    <label class="flex items-center gap-2 cursor-pointer shrink-0">
                      <input
                        type="checkbox"
                        class="peer sr-only"
                        :checked="output.enabled"
                        @change="setOutputField(w, stage.id, output.document_type, 'enabled', ($event.target as HTMLInputElement).checked)"
                      />
                      <span
                        class="relative inline-block h-5 w-9 shrink-0 rounded-full bg-zinc-200 transition-colors peer-checked:bg-primary peer-checked:[&>.toggle-thumb]:translate-x-4"
                      >
                        <span class="toggle-thumb absolute left-0.5 top-0.5 block h-4 w-4 rounded-full bg-white shadow-sm transition-transform" />
                      </span>
                      <FileText class="w-4 h-4 text-zinc-400 shrink-0" stroke-width="1.5" />
                    </label>

                    <!-- Document type label (gets the flex space, full text always visible) -->
                    <span class="text-sm font-medium text-zinc-900 break-words">
                      {{ documentTypeLabel(output.document_type) }}
                    </span>

                    <!-- Auto-send toggle -->
                    <label
                      class="flex items-center gap-2 cursor-pointer justify-self-end"
                      :class="{ 'opacity-50 pointer-events-none': !output.enabled }"
                    >
                      <span class="text-xs text-zinc-500 whitespace-nowrap">
                        {{ t('common.settings.workflows.autoSend', 'Auto-send') }}
                      </span>
                      <input
                        type="checkbox"
                        class="peer sr-only"
                        :checked="output.auto_send ?? false"
                        :disabled="!output.enabled"
                        @change="setOutputField(w, stage.id, output.document_type, 'auto_send', ($event.target as HTMLInputElement).checked)"
                      />
                      <span
                        class="relative inline-block h-5 w-9 shrink-0 rounded-full bg-zinc-200 transition-colors peer-checked:bg-primary peer-checked:[&>.toggle-thumb]:translate-x-4"
                      >
                        <span class="toggle-thumb absolute left-0.5 top-0.5 block h-4 w-4 rounded-full bg-white shadow-sm transition-transform" />
                      </span>
                    </label>

                    <!-- Template picker -->
                    <select
                      class="text-xs border border-zinc-200 rounded-md py-1.5 pl-2 pr-7 bg-white text-zinc-700 focus:ring-2 focus:ring-primary/20 focus:border-primary min-w-[160px] justify-self-end"
                      :value="output.template_id ?? ''"
                      :disabled="!output.enabled"
                      @change="setOutputField(w, stage.id, output.document_type, 'template_id', ($event.target as HTMLSelectElement).value)"
                    >
                      <option value="">
                        {{ t('common.settings.workflows.autoSelect', 'Auto-select') }}
                      </option>
                      <option
                        v-for="tpl in templatesForType(output.document_type)"
                        :key="tpl.id"
                        :value="tpl.id"
                      >
                        {{ tpl.name }}
                      </option>
                    </select>
                  </div>
                </div>
              </div>
            </li>
          </ol>
        </div>
      </article>
    </div>
  </div>
</template>