<template>
  <div data-testid="platform-knobs-panel">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h2 class="text-lg font-semibold text-gray-900">{{ t('admin.config.platform.title') }}</h2>
        <p class="mt-1 max-w-3xl text-sm text-gray-500">{{ t('admin.config.platform.subtitle') }}</p>
      </div>
      <div class="flex items-center gap-2">
        <span
          v-if="overriddenCount > 0"
          class="inline-flex items-center gap-1.5 rounded-full bg-amber-50 px-2.5 py-1 text-xs font-medium text-amber-700"
        >
          <span class="h-1.5 w-1.5 rounded-full bg-amber-500"></span>
          {{ t('admin.config.platform.overriddenCount', { n: overriddenCount }) }}
        </span>
        <span
          v-if="baselineLabel"
          class="inline-flex items-center rounded-full bg-gray-100 px-2.5 py-1 text-xs font-medium text-gray-600"
          :title="t('admin.config.platform.baselineHint')"
        >{{ baselineLabel }}</span>
        <button
          type="button"
          data-testid="platform-refresh"
          class="shrink-0 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
          :disabled="loading"
          @click="load"
        >{{ t('common.refresh') }}</button>
      </div>
    </div>

    <div v-if="baselineMismatch" class="mt-4 flex items-start gap-2 rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800" data-testid="platform-drift">
      <svg class="mt-0.5 h-4 w-4 shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true"><path fill-rule="evenodd" d="M8.485 2.495c.673-1.167 2.357-1.167 3.03 0l6.28 10.875c.673 1.167-.17 2.625-1.516 2.625H3.72c-1.347 0-2.189-1.458-1.515-2.625L8.485 2.495ZM10 6a.75.75 0 0 1 .75.75v3.5a.75.75 0 0 1-1.5 0v-3.5A.75.75 0 0 1 10 6Zm0 9a1 1 0 1 0 0-2 1 1 0 0 0 0 2Z" clip-rule="evenodd" /></svg>
      <span>{{ t('admin.config.platform.driftWarning') }}</span>
    </div>

    <!-- Loading skeleton -->
    <div v-if="loading" class="mt-6 space-y-4" data-testid="platform-loading">
      <div v-for="n in 2" :key="n" class="animate-pulse rounded-lg border border-gray-100 bg-white p-4 shadow-sm">
        <div class="h-4 w-40 rounded bg-gray-200"></div>
        <div class="mt-4 space-y-3">
          <div v-for="r in 3" :key="r" class="flex items-center justify-between gap-4">
            <div class="h-3 w-1/3 rounded bg-gray-100"></div>
            <div class="h-3 w-24 rounded bg-gray-100"></div>
          </div>
        </div>
      </div>
    </div>

    <div v-else-if="loadError" class="mt-6 rounded-md bg-red-50 p-3 text-sm text-red-700" data-testid="platform-error">{{ loadError }}</div>

    <div v-else-if="knobs.length === 0" class="mt-6 rounded-lg border border-dashed border-gray-200 bg-white py-12 text-center">
      <p class="text-sm text-gray-500">{{ t('admin.config.platform.empty') }}</p>
    </div>

    <!-- Grouped knob sections -->
    <div v-else class="mt-6">
      <!-- Secondary group tabs (filter) -->
      <div
        v-if="groupTabs.length > 2"
        class="flex flex-wrap gap-2 overflow-x-auto pb-1"
        role="tablist"
        aria-label="Knob groups"
      >
        <button
          v-for="g in groupTabs"
          :key="g.key"
          type="button"
          role="tab"
          :aria-selected="activeGroup === g.key"
          :data-testid="`platform-grouptab-${g.key}`"
          class="inline-flex items-center gap-1.5 whitespace-nowrap rounded-full px-3 py-1 text-xs font-medium transition"
          :class="activeGroup === g.key ? 'bg-primary-600 text-white' : 'bg-gray-100 text-gray-600 hover:bg-gray-200'"
          @click="activeGroup = g.key"
        >
          {{ g.label }}
          <span
            class="rounded-full px-1.5 text-[10px] font-semibold"
            :class="activeGroup === g.key ? 'bg-white/20 text-white' : 'bg-white text-gray-500'"
          >{{ g.count }}</span>
          <span v-if="g.overridden > 0" class="h-1.5 w-1.5 rounded-full" :class="activeGroup === g.key ? 'bg-amber-300' : 'bg-amber-500'" :title="t('admin.config.platform.overriddenCount', { n: g.overridden })"></span>
        </button>
      </div>

      <div class="mt-5 space-y-5">
      <section
        v-for="grp in visibleGroups"
        :key="grp.key"
        :data-testid="`platform-group-${grp.key}`"
        class="overflow-hidden rounded-lg border border-gray-100 bg-white shadow-sm"
      >
        <header class="flex items-center justify-between gap-3 border-b border-gray-100 bg-gray-50/70 px-4 py-2.5">
          <div class="flex items-center gap-2">
            <svg class="h-4 w-4 text-gray-400" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true"><path d="M3 4.25A2.25 2.25 0 0 1 5.25 2h9.5A2.25 2.25 0 0 1 17 4.25v11.5A2.25 2.25 0 0 1 14.75 18h-9.5A2.25 2.25 0 0 1 3 15.75V4.25Zm3 .5a.75.75 0 0 0 0 1.5h8a.75.75 0 0 0 0-1.5H6Zm0 3.5a.75.75 0 0 0 0 1.5h8a.75.75 0 0 0 0-1.5H6Zm0 3.5a.75.75 0 0 0 0 1.5h5a.75.75 0 0 0 0-1.5H6Z" /></svg>
            <h3 class="text-sm font-semibold text-gray-800">{{ groupLabel(grp.key) }}</h3>
            <span class="text-xs text-gray-400">{{ grp.knobs.length }}</span>
          </div>
          <span
            v-if="grp.overridden > 0"
            class="inline-flex items-center gap-1 text-xs font-medium text-amber-600"
          >
            <span class="h-1.5 w-1.5 rounded-full bg-amber-500"></span>
            {{ t('admin.config.platform.overriddenCount', { n: grp.overridden }) }}
          </span>
        </header>
        <ul role="list" class="divide-y divide-gray-50">
          <li
            v-for="k in grp.knobs"
            :key="k.key"
            :data-testid="`platform-row-${k.key}`"
            class="group flex items-center gap-4 px-4 py-3 hover:bg-gray-50/70"
          >
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <span class="truncate font-mono text-xs text-gray-900">{{ k.key }}</span>
                <span class="shrink-0 rounded bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wide text-gray-500">{{ k.type }}</span>
              </div>
              <p v-if="k.impact" class="mt-0.5 truncate text-xs text-gray-400">{{ k.impact }}</p>
            </div>
            <div class="hidden min-w-0 shrink-0 sm:block sm:w-44 text-right">
              <code v-if="k.secret" class="text-xs italic text-gray-400">{{ t('admin.config.platform.secretHidden') }}</code>
              <code v-else class="block truncate text-xs text-gray-600" :title="displayValue(k.value)">{{ displayValue(k.value) }}</code>
            </div>
            <div class="flex shrink-0 items-center gap-1.5" :title="originLabel(k.origin)">
              <span class="h-1.5 w-1.5 rounded-full" :class="k.origin === 'override' ? 'bg-amber-500' : 'bg-gray-300'"></span>
              <span class="hidden text-xs md:inline" :class="k.origin === 'override' ? 'font-medium text-amber-700' : 'text-gray-400'">{{ originLabel(k.origin) }}</span>
            </div>
            <button
              type="button"
              :data-testid="`platform-edit-${k.key}`"
              class="shrink-0 rounded-md border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 opacity-0 transition hover:bg-gray-50 focus:opacity-100 group-hover:opacity-100"
              @click="openEditor(k)"
            >{{ t('common.edit') }}</button>
          </li>
        </ul>
      </section>
      </div>
    </div>

    <!-- Override drawer -->
    <SlideOverDrawer
      :open="!!editing"
      :title="editing?.key || ''"
      :subtitle="editing?.impact || t('admin.config.platform.drawerHint')"
      @close="closeEditor"
    >
      <div v-if="editing" class="space-y-5">
        <div class="rounded-lg bg-gray-50 p-3">
          <span class="block text-[10px] font-semibold uppercase tracking-wide text-gray-500">{{ t('admin.config.platform.currentValue') }}</span>
          <code class="mt-1 block break-all text-xs text-gray-700">{{ editing.secret ? t('admin.config.platform.secretHidden') : displayValue(editing.value) }}</code>
          <p class="mt-1.5 flex items-center gap-1.5 text-xs">
            <span class="h-1.5 w-1.5 rounded-full" :class="editing.origin === 'override' ? 'bg-amber-500' : 'bg-gray-300'"></span>
            <span :class="editing.origin === 'override' ? 'text-amber-600' : 'text-gray-400'">
              {{ editing.origin === 'override' ? t('admin.config.platform.isOverride') : t('admin.config.platform.isInherited') }}
            </span>
          </p>
        </div>

        <JsonFieldEditor
          v-if="editing.type === 'json'"
          v-model="draftValue"
          field-id="knob-value-json"
          :label="t('admin.config.platform.newValue')"
          :hint="t('admin.config.jsonHint')"
          :rows="8"
          @validity="jsonValid = $event"
        />
        <div v-else>
          <label :for="`knob-value-${editing.key}`" class="block text-sm font-medium text-gray-700">{{ t('admin.config.platform.newValue') }}</label>
          <select
            v-if="editing.type === 'bool'"
            :id="`knob-value-${editing.key}`"
            v-model="draftValue"
            data-testid="platform-draft-bool"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
          >
            <option value="true">true</option>
            <option value="false">false</option>
          </select>
          <input
            v-else-if="editing.type === 'int' || editing.type === 'float'"
            :id="`knob-value-${editing.key}`"
            v-model="draftValue"
            type="number"
            :step="editing.type === 'float' ? 'any' : '1'"
            data-testid="platform-draft-number"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
          />
          <input
            v-else
            :id="`knob-value-${editing.key}`"
            v-model="draftValue"
            type="text"
            data-testid="platform-draft-text"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
          />
        </div>

        <div v-if="actionError" class="rounded-md bg-red-50 p-3 text-sm text-red-700" data-testid="platform-action-error">{{ actionError }}</div>
      </div>

      <template #footer>
        <div v-if="editing" class="flex items-center justify-between gap-2">
          <button
            type="button"
            data-testid="platform-clear"
            class="rounded-md border border-gray-300 bg-white px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-40"
            :disabled="editing.origin !== 'override' || saving"
            :title="editing.origin !== 'override' ? t('admin.config.platform.nothingToClear') : t('admin.config.platform.clearHint')"
            @click="doClear"
          >{{ t('admin.config.platform.clear') }}</button>
          <div class="flex gap-2">
            <button type="button" class="rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50" @click="closeEditor">{{ t('common.cancel') }}</button>
            <button
              type="button"
              data-testid="platform-save"
              class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 disabled:opacity-50"
              :disabled="saving || (editing.type === 'json' && !jsonValid)"
              @click="doSave"
            >{{ saving ? t('common.saving') : t('admin.config.platform.setOverride') }}</button>
          </div>
        </div>
      </template>
    </SlideOverDrawer>
  </div>
