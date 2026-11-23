<template>
  <div class="space-y-6" data-testid="cfg-workflows-panel">
    <div v-if="loading" class="text-center py-10">
      <div class="animate-spin rounded-full h-7 w-7 border-b-2 border-primary-600 mx-auto"></div>
    </div>

    <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-xl p-4 text-sm text-red-700">
      {{ error }}
      <button class="ml-2 underline" @click="load">{{ t('configuration.workflows.retry') }}</button>
    </div>

    <template v-else>
      <div v-if="!workflows.length" class="bg-white border border-gray-200 rounded-2xl shadow-sm px-5 py-10 text-center text-sm text-gray-500" data-testid="cfg-wf-empty">
        {{ t('configuration.workflows.empty') }}
      </div>

      <template v-else>
        <!-- Intro banner -->
        <div class="flex items-start gap-3 rounded-2xl bg-blue-50/70 border border-blue-100 px-5 py-4">
          <svg class="w-5 h-5 text-blue-500 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></svg>
          <div>
            <p class="text-sm font-semibold text-blue-900">{{ t('configuration.workflows.intro.title') }}</p>
            <p class="text-xs text-blue-700/90 mt-0.5 leading-relaxed">{{ t('configuration.workflows.intro.body') }}</p>
          </div>
        </div>

        <!-- Workflow cards -->
        <section
          v-for="wf in workflows"
          :key="wf.definition.workflow_type"
          class="bg-white border border-gray-200 rounded-2xl shadow-sm"
          :data-testid="`cfg-wf-${wf.definition.workflow_type}`"
        >
          <!-- Header -->
          <div class="px-5 py-4 border-b border-gray-100 flex items-start gap-3">
            <span class="w-9 h-9 rounded-xl bg-teal-50 text-teal-600 flex items-center justify-center flex-shrink-0" v-html="icon(wf.definition.workflow_type)"></span>
            <div class="min-w-0 flex-1">
              <h3 class="text-[15px] font-semibold text-gray-900">{{ wf.definition.name }}</h3>
              <p class="text-xs text-gray-500 mt-0.5">{{ description(wf.definition.workflow_type) }}</p>
            </div>
            <span
              class="inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-xs font-medium flex-shrink-0"
              :class="wf.definition.is_active ? 'bg-green-50 text-green-700' : 'bg-gray-100 text-gray-500'"
            >
              <svg v-if="wf.definition.is_active" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
              {{ t(wf.definition.is_active ? 'configuration.workflows.status.active' : 'configuration.workflows.status.inactive') }}
            </span>
          </div>

          <!-- Body: configurable options (left) + process flow (right) -->
          <div class="grid grid-cols-1 lg:grid-cols-[minmax(0,340px)_1fr]">
            <!-- Left: options -->
            <div class="px-5 py-4 lg:border-r border-gray-100">
              <!-- Always-included milestones -->
              <p class="text-[11px] font-semibold uppercase tracking-wide text-gray-400">{{ t('configuration.workflows.milestones') }}</p>
              <ul class="mt-2 space-y-1.5">
                <li
                  v-for="st in milestones(wf)"
                  :key="st.id"
                  class="flex items-center gap-2 text-sm text-gray-700"
                  :data-testid="`cfg-wf-milestone-${wf.definition.workflow_type}-${st.id}`"
                >
                  <svg class="w-4 h-4 text-gray-400 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><rect x="5" y="11" width="14" height="9" rx="2" /><path d="M8 11V8a4 4 0 0 1 8 0v3" /></svg>
                  <span class="font-medium">{{ label(st.label) }}</span>
                </li>
              </ul>
              <p class="text-[11px] text-gray-400 mt-1.5">{{ t('configuration.workflows.milestonesHint') }}</p>

              <!-- Optional configurable steps -->
              <p class="text-[11px] font-semibold uppercase tracking-wide text-gray-400 mt-5">{{ t('configuration.workflows.steps') }}</p>
              <div v-if="configurableSteps(wf).length" class="mt-1">
                <label
                  v-for="st in configurableSteps(wf)"
                  :key="st.id"
                  class="flex items-center justify-between gap-3 py-2 cursor-pointer"
                >
                  <span class="text-sm font-medium text-gray-900">{{ label(st.label) }}</span>
                  <button
                    type="button"
                    role="switch"
                    :aria-checked="!!wf.enabled[st.id]"
                    :aria-label="label(st.label)"
                    :data-testid="`toggle-${wf.definition.workflow_type}-${st.id}`"
                    class="relative w-10 h-6 rounded-full transition flex-shrink-0"
                    :class="wf.enabled[st.id] ? 'bg-primary-600' : 'bg-gray-300'"
                    @click.prevent="toggle(wf, st.id)"
                  >
                    <span class="absolute top-0.5 left-0.5 w-5 h-5 bg-white rounded-full shadow transition" :class="wf.enabled[st.id] ? 'translate-x-4' : ''"></span>
                  </button>
                </label>
              </div>
              <p v-else class="text-sm text-gray-500 mt-1">{{ t('configuration.workflows.noSteps') }}</p>

              <!-- Generated documents: template / auto-send mapping per stage -->
              <template v-if="stagesWithDocs(wf).length">
                <p class="text-[11px] font-semibold uppercase tracking-wide text-gray-400 mt-5">{{ t('configuration.workflows.documents') }}</p>
                <p class="text-[11px] text-gray-400 mt-0.5">{{ t('configuration.workflows.documentsHint') }}</p>
                <div class="mt-1.5 space-y-1">
                  <div
                    v-for="st in stagesWithDocs(wf)"
                    :key="`doc-${st.id}`"
                    :data-testid="`cfg-wf-docs-${wf.definition.workflow_type}-${st.id}`"
                  >
                    <!-- Stage header (expand/collapse) -->
                    <button
                      type="button"
                      class="w-full flex items-center justify-between gap-2 py-2 text-left"
                      :data-testid="`cfg-wf-docs-toggle-${wf.definition.workflow_type}-${st.id}`"
                      @click="toggleExpand(wf, st.id)"
                    >
                      <span class="flex items-center gap-2 text-sm font-medium text-gray-900 min-w-0">
                        <svg class="w-4 h-4 text-indigo-400 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path d="M14 3v4a1 1 0 0 0 1 1h4" /><path d="M17 21H7a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h7l5 5v11a2 2 0 0 1-2 2Z" /></svg>
                        <span class="truncate">{{ label(st.label) }}</span>
                      </span>
                      <span class="flex items-center gap-2 flex-shrink-0">
                        <span class="inline-flex items-center text-[11px] font-medium text-indigo-700 bg-indigo-50 border border-indigo-100 rounded-full px-2 py-0.5">{{ docCountLabel(docCount(wf, st.id)) }}</span>
                        <svg class="w-3.5 h-3.5 text-gray-400 transition-transform" :class="{ 'rotate-90': isExpanded(wf, st.id) }" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2"><path stroke-linecap="round" stroke-linejoin="round" d="M9 6l6 6-6 6" /></svg>
                      </span>
                    </button>

                    <!-- Document output rows -->
                    <div
                      v-if="isExpanded(wf, st.id)"
                      class="mb-2 space-y-1.5"
                      :data-testid="`cfg-wf-docs-panel-${wf.definition.workflow_type}-${st.id}`"
                    >
                      <div
                        v-for="out in wf.docOutputs[st.id]"
                        :key="out.document_type"
                        class="rounded-lg border border-gray-100 bg-gray-50 px-3 py-2.5"
                        :class="{ 'opacity-60 pointer-events-none': !isActive(wf, st) }"
                      >
                        <!-- Line 1: enabled toggle + document name (always visible) -->
                        <div class="flex items-center gap-2.5">
                          <button
                            type="button"
                            role="switch"
                            :aria-checked="out.enabled"
                            :aria-label="docTypeLabel(out.document_type)"
                            class="relative w-9 h-5 rounded-full transition flex-shrink-0"
                            :class="out.enabled ? 'bg-blue-600' : 'bg-gray-300'"
                            :data-testid="`doc-enabled-${wf.definition.workflow_type}-${st.id}-${out.document_type}`"
                            @click="toggleOutput(wf, st.id, out.document_type, 'enabled')"
                          >
                            <span class="absolute top-0.5 left-0.5 w-4 h-4 bg-white rounded-full shadow transition" :class="out.enabled ? 'translate-x-4' : ''"></span>
                          </button>
                          <span class="text-sm font-medium flex-1 min-w-0 truncate" :class="out.enabled ? 'text-gray-800' : 'text-gray-400'">{{ docTypeLabel(out.document_type) }}</span>
                        </div>

                        <!-- Line 2: template + auto-send, aligned under the name -->
                        <div class="mt-2 pl-[2.875rem] flex items-center justify-between gap-3 flex-wrap">
                          <label class="flex items-center gap-1.5 text-[11px] text-gray-500 min-w-0">
                            <span class="flex-shrink-0">{{ t('documents.workflowOutputs.template') }}</span>
                            <select
                              class="text-xs border border-gray-200 rounded-md py-1 pl-2 pr-6 bg-white text-gray-700 focus:ring-blue-500 focus:border-blue-500 min-w-0 max-w-[11rem]"
                              :value="out.template_id ?? ''"
                              :data-testid="`doc-template-${wf.definition.workflow_type}-${st.id}-${out.document_type}`"
                              @change="updateTemplate(wf, st.id, out.document_type, ($event.target as HTMLSelectElement).value)"
                            >
                              <option value="">{{ t('documents.workflowOutputs.autoSelect') }}</option>
                              <option v-for="tmpl in optionsForOutput(out)" :key="tmpl.id" :value="tmpl.id">{{ tmpl.name }}</option>
                            </select>
                          </label>
                          <label class="flex items-center gap-1.5 text-[11px] text-gray-500 flex-shrink-0" :class="{ 'opacity-40': !out.enabled }">
                            {{ t('documents.workflowOutputs.autoSend') }}
                            <button
                              type="button"
                              role="switch"
                              :aria-checked="out.auto_send ?? false"
                              :aria-label="t('documents.workflowOutputs.autoSend')"
                              :disabled="!out.enabled"
                              class="relative w-9 h-5 rounded-full transition disabled:cursor-not-allowed"
                              :class="out.auto_send ? 'bg-blue-600' : 'bg-gray-300'"
                              @click="toggleOutput(wf, st.id, out.document_type, 'auto_send')"
                            >
                              <span class="absolute top-0.5 left-0.5 w-4 h-4 bg-white rounded-full shadow transition" :class="out.auto_send ? 'translate-x-4' : ''"></span>
                            </button>
                          </label>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
                <router-link to="/documents/templates" class="inline-block mt-1.5 text-[11px] text-primary-600 hover:text-primary-700 underline">{{ t('documents.workflowOutputs.manageTemplates') }}</router-link>
              </template>

              <!-- Financial cross-reference -->
              <div v-if="note(wf.definition.workflow_type)" class="mt-4 rounded-lg bg-amber-50/70 border border-amber-100 px-3 py-2 flex items-start gap-2">
                <svg class="w-4 h-4 text-amber-500 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></svg>
                <p class="text-xs text-amber-800/90 leading-relaxed">{{ note(wf.definition.workflow_type) }}</p>
              </div>
            </div>

            <!-- Right: process flow -->
            <div class="px-5 py-4" :data-testid="`cfg-wf-flow-${wf.definition.workflow_type}`">
              <p class="text-[11px] font-semibold uppercase tracking-wide text-gray-400">{{ t('configuration.workflows.flow') }}</p>
              <div class="flex items-center flex-wrap gap-y-2 mt-2">
                <template v-for="(st, i) in wf.definition.stages" :key="st.id">
                  <span v-if="i" class="text-gray-300 px-1.5 text-sm">→</span>
                  <span class="text-xs px-2.5 py-1 rounded-full font-medium whitespace-nowrap" :class="stageChip(wf, st)">{{ label(st.label) }}</span>
                </template>
              </div>

              <template v-if="exceptionStates(wf).length">
                <p class="text-[11px] font-semibold uppercase tracking-wide text-gray-400 mt-4">{{ t('configuration.workflows.exceptions') }}</p>
                <div class="flex items-center flex-wrap gap-2 mt-2">
                  <span
                    v-for="id in exceptionStates(wf)"
                    :key="id"
                    class="inline-flex items-center gap-1 text-xs px-2.5 py-1 rounded-full font-medium whitespace-nowrap bg-amber-50 text-amber-700 border border-amber-100"
                    :data-testid="`cfg-wf-exception-${wf.definition.workflow_type}-${id}`"
                  >
                    <svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path d="M12 9v4M12 17h.01M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z" /></svg>
                    {{ exceptionLabel(wf, id) }}
                  </span>
                </div>
              </template>
            </div>
          </div>
        </section>

        <!-- Global footer -->
        <div class="flex items-center justify-between gap-3 pt-1">
          <button
            type="button"
            class="inline-flex items-center gap-2 rounded-lg border border-gray-300 px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-40"
            :disabled="saving || resetting"
            data-testid="cfg-wf-reset"
            @click="resetAll"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path d="M3 12a9 9 0 1 0 2.6-6.4M3 4v4h4" /></svg>
            {{ resetting ? t('configuration.workflows.resetting') : t('configuration.workflows.reset') }}
          </button>
          <div class="flex items-center gap-3">
            <span v-if="savedFlash" class="text-sm text-green-600" data-testid="save-success">{{ t('configuration.workflows.saveSuccess') }}</span>
            <button
              type="button"
              class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
              :disabled="saving || resetting || !isDirty"
              data-testid="cfg-wf-save"
              @click="saveAll"
            >
              <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
              {{ saving ? t('configuration.workflows.saving') : t('configuration.workflows.saveChanges') }}
            </button>
          </div>
        </div>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { workflowConfigApi, type WorkflowDefinitionSummary, type StageConfig, type DocumentOutput } from '@/services/workflowConfigApi'
