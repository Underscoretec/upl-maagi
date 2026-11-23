<template>
  <div data-testid="country-profiles-panel">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h2 class="text-lg font-semibold text-gray-900">{{ t('admin.config.country.title') }}</h2>
        <p class="mt-1 max-w-3xl text-sm text-gray-500">{{ t('admin.config.country.subtitle') }}</p>
      </div>
      <button
        type="button"
        data-testid="country-refresh"
        class="shrink-0 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
        :disabled="loadingList"
        @click="loadList"
      >{{ t('common.refresh') }}</button>
    </div>

    <!-- Loading skeleton -->
    <div v-if="loadingList" class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-[18rem_1fr]" data-testid="country-loading">
      <div class="animate-pulse space-y-2 rounded-lg border border-gray-100 bg-white p-4 shadow-sm">
        <div v-for="n in 5" :key="n" class="h-8 rounded bg-gray-100"></div>
      </div>
      <div class="animate-pulse rounded-lg border border-gray-100 bg-white p-6 shadow-sm">
        <div class="h-5 w-32 rounded bg-gray-200"></div>
        <div class="mt-4 grid grid-cols-2 gap-4 md:grid-cols-4">
          <div v-for="n in 4" :key="n" class="h-10 rounded bg-gray-100"></div>
        </div>
      </div>
    </div>

    <div v-else-if="listError" class="mt-6 rounded-md bg-red-50 p-3 text-sm text-red-700" data-testid="country-list-error">{{ listError }}</div>

    <div v-else class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-[18rem_1fr]">
      <!-- Country list -->
      <nav class="self-start overflow-hidden rounded-lg border border-gray-100 bg-white shadow-sm" aria-label="Countries">
        <p v-if="editablePacks.length === 0" class="px-4 py-3 text-sm text-gray-500">{{ t('admin.config.country.noneEditable') }}</p>
        <button
          v-for="p in editablePacks"
          :key="p.profileId"
          type="button"
          :data-testid="`country-item-${p.profileId}`"
          class="flex w-full items-center gap-3 border-b border-gray-50 px-4 py-3 text-left last:border-0 hover:bg-gray-50 focus:bg-gray-50 focus:outline-none"
          :class="selectedCode === p.profileId ? 'bg-primary-50 ring-1 ring-inset ring-primary-200' : ''"
          @click="select(p.profileId)"
        >
          <span
            class="flex h-8 w-8 shrink-0 items-center justify-center rounded-md text-lg leading-none"
            :class="selectedCode === p.profileId ? 'bg-primary-100' : 'bg-gray-100'"
            aria-hidden="true"
          >{{ countryFlag(p.profileId) || p.profileId.slice(0, 2).toUpperCase() }}</span>
          <span class="min-w-0 flex-1">
            <span class="flex items-center justify-between gap-2">
              <span class="truncate text-sm font-medium text-gray-900">{{ displayCountryName(p.profileId) }}</span>
              <span class="shrink-0 font-mono text-[10px] uppercase tracking-wide text-gray-400">{{ p.profileId }}</span>
            </span>
            <span class="mt-1 flex flex-wrap gap-1">
              <span
                v-for="s in p.sets"
                :key="s"
                class="inline-flex items-center rounded bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wide text-gray-500"
              >{{ sectionLabel(s) }}</span>
              <span v-if="p.sets.length === 0" class="text-[10px] uppercase tracking-wide text-gray-300">{{ t('admin.config.country.noSections') }}</span>
            </span>
          </span>
        </button>

        <!-- Region bases (read-only in v1) -->
        <div v-if="regionPacks.length" class="border-t border-gray-100 bg-gray-50/60 px-4 py-2.5">
          <p class="text-[10px] font-semibold uppercase tracking-wide text-gray-400">{{ t('admin.config.country.regionBases') }}</p>
          <ul class="mt-1 space-y-0.5">
            <li v-for="r in regionPacks" :key="r.profileId" class="text-xs text-gray-500">
              {{ r.name }} <span class="text-gray-300">· {{ r.countries.join(', ') || '—' }}</span>
            </li>
          </ul>
        </div>
      </nav>

      <!-- Editor -->
      <section v-if="!selectedCode" class="flex min-h-[16rem] items-center justify-center rounded-lg border border-dashed border-gray-200 bg-white p-6 text-center text-sm text-gray-500 shadow-sm">
        {{ t('admin.config.country.selectPrompt') }}
      </section>

      <section v-else class="space-y-6" data-testid="country-editor">
        <div v-if="loadingRaw" class="animate-pulse rounded-lg border border-gray-100 bg-white p-6 shadow-sm">
          <div class="h-5 w-24 rounded bg-gray-200"></div>
          <div class="mt-4 grid grid-cols-2 gap-4 md:grid-cols-4"><div v-for="n in 4" :key="n" class="h-10 rounded bg-gray-100"></div></div>
        </div>
        <div v-else-if="rawError" class="rounded-lg bg-red-50 p-4 text-sm text-red-700 shadow-sm" data-testid="country-raw-error">{{ rawError }}</div>

        <template v-else-if="raw">
          <!-- Jurisdictional header (read-only in v1) -->
          <div class="rounded-lg border border-gray-100 bg-white px-5 py-4 shadow-sm">
            <div class="flex items-center justify-between gap-3">
              <div class="flex items-center gap-3">
                <span class="flex h-9 w-9 items-center justify-center rounded-md bg-gray-100 text-xl leading-none" aria-hidden="true">{{ countryFlag(raw.countryCode) || raw.countryCode.slice(0, 2).toUpperCase() }}</span>
                <div>
                  <h3 class="text-lg font-semibold leading-tight text-gray-900">{{ displayCountryName(raw.countryCode) }}</h3>
                  <p class="font-mono text-xs text-gray-400">{{ raw.countryCode }}</p>
                </div>
              </div>
              <span class="inline-flex items-center rounded-md bg-gray-100 px-2 py-0.5 text-xs font-medium text-gray-600">v{{ raw.version }}</span>
            </div>
            <dl class="mt-4 grid grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-4">
              <div v-for="field in jurisdictionalFields" :key="field.key">
                <dt class="text-[10px] font-semibold uppercase tracking-wide text-gray-400">{{ field.label }}</dt>
                <dd class="mt-0.5 text-sm text-gray-700">{{ field.value || '—' }}</dd>
              </div>
            </dl>
            <p class="mt-3 flex items-center gap-1.5 text-xs text-gray-400">
              <svg class="h-3.5 w-3.5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true"><path fill-rule="evenodd" d="M10 1a4.5 4.5 0 0 0-4.5 4.5V9H5a2 2 0 0 0-2 2v6a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-6a2 2 0 0 0-2-2h-.5V5.5A4.5 4.5 0 0 0 10 1Zm3 8V5.5a3 3 0 1 0-6 0V9h6Z" clip-rule="evenodd" /></svg>
              {{ t('admin.config.country.jurisdictionalReadonly') }}
            </p>
          </div>

          <!-- Section cards -->
          <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
            <div
              v-for="section in SECTIONS"
              :key="section"
              :data-testid="`country-section-${section}`"
              class="flex flex-col overflow-hidden rounded-lg border border-gray-100 bg-white shadow-sm"
            >
              <div class="flex items-center justify-between gap-2 border-b border-gray-100 px-4 py-3">
                <div class="flex items-center gap-2">
                  <span class="flex h-6 w-6 items-center justify-center rounded" :class="hasSection(section) ? 'bg-primary-50 text-primary-600' : 'bg-gray-100 text-gray-400'" v-html="sectionIcon(section)"></span>
                  <div>
                    <h4 class="text-sm font-semibold text-gray-900">{{ sectionLabel(section) }}</h4>
                    <p class="flex items-center gap-1 text-xs" :class="hasSection(section) ? 'text-emerald-600' : 'text-gray-400'">
                      <span class="h-1.5 w-1.5 rounded-full" :class="hasSection(section) ? 'bg-emerald-500' : 'bg-gray-300'"></span>
                      {{ hasSection(section) ? t('admin.config.country.set') : t('admin.config.country.inherits') }}
                    </p>
                  </div>
                </div>
                <button
                  type="button"
                  :data-testid="`country-edit-${section}`"
                  class="shrink-0 rounded-md border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 hover:bg-gray-50"
                  @click="openEditor(section)"
                >{{ hasSection(section) ? t('common.edit') : t('admin.config.country.setBtn') }}</button>
              </div>
              <pre class="max-h-48 flex-1 overflow-auto bg-gray-50/40 px-4 py-3 text-xs leading-relaxed text-gray-600">{{ sectionPreview(section) }}</pre>
            </div>
          </div>

          <!-- First-invoice simulator (L0→L1 preview for this country) -->
          <CountryFirstInvoiceSimulator :code="raw.countryCode" :currency="raw.currency" />

          <!-- Version history -->
          <div class="rounded-lg border border-gray-100 bg-white px-5 py-4 shadow-sm">
            <div class="flex items-start justify-between gap-4">
              <div>
                <h4 class="text-sm font-semibold text-gray-900">{{ t('admin.config.country.history') }}</h4>
                <p class="mt-0.5 text-xs text-gray-500">{{ t('admin.config.country.historyHint') }}</p>
              </div>
              <button
                type="button"
                class="shrink-0 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
                :disabled="loadingHistory"
                @click="loadHistory"
              >{{ t('common.refresh') }}</button>
            </div>
            <div v-if="loadingHistory" class="mt-4 animate-pulse space-y-2">
              <div v-for="n in 3" :key="n" class="h-10 rounded bg-gray-100"></div>
            </div>
            <div v-else-if="historyError" class="mt-4 rounded-md bg-red-50 p-3 text-sm text-red-700">{{ historyError }}</div>
            <p v-else-if="history.length === 0" class="mt-4 text-sm text-gray-500">{{ t('admin.config.country.noHistory') }}</p>
            <ol v-else role="list" class="mt-4 space-y-3 border-l border-gray-100 pl-4">
              <li v-for="(v, i) in history" :key="v.version" class="relative flex items-center justify-between gap-4">
                <span class="absolute -left-[1.3rem] h-2 w-2 rounded-full ring-2 ring-white" :class="i === 0 ? 'bg-primary-500' : 'bg-gray-300'"></span>
                <div class="min-w-0">
                  <div class="flex items-center gap-2">
                    <span class="text-sm font-medium text-gray-900">v{{ v.version }}</span>
                    <span :class="kindClass(v.changeKind)">{{ v.changeKind }}</span>
                    <span v-if="i === 0" class="inline-flex items-center rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-700">{{ t('admin.config.country.current') }}</span>
                  </div>
                  <p class="mt-0.5 truncate text-sm text-gray-600">
                    {{ v.reason || '—' }}
                    <span v-if="v.rolledBackFrom" class="text-gray-400">({{ t('admin.config.country.fromVersion', { v: v.rolledBackFrom }) }})</span>
                  </p>
                  <p class="mt-0.5 text-xs text-gray-400">{{ formatDateTime(v.createdAt, locale) }}</p>
                </div>
                <button
                  type="button"
                  class="shrink-0 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
                  :disabled="i === 0 || rollingBack"
                  @click="confirmRollback(v.version)"
                >{{ t('admin.config.country.rollback') }}</button>
              </li>
            </ol>
          </div>
        </template>
      </section>
    </div>

    <!-- Section edit drawer -->
    <SlideOverDrawer
      :open="!!editingSection"
      :title="editingSection ? `${sectionLabel(editingSection)} — ${selectedCode}` : ''"
      :subtitle="editorMode === 'json' ? t('admin.config.country.drawerHint') : ''"
      :width-class="formEditable && editorMode === 'form' ? 'max-w-3xl' : 'max-w-lg'"
      @close="closeEditor"
    >
      <div v-if="editingSection" class="space-y-4">
        <!-- Form | JSON mode toggle (only for sections with a typed editor) -->
        <div v-if="formEditable" class="flex justify-end">
          <div class="inline-flex rounded-md border border-gray-200 bg-gray-50 p-0.5 text-xs font-medium" role="tablist" aria-label="Editor mode">
            <button
              type="button"
              data-testid="country-mode-form"
              class="rounded px-2.5 py-1"
              :class="editorMode === 'form' ? 'bg-white text-gray-900 shadow-sm' : 'text-gray-500 hover:text-gray-700'"
              @click="switchMode('form')"
            >{{ t('admin.config.country.editForm') }}</button>
            <button
              type="button"
              data-testid="country-mode-json"
              class="rounded px-2.5 py-1"
              :class="editorMode === 'json' ? 'bg-white text-gray-900 shadow-sm' : 'text-gray-500 hover:text-gray-700'"
              @click="switchMode('json')"
            >{{ t('admin.config.country.editJson') }}</button>
          </div>
        </div>

        <CountryDefaultsEditor
          v-if="formEditable && editorMode === 'form' && editingSection === 'defaults'"
          v-model="draftObj"
          data-testid="country-defaults-editor"
        />
        <CountryTaxEditor
          v-else-if="formEditable && editorMode === 'form' && editingSection === 'tax'"
          v-model="draftObj"
          data-testid="country-tax-editor"
        />
        <CountryWorkflowsEditor
          v-else-if="formEditable && editorMode === 'form' && editingSection === 'workflows'"
          v-model="draftObj"
          data-testid="country-workflows-editor"
        />
        <JsonFieldEditor
          v-else
          v-model="draftJson"
          field-id="country-section-json"
          :label="t('admin.config.country.sectionJson')"
          :hint="t('admin.config.country.wholeSectionReplace')"
          :rows="18"
          @validity="jsonValid = $event"
        />
        <div v-if="actionError" class="rounded-md bg-red-50 p-3 text-sm text-red-700" data-testid="country-action-error">{{ actionError }}</div>
      </div>

      <template #footer>
        <div v-if="editingSection" class="flex items-center justify-between gap-2">
          <button
            type="button"
            data-testid="country-clear"
            class="rounded-md border border-gray-300 bg-white px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-40"
            :disabled="!hasSection(editingSection) || saving"
            :title="!hasSection(editingSection) ? t('admin.config.country.nothingToClear') : t('admin.config.country.clearHint')"
            @click="doClear"
          >{{ t('admin.config.country.clearSection') }}</button>
          <div class="flex gap-2">
            <button type="button" class="rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50" @click="closeEditor">{{ t('common.cancel') }}</button>
            <button
              type="button"
              data-testid="country-save"
              class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 disabled:opacity-50"
              :disabled="saving || (editorMode === 'json' && !jsonValid)"
              @click="doSave"
            >{{ saving ? t('common.saving') : t('admin.config.country.saveSection') }}</button>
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
import {
  configApi,
  type CountryPackSummary,
  type RawCountryProfile,
  type CountryConfigVersion,
  type CountrySection,
  type ChangeKind,
} from '@/services/configApi'
import { formatDateTime } from '@/utils/date'
import SlideOverDrawer from '@/features/admin/components/SlideOverDrawer.vue'
import JsonFieldEditor from '@/features/admin/components/JsonFieldEditor.vue'
import CountryDefaultsEditor from '@/features/admin/components/CountryDefaultsEditor.vue'
import CountryTaxEditor from '@/features/admin/components/CountryTaxEditor.vue'
import CountryWorkflowsEditor from '@/features/admin/components/CountryWorkflowsEditor.vue'
import CountryFirstInvoiceSimulator from '@/features/admin/components/CountryFirstInvoiceSimulator.vue'
import { countryFlag, countryName } from '@/features/admin/utils/country'

