<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { CircleAlert, FileDown, Info, LoaderCircle, Plus, Trash2, Wrench } from '@lucide/vue'
import { useFieldArray, useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import CurrencyText from '@/components/CurrencyText.vue'
import DatePicker from '@/components/DatePicker.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
  InputGroupText,
} from '@/components/ui/input-group'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Textarea } from '@/components/ui/textarea'
import { ensureAgencyFigures, useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useToast } from '@/composables/useToast'
import { downloadBlob } from '@/lib/download'
import { currencySymbol, formatDate, formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { copy } from '../configure'
import {
  createRepair,
  direction,
  finalizeSettlement,
  getStandardCharges,
  majorText,
  RESTORATION,
  saveSettlement,
  SECTIONS,
  settlementErrorKey,
  settlementKeys,
  settlementSchema,
  settlementValues,
  statementPdf,
  totals,
  type LineRow,
  type Settlement,
  type SettlementValues,
} from '../settlement'

/** The lines, totals and next steps of one settlement. Read-only once finalized. */
const props = defineProps<{ moveId: string; settlement: Settlement }>()
const emit = defineEmits<{ dirty: [value: boolean] }>()

const { t, te, locale } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const agency = useAgencyCurrency()
const currency = computed(() => props.settlement.deposit.currency || agency.currency.value)

const baseline = ref(settlementValues(props.settlement))
const form = useForm<SettlementValues>({
  initialValues: copy(baseline.value),
  validationSchema: toTypedSchema(
    settlementSchema(
      () => currency.value,
      () => locale.value,
    ),
  ),
  keepValuesOnUnmount: true,
})
const { fields, push, remove } = useFieldArray<LineRow>('lines')

const locked = computed(() => props.settlement.finalized)
const dirty = computed(
  () => !locked.value && JSON.stringify(form.values) !== JSON.stringify(baseline.value),
)
watch(dirty, (value) => emit('dirty', value), { immediate: true })

function reset(settlement: Settlement) {
  baseline.value = settlementValues(settlement)
  form.resetForm({ values: copy(baseline.value) })
}
// A refresh never overwrites unsaved edits, unless there is nothing left to edit.
watch(
  () => props.settlement,
  (next) => {
    if (next.finalized || !dirty.value) reset(next)
  },
)

const schedule = useQuery({
  queryKey: settlementKeys.schedule(),
  queryFn: ({ signal }) => getStandardCharges(signal),
  enabled: computed(() => !locked.value),
})

const newLine = (over: Partial<LineRow> = {}): LineRow => ({
  id: '',
  section: RESTORATION,
  label: '',
  amount: '',
  currency: '',
  source: 'manual',
  baremeRef: '',
  evidenceFileId: '',
  workOrderId: '',
  ...over,
})
const picked = ref('')
async function addStandard(code: unknown) {
  const item = schedule.data.value?.find((charge) => charge.code === code)
  if (!item) return
  picked.value = item.code
  // In another currency the amount is typed again, not converted.
  const same = item.currency === currency.value
  push(
    newLine({
      label: item.label,
      baremeRef: item.code,
      amount: same ? majorText(item.amount, item.currency) : '',
    }),
  )
  await nextTick()
  picked.value = ''
}

type Step = { kind: 'save'; values: SettlementValues } | { kind: 'finalize' } | RepairStep
type RepairStep = { kind: 'repair'; lineId: string }

const confirming = ref(false)
const step = useMutation({
  mutationFn: async (next: Step) => {
    if (next.kind === 'finalize') return finalizeSettlement(props.moveId)
    if (next.kind === 'repair') return createRepair(props.moveId, next.lineId)
    const own = props.settlement.deposit.currency || (await ensureAgencyFigures()).currency
    return saveSettlement(props.moveId, next.values, own, locale.value)
  },
  onSuccess: (settlement, next) => {
    reset(settlement)
    queryClient.setQueryData(settlementKeys.detail(props.moveId), settlement)
    toast.success(t(`moves.settlement.done.${next.kind}`))
  },
  // The request may have arrived, or someone else finalized it: show what is stored.
  onError: () => queryClient.invalidateQueries({ queryKey: settlementKeys.detail(props.moveId) }),
  onSettled: () => (confirming.value = false),
})
const statement = useMutation({
  mutationFn: () => statementPdf(props.moveId, t('moves.settlement.title'), locale.value),
  onSuccess: (blob) => downloadBlob(blob, 'settlement-statement.pdf'),
})
const busy = computed(() => step.isPending.value || statement.isPending.value)
const failure = computed(() => {
  if (step.error.value) return settlementErrorKey(step.error.value, step.variables.value!.kind)
  if (statement.error.value) return settlementErrorKey(statement.error.value, 'statement')
  return ''
})

function run(next: Step) {
  if (busy.value) return
  statement.reset()
  step.mutate(next)
}
const submit = form.handleSubmit((values) => run({ kind: 'save', values }))
function download() {
  if (busy.value) return
  step.reset()
  statement.mutate()
}

const sum = computed(() =>
  totals(props.settlement.deposit, form.values.lines ?? [], currency.value, locale.value),
)
const show = (amount: number | undefined) =>
  amount === undefined ? '—' : formatMoney({ amount, currency: currency.value }, locale.value)

const line = (index: number) => form.values.lines?.[index]
const rowCurrency = (index: number) => line(index)?.currency || currency.value
const rowName = (index: number) => t('moves.settlement.line', { number: index + 1 })
/** A section the app does not know is shown as sent. */
const sectionLabel = (section: string) =>
  te(`moves.settlement.sections.${section}`) ? t(`moves.settlement.sections.${section}`) : section
const sections = (section: string | undefined) =>
  !section || (SECTIONS as readonly string[]).includes(section) ? SECTIONS : [...SECTIONS, section]

/** Only on a stored restoration line, and not over unsaved edits: the answer replaces them. */
const canRepair = (index: number) => {
  const row = line(index)
  return !!row?.id && !row.workOrderId && row.section === RESTORATION && !dirty.value
}
</script>

<template>
  <form class="grid gap-3" novalidate data-testid="settlement-form" @submit="submit">
    <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border p-3 text-sm">
      <span class="text-muted-foreground">{{ t('moves.settlement.deposit') }}</span>
      <span class="font-semibold tabular-nums" data-testid="settlement-deposit">
        {{ show(settlement.deposit.amount) }}
      </span>
    </div>
    <Alert v-if="settlement.ownerHeld" data-testid="settlement-owner-held">
      <Info />
      <AlertDescription>{{ t('moves.settlement.ownerHeld') }}</AlertDescription>
    </Alert>

    <template v-if="locked">
      <ul v-if="settlement.lines.length" class="divide-y rounded-xl border text-sm">
        <li
          v-for="(entry, index) in settlement.lines"
          :key="entry.id || index"
          class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 px-3 py-2"
          data-testid="settlement-row"
        >
          <span class="grid min-w-0 flex-1 basis-40 wrap-anywhere">
            <span class="font-medium">{{ entry.label || '—' }}</span>
            <span class="text-xs text-muted-foreground">{{ sectionLabel(entry.section) }}</span>
          </span>
          <Badge v-if="entry.workOrderId" variant="tag-success">
            {{ t('moves.settlement.repairCreated') }}
          </Badge>
          <span class="font-medium whitespace-nowrap tabular-nums">
            {{ formatMoney({ amount: entry.amount, currency: entry.currency }, locale) }}
          </span>
        </li>
      </ul>
      <p v-else class="text-sm text-muted-foreground">{{ t('moves.settlement.noLines') }}</p>
    </template>

    <template v-else>
      <div
        v-for="(field, index) in fields"
        :key="field.key"
        class="grid grid-cols-[minmax(0,1fr)_auto] items-start gap-2 rounded-xl border p-3 sm:grid-cols-[11rem_minmax(0,1fr)_9rem_auto]"
        data-testid="settlement-row"
      >
        <FormField v-slot="{ value, handleChange }" :name="`lines[${index}].section`">
          <FormItem>
            <FormControl>
              <NativeSelect
                class="w-full"
                :model-value="value"
                :aria-label="t('moves.settlement.sectionOf', { row: rowName(index) })"
                data-testid="settlement-line-section"
                @update:model-value="handleChange"
              >
                <NativeSelectOption
                  v-for="section in sections(value)"
                  :key="section"
                  :value="section"
                >
                  {{ sectionLabel(section) }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          class="sm:col-start-4 sm:row-start-1"
          :aria-label="t('moves.settlement.remove', { row: rowName(index) })"
          :disabled="busy"
          data-testid="settlement-remove"
          @click="remove(index)"
        >
          <Trash2 aria-hidden="true" />
        </Button>
        <FormField v-slot="{ componentField }" :name="`lines[${index}].label`">
          <FormItem class="col-span-2 sm:col-span-1">
            <FormControl>
              <Input
                v-bind="componentField"
                autocomplete="off"
                :placeholder="t('moves.settlement.label')"
                :aria-label="t('moves.settlement.labelOf', { row: rowName(index) })"
                data-testid="settlement-line-label"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" :name="`lines[${index}].amount`">
          <FormItem class="col-span-2 sm:col-span-1">
            <InputGroup>
              <FormControl>
                <InputGroupInput
                  v-bind="componentField"
                  inputmode="decimal"
                  autocomplete="off"
                  class="text-right"
                  :aria-label="
                    t('moves.settlement.amountOf', {
                      row: rowName(index),
                      currency: currencySymbol(rowCurrency(index), locale),
                    })
                  "
                  data-testid="settlement-line-amount"
                />
              </FormControl>
              <InputGroupAddon align="inline-end">
                <InputGroupText><CurrencyText :currency="rowCurrency(index)" /></InputGroupText>
              </InputGroupAddon>
            </InputGroup>
            <FormMessage />
          </FormItem>
        </FormField>
        <div v-if="line(index)?.workOrderId || canRepair(index)" class="col-span-full">
          <Badge v-if="line(index)?.workOrderId" variant="tag-success">
            {{ t('moves.settlement.repairCreated') }}
          </Badge>
          <Button
            v-else
            type="button"
            variant="outline"
            size="sm"
            shape="pill"
            :disabled="busy"
            data-testid="settlement-repair"
            @click="run({ kind: 'repair', lineId: line(index)!.id })"
          >
            <Wrench aria-hidden="true" />{{ t('moves.settlement.createRepair') }}
          </Button>
        </div>
      </div>
      <p v-if="!fields.length" class="text-sm text-muted-foreground">
        {{ t('moves.settlement.noLines') }}
      </p>

      <div class="flex flex-wrap items-center gap-2">
        <Button
          type="button"
          variant="outline"
          size="sm"
          shape="pill"
          :disabled="busy"
          data-testid="settlement-add"
          @click="push(newLine())"
        >
          <Plus aria-hidden="true" />{{ t('moves.settlement.addLine') }}
        </Button>
        <NativeSelect
          v-if="schedule.data.value?.length"
          size="sm"
          :model-value="picked"
          :disabled="busy"
          :aria-label="t('moves.settlement.addStandard')"
          data-testid="settlement-standard"
          @update:model-value="addStandard"
        >
          <NativeSelectOption value="">{{ t('moves.settlement.addStandard') }}</NativeSelectOption>
          <NativeSelectOption
            v-for="charge in schedule.data.value"
            :key="charge.code"
            :value="charge.code"
          >
            {{ charge.label }} ·
            {{ formatMoney({ amount: charge.amount, currency: charge.currency }, locale) }}
          </NativeSelectOption>
        </NativeSelect>
        <p v-if="schedule.isError.value" class="text-xs text-muted-foreground" role="status">
          {{ t('moves.settlement.noSchedule') }}
        </p>
      </div>
    </template>

    <dl class="grid gap-1 rounded-xl border p-3 text-sm" data-testid="settlement-totals">
      <div class="flex justify-between gap-3">
        <dt class="text-muted-foreground">{{ t('moves.settlement.resources') }}</dt>
        <dd class="tabular-nums">{{ show(sum?.resources) }}</dd>
      </div>
      <div class="flex justify-between gap-3">
        <dt class="text-muted-foreground">{{ t('moves.settlement.expenses') }}</dt>
        <dd class="tabular-nums">{{ show(sum?.expenses) }}</dd>
      </div>
      <div class="flex justify-between gap-3 border-t pt-1 font-semibold">
        <dt>
          {{ t('moves.settlement.balance') }}
          <span v-if="sum" class="font-normal text-muted-foreground">
            · {{ t(`moves.settlement.direction.${direction(sum.balance)}`) }}
          </span>
        </dt>
        <dd class="tabular-nums" :class="sum && sum.balance < 0 && 'text-destructive'">
          {{ show(sum?.balance) }}
        </dd>
      </div>
    </dl>

    <template v-if="!locked">
      <FormField v-slot="{ componentField }" name="refundDeadline">
        <FormItem>
          <FormLabel>{{ t('moves.settlement.refundDeadline') }}</FormLabel>
          <div class="flex items-center gap-2">
            <FormControl>
              <DatePicker
                v-bind="componentField"
                class="min-w-0 flex-1 shrink"
                data-testid="settlement-deadline"
              />
            </FormControl>
            <Button
              v-if="form.values.refundDeadline"
              type="button"
              variant="link"
              size="sm"
              @click="form.setFieldValue('refundDeadline', '')"
            >
              {{ t('moves.settlement.clearDate') }}
            </Button>
          </div>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="inspectionRef">
        <FormItem>
          <FormLabel>{{ t('moves.settlement.inspectionRef') }}</FormLabel>
          <FormControl>
            <Input v-bind="componentField" autocomplete="off" data-testid="settlement-ref" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="notes">
        <FormItem>
          <FormLabel>{{ t('moves.settlement.notes') }}</FormLabel>
          <FormControl>
            <Textarea v-bind="componentField" data-testid="settlement-notes" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </template>
    <dl
      v-else-if="settlement.refundDeadline || settlement.inspectionRef || settlement.notes"
      class="grid gap-2 rounded-xl border p-3 text-sm"
    >
      <div v-if="settlement.refundDeadline">
        <dt class="text-xs text-muted-foreground">{{ t('moves.settlement.refundDeadline') }}</dt>
        <dd>{{ formatDate(settlement.refundDeadline, locale) }}</dd>
      </div>
      <div v-if="settlement.inspectionRef">
        <dt class="text-xs text-muted-foreground">{{ t('moves.settlement.inspectionRef') }}</dt>
        <dd class="wrap-anywhere">{{ settlement.inspectionRef }}</dd>
      </div>
      <div v-if="settlement.notes">
        <dt class="text-xs text-muted-foreground">{{ t('moves.settlement.notes') }}</dt>
        <dd class="whitespace-pre-line wrap-anywhere">{{ settlement.notes }}</dd>
      </div>
    </dl>

    <Alert v-if="failure" variant="destructive" role="alert" data-testid="settlement-error">
      <CircleAlert />
      <AlertDescription>{{ t(failure) }}</AlertDescription>
    </Alert>

    <div class="flex flex-wrap items-center gap-2">
      <template v-if="!locked">
        <Button
          type="submit"
          shape="pill"
          size="sm"
          :disabled="busy || (settlement.persisted && !dirty)"
          data-testid="settlement-save"
        >
          <LoaderCircle
            v-if="step.isPending.value && step.variables.value?.kind === 'save'"
            class="animate-spin"
            aria-hidden="true"
          />
          {{ t('moves.settlement.save') }}
        </Button>
        <Button
          type="button"
          variant="outline"
          shape="pill"
          size="sm"
          :disabled="busy || dirty || !settlement.persisted"
          data-testid="settlement-finalize"
          @click="confirming = true"
        >
          {{ t('moves.settlement.finalize') }}
        </Button>
      </template>
      <Button
        type="button"
        variant="outline"
        shape="pill"
        size="sm"
        :disabled="busy || dirty || !settlement.persisted"
        data-testid="settlement-statement"
        @click="download"
      >
        <LoaderCircle v-if="statement.isPending.value" class="animate-spin" aria-hidden="true" />
        <FileDown v-else aria-hidden="true" />
        {{ t('moves.settlement.statement') }}
      </Button>
    </div>
    <p v-if="!locked && (dirty || !settlement.persisted)" class="text-xs text-muted-foreground">
      {{ t('moves.settlement.saveFirst') }}
    </p>
    <p class="text-xs text-muted-foreground">{{ t('moves.settlement.note') }}</p>
  </form>

  <ConfirmActionDialog
    :open="confirming"
    :title="t('moves.settlement.finalize')"
    :description="
      t(`moves.settlement.${settlement.ownerHeld ? 'finalizeOwnerHeld' : 'finalizeConfirm'}`)
    "
    :confirm-label="t('moves.settlement.finalize')"
    :pending="step.isPending.value"
    @confirm="run({ kind: 'finalize' })"
    @cancel="confirming = false"
  />
</template>
