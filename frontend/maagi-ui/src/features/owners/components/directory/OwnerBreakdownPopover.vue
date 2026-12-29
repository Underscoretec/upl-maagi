<template>
  <div
    ref="root"
    role="dialog"
    :aria-label="t('ownerDirectory.breakdown.title')"
    class="absolute right-0 top-full z-30 mt-2 w-full max-w-full rounded-2xl border border-gray-200 bg-white p-5 shadow-xl sm:w-[26rem]"
    data-testid="owner-breakdown"
    @keydown.esc.stop="emit('close')"
  >
    <div class="flex items-start justify-between gap-3">
      <div class="min-w-0">
        <h2 class="text-lg font-semibold text-gray-900">{{ t('ownerDirectory.breakdown.title') }}</h2>
        <p class="mt-1 text-sm text-gray-500">
          {{ t('ownerDirectory.breakdown.subtitle', { count: summary.total }) }}
          <span aria-hidden="true"> · </span>
          {{ t('ownerDirectory.breakdown.hint') }}
        </p>
      </div>
      <button
        type="button"
        class="-mr-2 -mt-2 flex h-11 w-11 flex-none items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
        :aria-label="t('common.close')"
        @click="emit('close')"
      >
        <XMarkIcon class="h-5 w-5" aria-hidden="true" />
      </button>
    </div>

    <ul class="mt-3 space-y-0.5">
      <li v-for="row in rows" :key="row.code">
        <button
          type="button"
          class="grid min-h-[44px] w-full grid-cols-[minmax(0,1fr)_5rem_2.5rem_1rem] items-center gap-3 rounded-lg px-2 py-2 text-left hover:bg-gray-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 sm:grid-cols-[minmax(0,1fr)_7rem_2.5rem_1rem]"
          :aria-label="t('ownerDirectory.breakdown.filterBy', { label: categoryLabel(row.code), count: row.count })"
          :data-testid="`breakdown-${row.code}`"
          @click="emit('select', row.code)"
        >
          <span class="min-w-0 break-words text-sm font-semibold text-gray-900">{{ categoryLabel(row.code) }}</span>
          <span class="h-2 overflow-hidden rounded-full bg-gray-100" aria-hidden="true">
            <span class="block h-full rounded-full bg-primary-600" :style="{ width: `${row.percent}%` }" :data-testid="`breakdown-${row.code}-bar`" />
          </span>
          <span class="text-right text-sm font-semibold tabular-nums text-gray-900" :data-testid="`breakdown-${row.code}-count`">{{ row.count }}</span>
          <ChevronRightIcon class="h-4 w-4 text-primary-600" aria-hidden="true" />
        </button>
      </li>
    </ul>

    <button
      type="button"
      class="mt-4 min-h-[44px] w-full rounded-lg bg-blue-50 px-4 py-2.5 text-sm font-semibold text-primary-700 hover:bg-blue-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
      data-testid="breakdown-show-all"
      @click="emit('show-all')"
    >
      {{ t('ownerDirectory.breakdown.showAll') }}
    </button>
  </div>
</template>

<script setup lang="ts">
/**
 * Owner breakdown by category: every category of the agency's country (zero counts included), bars
 * scaled to the largest count. Choosing a row filters the list; "Show all owners" clears everything.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronRightIcon } from '@heroicons/vue/20/solid'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { breakdownRows, type OwnerSummary } from '../../utils/ownerDirectory'
import type { PartyCategoryOption } from '@/composables/usePartyCategories'

const props = defineProps<{
  summary: OwnerSummary
  categories: PartyCategoryOption[]
  categoryLabel: (code: string) => string
}>()
const emit = defineEmits<{
  (e: 'close'): void
  (e: 'select', code: string): void
  (e: 'show-all'): void
}>()

const { t } = useI18n()
const root = ref<HTMLElement | null>(null)
const rows = computed(() =>
  breakdownRows(
    props.categories.map((c) => c.value),
    props.summary.by_category,
  ),
)

function onOutside(e: MouseEvent) {
  const target = e.target as Node
  if (root.value && !root.value.contains(target) && !(target as HTMLElement).closest?.('[data-testid="kpi-breakdown"]')) emit('close')
}

onMounted(() => {
  document.addEventListener('mousedown', onOutside)
  root.value?.querySelector<HTMLElement>('button[data-testid^="breakdown-"]')?.focus()
})
onBeforeUnmount(() => document.removeEventListener('mousedown', onOutside))
</script>
