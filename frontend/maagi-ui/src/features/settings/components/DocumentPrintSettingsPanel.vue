<!--
  DocumentPrintSettingsPanel — what the agency's documents print about the
  agency: the legal details line in the footer, and the payment details (where
  to pay and the payment reference). Both on by default. Knobs
  documents.print.*, saved through the generic config write (PATCH
  /settings/config, with a change reason). Applies to documents generated from
  then on; a rent notice already issued can be regenerated from its invoice.
-->
<template>
  <section class="bg-white border border-gray-200 rounded-2xl shadow-sm flex flex-col" data-testid="document-print-settings">
    <div class="px-5 py-4 border-b border-gray-100 flex items-center gap-3">
      <span class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center flex-shrink-0">
        <DocumentTextIcon class="w-5 h-5" aria-hidden="true" />
      </span>
      <div class="min-w-0">
        <h3 class="text-[15px] font-semibold text-gray-900">{{ t('configuration.documentPrint.title') }}</h3>
        <p class="text-xs text-gray-500">{{ t('configuration.documentPrint.subtitle') }}</p>
      </div>
    </div>

    <div v-if="loading" class="py-10 text-center"><div class="animate-spin rounded-full h-7 w-7 border-b-2 border-primary-600 mx-auto"></div></div>

    <div v-else class="px-5 py-2">
      <div v-for="(opt, i) in OPTIONS" :key="opt.key"
        class="grid grid-cols-1 sm:grid-cols-[220px_1fr] gap-2 sm:gap-4 items-start py-3.5"
        :class="i < OPTIONS.length - 1 ? 'border-b border-gray-50' : ''">
        <span class="text-sm font-medium text-gray-700 pt-0.5">{{ t(opt.label) }}</span>
        <div class="flex items-start gap-3">
          <button type="button" role="switch" :aria-checked="values[opt.key]" :data-testid="`docprint-${opt.id}`"
            :aria-label="t(opt.label)"
            class="relative mt-0.5 w-10 h-6 rounded-full transition flex-shrink-0 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
            :class="values[opt.key] ? 'bg-primary-600' : 'bg-gray-300'" @click="values[opt.key] = !values[opt.key]">
            <span class="absolute top-0.5 left-0.5 w-5 h-5 bg-white rounded-full shadow transition" :class="values[opt.key] ? 'translate-x-4' : ''"></span>
          </button>
          <span class="text-xs text-gray-500">{{ t(opt.help) }}</span>
        </div>
      </div>
    </div>

    <div class="px-5 py-3 border-t border-gray-100 flex items-center justify-end gap-3">
      <span v-if="saved" class="text-sm text-green-600" data-testid="docprint-saved">{{ t('configuration.saved') }}</span>
      <span v-if="error" class="text-sm text-red-600" data-testid="docprint-error">{{ error }}</span>
      <button type="button" data-testid="docprint-save"
        class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="saving || loading || !isDirty" @click="save">
        {{ saving ? t('accountingSettings.saving', 'Saving…') : t('accountingSettings.save', 'Save changes') }}
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { DocumentTextIcon } from '@heroicons/vue/24/outline'
import { requestChangeReason } from '@/composables/useChangeReason'
import { configApi } from '@/services/configApi'

const OPTIONS = [
  {
    id: 'legal-line',
    key: 'documents.print.legal_line',
    label: 'configuration.documentPrint.legalLine',
    help: 'configuration.documentPrint.legalLineHelp',
  },
  {
    id: 'payment-details',
    key: 'documents.print.payment_details',
    label: 'configuration.documentPrint.paymentDetails',
    help: 'configuration.documentPrint.paymentDetailsHelp',
  },
] as const
type Key = (typeof OPTIONS)[number]['key']

const { t } = useI18n()
const values = reactive<Record<Key, boolean>>({
  'documents.print.legal_line': true,
  'documents.print.payment_details': true,
})
let loaded: Record<Key, boolean> = { ...values }
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

const isDirty = computed(() => OPTIONS.some((o) => values[o.key] !== loaded[o.key]))

async function load(): Promise<void> {
  try {
    const eff = await configApi.getEffective()
    for (const o of OPTIONS) {
      const v = eff.knobs.find((x) => x.key === o.key)?.value
      values[o.key] = typeof v === 'boolean' ? v : true
    }
  } catch {
    // defaults
  }
  loaded = { ...values }
}

async function save(): Promise<void> {
  const reason = await requestChangeReason({ kind: 'save', summary: t('changeReason.summary.settings') })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    await configApi.setKnobs(OPTIONS.map((o) => ({ key: o.key, value: values[o.key] })), reason)
    loaded = { ...values }
    saved.value = true
    setTimeout(() => {
      saved.value = false
    }, 3000)
  } catch {
    error.value = t('configuration.documentPrint.saveError')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await load()
  loading.value = false
})
</script>
