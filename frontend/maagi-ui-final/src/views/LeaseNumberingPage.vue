<script setup lang="ts">
import { ref, reactive, watch, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { AlertTriangle, Loader2 } from 'lucide-vue-next'
import { leaseNumberingApi } from '@/services/leaseNumberingApi'
import type {
  PreviewLeaseNumberingResponse,
  LeaseNumberingScheme,
  SeqResetMode,
  UpdateLeaseNumberingSchemeRequest,
} from '@/services/leaseNumberingApi'
import { toast } from '@/utils/toast'

/**
 * Tenant-level lease numbering settings. Ported from maagi-ui PoC
 * (`LeaseNumberingSettings.vue`). Pattern preserved verbatim:
 *
 *   - Template builder (template, prefix, seq reset mode, padding, starting number)
 *   - Available tokens reference card
 *   - Debounced server preview (`POST /preview`) on any field change
 *   - History panel (`GET /history`) collapsed by default
 *   - Save (`PUT /lease-numbering`) with success/error toasts
 *
 * The styling is adapted to the maagi-ui-final design system
 * (rounded-xl cards, primary tokens, toast wrapper) — same UX, same fields.
 */
const { t } = useTranslation()

interface FormState {
  template: string
  prefix: string
  seq_reset_mode: SeqResetMode
  seq_padding: number
  starting_number: number
}

const form = reactive<FormState>({
  template: 'LSE-{YYYY}{MM}{DD}-{RAND}',
  prefix: 'LSE',
  seq_reset_mode: 'yearly',
  seq_padding: 4,
  starting_number: 1,
})

interface FormErrors {
  template?: string
  prefix?: string
  seq_padding?: string
  starting_number?: string
}
const errors = reactive<FormErrors>({})

const saving = ref(false)
const apiUnavailable = ref(false)
const historyOpen = ref(false)
const historyLoading = ref(false)
const history = ref<LeaseNumberingScheme[]>([])
const previewLoading = ref(false)
const previewResult = ref<PreviewLeaseNumberingResponse | null>(null)
let previewTimer: ReturnType<typeof setTimeout> | null = null

const tokens: Array<{ token: string; descKey: string; fallback: string }> = [
  { token: '{PREFIX}', descKey: 'leaseNumbering.tokens.PREFIX', fallback: 'The prefix value defined above.' },
  { token: '{YYYY}', descKey: 'leaseNumbering.tokens.YYYY', fallback: '4-digit year (e.g. 2025).' },
  { token: '{YY}', descKey: 'leaseNumbering.tokens.YY', fallback: '2-digit year (e.g. 25).' },
  { token: '{MM}', descKey: 'leaseNumbering.tokens.MM', fallback: '2-digit month (e.g. 07).' },
  { token: '{DD}', descKey: 'leaseNumbering.tokens.DD', fallback: '2-digit day (e.g. 14).' },
  { token: '{SEQ}', descKey: 'leaseNumbering.tokens.SEQ', fallback: 'Auto-incrementing sequence number padded to the width set above.' },
  { token: '{SEQ:N}', descKey: 'leaseNumbering.tokens.SEQN', fallback: 'SEQ:N — sequence padded to N digits regardless of the padding setting.' },
  { token: '{PROP}', descKey: 'leaseNumbering.tokens.PROP', fallback: 'Property reference code.' },
  { token: '{UNIT}', descKey: 'leaseNumbering.tokens.UNIT', fallback: 'Unit reference code.' },
  { token: '{RAND}', descKey: 'leaseNumbering.tokens.RAND', fallback: '4-character random alphanumeric suffix.' },
]

const sampleSamples = computed(() => previewResult.value?.samples ?? [])
const sampleConflicts = computed(() => previewResult.value?.conflicts ?? [])

watch(
  () => [form.template, form.prefix, form.seq_reset_mode, form.seq_padding, form.starting_number],
  () => {
    if (previewTimer) clearTimeout(previewTimer)
    previewTimer = setTimeout(runPreview, 500)
  },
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
    errors.template = t('leaseNumbering.validation.templateRequired', 'Template is required.')
    valid = false
  } else if (form.template.length > 200) {
    errors.template = t('leaseNumbering.validation.templateTooLong', 'Template must be 200 characters or fewer.')
    valid = false
  }
  if (form.prefix.length > 20) {
    errors.prefix = t('leaseNumbering.validation.prefixTooLong', 'Prefix must be 20 characters or fewer.')
    valid = false
  }
  if (form.seq_padding < 1 || form.seq_padding > 10) {
    errors.seq_padding = t('leaseNumbering.validation.paddingRange', 'Padding must be between 1 and 10.')
    valid = false
  }
  if (form.starting_number < 1) {
    errors.starting_number = t('leaseNumbering.validation.startingNumberMin', 'Starting number must be at least 1.')
    valid = false
  }
  return valid
}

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
    // API may not be deployed yet — show banner, keep defaults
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
      starting_number: form.starting_number,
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
  try {
    const req: UpdateLeaseNumberingSchemeRequest = {
      template: form.template,
      prefix: form.prefix,
      seq_reset_mode: form.seq_reset_mode,
      seq_padding: form.seq_padding,
      starting_number: form.starting_number,
    }
    await leaseNumberingApi.updateScheme(req)
    toast.success({
      key: 'leaseNumbering.saveSuccess',
      fallback: 'Lease numbering scheme saved successfully.',
    })
    if (historyOpen.value) {
      await loadHistory()
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    toast.error({
      key: 'leaseNumbering.saveError',
      fallback: msg || 'Failed to save scheme. Please check the form and try again.',
    })
  } finally {
    saving.value = false
  }
}

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
  })
}

