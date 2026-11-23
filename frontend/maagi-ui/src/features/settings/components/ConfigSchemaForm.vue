<template>
  <section class="bg-white shadow rounded-lg px-4 py-5 sm:p-6">
    <div class="flex items-start justify-between gap-4">
      <div>
        <h3 class="text-lg font-medium text-gray-900">Configuration</h3>
        <p class="mt-1 text-sm text-gray-500 max-w-3xl">
          Every setting that applies to your agency, rendered from the configuration
          registry. Each value is <span class="font-medium text-emerald-700">inherited</span>
          (platform or country default) or <span class="font-medium text-amber-700">custom</span>
          (your override).
        </p>
      </div>
      <div v-if="effective" class="text-right text-xs text-gray-400 shrink-0">
        <div>{{ effective.count }} settings</div>
        <div v-if="effective.country">country: {{ effective.country }}</div>
      </div>
    </div>

    <div v-if="loading" class="mt-6 text-sm text-gray-500">Loading…</div>
    <div v-else-if="loadError" class="mt-6 rounded-md bg-red-50 p-3 text-sm text-red-700">
      {{ loadError }}
    </div>

    <template v-else>
      <div v-for="group in groups" :key="group.name" class="mt-6">
        <h4 class="text-sm font-semibold uppercase tracking-wide text-gray-500">
          {{ prettyGroup(group.name) }}
        </h4>
        <div class="mt-3 divide-y divide-gray-100 border-t border-gray-100">
          <div
            v-for="row in group.rows"
            :key="row.def.key"
            class="flex flex-col gap-2 py-4 sm:flex-row sm:items-start sm:justify-between"
          >
            <div class="sm:w-1/2">
              <div class="flex items-center gap-2">
                <label :for="inputId(row.def.key)" class="text-sm font-medium text-gray-900">
                  {{ row.def.description || row.def.key }}
                </label>
                <span :class="badgeClass(row)">{{ row.effective?.origin || 'platform' }}</span>
                <span
                  v-if="row.def.minRole === 'platform_admin'"
                  class="inline-flex items-center rounded-full bg-gray-100 px-2 py-0.5 text-xs font-medium text-gray-600"
                >platform-admin</span>
              </div>
              <p class="mt-0.5 font-mono text-xs text-gray-400">{{ row.def.key }}</p>
              <p v-if="row.def.impact" class="mt-1 text-xs text-gray-500">{{ row.def.impact }}</p>
            </div>

            <div class="sm:w-1/2 sm:max-w-xs">
              <!-- enum -->
              <select
                v-if="row.def.type === 'enum'"
                :id="inputId(row.def.key)"
                v-model="model[row.def.key]"
                :disabled="isReadOnly(row)"
                class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm disabled:bg-gray-50 disabled:text-gray-500"
              >
                <option v-for="opt in row.def.enum || []" :key="opt" :value="opt">{{ opt }}</option>
              </select>

              <!-- bool -->
              <input
                v-else-if="row.def.type === 'bool'"
                :id="inputId(row.def.key)"
                v-model="model[row.def.key]"
                type="checkbox"
                :disabled="isReadOnly(row)"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 disabled:opacity-50"
              />

              <!-- int / float -->
              <input
                v-else-if="row.def.type === 'int' || row.def.type === 'float'"
                :id="inputId(row.def.key)"
                v-model.number="model[row.def.key]"
                type="number"
                :min="row.def.min"
                :max="row.def.max"
                :step="row.def.type === 'int' ? 1 : 'any'"
                :disabled="isReadOnly(row)"
                class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm disabled:bg-gray-50 disabled:text-gray-500"
              />

              <!-- json / composite — read-only; edit via its dedicated editor -->
              <div v-else-if="row.def.type === 'json'">
                <pre class="overflow-x-auto rounded-md bg-gray-50 p-2 text-xs text-gray-600">{{ jsonText(row.effective?.value) }}</pre>
                <p class="mt-1 text-xs text-gray-400">Edit via its dedicated section.</p>
              </div>

              <!-- string (fallback) -->
              <input
                v-else
                :id="inputId(row.def.key)"
                v-model="model[row.def.key]"
                type="text"
                :disabled="isReadOnly(row)"
                class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm disabled:bg-gray-50 disabled:text-gray-500"
              />
            </div>
          </div>
        </div>
      </div>

      <div class="mt-6 flex items-center justify-between gap-3">
        <p v-if="saveError" class="text-sm text-red-700">{{ saveError }}</p>
        <p v-else-if="savedAt" class="text-sm text-emerald-700">Saved.</p>
        <span v-else class="text-sm text-gray-400">
          {{ dirtyCount }} change{{ dirtyCount === 1 ? '' : 's' }} pending
        </span>
        <div class="flex items-center gap-2">
          <button
            type="button"
            :disabled="dirtyCount === 0 || saving"
            class="rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
            @click="resetForm"
          >Discard</button>
          <button
            type="button"
            :disabled="dirtyCount === 0 || saving"
            class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
            @click="save"
          >{{ saving ? 'Saving…' : 'Save changes' }}</button>
        </div>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import {
  configApi,
  type ConfigKnobDef,
  type EffectiveConfig,
  type EffectiveKnob,
  type ConfigWriteItem,
} from '@/services/configApi'