</template>

<script setup lang="ts">
import { requestChangeReason } from '@/composables/useChangeReason'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { configApi, type PlatformKnob, type PlatformConfig } from '@/services/configApi'
import SlideOverDrawer from '@/features/admin/components/SlideOverDrawer.vue'
import JsonFieldEditor from '@/features/admin/components/JsonFieldEditor.vue'

const { t } = useI18n()

const loading = ref(true)
const loadError = ref('')
const knobs = ref<PlatformKnob[]>([])
const baseline = ref<PlatformConfig | null>(null)

const activeGroup = ref<string>('all')

const editing = ref<PlatformKnob | null>(null)
const draftValue = ref('')
const jsonValid = ref(true)
const saving = ref(false)
const actionError = ref('')

const overriddenCount = computed(() => knobs.value.filter(k => k.origin === 'override').length)

const groupedKnobs = computed(() => {
  const order = ['financial', 'legal_regulatory', 'operations', 'identity_access', 'branding_communication', 'approvals']
  const byGroup = new Map<string, PlatformKnob[]>()
  for (const k of knobs.value) {
    const g = k.group || 'other'
    if (!byGroup.has(g)) byGroup.set(g, [])
    byGroup.get(g)!.push(k)
  }
  const keys = Array.from(byGroup.keys()).sort((a, b) => {
    const ia = order.indexOf(a), ib = order.indexOf(b)
    return (ia === -1 ? 99 : ia) - (ib === -1 ? 99 : ib) || a.localeCompare(b)
  })
  return keys.map(key => {
    const ks = byGroup.get(key)!
    return { key, knobs: ks, overridden: ks.filter(k => k.origin === 'override').length }
  })
})

