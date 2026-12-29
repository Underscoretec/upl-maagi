<script setup lang="ts">
/**
 * DsTabs: tablist with roving tabindex and arrow / Home / End keys. v-model is the active value.
 * Optional per-tab `icon` (component) and `count` (badge). Each tab has id `${idPrefix}-tab-${value}` and aria-controls `${idPrefix}-panel-${value}`; give your
 * panel role="tabpanel" with that id and aria-labelledby.
 */
import { ref } from 'vue'
import type { DsTabItem } from './types'

const props = withDefaults(defineProps<{ modelValue: string; tabs: DsTabItem[]; idPrefix?: string; ariaLabel?: string }>(), {
  idPrefix: 'ds',
})
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()
const list = ref<HTMLElement | null>(null)

function enabled() {
  return props.tabs.filter((t) => !t.disabled)
}
function select(value: string, focus = false) {
  emit('update:modelValue', value)
  if (focus) Array.from(list.value?.querySelectorAll<HTMLElement>('[data-value]') ?? []).find((el) => el.dataset.value === value)?.focus()
}
function onKeydown(e: KeyboardEvent) {
  const items = enabled()
  const i = items.findIndex((t) => t.value === props.modelValue)
  let next = -1
  if (e.key === 'ArrowRight') next = (i + 1) % items.length
  else if (e.key === 'ArrowLeft') next = (i - 1 + items.length) % items.length
  else if (e.key === 'Home') next = 0
  else if (e.key === 'End') next = items.length - 1
  if (next < 0) return
  e.preventDefault()
  select(items[next].value, true)
}
</script>

<template>
  <div ref="list" role="tablist" :aria-label="ariaLabel" class="flex gap-1 overflow-x-auto border-b border-line" @keydown="onKeydown">
    <button
      v-for="t in tabs"
      :key="t.value"
      :id="`${idPrefix}-tab-${t.value}`"
      :data-value="t.value"
      type="button"
      role="tab"
      :aria-selected="t.value === modelValue"
      :aria-controls="`${idPrefix}-panel-${t.value}`"
      :tabindex="t.value === modelValue ? 0 : -1"
      :disabled="t.disabled"
      class="-mb-px inline-flex h-control-sm flex-none items-center gap-2 whitespace-nowrap border-b-2 px-3 text-small font-medium transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/40 disabled:cursor-not-allowed disabled:opacity-50"
      :class="t.value === modelValue ? 'border-primary-600 text-primary-700' : 'border-transparent text-secondary-500 hover:text-secondary-800'"
      @click="select(t.value)"
    >
      <component :is="t.icon" v-if="t.icon" class="h-4 w-4 flex-none" aria-hidden="true" />
      {{ t.label }}
      <span
        v-if="t.count !== undefined"
        class="rounded-full px-1.5 text-[11px] font-semibold tabular-nums leading-4"
        :class="t.value === modelValue ? 'bg-primary-50 text-primary-700' : 'bg-secondary-100 text-secondary-600'"
      >{{ t.count }}</span>
    </button>
  </div>
</template>
