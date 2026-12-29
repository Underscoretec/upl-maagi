<script setup lang="ts">
/**
 * DsDrawer: right-side panel (size sm 400 px default, md 440 px, lg 560 px).
 * Optional `subtitle` and `testid` (data-testid on the panel). role=dialog + aria-modal, focus moves in on open,
 * Tab is trapped, Escape and the scrim close it, focus returns to the opener. Slots: default, footer, headerExtra.
 * Pass translated `closeLabel`.
 */
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'

const props = withDefaults(
  defineProps<{
    modelValue: boolean
    title: string
    subtitle?: string
    closeLabel?: string
    size?: 'sm' | 'md' | 'lg'
    testid?: string
  }>(),
  { closeLabel: 'Close', size: 'sm' },
)
const SIZE_CLASS = { sm: 'max-w-[400px]', md: 'max-w-[440px]', lg: 'max-w-[560px]' } as const
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void; (e: 'close'): void }>()

const panel = ref<HTMLElement | null>(null)
let opener: HTMLElement | null = null
const FOCUSABLE = 'a[href],button:not([disabled]),input:not([disabled]),select:not([disabled]),textarea:not([disabled]),[tabindex]:not([tabindex="-1"])'

function close() {
  emit('update:modelValue', false)
  emit('close')
}
function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    e.stopPropagation()
    close()
    return
  }
  if (e.key !== 'Tab' || !panel.value) return
  const items = Array.from(panel.value.querySelectorAll<HTMLElement>(FOCUSABLE))
  if (!items.length) {
    e.preventDefault()
    return
  }
  const first = items[0]
  const last = items[items.length - 1]
  const active = document.activeElement
  if (e.shiftKey && (active === first || !panel.value.contains(active))) {
    e.preventDefault()
    last.focus()
  } else if (!e.shiftKey && (active === last || !panel.value.contains(active))) {
    e.preventDefault()
    first.focus()
  }
}

watch(
  () => props.modelValue,
  async (open) => {
    if (open) {
      opener = document.activeElement as HTMLElement | null
      await nextTick()
      const target = panel.value?.querySelector<HTMLElement>('[data-autofocus]') ?? panel.value?.querySelector<HTMLElement>(FOCUSABLE)
      target?.focus()
    } else if (opener) {
      opener.focus?.()
      opener = null
    }
  },
  { immediate: true },
)
onBeforeUnmount(() => opener?.focus?.())
</script>

<template>
  <Teleport to="body">
    <div v-if="modelValue" class="fixed inset-0 z-[60]" @keydown="onKeydown">
      <div class="absolute inset-0 bg-secondary-900/30" data-testid="ds-drawer-scrim" aria-hidden="true" @click="close" />
      <aside
        ref="panel"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
        :data-testid="testid"
        class="absolute inset-y-0 right-0 flex w-full flex-col bg-white shadow-drawer"
        :class="SIZE_CLASS[size]"
      >
        <header class="flex items-start justify-between gap-3 border-b border-line px-5 py-4">
          <div class="min-w-0">
            <h2 class="text-section-title text-ink">{{ title }}</h2>
            <p v-if="subtitle" class="mt-0.5 text-small text-secondary-500">{{ subtitle }}</p>
            <slot name="headerExtra" />
          </div>
          <button
            type="button"
            class="-mr-2 inline-flex h-control-sm w-control-sm flex-none items-center justify-center rounded-lg text-secondary-500 hover:bg-secondary-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/40"
            :aria-label="closeLabel"
            @click="close"
          >
            <XMarkIcon class="h-5 w-5" aria-hidden="true" />
          </button>
        </header>
        <div class="min-h-0 flex-1 overflow-y-auto px-5 py-4"><slot /></div>
        <footer v-if="$slots.footer" class="flex items-center justify-end gap-2 border-t border-line px-5 py-3">
          <slot name="footer" />
        </footer>
      </aside>
    </div>
  </Teleport>
</template>
