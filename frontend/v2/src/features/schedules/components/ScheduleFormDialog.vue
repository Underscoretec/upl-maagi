<script setup lang="ts">
import { computed, ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Skeleton } from '@/components/ui/skeleton'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { listDefinitions, scheduleKeys } from '../api'
import type { ApiSchedule } from '../types'
import ScheduleForm from './ScheduleForm.vue'

/** Mounted while open. Closing with unsaved changes asks first. */
defineProps<{ schedule?: ApiSchedule }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const { data, isError, refetch } = useQuery({
  queryKey: scheduleKeys.definitions(),
  queryFn: ({ signal }) => listDefinitions(signal),
})

const dirty = ref(false)
const guard = useLeaveGuard(dirty)
const closing = ref(false)

function requestClose() {
  if (dirty.value) closing.value = true
  else emit('close')
}
function discard() {
  if (guard.open.value) guard.leave()
  else emit('close')
}
function stay() {
  closing.value = false
  guard.stay()
}
const asking = computed(() => closing.value || guard.open.value)
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && requestClose()">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-lg" data-testid="schedule-dialog">
      <DialogHeader>
        <DialogTitle>
          {{ t(schedule ? 'schedules.form.editTitle' : 'schedules.form.createTitle') }}
        </DialogTitle>
        <DialogDescription :class="!schedule && 'sr-only'">
          {{ t('schedules.form.subtitle') }}
        </DialogDescription>
      </DialogHeader>

      <ScheduleForm
        v-if="data"
        :definitions="data"
        :schedule="schedule"
        @dirty="dirty = $event"
        @cancel="requestClose"
        @saved="((dirty = false), emit('close'))"
      />
      <Alert v-else-if="isError" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('schedules.errors.definitions') }}
          <Button variant="outline" size="sm" @click="refetch()">{{ t('common.retry') }}</Button>
        </AlertDescription>
      </Alert>
      <div v-else class="grid gap-3" aria-busy="true">
        <Skeleton v-for="n in 4" :key="n" class="h-9 w-full" />
      </div>
    </DialogContent>
  </Dialog>
  <ConfirmLeaveDialog :open="asking" @stay="stay" @leave="discard" />
</template>
