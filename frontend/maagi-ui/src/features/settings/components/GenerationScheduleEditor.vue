<template>
  <section class="bg-white border border-gray-200 rounded-2xl shadow-sm px-4 py-5 sm:p-6">
    <h3 class="text-lg font-medium text-gray-900">{{ t('generationSchedule.title') }}</h3>
    <p class="mt-1 text-sm text-gray-500 max-w-3xl">{{ t('generationSchedule.subtitle') }}</p>

    <div class="mt-5 grid grid-cols-1 gap-6 md:grid-cols-2">
      <!-- Renter -->
      <div class="border border-gray-200 rounded-lg p-4">
        <h3 class="text-sm font-semibold text-gray-900">{{ t('generationSchedule.renter.title') }}</h3>
        <p class="mt-1 text-xs text-gray-500">{{ t('generationSchedule.renter.help') }}</p>
        <div class="mt-3 space-y-3">
          <div>
            <label :for="'gs-renter-mode'" class="block text-sm font-medium text-gray-700">
              {{ t('generationSchedule.mode.label') }}
            </label>
            <select
              id="gs-renter-mode"
              v-model="renter.mode"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            >
              <option value="absolute">{{ t('generationSchedule.mode.absolute') }}</option>
              <option value="relative">{{ t('generationSchedule.mode.relative') }}</option>
            </select>
          </div>
          <div v-if="renter.mode === 'absolute'">
            <label :for="'gs-renter-day'" class="block text-sm font-medium text-gray-700">
              {{ t('generationSchedule.absoluteDay.label') }}
            </label>
            <input
              id="gs-renter-day"
              v-model.number="renter.absoluteDay"
              type="number"
              min="1"
              max="28"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            />
            <p class="mt-1 text-xs text-gray-500">{{ t('generationSchedule.absoluteDay.help') }}</p>
          </div>
          <div v-else>
            <label :for="'gs-renter-lead'" class="block text-sm font-medium text-gray-700">
              {{ t('generationSchedule.leadDays.label') }}
            </label>
            <input
              id="gs-renter-lead"
              v-model.number="renter.leadDays"
              type="number"
              min="0"
              max="90"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            />
            <p class="mt-1 text-xs text-gray-500">{{ t('generationSchedule.leadDays.help') }}</p>
          </div>
        </div>
      </div>

      <!-- Owner -->
      <div class="border border-gray-200 rounded-lg p-4">
        <h3 class="text-sm font-semibold text-gray-900">{{ t('generationSchedule.owner.title') }}</h3>
        <p class="mt-1 text-xs text-gray-500">{{ t('generationSchedule.owner.help') }}</p>
        <div class="mt-3 space-y-3">
          <div>
            <label :for="'gs-owner-mode'" class="block text-sm font-medium text-gray-700">
              {{ t('generationSchedule.mode.label') }}
            </label>
            <select
              id="gs-owner-mode"
              v-model="owner.mode"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            >
              <option value="absolute">{{ t('generationSchedule.mode.absolute') }}</option>
              <option value="relative">{{ t('generationSchedule.mode.relative') }}</option>
            </select>
          </div>
          <div v-if="owner.mode === 'absolute'">
            <label :for="'gs-owner-day'" class="block text-sm font-medium text-gray-700">
              {{ t('generationSchedule.absoluteDay.label') }}
            </label>
            <input
              id="gs-owner-day"
              v-model.number="owner.absoluteDay"
              type="number"
              min="1"
              max="28"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            />
            <p class="mt-1 text-xs text-gray-500">{{ t('generationSchedule.absoluteDay.help') }}</p>
          </div>
          <div v-else>
            <label :for="'gs-owner-lead'" class="block text-sm font-medium text-gray-700">
              {{ t('generationSchedule.leadDays.label') }}
            </label>
            <input
              id="gs-owner-lead"
              v-model.number="owner.leadDays"
              type="number"
              min="0"
              max="90"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            />
            <p class="mt-1 text-xs text-gray-500">{{ t('generationSchedule.leadDays.help') }}</p>
          </div>
        </div>
      </div>
    </div>

    <div class="mt-5 flex items-center gap-3">
      <button
        type="button"
        :disabled="saving"
        class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
        @click="handleSave"
      >
        {{ saving ? t('generationSchedule.saving') : t('generationSchedule.save') }}
      </button>
      <span v-if="errorMessage" class="text-sm text-red-600">{{ errorMessage }}</span>
    </div>

    <!-- Force run: idempotent generation for a chosen period (all renters). -->
    <div class="mt-6 border-t border-gray-100 pt-5">
      <h3 class="text-sm font-semibold text-gray-900">{{ t('generationSchedule.forceRun.title') }}</h3>
      <p class="mt-1 text-xs text-gray-500">{{ t('generationSchedule.forceRun.help') }}</p>
      <div class="mt-3 flex flex-wrap items-end gap-3">
        <div>
          <label for="gs-run-period" class="block text-sm font-medium text-gray-700">
            {{ t('generationSchedule.forceRun.period') }}
          </label>
          <input
            id="gs-run-period"
            v-model="runPeriod"
            type="month"
            class="mt-1 block rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
          />
        </div>
        <button
          type="button"
          :disabled="running || !runPeriod"
          class="inline-flex justify-center rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 shadow-sm hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
          @click="handleRun"
        >
          {{ running ? t('generationSchedule.forceRun.running') : t('generationSchedule.forceRun.run') }}
        </button>
        <span v-if="runResult" class="text-sm text-green-700">
          {{ t('generationSchedule.forceRun.result', { generated: runResult.generated, skipped: runResult.skipped }) }}
        </span>
        <span v-if="runError" class="text-sm text-red-600">{{ runError }}</span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import {
  generationScheduleApi,
  type GenerationSchedule,
  type InvoiceRunResult,
} from '@/services/generationScheduleApi'
import { MAAGIApiError } from '@/services/apiClient'

