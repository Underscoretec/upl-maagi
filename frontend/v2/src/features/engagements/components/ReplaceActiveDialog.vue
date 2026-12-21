<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { formatDate } from '@/lib/format'
import { dayBefore, enumLabel, toDay, toTimestamp, todayUtc } from '../display'
import type { ApiEngagement } from '../types'

/**
 * Activating while another engagement of the same service is active on the
 * property: replacing it ends that one the day before this one starts and
 * moves its current leases here (the backend's handover).
 */
const props = defineProps<{
  engagement: ApiEngagement | null
  busy?: boolean
  errorKey?: string | null
}>()
const emit = defineEmits<{ confirm: []; cancel: [] }>()

const { t, te, locale } = useI18n()

const service = computed(() =>
  props.engagement ? enumLabel(t, te, 'types', props.engagement.engagement_type) : '',
)
const endsOn = computed(() => {
  const start = toDay(props.engagement?.start_date) || todayUtc()
  return formatDate(toTimestamp(dayBefore(start)), locale.value)
})
</script>

<template>
  <AlertDialog :open="!!engagement" @update:open="(open) => !open && emit('cancel')">
    <AlertDialogContent class="sm:max-w-md" data-testid="replace-active-dialog">
      <AlertDialogHeader>
        <AlertDialogTitle>{{ t('engagements.replace.title', { service }) }}</AlertDialogTitle>
        <AlertDialogDescription>
          {{ t('engagements.replace.description', { service, date: endsOn }) }}
        </AlertDialogDescription>
      </AlertDialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <AlertDialogFooter>
        <AlertDialogCancel class="rounded-full">
          {{ t('engagements.replace.keep') }}
        </AlertDialogCancel>
        <!-- Not AlertDialogAction: it would close before the answer; a failure keeps it open. -->
        <Button
          class="rounded-full"
          :disabled="busy"
          data-testid="replace-active-confirm"
          @click="emit('confirm')"
        >
          <Spinner v-if="busy" />
          {{ t('engagements.replace.confirm') }}
        </Button>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
