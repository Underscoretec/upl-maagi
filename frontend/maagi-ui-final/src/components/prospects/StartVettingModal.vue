<script setup lang="ts">
/**
 * Start Vetting modal — PoC parity, our visual language.
 *
 * Replaces the PoC's two-field form (dropdown + checkbox) with two selectable
 * cards (Standard / Expedited) so the choice + its consequence are visible at
 * a glance. The auto-approve toggle sits under the cards as a single line
 * with a tight helper sentence.
 */
import { ref, computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { X, Check } from 'lucide-vue-next'

interface Props {
  isOpen: boolean
  prospectName?: string
  isSubmitting?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  prospectName: '',
  isSubmitting: false,
})

const emit = defineEmits<{
  close: []
  submit: [payload: { workflow_type: 'standard' | 'expedited'; auto_approve: boolean }]
}>()

const { t } = useTranslation()

const workflowType = ref<'standard' | 'expedited'>('standard')
const autoApprove = ref(false)

watch(
  () => props.isOpen,
  (open) => {
    if (open) {
      workflowType.value = 'standard'
      autoApprove.value = false
    }
  },
)

// Computed in script so Vue's template parser doesn't choke on the
// `{{name}}` placeholder string nested inside an outer mustache.
const subtitleLabel = computed(() =>
  props.prospectName
    ? (t('prospects.vetting.startVettingFor', {
        name: props.prospectName,
        defaultValue: 'Choose how to vet {{name}}.',
      }) as string)
    : t('prospects.vetting.startVettingConfirm', 'Choose how to vet this applicant.'),
)

const workflowOptions = computed(() => [
  {
    value: 'standard' as const,
    label: t('prospects.vetting.workflowStandardLabel', 'Standard'),
    description: t(
      'prospects.vetting.workflowStandardDesc',
      'Full checks — ID, employment, income, references, credit & background. Manual review at the end.',
    ),
  },
  {
    value: 'expedited' as const,
    label: t('prospects.vetting.workflowExpeditedLabel', 'Expedited'),
    description: t(
      'prospects.vetting.workflowExpeditedDesc',
      'Fast-track — ID and employment only. Use when the prospect is referred or pre-screened.',
    ),
  },
])

function handleSubmit() {
  if (props.isSubmitting) return
  emit('submit', {
    workflow_type: workflowType.value,
    auto_approve: autoApprove.value,
  })
}
</script>

<template>
  <Transition
    enter-active-class="transition ease-out duration-150"
    enter-from-class="opacity-0"
    enter-to-class="opacity-100"
    leave-active-class="transition ease-in duration-100"
    leave-from-class="opacity-100"
    leave-to-class="opacity-0"
  >
    <div
      v-if="isOpen"
      class="fixed inset-0 z-[80] flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
      @click.self="emit('close')"
    >
      <div
        class="relative w-full max-w-md bg-card rounded-2xl shadow-xl border border-border overflow-hidden flex flex-col"
      >
        <!-- Header -->
        <div class="flex items-start justify-between gap-3 px-6 py-4 border-b border-border">
          <div class="min-w-0">
            <h2 class="text-base font-semibold text-foreground">
              {{ t('prospects.vetting.startVetting', 'Start Vetting') }}
            </h2>
            <p class="text-sm text-muted-foreground mt-0.5">
              {{ subtitleLabel }}
            </p>
          </div>
          <button
            type="button"
            class="p-2 -m-1 rounded-md hover:bg-muted transition-colors shrink-0"
            @click="emit('close')"
          >
            <X class="w-5 h-5 text-muted-foreground" />
          </button>
        </div>

        <!-- Body -->
        <div class="px-6 py-5 space-y-4">
          <ul class="space-y-2">
            <li v-for="opt in workflowOptions" :key="opt.value">
              <label
                :class="[
                  'flex items-start gap-3 p-3 rounded-lg border cursor-pointer transition-all duration-150 ease-out active:scale-[0.99]',
                  workflowType === opt.value
                    ? 'border-primary bg-primary/5 ring-1 ring-primary/30 shadow-sm'
                    : 'border-border bg-card hover:border-primary/30 hover:bg-muted/30 hover:shadow-sm',
                ]"
              >
                <input
                  v-model="workflowType"
                  type="radio"
                  :value="opt.value"
                  class="mt-1 accent-primary"
                />
                <div class="min-w-0 flex-1">
                  <p class="text-sm font-medium text-foreground">{{ opt.label }}</p>
                  <p class="text-[11px] text-muted-foreground mt-0.5 leading-snug">
                    {{ opt.description }}
                  </p>
                </div>
              </label>
            </li>
          </ul>

          <label
            class="flex items-start gap-2.5 p-3 rounded-lg border border-border bg-muted/20 cursor-pointer"
          >
            <input
              v-model="autoApprove"
              type="checkbox"
              class="mt-0.5 accent-primary"
            />
            <span class="min-w-0">
              <span class="block text-sm font-medium text-foreground">
                {{ t('prospects.vetting.autoApprove', 'Auto-approve if all checks pass') }}
              </span>
              <span class="block text-[11px] text-muted-foreground mt-0.5">
                {{ t('prospects.vetting.autoApproveHint', 'Skip the manual review step when the vetting workflow passes every check.') }}
              </span>
            </span>
          </label>
        </div>

        <!-- Footer -->
        <div class="flex items-center justify-end gap-2 px-6 py-3 border-t border-border bg-card">
          <button
            type="button"
            class="px-4 py-2 rounded-lg border border-border bg-card hover:bg-muted text-sm font-medium transition-colors"
            @click="emit('close')"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="button"
            :disabled="isSubmitting"
            class="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg bg-primary text-white hover:bg-primary/90 text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            @click="handleSubmit"
          >
            <span v-if="isSubmitting" class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent" />
            <Check v-else class="w-4 h-4" />
            {{ isSubmitting
              ? t('common.labels.loading', 'Working…')
              : t('prospects.vetting.startVetting', 'Start Vetting') }}
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>