const { t } = useI18n()

interface Row {
  def: ConfigKnobDef
  effective?: EffectiveKnob
}

const loading = ref(true)
const loadError = ref('')
const saving = ref(false)
const saveError = ref('')
const savedAt = ref<number | null>(null)

const schema = ref<ConfigKnobDef[]>([])
const effective = ref<EffectiveConfig | null>(null)

// Editable model + the baseline it was loaded from, keyed by knob key. Only
// editable knob types (enum/bool/int/float/string) participate; json composites
// are display-only here.
const model = reactive<Record<string, unknown>>({})
const baseline = reactive<Record<string, unknown>>({})

const effectiveByKey = computed<Record<string, EffectiveKnob>>(() => {
  const m: Record<string, EffectiveKnob> = {}
  for (const k of effective.value?.knobs ?? []) m[k.key] = k
  return m
})

const groups = computed(() => {
  const byGroup = new Map<string, Row[]>()
  for (const def of schema.value) {
    const row: Row = { def, effective: effectiveByKey.value[def.key] }
    const list = byGroup.get(def.group) ?? []
    list.push(row)
    byGroup.set(def.group, list)
  }
  return Array.from(byGroup.entries()).map(([name, rows]) => ({ name, rows }))
})

const editableKeys = computed(() =>
  schema.value.filter(d => d.type !== 'json').map(d => d.key)
)

const dirtyCount = computed(
  () => editableKeys.value.filter(k => !valuesEqual(model[k], baseline[k])).length
)

function valuesEqual(a: unknown, b: unknown): boolean {
  return JSON.stringify(a ?? null) === JSON.stringify(b ?? null)
}

function isReadOnly(row: Row): boolean {
  return row.def.minRole === 'platform_admin'
}

function badgeClass(row: Row): string {
  const inherited = (row.effective?.origin ?? 'inherited') !== 'custom'
  return [
    'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium',
    inherited ? 'bg-emerald-100 text-emerald-700' : 'bg-amber-100 text-amber-700',
  ].join(' ')
}

function inputId(key: string): string {
  return 'cfg-' + key.replace(/[^a-zA-Z0-9]/g, '-')
}

function prettyGroup(name: string): string {
  return name.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase())
}

function jsonText(v: unknown): string {
  try {
    return JSON.stringify(v ?? null, null, 2)
  } catch {
    return String(v)
  }
}

function hydrateModel() {
  for (const def of schema.value) {
    if (def.type === 'json') continue
    const ev = effectiveByKey.value[def.key]
    const val = ev?.value ?? def.default ?? (def.type === 'bool' ? false : '')
    model[def.key] = val
    baseline[def.key] = val
  }
}

function resetForm() {
  for (const k of editableKeys.value) model[k] = baseline[k]
  saveError.value = ''
  savedAt.value = null
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const [sch, eff] = await Promise.all([configApi.getSchema(), configApi.getEffective()])
    schema.value = sch
    effective.value = eff
    hydrateModel()
  } catch (err) {
    loadError.value = (err as Error).message || 'Failed to load configuration'
  } finally {
    loading.value = false
  }
}

async function save() {
  const items: ConfigWriteItem[] = editableKeys.value
    .filter(k => !valuesEqual(model[k], baseline[k]))
    .map(k => ({ key: k, value: model[k] }))
  if (items.length === 0) return

  const reason = await requestChangeReason({
    kind: 'save',
    details: items.map((i) => i.key),
    summary: t('changeReason.summary.settings'),
  })
  if (!reason) return
  saving.value = true
  saveError.value = ''
  savedAt.value = null
  try {
    await configApi.setKnobs(items, reason)
    await load() // refresh values + provenance badges
    savedAt.value = Date.now()
  } catch (err) {
    saveError.value = (err as Error).message || 'Failed to save configuration'
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
