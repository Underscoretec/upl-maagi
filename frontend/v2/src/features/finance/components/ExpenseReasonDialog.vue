<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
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
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Textarea } from '@/components/ui/textarea'
import { toTypedSchema } from '@/lib/zodSchema'
import { expenseReasonSchema } from '../schemas'

/** Why the expense is rejected or voided. Mounted only while asked. */
const props = defineProps<{
  action: 'reject' | 'void'
  name: string
  pending: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ submit: [reason: string]; cancel: [] }>()

const { t } = useI18n()
const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(expenseReasonSchema),
  initialValues: { reason: '' },
})
const validateLive = computed(() => submitCount.value > 0)
const onSubmit = handleSubmit((values) => emit('submit', String(values.reason).trim()))

function onOpenChange(open: boolean) {
  if (!open && !props.pending) emit('cancel')
}
</script>

<template>
  <Dialog open @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="expense-reason-dialog">
      <DialogHeader>
        <DialogTitle>{{ t(`finance.detail.${action}.title`) }}</DialogTitle>
        <DialogDescription>
          {{ t(`finance.detail.${action}.description`, { name }) }}
        </DialogDescription>
      </DialogHeader>

      <form id="expense-reason-form" class="grid gap-3" novalidate @submit="onSubmit">
        <Alert v-if="errorKey" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>
        <FormField
          v-slot="{ componentField }"
          name="reason"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('finance.detail.reason') }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl>
              <Textarea
                rows="3"
                maxlength="500"
                aria-required="true"
                data-testid="expense-reason"
                v-bind="componentField"
              />
            </FormControl>
            <p class="text-xs text-muted-foreground">{{ t('finance.detail.reasonHint') }}</p>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" shape="pill" :disabled="pending" @click="emit('cancel')">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="expense-reason-form"
          variant="destructive"
          shape="pill"
          :disabled="pending"
          data-testid="expense-reason-confirm"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t(`finance.detail.action.${action}`) }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
