<template>
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 p-4 bg-gray-50 rounded-lg border">
    <div class="flex items-center gap-3">
      <EngagementTypeBadge :type="engagement.engagement_type" />
      <EngagementStatusBadge :status="engagement.status" />
    </div>
    <div class="flex flex-wrap items-center gap-4 text-sm text-gray-600">
      <div v-if="engagement.commission_rate" class="flex items-center gap-1">
        <CurrencyDollarIcon class="h-4 w-4 text-gray-400" />
        <span>{{ t('properties.detail.commissionRate') }}: {{ formatCommission(engagement.commission_rate) }}</span>
      </div>
      <div v-if="engagement.start_date" class="flex items-center gap-1">
        <CalendarIcon class="h-4 w-4 text-gray-400" />
        <span>{{ formatDate(engagement.start_date) }}</span>
        <span v-if="engagement.end_date"> — {{ formatDate(engagement.end_date) }}</span>
      </div>
      <router-link
        :to="{ name: 'engagements-detail', params: { id: engagement.id } }"
        class="text-primary-600 hover:text-primary-700 text-sm font-medium"
      >
        {{ t('engagements.actions.view') }}
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { CurrencyDollarIcon, CalendarIcon } from '@heroicons/vue/24/outline'
import { formatCalendarDate } from '@/utils/date'
import EngagementStatusBadge from '@/features/engagements/components/EngagementStatusBadge.vue'
import EngagementTypeBadge from '@/features/engagements/components/EngagementTypeBadge.vue'
import type { Engagement } from '@/types/engagement'

defineProps<{
  engagement: Engagement
}>()

const { t } = useI18n()

function formatCommission(rate: number): string {
  // commission_rate is stored as percentage (e.g. 3.0 = 3%), not decimal
  return `${rate}%`
}

function formatDate(dateStr: string): string {
  const result = formatCalendarDate(dateStr)
  return result === '-' ? dateStr : result
}
</script>
