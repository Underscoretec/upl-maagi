<script setup lang="ts">
import { computed } from 'vue'
import Icon from '@/components/ui/Icon.vue'

export interface ImagePlaceholderProps {
  /**
   * Size variant for the placeholder
   */
  size?: 'sm' | 'md' | 'lg' | 'xl'
  /**
   * Custom width (overrides size)
   */
  width?: string | number
  /**
   * Custom height (overrides size)
   */
  height?: string | number
  /**
   * Aspect ratio (e.g., '16/9', '4/3', '1/1')
   */
  aspectRatio?: string
  /**
   * Additional CSS classes
   */
  class?: string
  /**
   * Icon to display (default: building icon)
   */
  icon?: string
  /**
   * Text to display below icon
   */
  text?: string
}

const props = withDefaults(defineProps<ImagePlaceholderProps>(), {
  size: 'md',
  aspectRatio: undefined,
  icon: 'mdi:image-outline',
  text: undefined,
})

const sizeClasses = {
  sm: { icon: 24, text: 'text-xs' },
  md: { icon: 40, text: 'text-sm' },
  lg: { icon: 64, text: 'text-base' },
  xl: { icon: 96, text: 'text-lg' },
}

const sizeConfig = computed(() => sizeClasses[props.size])

const containerStyle = computed(() => {
  const style: Record<string, string> = {}
  if (props.width) {
    style.width = typeof props.width === 'number' ? `${props.width}px` : props.width
  }
  if (props.height) {
    style.height = typeof props.height === 'number' ? `${props.height}px` : props.height
  }
  if (props.aspectRatio) {
    style.aspectRatio = props.aspectRatio
  }
  return style
})
</script>

<template>
  <div
    :class="[
      'relative flex items-center justify-center bg-gradient-to-br from-zinc-100 to-zinc-200 dark:from-zinc-800 dark:to-zinc-900 overflow-hidden',
      props.class,
    ]"
    :style="containerStyle"
  >
    <!-- Decorative Pattern -->
    <div
      class="absolute inset-0 opacity-5"
      style="background-image: repeating-linear-gradient(45deg, transparent, transparent 10px, rgba(0,0,0,0.1) 10px, rgba(0,0,0,0.1) 20px);"
    ></div>

    <!-- Content -->
    <div class="relative z-10 flex flex-col items-center justify-center text-center p-4">
      <!-- Icon -->
      <div
        class="mb-2 p-3 rounded-full bg-white/60 dark:bg-zinc-800/60 backdrop-blur-sm shadow-sm"
      >
        <Icon :icon="icon" :size="sizeConfig.icon" class="text-zinc-400 dark:text-zinc-500" />
      </div>

      <!-- Text (optional) -->
      <p
        v-if="text"
        :class="[
          'text-zinc-500 dark:text-zinc-400 font-medium max-w-xs',
          sizeConfig.text,
        ]"
      >
        {{ text }}
      </p>
    </div>
  </div>
</template>

