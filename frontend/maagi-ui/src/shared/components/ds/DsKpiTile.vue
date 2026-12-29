<script setup lang="ts">
/**
 * DsKpiTile: label + big value (+ optional icon, hint). With `interactive` it renders a <button>
 * (aria-pressed reflects `selected`) and emits `select`; otherwise it is a static <div>.
 * `action` is a link-style tile without a value: icon + label + chevron, always a <button>
 * (`selected` rotates the chevron and highlights it; pass aria-haspopup / aria-expanded as attributes).
 * `shortLabel` replaces the label under 640 px. `compact` (true, or 'mobile' = only under 640 px) is a tighter
 * layout for a scrollable one-row strip: no hint, smaller icon and value, tile does not shrink.
 */
const props = withDefaults(
  defineProps<{
    label: string
    shortLabel?: string
    value?: string | number
    hint?: string
    selected?: boolean
    interactive?: boolean
    action?: boolean
    compact?: boolean | 'mobile'
  }>(),
  { selected: false, interactive: false, action: false, compact: false },
)
const emit = defineEmits<{ (e: 'select'): void }>()
import { ChevronRightIcon } from '@heroicons/vue/20/solid'

const isButton = () => props.interactive || props.action
const compactClass = () => {
  if (props.compact === true) return 'flex-none p-3 gap-2.5'
  if (props.compact === 'mobile') return 'max-sm:w-auto max-sm:flex-none max-sm:gap-2.5 max-sm:p-3'
  return ''
}
</script>

<template>
  <component
    :is="isButton() ? 'button' : 'div'"
    :type="isButton() ? 'button' : undefined"
    :aria-pressed="props.interactive && !props.action ? props.selected : undefined"
    class="flex w-full gap-3 rounded-xl border p-4 text-left shadow-card transition-colors"
    :class="[
      props.action ? 'items-center justify-between' : 'items-start',
      props.selected ? 'border-primary-500 bg-surface-selected' : 'border-line bg-white',
      isButton()
        ? 'cursor-pointer hover:border-primary-300 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/40'
        : '',
      compactClass(),
    ]"
    @click="isButton() && emit('select')"
  >
    <span class="flex min-w-0 items-center gap-3" :class="props.action ? '' : 'items-start'">
      <span
        v-if="$slots.icon"
        class="inline-flex h-10 w-10 flex-none items-center justify-center rounded-lg bg-primary-50 text-primary-600"
        :class="props.compact === true ? '!h-8 !w-8' : props.compact === 'mobile' ? 'max-sm:!h-8 max-sm:!w-8' : ''"
        aria-hidden="true"
      >
        <slot name="icon" />
      </span>
      <span class="min-w-0" :class="props.compact === true ? 'whitespace-nowrap' : props.compact === 'mobile' ? 'max-sm:whitespace-nowrap' : ''">
        <template v-if="props.action">
          <span class="block text-small font-medium text-ink">
            <template v-if="props.shortLabel"><span class="hidden sm:inline">{{ props.label }}</span><span class="sm:hidden">{{ props.shortLabel }}</span></template>
            <template v-else>{{ props.label }}</template>
          </span>
        </template>
        <template v-else>
          <span class="block truncate text-small font-medium text-secondary-500">{{ props.label }}</span>
          <span
            class="mt-0.5 block text-2xl font-semibold tabular-nums tracking-tight text-ink"
            :class="props.compact === true ? '!text-xl' : props.compact === 'mobile' ? 'max-sm:!text-xl' : ''"
          >{{ props.value }}</span>
          <span
            v-if="props.hint"
            class="mt-0.5 block text-caption text-secondary-500"
            :class="props.compact === true ? 'hidden' : props.compact === 'mobile' ? 'max-sm:hidden' : ''"
          >{{ props.hint }}</span>
        </template>
      </span>
    </span>
    <ChevronRightIcon
      v-if="props.action"
      class="h-4 w-4 flex-none text-secondary-500 transition-transform"
      :class="props.selected ? 'rotate-90' : ''"
      aria-hidden="true"
    />
  </component>
</template>