const { t, locale } = useI18n()

/** Localized country name for a code, in the active UI locale. */
function displayCountryName(code: string): string {
  return countryName(code, locale.value)
}

const SECTIONS: CountrySection[] = ['defaults', 'workflows', 'ui_schemas', 'tax']

// Inline SVG paths (heroicons-style), kept tiny so the cards stay self-contained.
const SECTION_ICONS: Record<CountrySection, string> = {
  defaults: '<svg viewBox="0 0 20 20" fill="currentColor" class="h-4 w-4"><path d="M10 1a3 3 0 0 0-3 3v1H5.5A1.5 1.5 0 0 0 4 6.5v9A1.5 1.5 0 0 0 5.5 17h9a1.5 1.5 0 0 0 1.5-1.5v-9A1.5 1.5 0 0 0 14.5 5H13V4a3 3 0 0 0-3-3Zm1.5 4h-3V4a1.5 1.5 0 0 1 3 0v1Z"/></svg>',
  workflows: '<svg viewBox="0 0 20 20" fill="currentColor" class="h-4 w-4"><path d="M10 3.75a2 2 0 1 0-1.5 1.937V9H6a2 2 0 0 0-2 2v.313a2 2 0 1 0 1.5 0V11a.5.5 0 0 1 .5-.5h8a.5.5 0 0 1 .5.5v.313a2 2 0 1 0 1.5 0V11a2 2 0 0 0-2-2h-2.5V5.687A2 2 0 0 0 10 3.75Z"/></svg>',
  ui_schemas: '<svg viewBox="0 0 20 20" fill="currentColor" class="h-4 w-4"><path d="M3 5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v2H3V5Zm0 4h7v8H5a2 2 0 0 1-2-2V9Zm9 0h5v6a2 2 0 0 1-2 2h-3V9Z"/></svg>',
  tax: '<svg viewBox="0 0 20 20" fill="currentColor" class="h-4 w-4"><path fill-rule="evenodd" d="M4 2a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V4a2 2 0 0 0-2-2H4Zm9.03 4.47a.75.75 0 0 1 0 1.06l-6.5 6.5a.75.75 0 0 1-1.06-1.06l6.5-6.5a.75.75 0 0 1 1.06 0ZM7 7a1 1 0 1 1-2 0 1 1 0 0 1 2 0Zm6 7a1 1 0 1 0 0-2 1 1 0 0 0 0 2Z" clip-rule="evenodd"/></svg>',
}

