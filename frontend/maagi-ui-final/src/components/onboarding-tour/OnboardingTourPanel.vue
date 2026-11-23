<script setup lang="ts">
import { useTranslation } from 'i18next-vue'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { TOUR_STEPS } from '@/stores/onboardingTour'
import OnboardingTourStep from './OnboardingTourStep.vue'
import { Card, CardContent } from '@/components/ui/card'
import { X, PartyPopper } from 'lucide-vue-next'

const { t } = useTranslation()
const { store, navigateToStep } = useOnboardingTour()

function handleNavigate(stepId: string) {
  navigateToStep(stepId)
  store.togglePanel()
}
</script>

<template>
  <Transition
    enter-active-class="transition duration-200 ease-out"
    enter-from-class="opacity-0 translate-y-4"
    enter-to-class="opacity-100 translate-y-0"
    leave-active-class="transition duration-150 ease-in"
    leave-from-class="opacity-100 translate-y-0"
    leave-to-class="opacity-0 translate-y-4"
  >
    <Card
      v-if="store.isPanelOpen"
      class="fixed bottom-20 right-6 z-50 w-[380px] max-h-[70vh] shadow-2xl !rounded-2xl overflow-hidden"
    >
      <!-- Header -->
      <div class="flex items-center justify-between px-5 pt-5 pb-3">
        <div>
          <h3 class="text-base font-semibold text-foreground">
            {{ t('onboardingTour.title') }}
          </h3>
          <p class="text-xs text-muted-foreground mt-0.5">
            {{ t('onboardingTour.progress', { completed: store.progress.completed, total: store.progress.total }) }}
          </p>
        </div>
        <button
          class="p-1.5 rounded-lg hover:bg-muted transition-colors"
          @click="store.togglePanel()"
        >
          <X class="h-4 w-4 text-muted-foreground" />
        </button>
      </div>

      <!-- Progress bar -->
      <div class="px-5 pb-3">
        <div class="h-1.5 bg-muted rounded-full overflow-hidden">
          <div
            class="h-full bg-primary rounded-full transition-all duration-500 ease-out"
            :style="{ width: `${(store.progress.completed / store.progress.total) * 100}%` }"
          />
        </div>
      </div>

      <!-- Steps list -->
      <CardContent class="px-3 pb-3 pt-0 overflow-y-auto max-h-[calc(70vh-160px)]">
        <div v-if="store.isAllComplete" class="flex flex-col items-center py-6 text-center">
          <PartyPopper class="h-10 w-10 text-primary-500 mb-3" />
          <p class="text-sm font-medium text-foreground">
            {{ t('onboardingTour.allComplete') }}
          </p>
        </div>
        <div v-else class="space-y-1">
          <OnboardingTourStep
            v-for="(step, idx) in TOUR_STEPS"
            :key="step.id"
            :step="step"
            :index="idx"
            :is-complete="store.completedStepIds.includes(step.id)"
            :is-current="store.currentStep?.id === step.id"
            @navigate="handleNavigate"
          />
        </div>
      </CardContent>

      <!-- Footer -->
      <div class="px-5 py-3 border-t border-border">
        <button
          class="text-xs text-muted-foreground hover:text-foreground transition-colors"
          @click="store.dismiss()"
        >
          {{ t('onboardingTour.dismiss') }}
        </button>
      </div>
    </Card>
  </Transition>
</template>
