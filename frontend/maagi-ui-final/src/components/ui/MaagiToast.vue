<script setup lang="ts">
import { computed } from 'vue'
import { Check, X, AlertTriangle, Info } from 'lucide-vue-next'

const props = defineProps<{
  type: 'success' | 'error' | 'warning' | 'info'
  message: string
}>()

const emit = defineEmits<{ close: [] }>()

const config = computed(() => {
  switch (props.type) {
    case 'success':
      return {
        icon: Check,
        iconBg: 'bg-primary-50 dark:bg-primary-500/10',
        iconColor: 'text-primary dark:text-primary-400',
        iconBorder: 'border-primary-200 dark:border-primary-500/20',
        accent: 'bg-primary-500',
      }
    case 'error':
      return {
        icon: X,
        iconBg: 'bg-rose-50 dark:bg-rose-500/10',
        iconColor: 'text-rose-600 dark:text-rose-400',
        iconBorder: 'border-rose-200 dark:border-rose-500/20',
        accent: 'bg-rose-500',
      }
    case 'warning':
      return {
        icon: AlertTriangle,
        iconBg: 'bg-amber-50 dark:bg-amber-500/10',
        iconColor: 'text-amber-600 dark:text-amber-400',
        iconBorder: 'border-amber-200 dark:border-amber-500/20',
        accent: 'bg-amber-500',
      }
    case 'info':
    default:
      return {
        icon: Info,
        iconBg: 'bg-primary-50 dark:bg-primary-500/10',
        iconColor: 'text-primary dark:text-primary-400',
        iconBorder: 'border-primary-200 dark:border-primary-500/20',
        accent: 'bg-primary-500',
      }
  }
})
</script>

<template>
  <div class="maagi-toast-body relative flex items-center gap-3 pl-4 pr-3 py-3 bg-white dark:bg-zinc-900 border border-slate-200 dark:border-zinc-700/80 rounded-xl shadow-lg min-w-[280px] max-w-[380px] overflow-hidden">
    <!-- Left accent line -->
    <div class="absolute left-0 top-2 bottom-2 w-[3px] rounded-full" :class="config.accent" />

    <!-- Icon -->
    <div
      class="flex-shrink-0 w-8 h-8 rounded-lg border flex items-center justify-center"
      :class="[config.iconBg, config.iconColor, config.iconBorder]"
    >
      <component :is="config.icon" class="w-4 h-4" :stroke-width="2" />
    </div>

    <!-- Message -->
    <p class="flex-1 text-sm font-medium text-slate-700 dark:text-zinc-200 leading-snug">
      {{ message }}
    </p>

    <!-- Close -->
    <button
      type="button"
      class="flex-shrink-0 p-1 rounded-md text-slate-300 dark:text-zinc-600 hover:text-slate-500 dark:hover:text-zinc-400 transition-colors"
      @click="emit('close')"
    >
      <X class="w-3.5 h-3.5" :stroke-width="2.5" />
    </button>
  </div>
</template>

<style scoped>
.maagi-toast-body {
  animation: maagi-in 0.18s ease-out forwards;
}
@keyframes maagi-in {
  from { opacity: 0; transform: translateX(20px); }
  to   { opacity: 1; transform: translateX(0); }
}
</style>
