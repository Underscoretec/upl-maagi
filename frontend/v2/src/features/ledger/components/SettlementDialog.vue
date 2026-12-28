<script setup lang="ts">
import { computed, watch } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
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
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { ledgerErrorKey, ledgerKeys, settleRenterAccount } from '../api'
import { escalateSchema, initiateSchema } from '../schema'
import type { SettlementAction } from '../types'

/**
 * A renter account's settlement step that needs a word from the user (old
 * app: the two modals): the day the settlement is due, or why the renter goes
 * to collections.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ accountId: string; name: string; mode: 'initiate' | 'escalate' }>()

const { t, te } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const OUTCOME = { testId: 'ledger-outcome' }

const isInitiate = computed(() => props.mode === 'initiate')
const initial = () => ({ dueDate: '', reason: '' })
const { handleSubmit, resetForm } = useForm({
  validationSchema: computed(() =>
    toTypedSchema(isInitiate.value ? initiateSchema : escalateSchema),
  ),
  initialValues: initial(),
})
watch(open, (isOpen) => {
  if (isOpen) resetForm({ values: initial() })
})

const settle = useMutation({
  mutationFn: (body: SettlementAction) => settleRenterAccount(props.accountId, body),
  onSuccess: async () => {
    await queryClient.invalidateQueries({ queryKey: ledgerKeys.all })
    toast.success(t(`ledger.settlement.${props.mode}Done`, { name: props.name }), OUTCOME)
    open.value = false
  },
  onError: (error) =>
    toast.error(t(ledgerErrorKey(error, te, `ledger.settlement.${props.mode}Failed`)), OUTCOME),
})
const submit = handleSubmit((values) => {
  const v = values as { dueDate?: string; reason?: string }
  const body: SettlementAction = isInitiate.value
    ? { action: 'initiate-settlement', settlement_due_date: v.dueDate ?? '' }
    : { action: 'escalate', reason: (v.reason ?? '').trim() }
  return settle.mutateAsync(body).catch(() => undefined)
})

function onOpenChange(value: boolean) {
  if (!value && settle.isPending.value) return
  open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" :data-testid="`ledger-${mode}-dialog`">
      <DialogHeader>
        <DialogTitle>{{ t(`ledger.settlement.${mode}`) }}</DialogTitle>
        <DialogDescription>
          {{ t(`ledger.settlement.${mode}Description`, { name }) }}
        </DialogDescription>
      </DialogHeader>

      <form :id="`ledger-${mode}-form`" class="grid gap-4" novalidate @submit="submit">
        <FormField v-if="isInitiate" v-slot="{ componentField }" name="dueDate">
          <FormItem>
            <FormLabel>
              {{ t('ledger.settlement.dueDate') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <DatePicker
                v-bind="componentField"
                class="w-full"
                :placeholder="t('ledger.settlement.dueDatePlaceholder')"
                data-testid="ledger-initiate-date"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-else v-slot="{ componentField }" name="reason">
          <FormItem>
            <FormLabel>
              {{ t('ledger.settlement.reason') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Textarea
                rows="3"
                aria-required="true"
                :placeholder="t('ledger.settlement.reasonPlaceholder')"
                data-testid="ledger-escalate-reason"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button
          variant="outline"
          class="rounded-full"
          :disabled="settle.isPending.value"
          @click="onOpenChange(false)"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          :form="`ledger-${mode}-form`"
          class="rounded-full"
          :variant="isInitiate ? 'default' : 'destructive'"
          :disabled="settle.isPending.value"
          :data-testid="`ledger-${mode}-submit`"
        >
          <Spinner v-if="settle.isPending.value" />
          {{ t(`ledger.settlement.${mode}Confirm`) }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
