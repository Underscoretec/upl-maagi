<script setup lang="ts">
import { computed, watch } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useFieldValue, useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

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
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
  InputGroupText,
} from '@/components/ui/input-group'
import { Input } from '@/components/ui/input'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { useAgencyCurrency, useCurrentAgency } from '@/features/agency/useAgencyCurrency'
import { formatMonth } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { useAdvanceFundsCheck, useRecordAdvance } from '../composables/useOwnerDetails'
import { comingMonths } from '../display'
import { toCreateAdvancePayload } from '../payload'
import { advanceAmount, advanceFormSchema, emptyAdvance } from '../schemas'
import { ADVANCE_FUNDING_SOURCES, ADVANCE_RECOUPMENT_MODES, type ApiAdvance } from '../types'
import AdvanceFundsCheck from './AdvanceFundsCheck.vue'

/**
 * "Record an advance" for one owner (POST /owners/{id}/advances), opened from
 * the owner's page and from Finance → Owner advances. The amount the owner asks
 * for is first checked against their funds: only the part the reserve cannot
 * cover is advanced, and when it covers everything nothing can be recorded. It
 * cannot be dismissed while the request runs. The advance starts as
 * "requested": paying it out is a separate decision.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ ownerId: string }>()
const emit = defineEmits<{ recorded: [advance: ApiAdvance] }>()

const { t, locale } = useI18n()
/** An advance is in the agency's currency (GET /tenants/current): never typed. */
const { currency, loaded } = useAgencyCurrency()
const agency = useCurrentAgency()

const { handleSubmit, resetForm, setFieldValue, submitCount } = useForm({
  validationSchema: toTypedSchema(advanceFormSchema),
  initialValues: emptyAdvance(currency.value),
  // Changing the mode hides the other mode's field: keep what was typed in it.
  keepValuesOnUnmount: true,
})
const mode = useFieldValue<string>('recoupment_mode')
const recovery = useFieldValue<string>('recovery')
const requested = useFieldValue<string>('requested')
const validateLive = computed(() => submitCount.value > 0)

const { record, errorKey } = useRecordAdvance(() => props.ownerId)
const pending = computed(() => record.isPending.value)

const check = useAdvanceFundsCheck(
  () => props.ownerId,
  // Until the currency is the agency's own, not the fallback, nothing is checked.
  () => (loaded.value ? advanceAmount(requested.value ?? '', currency.value) : null),
  currency,
  open,
)
const covered = computed(() => (check.result.value?.to_advance.amount ?? 1) <= 0)
const showAmount = computed(() => !!check.result.value && !covered.value)
/** Nothing may be recorded on an unchecked amount, or when no advance is needed. */
const blocked = computed(
  () => !loaded.value || check.checking.value || !!check.errorKey.value || covered.value,
)
watch(currency, (value) => setFieldValue('currency', value, false))

// The advance is the part the reserve cannot cover; the user may still change it.
watch(check.result, (result) => {
  setFieldValue(
    'amount',
    result && result.to_advance.amount > 0 ? String(result.to_advance.amount_major) : '',
    validateLive.value,
  )
})

// A fresh form each time it opens.
watch(open, (isOpen) => {
  if (!isOpen) return
  record.reset()
  resetForm({ values: emptyAdvance(currency.value) })
  if (agency.isError.value) void agency.refetch()
})

const months = computed(() =>
  comingMonths().map((value) => ({ value, label: formatMonth(value, locale.value) })),
)