import { documentTemplatesApi } from '@/services/documentTemplatesApi'
import { requestChangeReason } from '@/composables/useChangeReason'

const { t } = useI18n()
const emit = defineEmits<{ (e: 'saved'): void }>()

interface WF {
  definition: WorkflowDefinitionSummary
  enabled: Record<string, boolean>
  baseline: Record<string, boolean>
  exceptions: string[]
  // Per-stage document outputs (template + auto-send mapping). Seeded from the
  // effective workflow and saved on the SAME overrides endpoint as the toggles,
  // so a stage-toggle save can never again wipe the template mapping.
  docOutputs: Record<string, DocumentOutput[]>
  docBaseline: string
}

interface TemplateSummary {
  id: string
  name: string
  document_type: string
}

const workflows = ref<WF[]>([])
const loading = ref(true)
const saving = ref(false)
const resetting = ref(false)
const savedFlash = ref(false)
const error = ref('')
const allTemplates = ref<TemplateSummary[]>([])
const expanded = ref<Set<string>>(new Set())

// ── Classification ──────────────────────────────────────────────────────────
// The backend models only one axis (`required`). The agency should configure
// genuine operational steps (visits, vetting, inspections, approvals,
// collections) — NOT fundamental domain/lifecycle states (expired, terminated,
// overpaid, written-off) and NOT financial policy (overpayment, partial
// payments, which live under Payments / Payouts). Until the platform carries a
// `configurable` flag in configs/reference/workflow_definitions.json, that
// product classification lives here, keyed by workflow_type.
const CONFIGURABLE_STEPS: Record<string, string[]> = {
  prospect_to_renter: ['visiting', 'in_vetting', 'pre_delivery', 'delivering', 'keys_handed_over'],
  maintenance_request: ['reviewing', 'assessing', 'approved', 'assigned', 'scheduled'],
  lease_lifecycle: ['pending'],
  renter_account_settlement: ['in_collections'],
  owner_account_payout: [],
}
// Optional-in-backend stages that must read as mandatory conversion conditions:
// the lease must be signed and the initial payment verified before a prospect
// becomes a renter. Presented as milestones here; the engine-level gate is a
// backend `required:true` change (flagged separately).
const FORCED_MILESTONES: Record<string, string[]> = {
  prospect_to_renter: ['lease_created', 'payment_received'],
}

