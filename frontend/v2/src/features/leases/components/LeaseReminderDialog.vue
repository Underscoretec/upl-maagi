<script setup lang="ts">
import { useMutation } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api'
import { processReminders } from '../api'

/**
 * "Send reminder". The API cannot remind one lease, so the confirmation says
 * that every active lease is checked before anything is sent.
 */
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()

const E = 'leases.detail.more.reminderDialog'
const { mutate, isPending } = useMutation({
  mutationFn: processReminders,
  onSuccess: (results) => {
    const failed = Object.values(results ?? {}).some((result) => result !== 'processed')
    if (failed) toast.warning(t(`${E}.partial`))
    else toast.success(t(`${E}.done`))
    emit('close')
  },
  onError: (error) => {
    const forbidden = isApiError(error) && error.status === 403
    toast.error(t(forbidden ? `${E}.forbidden` : `${E}.failed`))
    emit('close')
  },
})

/** A second click while the first is on its way must not send twice. */
function send() {
  if (!isPending.value) mutate()
}
</script>

<template>
  <ConfirmActionDialog
    open
    :title="t(`${E}.title`)"
    :description="t(`${E}.description`)"
    :confirm-label="t(`${E}.confirm`)"
    :pending="isPending"
    @confirm="send"
    @cancel="emit('close')"
  />
</template>
