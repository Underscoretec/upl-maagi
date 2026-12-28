<script setup lang="ts">
import { useFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import ExpenseAccountingFields from './ExpenseAccountingFields.vue'
import ExpenseBearerFields from './ExpenseBearerFields.vue'
import ExpenseCategoryField from './ExpenseCategoryField.vue'
import ExpenseDetailsFields from './ExpenseDetailsFields.vue'
import ExpenseOptionalSection from './ExpenseOptionalSection.vue'
import ExpensePaymentFields from './ExpensePaymentFields.vue'
import ExpensePendingReceipts from './ExpensePendingReceipts.vue'
import ExpenseReview from './ExpenseReview.vue'

/**
 * The fields of the new-expense form (POST /expenses), one step at a time. The
 * page owns the form and the step; every step stays mounted, so going back
 * keeps what was typed and chosen.
 */
defineProps<{ step: number }>()
const receipts = defineModel<File[]>('receipts', { required: true })
const emit = defineEmits<{ edit: [step: number] }>()

const { t } = useI18n()
const bearer = useFieldValue<string>('bearer_type')
</script>

<template>
  <div>
    <div v-show="step === 0" class="grid gap-6">
      <ExpenseCategoryField />
      <FormField v-slot="{ componentField }" name="subcategory">
        <FormItem class="border-t pt-5">
          <FormLabel>
            {{ t('finance.create.fields.subcategory') }}
            <span class="font-normal text-muted-foreground">
              · {{ t('finance.create.optional') }}
            </span>
          </FormLabel>
          <FormControl>
            <Input autocomplete="off" maxlength="100" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>

    <div v-show="step === 1">
      <ExpenseBearerFields />
    </div>

    <div v-show="step === 2" class="grid gap-5">
      <ExpenseDetailsFields />
      <ExpenseOptionalSection
        :title="t('finance.create.sections.payment')"
        :description="t('finance.create.sections.paymentHint')"
      >
        <ExpensePaymentFields />
      </ExpenseOptionalSection>
      <!-- The backend sets a renter's purpose. -->
      <ExpenseOptionalSection
        v-if="bearer !== 'renter'"
        :title="t('finance.create.sections.accounting')"
        :description="t('finance.create.sections.accountingHint')"
      >
        <ExpenseAccountingFields />
      </ExpenseOptionalSection>
    </div>

    <div v-if="step === 3" class="grid gap-5">
      <ExpensePendingReceipts v-model="receipts" />
      <ExpenseReview @edit="emit('edit', $event)" />
    </div>
  </div>
</template>