function isMilestone(type: string, st: StageConfig): boolean {
  return st.required || (FORCED_MILESTONES[type]?.includes(st.id) ?? false)
}
function isConfigurable(type: string, st: StageConfig): boolean {
  return !isMilestone(type, st) && (CONFIGURABLE_STEPS[type]?.includes(st.id) ?? false)
}
function milestones(wf: WF): StageConfig[] {
  return wf.definition.stages.filter((s) => isMilestone(wf.definition.workflow_type, s))
}
function configurableSteps(wf: WF): StageConfig[] {
  return wf.definition.stages.filter((s) => isConfigurable(wf.definition.workflow_type, s))
}

// ── Flow rendering ──────────────────────────────────────────────────────────
function isActive(wf: WF, st: StageConfig): boolean {
  return st.required || !!wf.enabled[st.id]
}
function stageChip(wf: WF, st: StageConfig): string {
  const type = wf.definition.workflow_type
  if (isConfigurable(type, st) && !isActive(wf, st)) return 'bg-gray-50 text-gray-400 line-through'
  if (isMilestone(type, st)) return 'bg-gray-800 text-white'
  if (isConfigurable(type, st)) return 'bg-primary-50 text-primary-700'
  return 'bg-gray-100 text-gray-600' // domain/lifecycle state
}
// Exception transitions that are not already rendered as an ordered stage.
function exceptionStates(wf: WF): string[] {
  const stageIds = new Set(wf.definition.stages.map((s) => s.id))
  const seen = new Set<string>()
  const out: string[] = []
  for (const id of wf.exceptions) {
    if (stageIds.has(id) || seen.has(id)) continue
    seen.add(id)
    out.push(id)
  }
  return out
}

