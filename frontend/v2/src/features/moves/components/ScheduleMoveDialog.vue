<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { CircleAlert, LoaderCircle, X } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import DatePicker from '@/components/DatePicker.vue'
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
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { createMove, moveKeys } from '../api'
import { scheduleErrorKey } from '../errors'
import { scheduleSchema, toMovePayload, type ScheduleValues } from '../schema'
import { MOVE_DIRECTIONS } from '../types'
import MoveLeaseField from './MoveLeaseField.vue'

/** "Schedule a handover" (POST /move-events). Mounted while open. */
const emit = defineEmits<{ close: []; scheduled: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const form = useForm<ScheduleValues>({
  initialValues: { lease_id: '', direction: 'move_in', scheduled_at: '' },
  validationSchema: toTypedSchema(scheduleSchema),
})

const mutation = useMutation({
  mutationFn: (values: ScheduleValues) => createMove(toMovePayload(values)),
  onSuccess: () => {
    void queryClient.invalidateQueries({ queryKey: moveKeys.all })
    toast.success(t('moves.schedule.done'))
    guard.release()
    emit('scheduled')
  },
  // The list behind shows what the server holds now.
  onError: () => queryClient.invalidateQueries({ queryKey: moveKeys.all }),
})

const submit = form.handleSubmit((values) => {
  if (!mutation.isPending.value) mutation.mutate(values)
})

const dirty = ref(false)
watch(
  () => form.meta.value.dirty,
  (value) => {
    dirty.value = value
  },
)
const guard = useLeaveGuard(dirty)
const closing = ref(false)
function requestClose() {
  // While saving, the dialog stays until the server answers.
  if (mutation.isPending.value) return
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
const errorText = computed(() =>
  mutation.error.value ? t(scheduleErrorKey(mutation.error.value)) : '',
)
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && requestClose()">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-lg" data-testid="schedule-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('moves.schedule.title') }}</DialogTitle>
        <DialogDescription class="sr-only">{{ t('moves.schedule.description') }}</DialogDescription>
      </DialogHeader>

      <form class="grid gap-5" novalidate data-testid="schedule-form" @submit="submit">
        <Alert v-if="errorText" variant="destructive" role="alert" data-testid="schedule-error">
          <CircleAlert />
          <AlertDescription>{{ errorText }}</AlertDescription>
        </Alert>

        <MoveLeaseField />

        <FormField v-slot="{ value, handleChange }" name="direction">
          <FormItem>
            <FormLabel>{{ t('moves.columns.direction') }}</FormLabel>
            <FormControl>
              <NativeSelect
                class="w-full"
                :model-value="value"
                data-testid="schedule-direction"
                @update:model-value="handleChange"
              >
                <NativeSelectOption
                  v-for="direction in MOVE_DIRECTIONS"
                  :key="direction"
                  :value="direction"
                >
                  {{ t(`moves.directions.${direction}`) }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ value, handleChange }" name="scheduled_at">
          <FormItem>
            <FormLabel>{{ t('moves.schedule.date') }}</FormLabel>
            <div class="flex items-center gap-1.5">
              <FormControl>
                <DatePicker
                  class="min-w-0 flex-1"
                  :model-value="value"
                  data-testid="schedule-date"
                  @update:model-value="handleChange"
                />
              </FormControl>
              <!-- The date is optional: it can be taken back. -->
              <Button
                v-if="value"
                type="button"
                variant="ghost"
                size="icon-sm"
                :aria-label="t('moves.schedule.clearDate')"
                @click="handleChange('')"
              >
                <X aria-hidden="true" />
              </Button>
            </div>
            <FormMessage />
          </FormItem>
        </FormField>

        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            :disabled="mutation.isPending.value"
            data-testid="schedule-cancel"
            @click="requestClose"
          >
            {{ t('common.cancel') }}
          </Button>
          <Button type="submit" :disabled="mutation.isPending.value" data-testid="schedule-submit">
            <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
            {{ t('moves.schedule.title') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
  <ConfirmLeaveDialog :open="closing || guard.open.value" @stay="stay" @leave="discard" />
</template>
