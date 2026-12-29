<script setup lang="ts">
/**
 * DsCard: white surface, 1 px #E2E8F0 border, 12 px radius, card shadow.
 * Exposes `el` (root element ref). Slots: header (replaces the default header), title, actions, default, footer.
 */
import { ref } from 'vue'

const root = ref<HTMLElement | null>(null)
/** The root element, e.g. to measure its width with a ResizeObserver: `card.value?.el`. */
defineExpose({ el: root })

withDefaults(
  defineProps<{ title?: string; subtitle?: string; padding?: 'none' | 'md'; as?: string }>(),
  { padding: 'md', as: 'section' },
)
</script>

<template>
  <component :is="as" ref="root" class="rounded-xl border border-line bg-white shadow-card">
    <slot name="header">
      <header
        v-if="title || $slots.title || $slots.actions"
        class="flex flex-wrap items-center justify-between gap-3 border-b border-line px-5 py-4"
      >
        <div class="min-w-0">
          <h2 class="text-card-title text-ink">
            <slot name="title">{{ title }}</slot>
          </h2>
          <p v-if="subtitle" class="mt-0.5 text-small text-secondary-500">{{ subtitle }}</p>
        </div>
        <div v-if="$slots.actions" class="flex flex-none items-center gap-2"><slot name="actions" /></div>
      </header>
    </slot>
    <div :class="padding === 'md' ? 'p-5' : ''"><slot /></div>
    <footer v-if="$slots.footer" class="border-t border-line px-5 py-3"><slot name="footer" /></footer>
  </component>
</template>
