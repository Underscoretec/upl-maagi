<script setup lang="ts">
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { watch } from 'vue'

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
import { toTypedSchema } from '@/lib/zodSchema'
import { toCreateBankAccountPayload } from '../payload'
import { BANK_ACCOUNT_TYPES, EMPTY_BANK_ACCOUNT, bankAccountFormSchema } from '../schemas'
import type { CreateOwnerBankAccountPayload } from '../types'

/**
 * "Add bank account". It validates and builds the payload; the page sends it
 * (so the same mutation state drives the error and the busy button) and closes
 * the dialog on success. It cannot be dismissed while the request runs.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ pending: boolean; errorKey: string | null }>()
const emit = defineEmits<{ submit: [payload: CreateOwnerBankAccountPayload] }>()

const { t } = useI18n()

const { handleSubmit, resetForm, submitCount } = useForm({
  validationSchema: toTypedSchema(bankAccountFormSchema),
  initialValues: { ...EMPTY_BANK_ACCOUNT },
  keepValuesOnUnmount: true,
})

// A fresh form each time it opens: never show the previous account's numbers.
watch(open, (isOpen) => {
  if (isOpen) resetForm({ values: { ...EMPTY_BANK_ACCOUNT } })
})

const onSubmit = handleSubmit((values) => {
  if (!props.pending) emit('submit', toCreateBankAccountPayload(values))
})

const onOpenChange = (value: boolean) => {
  if (!props.pending) open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-lg" data-testid="owner-bank-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('owners.bank.add.title') }}</DialogTitle>
        <DialogDescription>{{ t('owners.bank.add.description') }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form
        id="owner-bank-form"
        class="grid items-start gap-4 sm:grid-cols-2"
        novalidate
        @submit="onSubmit"
      >
        <FormField
          v-slot="{ componentField }"
          name="account_holder_name"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem class="sm:col-span-2">
            <FormLabel
              >{{ t('owners.bank.fields.holder')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl
              ><Input autocomplete="off" aria-required="true" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="bank_name"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel
              >{{ t('owners.bank.fields.bank') }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl
              ><Input autocomplete="off" aria-required="true" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="account_type">
          <FormItem>
            <FormLabel>{{ t('owners.bank.fields.type') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="type in BANK_ACCOUNT_TYPES" :key="type" :value="type">
                  {{ t(`owners.bank.types.${type}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="account_number"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel
              >{{ t('owners.bank.fields.number')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl>
              <Input
                autocomplete="off"
                inputmode="text"
                spellcheck="false"
                aria-required="true"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="iban"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('owners.bank.fields.iban') }}</FormLabel>
            <FormControl
              ><Input autocomplete="off" spellcheck="false" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="currency"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('owners.bank.fields.currency') }}</FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                maxlength="3"
                :placeholder="t('owners.bank.fields.currencyPlaceholder')"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ value, handleChange }" name="is_primary" type="checkbox">
          <FormItem class="flex items-center gap-3 self-end">
            <FormControl>
              <Checkbox :model-value="value" @update:model-value="handleChange" />
            </FormControl>
            <FormLabel class="font-normal">{{ t('owners.bank.fields.primary') }}</FormLabel>
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" shape="pill" :disabled="pending" @click="open = false">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="owner-bank-form"
          shape="pill"
          :disabled="pending"
          data-testid="owner-bank-submit"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t('owners.bank.add.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
