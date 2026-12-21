<!--
  PartyTitlesSettingsPanel — whether names of renters, owners and prospects
  start with their title (M., Mme…). Knob localization.party_titles: on by
  default, the country can set its own default, the agency can override it
  (and go back to the country's choice). Saved through the generic config
  write with a change reason; names on screen update right after.
-->
<template>
  <section class="bg-white border border-gray-200 rounded-2xl shadow-sm flex flex-col" data-testid="party-titles-settings">
    <div class="px-5 py-4 border-b border-gray-100">
      <h3 class="text-[15px] font-semibold text-gray-900">{{ t('configuration.partyTitles.title') }}</h3>
    </div>

    <div v-if="loading" class="py-8 text-center"><div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600 mx-auto"></div></div>

    <div v-else class="px-5 py-4">
      <div class="flex items-start gap-3">
        <button type="button" role="switch" :aria-checked="value" data-testid="party-titles-toggle"
          :aria-label="t('configuration.partyTitles.label')"
          class="relative mt-0.5 w-10 h-6 rounded-full transition flex-shrink-0 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
          :class="value ? 'bg-primary-600' : 'bg-gray-300'" @click="value = !value">
          <span class="absolute top-0.5 left-0.5 w-5 h-5 bg-white rounded-full shadow transition" :class="value ? 'translate-x-4' : ''"></span>
        </button>
        <div>
          <span class="block text-sm font-medium text-gray-900">{{ t('configuration.partyTitles.label') }}</span>
          <span class="block text-xs text-gray-500">{{ t('configuration.partyTitles.help') }}</span>
        </div>
      </div>
      <p v-if="fromCountry && !isDirty" class="mt-3 text-xs text-gray-500" data-testid="party-titles-country">
        {{ t('configuration.partyTitles.fromCountry') }}
      </p>
      <button v-if="hasOverride && !isDirty" type="button" data-testid="party-titles-reset"
        class="mt-3 text-sm font-medium text-primary-600 hover:text-primary-700 disabled:opacity-50"
        :disabled="saving" @click="reset">
        {{ t('configuration.partyTitles.reset') }}
      </button>
    </div>

    <div class="px-5 py-3 border-t border-gray-100 flex items-center justify-end gap-3">
      <span v-if="saved" class="text-sm text-green-600" data-testid="party-titles-saved">{{ t('configuration.saved') }}</span>
      <span v-if="error" class="text-sm text-red-600" role="alert" data-testid="party-titles-error">{{ error }}</span>
      <button type="button" data-testid="party-titles-save"
        class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="saving || loading || !isDirty" @click="save">
        {{ saving ? t('accountingSettings.saving', 'Saving…') : t('accountingSettings.save', 'Save changes') }}
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { PARTY_TITLES_KEY, refreshPartyTitles } from '@/composables/usePartyTitles'
import { configApi } from '@/services/configApi'

const { t } = useI18n()

const value = ref(true)
const loaded = ref(true)
const fromCountry = ref(false)
const hasOverride = ref(false)
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

const isDirty = computed(() => value.value !== loaded.value)

async function load(): Promise<void> {
  try {
    const eff = await configApi.getEffective()
    const knob = eff.knobs.find((k) => k.key === PARTY_TITLES_KEY)
    const v = knob?.value !== false
    value.value = v
    loaded.value = v
    fromCountry.value = knob?.level === 'country'
    hasOverride.value = knob?.origin === 'custom'
  } catch {
    error.value = t('configuration.partyTitles.loadError')
  } finally {
    loading.value = false
  }
}

async function write(next: boolean | null): Promise<void> {
  const reason = await requestChangeReason({ kind: 'save', summary: t('changeReason.summary.settings') })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    await configApi.setKnobs([{ key: PARTY_TITLES_KEY, value: next }], reason)
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
    await refreshPartyTitles()
    await load()
  } catch {
    error.value = t('configuration.partyTitles.saveError')
  } finally {
    saving.value = false
  }
}

const save = () => write(value.value)
const reset = () => write(null)

onMounted(load)
</script>
