<template>
  <footer
    class="fixed bottom-0 left-0 right-0 z-10 py-4 bg-white border-t border-zinc-200 rounded-b-2xl shadow-[0_-1px_3px_0_rgba(0,0,0,0.05)]"
    :class="contentPadding"
  >
    <!-- Two-button layout (edit/save forms) -->
    <div
      v-if="!progress"
      class="flex items-center gap-3"
      :class="[contentClass].filter(Boolean)"
    >
      <button
        v-if="showLeft && leftLabel"
        type="button"
        class="px-6 py-2.5 text-sm font-semibold uppercase tracking-wider text-zinc-700 bg-white border border-zinc-300 rounded-lg hover:bg-zinc-50 transition-colors"
        @click="$emit('left-click')"
      >
        {{ leftLabel }}
      </button>
      <div
        v-else-if="showLeft && $slots.left"
        class="flex items-center gap-2"
      >
        <slot name="left" />
      </div>
      <div
        v-else-if="progressVariant === 'center'"
        class="w-20 shrink-0"
      />
      <button
        v-if="rightLabel && !$slots.right"
        type="button"
        :disabled="rightDisabled"
        class="px-6 py-2.5 text-sm font-semibold bg-primary text-white rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors shadow-sm"
        @click="$emit('right-click')"
      >
        {{ rightLoading ? (rightLoadingLabel ?? rightLabel) : rightLabel }}
      </button>
      <div
        v-else-if="$slots.right"
        class="flex items-center gap-2"
      >
        <slot name="right" />
      </div>
    </div>

    <!-- Wizard layout with progress in center -->
    <div
      v-else-if="progress && progressVariant === 'center'"
      class="flex items-center justify-between w-full"
      :class="contentClass"
    >
      <button
        v-if="showLeft && leftLabel"
        type="button"
        class="px-6 py-2.5 text-sm font-semibold uppercase tracking-wider text-zinc-700 bg-white border border-zinc-300 rounded-lg hover:bg-zinc-50 transition-colors"
        @click="$emit('left-click')"
      >
        {{ leftLabel }}
      </button>
      <div
        v-else
        class="w-20 shrink-0"
      />
      <div class="flex-1 min-w-0 px-4 sm:px-8">
        <div class="flex items-center gap-1 mb-1.5">
          <div
            v-for="(_, index) in progress.totalSteps"
            :key="index"
            class="flex-1 h-1 rounded"
            :class="index + 1 <= progress.currentStep ? 'bg-primary' : 'bg-zinc-200'"
          />
        </div>
        <p
          v-if="progress.stepLabels?.length"
          class="text-sm font-medium text-zinc-700 text-center"
        >
          {{ progress.stepLabels[progress.currentStep - 1] }}
        </p>
      </div>
      <button
        v-if="rightLabel && !$slots.right"
        type="button"
        :disabled="rightDisabled"
        class="shrink-0 min-w-[120px] px-6 py-2.5 text-sm font-semibold bg-primary text-white rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors shadow-sm"
        @click="$emit('right-click')"
      >
        {{ rightLoading ? (rightLoadingLabel ?? rightLabel) : rightLabel }}
      </button>
      <div
        v-else-if="$slots.right"
        class="shrink-0"
      >
        <slot name="right" />
      </div>
    </div>

    <!-- Wizard layout with progress on left (e.g. CreateProspect, CreateLease) -->
    <div
      v-else
      class="flex items-center justify-between w-full"
      :class="contentClass"
    >
      <div class="flex items-center gap-4 shrink-0">
        <button
          v-if="showLeft && leftLabel"
          type="button"
          class="px-6 py-2.5 text-sm font-semibold uppercase tracking-wider text-zinc-700 bg-white border border-zinc-300 rounded-lg hover:bg-zinc-50 transition-colors"
          @click="$emit('left-click')"
        >
          {{ leftLabel }}
        </button>
        <div
          v-if="progress && progressVariant === 'left'"
          class="flex items-center gap-2"
        >
          <span class="text-sm text-zinc-600">
            {{ stepLabel }} {{ progress!.currentStep }} {{ ofLabel }} {{ progress!.totalSteps }}
          </span>
          <div class="flex gap-1">
            <div
              v-for="(_, step) in progress!.totalSteps"
              :key="step"
              class="h-2 w-8 rounded"
              :class="step + 1 <= progress!.currentStep ? 'bg-primary' : 'bg-zinc-200'"
            />
          </div>
        </div>
      </div>
      <div
        v-if="$slots.right"
        class="flex items-center gap-3"
      >
        <slot name="right" />
      </div>
      <button
        v-else-if="rightLabel"
        type="button"
        :disabled="rightDisabled"
        class="px-6 py-2.5 text-sm font-semibold bg-primary text-white rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors shadow-sm"
        @click="$emit('right-click')"
      >
        {{ rightLoading ? (rightLoadingLabel ?? rightLabel) : rightLabel }}
      </button>
    </div>
  </footer>
