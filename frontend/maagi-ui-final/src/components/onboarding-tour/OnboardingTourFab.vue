<script setup lang="ts">
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { Rocket } from 'lucide-vue-next'
import OnboardingTourPanel from './OnboardingTourPanel.vue'

const { store, isVisible } = useOnboardingTour()
</script>

<template>
  <!-- Tour FAB hidden — re-enable when tour guide is fully polished -->
  <div v-if="false && isVisible">
    <!-- Panel -->
    <OnboardingTourPanel />

    <!-- FAB -->
    <button
      class="fixed bottom-26 right-6 z-40 flex items-center gap-2 px-4 py-3 bg-primary text-white rounded-full shadow-lg hover:bg-primary-700 transition-all duration-200 hover:shadow-xl group"
      :class="{ 'animate-pulse-subtle': !store.isPanelOpen }"
      @click="store.togglePanel()"
    >
      <Rocket class="h-5 w-5" />
      <span class="text-sm font-medium">
        {{ store.progress.completed }}/{{ store.progress.total }}
      </span>
    </button>
  </div>
</template>

<style scoped>
@keyframes pulse-subtle {
  0%, 100% { box-shadow: 0 4px 14px rgba(6, 44, 37, 0.3); }
  50% { box-shadow: 0 4px 20px rgba(6, 44, 37, 0.6); }
}
.animate-pulse-subtle {
  animation: pulse-subtle 3s ease-in-out infinite;
}
</style>