const packs = ref<CountryPackSummary[]>([])
const loadingList = ref(true)
const listError = ref('')

const selectedCode = ref('')
const raw = ref<RawCountryProfile | null>(null)
const loadingRaw = ref(false)
const rawError = ref('')

const history = ref<CountryConfigVersion[]>([])
const loadingHistory = ref(false)
const historyError = ref('')

const editingSection = ref<CountrySection | null>(null)
const draftJson = ref('')
const jsonValid = ref(true)
// Sections with a typed field-level editor (the rest stay JSON-only).
const FORM_EDITABLE: CountrySection[] = ['defaults', 'tax', 'workflows']
const editorMode = ref<'form' | 'json'>('form')
const draftObj = ref<Record<string, unknown>>({})
const saving = ref(false)
const actionError = ref('')

const pendingVersion = ref<number | null>(null)
const rollingBack = ref(false)

/** A country-scoped row: List() maps those to profileId == the single country code. */
function isCountryRow(p: CountryPackSummary): boolean {
  return p.countries.length === 1 && p.countries[0] === p.profileId
}
const editablePacks = computed(() => packs.value.filter(isCountryRow))
const regionPacks = computed(() => packs.value.filter(p => !isCountryRow(p)))

const jurisdictionalFields = computed(() => [
  { key: 'region', label: t('admin.config.country.region'), value: raw.value?.region },
  { key: 'currency', label: t('admin.config.country.currency'), value: raw.value?.currency },
  { key: 'legal', label: t('admin.config.country.legalSystem'), value: raw.value?.legalSystem },
  { key: 'language', label: t('admin.config.country.language'), value: raw.value?.language },
])

