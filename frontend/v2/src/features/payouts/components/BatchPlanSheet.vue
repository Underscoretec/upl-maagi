<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Banknote, CircleAlert, CircleCheck, Clock, LoaderCircle, TriangleAlert } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useFieldArray, useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { isAmount, toMinor } from '@/features/leases/create/schema'
import { currencyDigits } from '@/features/properties/create/units'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { createBatch, getAgencyFunds, payoutErrorKey, payoutKeys } from '../api'
import { owesNow, ownerLabel, titledName } from '../display'
import { batchPlanSchema, type BatchPlanValues } from '../schemas'
import { BATCH_METHODS, type ApiBatch, type OwnerFundsRow } from '../types'

/**
 * Prepare a batch (old app: BatchPlanDrawer). Each owner starts at what they
 * have available; raising an amount adds an agency advance (approved by the
 * agency owner, recovered from the owner's next collections), and an owner can
 * be deferred to a later batch. POST /payment-batches drafts one disbursement
 * per owner; the result says which could not be added.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ owners: OwnerFundsRow[] }>()
const emit = defineEmits<{ created: [batch: ApiBatch]; view: [batch: ApiBatch] }>()

const { t, te, locale } = useI18n()
const queryClient = useQueryClient()

/** Owners who owe the agency cannot be paid; the others, by id. */
const byId = computed(
  () => new Map(props.owners.filter((o) => !owesNow(o)).map((o) => [o.owner_id, o])),
)
const currency = computed(() => props.owners[0]?.currency ?? 'XOF')

const { handleSubmit, resetForm, values, submitCount } = useForm({
  validationSchema: computed(() => toTypedSchema(batchPlanSchema(currency.value))),
  initialValues: { notes: '', rows: [] } as BatchPlanValues,
})
const { fields, remove, update } = useFieldArray<BatchPlanValues['rows'][number]>('rows')
const validateLive = computed(() => submitCount.value > 0)

/** A minor-units amount as the field shows it, in major units. */
const asText = (minor: number) => String(Math.max(minor, 0) / 10 ** currencyDigits(currency.value))

const result = ref<ApiBatch | null>(null)

const { data: agency } = useQuery({
  queryKey: payoutKeys.agencyFunds(),
  queryFn: ({ signal }) => getAgencyFunds(signal),
  enabled: open,
})

const money = (amount: number) => formatMoney({ amount, currency: currency.value }, locale.value)
const ownerOf = (id: string) => byId.value.get(id)

/** What the row pays from the owner's funds, and above it as an advance (minor units). */
function split(row: { owner_id: string; amount: string }) {
  const amount = isAmount(row.amount, currency.value) ? toMinor(row.amount, currency.value) : 0
  const available = Math.max(ownerOf(row.owner_id)?.available ?? 0, 0)
  const fromFunds = Math.min(amount, available)
  return { amount, fromFunds, advance: amount - fromFunds }
}
const totals = computed(() =>
  (values.rows ?? []).reduce(
    (sum, r) => {
      const s = split(r)
      return { fromFunds: sum.fromFunds + s.fromFunds, advance: sum.advance + s.advance }
    },
    { fromFunds: 0, advance: 0 },
  ),
)
const agencyAfter = computed(() => (agency.value?.available ?? 0) - totals.value.advance)

function payAvailable(index: number, ownerId: string) {
  const row = fields.value[index]?.value
  if (row) update(index, { ...row, amount: asText(ownerOf(ownerId)?.available ?? 0) })
}

const mutation = useMutation({
  mutationFn: (v: BatchPlanValues) =>
    createBatch({
      notes: v.notes.trim(),
      rows: v.rows.map((r) => {
        const s = split(r)
        return { owner_id: r.owner_id, amount: s.amount, advance: s.advance, method: r.method }
      }),
    }),
  onSuccess: async (batch) => {
    result.value = batch
    emit('created', batch)
    await queryClient.invalidateQueries({ queryKey: payoutKeys.all })
  },
})
watch(
  open,
  (isOpen) => {
    if (!isOpen) return
    result.value = null
    mutation.reset()
    resetForm({
      values: {
        notes: '',
        rows: [...byId.value.values()].map((o) => ({
          owner_id: o.owner_id,
          amount: asText(o.available),
          method: o.has_primary_bank ? 'bank_transfer' : 'mobile_money',
        })),
      },
    })
  },
  { immediate: true },
)

