<template>
  <div
    class="flex flex-wrap items-center gap-2 rounded-xl bg-blue-50 p-2"
    role="toolbar"
    :aria-label="t('ownerDirectory.bulk.label')"
    data-testid="owner-bulk-bar"
  >
    <p class="min-w-[7rem] flex-1 px-2 text-base font-semibold text-primary-700" data-testid="bulk-selected">
      {{ t('ownerDirectory.bulk.selected', { count }) }}
    </p>
    <button v-for="a in actions" :key="a.id" type="button" class="bulk-btn" :data-testid="`bulk-${a.id}`" @click="emit('action', a.id)">
      {{ a.label }}
    </button>
    <button type="button" class="bulk-btn" data-testid="bulk-clear" @click="emit('clear')">{{ t('ownerDirectory.bulk.clear') }}</button>
  </div>
</template>

<script setup lang="ts">
/** Appears after a selection and replaces the toolbar: Export, Assign contact, Add to group, status. */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{
  count: number
  canActivate: boolean
  canDeactivate: boolean
  canEdit: boolean
}>()
const emit = defineEmits<{
  (e: 'action', id: 'export' | 'assign-contact' | 'add-to-group' | 'deactivate' | 'activate'): void
  (e: 'clear'): void
}>()
const { t } = useI18n()

const actions = computed(() => {
  const list: Array<{ id: 'export' | 'assign-contact' | 'add-to-group' | 'deactivate' | 'activate'; label: string }> = [
    { id: 'export', label: t('ownerDirectory.bulk.export') },
  ]
  if (props.canEdit) {
    list.push({ id: 'assign-contact', label: t('ownerDirectory.bulk.assignContact') })
    list.push({ id: 'add-to-group', label: t('ownerDirectory.bulk.addToGroup') })
    if (props.canDeactivate) list.push({ id: 'deactivate', label: t('ownerDirectory.bulk.deactivate') })
    if (props.canActivate) list.push({ id: 'activate', label: t('ownerDirectory.bulk.activate') })
  }
  return list
})
</script>

<style scoped>
.bulk-btn {
  @apply inline-flex min-h-[44px] items-center justify-center rounded-lg border border-gray-200 bg-white px-4 text-sm font-semibold text-gray-900 hover:bg-gray-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500;
}
</style>
