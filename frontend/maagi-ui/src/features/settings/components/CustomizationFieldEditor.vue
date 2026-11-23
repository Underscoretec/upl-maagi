<template>
  <div class="bg-blue-50/40 border border-blue-200 rounded-md p-3" data-testid="field-editor">
    <div class="flex flex-col sm:flex-row sm:items-end gap-3">
      <div class="flex-1 min-w-0">
        <label class="block text-xs font-medium text-gray-700 mb-1">
          {{ label }}
        </label>

        <!-- Select for enum-valued fields (basis / frequency / due_day_overflow) -->
        <select
          v-if="control === 'select'"
          v-model="draft"
          class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="field-editor-select"
        >
          <option v-for="opt in options" :key="opt.value" :value="opt.value">
            {{ opt.label }}
          </option>
        </select>

        <!-- Number for due_day / grace_days / deposit_months / prepaid_rent_months -->
        <input
          v-else-if="control === 'number'"
          v-model.number="draft"
          type="number"
          :min="min"
          :max="max"
          :placeholder="placeholder"
          class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="field-editor-number"
        />

        <!-- Multi-select for fee_codes (checkbox list seeded from catalog) -->
        <div
          v-else-if="control === 'fee-codes'"
          class="border border-gray-300 rounded-md max-h-48 overflow-y-auto p-2 bg-white"
          data-testid="field-editor-fee-codes"
        >
          <p v-if="availableFeeCodes.length === 0" class="text-xs text-gray-400 italic py-2">
            {{ t('customizations.financial.feeCatalog.empty') }}
          </p>
          <label
            v-for="opt in availableFeeCodes"
            :key="opt.code"
            class="flex items-center gap-2 py-1 cursor-pointer text-sm hover:bg-gray-50 rounded px-1"
          >
            <input
              type="checkbox"
              :value="opt.code"
              v-model="feeCodesArray"
              class="rounded text-primary-600 focus:ring-primary-500"
            />
            <span class="text-gray-900">{{ opt.label }}</span>
            <code class="font-mono text-[10px] text-gray-500 ml-auto">{{ opt.code }}</code>
          </label>
        </div>

        <p v-if="hint" class="mt-1 text-xs text-gray-500 italic">{{ hint }}</p>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <button
          type="button"
          class="px-3 py-1.5 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-60"
          data-testid="field-editor-cancel"
          :disabled="busy"
          @click="$emit('cancel')"
        >
          {{ t('customizations.financial.actions.cancel') }}
        </button>
        <button
          type="button"
          class="px-3 py-1.5 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-md disabled:opacity-60 disabled:cursor-not-allowed"
          data-testid="field-editor-save"
          :disabled="busy || !isDirty"
          @click="onSave"
        >
          {{ busy ? t('customizations.financial.saving') : t('customizations.financial.actions.save') }}
        </button>
      </div>
    </div>

    <p v-if="error" class="mt-2 text-xs text-red-600" data-testid="field-editor-error">
      {{ error }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

interface SelectOption {
  value: string
  label: string
}

interface FeeCodeOption {
  code: string
  label: string
}

const props = withDefaults(
  defineProps<{
    label: string
    control: 'select' | 'number' | 'fee-codes'
    initialValue: string | number | string[] | null | undefined
    options?: SelectOption[]
    availableFeeCodes?: FeeCodeOption[]
    min?: number
    max?: number
    placeholder?: string
    hint?: string
    busy?: boolean
    error?: string | null
  }>(),
  {
    options: () => [],
    availableFeeCodes: () => [],
    error: null,
  },
)

const emit = defineEmits<{
  (e: 'save', value: string | number | string[]): void
  (e: 'cancel'): void
}>()

const { t } = useI18n()

// Working draft. Reset whenever initialValue changes (i.e. the editor
// is opened for a different row).
const draft = ref<string | number | string[]>(initialDraft())
watch(
  () => props.initialValue,
  () => {
    draft.value = initialDraft()
  },
)

function initialDraft(): string | number | string[] {
  if (props.control === 'fee-codes') {
    return Array.isArray(props.initialValue) ? [...props.initialValue] : []
  }
  if (props.control === 'number') {
    return typeof props.initialValue === 'number' ? props.initialValue : 0
  }
  return typeof props.initialValue === 'string' ? props.initialValue : ''
}

// Two-way wrapper for the checkbox v-model when control is fee-codes.
const feeCodesArray = computed({
  get() {
    return draft.value as string[]
  },
  set(v: string[]) {
    draft.value = v
  },
})

const isDirty = computed(() => {
  if (props.control === 'fee-codes') {
    const a = (props.initialValue as string[] | null | undefined) ?? []
    const b = draft.value as string[]
    if (a.length !== b.length) return true
    return a.some((c, i) => c !== b[i])
  }
  return draft.value !== (props.initialValue ?? '')
})

function onSave() {
  emit('save', draft.value)
}
</script>
