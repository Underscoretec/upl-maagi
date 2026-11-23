<script setup lang="ts">
import { computed } from 'vue'
import { Icon as IconifyIcon } from '@iconify/vue'

export interface IconProps {
  /**
   * Icon name in Iconify format:
   * - "lucide:wallet" - Lucide icon
   * - "mdi:wallet" - Material Design Icon
   * - "heroicons:wallet" - Heroicon
   * - "carbon:wallet" - Carbon Design System
   * - "tabler:wallet" - Tabler Icon
   * - And 150+ more icon sets!
   * 
   * Browse all icons at: https://icon-sets.iconify.design/
   */
  icon: string
  size?: number | string
  class?: string
  color?: string
}

const props = withDefaults(defineProps<IconProps>(), {
  size: 20,
})

const iconSize = computed(() => {
  if (typeof props.size === 'number') {
    return `${props.size}px`
  }
  return props.size
})
</script>

<template>
  <IconifyIcon
    :icon="icon"
    :width="iconSize"
    :height="iconSize"
    :class="class"
    :style="color ? { color } : undefined"
  />
</template>

