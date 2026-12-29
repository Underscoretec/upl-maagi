<template>
  <div class="inline-block">
    <button
      ref="trigger"
      type="button"
      class="flex h-11 w-11 items-center justify-center rounded-lg text-gray-600 hover:bg-gray-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
      aria-haspopup="menu"
      :aria-expanded="open"
      :aria-label="label"
      :data-testid="testid"
      @click.stop="toggle"
    >
      <EllipsisHorizontalIcon class="h-6 w-6" aria-hidden="true" />
    </button>
    <Teleport to="body">
      <div
        v-if="open"
        ref="menu"
        role="menu"
        :aria-label="label"
        class="fixed z-[60] w-56 overflow-y-auto rounded-xl border border-gray-200 bg-white p-2 shadow-xl"
        :style="style"
        @keydown="onKeydown"
      >
        <p v-if="title" class="px-3 pb-2 pt-1 text-base font-semibold text-gray-900 break-words">{{ title }}</p>
        <button
          v-for="item in items"
          :key="item.id"
          type="button"
          role="menuitem"
          class="flex min-h-[44px] w-full items-center rounded-lg px-3 text-left text-sm focus:outline-none"
          :class="item.danger ? 'font-medium text-red-700 hover:bg-red-50 focus:bg-red-50' : 'text-gray-900 hover:bg-gray-50 focus:bg-gray-100'"
          :data-testid="`menu-action-${item.id}`"
          @click="choose(item.id)"
        >
          {{ item.label }}
        </button>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
/** A ••• menu anchored to its button (flips above near the bottom edge), keyboard operable, focus returns on close. */
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { EllipsisHorizontalIcon } from '@heroicons/vue/24/outline'

export interface ActionMenuItem {
  id: string
  label: string
  danger?: boolean
}

defineProps<{ label: string; title?: string; items: ActionMenuItem[]; testid?: string }>()
const emit = defineEmits<{ (e: 'action', id: string): void }>()

const open = ref(false)
const trigger = ref<HTMLButtonElement | null>(null)
const menu = ref<HTMLElement | null>(null)
const style = ref<Record<string, string>>({})
const WIDTH = 224

function position() {
  const r = trigger.value?.getBoundingClientRect()
  if (!r) return
  const vh = window.innerHeight
  const below = vh - r.bottom - 8
  const height = menu.value?.offsetHeight ?? 200
  const above = height > below && r.top > below
  const left = Math.max(8, Math.min(window.innerWidth - WIDTH - 8, r.right - WIDTH))
  style.value = above ? { left: `${left}px`, bottom: `${vh - r.top + 4}px` } : { left: `${left}px`, top: `${r.bottom + 4}px` }
}

async function toggle() {
  open.value = !open.value
  if (open.value) {
    await nextTick()
    position()
    menu.value?.querySelector<HTMLElement>('[role="menuitem"]')?.focus()
  }
}

function close(returnFocus = true) {
  open.value = false
  if (returnFocus) nextTick(() => trigger.value?.focus())
}

function choose(id: string) {
  close()
  emit('action', id)
}

function onKeydown(e: KeyboardEvent) {
  const list = Array.from(menu.value?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])
  const i = list.indexOf(document.activeElement as HTMLElement)
  if (e.key === 'Escape') {
    e.preventDefault()
    e.stopPropagation()
    close()
  } else if (e.key === 'ArrowDown') {
    e.preventDefault()
    list[(i + 1) % list.length]?.focus()
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    list[(i - 1 + list.length) % list.length]?.focus()
  } else if (e.key === 'Tab') close(false)
}

function onOutside(e: MouseEvent) {
  const t = e.target as Node
  if (!menu.value?.contains(t) && !trigger.value?.contains(t)) close(false)
}
const onViewport = (e?: Event) => {
  if (e?.type === 'scroll' && menu.value?.contains(e.target as Node)) return
  close(false)
}

watch(open, (isOpen) => {
  const fn = isOpen ? 'addEventListener' : 'removeEventListener'
  document[fn]('mousedown', onOutside)
  window[fn]('resize', onViewport)
  window[fn]('scroll', onViewport, true)
})
onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onOutside)
  window.removeEventListener('resize', onViewport)
  window.removeEventListener('scroll', onViewport, true)
})
</script>
