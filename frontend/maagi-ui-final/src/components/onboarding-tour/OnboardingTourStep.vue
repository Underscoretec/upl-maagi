<script setup lang="ts">
import { useTranslation } from 'i18next-vue'
import type { TourStep } from '@/stores/onboardingTour'
import {
  UserPlus,
  UserCheck,
  Home,
  FileSignature,
  Users,
  Receipt,
  Check,
  ChevronRight,
} from 'lucide-vue-next'

const props = defineProps<{
  step: TourStep
  index: number
  isComplete: boolean
  isCurrent: boolean
}>()

defineEmits<{
  navigate: [stepId: string]
}>()

const { t } = useTranslation()

const iconMap: Record<string, typeof UserPlus> = {
  UserPlus,
  UserCheck,
  Home,
  FileSignature,
  Users,
  Receipt,
}

const StepIcon = iconMap[props.step.icon]
</script>

<template>
  <button
    class="w-full flex items-center gap-3 px-4 py-3 rounded-lg text-left transition-colors group"
    :class="[
      isComplete
        ? 'bg-primary-50 dark:bg-primary-700/10 hover:bg-primary-100 dark:hover:bg-primary-700/20'
        : isCurrent
          ? 'bg-primary/5 dark:bg-primary/20 hover:bg-primary/10 dark:hover:bg-primary/30 ring-1 ring-primary/20'
          : 'hover:bg-muted/50',
    ]"
    @click="$emit('navigate', step.id)"
  >
    <!-- Step number / check -->
    <div
      class="flex-shrink-0 w-8 h-8 rounded-full flex items-center justify-center text-sm font-semibold"
      :class="[
        isComplete
          ? 'bg-primary-500 text-white'
          : isCurrent
            ? 'bg-primary text-white'
            : 'bg-muted text-muted-foreground',
      ]"
    >
      <Check v-if="isComplete" class="h-4 w-4" />
      <span v-else>{{ index + 1 }}</span>
    </div>

    <!-- Content -->
    <div class="flex-1 min-w-0">
      <p
        class="text-sm font-medium truncate"
        :class="[
          isComplete ? 'text-primary-700 dark:text-primary-400 line-through' : 'text-foreground',
        ]"
      >
        {{ t(step.titleKey) }}
      </p>
      <p class="text-xs text-muted-foreground truncate">
        {{ t(step.descriptionKey) }}
      </p>
    </div>

    <!-- Icon -->
    <component
      :is="StepIcon"
      v-if="StepIcon"
      class="flex-shrink-0 h-5 w-5 text-muted-foreground/50"
    />

    <!-- Arrow for current -->
    <ChevronRight
      v-if="isCurrent && !isComplete"
      class="flex-shrink-0 h-4 w-4 text-primary opacity-0 group-hover:opacity-100 transition-opacity"
    />
  </button>
</template>
