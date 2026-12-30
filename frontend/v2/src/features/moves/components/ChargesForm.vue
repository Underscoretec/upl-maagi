<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMutation } from '@tanstack/vue-query'
import { CircleAlert, Info, LoaderCircle, Plus, Trash2 } from '@lucide/vue'
import { useFieldArray, useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import CurrencyText from '@/components/CurrencyText.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { DialogFooter } from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
  InputGroupText,
} from '@/components/ui/input-group'
import { ensureAgencyFigures, useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useToast } from '@/composables/useToast'
import { currencySymbol, formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import {
  chargeRow,
  chargesSchema,
  CODE_MAX,
  copy,
  configureErrorKey,
  resetCharges,
  saveCharges,
  type Charge,
  type ChargeEditor,
  type ChargeRow,
} from '../configure'

/** The agency's own charges, beside the inherited ones. A same code replaces one. */
const props = defineProps<{ editor: ChargeEditor; close: () => void }>()
const emit = defineEmits<{ dirty: [value: boolean]; busy: [value: boolean]; saved: [] }>()

const { t, locale } = useI18n()
const toast = useToast()
const { currency } = useAgencyCurrency()

const initial = props.editor.override.map(chargeRow)
const form = useForm<{ items: ChargeRow[] }>({
  initialValues: { items: copy(initial) },
  validationSchema: toTypedSchema(
    chargesSchema(
      () => currency.value,
      () => locale.value,
    ),
  ),
  keepValuesOnUnmount: true,
})
const { fields, push, remove } = useFieldArray<ChargeRow>('items')

const dirty = computed(() => JSON.stringify(form.values.items) !== JSON.stringify(initial))
watch(dirty, (value) => emit('dirty', value), { immediate: true })

const hasOverride = props.editor.override.length > 0
/** The effective list holds the agency's rows too; the rest is inherited. */
const inherited = computed(() => {
  const own = new Set(props.editor.override.map((charge) => charge.code))
  return props.editor.effective.filter((charge) => !own.has(charge.code))
})
const added = computed(() => new Set((form.values.items ?? []).map((row) => row.code.trim())))
/** Amounts are in the agency's currency: one in another is typed again, not converted. */
async function override(charge: Charge) {
  const agency = (await ensureAgencyFigures()).currency
  if (added.value.has(charge.code)) return
  const row = chargeRow(charge)
  push(charge.currency === agency ? row : { ...row, amount: '', currency: '' })
}

const resetting = ref(false)
const mutation = useMutation({
  mutationFn: async (items: ChargeRow[] | null) => {
    if (!items) return resetCharges()
    // The agency's own currency, not the fallback shown while it loads.
    return saveCharges(items, (await ensureAgencyFigures()).currency, locale.value)
  },
  onSuccess: (_, items) => {
    toast.success(t(`moves.configure.charges.${items ? 'saved' : 'reset'}`))
    emit('saved')
  },
  onSettled: () => (resetting.value = false),
})
watch(mutation.isPending, (value) => emit('busy', value))

const submit = form.handleSubmit((values) => {
  if (mutation.isPending.value) return
  // No rows left clears the agency's charges: the same as a reset, so ask.
  if (!values.items.length) resetting.value = true
  else mutation.mutate(values.items)
})
const rowCurrency = (index: number) => form.values.items?.[index]?.currency || currency.value
const rowName = (index: number) => t('moves.configure.charge', { number: index + 1 })
</script>

<template>
  <form class="grid grid-cols-1 gap-4" novalidate data-testid="charges-form" @submit="submit">
    <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-2">
      <section class="grid grid-cols-1 gap-3" aria-labelledby="charges-own">
        <h3
          id="charges-own"
          class="flex flex-wrap items-center gap-2 text-xs font-semibold tracking-wide text-muted-foreground uppercase"
        >
          {{ t('moves.configure.charges.own') }}
          <Badge variant="tag-success">{{ t('moves.configure.rows', fields.length) }}</Badge>
        </h3>
        <div
          v-for="(field, index) in fields"
          :key="field.key"
          class="grid grid-cols-[minmax(0,1fr)_minmax(0,1.3fr)_auto] items-start gap-2 sm:grid-cols-[minmax(0,1fr)_minmax(0,1.3fr)_8.5rem_auto]"
          data-testid="charge-row"
        >
          <FormField v-slot="{ componentField }" :name="`items[${index}].code`">
            <FormItem>
              <FormControl>
                <Input
                  v-bind="componentField"
                  :maxlength="CODE_MAX"
                  :placeholder="t('moves.configure.code')"
                  :aria-label="t('moves.configure.codeOf', { row: rowName(index) })"
                  autocomplete="off"
                  data-testid="charge-code"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" :name="`items[${index}].label`">
            <FormItem>
              <FormControl>
                <Input
                  v-bind="componentField"
                  :maxlength="CODE_MAX"
                  :placeholder="t('moves.configure.label')"
                  :aria-label="t('moves.configure.labelOf', { row: rowName(index) })"
                  autocomplete="off"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" :name="`items[${index}].amount`">
            <FormItem class="order-last col-span-2 sm:order-none sm:col-span-1">
              <InputGroup>
                <FormControl>
                  <InputGroupInput
                    v-bind="componentField"
                    inputmode="decimal"
                    autocomplete="off"
                    class="text-right"
                    :aria-label="
                      t('moves.configure.amountOf', {
                        row: rowName(index),
                        currency: currencySymbol(rowCurrency(index), locale),
                      })
                    "
                    data-testid="charge-amount"
                  />
                </FormControl>
                <InputGroupAddon align="inline-end">
                  <InputGroupText><CurrencyText :currency="rowCurrency(index)" /></InputGroupText>
                </InputGroupAddon>
              </InputGroup>
              <FormMessage />
            </FormItem>
          </FormField>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            class="mt-0.5 text-muted-foreground"
            :aria-label="t('moves.configure.remove', { row: rowName(index) })"
            data-testid="charge-remove"
            @click="remove(index)"
          >
            <Trash2 aria-hidden="true" />
          </Button>
        </div>
        <p v-if="!fields.length" class="text-sm text-muted-foreground">
          {{ t('moves.configure.charges.none') }}
        </p>
        <Button
          type="button"
          variant="outline-primary"
          size="sm"
          shape="pill"
          class="justify-self-start"
          data-testid="charge-add"
          @click="push({ code: '', label: '', amount: '', currency: '' })"
        >
          <Plus aria-hidden="true" />{{ t('moves.configure.charges.add') }}
        </Button>
        <Alert class="border-primary/20 bg-primary/10 *:[svg]:text-primary">
          <Info />
          <AlertDescription>{{ t('moves.configure.charges.hint') }}</AlertDescription>
        </Alert>
      </section>

      <section
        class="grid grid-cols-1 content-start gap-3 lg:self-stretch lg:border-l lg:pl-6"
        aria-labelledby="charges-inherited"
      >
        <h3
          id="charges-inherited"
          class="flex flex-wrap items-center gap-2 text-xs font-semibold tracking-wide text-muted-foreground uppercase"
        >
          {{ t('moves.configure.charges.inherited') }}
          <Badge variant="muted">{{ t('moves.configure.readOnly') }}</Badge>
          <span class="ml-auto font-normal tracking-normal normal-case">
            {{ t('moves.configure.items', inherited.length) }}
          </span>
        </h3>
        <ul v-if="inherited.length" class="divide-y rounded-xl border text-sm">
          <li
            v-for="charge in inherited"
            :key="charge.code"
            class="flex flex-wrap items-center gap-3 px-3 py-2.5"
            data-testid="inherited-charge"
          >
            <span class="grid min-w-0 flex-1 basis-32 justify-items-start gap-1 wrap-anywhere">
              <span class="font-medium">{{ charge.label || charge.code }}</span>
              <Badge
                variant="outline"
                class="h-auto max-w-full rounded-md whitespace-normal text-muted-foreground"
                >{{ charge.code }}</Badge
              >
            </span>
            <span class="font-medium whitespace-nowrap tabular-nums">
              {{ formatMoney({ amount: charge.amount, currency: charge.currency }, locale) }}
            </span>
            <Button
              type="button"
              variant="link"
              size="sm"
              class="h-auto p-0"
              :disabled="added.has(charge.code)"
              :aria-label="
                t('moves.configure.charges.overrideOf', { name: charge.label || charge.code })
              "
              data-testid="charge-override"
              @click="override(charge)"
            >
              {{ t('moves.configure.charges.override') }}
            </Button>
          </li>
        </ul>
        <p v-else class="text-sm text-muted-foreground">
          {{ t('moves.configure.charges.noInherited') }}
        </p>
      </section>
    </div>

    <Alert
      v-if="mutation.error.value"
      variant="destructive"
      role="alert"
      data-testid="configure-error"
    >
      <CircleAlert />
      <AlertDescription>{{ t(configureErrorKey(mutation.error.value, 'save')) }}</AlertDescription>
    </Alert>

    <DialogFooter class="sm:items-center sm:justify-between">
      <Button
        v-if="hasOverride"
        type="button"
        variant="link"
        size="sm"
        class="h-auto p-0 text-muted-foreground"
        :disabled="mutation.isPending.value"
        data-testid="configure-reset"
        @click="resetting = true"
      >
        {{ t('moves.configure.charges.resetAll') }}
      </Button>
      <div class="flex flex-col-reverse gap-2 sm:ml-auto sm:flex-row">
        <Button
          type="button"
          variant="outline"
          shape="pill"
          :disabled="mutation.isPending.value"
          data-testid="configure-cancel"
          @click="close()"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          shape="pill"
          :disabled="!dirty || mutation.isPending.value"
          data-testid="configure-save"
        >
          <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
          {{ t('moves.configure.save') }}
        </Button>
      </div>
    </DialogFooter>
  </form>

  <ConfirmActionDialog
    :open="resetting"
    :title="t('moves.configure.charges.resetAll')"
    :description="t('moves.configure.charges.resetConfirm')"
    :confirm-label="t('moves.configure.charges.resetAll')"
    destructive
    :pending="mutation.isPending.value"
    @confirm="mutation.mutate(null)"
    @cancel="resetting = false"
  />
</template>
