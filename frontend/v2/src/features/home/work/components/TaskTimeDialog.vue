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
import { parseMinutes, timeSchema } from '../schemas'
import { useDiscardGuard } from '../useDiscardGuard'

/** Mounted while open. */
const props = defineProps<{ row: WorkRow }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const client = useQueryClient()

const form = useForm({
  initialValues: { time: '' },
  validationSchema: toTypedSchema(timeSchema),
})

const save = useMutation({
  mutationFn: (minutes: number) =>
    patchTask(props.row.item.id, { action: 'set_time_spent', time_spent_minutes: minutes }),
  onSuccess: () => {
    guard.release()
    toast.success(t('myWork.done.time'))
    emit('close')
  },
  onSettled: () => client.invalidateQueries({ queryKey: workKeys.all }),
})
const errorKey = computed(() => (save.error.value ? actionErrorKey(save.error.value) : ''))

const submit = form.handleSubmit((v) => {
  const minutes = parseMinutes(v.time)
  if (minutes !== null && !save.isPending.value) save.mutate(minutes)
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
      class="sm:max-w-sm"
      data-testid="time-dialog"
      @interact-outside="keepOpenOnToast"
    >
      <DialogHeader>
        <DialogTitle>{{ t('myWork.time.title') }}</DialogTitle>
        <DialogDescription class="wrap-anywhere">
          {{ t('myWork.time.description', { title: row.title }) }}
        </DialogDescription>
      </DialogHeader>
      <form class="grid gap-4" novalidate @submit="submit">
        <Alert v-if="errorKey" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>
        <FormFieldControl
          name="time"
          :label="t('myWork.time.label')"
          :description="t('myWork.time.hint')"
          placeholder="1h30"
          required
        />
        <DialogFooter>
          <Button type="button" variant="outline" shape="pill" @click="guard.requestClose">
            {{ t('common.cancel') }}
          </Button>
          <Button
            type="submit"
            shape="pill"
            :disabled="save.isPending.value"
            data-testid="time-save"
          >
            <LoaderCircle v-if="save.isPending.value" class="animate-spin" aria-hidden="true" />
            {{ t('myWork.time.save') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
  <ConfirmLeaveDialog :open="guard.asking()" @stay="guard.stay" @leave="guard.discard" />
</template>
