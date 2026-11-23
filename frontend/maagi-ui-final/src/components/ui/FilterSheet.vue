<script setup lang="ts">
/**
 * Premium filter sidebar: active filters summary at top, content slot, footer with
 * Clear (ghost) + Apply. Use with FilterChipGroup and ActiveFilterChips for a surgical
 * filter experience.
 */
import { X } from 'lucide-vue-next'
import { useTranslation } from 'i18next-vue'

const { t } = useTranslation()

interface Props {
  isOpen: boolean
  /** Show "Clear filters" as ghost button in footer (default true). */
  showClearInFooter?: boolean
  /** Optional result count to show in footer, e.g. "124 results". */
  resultCount?: number
  /** When true, show loading/shimmer hint in footer. */
  isLoading?: boolean
}

withDefaults(defineProps<Props>(), {
  showClearInFooter: true,
  isLoading: false,
})

const emit = defineEmits<{
  close: []
  apply: []
  clear: []
}>()

const close = () => emit('close')
const apply = () => emit('apply')
const clear = () => emit('clear')
</script>

<template>
  <!-- Overlay -->
  <div v-if="isOpen" class="fixed inset-0 z-[60] bg-black/50 transition-opacity" @click="close" />

  <!-- Sheet -->
  <div
    :class="[
      'fixed right-0 top-0 z-[60] flex h-full w-full flex-col overflow-y-auto border-l border-[#E2E8F0] bg-white shadow-lg transition-transform duration-300 ease-in-out sm:max-w-md',
      isOpen ? 'translate-x-0' : 'translate-x-full',
    ]"
  >
    <!-- Header -->
    <div class="flex shrink-0 items-center justify-between border-b border-[#E2E8F0] p-4">
      <h2 class="text-lg font-semibold text-[#0F172A]">{{ t('common.filters', 'Filters') }}</h2>
      <button
        type="button"
        class="rounded-md p-2 text-[#64748B] transition-colors hover:bg-[#F1F5F9] hover:text-[#0F172A]"
        aria-label="Close filters"
        @click="close"
      >
        <X class="h-5 w-5" />
      </button>
    </div>

    <!-- Active filters summary (below title) -->
    <div v-if="$slots.summary" class="shrink-0 border-b border-[#E2E8F0] px-4 py-3">
      <slot name="summary" />
    </div>

    <!-- Content -->
    <div class="min-h-0 flex-1 overflow-y-auto p-4">
      <slot />
    </div>

    <!-- Footer: Clear (ghost) + Apply -->
    <div class="shrink-0 border-t border-[#E2E8F0] bg-[#F8FAFC] px-4 py-4">
      <div v-if="resultCount !== undefined && !isLoading" class="mb-3 text-xs text-[#64748B]">
        {{ t('common.resultCount', { count: resultCount, defaultValue: `${resultCount} results` }) }}
      </div>
      <div class="flex gap-3">
        <button
          v-if="showClearInFooter"
          type="button"
          class="flex-1 rounded-lg border border-[#E2E8F0] bg-white px-4 py-2.5 text-sm font-medium text-[#64748B] transition-colors hover:bg-[#F1F5F9] hover:text-[#0F172A]"
          @click="clear"
        >
          {{ t('common.clearFilters', 'Clear filters') }}
        </button>
        <button
          type="button"
          class="flex-1 rounded-lg bg-primary px-4 py-2.5 text-sm font-medium text-white transition-colors hover:bg-primary-700"
          :disabled="isLoading"
          @click="apply"
        >
          {{ isLoading ? t('common.applying', 'Applying…') : t('common.applyFilters', 'Apply Filters') }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
@media (max-width: 640px) {
  .sm\:max-w-md {
    max-width: 100%;
  }
}
</style>
