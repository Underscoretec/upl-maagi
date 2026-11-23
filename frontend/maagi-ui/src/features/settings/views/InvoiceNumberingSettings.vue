<template>
  <div :class="embedded ? '' : 'p-6 max-w-4xl mx-auto'">
    <!-- Page Header (hidden when embedded in the Configuration shell) -->
    <div v-if="!embedded" class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ t('invoiceNumbering.title') }}</h1>
      <p class="mt-1 text-sm text-gray-500">{{ t('invoiceNumbering.subtitle') }}</p>
    </div>

    <!-- API unavailable banner -->
    <div v-if="apiUnavailable" class="mb-6 bg-amber-50 border border-amber-200 rounded-lg p-4">
      <div class="flex items-center gap-2">
        <svg class="w-5 h-5 text-amber-500 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L3.732 16.5c-.77.833.192 2.5 1.732 2.5z" />
        </svg>
        <p class="text-sm text-amber-800">{{ t('invoiceNumbering.apiUnavailable') }}</p>
      </div>
    </div>

    <div class="space-y-6">
      <!-- Template Builder Section -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-4 py-5 sm:p-6">
          <h3 class="text-lg leading-6 font-medium text-gray-900">
            {{ t('invoiceNumbering.templateBuilder.title') }}
          </h3>

          <form @submit.prevent="handleSave" class="mt-6 space-y-5">
            <!-- Template -->
            <div>
              <label for="in-template" class="block text-sm font-medium text-gray-700">
                {{ t('invoiceNumbering.templateBuilder.template') }}
              </label>
              <input
                id="in-template"
                v-model="form.template"
                type="text"
                maxlength="200"
                :placeholder="t('invoiceNumbering.templateBuilder.templatePlaceholder')"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.template }"
              />
              <p v-if="errors.template" class="mt-1 text-sm text-red-600">{{ errors.template }}</p>
              <p v-else class="mt-1 text-xs text-gray-500">
                {{ t('invoiceNumbering.templateBuilder.templateHelp') }}
              </p>
            </div>

            <!-- Prefix -->
            <div>
              <label for="in-prefix" class="block text-sm font-medium text-gray-700">
                {{ t('invoiceNumbering.templateBuilder.prefix') }}
              </label>
              <input
                id="in-prefix"
                v-model="form.prefix"
                type="text"
                maxlength="20"
                :placeholder="t('invoiceNumbering.templateBuilder.prefixPlaceholder')"
                class="mt-1 block w-full max-w-xs rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.prefix }"
              />
              <p v-if="errors.prefix" class="mt-1 text-sm text-red-600">{{ errors.prefix }}</p>
              <p v-else class="mt-1 text-xs text-gray-500">
                {{ t('invoiceNumbering.templateBuilder.prefixHelp') }}
              </p>
            </div>

            <!-- Sequence Reset Mode -->
            <div>
              <label for="in-seq-reset" class="block text-sm font-medium text-gray-700">
                {{ t('invoiceNumbering.templateBuilder.seqReset') }}
              </label>
              <select
                id="in-seq-reset"
                v-model="form.seq_reset_mode"
                class="mt-1 block w-full max-w-xs rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              >
                <option value="yearly">{{ t('invoiceNumbering.templateBuilder.seqResetYearly') }}</option>
                <option value="monthly">{{ t('invoiceNumbering.templateBuilder.seqResetMonthly') }}</option>
                <option value="never">{{ t('invoiceNumbering.templateBuilder.seqResetNever') }}</option>
              </select>
              <p class="mt-1 text-xs text-gray-500">
                {{ t('invoiceNumbering.templateBuilder.seqResetHelp') }}
              </p>
            </div>

            <!-- Padding -->
            <div>
              <label for="in-padding" class="block text-sm font-medium text-gray-700">
                {{ t('invoiceNumbering.templateBuilder.padding') }}
              </label>
              <input
                id="in-padding"
                v-model.number="form.seq_padding"
                type="number"
                min="1"
                max="10"
                class="mt-1 block w-full max-w-xs rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.seq_padding }"
              />
              <p v-if="errors.seq_padding" class="mt-1 text-sm text-red-600">{{ errors.seq_padding }}</p>
              <p v-else class="mt-1 text-xs text-gray-500">
                {{ t('invoiceNumbering.templateBuilder.paddingHelp') }}
              </p>
            </div>

            <!-- Starting Number -->
            <div>
              <label for="in-starting" class="block text-sm font-medium text-gray-700">
                {{ t('invoiceNumbering.templateBuilder.startingNumber') }}
              </label>
              <input
                id="in-starting"
                v-model.number="form.starting_number"
                type="number"
                min="1"
                class="mt-1 block w-full max-w-xs rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.starting_number }"
              />
              <p v-if="errors.starting_number" class="mt-1 text-sm text-red-600">{{ errors.starting_number }}</p>
              <p v-else class="mt-1 text-xs text-gray-500">
                {{ t('invoiceNumbering.templateBuilder.startingNumberHelp') }}
              </p>
            </div>

            <!-- Available Tokens Reference -->
            <div class="rounded-md bg-gray-50 p-4">
              <h4 class="text-sm font-medium text-gray-900 mb-3">
                {{ t('invoiceNumbering.templateBuilder.availableTokens') }}
              </h4>
              <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-2">
                <div v-for="(desc, token) in tokenDescriptions" :key="token" class="flex gap-2">
                  <dt class="flex-shrink-0">
                    <code class="text-xs font-mono bg-white border border-gray-200 rounded px-1.5 py-0.5 text-primary-700">
                      {{ formatToken(token) }}
                    </code>
                  </dt>
                  <dd class="text-xs text-gray-600">{{ desc }}</dd>
                </div>
              </dl>
            </div>

            <!-- Save Button -->
            <div class="flex justify-end pt-2">
              <button
                type="submit"
                :disabled="saving"
                class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
              >
                {{ saving ? t('invoiceNumbering.saving') : t('invoiceNumbering.save') }}
              </button>
            </div>
          </form>
        </div>
      </div>

      <!-- Preview Section -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-4 py-5 sm:p-6">
          <h3 class="text-lg leading-6 font-medium text-gray-900">
            {{ t('invoiceNumbering.preview.title') }}
          </h3>

          <div class="mt-4">
            <div v-if="previewLoading" class="flex items-center gap-2 text-sm text-gray-500">
              <svg class="animate-spin h-4 w-4 text-gray-400" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
              </svg>
              {{ t('invoiceNumbering.preview.loading') }}
            </div>

            <p v-else-if="!previewSamples.length" class="text-sm text-gray-500">
              {{ t('invoiceNumbering.preview.noSamples') }}
            </p>

            <div v-else>
              <p class="text-sm font-medium text-gray-700 mb-2">
                {{ t('invoiceNumbering.preview.sampleLabel') }}
              </p>
              <ul class="space-y-1">
                <li
                  v-for="(sample, idx) in previewSamples"
                  :key="idx"
                  class="font-mono text-sm bg-gray-50 border border-gray-200 rounded px-3 py-1.5 text-gray-900"
                >
                  {{ sample }}
                </li>
              </ul>
            </div>
          </div>
        </div>
      </div>

      <!-- History Section -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-4 py-5 sm:p-6">
          <div class="flex items-center justify-between">
            <h3 class="text-lg leading-6 font-medium text-gray-900">
              {{ t('invoiceNumbering.history.title') }}
            </h3>
            <button
              type="button"
              @click="historyOpen = !historyOpen"
              class="text-sm text-primary-600 hover:text-primary-700 font-medium focus:outline-none"
            >
              {{ historyOpen ? t('invoiceNumbering.history.hideHistory') : t('invoiceNumbering.history.showHistory') }}
            </button>
          </div>

          <div v-if="historyOpen" class="mt-4">
            <div v-if="historyLoading" class="flex items-center gap-2 text-sm text-gray-500">
              <svg class="animate-spin h-4 w-4 text-gray-400" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
              </svg>
            </div>

            <p v-else-if="history.length === 0" class="text-sm text-gray-500">
              {{ t('invoiceNumbering.history.noHistory') }}
            </p>

            <ul v-else class="divide-y divide-gray-100">
              <li
                v-for="scheme in history"
                :key="scheme.id"
                class="py-3"
                :class="{ 'bg-primary-50 -mx-2 px-2 rounded': !scheme.replaced_at }"
              >
                <div class="flex items-start justify-between gap-4">
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2">
                      <code class="text-sm font-mono text-gray-900 truncate">{{ scheme.template }}</code>
                      <span
                        v-if="!scheme.replaced_at"
                        class="inline-flex items-center rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-800"
                      >
                        {{ t('invoiceNumbering.history.activeLabel') }}
                      </span>
                    </div>
                    <p class="mt-0.5 text-xs text-gray-500">
                      {{ t('invoiceNumbering.history.effectiveFrom') }}:
                      {{ formatDate(scheme.effective_from) }}
                      <template v-if="scheme.replaced_at">
                        &nbsp;&middot;&nbsp;
                        {{ t('invoiceNumbering.history.replacedAt') }}:
                        {{ formatDate(scheme.replaced_at) }}
                      </template>
                    </p>
                  </div>
                </div>
              </li>
            </ul>
          </div>
        </div>
      </div>
    </div>

    <!-- Success Toast -->
    <div
      v-if="showSuccess"
      class="fixed bottom-4 right-4 z-50 rounded-md bg-green-50 border border-green-200 p-4 shadow-lg"
      role="alert"
    >
      <div class="flex">
        <svg class="h-5 w-5 text-green-400 flex-shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
          <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.857-9.809a.75.75 0 00-1.214-.882l-3.483 4.79-1.88-1.88a.75.75 0 10-1.06 1.061l2.5 2.5a.75.75 0 001.137-.089l4-5.5z" clip-rule="evenodd" />
        </svg>
        <p class="ml-3 text-sm text-green-800">{{ t('invoiceNumbering.saveSuccess') }}</p>
      </div>
    </div>

    <!-- Error Toast -->
    <div
      v-if="saveError"
      class="fixed bottom-4 right-4 z-50 rounded-md bg-red-50 border border-red-200 p-4 shadow-lg"
      role="alert"
    >
      <div class="flex">
        <svg class="h-5 w-5 text-red-400 flex-shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
          <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
        </svg>
        <p class="ml-3 text-sm text-red-800">{{ t('invoiceNumbering.saveError') }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { invoiceNumberingApi } from '@/services/invoiceNumberingApi'
import { formatCalendarDate } from '@/utils/date'
import type {
  UpdateInvoiceNumberingSchemeRequest,
  InvoiceNumberingScheme
} from '@/services/invoiceNumberingApi'

const { t, locale } = useI18n()

// Hide the page header + drop page padding when embedded inside the
// Configuration shell's Documents section.
defineProps<{ embedded?: boolean }>()

interface FormState {
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
  starting_number: number
}

const form = reactive<FormState>({
  template: 'INV-{RENTER_CODE}-{YYYY}-{SEQ}',
  prefix: 'INV',
  seq_reset_mode: 'yearly',
  seq_padding: 4,
  starting_number: 1
})

interface FormErrors {
  template?: string
  prefix?: string
  seq_padding?: string
  starting_number?: string
}
const errors = reactive<FormErrors>({})

const saving = ref(false)
const showSuccess = ref(false)
const saveError = ref(false)
const apiUnavailable = ref(false)
const historyOpen = ref(false)
const historyLoading = ref(false)
const history = ref<InvoiceNumberingScheme[]>([])

const previewLoading = ref(false)
const previewSamples = ref<string[]>([])
let previewTimer: ReturnType<typeof setTimeout> | null = null

function formatToken(token: string): string {
  return token === 'SEQN' ? '{SEQ:N}' : '{' + token + '}'
}

const tokenDescriptions = computed(() => ({
  PREFIX: t('invoiceNumbering.templateBuilder.tokens.PREFIX'),
  RENTER_CODE: t('invoiceNumbering.templateBuilder.tokens.RENTER_CODE'),
  CLIENT_CODE: t('invoiceNumbering.templateBuilder.tokens.CLIENT_CODE'),
  YYYY: t('invoiceNumbering.templateBuilder.tokens.YYYY'),
  YY: t('invoiceNumbering.templateBuilder.tokens.YY'),
  MM: t('invoiceNumbering.templateBuilder.tokens.MM'),
  DD: t('invoiceNumbering.templateBuilder.tokens.DD'),
  SEQ: t('invoiceNumbering.templateBuilder.tokens.SEQ'),
  SEQN: t('invoiceNumbering.templateBuilder.tokens.SEQN'),
  RAND: t('invoiceNumbering.templateBuilder.tokens.RAND')
}))

watch(
  () => [form.template, form.prefix, form.seq_reset_mode, form.seq_padding],
  () => {
    if (previewTimer) clearTimeout(previewTimer)
    previewTimer = setTimeout(runPreview, 500)
  }
)

watch(historyOpen, (open) => {
  if (open && history.value.length === 0) {
    loadHistory()
  }
})

function validate(): boolean {
  errors.template = undefined
  errors.prefix = undefined
  errors.seq_padding = undefined
  errors.starting_number = undefined
  let valid = true

  if (!form.template.trim()) {
    errors.template = t('invoiceNumbering.validation.templateRequired')
    valid = false
  } else if (form.template.length > 200) {
    errors.template = t('invoiceNumbering.validation.templateTooLong')
    valid = false
  } else if (!/\{SEQ(:\d+)?\}/.test(form.template) && !form.template.includes('{RAND}')) {
    errors.template = t('invoiceNumbering.validation.templateNoUniqueness')
    valid = false
  }

  if (form.prefix.length > 20) {
    errors.prefix = t('invoiceNumbering.validation.prefixTooLong')
    valid = false
  }
  if (form.seq_padding < 1 || form.seq_padding > 10) {
    errors.seq_padding = t('invoiceNumbering.validation.paddingRange')
    valid = false
  }
  if (form.starting_number < 1) {
    errors.starting_number = t('invoiceNumbering.validation.startingNumberMin')
    valid = false
  }
  return valid
}

async function loadActiveScheme() {
  try {
    const scheme = await invoiceNumberingApi.getActiveScheme()
    form.template = scheme.template
    form.prefix = scheme.prefix
    form.seq_reset_mode = scheme.seq_reset_mode
    form.seq_padding = scheme.seq_padding
    form.starting_number = 1
    apiUnavailable.value = false
    if (scheme.samples?.length) {
      previewSamples.value = scheme.samples
    }
  } catch {
    apiUnavailable.value = true
  }
}

async function loadHistory() {
  historyLoading.value = true
  try {
    history.value = await invoiceNumberingApi.getSchemeHistory()
  } catch {
    history.value = []
  } finally {
    historyLoading.value = false
  }
}

async function runPreview() {
  if (!form.template.trim()) {
    previewSamples.value = []
    return
  }
  previewLoading.value = true
  try {
    const res = await invoiceNumberingApi.previewScheme({
      template: form.template,
      prefix: form.prefix,
      seq_reset_mode: form.seq_reset_mode,
      seq_padding: form.seq_padding
    })
    previewSamples.value = res.samples
  } catch {
    previewSamples.value = []
  } finally {
    previewLoading.value = false
  }
}

async function handleSave() {
  if (!validate()) return
  saving.value = true
  saveError.value = false
  try {
    const req: UpdateInvoiceNumberingSchemeRequest = {
      template: form.template,
      prefix: form.prefix,
      seq_reset_mode: form.seq_reset_mode,
      seq_padding: form.seq_padding,
      starting_number: form.starting_number
    }
    await invoiceNumberingApi.updateScheme(req)
    showSuccess.value = true
    setTimeout(() => { showSuccess.value = false }, 3000)
    if (historyOpen.value) {
      await loadHistory()
    }
  } catch {
    saveError.value = true
    setTimeout(() => { saveError.value = false }, 4000)
  } finally {
    saving.value = false
  }
}

function formatDate(iso: string | null | undefined): string {
  return formatCalendarDate(iso, { locale: locale.value })
}

onMounted(() => {
  loadActiveScheme()
  runPreview()
})
</script>