function sectionLabel(s: string): string {
  const key = `admin.config.country.sections.${s}`
  const label = t(key)
  return label === key ? s : label
}

function sectionIcon(s: CountrySection): string {
  return SECTION_ICONS[s] || ''
}

function hasSection(section: CountrySection): boolean {
  const cfg = raw.value?.config ?? {}
  const v = cfg[section]
  return v !== undefined && v !== null
}

function sectionPreview(section: CountrySection): string {
  const cfg = raw.value?.config ?? {}
  const v = cfg[section]
  if (v === undefined || v === null) return t('admin.config.country.notSet')
  try {
    return JSON.stringify(v, null, 2)
  } catch {
    return String(v)
  }
}

function kindClass(kind: ChangeKind | string): string {
  const base = 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium'
  const map: Record<string, string> = {
    set: 'bg-blue-100 text-blue-700',
    rollback: 'bg-amber-100 text-amber-700',
    backfill: 'bg-gray-100 text-gray-600',
  }
  return `${base} ${map[kind] || 'bg-gray-100 text-gray-600'}`
}

async function loadList() {
  loadingList.value = true
  listError.value = ''
  try {
    packs.value = await configApi.listCountries()
  } catch (err) {
    listError.value = (err as Error).message || t('admin.config.country.loadFailed')
  } finally {
    loadingList.value = false
  }
}

