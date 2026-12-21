<template>
  <component
    :is="to ? 'router-link' : 'button'"
    v-bind="to ? { to } : { type: 'button', disabled }"
    :aria-label="label"
    :title="label"
    class="inline-flex items-center justify-center rounded-md p-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
    :class="toneClasses"
    @click.stop
  >
    <slot />
  </component>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'

const props = withDefaults(
  defineProps<{
    /** Accessible name and tooltip (already translated). */
    label: string
    to?: RouteLocationRaw
    disabled?: boolean
    tone?: 'default' | 'primary' | 'warning' | 'danger'
    /** Filled primary button look (main action of a screen). */
    solid?: boolean
  }>(),
  { tone: 'default', disabled: false, solid: false }
)

const toneClasses = computed(() => {
  if (props.solid) return 'bg-primary-600 text-white hover:bg-primary-700 p-2'
  switch (props.tone) {
    case 'primary': return 'text-primary-600 hover:bg-primary-50'
    case 'warning': return 'text-yellow-600 hover:bg-yellow-50'
    case 'danger': return 'text-red-600 hover:bg-red-50'
    default: return 'text-gray-500 hover:bg-gray-100 hover:text-gray-700'
  }
})
</script>
