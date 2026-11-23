<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-150"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-100"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="open"
        class="fixed inset-0 z-[60] bg-black/50 flex items-center justify-center p-4"
        data-testid="fee-modal-backdrop"
        @click.self="$emit('cancel')"
      >
        <div
          class="bg-white rounded-lg shadow-xl w-full max-w-lg p-6"
          role="dialog"
          aria-modal="true"
          @keydown.esc="$emit('cancel')"
        >
          <h3 class="text-lg font-semibold text-gray-900 mb-1">{{ title }}</h3>
          <p v-if="subtitle" class="text-sm text-gray-500 mb-4">{{ subtitle }}</p>

          <form @submit.prevent="onSubmit" class="space-y-4">
            <!-- Name / label — single input, primary locale only.
                 The code is engineering plumbing; the operator never
                 sees it. For an Edit of a system entry with multiple
                 translations, we edit the primary locale label; other
                 translations are preserved on the wire. -->
            <div>
              <label class="block text-xs font-medium text-gray-700 mb-1">
                {{ t('customizations.financial.feeModal.name') }}
                <span v-if="!isAdd" class="text-gray-400 font-normal">
                  ({{ primaryLocale.toUpperCase() }})
                </span>
              </label>
              <input
                v-model.trim="primaryLabel"
                type="text"
                :placeholder="t('customizations.financial.feeModal.namePlaceholder')"
                class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
                data-testid="fee-modal-label"
                autofocus
              />
            </div>

            <div class="grid grid-cols-2 gap-3">
              <!-- Amount -->
              <div>
                <label class="block text-xs font-medium text-gray-700 mb-1">
                  {{ t('customizations.financial.feeCatalog.columns.amount') }}
                </label>
                <input
                  v-model.trim="draft.defaultAmount"
                  type="text"
                  inputmode="decimal"
                  class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm font-mono focus:outline-none focus:ring-2 focus:ring-primary-500"
                  data-testid="fee-modal-amount"
                />
              </div>

              <!-- Currency -->
              <div>
                <label class="block text-xs font-medium text-gray-700 mb-1">
                  {{ t('customizations.financial.feeModal.currency') }}
                </label>
                <input
                  v-model="currencyUpper"
                  type="text"
                  maxlength="3"
                  class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm font-mono uppercase focus:outline-none focus:ring-2 focus:ring-primary-500"
                  data-testid="fee-modal-currency"
                />
              </div>
            </div>

            <!-- Kind -->
            <div>
              <label class="block text-xs font-medium text-gray-700 mb-1">
                {{ t('customizations.financial.feeCatalog.columns.kind') }}
              </label>
              <select
                v-model="draft.defaultKind"
                class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
                data-testid="fee-modal-kind"
              >
                <option value="fixed">{{ t('customizations.financial.feeCatalog.kind.fixed') }}</option>
                <option value="percent_of_monthly_rent">
                  {{ t('customizations.financial.feeCatalog.kind.percent_of_monthly_rent') }}
                </option>
              </select>
            </div>

            <div v-if="error" class="rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">
              {{ error }}
            </div>

            <div class="flex justify-end gap-2 pt-2 border-t border-gray-100">
              <button
                type="button"
                class="px-3 py-1.5 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
                data-testid="fee-modal-cancel"
                :disabled="busy"
                @click="$emit('cancel')"
              >
                {{ t('customizations.financial.actions.cancel') }}
              </button>
              <button
                type="submit"
                class="px-3 py-1.5 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-md disabled:opacity-60 disabled:cursor-not-allowed"
                data-testid="fee-modal-save"
                :disabled="busy || !canSave"
              >
                {{ busy ? t('customizations.financial.saving') : t('customizations.financial.actions.save') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FeeInput } from '@/services/customizationsApi'

// Modes:
//   'add'       — new tenant fee. Send only { label, defaultAmount,
//                 currency, defaultKind } to the API. Backend generates
//                 the code + wraps label as translations[primaryLocale].
//   'edit'      — existing tenant fee. Preserve code; send code +
//                 translations (with the label edited).
//   'override'  — inherited fee being overridden. Preserve inherited
//                 code; send code + translations pre-seeded from the
//                 inherited entry so the operator can tweak.
const props = defineProps<{
  open: boolean
  title: string
  subtitle?: string
  mode: 'add' | 'edit' | 'override'
  seed: FeeInput
  primaryLocale: string
  busy?: boolean
  error?: string | null
}>()

const emit = defineEmits<{
  (e: 'save', fee: FeeInput): void
  (e: 'cancel'): void
}>()

const { t } = useI18n()

const isAdd = computed(() => props.mode === 'add')

const draft = ref<FeeInput>(seedClone())

// Re-seed when the modal is opened for a different entry.
watch(
  () => [props.open, props.seed.code, props.seed.label, props.mode],
  () => {
    if (props.open) draft.value = seedClone()
  },
)

function seedClone(): FeeInput {
  return {
    code: props.seed.code,
    label: props.seed.label,
    translations: { ...(props.seed.translations ?? {}) },
    defaultAmount: props.seed.defaultAmount,
    currency: props.seed.currency || 'XOF',
    defaultKind: props.seed.defaultKind || 'fixed',
  }
}

// Single "Name" input.
// - Add: bound to draft.label (there's no code yet)
// - Edit / Override: bound to draft.translations[primaryLocale], since
//   the entry already has a code; changing the label doesn't change the
//   code (that stays stable across renames).
const primaryLabel = computed({
  get() {
    if (isAdd.value) {
      return draft.value.label ?? ''
    }
    return draft.value.translations?.[props.primaryLocale] ?? ''
  },
  set(v: string) {
    if (isAdd.value) {
      draft.value.label = v
      return
    }
    draft.value.translations = {
      ...(draft.value.translations ?? {}),
      [props.primaryLocale]: v,
    }
  },
})

const currencyUpper = computed({
  get: () => draft.value.currency,
  set: (v: string) => {
    draft.value.currency = (v || '').toUpperCase().slice(0, 3)
  },
})

const canSave = computed(() => {
  if (!primaryLabel.value.trim()) return false
  if (!/^[0-9]+(\.[0-9]+)?$/.test(draft.value.defaultAmount)) return false
  if (draft.value.currency.length !== 3) return false
  return true
})

function onSubmit() {
  if (!canSave.value) return
  if (isAdd.value) {
    // Label-only wire shape. Strip empty draft.code/translations that
    // may have leaked from the seed to keep the request tight.
    emit('save', {
      label: primaryLabel.value.trim(),
      defaultAmount: draft.value.defaultAmount,
      currency: draft.value.currency,
      defaultKind: draft.value.defaultKind,
    })
    return
  }
  // Edit / Override — full-shape wire with the updated label folded
  // back into translations[primaryLocale]. Other translations kept
  // (a system fee may carry en+fr; we only edit the primary).
  const cleanedTranslations: Record<string, string> = {}
  for (const [k, v] of Object.entries(draft.value.translations ?? {})) {
    const trimmed = v.trim()
    if (trimmed) cleanedTranslations[k] = trimmed
  }
  emit('save', {
    code: draft.value.code,
    translations: cleanedTranslations,
    defaultAmount: draft.value.defaultAmount,
    currency: draft.value.currency,
    defaultKind: draft.value.defaultKind,
  })
}
</script>