</template>

<script setup lang="ts">
/**
 * FormFixedFooter - Fixed footer component for forms with support for wizard progress
 * 
 * USAGE GUIDELINES:
 * 
 * Pattern 1: Long Onboarding Wizards (5+ steps)
 * - Use progressVariant="center"
 * - Include stepLabels array
 * - Shows full-width step progress bar with current step name
 * - Example: RenterOnboardingPage, OwnerOnboardingPage, CreatePropertyPage
 * 
 * ```vue
 * <FormFixedFooter
 *   :left-label="t('common.buttons.back')"
 *   :show-left="currentStep > 1" 
 *   :right-label="currentStep === totalSteps ? t('common.buttons.submit') : t('common.buttons.next')"
 *   :progress="{ totalSteps, currentStep, stepLabels }"
 *   progress-variant="center"
 *   @left-click="previousStep"
 *   @right-click="currentStep === totalSteps ? handleComplete() : nextStep()"
 * />
 * ```
 * 
 * Pattern 2: Short Creation Wizards (3-4 steps)
 * - Use progressVariant="left"
 * - Shows compact "Step N of M" counter on left side
 * - Example: CreateProspectPage, CreateLeasePage, CreateTemplatePage  
 * 
 * ```vue
 * <FormFixedFooter
 *   :progress="{ totalSteps, currentStep }"
 *   progress-variant="left"
 *   :progress-step-label="t('common.step', 'Step')"
 *   :progress-of-label="t('common.of', 'of')"
 *   content-class="max-w-4xl mx-auto"
 * >
 *   <template #right>
 *     <button @click="previousStep" v-if="currentStep > 1">Previous</button>
 *     <button @click="nextStep">Next</button>
 *   </template>
 * </FormFixedFooter>
 * ```
 * 
 * Pattern 3: Simple Edit Forms (no wizard steps)
 * - No progress prop
 * - Simple two-button layout (Cancel / Save)
 * - Example: RenterEditPage, OwnerEditPage, EditLeasePage
 * 
 * ```vue
 * <FormFixedFooter
 *   left-label="Cancel"
 *   right-label="Save Changes"
 *   :right-disabled="!isFormValid || isSaving"
 *   :right-loading="isSaving"
 *   @left-click="handleCancel"
 *   @right-click="handleSave"
 * />
 * ```
 */
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'

export interface FormFixedFooterProgress {
  totalSteps: number
  currentStep: number
  stepLabels?: string[]
}

const props = withDefaults(
  defineProps<{
    /** Label for the left (back/cancel) button */
    leftLabel?: string
    /** Whether to show the left button (e.g. when step > 1) */
    showLeft?: boolean
    /** Label for the primary (right) button */
    rightLabel?: string
    /** Shown when primary is loading */
    rightLoadingLabel?: string
    /** Whether the primary button is in loading state */
    rightLoading?: boolean
    /** Whether the primary button is disabled */
    rightDisabled?: boolean
    /** Progress state for wizard steps; variant 'center' = bar in middle, 'left' = step N of M on left */
    progress?: FormFixedFooterProgress
    /** 'center' = progress bar in middle (default), 'left' = step indicator on left */
    progressVariant?: 'center' | 'left'
    /** Padding on the footer: 'normal' (px-6) or 'wide' (px-16) */
    padding?: 'normal' | 'wide'
    /** Extra class for the inner content wrapper (e.g. max-w-4xl mx-auto) */
    contentClass?: string
    /** Step label for progress variant left, e.g. "Step" */
    progressStepLabel?: string
    /** "of" label for progress variant left */
    progressOfLabel?: string
  }>(),
  {
    showLeft: true,
    rightLoading: false,
    rightDisabled: false,
    progressVariant: 'center',
    padding: 'normal',
    contentClass: undefined,
    progressStepLabel: undefined,
    progressOfLabel: undefined,
  }
)

defineEmits<{
  'left-click': []
  'right-click': []
}>()

const { t } = useTranslation()

const stepLabel = computed(() => props.progressStepLabel || t('common.step', 'Step'))
const ofLabel = computed(() => props.progressOfLabel || t('common.of', 'of'))

const contentPadding = computed(() =>
  props.padding === 'wide' ? 'px-16' : 'px-6'
)
const contentClass = computed(() => {
  if (props.contentClass) return props.contentClass
  if (props.progress) return undefined
  return 'max-w-4xl mx-auto justify-end'
})
</script>

