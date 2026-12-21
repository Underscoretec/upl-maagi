<template>
  <section class="rounded-2xl border border-gray-200 bg-white shadow-sm" data-testid="cfg-deposit-custody-panel">
    <div class="border-b border-gray-100 px-5 py-4">
      <h3 class="text-[15px] font-semibold text-gray-900">{{ t('leases.depositCustodySettings.title') }}</h3>
      <p class="text-xs text-gray-500">{{ t('leases.depositCustodySettings.subtitle') }}</p>
    </div>

    <div v-if="loading" class="py-8 text-center"><div class="mx-auto h-6 w-6 animate-spin rounded-full border-b-2 border-primary-600"></div></div>

    <fieldset v-else class="px-5 py-4">
      <legend class="sr-only">{{ t('leases.depositCustodySettings.title') }}</legend>
      <div class="space-y-2">
        <label
          v-for="c in CUSTODIES"
          :key="c"
          class="flex cursor-pointer items-start gap-3 rounded-xl border p-3"
          :class="custody === c ? 'border-primary-600 bg-primary-50' : 'border-gray-200 hover:bg-gray-50'"
        >
          <input v-model="custody" type="radio" name="deposit-custody-default" :value="c" class="mt-0.5 h-4 w-4 text-primary-600 focus:ring-primary-500" :data-testid="`cfg-deposit-custody-${c}`" />
          <span>
            <span class="block text-sm font-medium text-gray-900">{{ t(`leases.wizard.basicInfo.depositCustodyOptions.${c}`) }}</span>
            <span class="block text-xs text-gray-500">{{ t(`leases.depositCustodySettings.help.${c}`) }}</span>
          </span>
        </label>
      </div>
      <p v-if="fromCountry && !isDirty" class="mt-3 text-xs text-gray-500" data-testid="cfg-deposit-custody-country">
        {{ t('leases.depositCustodySettings.fromCountry') }}
      </p>
    </fieldset>

    <div class="flex items-center justify-end gap-3 border-t border-gray-100 px-5 py-3">
      <span v-if="saved" class="text-sm text-green-600" data-testid="cfg-deposit-custody-saved">{{ t('leases.depositCustodySettings.saved') }}</span>
      <span v-if="error" class="text-sm text-red-600" role="alert" data-testid="cfg-deposit-custody-error">{{ error }}</span>
      <button
        type="button"
        class="rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="saving || loading || !isDirty"
        data-testid="cfg-deposit-custody-save"
        @click="save"
      >{{ saving ? t('leases.depositCustodySettings.saving') : t('leases.depositCustodySettings.save') }}</button>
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

const KEY = 'leasing.deposit_custody_default'
const CUSTODIES = ['held_by_owner', 'held_by_agency'] as const
type Custody = (typeof CUSTODIES)[number]

const custody = ref<Custody>('held_by_agency')
const loaded = ref<Custody>('held_by_agency')
const fromCountry = ref(false)
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

const isDirty = computed(() => custody.value !== loaded.value)

async function load() {
  try {
    const eff = await configApi.getEffective()
    const knob = eff.knobs.find((k) => k.key === KEY)
    const c: Custody = knob?.value === 'held_by_owner' ? 'held_by_owner' : 'held_by_agency'
    custody.value = c
    loaded.value = c
    fromCountry.value = knob?.level === 'country'
  } catch {
    error.value = t('leases.depositCustodySettings.loadError')
  } finally {
    loading.value = false
  }
}
onMounted(load)

async function save() {
  const reason = await requestChangeReason({ kind: 'save', summary: t('leases.depositCustodySettings.changeSummary') })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    await configApi.setKnob(KEY, custody.value, reason)
    loaded.value = custody.value
    fromCountry.value = false
    saved.value = true
    emit('saved')
    setTimeout(() => { saved.value = false }, 3000)
  } catch {
    error.value = t('leases.depositCustodySettings.saveError')
  } finally {
    saving.value = false
  }
}
</script>
