<script setup lang="ts">
/**
 * Row of removable chips showing currently applied filters (e.g. "Status: Inactive ×").
 * Renders at top of filter panel below title.
 */
import { X } from 'lucide-vue-next'
import { useTranslation } from 'i18next-vue'
const { t } = useTranslation()

export interface ActiveChip {
  id: string
  label: string
  /** e.g. "Status: Inactive" */
  summary?: string
}

defineProps<{
  chips: ActiveChip[]
}>()

const emit = defineEmits<{
  remove: [id: string]
  clearAll: []
}>()
</script>

<template>
  <div v-if="chips.length > 0" class="space-y-2">
    <div class="flex items-center justify-between gap-2">
      <span class="text-xs font-medium text-[#64748B]">
        {{ chips.length }} {{ t('common.labels.activeFilter', 'active filter') }}{{ chips.length === 1 ? '' : 's' }}
      </span>
    </div>
    <div class="flex flex-wrap gap-2">
      <span
        v-for="chip in chips"
        :key="chip.id"
        class="inline-flex items-center gap-1.5 rounded-md border border-[#E2E8F0] bg-[#F8FAFC] px-2.5 py-1 text-xs font-medium text-[#475569]"
      >
        {{ chip.summary ?? chip.label }}
        <button
          type="button"
          class="rounded p-0.5 hover:bg-[#E2E8F0] hover:text-[#0F172A] transition-colors"
          :aria-label="`Remove ${chip.label}`"
          @click="emit('remove', chip.id)"
        >
          <X class="h-3 w-3" />
        </button>
      </span>
    </div>
  </div>
</template>
