<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { TrashIcon } from '@heroicons/vue/24/outline'

const props = defineProps<{
  selectedCount: number
}>()

const emit = defineEmits<{
  delete: []
}>()

const { t } = useI18n()
</script>

<template>
  <div
    v-if="props.selectedCount > 0"
    class="sticky top-0 z-10 flex items-center justify-between bg-primary-50 border border-primary-200 rounded-lg px-4 py-2 mb-4"
    role="region"
    :aria-label="t('documents.hub.bulkActions.selected', { count: props.selectedCount })"
  >
    <span class="text-sm font-medium text-primary-700">
      {{ t('documents.hub.bulkActions.selected', { count: props.selectedCount }) }}
    </span>
    <div class="flex gap-2">
      <button
        type="button"
        class="inline-flex items-center gap-1 rounded-md bg-red-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-red-500 focus:ring-offset-1"
        @click="emit('delete')"
      >
        <TrashIcon class="h-4 w-4" aria-hidden="true" />
        {{ t('documents.hub.bulkActions.deleteSelected', { count: props.selectedCount }) }}
      </button>
    </div>
  </div>
</template>
