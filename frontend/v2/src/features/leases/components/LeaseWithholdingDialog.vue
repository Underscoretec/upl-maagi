<script setup lang="ts">
import { computed, shallowRef } from 'vue'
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
import { Spinner } from '@/components/ui/spinner'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { leaseKeys, setRentWithholding } from '../api'
import { withholdingErrorKey, withholdingPayload, withholdingSchema } from '../rates'
import type { ApiLease } from '../types'
import RenterTaxNumberPrompt from './RenterTaxNumberPrompt.vue'

/** When the renter starts, and possibly stops, withholding. Mounted only while open. */
const props = defineProps<{ lease: ApiLease; requiresTaxNumber: boolean }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(withholdingSchema(props.lease.end_date.slice(0, 10))),
  initialValues: {
    from: (props.lease.rent_withholding?.from ?? props.lease.start_date).slice(0, 10),
    to: props.lease.rent_withholding?.to?.slice(0, 10) ?? '',
  },
})
const errorKey = shallowRef<string | null>(null)
const taxNumberMissing = shallowRef(false)
const blocked = computed(() => props.requiresTaxNumber && taxNumberMissing.value)

const submit = handleSubmit(async (values) => {
  if (blocked.value) return
  errorKey.value = null
  try {
    await setRentWithholding(props.lease.id, withholdingPayload(values))
    toast.success(t('leases.detail.withholding.saved'), { testId: 'withholding-saved' })
    emit('close')
  } catch (error) {
    errorKey.value = withholdingErrorKey(error)
  }
  await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
})

function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="close">
    <DialogContent class="sm:max-w-md" data-testid="withholding-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('leases.detail.withholding.title') }}</DialogTitle>
        <DialogDescription>{{ t('leases.detail.withholding.description') }}</DialogDescription>
      </DialogHeader>
      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="withholding-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>
      <form id="withholding-form" class="grid gap-4" novalidate @submit="submit">
        <FormField v-slot="{ componentField }" name="from">
          <FormItem>
            <FormLabel>{{ t('leases.detail.withholding.from') }}</FormLabel>
            <FormControl><DatePicker v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="to">
          <FormItem>
            <FormLabel>{{ t('leases.detail.withholding.to') }}</FormLabel>
            <FormControl><DatePicker v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>
      <div v-if="lease.renter_id" class="grid gap-2">
        <p
          v-if="blocked"
          class="text-sm text-destructive"
          data-testid="withholding-needs-tax-number"
        >
          {{ t('leases.detail.withholding.needsTaxNumber') }}
        </p>
        <RenterTaxNumberPrompt :renter-id="lease.renter_id" @missing="taxNumberMissing = $event" />
      </div>
      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="close">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="withholding-form"
          :disabled="isSubmitting || blocked"
          data-testid="withholding-save"
        >
          <Spinner v-if="isSubmitting" />
          {{ t('leases.detail.withholding.save') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
