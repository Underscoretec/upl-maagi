<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Info, LoaderCircle } from '@lucide/vue'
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
import {
  amendStatement,
  discardStatement,
  returnStatementToReview,
  statementErrorKey,
} from '../api'
import { statementReasonSchema, type StatementReasonValues } from '../schemas'
import type { OwnerMonthStatement } from '../types'

/**
 * Correcting a statement, with the reason kept in its history:
 * - backToReview: a ready statement not sent yet goes back to "Needs review"
 *   (PATCH …/statements/{id} {action: return_to_review});
 * - amend: a sent statement stays the record of what the owner received and a
 *   corrected revision is created from today's figures, waiting for review
 *   (POST …/revisions);
 * - discard: a draft or statement in review is dropped (POST …/discard).
 * Mounted only while open.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  mode: 'backToReview' | 'amend' | 'discard'
  ownerId: string
  statement: Pick<OwnerMonthStatement, 'id' | 'statement_number'>
  name: string
}>()
const emit = defineEmits<{ done: [] }>()

const { t, te } = useI18n()

const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(statementReasonSchema),
  initialValues: { reason: '' },
})
const validateLive = computed(() => submitCount.value > 0)

const error = ref<string | null>(null)
const mutation = useMutation({
  mutationFn: (reason: string) => {
    const { ownerId, statement } = props
    if (props.mode === 'amend') return amendStatement(ownerId, statement.id, reason)
    if (props.mode === 'discard') return discardStatement(ownerId, statement.id, reason)
    return returnStatementToReview(ownerId, statement.id, reason)
  },
  onSuccess: () => {
    emit('done')
    open.value = false
  },
  onError: (e) => {
    error.value = statementErrorKey(e, te)
  },
})

const onOpenChange = (value: boolean) => {
  if (!mutation.isPending.value) open.value = value
}
const onSubmit = handleSubmit(({ reason }: StatementReasonValues) => {
  error.value = null
  if (!mutation.isPending.value) mutation.mutate(reason)
})
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="statements-reason-dialog">
      <DialogHeader>
        <DialogTitle>{{ t(`statements.${mode}.title`) }}</DialogTitle>
        <DialogDescription>{{ name }} · {{ statement.statement_number }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="error" variant="destructive" role="alert" data-testid="statements-reason-error">
        <CircleAlert />
        <AlertDescription>{{ t(error) }}</AlertDescription>
      </Alert>

      <Alert class="border-info/30 bg-info/10 *:[svg]:text-info">
        <Info />
        <AlertDescription class="text-foreground">
          {{ t(`statements.${mode}.summary`, { number: statement.statement_number }) }}
        </AlertDescription>
      </Alert>

      <form
        id="statements-reason-form"
        class="grid gap-4"
        novalidate
        data-testid="statements-reason-form"
        @submit="onSubmit"
      >
        <FormField
          v-slot="{ componentField }"
          name="reason"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel>
              {{ t('statements.reason.label') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Textarea
                rows="3"
                maxlength="500"
                aria-required="true"
                :placeholder="t(`statements.${mode}.placeholder`)"
                data-testid="statements-reason"
                v-bind="componentField"
              />
            </FormControl>
            <FormDescription>{{ t('statements.reason.hint') }}</FormDescription>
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
          form="statements-reason-form"
          shape="pill"
          :variant="mode === 'discard' ? 'destructive' : 'default'"
          class="px-5"
          :disabled="mutation.isPending.value"
          data-testid="statements-reason-submit"
        >
          <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
          {{ t(`statements.${mode}.confirm`) }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