// ── Label resolution ────────────────────────────────────────────────────────
function label(key: string): string {
  const v = t(key)
  return v === key ? prettify(key.split('.').pop() || key) : v
}
function labelPrefix(wf: WF): string {
  const first = wf.definition.stages[0]?.label || ''
  const idx = first.lastIndexOf('.')
  return idx > 0 ? first.slice(0, idx) : ''
}
function exceptionLabel(wf: WF, id: string): string {
  const prefix = labelPrefix(wf)
  if (prefix) {
    const key = `${prefix}.${id}`
    const v = t(key)
    if (v !== key) return v
  }
  return prettify(id)
}
function prettify(id: string): string {
  return id.replace(/_/g, ' ').replace(/^\w/, (c) => c.toUpperCase())
}

// ── Static per-workflow presentation ────────────────────────────────────────
function description(type: string): string {
  const key = `configuration.workflows.descriptions.${type}`
  const v = t(key)
  return v === key ? '' : v
}
function note(type: string): string {
  const key = `configuration.workflows.notes.${type}`
  const v = t(key)
  return v === key ? '' : v
}
const ICONS: Record<string, string> = {
  owner_account_payout: '<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="8"/><path d="M12 8v8M9.5 10a2.5 2 0 0 1 5 0M9.5 14a2.5 2 0 0 0 5 0"/></svg>',
  renter_account_settlement: '<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 10h18"/></svg>',
  maintenance_request: '<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path d="M14.7 6.3a4 4 0 0 1-5 5L4 17v3h3l5.7-5.7a4 4 0 0 0 5-5l-2.5 2.5-2.1-2.1 2.6-2.4z"/></svg>',
  lease_lifecycle: '<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path d="M7 3h7l4 4v14a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1z"/><path d="M9 12h6M9 16h6"/></svg>',
  prospect_to_renter: '<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><circle cx="9" cy="8" r="3"/><path d="M3 20a6 6 0 0 1 12 0M16 11l2 2 4-4"/></svg>',
}
function icon(type: string): string {
  return ICONS[type] || '<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/></svg>'
}

