<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'

import { Progress } from '@/components/ui/progress'
import { navigating } from '@/router/progress'

/**
 * A thin bar at the top of the page while a page change takes long enough to
 * notice: loading a page's code, the session check. Data loading inside a page
 * has its own skeletons (docs/DEVELOPMENT_GUIDE.md §5), so it does not show here.
 */

/** Faster page changes never show the bar, so it does not flicker. */
const SHOW_AFTER_MS = 200
const FADE_MS = 300

const state = ref<'idle' | 'loading' | 'done'>('idle')
let showTimer: ReturnType<typeof setTimeout> | undefined
let hideTimer: ReturnType<typeof setTimeout> | undefined

watch(navigating, (busy) => {
  clearTimeout(showTimer)
  if (busy) {
    clearTimeout(hideTimer)
    showTimer = setTimeout(() => (state.value = 'loading'), SHOW_AFTER_MS)
  } else if (state.value === 'loading') {
    state.value = 'done'
    hideTimer = setTimeout(() => (state.value = 'idle'), FADE_MS)
  }
})

onBeforeUnmount(() => {
  clearTimeout(showTimer)
  clearTimeout(hideTimer)
})
</script>

<template>
  <!-- Decorative: the page itself shows when it is ready. The shadcn Progress, as a thin top bar. -->
  <div
    class="pointer-events-none fixed inset-x-0 top-0 z-60"
    aria-hidden="true"
    data-testid="route-progress"
    :data-state="state"
  >
    <Progress
      :model-value="state === 'idle' ? 0 : state === 'loading' ? 80 : 100"
      class="h-0.5 rounded-none bg-transparent **:data-[slot=progress-indicator]:ease-out motion-reduce:**:data-[slot=progress-indicator]:transition-none"
      :class="{
        'opacity-0': state !== 'loading',
        // Creeps to 80% while waiting, so a slow load still looks alive.
        '**:data-[slot=progress-indicator]:duration-[8000ms]': state === 'loading',
        'transition-opacity duration-300 **:data-[slot=progress-indicator]:duration-300':
          state === 'done',
        '**:data-[slot=progress-indicator]:duration-0': state === 'idle',
      }"
    />
  </div>
</template>
