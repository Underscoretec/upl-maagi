<template>
  <section class="rounded-2xl border border-gray-200 bg-white shadow-sm" data-testid="cfg-approvals-panel">
    <div class="border-b border-gray-100 px-5 py-4">
      <h3 class="text-[15px] font-semibold text-gray-900">{{ t('leaseApprovals.settings.title') }}</h3>
      <p class="text-xs text-gray-500">{{ t('leaseApprovals.settings.subtitle') }}</p>
    </div>

    <div v-if="loading" class="py-8 text-center"><div class="mx-auto h-6 w-6 animate-spin rounded-full border-b-2 border-primary-600"></div></div>

    <fieldset v-else class="px-5 py-4">
      <legend class="mb-2 text-sm font-medium text-gray-700">{{ t('leaseApprovals.settings.leaseTerms') }}</legend>
      <div class="space-y-2">
        <label
          v-for="m in MODES"
          :key="m"
          class="flex cursor-pointer items-start gap-3 rounded-xl border p-3"
          :class="mode === m ? 'border-primary-600 bg-primary-50' : 'border-gray-200 hover:bg-gray-50'"
        >
          <input v-model="mode" type="radio" name="lease-terms-approval-mode" :value="m" class="mt-0.5 h-4 w-4 text-primary-600 focus:ring-primary-500" :data-testid="`cfg-approvals-mode-${m}`" />
          <span>
            <span class="block text-sm font-medium text-gray-900">{{ t(`leaseApprovals.settings.modes.${m}`) }}</span>
            <span class="block text-xs text-gray-500">{{ t(`leaseApprovals.settings.help.${m}`) }}</span>
          </span>
        </label>
      </div>
    </fieldset>

    <div class="flex items-center justify-end gap-3 border-t border-gray-100 px-5 py-3">
      <span v-if="saved" class="text-sm text-green-600" data-testid="cfg-approvals-saved">{{ t('leaseApprovals.settings.saved') }}</span>
      <span v-if="error" class="text-sm text-red-600" role="alert" data-testid="cfg-approvals-error">{{ error }}</span>
      <button
        type="button"
        class="rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="saving || loading || !isDirty"
        data-testid="cfg-approvals-save"
        @click="save"
      >{{ saving ? t('leaseApprovals.settings.saving') : t('leaseApprovals.settings.save') }}</button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { configApi } from '@/services/configApi'

const emit = defineEmits<{ (e: 'saved'): void }>()
const { t } = useI18n()

const KEY = 'approvals.lease_terms.mode'
const MODES = ['any_change', 'off'] as const
type Mode = (typeof MODES)[number]

const mode = ref<Mode>('any_change')
const loaded = ref<Mode>('any_change')
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

const isDirty = computed(() => mode.value !== loaded.value)

async function load() {
  try {
    const eff = await configApi.getEffective()
    const v = eff.knobs.find((k) => k.key === KEY)?.value
    const m: Mode = v === 'off' ? 'off' : 'any_change'
    mode.value = m
    loaded.value = m
  } catch {
    error.value = t('leaseApprovals.settings.loadError')
  } finally {
    loading.value = false
  }
}
onMounted(load)

async function save() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('leaseApprovals.settings.changeSummary'),
  })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    await configApi.setKnob(KEY, mode.value, reason)
    loaded.value = mode.value
    saved.value = true
    emit('saved')
    setTimeout(() => { saved.value = false }, 3000)
  } catch (e) {
    error.value = (e as Error)?.message || t('leaseApprovals.settings.saveError')
  } finally {
    saving.value = false
  }
}
</script>