const errorKey = computed(() =>
  mutation.isError.value ? payoutErrorKey(mutation.error.value, te) : null,
)
const failedRows = computed(() => (result.value?.rows ?? []).filter((r) => r.state === 'failed'))
const rowError = (code?: string) =>
  code && te(`payouts.errors.codes.${code}`)
    ? t(`payouts.errors.codes.${code}`)
    : t('payouts.errors.generic')

const onSubmit = handleSubmit((v) => {
  if (!mutation.isPending.value) mutation.mutate(v)
})
const onOpenChange = (value: boolean) => {
  if (!mutation.isPending.value) open.value = value
}
</script>

<template>
  <Sheet :open="open" @update:open="onOpenChange">
    <SheetContent
      class="w-full gap-0 data-[side=right]:sm:max-w-6xl"
      data-testid="batch-plan-sheet"
    >
      <SheetHeader class="border-b px-6 py-5">
        <SheetTitle>{{ t('payouts.plan.title') }}</SheetTitle>
        <SheetDescription>{{ t('payouts.plan.subtitle') }}</SheetDescription>
      </SheetHeader>

      <!-- The batch was prepared: what it drafted, and who could not be added. -->
      <div
        v-if="result"
        class="grid min-h-0 flex-1 content-start gap-4 overflow-y-auto px-6 py-5"
        data-testid="batch-plan-result"
      >
        <Alert class="border-success/30 bg-success/10">
          <CircleCheck class="text-success" />
          <AlertTitle>{{
            t('payouts.plan.done.title', { reference: result.reference })
          }}</AlertTitle>
          <AlertDescription class="text-foreground">
            {{
              t(
                'payouts.plan.done.prepared',
                { count: result.rows_total - result.rows_failed },
                result.rows_total - result.rows_failed,
              )
            }}
            <template v-if="result.rows_awaiting_approval">
              {{
                t(
                  'payouts.plan.done.awaiting',
                  { count: result.rows_awaiting_approval },
                  result.rows_awaiting_approval,
                )
              }}
            </template>
          </AlertDescription>
        </Alert>
        <Alert v-if="failedRows.length" variant="destructive" data-testid="batch-plan-failed">
          <CircleAlert />
          <AlertTitle>{{
            t('payouts.plan.done.failed', { count: failedRows.length }, failedRows.length)
          }}</AlertTitle>
          <AlertDescription>
            <ul class="grid gap-1">
              <li v-for="row in failedRows" :key="row.id">
                {{
                  titledName(t, row.owner_name, row.owner_salutation) ||
                  ownerLabel(t, ownerOf(row.owner_id))
                }}
                ·
                {{ rowError(row.error_code) }}
              </li>
            </ul>
          </AlertDescription>
        </Alert>
      </div>

      <form
        v-else
        id="batch-plan-form"
        class="grid min-h-0 flex-1 content-start gap-4 overflow-y-auto px-6 py-5"
        novalidate
        @submit="onSubmit"
      >
        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="batch-plan-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <Empty v-if="fields.length === 0" class="border py-12" data-testid="batch-plan-empty">
          <EmptyHeader>
            <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
              <Banknote class="size-6" aria-hidden="true" />
            </EmptyMedia>
            <EmptyTitle class="text-base">{{ t('payouts.plan.emptyTitle') }}</EmptyTitle>
            <EmptyDescription>{{ t('payouts.plan.empty') }}</EmptyDescription>
          </EmptyHeader>
        </Empty>

        <div v-else class="overflow-hidden rounded-xl border">
          <Table data-testid="batch-plan-table">
            <TableHeader class="bg-muted/50">
              <TableRow class="hover:bg-transparent">
                <TableHead class="pl-4">{{ t('payouts.funds.col.owner') }}</TableHead>
                <TableHead class="text-right">{{ t('payouts.funds.col.available') }}</TableHead>
                <TableHead class="text-right">{{ t('payouts.plan.col.amount') }}</TableHead>
                <TableHead>{{ t('payouts.plan.col.method') }}</TableHead>
                <TableHead class="pr-4"
                  ><span class="sr-only">{{ t('payouts.funds.col.actions') }}</span></TableHead
                >
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="(field, index) in fields"
                :key="field.key"
                class="align-top"
                :data-testid="`batch-plan-row-${field.value.owner_id}`"
              >
                <TableCell class="pl-4">
                  <div class="grid max-w-56">
                    <span class="truncate font-medium">{{
                      ownerLabel(t, ownerOf(field.value.owner_id))
                    }}</span>
                    <span class="font-mono text-xs text-muted-foreground">{{
                      ownerOf(field.value.owner_id)?.owner_code
                    }}</span>
                    <span
                      v-if="
                        values.rows?.[index]?.method === 'bank_transfer' &&
                        !ownerOf(field.value.owner_id)?.has_primary_bank
                      "
                      class="mt-1 inline-flex items-center gap-1 text-xs text-warning"
                    >
                      <TriangleAlert class="size-3.5" aria-hidden="true" />{{
                        t('payouts.plan.noBank')
                      }}
                    </span>
                    <span
                      v-if="ownerOf(field.value.owner_id)?.not_cleared"
                      class="mt-1 text-xs text-muted-foreground"
                    >
                      {{
                        t('payouts.plan.notCleared', {
                          amount: money(ownerOf(field.value.owner_id)!.not_cleared),
                        })
                      }}
                    </span>
                  </div>
                </TableCell>
                <TableCell class="pt-4 text-right tabular-nums text-muted-foreground">
                  {{ money(Math.max(ownerOf(field.value.owner_id)?.available ?? 0, 0)) }}
                </TableCell>
                <TableCell class="text-right">
                  <FormField
                    v-slot="{ componentField }"
                    :name="`rows[${index}].amount`"
                    :validate-on-model-update="validateLive"
                  >
                    <FormItem class="justify-items-end gap-1">
                      <FormLabel class="sr-only">{{ t('payouts.plan.col.amount') }}</FormLabel>
                      <FormControl>
                        <Input
                          inputmode="decimal"
                          autocomplete="off"
                          class="w-36 text-right tabular-nums"
                          :class="
                            split(values.rows?.[index] ?? field.value).advance > 0 &&
                            'border-warning bg-warning/10'
                          "
                          :data-testid="`batch-plan-amount-${field.value.owner_id}`"
                          v-bind="componentField"
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  </FormField>
                  <div
                    v-if="split(values.rows?.[index] ?? field.value).advance > 0"
                    class="mt-1.5 grid justify-items-end text-xs"
                    :data-testid="`batch-plan-advance-${field.value.owner_id}`"
                  >
                    <span class="font-medium text-warning">{{
                      t('payouts.plan.advance', {
                        amount: money(split(values.rows?.[index] ?? field.value).advance),
                      })
                    }}</span>
                    <span class="max-w-56 text-right text-muted-foreground">{{
                      t('payouts.plan.advanceHint')
                    }}</span>
                    <Button
                      variant="link"
                      size="xs"
                      class="h-auto p-0"
                      @click="payAvailable(index, field.value.owner_id)"
                    >
                      {{ t('payouts.plan.payAvailable') }}
                    </Button>
                  </div>
                  <p
                    v-else-if="(ownerOf(field.value.owner_id)?.available ?? 0) <= 0"
                    class="mt-1.5 max-w-56 text-right text-xs text-muted-foreground"
                  >
                    {{ t('payouts.plan.nothingAvailable') }}
                  </p>
                </TableCell>
                <TableCell>
                  <FormField v-slot="{ componentField }" :name="`rows[${index}].method`">
                    <FormItem>
                      <FormLabel class="sr-only">{{ t('payouts.plan.col.method') }}</FormLabel>
                      <Select v-bind="componentField">
                        <FormControl>
                          <SelectTrigger
                            class="w-40"
                            :data-testid="`batch-plan-method-${field.value.owner_id}`"
                          >
                            <SelectValue />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem v-for="m in BATCH_METHODS" :key="m" :value="m">
                            {{ t(`payouts.methods.${m}`) }}
                          </SelectItem>
                        </SelectContent>
                      </Select>
                    </FormItem>
                  </FormField>
                </TableCell>
                <TableCell class="pr-4 text-right">
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    :aria-label="
                      t('payouts.plan.deferOwner', {
                        name: ownerLabel(t, ownerOf(field.value.owner_id)),
                      })
                    "
                    :title="t('payouts.plan.defer')"
                    :data-testid="`batch-plan-defer-${field.value.owner_id}`"
                    @click="remove(index)"
                  >
                    <Clock aria-hidden="true" />
                  </Button>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>

        <template v-if="fields.length">
          <dl
            class="grid grid-cols-2 gap-x-6 gap-y-3 rounded-xl border bg-muted/40 p-4 text-sm sm:grid-cols-4"
            data-testid="batch-plan-summary"
          >
            <div>
              <dt class="text-xs tracking-wide text-muted-foreground uppercase">
                {{ t('payouts.plan.fromFunds') }}
              </dt>
              <dd class="mt-0.5 font-medium tabular-nums">{{ money(totals.fromFunds) }}</dd>
            </div>
            <div>
              <dt class="text-xs tracking-wide text-muted-foreground uppercase">
                {{ t('payouts.plan.advances') }}
              </dt>
              <dd
                class="mt-0.5 font-medium tabular-nums"
                :class="totals.advance > 0 && 'text-warning'"
              >
                {{ money(totals.advance) }}
              </dd>
            </div>
            <div>
              <dt class="text-xs tracking-wide text-muted-foreground uppercase">
                {{ t('payouts.plan.total') }}
              </dt>
              <dd
                class="mt-0.5 font-medium tabular-nums text-primary"
                data-testid="batch-plan-total"
              >
                {{ money(totals.fromFunds + totals.advance) }}
              </dd>
            </div>
            <div v-if="totals.advance > 0 && agency">
              <dt class="text-xs tracking-wide text-muted-foreground uppercase">
                {{ t('payouts.plan.agencyFunds') }}
              </dt>
              <dd class="mt-0.5 flex flex-wrap items-baseline gap-x-1 tabular-nums">
                <span class="text-muted-foreground">{{ money(agency.available) }}</span>
                <span aria-hidden="true">→</span>
                <span class="font-medium" :class="agencyAfter < 0 && 'text-destructive'">{{
                  money(agencyAfter)
                }}</span>
              </dd>
            </div>
          </dl>
          <p
            v-if="totals.advance > 0 && agency && agencyAfter < 0"
            class="text-sm text-destructive"
          >
            {{ t('payouts.plan.agencyShort') }}
          </p>
          <FormField
            v-slot="{ componentField }"
            name="notes"
            :validate-on-model-update="validateLive"
          >
            <FormItem>
              <FormLabel>{{ t('payouts.plan.notes') }}</FormLabel>
              <FormControl><Input maxlength="200" v-bind="componentField" /></FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </template>
      </form>

      <SheetFooter class="mt-0 flex-row justify-end border-t px-6 py-4">
        <template v-if="result">
          <Button variant="outline" shape="pill" @click="open = false">{{
            t('payouts.actions.close')
          }}</Button>
          <Button shape="pill" data-testid="batch-plan-view" @click="emit('view', result)">
            {{ t('payouts.plan.done.view') }}
          </Button>
        </template>
        <template v-else>
          <Button
            variant="outline"
            shape="pill"
            :disabled="mutation.isPending.value"
            @click="open = false"
          >
            {{ t('common.cancel') }}
          </Button>
          <Button
            type="submit"
            form="batch-plan-form"
            shape="pill"
            :disabled="mutation.isPending.value || fields.length === 0"
            data-testid="batch-plan-submit"
          >
            <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
            {{
              t(
                'payouts.plan.submit',
                { count: fields.length, amount: money(totals.fromFunds + totals.advance) },
                fields.length,
              )
            }}
          </Button>
        </template>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>
