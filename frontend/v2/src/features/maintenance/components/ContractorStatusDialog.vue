<script setup lang="ts">
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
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
import { useToast } from '@/composables/useToast'
import { vendorKeys } from '@/features/vendors/api'
import { toTypedSchema } from '@/lib/zodSchema'
import {
  changeContractorStatus,
  contractorKeys,
  contractorName,
  contractorStatusErrorKey,
  type ContractorAction,
} from '../requests/contractors'
import { actionSchema, type ActionValues } from '../requests/schemas'
import type { Contractor } from '../requests/types'

/** Activate, or deactivate / suspend with a reason. Mounted while open. */
const props = defineProps<{ contractor: Contractor; action: ContractorAction }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const needsReason = props.action !== 'activate'

const form = useForm<ActionValues>({
  initialValues: { reason: '' },
  validationSchema: toTypedSchema(actionSchema(needsReason)),
})
const refresh = () => {
  void queryClient.invalidateQueries({ queryKey: vendorKeys.all })
  return queryClient.invalidateQueries({ queryKey: contractorKeys.all })
}
const mutation = useMutation({
  mutationFn: ({ reason }: ActionValues) =>
    changeContractorStatus(props.contractor.id, props.action, reason),
  onSuccess: async () => {
    await refresh()
    toast.success(t(`maintenance.contractors.status.${props.action}.done`))
    emit('close')
  },
  // Someone else may have changed it: show what the server holds now.
  onError: refresh,
})
const submit = form.handleSubmit((values) => {
  if (!mutation.isPending.value) mutation.mutate(values)
})
const close = () => !mutation.isPending.value && emit('close')
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && close()">
    <DialogContent
      class="max-h-[90dvh] overflow-y-auto sm:max-w-md"
      data-testid="contractor-status-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{ t(`maintenance.contractors.status.${action}.title`) }}</DialogTitle>
        <DialogDescription class="wrap-anywhere">
          {{
            t(`maintenance.contractors.status.${action}.message`, {
              name: contractorName(contractor),
            })
          }}
        </DialogDescription>
      </DialogHeader>
      <form class="grid gap-4" novalidate data-testid="contractor-status-form" @submit="submit">
        <Alert
          v-if="mutation.error.value"
          variant="destructive"
          role="alert"
          data-testid="contractor-status-error"
        >
          <CircleAlert />
          <AlertDescription>{{
            t(contractorStatusErrorKey(mutation.error.value))
          }}</AlertDescription>
        </Alert>
        <FormField v-if="needsReason" v-slot="{ componentField }" name="reason">
          <FormItem>
            <FormLabel>{{ t('maintenance.contractors.status.reason') }} *</FormLabel>
            <FormControl>
              <Textarea
                v-bind="componentField"
                rows="3"
                maxlength="500"
                aria-required="true"
                data-testid="contractor-reason"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            :disabled="mutation.isPending.value"
            @click="close"
          >
            {{ t('common.cancel') }}
          </Button>
          <Button
            type="submit"
            :variant="needsReason ? 'destructive' : 'default'"
            :disabled="mutation.isPending.value"
            data-testid="contractor-status-submit"
          >
            <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
            {{ t(`maintenance.contractors.status.${action}.confirm`) }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
