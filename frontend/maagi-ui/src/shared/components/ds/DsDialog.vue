<script setup lang="ts">
/**
 * DsDialog: centred modal on desktop, bottom sheet under 640 px. role=dialog + aria-modal labelled by the title,
 * focus moves to the first control of the body (or [data-autofocus]), Tab is trapped, Escape and the scrim
 * close it, focus returns to the opener and the page behind does not scroll. Slots: default, footer.
 * Pass translated `closeLabel`. `testid` lands on the panel.
 */
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'

const props = withDefaults(
  defineProps<{
    open: boolean
    title: string
    subtitle?: string
    size?: 'sm' | 'md' | 'lg'
    testid?: string
    closeLabel?: string
  }>(),
  { size: 'md', closeLabel: 'Close' },
)
const emit = defineEmits<{ (e: 'update:open', v: boolean): void; (e: 'close'): void }>()

const SIZE_CLASS = { sm: 'sm:max-w-sm', md: 'sm:max-w-lg', lg: 'sm:max-w-2xl' } as const
const panel = ref<HTMLElement | null>(null)
const body = ref<HTMLElement | null>(null)
const titleId = `ds-dialog-title-${Math.random().toString(36).slice(2, 9)}`
let opener: HTMLElement | null = null
let previousOverflow: string | null = null
let previousPadding = ''
const FOCUSABLE = 'a[href],button:not([disabled]),input:not([disabled]),select:not([disabled]),textarea:not([disabled]),[tabindex]:not([tabindex="-1"])'

function close() {
  emit('update:open', false)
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
function lockScroll(lock: boolean) {
  const style = document.body.style
  if (lock) {
    if (previousOverflow !== null) return
    previousOverflow = style.overflow
    previousPadding = style.paddingRight
    // Keep the layout width stable: the scrollbar disappears, so pad the body by its width.
    const gap = window.innerWidth - document.documentElement.clientWidth
    if (gap > 0) style.paddingRight = `${gap}px`
    style.overflow = 'hidden'
  } else if (previousOverflow !== null) {
    style.overflow = previousOverflow
    style.paddingRight = previousPadding
    previousOverflow = null
  }
}

watch(
  () => props.open,
  async (isOpen) => {
    if (isOpen) {
      opener = document.activeElement as HTMLElement | null
      lockScroll(true)
      await nextTick()
      const target =
        panel.value?.querySelector<HTMLElement>('[data-autofocus]') ??
        body.value?.querySelector<HTMLElement>(FOCUSABLE) ??
        panel.value?.querySelector<HTMLElement>(FOCUSABLE)
      target?.focus()
    } else {
      lockScroll(false)
      if (opener) {
        const el = opener
        opener = null
        await nextTick()
        if (document.contains(el)) el.focus()
      }
    }
  },
  { immediate: true, flush: 'post' },
)
onBeforeUnmount(() => {
  lockScroll(false)
  opener?.focus?.()
})
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="fixed inset-0 z-[70]" @keydown="onKeydown">
      <div class="absolute inset-0 bg-secondary-900/30" data-testid="ds-dialog-scrim" aria-hidden="true" @click="close" />
      <div
        ref="panel"
        role="dialog"
        aria-modal="true"
        :aria-labelledby="titleId"
        :data-testid="testid"
        class="absolute inset-x-0 bottom-0 flex max-h-[92vh] w-full flex-col rounded-t-2xl bg-white shadow-drawer sm:inset-auto sm:left-1/2 sm:top-1/2 sm:max-h-[85vh] sm:-translate-x-1/2 sm:-translate-y-1/2 sm:rounded-2xl"
        :class="SIZE_CLASS[size]"
      >
        <header class="flex items-start justify-between gap-3 border-b border-line px-5 py-4">
          <div class="min-w-0">
            <h2 :id="titleId" class="text-section-title text-ink">{{ title }}</h2>
            <p v-if="subtitle" class="mt-0.5 text-small text-secondary-500">{{ subtitle }}</p>
          </div>
          <button
            type="button"
            class="-mr-2 inline-flex h-control-sm w-control-sm flex-none items-center justify-center rounded-lg text-secondary-500 hover:bg-secondary-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/40"
            :aria-label="closeLabel"
            data-testid="ds-dialog-close"
            @click="close"
          >
            <XMarkIcon class="h-5 w-5" aria-hidden="true" />
          </button>
        </header>
        <div ref="body" class="min-h-0 flex-1 overflow-y-auto px-5 py-4"><slot /></div>
        <footer v-if="$slots.footer" class="flex items-center justify-end gap-2 border-t border-line px-5 py-3">
          <slot name="footer" />
        </footer>
      </div>
    </div>
  </Teleport>
</template>
