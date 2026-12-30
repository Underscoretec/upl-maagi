<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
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
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { financeKeys } from '@/features/finance/api'
import { payoutKeys } from '@/features/payouts/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { createVendor, vendorKeys } from '../api'
import { vendorCreateErrorKey } from '../errors'
import {
  CREATABLE_VENDOR_KINDS,
  toVendorPayload,
  vendorSchema,
  type VendorFormValues,
} from '../schemas'

/** "Add Vendor": name and type, with an optional email. Mounted while open. */
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const form = useForm<VendorFormValues>({
  initialValues: { display_name: '', vendor_kind: '', email: '' },
  validationSchema: toTypedSchema(vendorSchema),
})

const mutation = useMutation({
  mutationFn: (values: VendorFormValues) => createVendor(toVendorPayload(values)),
  onSuccess: async () => {
    // The expense form and Payouts pick from the same vendors.
    await Promise.all(
      [vendorKeys.all, [...financeKeys.all, 'vendor-options'], payoutKeys.vendors()].map(
        (queryKey) => queryClient.invalidateQueries({ queryKey }),
      ),
    )
    toast.success(t('vendors.form.created'))
    guard.release()
    emit('close')
  },
})
const errorKey = computed(() =>
  mutation.error.value ? vendorCreateErrorKey(mutation.error.value) : '',
)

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
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && requestClose()">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-lg" data-testid="vendor-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('vendors.form.title') }}</DialogTitle>
        <DialogDescription class="sr-only">{{ t('vendors.form.description') }}</DialogDescription>
      </DialogHeader>

      <form class="grid gap-5" novalidate data-testid="vendor-form" @submit="submit">
        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="vendor-form-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <FormField v-slot="{ componentField }" name="display_name">
          <FormItem>
            <FormLabel class="gap-1">
              {{ t('vendors.form.name') }}
              <span class="text-destructive" aria-hidden="true">*</span>
            </FormLabel>
            <FormControl>
              <Input
                v-bind="componentField"
                :placeholder="t('vendors.form.namePlaceholder')"
                maxlength="255"
                autocomplete="organization"
                aria-required="true"
                data-testid="vendor-name"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ value, handleChange }" name="vendor_kind">
          <FormItem>
            <FormLabel class="gap-1">
              {{ t('vendors.form.kind') }}
              <span class="text-destructive" aria-hidden="true">*</span>
            </FormLabel>
            <FormControl>
              <NativeSelect
                class="w-full"
                :model-value="value"
                aria-required="true"
                data-testid="vendor-kind"
                @update:model-value="handleChange"
              >
                <NativeSelectOption value="" disabled>
                  {{ t('vendors.form.kindPlaceholder') }}
                </NativeSelectOption>
                <NativeSelectOption
                  v-for="kind in CREATABLE_VENDOR_KINDS"
                  :key="kind"
                  :value="kind"
                >
                  {{ t(`vendors.kinds.${kind}`) }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="email">
          <FormItem>
            <FormLabel>{{ t('vendors.form.email') }}</FormLabel>
            <FormControl>
              <Input
                v-bind="componentField"
                type="email"
                autocomplete="email"
                :placeholder="t('vendors.form.emailPlaceholder')"
                data-testid="vendor-email"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <DialogFooter class="pt-2">
          <Button
            type="button"
            variant="outline"
            shape="pill"
            :disabled="mutation.isPending.value"
            @click="requestClose"
          >
            {{ t('common.cancel') }}
          </Button>
          <Button
            type="submit"
            shape="pill"
            :disabled="mutation.isPending.value"
            data-testid="vendor-save"
          >
            <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
            {{ t('vendors.form.create') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
  <ConfirmLeaveDialog :open="closing || guard.open.value" @stay="stay" @leave="discard" />
</template>