// ── Dirty tracking ──────────────────────────────────────────────────────────
function wfDirty(wf: WF): boolean {
  return Object.keys(wf.enabled).some((id) => wf.enabled[id] !== wf.baseline[id]) || docDirty(wf)
}
const isDirty = computed(() => workflows.value.some(wfDirty))

function toggle(wf: WF, id: string) {
  wf.enabled[id] = !wf.enabled[id]
}

// ── Document outputs (template / auto-send mapping per stage) ─────────────────
// A stage's document types are defined by the platform workflow definition (e.g.
// approved → proforma invoice); the agency chooses the template, whether it is
// enabled, and whether it auto-sends. Not every stage emits documents — only
// stages the definition seeds appear here.
const RELATED_TEMPLATE_TYPES: Record<string, string[]> = {
  proposal_invoice: ['proposal_invoice', 'invoice'],
  invoice: ['invoice', 'proposal_invoice'],
}
function templatesForType(documentType: string): TemplateSummary[] {
  const types = RELATED_TEMPLATE_TYPES[documentType] || [documentType]
  return allTemplates.value.filter((t) => types.includes(t.document_type))
}
// Options for one output's picker. If the output pins a template that is no
// longer in the catalog (deleted / not returned), keep it visible as a labelled
// option so the row never silently shows blank and the pin is not lost on save.
function optionsForOutput(out: DocumentOutput): TemplateSummary[] {
  const list = templatesForType(out.document_type)
  if (out.template_id && !list.some((t) => t.id === out.template_id)) {
    return [
      { id: out.template_id, name: t('configuration.workflows.unknownTemplate'), document_type: out.document_type },
      ...list,
    ]
  }
  return list
}
function docTypeLabel(documentType: string): string {
  const key = `documents.workflowOutputs.documentTypes.${documentType}`
  const v = t(key)
  return v === key ? prettify(documentType) : v
}
function stagesWithDocs(wf: WF): StageConfig[] {
  return wf.definition.stages.filter((s) => (wf.docOutputs[s.id]?.length ?? 0) > 0)
}
function docCount(wf: WF, stageId: string): number {
  return wf.docOutputs[stageId]?.length ?? 0
}
function docCountLabel(n: number): string {
  return n === 1
    ? t('configuration.workflows.documentCountOne')
    : t('configuration.workflows.documentCountOther', { count: n })
}
function docKey(wf: WF, stageId: string): string {
  return `${wf.definition.workflow_type}:${stageId}`
}
function isExpanded(wf: WF, stageId: string): boolean {
  return expanded.value.has(docKey(wf, stageId))
}
function toggleExpand(wf: WF, stageId: string) {
  const k = docKey(wf, stageId)
  const next = new Set(expanded.value)
  next.has(k) ? next.delete(k) : next.add(k)
  expanded.value = next
}
function toggleOutput(wf: WF, stageId: string, documentType: string, field: 'enabled' | 'auto_send') {
  const output = wf.docOutputs[stageId]?.find((o) => o.document_type === documentType)
  if (!output) return
  if (field === 'enabled') {
    output.enabled = !output.enabled
    if (!output.enabled) output.auto_send = false
  } else {
    if (!output.enabled) return
    output.auto_send = !output.auto_send
  }
}
function updateTemplate(wf: WF, stageId: string, documentType: string, templateId: string) {
  const output = wf.docOutputs[stageId]?.find((o) => o.document_type === documentType)
  if (output) output.template_id = templateId || undefined
}
// Stable snapshot of a workflow's document outputs for dirty tracking.
function docSnapshot(wf: WF): string {
  const map: Record<string, DocumentOutput[]> = {}
  for (const [sid, outs] of Object.entries(wf.docOutputs)) if (outs.length) map[sid] = outs
  return JSON.stringify(map)
}
function docDirty(wf: WF): boolean {
  return docSnapshot(wf) !== wf.docBaseline
}

