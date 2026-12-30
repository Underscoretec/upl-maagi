<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useMutation } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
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
import { Textarea } from '@/components/ui/textarea'
import { toTypedSchema } from '@/lib/zodSchema'
import { createDestination, payoutErrorKey } from '../api'
import {
  DESTINATION_FIELDS,
  defaultDetails,
  destinationDetails,
  destinationFormSchema,
  emptyDestination,
  type DestinationFormValues,
} from '../schemas'
import {
  DESTINATION_KINDS,
  MOBILE_MONEY_PROVIDERS,
  type DestinationKind,
  type PayeeType,
  type PaymentDestination,
} from '../types'

/**
 * "+ Add new destination", over New disbursement: an account for the payee,
 * saved at once (POST /payment-destinations) and then picked for this payment.
 * Mounted only while open, so every opening starts from an empty form.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  payeeType: PayeeType
  payeeId: string
  payeeName: string
  currency?: string
  initialKind: DestinationKind
  /** Replaces the line under the title, for a use outside a payment. */
  description?: string
  /** Start with "Set as primary" ticked (the payee's first account). */
  initialPrimary?: boolean
}>()
const emit = defineEmits<{ created: [destination: PaymentDestination] }>()

const { t, te } = useI18n()

const { values, setFieldValue, handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(destinationFormSchema),
  initialValues: {
    ...emptyDestination(props.initialKind, props.payeeName),
    is_primary: !!props.initialPrimary,
  },
})
const validateLive = computed(() => submitCount.value > 0)
const fields = computed(() => DESTINATION_FIELDS[values.destination_kind ?? 'bank_transfer'])

function changeKind(kind: DestinationKind) {
  // Keep what was typed in a detail both kinds share (e.g. the account name).
  const next = defaultDetails(kind, props.payeeName)
  for (const key of Object.keys(next)) {
    const typed = values.details?.[key]
    if (typed) next[key] = typed
  }
  setFieldValue('destination_kind', kind)
  setFieldValue('details', next)
}

const error = ref<string | null>(null)
const mutation = useMutation({
  mutationFn: (v: DestinationFormValues) =>
    createDestination({
      payee_type: props.payeeType,
      payee_id: props.payeeId,
      payee_name: props.payeeName || t(`payouts.payeeTypes.${props.payeeType}`),
      destination_kind: v.destination_kind,
      display_label: v.display_label.trim(),
      is_primary: v.is_primary,
      details: destinationDetails(v),
    }),
  onSuccess: (destination) => {
    emit('created', destination)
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
  if (!mutation.isPending.value) mutation.mutate(v as DestinationFormValues)
})
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[90vh] overflow-y-auto sm:max-w-xl"
      data-testid="destination-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{ t('payouts.destination.addNew') }}</DialogTitle>
        <DialogDescription>{{
          description ??
          t('payouts.destination.addFor', {
            name: payeeName || t(`payouts.payeeTypes.${payeeType}`),
          })
        }}</DialogDescription>
      </DialogHeader>

      <form
        id="destination-form"
        class="grid gap-4"
        novalidate
        data-testid="destination-form"
        @submit="onSubmit"
      >
        <Alert v-if="error" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(error) }}</AlertDescription>
        </Alert>

        <div class="grid gap-3 sm:grid-cols-2">
          <FormField name="destination_kind" :validate-on-model-update="validateLive">
            <FormItem>
              <FormLabel>{{ t('payouts.destination.kind') }}</FormLabel>
              <Select
                :model-value="values.destination_kind"
                @update:model-value="changeKind($event as DestinationKind)"
              >
                <FormControl>
                  <SelectTrigger class="w-full" data-testid="destination-kind">
                    <SelectValue />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem v-for="kind in DESTINATION_KINDS" :key="kind" :value="kind">
                    {{ t(`payouts.destination.kinds.${kind}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField
            v-slot="{ componentField }"
            name="display_label"
            :validate-on-model-update="validateLive"
          >
            <FormItem>
              <FormLabel
                >{{ t('payouts.destination.label')
                }}<span class="text-destructive">*</span></FormLabel
              >
              <FormControl>
                <Input
                  maxlength="100"
                  :placeholder="t('payouts.destination.labelPlaceholder')"
                  aria-required="true"
                  data-testid="destination-label"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField
            v-for="field in fields"
            :key="`${values.destination_kind}-${field.key}`"
            v-slot="{ componentField }"
            :name="`details.${field.key}`"
            :validate-on-model-update="validateLive"
          >
            <FormItem :class="field.input === 'textarea' && 'sm:col-span-2'">
              <FormLabel>
                {{ t(`payouts.destination.fields.${field.key}`)
                }}<span v-if="field.required" class="text-destructive">*</span>
              </FormLabel>
              <Select
                v-if="field.input === 'provider'"
                :model-value="componentField.modelValue"
                @update:model-value="componentField['onUpdate:modelValue']"
              >
                <FormControl>
                  <SelectTrigger class="w-full" :data-testid="`destination-${field.key}`">
                    <SelectValue />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem
                    v-for="provider in MOBILE_MONEY_PROVIDERS"
                    :key="provider"
                    :value="provider"
                  >
                    {{ t(`payouts.destination.providers.${provider}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <FormControl v-else-if="field.input === 'textarea'">
                <Textarea
                  rows="2"
                  maxlength="200"
                  :data-testid="`destination-${field.key}`"
                  v-bind="componentField"
                />
              </FormControl>
              <FormControl v-else>
                <Input
                  :type="field.input === 'phone' ? 'tel' : 'text'"
                  :inputmode="field.input === 'phone' ? 'tel' : undefined"
                  maxlength="200"
                  autocomplete="off"
                  :aria-required="field.required"
                  :data-testid="`destination-${field.key}`"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <FormField v-slot="{ value, handleChange }" name="is_primary" type="checkbox">
          <FormItem class="flex items-center gap-2">
            <FormControl>
              <Checkbox
                :model-value="value"
                data-testid="destination-primary"
                @update:model-value="handleChange"
              />
            </FormControl>
            <FormLabel class="font-normal">{{ t('payouts.destination.makePrimary') }}</FormLabel>
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button
          variant="outline"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          data-testid="destination-cancel"
          @click="open = false"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="destination-form"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value || !payeeId"
          data-testid="destination-save"
        >
          <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
          {{ t('payouts.destination.save') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
