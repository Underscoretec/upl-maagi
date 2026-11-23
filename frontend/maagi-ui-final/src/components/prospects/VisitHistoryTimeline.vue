<script setup lang="ts">
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Calendar, CheckCircle, XCircle, Clock } from 'lucide-vue-next'
import { useFormatting } from '@/composables/useFormatting'
import { Button } from '@/components/ui/button'

interface Visit {
  id: string
  property_id: string
  property_name?: string
  scheduled_at: string
  completed_at?: string
  status: 'scheduled' | 'completed' | 'cancelled' | 'no_show'
  interest_level?: 'not_interested' | 'somewhat' | 'very' | 'ready_to_apply'
  interested?: boolean
  reasons?: string
  notes?: string
  assigned_staff_name?: string
}

interface Props {
  visits: Visit[]
  prospectId: string
}

interface Emits {
  (e: 'captureResult', visitId: string, propertyName: string): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useTranslation()
const { dateLong, timeShort } = useFormatting()

const sortedVisits = computed(() => {
  return [...props.visits].sort((a, b) => {
    const dateA = new Date(a.scheduled_at).getTime()
    const dateB = new Date(b.scheduled_at).getTime()
    return dateB - dateA // Most recent first
  })
})

const getStatusIcon = (status: string, interested?: boolean) => {
  if (status === 'completed') {
    return interested ? CheckCircle : XCircle
  }
  if (status === 'cancelled') return XCircle
  return Clock
}

const getStatusColor = (status: string, interested?: boolean) => {
  if (status === 'completed') {
    return interested ? 'text-primary' : 'text-red-600'
  }
  if (status === 'cancelled') return 'text-zinc-500'
  if (status === 'no_show') return 'text-orange-600'
  return 'text-primary'
}

const getInterestLevelLabel = (level?: string) => {
  if (!level) return ''
  const labels: Record<string, string> = {
    not_interested: t('prospects.visits.notInterested', 'Not Interested'),
    somewhat: t('prospects.visits.somewhatInterested', 'Somewhat Interested'),
    very: t('prospects.visits.veryInterested', 'Very Interested'),
    ready_to_apply: t('prospects.visits.readyToApply', 'Ready to Apply'),
  }
  return labels[level] || level
}
</script>

<template>
  <div class="space-y-4">
    <div v-if="sortedVisits.length === 0" class="text-center py-8 text-zinc-500">
      <Calendar class="w-12 h-12 mx-auto mb-3 opacity-50" />
      <p class="text-sm">{{ t('prospects.visits.noVisits', 'No visits scheduled yet') }}</p>
    </div>

    <div v-else class="relative">
      <!-- Timeline line -->
      <div class="absolute left-4 top-0 bottom-0 w-0.5 bg-zinc-200"></div>

      <div
        v-for="(visit, _index) in sortedVisits"
        :key="visit.id"
        class="relative pl-12 pb-6"
      >
        <!-- Timeline dot -->
        <div
          :class="[
            'absolute left-0 top-1 w-8 h-8 rounded-full border-4 border-white flex items-center justify-center',
            getStatusColor(visit.status, visit.interested).replace('text-', 'bg-')
          ]"
        >
          <component
            :is="getStatusIcon(visit.status, visit.interested)"
            class="w-4 h-4 text-white"
          />
        </div>

        <!-- Visit card -->
        <div class="bg-white border border-zinc-200 rounded-2xl p-4 shadow-sm transition-shadow">
          <div class="flex items-start justify-between mb-2">
            <div class="flex-1">
              <div class="flex items-center gap-2 mb-1">
                <h4 class="font-semibold text-zinc-900">
                  {{ visit.property_name || t('prospects.visits.propertyVisit', 'Property Visit') }}
                </h4>
                <span
                  :class="[
                    'px-2 py-1 rounded-full text-xs font-medium',
                    visit.status === 'completed' && visit.interested
                      ? 'bg-primary-100 text-primary-700'
                      : visit.status === 'completed' && visit.interested === false
                      ? 'bg-red-100 text-red-700'
                      : visit.status === 'cancelled'
                      ? 'bg-zinc-100 text-zinc-700'
                      : 'bg-primary-100 text-primary-700'
                  ]"
                >
                  {{ t(`prospects.visits.status.${visit.status}`, visit.status) }}
                </span>
              </div>
              <div class="flex items-center gap-4 text-sm text-zinc-600 mt-2">
                <div class="flex items-center gap-1">
                  <Calendar class="w-4 h-4" />
                  <span>{{ dateLong(visit.scheduled_at) }}</span>
                </div>
                <div class="flex items-center gap-1">
                  <Clock class="w-4 h-4" />
                  <span>{{ timeShort(visit.scheduled_at) }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- Visit details -->
          <div v-if="visit.status === 'completed'" class="mt-3 pt-3 border-t border-zinc-100">
            <div v-if="visit.interested !== undefined" class="mb-2">
              <span class="text-sm font-medium text-zinc-700">
                {{ t('prospects.visits.clientInterested', 'Client Interested') }}:
              </span>
              <span
                :class="[
                  'ml-2 text-sm font-medium',
                  visit.interested ? 'text-primary' : 'text-red-600'
                ]"
              >
                {{ visit.interested ? t('common.yes', 'Yes') : t('common.no', 'No') }}
              </span>
            </div>
            <div v-if="visit.interest_level && visit.interested" class="mb-2">
              <span class="text-sm text-zinc-600">
                {{ t('prospects.visits.interestLevel', 'Interest Level') }}:
              </span>
              <span class="ml-2 text-sm font-medium text-zinc-900">
                {{ getInterestLevelLabel(visit.interest_level) }}
              </span>
            </div>
            <div v-if="visit.reasons" class="mb-2">
              <p class="text-sm text-zinc-600">
                <span class="font-medium">{{ t('prospects.visits.reasons', 'Reasons') }}:</span>
                {{ visit.reasons }}
              </p>
            </div>
            <div v-if="visit.notes" class="text-sm text-zinc-600">
              <span class="font-medium">{{ t('prospects.visits.notes', 'Notes') }}:</span>
              {{ visit.notes }}
            </div>
          </div>

          <!-- Action button for completed visits without result -->
          <div v-if="visit.status === 'completed' && visit.interested === undefined" class="mt-3 pt-3 border-t border-zinc-100">
            <Button
              variant="outline"
              size="sm"
              @click="emit('captureResult', visit.id, visit.property_name || '')"
            >
              {{ t('prospects.visits.captureResult', 'Capture Result') }}
            </Button>
          </div>

          <!-- Cancelled/No Show -->
          <div v-if="visit.status === 'cancelled' || visit.status === 'no_show'" class="mt-2 text-sm text-zinc-500">
            {{ t(`prospects.visits.${visit.status}`, visit.status) }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

