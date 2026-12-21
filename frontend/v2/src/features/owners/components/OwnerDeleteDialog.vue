<script setup lang="ts">
import { ref, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'

/**
 * Delete an owner, with an optional reason (kept in the audit trail). The reason
 * travels in the URL, so it is limited in length.
 */
const props = defineProps<{
  open: boolean
  name: string
  pending: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ confirm: [reason: string]; cancel: [] }>()

const { t } = useI18n()
const reason = ref('')
watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) reason.value = ''
  },
)
</script>

<template>
  <ConfirmActionDialog
    :open="open"
    :title="t('owners.detail.delete.title')"
    :description="t('owners.detail.delete.description', { name })"
    :confirm-label="t('owners.detail.actions.delete')"
    destructive
    :pending="pending"
    @confirm="emit('confirm', reason)"
    @cancel="emit('cancel')"
  >
    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-delete-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>
    <div class="grid gap-2">
      <Label for="owner-delete-reason">{{ t('owners.detail.delete.reason') }}</Label>
      <Textarea
        id="owner-delete-reason"
        v-model="reason"
        maxlength="200"
        rows="3"
        :disabled="pending"
      />
    </div>
  </ConfirmActionDialog>
</template>
