<template>
  <div class="inline-block">
    <button
      ref="trigger"
      type="button"
      class="flex h-11 w-11 items-center justify-center rounded-lg text-gray-600 hover:bg-gray-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
      aria-haspopup="menu"
      :aria-expanded="open"
      :aria-label="t('ownerDirectory.row.menuLabel', { name, reference })"
      :data-testid="`row-menu-${ownerId}`"
      @click.stop="toggle"
    >
      <EllipsisHorizontalIcon class="h-6 w-6" aria-hidden="true" />
    </button>

    <Teleport to="body">
      <div
        v-if="open"
        ref="menu"
        role="menu"
        :aria-label="t('ownerDirectory.row.menuLabel', { name, reference })"
        class="fixed z-[60] w-64 overflow-y-auto rounded-xl border border-gray-200 bg-white p-2 shadow-xl"
        :style="style"
        :data-placement="placement"
        data-testid="owner-row-menu"
        @keydown="onKeydown"
      >
        <div class="px-3 pb-2 pt-1">
          <p class="break-words text-base font-semibold text-gray-900">{{ name }}</p>
          <p class="mt-0.5 break-words text-xs text-gray-500">{{ [categoryLabel, reference].filter(Boolean).join(' / ') }}</p>
        </div>
        <template v-for="(group, gi) in groups" :key="gi">
          <div v-if="gi > 0" class="my-1 border-t border-gray-100" role="separator" />
          <button
            v-for="item in group"
            :key="item.id"
            type="button"
            role="menuitem"
            class="flex min-h-[44px] w-full items-center rounded-lg px-3 text-left text-sm focus:bg-gray-100 focus:outline-none"
            :class="item.danger ? 'font-semibold text-red-700 hover:bg-red-50 focus:bg-red-50' : 'text-gray-900 hover:bg-gray-50'"
            :data-testid="`row-action-${item.id}`"
            @click="choose(item.id)"
          >
            {{ item.label }}
          </button>
        </template>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
/**
 * Row actions of one owner, anchored to its ••• button (flips above near the bottom edge). Shows the
 * owner's name and reference, omits what the user may not do, returns focus to the trigger on Escape.
 */
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { EllipsisHorizontalIcon } from '@heroicons/vue/24/outline'

export type RowAction =
  | 'view' | 'edit' | 'add-property' | 'create-engagement' | 'statements' | 'payout' | 'representatives' | 'deactivate' | 'activate'

export interface RowPermissions {
  edit: boolean
  addProperty: boolean
  createEngagement: boolean
}

const props = defineProps<{
  ownerId: string
  name: string
  reference: string
  categoryLabel: string
  active: boolean
  can: RowPermissions
}>()
const emit = defineEmits<{ (e: 'action', id: RowAction): void }>()

const { t } = useI18n()
const open = ref(false)
const trigger = ref<HTMLButtonElement | null>(null)
const menu = ref<HTMLElement | null>(null)
const style = ref<Record<string, string>>({})
const placement = ref<'below' | 'above'>('below')

const groups = computed(() => {
  const l = (id: RowAction, key: string, danger = false) => ({ id, label: t(`ownerDirectory.menu.${key}`), danger })
  const out: Array<Array<{ id: RowAction; label: string; danger: boolean }>> = []
  const first = [l('view', 'view')]
  if (props.can.edit) first.push(l('edit', 'edit'))
  out.push(first)
  const second = []
  if (props.can.addProperty) second.push(l('add-property', 'addProperty'))
  if (props.can.createEngagement) second.push(l('create-engagement', 'createEngagement'))
  if (second.length) out.push(second)
  const third = [l('statements', 'statements'), l('payout', 'payout'), l('representatives', 'representatives')]
  out.push(third)
  if (props.can.edit) out.push([props.active ? l('deactivate', 'deactivate', true) : l('activate', 'activate')])
  return out
})

const MENU_WIDTH = 256

function position() {
  const r = trigger.value?.getBoundingClientRect()
  if (!r) return
  const vh = window.innerHeight
  const vw = window.innerWidth
  const height = menu.value?.offsetHeight ?? 380
  const spaceBelow = vh - r.bottom - 8
  const above = height > spaceBelow && r.top > spaceBelow
  placement.value = above ? 'above' : 'below'
  const left = Math.max(8, Math.min(vw - MENU_WIDTH - 8, r.right - MENU_WIDTH))
  const maxHeight = Math.max(160, (above ? r.top : spaceBelow) - 8)
  style.value = above
    ? { left: `${left}px`, bottom: `${vh - r.top + 4}px`, maxHeight: `${maxHeight}px` }
    : { left: `${left}px`, top: `${r.bottom + 4}px`, maxHeight: `${maxHeight}px` }
}

async function openMenu() {
  open.value = true
  await nextTick()
  position()
  menu.value?.querySelector<HTMLElement>('[role="menuitem"]')?.focus()
}

function close(returnFocus = true) {
  open.value = false
  if (returnFocus) nextTick(() => trigger.value?.focus())
}

function toggle() {
  if (open.value) close()
  else openMenu()
}

function choose(id: RowAction) {
  close(id === 'view' || id === 'edit' ? false : true)
  emit('action', id)
}

function items(): HTMLElement[] {
  return Array.from(menu.value?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])
}

function onKeydown(e: KeyboardEvent) {
  const list = items()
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

function onOutside(e: MouseEvent) {
  const target = e.target as Node
  if (menu.value?.contains(target) || trigger.value?.contains(target)) return
  close(false)
}
function onViewportChange(e?: Event) {
  if (e?.type === 'scroll' && menu.value?.contains(e.target as Node)) return
  close(false)
}

watch(open, (isOpen) => {
  if (isOpen) {
    document.addEventListener('mousedown', onOutside)
    window.addEventListener('resize', onViewportChange)
    window.addEventListener('scroll', onViewportChange, true)
  } else {
    document.removeEventListener('mousedown', onOutside)
    window.removeEventListener('resize', onViewportChange)
    window.removeEventListener('scroll', onViewportChange, true)
  }
})
onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onOutside)
  window.removeEventListener('resize', onViewportChange)
  window.removeEventListener('scroll', onViewportChange, true)
})
</script>
