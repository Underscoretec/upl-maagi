<template>
  <div>
    <p v-if="!fileIds.length" class="text-sm text-gray-400">
      {{ t('expenses.receipts.none') }}
    </p>
    <ul
      v-else
      class="grid grid-cols-3 sm:grid-cols-4 gap-2"
      :aria-label="t('expenses.receipts.thumbnailGrid')"
    >
      <li
        v-for="fileId in fileIds"
        :key="fileId"
        class="relative group aspect-square"
      >
        <div
          class="h-full rounded border border-gray-200 bg-gray-50 flex items-center justify-center overflow-hidden"
        >
          <DocumentIcon class="h-8 w-8 text-gray-400" aria-hidden="true" />
        </div>
        <button
          v-if="canRemove"
          type="button"
          :aria-label="t('expenses.receipts.remove')"
          class="absolute top-0.5 right-0.5 hidden group-hover:flex h-5 w-5 items-center justify-center rounded-full bg-red-600 text-white focus:outline-none focus-visible:ring-2 focus-visible:ring-red-400"
          @click="emit('remove', fileId)"
        >
          <XMarkIcon class="h-3 w-3" aria-hidden="true" />
        </button>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { DocumentIcon, XMarkIcon } from '@heroicons/vue/24/outline'

defineProps<{
  fileIds: string[]
  canRemove?: boolean
}>()

const emit = defineEmits<{
  (e: 'remove', fileId: string): void
}>()

const { t } = useI18n()
</script>
