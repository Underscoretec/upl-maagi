<script setup lang="ts">
import { computed, watch } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useFieldValue, useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'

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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { toTypedSchema } from '@/lib/zodSchema'
import { toCreateAdvancePayload } from '../payload'
import { advanceFormSchema, emptyAdvance } from '../schemas'
import {
  ADVANCE_FUNDING_SOURCES,
  ADVANCE_RECOUPMENT_MODES,
  type CreateOwnerAdvancePayload,
} from '../types'

/**
 * "Record an advance" for this owner (POST /owners/{id}/advances). It validates
 * and builds the payload; the page sends it (so the same mutation state drives
 * the error and the busy button) and closes the dialog on success. It cannot be
 * dismissed while the request runs. The advance starts as "requested": paying
 * it out is a separate decision.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ pending: boolean; errorKey: string | null }>()
const emit = defineEmits<{ submit: [payload: CreateOwnerAdvancePayload] }>()

const { t } = useI18n()
const { currency: agencyCurrency } = useAgencyCurrency()

const { handleSubmit, resetForm, submitCount } = useForm({
  validationSchema: toTypedSchema(advanceFormSchema),
  initialValues: emptyAdvance(agencyCurrency.value),
  // Changing the mode hides the other mode's field: keep what was typed in it.
  keepValuesOnUnmount: true,
})
const mode = useFieldValue<string>('recoupment_mode')

// A fresh form each time it opens.
watch(open, (isOpen) => {
  if (isOpen) resetForm({ values: emptyAdvance(agencyCurrency.value) })
})

const onSubmit = handleSubmit((values) => {
  if (!props.pending) emit('submit', toCreateAdvancePayload(values))
})
const onOpenChange = (value: boolean) => {
  if (!props.pending) open.value = value
}
const validateLive = computed(() => submitCount.value > 0)
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[90vh] overflow-y-auto sm:max-w-xl"
      data-testid="owner-advance-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{ t('owners.advances.form.title') }}</DialogTitle>
        <DialogDescription>{{ t('owners.advances.form.description') }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-advance-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form
        id="owner-advance-form"
        class="grid items-start gap-4 sm:grid-cols-2"
        novalidate
        @submit="onSubmit"
      >
        <FormField
          v-slot="{ componentField }"
          name="amount"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('owners.advances.form.amount')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl
              ><Input
                inputmode="decimal"
                autocomplete="off"
                aria-required="true"
                v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="currency"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel>{{ t('owners.advances.form.currency') }}</FormLabel>
            <FormControl
              ><Input autocomplete="off" maxlength="3" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-slot="{ componentField }"
          name="reason"
          :validate-on-model-update="validateLive"
        >
          <FormItem class="sm:col-span-2">
            <FormLabel
              >{{ t('owners.advances.form.reason')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl
              ><Textarea rows="3" maxlength="2000" aria-required="true" v-bind="componentField"
            /></FormControl>
            <p class="text-xs text-muted-foreground">{{ t('owners.advances.form.reasonHint') }}</p>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="recoupment_mode">
          <FormItem>
            <FormLabel>{{ t('owners.advances.form.mode') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="owner-advance-mode">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="m in ADVANCE_RECOUPMENT_MODES" :key="m" :value="m">
                  {{ t(`owners.advances.modes.${m}`) }}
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
            <FormControl
              ><Input
                inputmode="numeric"
                autocomplete="off"
                maxlength="3"
                aria-required="true"
                v-bind="componentField"
            /></FormControl>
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
            <FormControl
              ><Input
                inputmode="decimal"
                autocomplete="off"
                aria-required="true"
                v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="funding_source">
          <FormItem>
            <FormLabel>{{ t('owners.advances.form.source') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="owner-advance-source">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="s in ADVANCE_FUNDING_SOURCES" :key="s" :value="s">
                  {{ t(`owners.advances.sources.${s}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="recovery_start"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel>{{ t('owners.advances.form.recoveryStart') }}</FormLabel>
            <FormControl><Input type="month" v-bind="componentField" /></FormControl>
            <p class="text-xs text-muted-foreground">
              {{ t('owners.advances.form.recoveryStartHint') }}
            </p>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="fee" :validate-on-model-update="validateLive">
          <FormItem>
            <FormLabel>{{ t('owners.advances.form.fee') }}</FormLabel>
            <FormControl
              ><Input inputmode="decimal" autocomplete="off" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="agreement_note">
          <FormItem class="sm:col-span-2">
            <FormLabel>{{ t('owners.advances.form.agreement') }}</FormLabel>
            <FormControl
              ><Textarea rows="2" maxlength="1000" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="notes">
          <FormItem class="sm:col-span-2">
            <FormLabel>{{ t('owners.advances.form.notes') }}</FormLabel>
            <FormControl
              ><Textarea rows="2" maxlength="2000" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" shape="pill" :disabled="pending" @click="open = false">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="owner-advance-form"
          shape="pill"
          :disabled="pending"
          data-testid="owner-advance-submit"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t('owners.advances.form.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