const groupTabs = computed(() => [
  { key: 'all', label: t('admin.config.platform.allGroups'), count: knobs.value.length, overridden: overriddenCount.value },
  ...groupedKnobs.value.map(g => ({ key: g.key, label: groupLabel(g.key), count: g.knobs.length, overridden: g.overridden })),
])

const visibleGroups = computed(() =>
  activeGroup.value === 'all'
    ? groupedKnobs.value
    : groupedKnobs.value.filter(g => g.key === activeGroup.value)
)

const baselineLabel = computed(() => {
  const v = baseline.value?.baselineVersion
  return typeof v === 'number' ? t('admin.config.platform.baselineVersion', { v }) : ''
})
const baselineMismatch = computed(() => baseline.value?.baselineMatchesRecorded === false)

function groupLabel(g: string): string {
  const key = `admin.config.platform.groups.${g}`
  const label = t(key)
  return label === key ? g.charAt(0).toUpperCase() + g.slice(1).replace(/_/g, ' ') : label
}

function displayValue(v: unknown): string {
  if (v === null || v === undefined) return '—'
  if (typeof v === 'string') return v
  try {
    return JSON.stringify(v)
  } catch {
    return String(v)
  }
}

function originLabel(origin: PlatformKnob['origin']): string {
  return origin === 'override' ? t('admin.config.platform.originOverride') : t('admin.config.platform.originInherited')
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const cfg = await configApi.getPlatform()
    baseline.value = cfg
    knobs.value = cfg.knobs
    // Default to the first populated group so the view opens compact (one group, not all stacked).
    // Keep an existing explicit selection if it's still valid after a refresh.
    const keys = groupedKnobs.value.map(g => g.key)
    if (activeGroup.value !== 'all' && !keys.includes(activeGroup.value)) {
      activeGroup.value = keys[0] ?? 'all'
    } else if (activeGroup.value === 'all' && keys.length > 1) {
      activeGroup.value = keys[0]
    }
  } catch (err) {
    loadError.value = (err as Error).message || t('admin.config.platform.loadFailed')
  } finally {
    loading.value = false
  }
}

