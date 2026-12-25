<script setup lang="ts">
import { ref } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { Zap } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
import { useToast } from '@/composables/useToast'
import { scheduleErrorKey, scheduleKeys } from '../api'
import { runDueSchedules } from './api'

/** Platform admin: run everything that is due now. It can send real messages. */
const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const confirming = ref(false)

const { mutate, isPending } = useMutation({
  mutationFn: runDueSchedules,
  onSuccess: () => toast.success(t('schedules.runDue.done')),
  onError: (error) => toast.error(t(scheduleErrorKey(error))),
  // Success or not, some may have run: read again.
  onSettled: () => {
    confirming.value = false
    return queryClient.invalidateQueries({ queryKey: scheduleKeys.all })
  },
})

function confirm() {
  if (!isPending.value) mutate()
}
</script>

<template>
  <ToolbarButton data-testid="run-due" :disabled="isPending" @click="confirming = true">
    <Zap />
    {{ t('schedules.runDue.action') }}
  </ToolbarButton>
  <ConfirmActionDialog
    :open="confirming"
    :title="t('schedules.runDue.title')"
    :description="t('schedules.runDue.description')"
    :confirm-label="t('schedules.runDue.action')"
    :pending="isPending"
    @confirm="confirm"
    @cancel="confirming = false"
  />
</template>
