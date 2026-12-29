<script setup lang="ts">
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
import { useAuthStore } from '@/features/auth/store'
import { toTypedSchema } from '@/lib/zodSchema'
import { useRequestChange } from '../composables/useRequestChange'
import { changeRequest } from '../requests/api'
import { actionSchema, type ActionValues } from '../requests/schemas'
import type { SimpleAction } from '../requests/types'

/**
 * Confirm one change of status; hold, follow-up, reject and cancel also ask why.
 * Mounted while open.
 */
const props = defineProps<{ id: string; title: string; action: SimpleAction }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const auth = useAuthStore()

const needsReason = ['require_follow_up', 'put_on_hold', 'reject', 'cancel'].includes(props.action)
const destructive = props.action === 'reject' || props.action === 'cancel'
const words = (part: string) => t(`maintenance.requests.action.${props.action}.${part}`)

const form = useForm<ActionValues>({
  initialValues: { reason: '' },
  validationSchema: toTypedSchema(actionSchema(needsReason)),
})

const { send, pending, moved, errorKey } = useRequestChange<ActionValues>({
  id: props.id,
  action: props.action,
  send: ({ reason }) => changeRequest(props.id, props.action, reason, auth.user?.id),
  done: () => words('done'),
  onDone: () => emit('close'),
})

const submit = form.handleSubmit(send)
/** While saving, the dialog stays until the server answers. */
function close() {
  if (!pending.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && close()">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-md" data-testid="action-dialog">
      <DialogHeader>
        <DialogTitle>{{ words('title') }}</DialogTitle>
        <DialogDescription>{{ words('description') }}</DialogDescription>
      </DialogHeader>
      <p class="text-sm font-medium wrap-anywhere">{{ title }}</p>

      <form class="grid gap-4" novalidate data-testid="action-form" @submit="submit">
        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="action-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <FormField v-if="needsReason" v-slot="{ componentField }" name="reason">
          <FormItem>
            <FormLabel class="gap-1">
              {{ words('reason') }}
              <span class="text-destructive" aria-hidden="true">*</span>
            </FormLabel>
            <FormControl>
              <Textarea
                v-bind="componentField"
                rows="3"
                maxlength="500"
                aria-required="true"
                data-testid="action-reason"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <DialogFooter>
          <Button type="button" variant="outline" :disabled="pending" @click="close">
            {{ t('maintenance.requests.action.back') }}
          </Button>
          <Button
            type="submit"
            :variant="destructive ? 'destructive' : 'default'"
            :disabled="pending || moved"
            data-testid="action-submit"
          >
            <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
            {{ words('confirm') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
