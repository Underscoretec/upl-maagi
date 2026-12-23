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
import { useToast } from '@/composables/useToast'
import { todayUtc } from '@/features/engagements/display'
import { toTypedSchema } from '@/lib/zodSchema'
import { createCommissionRule, leaseKeys } from '../api'
import { commissionErrorKey, commissionPayload, commissionSchema } from '../rates'

/** A new commission rate for one lease. Mounted only while open. */
const props = defineProps<{ leaseId: string; currency: string; hasRates: boolean }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const { handleSubmit, isSubmitting, values } = useForm({
  validationSchema: toTypedSchema(commissionSchema(props.currency, props.hasRates)),
  initialValues: {
    calc_type: 'percentage' as const,
    value: '',
    from: props.hasRates ? todayUtc() : '',
  },
})
const errorKey = shallowRef<string | null>(null)

const submit = handleSubmit(async (v) => {
  errorKey.value = null
  try {
    await createCommissionRule(commissionPayload(props.leaseId, props.currency, v))
    toast.success(t('leases.detail.commission.saved'), { testId: 'commission-saved' })
    emit('close')
  } catch (error) {
    errorKey.value = commissionErrorKey(error)
  }
  await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
})

function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="close">
    <DialogContent class="sm:max-w-md" data-testid="commission-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('leases.detail.commission.dialogTitle') }}</DialogTitle>
        <DialogDescription>{{ t('leases.detail.commission.description') }}</DialogDescription>
      </DialogHeader>
      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="commission-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>
      <form id="commission-form" class="grid gap-4" novalidate @submit="submit">
        <FormField v-slot="{ componentField }" name="calc_type">
          <FormItem>
            <FormLabel>{{ t('leases.form.extra.commission') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem value="percentage">
                  {{ t('leases.form.extra.commissionTypes.percent') }}
                </SelectItem>
                <SelectItem value="fixed">
                  {{ t('leases.form.extra.commissionTypes.fixed') }}
                </SelectItem>
              </SelectContent>
            </Select>
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="value">
          <FormItem>
            <FormLabel>
              {{ t('leases.form.extra.commissionValue') }}
              ({{ values.calc_type === 'fixed' ? currency : '%' }})
            </FormLabel>
            <FormControl>
              <Input
                inputmode="decimal"
                autocomplete="off"
                data-testid="commission-value"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="from">
          <FormItem>
            <FormLabel>{{ t('leases.detail.commission.from') }}</FormLabel>
            <FormControl><DatePicker v-bind="componentField" /></FormControl>
            <FormDescription>
              {{ t(`leases.detail.commission.${hasRates ? 'fromHint' : 'allHint'}`) }}
            </FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>
      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="close">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="commission-form"
          :disabled="isSubmitting"
          data-testid="commission-save"
        >
          <Spinner v-if="isSubmitting" />
          {{ t('leases.detail.commission.save') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