const onSubmit = handleSubmit(async (values) => {
  if (pending.value || blocked.value || !check.result.value) return
  try {
    const advance = await record.mutateAsync(toCreateAdvancePayload(values))
    open.value = false
    emit('recorded', advance)
  } catch {
    // Shown in the dialog through errorKey; what was typed stays.
  }
})
const onOpenChange = (value: boolean) => {
  if (!pending.value) open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[90vh] overflow-y-auto sm:max-w-md"
      data-testid="owner-advance-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{ t('owners.advances.form.title') }}</DialogTitle>
        <DialogDescription class="sr-only">{{
          t('owners.advances.form.description')
        }}</DialogDescription>
      </DialogHeader>

      <form id="owner-advance-form" class="grid gap-4" novalidate @submit="onSubmit">
        <FormField
          v-slot="{ componentField }"
          name="requested"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('owners.advances.form.requested')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <InputGroup>
              <FormControl>
                <InputGroupInput
                  inputmode="decimal"
                  autocomplete="off"
                  maxlength="16"
                  aria-required="true"
                  data-testid="owner-advance-requested"
                  v-bind="componentField"
                />
              </FormControl>
              <InputGroupAddon align="inline-end"
                ><InputGroupText>{{ loaded ? currency : '—' }}</InputGroupText></InputGroupAddon
              >
            </InputGroup>
            <FormMessage />
          </FormItem>
        </FormField>

        <AdvanceFundsCheck
          :checking="check.checking.value"
          :result="check.result.value ?? null"
          :error-key="check.errorKey.value"
          @retry="check.retry()"
        />

        <FormField
          v-if="showAmount"
          v-slot="{ componentField }"
          name="amount"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('owners.advances.form.amount')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <InputGroup>
              <FormControl>
                <InputGroupInput
                  inputmode="decimal"
                  autocomplete="off"
                  maxlength="16"
                  aria-required="true"
                  data-testid="owner-advance-amount"
                  v-bind="componentField"
                />
              </FormControl>
              <InputGroupAddon align="inline-end"
                ><InputGroupText>{{ loaded ? currency : '—' }}</InputGroupText></InputGroupAddon
              >
            </InputGroup>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-slot="{ componentField }"
          name="reason"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('owners.advances.form.reason')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl>
              <Textarea
                rows="3"
                maxlength="2000"
                :placeholder="t('owners.advances.form.reasonPlaceholder')"
                aria-required="true"
                data-testid="owner-advance-reason-input"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="funding_source">
          <FormItem>
            <FormLabel>{{ t('owners.advances.form.source') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="owner-advance-source"
                  ><SelectValue
                /></SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="value in ADVANCE_FUNDING_SOURCES" :key="value" :value="value">
                  {{ t(`owners.advances.sources.${value}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="recovery">
          <FormItem>
            <FormLabel>{{ t('owners.advances.form.recoveryStart') }}</FormLabel>
            <FormControl>
              <RadioGroup class="sm:grid-cols-2" v-bind="componentField">
                <label
                  v-for="choice in ['next', 'month'] as const"
                  :key="choice"
                  class="flex cursor-pointer items-center gap-2 rounded-sm border px-3 py-2 text-sm has-data-checked:border-primary has-data-checked:bg-primary/5 has-data-checked:text-primary"
                >
                  <RadioGroupItem
                    :value="choice"
                    :data-testid="`owner-advance-recovery-${choice}`"
                  />
                  {{
                    t(
                      choice === 'next'
                        ? 'owners.advances.form.next'
                        : 'owners.advances.form.fromMonth',
                    )
                  }}
                </label>
              </RadioGroup>
            </FormControl>
          </FormItem>
        </FormField>
        <FormField
          v-if="recovery === 'month'"
          v-slot="{ componentField }"
          name="recovery_start"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('owners.advances.form.month')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger
                  class="w-full"
                  aria-required="true"
                  data-testid="owner-advance-month"
                >
                  <SelectValue :placeholder="t('owners.advances.form.monthPlaceholder')" />
                </SelectTrigger>
              </FormControl>
              <SelectContent class="max-h-64">
                <SelectItem v-for="month in months" :key="month.value" :value="month.value">
                  {{ month.label }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-slot="{ componentField }"
          name="agreement_note"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel>{{ t('owners.advances.form.agreement') }}</FormLabel>
            <FormControl>
              <Textarea
                rows="3"
                maxlength="1000"
                :placeholder="t('owners.advances.form.agreementPlaceholder')"
                data-testid="owner-advance-agreement"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="recoupment_mode">
          <FormItem>
            <FormLabel>{{ t('owners.advances.form.mode') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="owner-advance-mode"
                  ><SelectValue
                /></SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="value in ADVANCE_RECOUPMENT_MODES" :key="value" :value="value">
                  {{ t(`owners.advances.modes.${value}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-if="mode === 'percentage'"
          v-slot="{ componentField }"
          name="recoupment_rate"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('owners.advances.form.rate')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl>
              <Input
                inputmode="numeric"
                autocomplete="off"
                maxlength="3"
                aria-required="true"
                data-testid="owner-advance-rate"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-if="mode === 'fixed_amount'"
          v-slot="{ componentField }"
          name="recoupment_fixed"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('owners.advances.form.fixed')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <InputGroup>
              <FormControl>
                <InputGroupInput
                  inputmode="decimal"
                  autocomplete="off"
                  maxlength="16"
                  aria-required="true"
                  data-testid="owner-advance-fixed"
                  v-bind="componentField"
                />
              </FormControl>
              <InputGroupAddon align="inline-end"
                ><InputGroupText>{{ loaded ? currency : '—' }}</InputGroupText></InputGroupAddon
              >
            </InputGroup>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="fee" :validate-on-model-update="validateLive">
          <FormItem>
            <FormLabel>{{ t('owners.advances.form.fee') }}</FormLabel>
            <InputGroup>
              <FormControl>
                <InputGroupInput
                  inputmode="decimal"
                  autocomplete="off"
                  maxlength="16"
                  data-testid="owner-advance-fee"
                  v-bind="componentField"
                />
              </FormControl>
              <InputGroupAddon align="inline-end"
                ><InputGroupText>{{ loaded ? currency : '—' }}</InputGroupText></InputGroupAddon
              >
            </InputGroup>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-slot="{ componentField }"
          name="notes"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel>{{ t('owners.advances.form.notes') }}</FormLabel>
            <FormControl>
              <Textarea
                rows="2"
                maxlength="2000"
                data-testid="owner-advance-notes"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <Alert
        v-if="agency.isError.value"
        variant="destructive"
        role="alert"
        data-testid="owner-advance-currency-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('owners.advances.form.currencyError') }}
          <Button variant="outline" size="sm" @click="agency.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>

      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-advance-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <DialogFooter>
        <Button variant="outline" shape="pill" :disabled="pending" @click="open = false">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="owner-advance-form"
          shape="pill"
          :disabled="pending || blocked"
          data-testid="owner-advance-submit"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t('owners.advances.form.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
