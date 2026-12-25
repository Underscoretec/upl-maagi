<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { label } from '@/features/schedules/display'
import { SOURCE_MARK } from '../display'
import { formatWhen } from '../events'
import { EVENT_TYPES, type CalendarItem, type EventType } from '../types'

const props = defineProps<{ item: CalendarItem }>()
const emit = defineEmits<{ close: [] }>()

const { t, te, locale } = useI18n()

const facts = computed(() => {
  const item = props.item
  const type = item.type as EventType
  return [
    { id: 'when', value: formatWhen(item, locale.value, t('calendar.allDay')) },
    { id: 'type', value: EVENT_TYPES.includes(type) ? t(`calendar.types.${type}`) : item.type },
    { id: 'status', value: item.status && label(t, te, 'statuses', item.status) },
    { id: 'location', value: item.location },
    { id: 'property', value: item.property },
    { id: 'renter', value: item.renter },
    { id: 'description', value: item.description },
  ].filter((fact) => fact.value)
})

const link = computed(() => {
  if (props.item.source === 'event') {
    return { label: 'openSchedule', name: 'agency.schedules.view' }
  }
  if (props.item.source === 'lease') return { label: 'openLease', name: 'agency.leases.view' }
  return null
})
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && emit('close')">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-md" data-testid="event-detail">
      <DialogHeader>
        <DialogTitle class="pr-8 break-words">{{ item.title }}</DialogTitle>
        <DialogDescription class="flex items-center gap-2">
          <span class="h-3.5 border-l-4" :class="SOURCE_MARK[item.source]" aria-hidden="true" />
          {{ t(`calendar.legend.${item.source}`) }}
        </DialogDescription>
      </DialogHeader>
      <dl class="grid gap-3">
        <div v-for="fact in facts" :key="fact.id" class="min-w-0">
          <dt class="text-xs text-muted-foreground">{{ t(`calendar.detail.${fact.id}`) }}</dt>
          <dd class="break-words whitespace-pre-line">{{ fact.value }}</dd>
        </div>
      </dl>
      <DialogFooter v-if="link">
        <Button variant="outline" shape="pill" as-child>
          <RouterLink :to="{ name: link.name, params: { id: item.id } }">
            {{ t(`calendar.detail.${link.label}`) }}
          </RouterLink>
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
