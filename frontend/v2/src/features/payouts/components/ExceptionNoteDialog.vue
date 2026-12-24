<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useMutation } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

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
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Textarea } from '@/components/ui/textarea'
import { toTypedSchema } from '@/lib/zodSchema'
import { payoutErrorKey, runExceptionAction } from '../api'
import { exceptionNoteSchema, type ExceptionNoteValues } from '../schemas'
import type { ApiException } from '../types'

/**
 * An item's note: what was done, who was called, what is expected. PATCH
 * /payment-exceptions/{key} {action: note}; an empty note clears it. Mounted
 * only while open, so each opening starts from the item's note.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ item: ApiException; name: string }>()
const emit = defineEmits<{ done: [cleared: boolean] }>()

const { t, te } = useI18n()

const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(exceptionNoteSchema),
  initialValues: { note: props.item.note ?? '' },
})
const validateLive = computed(() => submitCount.value > 0)

const error = ref<string | null>(null)
const mutation = useMutation({
  mutationFn: ({ note }: ExceptionNoteValues) =>
    runExceptionAction(props.item.key, { action: 'note', note }),
  onSuccess: (_data, { note }) => {
    emit('done', !note)
    open.value = false
  },
  onError: (e) => {
    error.value = payoutErrorKey(e, te)
  },
})

const onOpenChange = (value: boolean) => {
  if (!mutation.isPending.value) open.value = value
}
const onSubmit = handleSubmit((v) => {
  error.value = null
  if (!mutation.isPending.value) mutation.mutate(v)
})
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="approvals-note-dialog">
      <DialogHeader>
        <DialogTitle>{{
          item.note ? t('payouts.approvals.note.editTitle') : t('payouts.approvals.note.title')
        }}</DialogTitle>
        <DialogDescription>
          {{ name }} · {{ t(`payouts.approvals.kind.${item.kind}`) }}
        </DialogDescription>
      </DialogHeader>

      <form
        id="approvals-note-form"
        class="grid gap-4"
        novalidate
        data-testid="approvals-note-form"
        @submit="onSubmit"
      >
        <Alert v-if="error" variant="destructive" role="alert" data-testid="approvals-note-error">
          <CircleAlert />
          <AlertDescription>{{ t(error) }}</AlertDescription>
        </Alert>

        <FormField v-slot="{ componentField }" name="note" :validate-on-model-update="validateLive">
          <FormItem>
            <FormLabel>{{ t('payouts.approvals.note.label') }}</FormLabel>
            <FormControl>
              <Textarea
                rows="4"
                maxlength="1000"
                :placeholder="t('payouts.approvals.note.placeholder')"
                data-testid="approvals-note-text"
                v-bind="componentField"
              />
            </FormControl>
            <FormDescription>{{ t('payouts.approvals.note.hint') }}</FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button
          variant="outline"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          @click="open = false"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="approvals-note-form"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          data-testid="approvals-note-save"
        >
          <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
          {{ t('payouts.approvals.note.save') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