const { t } = useI18n()
const emit = defineEmits<{ (e: 'saved'): void }>()

// Sensible defaults mirror the backend L0 (renter day 25, owner day 28).
const renter = reactive<GenerationSchedule>({ mode: 'absolute', absoluteDay: 25, leadDays: 14 })
const owner = reactive<GenerationSchedule>({ mode: 'absolute', absoluteDay: 28, leadDays: 14 })
const saving = ref(false)
const errorMessage = ref('')

function applyLoaded(target: GenerationSchedule, loaded: GenerationSchedule) {
  target.mode = loaded.mode
  if (loaded.absoluteDay != null) target.absoluteDay = loaded.absoluteDay
  if (loaded.leadDays != null) target.leadDays = loaded.leadDays
}

async function load() {
  try {
    const current = await generationScheduleApi.get()
    applyLoaded(renter, current.renter)
    applyLoaded(owner, current.owner)
  } catch {
    // Keep defaults — the backend applies the same L0 defaults for new tenants.
  }
}

// Strip the field irrelevant to the chosen mode so the payload is clean.
function forSave(s: GenerationSchedule): GenerationSchedule {
  return s.mode === 'absolute'
    ? { mode: 'absolute', absoluteDay: s.absoluteDay }
    : { mode: 'relative', leadDays: s.leadDays }
}

async function handleSave() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.generationSchedules'),
  })
  if (!reason) return
  saving.value = true
  errorMessage.value = ''
  try {
    const updated = await generationScheduleApi.update({
      renter: forSave(renter),
      owner: forSave(owner),
    }, reason)
    applyLoaded(renter, updated.renter)
    applyLoaded(owner, updated.owner)
    emit('saved')
  } catch (err) {
    const code = err instanceof MAAGIApiError ? err.code : undefined
    const i18nKey = code ? `generationSchedule.errors.${code}` : undefined
    const localized = i18nKey ? t(i18nKey) : undefined
    errorMessage.value =
      localized && localized !== i18nKey ? localized : t('generationSchedule.saveError')
    setTimeout(() => {
      errorMessage.value = ''
    }, 4000)
  } finally {
    saving.value = false
  }
}

// ── Force run (idempotent generation for a chosen period, all renters) ──────────
const runPeriod = ref(defaultMonth())
const running = ref(false)
const runResult = ref<InvoiceRunResult | null>(null)
const runError = ref('')

function defaultMonth(): string {
  const d = new Date()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  return `${d.getFullYear()}-${m}`
}

async function handleRun() {
  running.value = true
  runError.value = ''
  runResult.value = null
  try {
    runResult.value = await generationScheduleApi.run(runPeriod.value)
    emit('saved')
  } catch (err) {
    const code = err instanceof MAAGIApiError ? err.code : undefined
    const i18nKey = code ? `generationSchedule.errors.${code}` : undefined
    const localized = i18nKey ? t(i18nKey) : undefined
    runError.value =
      localized && localized !== i18nKey ? localized : t('generationSchedule.forceRun.error')
  } finally {
    running.value = false
  }
}

onMounted(load)
</script>
