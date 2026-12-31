<script setup lang="ts">
import { computed, watch } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import { Button } from '@/components/ui/button'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Spinner } from '@/components/ui/spinner'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { getRenterDetail, renterKeys, setRenterTaxNumber } from '@/features/renters/api'
import { matchesPattern } from '@/features/renters/countryForms'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { useRenterTaxNumberRule } from '../create/composables/useRenterTaxNumberRule'

/**
 * An existing organisation renter's tax number: shown when recorded, else asked for
 * and saved on the renter. Nothing for a private individual. It may sit inside another
 * form, so it has no <form> of its own: Enter and the button both save.
 */
const props = defineProps<{ renterId: string }>()
/** True once the renter is read and is an organisation with no number. */
const emit = defineEmits<{ missing: [value: boolean] }>()

const { t } = useI18n()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()

const renter = useQuery({
  queryKey: computed(() => renterKeys.detail(props.renterId)),
  queryFn: ({ signal }) => getRenterDetail(props.renterId, signal),
  retry: false,
})
const applies = computed(
  () => !!renter.data.value && renter.data.value.renter_type !== 'individual',
)
const saved = computed(() => renter.data.value?.tax_number?.trim() ?? '')
watch(
  () => applies.value && !saved.value,
  (value) => emit('missing', value),
  { immediate: true },
)

const rule = useRenterTaxNumberRule(() => undefined)
const { handleSubmit, isSubmitting, setFieldError } = useForm({
  validationSchema: toTypedSchema(
    z.object({
      tax_number: z
        .string()
        .trim()
        .min(1, { error: 'leases.taxNumberPrompt.required' })
        .max(60, { error: 'leases.form.validation.taxNumberInvalid' })
        .refine((v) => matchesPattern(v, rule.value.pattern), {
          error: 'leases.form.validation.taxNumberInvalid',
        }),
    }),
  ),
  initialValues: { tax_number: '' },
})

const save = handleSubmit(async (values) => {
  try {
    await setRenterTaxNumber(props.renterId, values.tax_number)
  } catch (error) {
    if (isApiError(error) && error.code === 'invalid_tax_number')
      return setFieldError('tax_number', 'leases.form.validation.taxNumberInvalid')
    toast.error(
      t(
        isApiError(error) && error.status === 403
          ? 'leases.taxNumberPrompt.forbidden'
          : 'leases.taxNumberPrompt.saveFailed',
      ),
    )
    return
  }
  toast.success(t('leases.taxNumberPrompt.saved'), { testId: 'renter-tax-number-saved' })
  await queryClient.invalidateQueries({ queryKey: ['renters'] })
})
</script>

<template>
  <p
    v-if="renter.isError.value"
    class="flex flex-wrap items-center gap-x-2 text-sm text-muted-foreground"
  >
    {{ t('leases.taxNumberPrompt.loadError') }}
    <Button type="button" variant="link" class="h-auto p-0" @click="renter.refetch()">
      {{ t('common.retry') }}
    </Button>
  </p>
  <template v-else-if="applies">
    <p v-if="saved" class="text-sm break-all" data-testid="renter-tax-number">
      <span class="text-muted-foreground">{{ t('leases.taxNumberPrompt.label') }}:</span>
      {{ saved }}
    </p>
    <p v-else-if="!auth.can('renters:write')" class="text-sm text-muted-foreground">
      {{ t('leases.taxNumberPrompt.noPermission') }}
    </p>
    <FormField v-else v-slot="{ componentField }" name="tax_number">
      <FormItem class="w-full">
        <FormLabel>{{ t('leases.taxNumberPrompt.label') }}</FormLabel>
        <div class="flex flex-wrap gap-2">
          <FormControl>
            <Input
              autocomplete="off"
              spellcheck="false"
              class="min-w-40 flex-1"
              data-testid="renter-tax-number-input"
              v-bind="componentField"
              @keydown.enter.prevent="save()"
            />
          </FormControl>
          <Button
            type="button"
            variant="outline"
            :disabled="isSubmitting"
            data-testid="renter-tax-number-save"
            @click="save()"
          >
            <Spinner v-if="isSubmitting" />
            {{ t('leases.taxNumberPrompt.save') }}
          </Button>
        </div>
        <FormDescription>{{ t('leases.taxNumberPrompt.hint') }}</FormDescription>
        <FormMessage />
      </FormItem>
    </FormField>
  </template>
</template>
