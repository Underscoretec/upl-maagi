<script setup lang="ts">
import { computed } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import FormFieldControl from '@/components/FormFieldControl.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { keepOpenOnToast, useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { patchTask, workKeys } from '../api'
import { actionErrorKey } from '../display'
import type { WorkRow } from '../rows'
import { assignSchema } from '../schemas'
import { useDiscardGuard } from '../useDiscardGuard'
import { useStaff } from '../useStaff'

/** Mounted while open. */
const props = defineProps<{ row: WorkRow }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const client = useQueryClient()
const staff = useStaff(() => t('myWork.form.me'))

const assignee = props.row.item.assignee_user_id ?? ''
const form = useForm({
  initialValues: { assignee: '' },
  validationSchema: toTypedSchema(assignSchema(assignee)),
})

const save = useMutation({
  mutationFn: (to: string) =>
    patchTask(props.row.item.id, { action: 'assign', assignee_user_id: to }),
  // The list is read again before closing: a row that leaves it must be gone by
  // the time the focus is put back.
  onSuccess: async () => {
    await client.invalidateQueries({ queryKey: workKeys.all })
    guard.release()
    toast.success(t('myWork.done.assign'))
    emit('close')
  },
  onError: () => client.invalidateQueries({ queryKey: workKeys.all }),
})
const errorKey = computed(() => (save.error.value ? actionErrorKey(save.error.value) : ''))

const submit = form.handleSubmit((v) => {
  if (!save.isPending.value) save.mutate(v.assignee)
})
const guard = useDiscardGuard(
  computed(() => form.meta.value.dirty),
  () => emit('close'),
  computed(() => save.isPending.value),
)
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && guard.requestClose()">
    <DialogContent
      class="sm:max-w-md"
      data-testid="reassign-dialog"
      @interact-outside="keepOpenOnToast"
    >
      <DialogHeader>
        <DialogTitle>{{ t('myWork.assign.title') }}</DialogTitle>
        <DialogDescription class="wrap-anywhere">{{ row.title }}</DialogDescription>
      </DialogHeader>
      <form class="grid gap-4" novalidate @submit="submit">
        <Alert v-if="errorKey" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>
        <FormFieldControl
          name="assignee"
          :label="t('myWork.assign.label')"
          :options="staff.options.value"
          :description="staff.failed.value ? t('myWork.assign.staffError') : undefined"
          :placeholder="t('myWork.assign.choose')"
          required
        />
        <p v-if="staff.incomplete.value" class="text-xs text-muted-foreground">
          {{ t('myWork.form.staffPartial') }}
        </p>
        <DialogFooter>
          <Button type="button" variant="outline" shape="pill" @click="guard.requestClose">
            {{ t('common.cancel') }}
          </Button>
          <Button
            type="submit"
            shape="pill"
            :disabled="save.isPending.value"
            data-testid="reassign-save"
          >
            <LoaderCircle v-if="save.isPending.value" class="animate-spin" aria-hidden="true" />
            {{ t('myWork.assign.save') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
  <ConfirmLeaveDialog :open="guard.asking()" @stay="guard.stay" @leave="guard.discard" />
</template>
