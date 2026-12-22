<script setup lang="ts">
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { computed, ref, watch } from 'vue'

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
import { toTypedSchema } from '@/lib/zodSchema'
import {
  bankAccountFormValues,
  toCreateBankAccountPayload,
  toUpdateBankAccountPayload,
} from '../payload'
import {
  BANK_ACCOUNT_TYPES,
  EMPTY_BANK_ACCOUNT,
  bankAccountEditSchema,
  bankAccountFormSchema,
  type BankAccountFormValues,
} from '../schemas'
import type {
  BankCatalogEntry,
  CreateOwnerBankAccountPayload,
  OwnerBankAccountMasked,
  UpdateOwnerBankAccountPayload,
} from '../types'

/**
 * "Add bank account" and "Edit bank account". It validates and builds the
 * payload; the parent sends it (so the same mutation drives the error and the
 * busy button) and closes the dialog on success. It cannot be dismissed while
 * the request runs.
 *
 * Editing never shows a number in clear: the number, IBAN and SWIFT fields
 * start blank and a blank one keeps the stored value. Only changed fields are
 * sent; with nothing changed no request is made.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  pending: boolean
  errorKey: string | null
  /** The account to edit; null to add one. */
  account?: OwnerBankAccountMasked | null
  /** The bank catalog of the agency's country (may be empty). */
  banks?: readonly BankCatalogEntry[]
}>()
const emit = defineEmits<{
  submit: [payload: CreateOwnerBankAccountPayload]
  update: [patch: UpdateOwnerBankAccountPayload]
}>()

const { t } = useI18n()

const editing = computed(() => !!props.account)
const catalog = computed(() => props.banks ?? [])
/** The "other bank" choice of the picker (not a bank id). */
const OTHER = '__other__'

const { handleSubmit, resetForm, submitCount, setFieldValue, values } = useForm({
  // The schema changes with the mode: a blank number is fine when editing.
  validationSchema: computed(() =>
    toTypedSchema(editing.value ? bankAccountEditSchema : bankAccountFormSchema),
  ),
  initialValues: { ...EMPTY_BANK_ACCOUNT },
  keepValuesOnUnmount: true,
})

/** Typing a bank name by hand instead of choosing it (or no catalog). */
const typingBank = ref(false)
const nothingChanged = ref(false)

const bankOf = (name: string) =>
  catalog.value.find((bank) => bank.short_name === name || bank.full_name === name)

// A fresh form each time it opens: never show the previous account's values.
watch(open, (isOpen) => {
  if (!isOpen) return
  nothingChanged.value = false
  const start = props.account ? bankAccountFormValues(props.account) : { ...EMPTY_BANK_ACCOUNT }
  resetForm({ values: start })
  typingBank.value = !!start.bank_name && !bankOf(start.bank_name)
})

const bankChoice = computed(() => {
  if (typingBank.value) return OTHER
  return bankOf(values.bank_name ?? '')?.id ?? ''
})

function chooseBank(choice: unknown) {
  if (choice === OTHER) {
    typingBank.value = true
    setFieldValue('bank_name', '')
    return
  }
  const bank = catalog.value.find((b) => b.id === choice)
  if (!bank) return
  typingBank.value = false
  setFieldValue('bank_name', bank.short_name)
  // The catalog's SWIFT fills an empty field; one already typed is kept.
  if (bank.swift_code && !values.swift) setFieldValue('swift', bank.swift_code)
}

const onSubmit = handleSubmit((form) => {
  if (props.pending) return
  const checked = form as BankAccountFormValues
  if (props.account) {
    const patch = toUpdateBankAccountPayload(checked, props.account)
    nothingChanged.value = Object.keys(patch).length === 0
    if (!nothingChanged.value) emit('update', patch)
    return
  }
  emit('submit', toCreateBankAccountPayload(checked))
})

const onOpenChange = (value: boolean) => {
  if (!props.pending) open.value = value
}

