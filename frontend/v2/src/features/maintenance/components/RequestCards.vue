<script setup lang="ts">
import { CircleCheck, ClipboardList, Inbox, SearchCheck } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatNumber } from '@/lib/format'
import type { RequestCounts, RequestTabId } from '../requests/types'

/** The four figures of the design; "view details" shows those rows in the table. */
defineProps<{ counts?: RequestCounts; loading?: boolean; active?: RequestTabId }>()
const emit = defineEmits<{ show: [tab: RequestTabId] }>()

const { t, locale } = useI18n()

const CARDS = [
  { id: 'all', icon: ClipboardList },
  { id: 'submitted', icon: Inbox },
  { id: 'inReview', icon: SearchCheck },
  { id: 'approved', icon: CircleCheck },
] as const
</script>

<template>
  <section
    class="grid grid-cols-1 gap-3 @xs:grid-cols-2 @3xl:grid-cols-4"
    :aria-label="t('maintenance.requests.cards.label')"
    :aria-busy="loading"
    data-testid="request-cards"
  >
    <StatCard
      v-for="card in CARDS"
      :key="card.id"
      :label="t(`maintenance.requests.cards.${card.id}`)"
      :value="counts ? formatNumber(counts[card.id], locale) : '—'"
      :icon="card.icon"
      :loading="loading"
      :value-testid="`request-count-${card.id}`"
      :action-text="t('maintenance.requests.cards.viewDetails')"
      :action-testid="`request-show-${card.id}`"
      :link-label="
        t('maintenance.requests.cards.viewDetailsOf', {
          label: t(`maintenance.requests.cards.${card.id}`),
        })
      "
      :pressed="card.id === 'all' ? undefined : active === card.id"
      @action="emit('show', card.id)"
    />
  </section>
</template>
