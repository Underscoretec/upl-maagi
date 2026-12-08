<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'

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
  <!-- Decorative: the page itself shows when it is ready. -->
  <div
    class="pointer-events-none fixed inset-x-0 top-0 z-60 h-0.5"
    aria-hidden="true"
    data-testid="route-progress"
    :data-state="state"
  >
    <div
      class="h-full bg-primary ease-out motion-reduce:transition-none"
      :class="{
        'w-0 opacity-0': state === 'idle',
        // Creeps to 80% while waiting, so a slow load still looks alive.
        'w-4/5 opacity-100 transition-[width] duration-[8000ms]': state === 'loading',
        'w-full opacity-0 transition-[width,opacity] duration-300': state === 'done',
      }"
    />
  </div>
</template>