onMounted(() => {
  loadActiveScheme()
})
</script>

<template>
  <div class="space-y-6">
    <!-- Page header -->
    <div>
      <h1 class="text-2xl font-bold tracking-tight text-foreground">
        {{ t('leaseNumbering.title', 'Lease Numbering') }}
      </h1>
      <p class="mt-1 text-sm text-muted-foreground">
        {{ t('leaseNumbering.subtitle', 'Configure the template used to generate lease numbers for this agency.') }}
      </p>
    </div>

    <!-- API unavailable banner -->
    <div
      v-if="apiUnavailable"
      class="flex items-start gap-3 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 dark:border-amber-800 dark:bg-amber-950/20"
    >
      <AlertTriangle class="w-5 h-5 text-amber-600 dark:text-amber-400 shrink-0 mt-0.5" />
      <p class="text-sm text-amber-800 dark:text-amber-200">
        {{ t('leaseNumbering.apiUnavailable', 'The lease numbering API is not yet available. Default values are shown. Changes will take effect after the next backend deployment.') }}
      </p>
    </div>

    <!-- Template Builder -->
    <section class="rounded-xl border border-border bg-card shadow-sm">
      <div class="px-6 py-5 border-b border-border">
        <h2 class="text-base font-semibold text-foreground">
          {{ t('leaseNumbering.templateBuilder.title', 'Template Builder') }}
        </h2>
      </div>

      <form class="px-6 py-5 space-y-5" @submit.prevent="handleSave">
        <!-- Template -->
        <div>
          <label for="ln-template" class="block text-sm font-medium text-foreground mb-1.5">
            {{ t('leaseNumbering.templateBuilder.template', 'Template') }}
          </label>
          <input
            id="ln-template"
            v-model="form.template"
            type="text"
            maxlength="200"
            :placeholder="t('leaseNumbering.templateBuilder.templatePlaceholder', 'e.g. PREFIX-YYYY-SEQ:4')"
            class="w-full rounded-lg border bg-background px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary/30"
            :class="errors.template ? 'border-rose-300 focus:border-rose-400' : 'border-input focus:border-primary'"
          />
          <p v-if="errors.template" class="mt-1 text-xs text-rose-600">{{ errors.template }}</p>
          <p v-else class="mt-1 text-xs text-muted-foreground">
            {{ t('leaseNumbering.templateBuilder.templateHelp', 'Use tokens from the list below to build your numbering pattern.') }}
          </p>
        </div>

        <!-- Prefix -->
        <div>
          <label for="ln-prefix" class="block text-sm font-medium text-foreground mb-1.5">
            {{ t('leaseNumbering.templateBuilder.prefix', 'Prefix') }}
          </label>
          <input
            id="ln-prefix"
            v-model="form.prefix"
            type="text"
            maxlength="20"
            :placeholder="t('leaseNumbering.templateBuilder.prefixPlaceholder', 'e.g. LEASE')"
            class="w-full max-w-xs rounded-lg border bg-background px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary/30"
            :class="errors.prefix ? 'border-rose-300 focus:border-rose-400' : 'border-input focus:border-primary'"
          />
          <p v-if="errors.prefix" class="mt-1 text-xs text-rose-600">{{ errors.prefix }}</p>
          <p v-else class="mt-1 text-xs text-muted-foreground">
            {{ t('leaseNumbering.templateBuilder.prefixHelp', 'Short text prepended via the PREFIX token (max 20 characters).') }}
          </p>
        </div>

        <!-- Sequence Reset -->
        <div>
          <label for="ln-seq-reset" class="block text-sm font-medium text-foreground mb-1.5">
            {{ t('leaseNumbering.templateBuilder.seqReset', 'Sequence Reset') }}
          </label>
          <select
            id="ln-seq-reset"
            v-model="form.seq_reset_mode"
            class="w-full max-w-xs rounded-lg border border-input bg-background px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
          >
            <option value="yearly">{{ t('leaseNumbering.templateBuilder.seqResetYearly', 'Yearly') }}</option>
            <option value="monthly">{{ t('leaseNumbering.templateBuilder.seqResetMonthly', 'Monthly') }}</option>
            <option value="never">{{ t('leaseNumbering.templateBuilder.seqResetNever', 'Never') }}</option>
          </select>
          <p class="mt-1 text-xs text-muted-foreground">
            {{ t('leaseNumbering.templateBuilder.seqResetHelp', 'When the sequence counter resets to the starting number.') }}
          </p>
        </div>

        <!-- Padding -->
        <div>
          <label for="ln-padding" class="block text-sm font-medium text-foreground mb-1.5">
            {{ t('leaseNumbering.templateBuilder.padding', 'Padding') }}
          </label>
          <input
            id="ln-padding"
            v-model.number="form.seq_padding"
            type="number"
            min="1"
            max="10"
            class="w-full max-w-xs rounded-lg border bg-background px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary/30"
            :class="errors.seq_padding ? 'border-rose-300 focus:border-rose-400' : 'border-input focus:border-primary'"
          />
          <p v-if="errors.seq_padding" class="mt-1 text-xs text-rose-600">{{ errors.seq_padding }}</p>
          <p v-else class="mt-1 text-xs text-muted-foreground">
            {{ t('leaseNumbering.templateBuilder.paddingHelp', 'Minimum digit width for the SEQ token (1–10). Shorter numbers are zero-padded.') }}
          </p>
        </div>

        <!-- Starting Number -->
        <div>
          <label for="ln-starting" class="block text-sm font-medium text-foreground mb-1.5">
            {{ t('leaseNumbering.templateBuilder.startingNumber', 'Starting Number') }}
          </label>
          <input
            id="ln-starting"
            v-model.number="form.starting_number"
            type="number"
            min="1"
            class="w-full max-w-xs rounded-lg border bg-background px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary/30"
            :class="errors.starting_number ? 'border-rose-300 focus:border-rose-400' : 'border-input focus:border-primary'"
          />
          <p v-if="errors.starting_number" class="mt-1 text-xs text-rose-600">{{ errors.starting_number }}</p>
          <p v-else class="mt-1 text-xs text-muted-foreground">
            {{ t('leaseNumbering.templateBuilder.startingNumberHelp', 'First sequence value for the new scheme (applies on scheme change).') }}
          </p>
        </div>

        <!-- Available Tokens -->
        <div class="rounded-xl bg-muted/40 p-4">
          <h3 class="text-sm font-semibold text-foreground mb-3">
            {{ t('leaseNumbering.templateBuilder.availableTokens', 'Available Tokens') }}
          </h3>
          <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-2">
            <div v-for="tk in tokens" :key="tk.token" class="flex items-start gap-2">
              <dt class="shrink-0">
                <code class="text-xs font-mono bg-card border border-border rounded px-1.5 py-0.5 text-primary">
                  {{ tk.token }}
                </code>
              </dt>
              <dd class="text-xs text-muted-foreground">{{ t(tk.descKey, tk.fallback) }}</dd>
            </div>
          </dl>
        </div>

        <!-- Save -->
        <div class="flex justify-end">
          <button
            type="submit"
            :disabled="saving"
            class="inline-flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-semibold text-primary-foreground shadow-sm hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <Loader2 v-if="saving" class="w-4 h-4 animate-spin" />
            {{ saving ? t('leaseNumbering.saving', 'Saving…') : t('leaseNumbering.save', 'Save') }}
          </button>
        </div>
      </form>
    </section>

    <!-- Preview -->
    <section class="rounded-xl border border-border bg-card shadow-sm">
      <div class="px-6 py-5 border-b border-border">
        <h2 class="text-base font-semibold text-foreground">
          {{ t('leaseNumbering.preview.title', 'Preview') }}
        </h2>
      </div>
      <div class="px-6 py-5">
        <div v-if="previewLoading" class="flex items-center gap-2 text-sm text-muted-foreground">
          <Loader2 class="w-4 h-4 animate-spin" />
          {{ t('leaseNumbering.preview.loading', 'Generating preview…') }}
        </div>
        <p v-else-if="!previewResult" class="text-sm text-muted-foreground">
          {{ t('leaseNumbering.preview.noSamples', 'Fill in the template to see a preview.') }}
        </p>
        <div v-else>
          <p class="text-sm font-medium text-foreground mb-2">
            {{ t('leaseNumbering.preview.sampleLabel', 'Sample lease numbers') }}
          </p>
          <ul class="space-y-1 mb-4">
            <li
              v-for="(sample, idx) in sampleSamples"
              :key="idx"
              class="font-mono text-sm bg-muted/40 border border-border rounded-lg px-3 py-1.5 text-foreground"
            >
              {{ sample }}
            </li>
          </ul>

          <!-- Collision warning -->
          <div
            v-if="sampleConflicts.length > 0"
            class="rounded-lg border border-amber-200 bg-amber-50 p-4 dark:border-amber-800 dark:bg-amber-950/20"
          >
            <div class="flex items-start gap-3">
              <AlertTriangle class="w-5 h-5 text-amber-600 dark:text-amber-400 shrink-0 mt-0.5" />
              <div class="min-w-0">
                <h4 class="text-sm font-medium text-amber-900 dark:text-amber-200">
                  {{ t('leaseNumbering.preview.collisionWarning', 'Collision Warning') }}
                </h4>
                <p class="mt-1 text-sm text-amber-800 dark:text-amber-300">
                  {{ t('leaseNumbering.preview.conflictsFound', 'The following existing lease numbers would conflict with this scheme:') }}
                </p>
                <ul class="mt-2 list-disc pl-5 space-y-0.5">
                  <li
                    v-for="(conflict, idx) in sampleConflicts"
                    :key="idx"
                    class="font-mono text-xs text-amber-900 dark:text-amber-200"
                  >
                    {{ conflict }}
                  </li>
                </ul>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- History -->
    <section class="rounded-xl border border-border bg-card shadow-sm">
      <div class="px-6 py-5 border-b border-border flex items-center justify-between">
        <h2 class="text-base font-semibold text-foreground">
          {{ t('leaseNumbering.history.title', 'History') }}
        </h2>
        <button
          type="button"
          class="text-sm font-medium text-primary hover:underline"
          @click="historyOpen = !historyOpen"
        >
          {{ historyOpen ? t('leaseNumbering.history.hideHistory', 'Hide history') : t('leaseNumbering.history.showHistory', 'Show history') }}
        </button>
      </div>
      <div v-if="historyOpen" class="px-6 py-5">
        <div v-if="historyLoading" class="flex items-center gap-2 text-sm text-muted-foreground">
          <Loader2 class="w-4 h-4 animate-spin" />
        </div>
        <p v-else-if="history.length === 0" class="text-sm text-muted-foreground">
          {{ t('leaseNumbering.history.noHistory', 'No previous schemes found.') }}
        </p>
        <ul v-else class="divide-y divide-border">
          <li
            v-for="scheme in history"
            :key="scheme.id"
            class="py-3"
            :class="{ 'bg-primary-50/50 dark:bg-primary-700/10 -mx-2 px-2 rounded-lg': !scheme.replaced_at }"
          >
            <div class="flex items-start gap-3">
              <code class="text-sm font-mono text-foreground truncate min-w-0 flex-1">
                {{ scheme.template }}
              </code>
              <span
                v-if="!scheme.replaced_at"
                class="inline-flex items-center rounded-full bg-primary-100 dark:bg-primary-700/30 px-2 py-0.5 text-xs font-medium text-primary-700 dark:text-primary-300 shrink-0"
              >
                {{ t('leaseNumbering.history.activeLabel', 'Active') }}
              </span>
            </div>
            <p class="mt-1 text-xs text-muted-foreground">
              {{ t('leaseNumbering.history.effectiveFrom', 'Effective from') }}:
              {{ formatDate(scheme.effective_from) }}
              <template v-if="scheme.replaced_at">
                · {{ t('leaseNumbering.history.replacedAt', 'Replaced') }}: {{ formatDate(scheme.replaced_at) }}
              </template>
            </p>
          </li>
        </ul>
      </div>
    </section>
  </div>
</template>
