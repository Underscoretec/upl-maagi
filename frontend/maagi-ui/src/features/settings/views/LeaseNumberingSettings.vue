<template>
  <div :class="embedded ? '' : 'p-6 max-w-4xl mx-auto'">
    <!-- Page Header (hidden when embedded in the Configuration shell) -->
    <div v-if="!embedded" class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ t('leaseNumbering.title') }}</h1>
      <p class="mt-1 text-sm text-gray-500">{{ t('leaseNumbering.subtitle') }}</p>
    </div>

    <!-- API unavailable banner -->
    <div v-if="apiUnavailable" class="mb-6 bg-amber-50 border border-amber-200 rounded-lg p-4">
      <div class="flex items-center gap-2">
        <svg class="w-5 h-5 text-amber-500 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L3.732 16.5c-.77.833.192 2.5 1.732 2.5z" />
        </svg>
        <p class="text-sm text-amber-800">{{ t('leaseNumbering.apiUnavailable') }}</p>
      </div>
    </div>

    <div class="space-y-6">
      <!-- Template Builder Section -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-4 py-5 sm:p-6">
          <h3 class="text-lg leading-6 font-medium text-gray-900">
            {{ t('leaseNumbering.templateBuilder.title') }}
          </h3>

          <form @submit.prevent="handleSave" class="mt-6 space-y-5">
            <!-- Template -->
            <div>
              <label for="ln-template" class="block text-sm font-medium text-gray-700">
                {{ t('leaseNumbering.templateBuilder.template') }}
              </label>
              <input
                id="ln-template"
                v-model="form.template"
                type="text"
                maxlength="200"
                :placeholder="t('leaseNumbering.templateBuilder.templatePlaceholder')"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.template }"
              />
              <p v-if="errors.template" class="mt-1 text-sm text-red-600">{{ errors.template }}</p>
              <p v-else class="mt-1 text-xs text-gray-500">
                {{ t('leaseNumbering.templateBuilder.templateHelp') }}
              </p>
            </div>

            <!-- Prefix -->
            <div>
              <label for="ln-prefix" class="block text-sm font-medium text-gray-700">
                {{ t('leaseNumbering.templateBuilder.prefix') }}
              </label>
              <input
                id="ln-prefix"
                v-model="form.prefix"
                type="text"
                maxlength="20"
                :placeholder="t('leaseNumbering.templateBuilder.prefixPlaceholder')"
                class="mt-1 block w-full max-w-xs rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.prefix }"
              />
              <p v-if="errors.prefix" class="mt-1 text-sm text-red-600">{{ errors.prefix }}</p>
              <p v-else class="mt-1 text-xs text-gray-500">
                {{ t('leaseNumbering.templateBuilder.prefixHelp') }}
              </p>
            </div>

            <!-- Sequence Reset Mode -->
            <div>
              <label for="ln-seq-reset" class="block text-sm font-medium text-gray-700">
                {{ t('leaseNumbering.templateBuilder.seqReset') }}
              </label>
              <select
                id="ln-seq-reset"
                v-model="form.seq_reset_mode"
                class="mt-1 block w-full max-w-xs rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              >
                <option value="yearly">{{ t('leaseNumbering.templateBuilder.seqResetYearly') }}</option>
                <option value="monthly">{{ t('leaseNumbering.templateBuilder.seqResetMonthly') }}</option>
                <option value="never">{{ t('leaseNumbering.templateBuilder.seqResetNever') }}</option>
              </select>
              <p class="mt-1 text-xs text-gray-500">
                {{ t('leaseNumbering.templateBuilder.seqResetHelp') }}
              </p>
            </div>

            <!-- Padding -->
            <div>
              <label for="ln-padding" class="block text-sm font-medium text-gray-700">
                {{ t('leaseNumbering.templateBuilder.padding') }}
              </label>
              <input
                id="ln-padding"
                v-model.number="form.seq_padding"
                type="number"
                min="1"
                max="10"
                class="mt-1 block w-full max-w-xs rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.seq_padding }"
              />
              <p v-if="errors.seq_padding" class="mt-1 text-sm text-red-600">{{ errors.seq_padding }}</p>
              <p v-else class="mt-1 text-xs text-gray-500">
                {{ t('leaseNumbering.templateBuilder.paddingHelp') }}
              </p>
            </div>

            <!-- Starting Number -->
            <div>
              <label for="ln-starting" class="block text-sm font-medium text-gray-700">
                {{ t('leaseNumbering.templateBuilder.startingNumber') }}
              </label>
              <input
                id="ln-starting"
                v-model.number="form.starting_number"
                type="number"
                min="1"
                class="mt-1 block w-full max-w-xs rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.starting_number }"
              />
              <p v-if="errors.starting_number" class="mt-1 text-sm text-red-600">{{ errors.starting_number }}</p>
              <p v-else class="mt-1 text-xs text-gray-500">
                {{ t('leaseNumbering.templateBuilder.startingNumberHelp') }}
              </p>
            </div>

            <!-- Available Tokens Reference -->
            <div class="rounded-md bg-gray-50 p-4">
              <h4 class="text-sm font-medium text-gray-900 mb-3">
                {{ t('leaseNumbering.templateBuilder.availableTokens') }}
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
                {{ saving ? t('leaseNumbering.saving') : t('leaseNumbering.save') }}
              </button>
            </div>
          </form>
        </div>
      </div>

      <!-- Preview Section -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-4 py-5 sm:p-6">
          <h3 class="text-lg leading-6 font-medium text-gray-900">
            {{ t('leaseNumbering.preview.title') }}
          </h3>

          <div class="mt-4">
            <!-- Loading -->
            <div v-if="previewLoading" class="flex items-center gap-2 text-sm text-gray-500">
              <svg class="animate-spin h-4 w-4 text-gray-400" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
              </svg>
              {{ t('leaseNumbering.preview.loading') }}
            </div>

            <!-- No template -->
            <p v-else-if="!previewResult" class="text-sm text-gray-500">
              {{ t('leaseNumbering.preview.noSamples') }}
            </p>

            <!-- Samples -->
            <div v-else>
              <p class="text-sm font-medium text-gray-700 mb-2">
                {{ t('leaseNumbering.preview.sampleLabel') }}
              </p>
              <ul class="space-y-1 mb-4">
                <li
                  v-for="(sample, idx) in previewResult.samples"
                  :key="idx"
                  class="font-mono text-sm bg-gray-50 border border-gray-200 rounded px-3 py-1.5 text-gray-900"
                >
                  {{ sample }}
                </li>
              </ul>

              <!-- Collision Warning -->
              <div
                v-if="previewResult.conflicts.length > 0"
                class="rounded-md bg-yellow-50 border border-yellow-200 p-4"
              >
                <div class="flex">
                  <svg class="h-5 w-5 text-yellow-400 flex-shrink-0 mt-0.5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                    <path fill-rule="evenodd" d="M8.485 2.495c.673-1.167 2.357-1.167 3.03 0l6.28 10.875c.673 1.167-.17 2.625-1.516 2.625H3.72c-1.347 0-2.189-1.458-1.515-2.625L8.485 2.495zM10 5a.75.75 0 01.75.75v3.5a.75.75 0 01-1.5 0v-3.5A.75.75 0 0110 5zm0 9a1 1 0 100-2 1 1 0 000 2z" clip-rule="evenodd" />
                  </svg>
                  <div class="ml-3">
                    <h4 class="text-sm font-medium text-yellow-800">
                      {{ t('leaseNumbering.preview.collisionWarning') }}
                    </h4>
                    <p class="mt-1 text-sm text-yellow-700">
                      {{ t('leaseNumbering.preview.conflictsFound') }}
                    </p>
                    <ul class="mt-2 list-disc pl-4 space-y-0.5">
                      <li
                        v-for="(conflict, idx) in previewResult.conflicts"
                        :key="idx"
                        class="font-mono text-xs text-yellow-800"
                      >
                        {{ conflict }}
                      </li>
                    </ul>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- History Section -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-4 py-5 sm:p-6">
          <div class="flex items-center justify-between">
            <h3 class="text-lg leading-6 font-medium text-gray-900">
              {{ t('leaseNumbering.history.title') }}
            </h3>
            <button
              type="button"
              @click="historyOpen = !historyOpen"
              class="text-sm text-primary-600 hover:text-primary-700 font-medium focus:outline-none"
            >
              {{ historyOpen ? t('leaseNumbering.history.hideHistory') : t('leaseNumbering.history.showHistory') }}
            </button>
          </div>

          <div v-if="historyOpen" class="mt-4">
            <!-- Loading -->
            <div v-if="historyLoading" class="flex items-center gap-2 text-sm text-gray-500">
              <svg class="animate-spin h-4 w-4 text-gray-400" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
              </svg>
            </div>

            <p v-else-if="history.length === 0" class="text-sm text-gray-500">
              {{ t('leaseNumbering.history.noHistory') }}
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
                        {{ t('leaseNumbering.history.activeLabel') }}
                      </span>
                    </div>
                    <p class="mt-0.5 text-xs text-gray-500">
                      {{ t('leaseNumbering.history.effectiveFrom') }}:
                      {{ formatDate(scheme.effective_from) }}
                      <template v-if="scheme.replaced_at">
                        &nbsp;&middot;&nbsp;
                        {{ t('leaseNumbering.history.replacedAt') }}:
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
        <p class="ml-3 text-sm text-green-800">{{ t('leaseNumbering.saveSuccess') }}</p>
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
        <p class="ml-3 text-sm text-red-800">{{ t('leaseNumbering.saveError') }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { leaseNumberingApi } from '@/services/leaseNumberingApi'
import { formatCalendarDate } from '@/utils/date'
import type {
  UpdateLeaseNumberingSchemeRequest,
  PreviewLeaseNumberingResponse,
  LeaseNumberingScheme
} from '@/services/leaseNumberingApi'

const { t, locale } = useI18n()

// Hide the page header + drop page padding when embedded inside the
// Configuration shell's Documents section.
defineProps<{ embedded?: boolean }>()

// ---------------------------------------------------------------------------
// Form state
// ---------------------------------------------------------------------------

interface FormState {
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
  starting_number: number
}

const form = reactive<FormState>({
  template: '',
  prefix: '',
  seq_reset_mode: 'never',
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

// ---------------------------------------------------------------------------
// UI state
// ---------------------------------------------------------------------------

const saving = ref(false)
const showSuccess = ref(false)
const saveError = ref(false)
const apiUnavailable = ref(false)
const historyOpen = ref(false)
const historyLoading = ref(false)
const history = ref<LeaseNumberingScheme[]>([])

// ---------------------------------------------------------------------------
// Preview state
// ---------------------------------------------------------------------------

const previewLoading = ref(false)
const previewResult = ref<PreviewLeaseNumberingResponse | null>(null)
let previewTimer: ReturnType<typeof setTimeout> | null = null

// ---------------------------------------------------------------------------
// Token descriptions (computed so they react to locale changes)
// ---------------------------------------------------------------------------

function formatToken(token: string): string {
  return token === 'SEQN' ? '{SEQ:N}' : '{' + token + '}'
}

const tokenDescriptions = computed(() => ({
  PREFIX: t('leaseNumbering.templateBuilder.tokens.PREFIX'),
  YYYY: t('leaseNumbering.templateBuilder.tokens.YYYY'),
  YY: t('leaseNumbering.templateBuilder.tokens.YY'),
  MM: t('leaseNumbering.templateBuilder.tokens.MM'),
  DD: t('leaseNumbering.templateBuilder.tokens.DD'),
  SEQ: t('leaseNumbering.templateBuilder.tokens.SEQ'),
  SEQN: t('leaseNumbering.templateBuilder.tokens.SEQN'),
  PROP: t('leaseNumbering.templateBuilder.tokens.PROP'),
  UNIT: t('leaseNumbering.templateBuilder.tokens.UNIT'),
  RAND: t('leaseNumbering.templateBuilder.tokens.RAND')
}))

// ---------------------------------------------------------------------------
// Watchers — debounced preview on any form field change
// ---------------------------------------------------------------------------

watch(
  () => [form.template, form.prefix, form.seq_reset_mode, form.seq_padding, form.starting_number],
  () => {
    if (previewTimer) clearTimeout(previewTimer)
    previewTimer = setTimeout(runPreview, 500)
  }
)

// Load history when section opens
watch(historyOpen, (open) => {
  if (open && history.value.length === 0) {
    loadHistory()
  }
})

// ---------------------------------------------------------------------------
// Validation
// ---------------------------------------------------------------------------

function validate(): boolean {
  errors.template = undefined
  errors.prefix = undefined
  errors.seq_padding = undefined
  errors.starting_number = undefined

  let valid = true

  if (!form.template.trim()) {
    errors.template = t('leaseNumbering.validation.templateRequired')
    valid = false
  } else if (form.template.length > 200) {
    errors.template = t('leaseNumbering.validation.templateTooLong')
    valid = false
  }

  if (form.prefix.length > 20) {
    errors.prefix = t('leaseNumbering.validation.prefixTooLong')
    valid = false
  }

  if (form.seq_padding < 1 || form.seq_padding > 10) {
    errors.seq_padding = t('leaseNumbering.validation.paddingRange')
    valid = false
  }

  if (form.starting_number < 1) {
    errors.starting_number = t('leaseNumbering.validation.startingNumberMin')
    valid = false
  }

  return valid
}

// ---------------------------------------------------------------------------
// API calls
// ---------------------------------------------------------------------------

async function loadActiveScheme() {
  try {
    const scheme = await leaseNumberingApi.getActiveScheme()
    form.template = scheme.template
    form.prefix = scheme.prefix
    form.seq_reset_mode = scheme.seq_reset_mode
    form.seq_padding = scheme.seq_padding
    form.starting_number = 1
    apiUnavailable.value = false
  } catch {
    // API may not be deployed yet or scheme may not exist — show banner, use defaults
    apiUnavailable.value = true
  }
}

async function loadHistory() {
  historyLoading.value = true
  try {
    history.value = await leaseNumberingApi.getSchemeHistory()
  } catch {
    history.value = []
  } finally {
    historyLoading.value = false
  }
}

async function runPreview() {
  if (!form.template.trim()) {
    previewResult.value = null
    return
  }

  previewLoading.value = true
  try {
    previewResult.value = await leaseNumberingApi.previewScheme({
      template: form.template,
      prefix: form.prefix,
      seq_reset_mode: form.seq_reset_mode,
      seq_padding: form.seq_padding,
      starting_number: form.starting_number
    })
  } catch {
    previewResult.value = null
  } finally {
    previewLoading.value = false
  }
}

async function handleSave() {
  if (!validate()) return

  saving.value = true
  saveError.value = false
  try {
    const req: UpdateLeaseNumberingSchemeRequest = {
      template: form.template,
      prefix: form.prefix,
      seq_reset_mode: form.seq_reset_mode,
      seq_padding: form.seq_padding,
      starting_number: form.starting_number
    }
    await leaseNumberingApi.updateScheme(req)
    showSuccess.value = true
    setTimeout(() => { showSuccess.value = false }, 3000)
    // Refresh history if open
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

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function formatDate(iso: string | null | undefined): string {
  return formatCalendarDate(iso, { locale: locale.value })
}

// ---------------------------------------------------------------------------
// Lifecycle
// ---------------------------------------------------------------------------

onMounted(() => {
  loadActiveScheme()
})
</script>
