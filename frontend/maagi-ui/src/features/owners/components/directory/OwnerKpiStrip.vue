<template>
  <div class="relative" data-testid="owner-kpi-strip">
    <div class="-mx-1 flex gap-3 overflow-x-auto px-1 pb-1 sm:mx-0 sm:grid sm:grid-cols-2 sm:overflow-visible sm:px-0 sm:pb-0 lg:grid-cols-4" data-testid="owner-kpi-row">
      <DsKpiTile
        v-for="cell in cells"
        :key="cell.scope"
        interactive
        compact="mobile"
        :selected="status === cell.scope"
        :label="cell.label"
        :value="loaded ? cell.count : '–'"
        :aria-label="t('ownerDirectory.kpi.scopeLabel', { label: cell.label, count: cell.count })"
        :data-testid="`kpi-${cell.scope}`"
        @select="emit('set-status', cell.scope)"
      >
        <template #icon>
          <UsersIcon v-if="cell.scope === 'all'" class="h-6 w-6" />
          <span v-else class="h-3 w-3 rounded-full" :class="cell.scope === 'active' ? 'bg-success-600' : 'bg-secondary-400'" />
        </template>
      </DsKpiTile>

      <DsKpiTile
        ref="trigger"
        action
        compact="mobile"
        :selected="open"
        :label="t('ownerDirectory.kpi.breakdown')"
        :short-label="t('ownerDirectory.kpi.breakdownShort')"
        aria-haspopup="dialog"
        :aria-expanded="open"
        data-testid="kpi-breakdown"
        @select="open = !open"
      >
        <template #icon><ChartPieIcon class="h-6 w-6" /></template>
      </DsKpiTile>
    </div>

    <OwnerBreakdownPopover
      v-if="open"
      :summary="summary"
      :categories="categories"
      :category-label="categoryLabel"
      @close="closePopover"
      @select="onSelect"
      @show-all="onShowAll"
    />
  </div>
</template>

<script setup lang="ts">
/**
 * The portfolio strip: All / Active / Inactive counts (clickable status scope) and the "Owner
 * breakdown" popover. The numbers always cover the whole portfolio, whatever the search or filters.
 */
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChartPieIcon, UsersIcon } from '@heroicons/vue/24/outline'
import type { OwnerSummary, StatusScope } from '../../utils/ownerDirectory'
import type { PartyCategoryOption } from '@/composables/usePartyCategories'
import { DsKpiTile } from '@/shared/components/ds'
import OwnerBreakdownPopover from './OwnerBreakdownPopover.vue'

const props = defineProps<{
  summary: OwnerSummary
  status: StatusScope
  loaded: boolean
  categories: PartyCategoryOption[]
  categoryLabel: (code: string) => string
}>()
const emit = defineEmits<{
  (e: 'set-status', scope: StatusScope): void
  (e: 'select-category', code: string): void
  (e: 'show-all'): void
}>()

const { t } = useI18n()
const open = ref(false)
const trigger = ref<{ $el: HTMLElement } | null>(null)

const cells = computed(() => [
  { scope: 'all' as const, label: t('ownerDirectory.kpi.all'), short: t('ownerDirectory.kpi.allShort'), count: props.summary.total },
  { scope: 'active' as const, label: t('ownerDirectory.kpi.active'), short: t('ownerDirectory.kpi.active'), count: props.summary.active },
  { scope: 'inactive' as const, label: t('ownerDirectory.kpi.inactive'), short: t('ownerDirectory.kpi.inactive'), count: props.summary.inactive },
])

async function closePopover() {
  open.value = false
  await nextTick()
  trigger.value?.$el?.focus()
}

function onSelect(code: string) {
  emit('select-category', code)
  closePopover()
}

function onShowAll() {
  emit('show-all')
  closePopover()
}
</script>
