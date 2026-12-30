<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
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
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { ensureAgencyFigures, useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { toMinor } from '@/features/leases/create/schema'
import { currencySymbol } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { useRequestChange } from '../composables/useRequestChange'
import { completeRequest } from '../requests/api'
import { completeSchema, type CompleteValues } from '../requests/schemas'

/** "Complete Request": what was done, and what it cost. Mounted while open. */
const props = defineProps<{ id: string; title: string }>()
const emit = defineEmits<{ close: [] }>()

const { t, locale } = useI18n()
const { currency } = useAgencyCurrency()

const form = useForm<CompleteValues>({
  initialValues: { notes: '', actual_cost: '' },
  validationSchema: computed(() => toTypedSchema(completeSchema(currency.value))),
})

const { send, pending, moved, errorKey } = useRequestChange<CompleteValues>({
  id: props.id,
  action: 'complete',
  async send({ notes, actual_cost }) {
    if (!actual_cost) return completeRequest(props.id, notes)
    // The agency's own currency, not the fallback shown while it loads.
    const { currency: code } = await ensureAgencyFigures()
    return completeRequest(props.id, notes, {
      amount: toMinor(actual_cost, code),
      currency: code,
    })
  },
  done: () => t('maintenance.requests.complete.done'),
  onDone: () => emit('close'),
})

const submit = form.handleSubmit(send)
function close() {
  if (!pending.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && close()">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-lg" data-testid="complete-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('maintenance.requests.complete.title') }}</DialogTitle>
        <DialogDescription>{{ t('maintenance.requests.complete.description') }}</DialogDescription>
      </DialogHeader>
      <p class="text-sm font-medium wrap-anywhere">{{ title }}</p>

      <form class="grid gap-4" novalidate data-testid="complete-form" @submit="submit">
        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="complete-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>
        <FormField v-slot="{ componentField }" name="notes">
          <FormItem>
            <FormLabel>{{ t('maintenance.requests.complete.notes') }} *</FormLabel>
            <FormControl>
              <Textarea
                v-bind="componentField"
                rows="4"
                maxlength="2000"
                :placeholder="t('maintenance.requests.complete.notesPlaceholder')"
                aria-required="true"
                data-testid="complete-notes"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="actual_cost">
          <FormItem>
            <FormLabel>
              {{
                t('maintenance.requests.complete.actualCost', {
                  currency: currencySymbol(currency, locale),
                })
              }}
            </FormLabel>
            <FormControl>
              <Input
                v-bind="componentField"
                inputmode="decimal"
                autocomplete="off"
                data-testid="complete-cost"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <DialogFooter>
          <Button type="button" variant="outline" :disabled="pending" @click="close">
            {{ t('common.cancel') }}
          </Button>
          <Button type="submit" :disabled="pending || moved" data-testid="complete-submit">
            <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
            {{ t('maintenance.requests.complete.confirm') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
