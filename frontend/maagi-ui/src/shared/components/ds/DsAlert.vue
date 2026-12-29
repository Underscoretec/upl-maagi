<script setup lang="ts">
/**
 * DsAlert: a banner for something the user should act on (missing records, a returned filing). Title, optional
 * description (default slot) and an `actions` slot for one button. Tones: warning (default), danger, info.
 * Warning and danger are announced (role=alert is too loud for a page load, so role=status).
 */
import { computed } from 'vue'
import { ExclamationTriangleIcon, InformationCircleIcon } from '@heroicons/vue/24/outline'

const props = withDefaults(defineProps<{ title: string; tone?: 'warning' | 'danger' | 'info' }>(), { tone: 'warning' })

const STYLES = {
  warning: { box: 'border-warning-200 bg-warning-50', title: 'text-warning-700', icon: 'text-warning-700' },
  danger: { box: 'border-danger-200 bg-danger-50', title: 'text-danger-700', icon: 'text-danger-700' },
  info: { box: 'border-primary-200 bg-info-50', title: 'text-info-700', icon: 'text-info-700' },
}
const s = computed(() => STYLES[props.tone])
</script>

<template>
  <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border px-4 py-3" :class="s.box" role="status">
    <div class="flex min-w-0 items-start gap-3">
      <component :is="tone === 'info' ? InformationCircleIcon : ExclamationTriangleIcon" class="mt-0.5 h-5 w-5 flex-none" :class="s.icon" aria-hidden="true" />
      <div class="min-w-0">
        <p class="text-body font-semibold" :class="s.title">{{ title }}</p>
        <div v-if="$slots.default" class="mt-0.5 text-small text-secondary-700"><slot /></div>
      </div>
    </div>
    <div v-if="$slots.actions" class="flex flex-none items-center gap-2"><slot name="actions" /></div>
  </div>
</template>