/** "•••• 4821 · leave blank to keep it". */
const keepHint = (last4?: string) =>
  last4 ? t('owners.bank.edit.keep', { last4 }) : t('owners.bank.edit.keepEmpty')
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-lg" data-testid="owner-bank-dialog">
      <DialogHeader>
        <DialogTitle>{{
          editing ? t('owners.bank.edit.title') : t('owners.bank.add.title')
        }}</DialogTitle>
        <DialogDescription>{{
          editing ? t('owners.bank.edit.description') : t('owners.bank.add.description')
        }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>
      <Alert v-else-if="nothingChanged" role="status" data-testid="owner-bank-unchanged">
        <AlertDescription>{{ t('owners.bank.edit.nothing') }}</AlertDescription>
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

        <!-- The bank: picked from the agency country's catalog, or typed. -->
        <FormField
          v-slot="{ componentField }"
          name="bank_name"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel
              >{{ t('owners.bank.fields.bank') }}<span class="text-destructive">*</span></FormLabel
            >
            <Select
              v-if="catalog.length > 0"
              :model-value="bankChoice"
              @update:model-value="chooseBank"
            >
              <FormControl>
                <SelectTrigger class="w-full" data-testid="owner-bank-picker">
                  <SelectValue :placeholder="t('owners.bank.fields.bankPick')" />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="bank in catalog" :key="bank.id" :value="bank.id">
                  {{ bank.short_name }}
                </SelectItem>
                <SelectItem :value="OTHER">{{ t('owners.bank.fields.bankOther') }}</SelectItem>
              </SelectContent>
            </Select>
            <FormControl v-if="catalog.length === 0 || typingBank">
              <Input
                autocomplete="off"
                aria-required="true"
                :aria-label="catalog.length > 0 ? t('owners.bank.fields.bankTyped') : undefined"
                data-testid="owner-bank-name"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="account_type">
          <FormItem>
            <FormLabel>{{ t('owners.bank.fields.type') }}</FormLabel>
            <!-- The backend keeps the type of an existing account. -->
            <Select v-bind="componentField" :disabled="editing">
              <FormControl>
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="type in BANK_ACCOUNT_TYPES" :key="type" :value="type">
                  {{ t(`owners.bank.types.${type}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormDescription v-if="editing">{{ t('owners.bank.edit.typeFixed') }}</FormDescription>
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
              }}<span v-if="!editing" class="text-destructive">*</span></FormLabel
            >
            <FormControl>
              <Input
                autocomplete="off"
                inputmode="text"
                spellcheck="false"
                :aria-required="!editing"
                :placeholder="editing ? keepHint(account?.account_number_last4) : undefined"
                data-testid="owner-bank-number"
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
              ><Input
                autocomplete="off"
                spellcheck="false"
                :placeholder="editing ? keepHint(account?.iban_last4) : undefined"
                v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-slot="{ componentField }"
          name="swift"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('owners.bank.fields.swift') }}</FormLabel>
            <FormControl
              ><Input
                autocomplete="off"
                spellcheck="false"
                maxlength="11"
                :placeholder="editing ? keepHint(account?.swift_code_partial) : undefined"
                data-testid="owner-bank-swift"
                v-bind="componentField"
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
          <FormItem class="grid gap-1.5 self-end sm:col-span-2">
            <div class="flex items-center gap-3">
              <FormControl>
                <!-- A primary account stays primary until another one is made primary. -->
                <Checkbox
                  :model-value="value"
                  :disabled="!!account?.is_primary"
                  data-testid="owner-bank-primary"
                  @update:model-value="handleChange"
                />
              </FormControl>
              <FormLabel class="font-normal">{{ t('owners.bank.fields.primary') }}</FormLabel>
            </div>
            <FormDescription v-if="account?.is_primary">{{
              t('owners.bank.edit.primaryFixed')
            }}</FormDescription>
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
          {{ editing ? t('owners.bank.edit.submit') : t('owners.bank.add.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
