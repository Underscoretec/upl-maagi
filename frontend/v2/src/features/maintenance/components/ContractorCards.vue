<script setup lang="ts">
import { computed } from 'vue'
import { CircleCheck, Clock, Star, Users } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatNumber } from '@/lib/format'

/** The four figures of the old page. No `figures`: not known ("—"). */
const props = defineProps<{
  figures?: { total: number; active: number; pending: number; rating?: number }
  loading?: boolean
}>()

const { t, locale } = useI18n()
const count = (value?: number) => (value === undefined ? '—' : formatNumber(value, locale.value))

const cards = computed(() => [
  { id: 'total', icon: Users, value: count(props.figures?.total) },
  { id: 'active', icon: CircleCheck, value: count(props.figures?.active) },
  { id: 'pending', icon: Clock, value: count(props.figures?.pending) },
  { id: 'rating', icon: Star, value: ratingText(props.figures?.rating) },
])
function ratingText(value?: number) {
  if (value === undefined) return '—'
  return new Intl.NumberFormat(locale.value, {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1,
  }).format(value)
}
</script>

<template>
  <section
    class="grid grid-cols-1 gap-3 @xs:grid-cols-2 @3xl:grid-cols-4"
    :aria-label="t('maintenance.contractors.title')"
    :aria-busy="loading"
    data-testid="contractor-cards"
  >
    <StatCard
      v-for="card in cards"
      :key="card.id"
      :label="t(`maintenance.contractors.cards.${card.id}`)"
      :value="card.value"
      :icon="card.icon"
      :loading="loading"
      :value-testid="`contractor-count-${card.id}`"
    />
  </section>
</template>
