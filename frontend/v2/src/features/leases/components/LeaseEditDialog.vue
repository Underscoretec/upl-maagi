<script setup lang="ts">
import { shallowRef } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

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
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import { todayUtc } from '@/features/engagements/display'
import { toTypedSchema } from '@/lib/zodSchema'
import { useEditLease } from '../composables/useLeaseActions'
import { depositLocked, editErrorKey, editSchema, editValues, leaseChanges } from '../edit'
import { LEASE_TYPES, type ApiLease } from '../types'

/** Change an unsigned lease's rent, deposit, dates and type. Mounted only while open. */
const props = defineProps<{ lease: ApiLease }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const edit = useEditLease()
// Read once: a background reload must not change what the user's edits are compared with.
const currency = props.lease.monthly_rent.currency
const before = editValues(props.lease)
const lockedDeposit = depositLocked(props.lease)

const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(editSchema(currency, todayUtc())),
  initialValues: { ...before },
})
const errorKey = shallowRef<string | null>(null)

const submit = handleSubmit(async (values) => {
  errorKey.value = null
  const changes = leaseChanges(before, values, currency)
  if (Object.keys(changes).length === 0) return emit('close')
  try {
    await edit.mutateAsync({ leaseId: props.lease.id, changes })
    emit('close')
  } catch (error) {
    errorKey.value = editErrorKey(error)
  }
})

/** Not while saving: the result would go unseen. */
function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="close">
    <DialogContent
      class="max-h-[90dvh] overflow-y-auto sm:max-w-lg"
      data-testid="lease-edit-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{
          t('leases.detail.edit.title', { number: lease.lease_number })
        }}</DialogTitle>
        <DialogDescription>{{ t('leases.detail.edit.description') }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form
        id="lease-edit-form"
        class="grid items-start gap-4 sm:grid-cols-2"
        novalidate
        @submit="submit"
      >
        <FormField v-slot="{ componentField }" name="monthly_rent">
          <FormItem>
            <FormLabel>{{ t('leases.detail.edit.rent') }} ({{ currency }})</FormLabel>
            <FormControl>
              <Input
                inputmode="decimal"
                autocomplete="off"
                data-testid="lease-edit-rent"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="security_deposit">
          <FormItem>
            <FormLabel>{{ t('leases.detail.edit.deposit') }} ({{ currency }})</FormLabel>
            <FormControl>
              <Input
                inputmode="decimal"
                autocomplete="off"
                :disabled="lockedDeposit"
                v-bind="componentField"
              />
            </FormControl>
            <FormDescription>{{ t('leases.detail.edit.depositHint') }}</FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="start_date">
          <FormItem>
            <FormLabel>{{ t('leases.detail.edit.start') }}</FormLabel>
            <FormControl><DatePicker v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="end_date">
          <FormItem>
            <FormLabel>{{ t('leases.detail.edit.end') }}</FormLabel>
            <FormControl><DatePicker v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="lease_type">
          <FormItem>
            <FormLabel>{{ t('leases.detail.edit.type') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="type in LEASE_TYPES" :key="type" :value="type">
                  {{ t(`leases.detail.edit.types.${type}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="close">
          {{ t('leases.detail.edit.cancel') }}
        </Button>
        <Button type="submit" form="lease-edit-form" :disabled="isSubmitting">
          <Spinner v-if="isSubmitting" />
          {{ t('leases.detail.edit.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
