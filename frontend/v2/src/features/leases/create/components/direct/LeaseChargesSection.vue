<script setup lang="ts">
import { Plus, Trash2 } from '@lucide/vue'
import { useFieldArray } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import CurrencyText from '@/components/CurrencyText.vue'
import FormSection from '@/components/FormSection.vue'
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
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
  InputGroupText,
} from '@/components/ui/input-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { DirectFeeRow } from '../../direct'

/**
 * Fees & charges of a direct lease: the monthly charges (charges locatives)
 * and other fees or discounts. A direct lease has no first invoice, so every
 * line is added to each rent period.
 */
defineProps<{ currency: string }>()

const { t } = useI18n()
const fees = useFieldArray<DirectFeeRow>('fees')
</script>

<template>
  <FormSection :title="t('leases.form.sections.feesCharges')">
    <FormField v-slot="{ componentField }" name="charges">
      <FormItem class="sm:max-w-xs">
        <FormLabel>{{ t('leases.form.charges') }}</FormLabel>
        <InputGroup>
          <FormControl>
            <InputGroupInput
              inputmode="decimal"
              autocomplete="off"
              placeholder="0"
              data-testid="lease-form-charges"
              v-bind="componentField"
            />
          </FormControl>
          <InputGroupAddon align="inline-end">
            <InputGroupText>{{ t('leases.form.perMonth', { currency }) }}</InputGroupText>
          </InputGroupAddon>
        </InputGroup>
        <FormDescription>{{ t('leases.form.chargesHint') }}</FormDescription>
        <FormMessage />
      </FormItem>
    </FormField>

    <div class="grid gap-3 border-t pt-4">
      <div class="grid gap-1">
        <h3 class="text-sm font-medium">
          {{ t('leases.form.recurringFees.title') }}
          <span
            v-if="fees.fields.value.length === 0"
            class="font-normal text-muted-foreground"
            data-testid="lease-form-no-fees"
          >
            · {{ t('leases.form.recurringFees.none') }}
          </span>
        </h3>
        <p class="text-xs text-muted-foreground">{{ t('leases.form.recurringFees.hint') }}</p>
      </div>

      <div
        v-for="(field, index) in fees.fields.value"
        :key="field.key"
        class="grid items-start gap-2 sm:grid-cols-[minmax(0,1fr)_10rem_9rem_auto]"
        data-testid="lease-form-fee"
      >
        <FormField v-slot="{ componentField }" :name="`fees[${index}].name`">
          <FormItem>
            <FormLabel class="sr-only">{{ t('leases.form.recurringFees.name') }}</FormLabel>
            <FormControl>
              <Input
                :placeholder="t('leases.form.recurringFees.name')"
                :data-testid="`lease-form-fee-name-${index}`"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" :name="`fees[${index}].amount`">
          <FormItem>
            <FormLabel class="sr-only">{{ t('leases.form.recurringFees.amount') }}</FormLabel>
            <InputGroup>
              <FormControl>
                <InputGroupInput
                  inputmode="decimal"
                  autocomplete="off"
                  :data-testid="`lease-form-fee-amount-${index}`"
                  v-bind="componentField"
                />
              </FormControl>
              <InputGroupAddon align="inline-end">
                <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
              </InputGroupAddon>
            </InputGroup>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" :name="`fees[${index}].kind`">
          <FormItem>
            <FormLabel class="sr-only">{{ t('leases.form.recurringFees.kind') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" :data-testid="`lease-form-fee-kind-${index}`">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent position="popper">
                <SelectItem value="fee">{{ t('leases.form.recurringFees.fee') }}</SelectItem>
                <SelectItem value="discount">
                  {{ t('leases.form.recurringFees.discount') }}
                </SelectItem>
              </SelectContent>
            </Select>
          </FormItem>
        </FormField>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          :aria-label="t('leases.form.recurringFees.remove', { n: index + 1 })"
          @click="fees.remove(index)"
        >
          <Trash2 />
        </Button>
      </div>

      <Button
        type="button"
        variant="outline"
        size="sm"
        class="w-fit rounded-full"
        data-testid="lease-form-add-fee"
        @click="fees.push({ name: '', amount: '', kind: 'fee' })"
      >
        <Plus />
        {{ t('leases.form.recurringFees.add') }}
      </Button>
    </div>
  </FormSection>
</template>
