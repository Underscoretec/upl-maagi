<template>
  <div class="inline-block" @click.stop>
    <button
      ref="trigger"
      type="button"
      class="p-1.5 rounded-md text-gray-500 hover:bg-gray-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
      aria-haspopup="menu"
      :aria-expanded="open"
      :aria-label="label"
      :title="label"
      data-testid="row-actions"
      @click="toggle"
      @keydown.down.prevent="openMenu"
    >
      <EllipsisVerticalIcon class="h-5 w-5" aria-hidden="true" />
    </button>

    <Teleport to="body">
      <template v-if="open">
        <div class="fixed inset-0 z-40" @click="close()"></div>
        <div
          ref="menu"
          role="menu"
          :aria-label="label"
          class="fixed z-50 w-52 rounded-md bg-white shadow-lg ring-1 ring-black/5 py-1"
          :style="{ top: `${pos.top}px`, left: `${pos.left}px` }"
          @keydown="onKeydown"
        >
          <template v-for="(item, i) in items" :key="item.key">
            <div v-if="item.separatorBefore && i > 0" class="my-1 border-t border-gray-100" role="separator"></div>
            <button
              type="button"
              role="menuitem"
              tabindex="-1"
              class="w-full text-left px-4 py-2 text-sm flex items-center gap-2 focus:outline-none focus:bg-gray-100 hover:bg-gray-50"
              :class="toneClass(item.tone)"
              :data-testid="`action-${item.key}`"
              @click="choose(item.key)"
            >
              <component :is="item.icon" v-if="item.icon" class="h-4 w-4" aria-hidden="true" />
              {{ item.label }}
            </button>
          </template>
        </div>
      </template>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, type Component } from 'vue'
import { EllipsisVerticalIcon } from '@heroicons/vue/24/outline'

export interface RowAction {
  key: string
  label: string
  icon?: Component
  tone?: 'default' | 'primary' | 'warning' | 'danger'
  separatorBefore?: boolean
}

defineProps<{ label: string; items: RowAction[] }>()
const emit = defineEmits<{ (e: 'select', key: string): void }>()

const open = ref(false)
const trigger = ref<HTMLButtonElement | null>(null)
const menu = ref<HTMLElement | null>(null)
const pos = ref({ top: 0, left: 0 })

function toneClass(tone?: string) {
  return tone === 'danger' ? 'text-red-600' : tone === 'warning' ? 'text-yellow-700' : tone === 'primary' ? 'text-primary-700' : 'text-gray-700'
}

function menuItems(): HTMLElement[] {
  return Array.from(menu.value?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])
}

async function openMenu() {
  const rect = trigger.value?.getBoundingClientRect()
  if (rect) {
    const width = 208
    const height = 280
    const below = window.innerHeight - rect.bottom
    pos.value = {
      top: below < height ? Math.max(8, rect.top - height - 4) : rect.bottom + 4,
      left: Math.max(8, Math.min(rect.right - width, window.innerWidth - width - 8))
    }
  }
  open.value = true
  document.addEventListener('keydown', onDocKeydown)
  await nextTick()
  menuItems()[0]?.focus()
}

function close(returnFocus = true) {
  open.value = false
  document.removeEventListener('keydown', onDocKeydown)
  if (returnFocus) trigger.value?.focus()
}

function toggle() {
  if (open.value) close()
  else openMenu()
}

function choose(key: string) {
  close()
  emit('select', key)
}

function onDocKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    e.preventDefault()
    close()
  }
}

function onKeydown(e: KeyboardEvent) {
  const list = menuItems()
  const idx = list.indexOf(document.activeElement as HTMLElement)
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    list[(idx + 1) % list.length]?.focus()
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    list[(idx - 1 + list.length) % list.length]?.focus()
  } else if (e.key === 'Home') {
    e.preventDefault()
    list[0]?.focus()
  } else if (e.key === 'End') {
    e.preventDefault()
    list[list.length - 1]?.focus()
  } else if (e.key === 'Tab') {
    close(false)
  }
}

onBeforeUnmount(() => document.removeEventListener('keydown', onDocKeydown))
</script>
