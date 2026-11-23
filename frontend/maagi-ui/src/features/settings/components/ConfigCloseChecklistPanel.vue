<template>
  <section class="bg-white border border-gray-200 rounded-2xl shadow-sm" data-testid="cfg-close-checklist">
    <div class="px-5 py-4 border-b border-gray-100 flex items-center gap-3">
      <span class="w-9 h-9 rounded-xl bg-purple-50 text-purple-600 flex items-center justify-center flex-shrink-0">
        <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path d="M9 11l3 3 8-8" /><path d="M20 12v6a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h9" /></svg>
      </span>
      <div>
        <h3 class="text-[15px] font-semibold text-gray-900">{{ t('configuration.monthEndClose.title') }}</h3>
        <p class="text-xs text-gray-500">{{ t('configuration.monthEndClose.subtitle') }}</p>
      </div>
    </div>

    <div v-if="loading" class="py-10 text-center">
      <div class="animate-spin rounded-full h-7 w-7 border-b-2 border-primary-600 mx-auto"></div>
    </div>

    <div v-else class="px-5 py-4">
      <!-- Enable toggle -->
      <div class="flex items-start gap-3 pb-4 border-b border-gray-50">
        <button
          type="button"
          role="switch"
          :aria-checked="enabled"
          data-testid="cfg-close-enable"
          class="relative mt-0.5 w-10 h-6 rounded-full transition flex-shrink-0"
          :class="enabled ? 'bg-primary-600' : 'bg-gray-300'"
          @click="enabled = !enabled"
        >
          <span class="absolute top-0.5 left-0.5 w-5 h-5 bg-white rounded-full shadow transition" :class="enabled ? 'translate-x-4' : ''"></span>
        </button>
        <div>
          <div class="text-sm font-medium text-gray-900">{{ t('configuration.monthEndClose.enable') }}</div>
          <div class="text-xs text-gray-500">{{ t('configuration.monthEndClose.enableHelp') }}</div>
        </div>
      </div>

      <!-- Task subset -->
      <div v-if="enabled" class="pt-4">
        <p class="text-[11px] font-semibold uppercase tracking-wide text-gray-400 mb-1">{{ t('configuration.monthEndClose.included') }}</p>
        <label
          v-for="task in STANDARD"
          :key="task.key"
          class="flex items-center gap-3 py-2.5 border-b border-gray-50 last:border-0 cursor-pointer"
        >
          <input
            type="checkbox"
            :checked="selected.has(task.key)"
            :data-testid="`cfg-close-task-${task.key}`"
            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            @change="toggle(task.key)"
          />
          <span class="text-sm text-gray-900 flex-1">{{ t(`controlCenter.monthEndClose.tasks.${task.key}`, task.key) }}</span>
          <span v-if="task.auto" class="text-[11px] rounded bg-gray-100 text-gray-500 px-2 py-0.5 font-medium">{{ t('configuration.monthEndClose.autoBadge') }}</span>
        </label>
        <p class="text-xs text-gray-400 mt-3 leading-relaxed">{{ t('configuration.monthEndClose.mandatoryNote') }}</p>
      </div>
    </div>

    <div class="px-5 py-3 border-t border-gray-100 flex items-center justify-end gap-3">
      <span v-if="saved" class="text-sm text-green-600">{{ t('accountingSettings.saveSuccess', 'Saved') }}</span>
      <span v-if="error" class="text-sm text-red-600">{{ error }}</span>
      <button
        type="button"
        class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="saving || loading"
        data-testid="cfg-close-save"
        @click="save"
      >
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
        {{ saving ? t('accountingSettings.saving', 'Saving…') : t('accountingSettings.save', 'Save changes') }}
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { configApi } from '@/services/configApi'
import { apiClient } from '@/services/apiClient'

const { t } = useI18n()

// The month-end-close checklist config IS the `accounting.period_close.policy`
// registry knob — { enabled, task_keys }. Empty task_keys = all standard tasks.
const KNOB = 'accounting.period_close.policy'
// Fixed standard task set (reporting StandardCloseTasks). Auto tasks are
// backend-computed/mandatory; manual ones are completed by the agency.
const STANDARD = [
  { key: 'receipts_reconciled', auto: true },
  { key: 'statements_sent', auto: false },
  { key: 'payouts_prepared', auto: true },
  { key: 'exceptions_cleared', auto: true },
  { key: 'invoices_issued', auto: true },
]
const ALL_KEYS = STANDARD.map((s) => s.key)

const enabled = ref(true)
const selected = ref<Set<string>>(new Set(ALL_KEYS))
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

function toggle(key: string) {
  const s = new Set(selected.value)
  if (s.has(key)) s.delete(key)
  else s.add(key)
  selected.value = s
}

onMounted(async () => {
  try {
    const eff = await configApi.getEffective()
    const knob = eff.knobs.find((k) => k.key === KNOB)
    const v = (knob?.value ?? {}) as { enabled?: boolean; task_keys?: string[] }
    enabled.value = v.enabled !== false
    const keys = Array.isArray(v.task_keys) ? v.task_keys.filter((k) => ALL_KEYS.includes(k)) : []
    selected.value = keys.length ? new Set(keys) : new Set(ALL_KEYS)
  } catch { /* defaults: enabled, all tasks */ } finally {
    loading.value = false
  }
})

async function save() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.closeChecklist'),
  })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    const sel = ALL_KEYS.filter((k) => selected.value.has(k))
    // All selected → [] (the canonical "all standard tasks" default).
    const task_keys = sel.length === ALL_KEYS.length ? [] : sel
    // This knob is managed by its dedicated endpoint, not the generic PATCH /config.
    await apiClient.patch('/settings/control-center-close', { enabled: enabled.value, task_keys, reason })
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
  } catch (e) {
    error.value = (e as Error)?.message || 'Failed to save'
  } finally {
    saving.value = false
  }
}
</script>
