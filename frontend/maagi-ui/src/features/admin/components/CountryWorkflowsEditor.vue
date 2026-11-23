<template>
  <div data-testid="country-workflows-editor">
    <p class="text-xs text-gray-500">{{ t('admin.config.country.workflowsEditor.hint') }}</p>

    <div v-if="loading" class="mt-4 animate-pulse space-y-3">
      <div v-for="n in 2" :key="n" class="h-24 rounded-lg bg-gray-100"></div>
    </div>
    <div v-else-if="loadError" class="mt-4 rounded-md bg-red-50 p-3 text-sm text-red-700" data-testid="workflows-load-error">
      {{ loadError }}
    </div>
    <p v-else-if="definitions.length === 0" class="mt-4 text-sm text-gray-500">{{ t('admin.config.country.workflowsEditor.empty') }}</p>

    <div v-else class="mt-4 space-y-4">
      <section
        v-for="def in definitions"
        :key="def.workflow_type"
        :data-testid="`wf-${def.workflow_type}`"
        class="overflow-hidden rounded-lg border border-gray-100"
      >
        <header class="flex items-center justify-between gap-3 border-b border-gray-100 bg-gray-50/70 px-4 py-2.5">
          <div class="min-w-0">
            <h5 class="truncate text-sm font-semibold text-gray-800">{{ def.name || def.workflow_type }}</h5>
            <p class="font-mono text-[10px] text-gray-400">{{ def.workflow_type }}</p>
          </div>
          <span class="shrink-0 text-xs text-gray-400">{{ t('admin.config.country.workflowsEditor.stagesCount', { on: enabledCount(def), total: def.stages.length }) }}</span>
        </header>
        <ul class="divide-y divide-gray-50">
          <li
            v-for="st in def.stages"
            :key="st.id"
            class="flex items-center justify-between gap-3 px-4 py-2"
          >
            <span class="flex items-center gap-2">
              <span class="text-sm text-gray-700">{{ st.label || st.id }}</span>
              <span v-if="st.required" class="inline-flex items-center rounded-full bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium text-gray-500">{{ t('admin.config.country.workflowsEditor.required') }}</span>
            </span>
            <label class="inline-flex cursor-pointer items-center">
              <input
                type="checkbox"
                :data-testid="`wf-${def.workflow_type}-${st.id}`"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 disabled:opacity-50"
                :checked="st.required || isOn(def.workflow_type, st.id)"
                :disabled="st.required"
                @change="toggle(def.workflow_type, st.id, ($event.target as HTMLInputElement).checked)"
              />
            </label>
          </li>
        </ul>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminWorkflowApi, type WorkflowDefinition } from '@/services/adminWorkflowApi'

const props = defineProps<{ modelValue: Record<string, unknown> }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: Record<string, unknown>): void }>()

const { t } = useI18n()

const definitions = ref<WorkflowDefinition[]>([])
const loading = ref(true)
const loadError = ref('')

// stageState[workflowType][stageId] = enabled. Seeded from modelValue (absent/true = on,
// matching the backend: a stage is active unless an explicit `false`).
const stageState = reactive<Record<string, Record<string, boolean>>>({})

function sectionOf(type: string): Record<string, unknown> {
  const v = (props.modelValue ?? {})[type]
  return v && typeof v === 'object' && !Array.isArray(v) ? (v as Record<string, unknown>) : {}
}
function enabledStagesOf(type: string): Record<string, unknown> {
  const es = sectionOf(type).enabled_stages
  return es && typeof es === 'object' && !Array.isArray(es) ? (es as Record<string, unknown>) : {}
}

function isOn(type: string, stageId: string): boolean {
  return stageState[type]?.[stageId] ?? true
}

function enabledCount(def: WorkflowDefinition): number {
  return def.stages.filter(st => st.required || isOn(def.workflow_type, st.id)).length
}

function seedState() {
  for (const def of definitions.value) {
    const es = enabledStagesOf(def.workflow_type)
    stageState[def.workflow_type] = {}
    for (const st of def.stages) {
      // absent → default on; explicit false → off; required always on.
      stageState[def.workflow_type][st.id] = st.required ? true : es[st.id] !== false
    }
  }
}

function toggle(type: string, stageId: string, checked: boolean) {
  if (!stageState[type]) stageState[type] = {}
  stageState[type][stageId] = checked
  emitModel()
}

/**
 * Emit a SPARSE workflows object — only the delta. The backend resolver treats a
 * stage as active unless an explicit `false` (required stages always on), AND the
 * country's `workflows` sub-tree REPLACES the region's wholesale (it is not
 * per-stage merged — see CountryProfileRepository.ResolveCountry). So:
 *   - a workflow contributes an entry ONLY when it has at least one disabled
 *     (non-required) stage; that entry lists ONLY the `false` stages.
 *   - all-on workflows are omitted (the present-but-sparse object still replaces
 *     the region, so an omitted type resolves to all-on — never the region's
 *     disables).
 * Workflow types in modelValue with no matching definition are preserved verbatim.
 */
function emitModel() {
  const out: Record<string, unknown> = {}
  const catalogTypes = new Set(definitions.value.map(d => d.workflow_type))
  for (const [k, v] of Object.entries(props.modelValue ?? {})) {
    if (!catalogTypes.has(k)) out[k] = v // preserve unknown workflow types
  }
  for (const def of definitions.value) {
    const disabled: Record<string, boolean> = {}
    for (const st of def.stages) {
      if (!st.required && stageState[def.workflow_type]?.[st.id] === false) {
        disabled[st.id] = false
      }
    }
    if (Object.keys(disabled).length > 0) {
      out[def.workflow_type] = { ...sectionOf(def.workflow_type), enabled_stages: disabled }
    }
    // else: all stages on → omit the workflow entirely (delta only).
  }
  emit('update:modelValue', out)
}

onMounted(async () => {
  loading.value = true
  loadError.value = ''
  try {
    definitions.value = await adminWorkflowApi.listAll()
    seedState()
  } catch (err) {
    loadError.value = (err as Error).message || t('admin.config.country.workflowsEditor.loadFailed')
  } finally {
    loading.value = false
  }
})
</script>
