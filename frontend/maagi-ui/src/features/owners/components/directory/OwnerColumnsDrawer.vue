<template>
  <DsDrawer :model-value="open" :title="t('ownerDirectory.columns.title')" :close-label="t('common.close')" @close="emit('close')">
    <template #headerExtra><p class="mt-1 text-small text-secondary-500">{{ t('ownerDirectory.columns.subtitle') }}</p></template>
    <div data-testid="owner-columns-drawer">
    <ul class="divide-y divide-gray-100" data-testid="owner-columns-list">
      <li class="flex min-h-[48px] items-center gap-3 py-1">
        <span class="w-5 flex-none" aria-hidden="true" />
        <input type="checkbox" checked disabled class="h-5 w-5 rounded border-gray-300" :aria-label="t('ownerDirectory.table.owner')" />
        <span class="flex-1 text-sm font-semibold text-gray-900">{{ t('ownerDirectory.table.owner') }}</span>
        <span class="text-xs text-gray-500">{{ t('ownerDirectory.columns.fixed') }}</span>
      </li>

      <li
        v-for="(key, i) in draft.order"
        :key="key"
        class="flex min-h-[48px] items-center gap-2 py-1"
        :class="dragOver === key ? 'bg-blue-50' : ''"
        draggable="true"
        :data-testid="`column-row-${key}`"
        @dragstart="onDragStart($event, key)"
        @dragover.prevent="dragOver = key"
        @dragleave="dragOver = null"
        @drop.prevent="onDrop(key)"
        @dragend="dragOver = null"
      >
        <span class="w-5 flex-none cursor-grab select-none text-gray-400" aria-hidden="true">⋮⋮</span>
        <input
          :id="`col-${key}`"
          type="checkbox"
          class="h-5 w-5 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
          :checked="draft.visible.includes(key)"
          :data-testid="`column-toggle-${key}`"
          @change="toggle(key)"
        />
        <label :for="`col-${key}`" class="min-w-0 flex-1 cursor-pointer text-sm font-semibold text-gray-900">
          {{ t(`ownerDirectory.table.${key}`) }}
          <span v-if="draft.visible.includes(key) && hiddenByWidth.includes(key)" class="block text-xs font-normal text-gray-500">
            {{ t('ownerDirectory.columns.hiddenByWidth') }}
          </span>
        </label>
        <button
          type="button"
          class="move-btn"
          :disabled="i === 0"
          :aria-label="t('ownerDirectory.columns.moveUp', { column: t(`ownerDirectory.table.${key}`) })"
          :data-testid="`column-up-${key}`"
          @click="move(key, -1)"
        >
          <ChevronUpIcon class="h-4 w-4" aria-hidden="true" />
        </button>
        <button
          type="button"
          class="move-btn"
          :disabled="i === draft.order.length - 1"
          :aria-label="t('ownerDirectory.columns.moveDown', { column: t(`ownerDirectory.table.${key}`) })"
          :data-testid="`column-down-${key}`"
          @click="move(key, 1)"
        >
          <ChevronDownIcon class="h-4 w-4" aria-hidden="true" />
        </button>
      </li>

      <li class="flex min-h-[48px] items-center gap-3 py-1">
        <span class="w-5 flex-none" aria-hidden="true" />
        <input type="checkbox" checked disabled class="h-5 w-5 rounded border-gray-300" :aria-label="t('ownerDirectory.table.actions')" />
        <span class="flex-1 text-sm font-semibold text-gray-900">{{ t('ownerDirectory.table.actions') }}</span>
        <span class="text-xs text-gray-500">{{ t('ownerDirectory.columns.fixed') }}</span>
      </li>
    </ul>

    </div>
    <template #footer>
      <DsButton variant="secondary" class="flex-1" data-testid="columns-restore" @click="restore">{{ t('ownerDirectory.columns.restore') }}</DsButton>
      <DsButton class="flex-1" data-testid="columns-save" @click="save">{{ t('ownerDirectory.columns.save') }}</DsButton>
    </template>
  </DsDrawer>
</template>

<script setup lang="ts">
/**
 * Column settings: Owner and Actions are fixed; the others can be shown, hidden and reordered (drag
 * or Move up / Move down). Changes stay a draft until "Save columns"; "Restore defaults" stages the
 * original layout.
 */
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronDownIcon, ChevronUpIcon } from '@heroicons/vue/20/solid'
import {
  defaultColumnPrefs,
  dropColumn,
  moveColumn,
  type ColumnPrefs,
  type OptionalColumn,
} from '../../utils/ownerDirectory'
import { DsButton, DsDrawer } from '@/shared/components/ds'

const props = defineProps<{ open: boolean; prefs: ColumnPrefs; hiddenByWidth: OptionalColumn[] }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'save', prefs: ColumnPrefs): void }>()

const { t } = useI18n()
const draft = reactive<ColumnPrefs>(defaultColumnPrefs())
const dragging = ref<OptionalColumn | null>(null)
const dragOver = ref<OptionalColumn | null>(null)

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      draft.order = [...props.prefs.order]
      draft.visible = [...props.prefs.visible]
    }
  },
  { immediate: true },
)

function toggle(key: OptionalColumn) {
  draft.visible = draft.visible.includes(key) ? draft.visible.filter((k) => k !== key) : [...draft.visible, key]
}
function move(key: OptionalColumn, delta: -1 | 1) {
  draft.order = moveColumn(draft.order, key, delta)
}
function onDragStart(e: DragEvent, key: OptionalColumn) {
  dragging.value = key
  e.dataTransfer?.setData('text/plain', key)
}
function onDrop(target: OptionalColumn) {
  if (dragging.value) draft.order = dropColumn(draft.order, dragging.value, target)
  dragging.value = null
  dragOver.value = null
}
function restore() {
  const d = defaultColumnPrefs()
  draft.order = d.order
  draft.visible = d.visible
}
function save() {
  emit('save', { order: [...draft.order], visible: [...draft.visible] })
}
</script>

<style scoped>
.move-btn {
  @apply flex h-9 w-9 flex-none items-center justify-center rounded-lg border border-gray-200 text-gray-600 hover:bg-gray-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 disabled:cursor-not-allowed disabled:opacity-40;
}
</style>