function openEditor(k: PlatformKnob) {
  editing.value = k
  actionError.value = ''
  jsonValid.value = true
  if (k.secret) {
    draftValue.value = ''
  } else if (k.type === 'json') {
    draftValue.value = k.value === null || k.value === undefined ? '' : JSON.stringify(k.value, null, 2)
  } else if (k.type === 'bool') {
    draftValue.value = k.value ? 'true' : 'false'
  } else {
    draftValue.value = k.value === null || k.value === undefined ? '' : String(k.value)
  }
}

function closeEditor() {
  editing.value = null
}

/** Coerce the draft string into the typed JSON value the API expects. Throws on malformed JSON. */
function coerceDraft(): unknown {
  const k = editing.value!
  switch (k.type) {
    case 'bool':
      return draftValue.value === 'true'
    case 'int':
      return parseInt(draftValue.value, 10)
    case 'float':
      return Number(draftValue.value)
    case 'json':
      return JSON.parse(draftValue.value)
    default:
      return draftValue.value
  }
}

async function doSave() {
  const k = editing.value
  if (!k) return
  saving.value = true
  actionError.value = ''
  try {
    let value: unknown
    try {
      value = coerceDraft()
    } catch {
      actionError.value = t('admin.config.invalidJson')
      saving.value = false
      return
    }
    if ((k.type === 'int' || k.type === 'float') && Number.isNaN(value as number)) {
      actionError.value = t('admin.config.invalidNumber')
      saving.value = false
      return
    }
    const reason = await requestChangeReason({
      kind: 'save',
      summary: t('changeReason.summary.platformSet', { key: k.key }),
    })
    if (!reason) {
      saving.value = false
      return
    }
    await configApi.setPlatformOverride(k.key, value, reason)
    closeEditor()
    await load()
  } catch (err) {
    actionError.value = (err as Error).message || t('admin.config.platform.saveFailed')
  } finally {
    saving.value = false
  }
}

async function doClear() {
  const k = editing.value
  if (!k) return
  const reason = await requestChangeReason({
    kind: 'reset',
    summary: t('changeReason.summary.platformClear', { key: k.key }),
  })
  if (!reason) return
  saving.value = true
  actionError.value = ''
  try {
    await configApi.clearPlatformOverride(k.key, reason)
    closeEditor()
    await load()
  } catch (err) {
    actionError.value = (err as Error).message || t('admin.config.platform.clearFailed')
  } finally {
    saving.value = false
  }
}

onMounted(load)
defineExpose({ load })
</script>