// ── Data ────────────────────────────────────────────────────────────────────
async function load() {
  loading.value = true
  error.value = ''
  try {
    const defs = await workflowConfigApi.listWorkflows()
    const states: WF[] = []
    for (const def of defs) {
      const enabled: Record<string, boolean> = {}
      let exceptions: string[] = []
      const docOutputs: Record<string, DocumentOutput[]> = {}
      try {
        const eff = await workflowConfigApi.getEffectiveWorkflow(def.workflow_type)
        const activeIds = new Set((eff.active_stages || []).map((s) => s.id))
        // Seed every optional stage's current effective state (preserves domain
        // states we don't surface as toggles, so a save never disables them).
        for (const s of def.stages) if (!s.required) enabled[s.id] = activeIds.has(s.id)
        exceptions = [
          ...(eff.universal_transitions || []),
          ...(eff.terminal_states || []),
          ...(eff.reopenable_states || []),
          ...(eff.suspendable_states || []),
        ]
        // Seed document outputs from the resolved workflow (active first, then any
        // defined on currently-disabled stages). Clone so edits stay local until save.
        for (const s of (eff.active_stages || [])) {
          if (s.document_outputs?.length) docOutputs[s.id] = s.document_outputs.map((o) => ({ ...o }))
        }
        for (const s of (eff.all_stages || [])) {
          if (s.document_outputs?.length && !docOutputs[s.id]) docOutputs[s.id] = s.document_outputs.map((o) => ({ ...o }))
        }
      } catch {
        for (const s of def.stages) if (!s.required) enabled[s.id] = true
      }
      states.push({
        definition: def,
        enabled,
        baseline: { ...enabled },
        exceptions,
        docOutputs,
        docBaseline: JSON.stringify(
          Object.fromEntries(Object.entries(docOutputs).filter(([, v]) => v.length)),
        ),
      })
    }
    workflows.value = states
  } catch (e) {
    error.value = (e as Error)?.message || t('configuration.workflows.loadError')
  } finally {
    loading.value = false
  }
}