async function select(code: string) {
  selectedCode.value = code
  await Promise.all([loadRaw(), loadHistory()])
}

async function loadRaw() {
  if (!selectedCode.value) return
  loadingRaw.value = true
  rawError.value = ''
  try {
    raw.value = await configApi.getCountryRaw(selectedCode.value)
  } catch (err) {
    rawError.value = (err as Error).message || t('admin.config.country.rawFailed')
    raw.value = null
  } finally {
    loadingRaw.value = false
  }
}

async function loadHistory() {
  if (!selectedCode.value) return
  loadingHistory.value = true
  historyError.value = ''
  try {
    history.value = await configApi.getCountryHistory(selectedCode.value)
  } catch (err) {
    historyError.value = (err as Error).message || t('admin.config.country.historyFailed')
  } finally {
    loadingHistory.value = false
  }
}

const formEditable = computed(() => editingSection.value !== null && FORM_EDITABLE.includes(editingSection.value))

function openEditor(section: CountrySection) {
  editingSection.value = section
  actionError.value = ''
  jsonValid.value = true
  const cfg = raw.value?.config ?? {}
  const v = cfg[section]
  const obj = v !== undefined && v !== null && typeof v === 'object' && !Array.isArray(v) ? (v as Record<string, unknown>) : {}
  // Deep clone so edits don't mutate the loaded profile until saved.
  draftObj.value = JSON.parse(JSON.stringify(obj))
  draftJson.value = v === undefined || v === null ? '{\n  \n}' : JSON.stringify(v, null, 2)
  editorMode.value = FORM_EDITABLE.includes(section) ? 'form' : 'json'
}

