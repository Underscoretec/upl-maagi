<script setup lang="ts">
import { shallowRef } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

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
import { Spinner } from '@/components/ui/spinner'
import { useToast } from '@/composables/useToast'
import { agencyFigures, useCurrentAgency } from '@/features/agency/useAgencyCurrency'
import { toTypedSchema } from '@/lib/zodSchema'
import { renterKeys, setRenterPostalAddress } from '../api'
import { useUiSchema } from '../composables/useCountryForms'
import { visibleOptions } from '../countryForms'
import { postalAddressPayload, postalFormValues } from '../edit'
import { renterErrorKey } from '../errors'
import type { ApiRenter } from '../types'
import RenterAddressFields from './RenterAddressFields.vue'

/** Completes or corrects a renter's postal address. Mounted only while open. */
const props = defineProps<{ renter: ApiRenter }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const agency = useCurrentAgency()

const required = (max: number) =>
  z
    .string()
    .trim()
    .min(1, { error: 'renters.validation.required' })
    .max(max, { error: 'renters.validation.tooLong' })
const optional = (max: number) => z.string().max(max, { error: 'renters.validation.tooLong' })

// Already read by the page that opens this dialog.
const postal = useUiSchema('postal_address')
const saved = postalFormValues(props.renter)

const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(
    z.object({
      address_line1: required(200),
      address_line2: optional(200),
      address_locality: required(100),
      address_region: optional(100),
      address_postal_code: optional(20),
      address_country: optional(2),
      address_kind: optional(30),
    }),
  ),
  initialValues: {
    ...saved,
    address_kind: saved.address_kind || visibleOptions(postal.data.value, 'kind')[0]?.value || '',
  },
  keepValuesOnUnmount: true,
})
const errorKey = shallowRef<string | null>(null)

const submit = handleSubmit(async (values) => {
  errorKey.value = null
  try {
    await setRenterPostalAddress(
      props.renter.id,
      postalAddressPayload(
        values,
        agencyFigures(agency.data.value).country,
        props.renter.postal_address?.fields,
      ),
    )
  } catch (error) {
    errorKey.value = renterErrorKey(error)
    return
  }
  toast.success(t('renters.detail.postal.saved'), { testId: 'renter-postal-saved' })
  emit('close')
  await queryClient.invalidateQueries({ queryKey: renterKeys.detail(props.renter.id) })
})

function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="close">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-lg" data-testid="postal-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('renters.detail.postal.title') }}</DialogTitle>
        <DialogDescription>{{ t('renters.detail.postal.description') }}</DialogDescription>
      </DialogHeader>
      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>
      <form id="renter-postal-form" novalidate @submit="submit">
        <RenterAddressFields :country="agencyFigures(agency.data.value).country" />
      </form>
      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="close">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="renter-postal-form"
          :disabled="isSubmitting"
          data-testid="postal-save"
        >
          <Spinner v-if="isSubmitting" />
          {{ t('renters.detail.postal.save') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