async function saveAll() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.workflowSave', { name: workflows.value.filter(wfDirty).map((w) => w.definition.name).join(', ') }),
  })
  if (!reason) return
  saving.value = true
  savedFlash.value = false
  error.value = ''
  try {
    for (const wf of workflows.value) {
      if (!wfDirty(wf)) continue
      const docOverrides: Record<string, DocumentOutput[]> = {}
      for (const [sid, outs] of Object.entries(wf.docOutputs)) if (outs.length) docOverrides[sid] = outs
      await workflowConfigApi.saveOverrides(
        wf.definition.workflow_type,
        wf.enabled,
        Object.keys(docOverrides).length ? docOverrides : undefined,
        reason,
      )
      wf.baseline = { ...wf.enabled }
      wf.docBaseline = docSnapshot(wf)
    }
    savedFlash.value = true
    emit('saved')
    setTimeout(() => { savedFlash.value = false }, 3000)
  } catch (e) {
    error.value = (e as Error)?.message || 'Failed to save'
  } finally {
    saving.value = false
  }
}

async function resetAll() {
  const reason = await requestChangeReason({
    kind: 'reset',
    summary: t('changeReason.summary.workflowReset', { name: workflows.value.map((w) => w.definition.name).join(', ') }),
  })
  if (!reason) return
  resetting.value = true
  error.value = ''
  try {
    // Clearing both override maps re-inherits the platform / country defaults
    // (stage toggles AND document/template mappings). An explicit empty doc map
    // tells the backend to drop tenant document overrides rather than preserve them.
    for (const wf of workflows.value) {
      await workflowConfigApi.saveOverrides(wf.definition.workflow_type, {}, {}, reason)
    }
    await load()
    emit('saved')
  } catch (e) {
    error.value = (e as Error)?.message || 'Failed to reset'
  } finally {
    resetting.value = false
  }
}

async function loadTemplates() {
  try {
    const res = await documentTemplatesApi.listTemplates({ limit: 200 })
    allTemplates.value = (res.templates || [])
      .filter((tpl: any) => tpl.is_active)
      .map((tpl: any) => ({ id: tpl.id, name: tpl.name, document_type: tpl.document_type }))
  } catch {
    // Non-critical: template pickers fall back to "Auto-select" only.
  }
}

onMounted(() => {
  load()
  loadTemplates()
})
</script>