/** Switch the drawer between the field-level form and the raw-JSON editor, keeping the two in sync. */
function switchMode(mode: 'form' | 'json') {
  if (mode === editorMode.value) return
  actionError.value = ''
  if (mode === 'json') {
    // form → json: serialize the current form object.
    draftJson.value = JSON.stringify(draftObj.value ?? {}, null, 2)
    jsonValid.value = true
  } else {
    // json → form: parse the JSON; refuse the switch if it's not a valid object.
    try {
      const parsed = JSON.parse(draftJson.value)
      if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
        actionError.value = t('admin.config.country.mustBeObject')
        return
      }
      draftObj.value = parsed
    } catch {
      actionError.value = t('admin.config.invalidJson')
      return
    }
  }
  editorMode.value = mode
}

function closeEditor() {
  editingSection.value = null
}

async function doSave() {
  const section = editingSection.value
  if (!section || !selectedCode.value) return
  let value: unknown
  if (editorMode.value === 'form') {
    value = draftObj.value
  } else {
    try {
      value = JSON.parse(draftJson.value)
    } catch {
      actionError.value = t('admin.config.invalidJson')
      return
    }
  }
  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    actionError.value = t('admin.config.country.mustBeObject')
    return
  }
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.countrySet', { section, code: selectedCode.value }),
  })
  if (!reason) return
  saving.value = true
  actionError.value = ''
  try {
    await configApi.setCountrySection(selectedCode.value, section, value, reason)
    closeEditor()
    await Promise.all([loadRaw(), loadHistory()])
  } catch (err) {
    actionError.value = (err as Error).message || t('admin.config.country.saveFailed')
  } finally {
    saving.value = false
  }
}

async function doClear() {
  const section = editingSection.value
  if (!section || !selectedCode.value) return
  const reason = await requestChangeReason({
    kind: 'reset',
    summary: t('changeReason.summary.countryClear', { section, code: selectedCode.value }),
  })
  if (!reason) return
  saving.value = true
  actionError.value = ''
  try {
    await configApi.clearCountrySection(selectedCode.value, section, reason)
    closeEditor()
    await Promise.all([loadRaw(), loadHistory()])
  } catch (err) {
    actionError.value = (err as Error).message || t('admin.config.country.clearFailed')
  } finally {
    saving.value = false
  }
}

async function confirmRollback(version: number) {
  if (!selectedCode.value) return
  const reason = await requestChangeReason({
    kind: 'rollback',
    summary: t('changeReason.summary.countryRollback', { code: selectedCode.value, version }),
  })
  if (!reason) return
  await doRollback(version, reason)
}

async function doRollback(version: number, reason: string) {
  if (!selectedCode.value) return
  rollingBack.value = true
  try {
    await configApi.rollbackCountry(selectedCode.value, version, reason)
    await Promise.all([loadRaw(), loadHistory()])
  } catch (err) {
    historyError.value = (err as Error).message || t('admin.config.country.rollbackFailed')
  } finally {
    rollingBack.value = false
  }
}

onMounted(loadList)
defineExpose({ loadList })
</script>

<style scoped>
.modal-fade-enter-active,
.modal-fade-leave-active {
  transition: opacity 0.18s ease;
}
.modal-fade-enter-from,
.modal-fade-leave-to {
  opacity: 0;
}
@media (prefers-reduced-motion: reduce) {
  .modal-fade-enter-active,
  .modal-fade-leave-active {
    transition: none;
  }
}
</style>
