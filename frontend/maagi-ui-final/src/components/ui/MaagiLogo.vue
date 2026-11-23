<script setup lang="ts">
interface Props {
  size?: 'sm' | 'md' | 'lg' | 'xl'
  variant?: 'full' | 'icon' | 'text'
  class?: string
}

const props = withDefaults(defineProps<Props>(), {
  size: 'md',
  variant: 'full',
  class: '',
})

const iconSizeClasses = {
  sm: 'w-6 h-6',
  md: 'w-8 h-8',
  lg: 'w-12 h-12',
  xl: 'w-16 h-16',
}

const textSizeClasses = {
  sm: 'text-base',
  md: 'text-lg',
  lg: 'text-2xl',
  xl: 'text-3xl',
}
</script>

<template>
  <div :class="['flex items-center gap-3', props.class]">
    <!-- Icon Mark — Refined property mark -->
    <div
      v-if="variant === 'full' || variant === 'icon'"
      :class="iconSizeClasses[size]"
    >
      <svg viewBox="0 0 48 48" fill="none" xmlns="http://www.w3.org/2000/svg" class="w-full h-full">
        <rect width="48" height="48" rx="14" class="fill-primary" />
        <!-- Clean modern house with softer proportions -->
        <path d="M14 32V20L24 13L34 20V32H14Z" fill="white" stroke="white" stroke-width="2.5" stroke-linejoin="round" />
        <!-- Door -->
        <rect x="20.5" y="26" width="7" height="6" rx="1" class="fill-primary" />
        <!-- Tiny window accent -->
        <rect x="29" y="23" width="3.5" height="3.5" rx="0.75" fill="#DBEAFE" />
      </svg>
    </div>

    <!-- Wordmark -->
    <span
      v-if="variant === 'full' || variant === 'text'"
      :class="[
        'font-semibold text-zinc-900 dark:text-zinc-100',
        textSizeClasses[size],
      ]"
      style="font-family: var(--font-display, 'Inter'), system-ui, sans-serif; letter-spacing: -0.02em;"
    >MAAGI</span>
  </div>
</template>
