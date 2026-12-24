<script setup lang="ts">
import { shallowRef } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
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
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import {
  amendmentErrorKey,
  amendmentSchema,
  toAmendmentPayload,
  type AmendmentValues,
} from '../amendments'
import { createAmendment, leaseKeys } from '../api'
import { AMENDMENT_TYPES, type ApiLease } from '../types'

/** A new rent or a later end date, to be approved. Mounted only while open. */
const props = defineProps<{ lease: ApiLease }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const { handleSubmit, isSubmitting, values } = useForm({
  validationSchema: toTypedSchema(amendmentSchema(props.lease)),
  initialValues: {
    amendment_type: 'rent_change',
    new_rent: '',
    new_end_date: '',
    effective_date: '',
    description: '',
  } as AmendmentValues,
})
const errorKey = shallowRef<string | null>(null)

const submit = handleSubmit(async (v) => {
  errorKey.value = null
  try {
    await createAmendment(props.lease.id, toAmendmentPayload(v, props.lease.monthly_rent.currency))
    toast.success(t('leases.detail.amendments.created'))
    emit('close')
  } catch (error) {
    errorKey.value = amendmentErrorKey(error)
  }
  await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
})

function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="close">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-md">
      <DialogHeader>
        <DialogTitle>{{ t('leases.detail.amendments.form.title') }}</DialogTitle>
        <DialogDescription>
          {{ t('leases.detail.amendments.form.description') }}
        </DialogDescription>
      </DialogHeader>
      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>
      <form id="amendment-form" class="grid gap-4" novalidate @submit="submit">
        <FormField v-slot="{ componentField }" name="amendment_type">
          <FormItem>
            <FormLabel>{{ t('leases.detail.amendments.form.type') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="type in AMENDMENT_TYPES" :key="type" :value="type">
                  {{ t(`leases.detail.amendments.types.${type}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-if="values.amendment_type === 'rent_change'"
          v-slot="{ componentField }"
          name="new_rent"
        >
          <FormItem>
            <FormLabel>
              {{ t('leases.detail.amendments.form.rent') }} ({{ lease.monthly_rent.currency }})
            </FormLabel>
            <FormControl>
              <Input
                inputmode="decimal"
                autocomplete="off"
                data-testid="amendment-rent"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-else v-slot="{ componentField }" name="new_end_date">
          <FormItem>
            <FormLabel>{{ t('leases.detail.amendments.form.end') }}</FormLabel>
            <FormControl><DatePicker v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="effective_date">
          <FormItem>
            <FormLabel>{{ t('leases.detail.amendments.form.effective') }}</FormLabel>
            <FormControl><DatePicker v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="description">
          <FormItem>
            <FormLabel>{{ t('leases.detail.amendments.form.reason') }}</FormLabel>
            <FormControl><Textarea rows="3" v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>
      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="close">
          {{ t('leases.detail.amendments.form.cancel') }}
        </Button>
        <Button type="submit" form="amendment-form" :disabled="isSubmitting">
          <Spinner v-if="isSubmitting" />
          {{ t('leases.detail.amendments.form.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
