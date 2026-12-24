<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Info, LoaderCircle, Search, UserRound } from '@lucide/vue'
import { useMutation, useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyMedia } from '@/components/ui/empty'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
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
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { isApiError } from '@/lib/api'
import { listOwners } from '@/features/owners/api'
import { ownerDisplayName } from '@/features/owners/display'
import { formatDate, formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { decideStatementLine, payoutErrorKey } from '../api'
import { sortOutSchema, toDecideReviewPayload, type SortOutValues } from '../schemas'
import {
  REVIEW_CATEGORIES,
  REVIEW_OUTCOMES,
  REVIEW_PAYOUT_METHODS,
  reviewIsCost,
  reviewNeedsOwner,
  type ApiException,
} from '../types'

/**
 * Sort out an imported statement line (old app: SortOutLineDialog): which
 * owner it belongs to and what it was. Its money left the trust account when
 * it was imported; this records it as an owner or agency expense, an advance
 * or a payout to the owner, dated as the line. A line settled before go-live
 * or imported twice records nothing. The decision is final. Mounted only
 * while open, so each opening starts from the line.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  item: ApiException
  /** The line's owner, as the queue names them ('' when it has none). */
  ownerName: string
}>()
const emit = defineEmits<{ done: [outcome: SortOutValues['outcome']] }>()

const { t, te, locale } = useI18n()

const suggested = (REVIEW_CATEGORIES as readonly string[]).includes(props.item.category ?? '')
  ? (props.item.category as SortOutValues['category'])
  : 'other'

const { handleSubmit, submitCount, values, setFieldValue } = useForm({
  validationSchema: toTypedSchema(sortOutSchema),
  // Fields hidden by the outcome keep their value: the payload drops what the outcome does not use.
  keepValuesOnUnmount: true,
  initialValues: {
    outcome: 'owner_cost',
    owner_id: props.item.payee_id || '',
    category: suggested,
    method: 'mobile_money',
    note: '',
  },
})
const validateLive = computed(() => submitCount.value > 0)
const needsOwner = computed(() => reviewNeedsOwner(values.outcome ?? ''))
const isCost = computed(() => reviewIsCost(values.outcome ?? ''))

/* ---------------- the owner ---------------- */

const search = ref('')
const debounced = refDebounced(search, 300)
const owners = useQuery({
  queryKey: computed(() => ['payouts', 'sort-out-owners', debounced.value.trim()] as const),
  queryFn: ({ signal }) =>
    listOwners({ page: 1, search: debounced.value.trim() || undefined }, signal),
  enabled: needsOwner,
})
/** The line's own owner stays offered even when a search no longer lists them. */
const ownerOptions = computed(() => {
  const found = (owners.data.value?.items ?? []).map((o) => ({
    id: o.id,
    name: ownerDisplayName(o),
    code: o.owner_code ?? '',
  }))
  const line = props.item.payee_id
  if (line && !found.some((o) => o.id === line)) {
    found.unshift({
      id: line,
      name: props.ownerName || t('payouts.approvals.sortOut.lineOwner'),
      code: '',
    })
  }
  return found
})

/* ---------------- sending ---------------- */

const error = ref<string | null>(null)
function errorKey(e: unknown) {
  if (isApiError(e) && e.code && te(`payouts.approvals.sortOut.errors.${e.code}`))
    return `payouts.approvals.sortOut.errors.${e.code}`
  return payoutErrorKey(e, te)
}
const mutation = useMutation({
  mutationFn: (v: SortOutValues) =>
    decideStatementLine(props.item.entity_id, toDecideReviewPayload(v)),
  onSuccess: (_data, v) => {
    emit('done', v.outcome)
    open.value = false
  },
  onError: (e) => {
    error.value = errorKey(e)
  },
})
const onOpenChange = (value: boolean) => {
  if (!mutation.isPending.value) open.value = value
}
const onSubmit = handleSubmit((v) => {
  error.value = null
  if (!mutation.isPending.value) mutation.mutate(v)
})

const amount = computed(() =>
  formatMoney({ amount: props.item.amount, currency: props.item.currency }, locale.value),
)
const reason = computed(() =>
  te(`payouts.approvals.reason.${props.item.detail}`)
    ? t(`payouts.approvals.reason.${props.item.detail}`)
    : t('payouts.approvals.reason.other'),
)
</script>

<template>
  <Sheet :open="open" @update:open="onOpenChange">
    <SheetContent class="w-full gap-0 data-[side=right]:sm:max-w-2xl" data-testid="sort-out-sheet">
      <SheetHeader class="border-b px-6 py-5">
        <SheetTitle>{{ t('payouts.approvals.sortOut.title') }}</SheetTitle>
        <SheetDescription>{{ t('payouts.approvals.sortOut.description') }}</SheetDescription>
      </SheetHeader>

      <form
        id="sort-out-form"
        class="grid min-h-0 flex-1 auto-rows-max content-start gap-5 overflow-y-auto px-6 py-5"
        novalidate
        data-testid="sort-out-form"
        @submit="onSubmit"
      >
        <!-- The line as it was imported. -->
        <div
          class="grid gap-1 rounded-lg border bg-muted/40 p-4 text-sm"
          data-testid="sort-out-line"
        >
          <p class="font-medium">{{ item.description || '—' }}</p>
          <p class="text-muted-foreground tabular-nums">
            {{ amount }}
            <template v-if="item.since"> · {{ formatDate(item.since, locale) }}</template>
            <template v-if="item.reference"> · {{ item.reference }}</template>
          </p>
          <p class="text-warning" data-testid="sort-out-reason">{{ reason }}</p>
        </div>

        <Alert v-if="error" variant="destructive" role="alert" data-testid="sort-out-error">
          <CircleAlert />
          <AlertDescription>{{ t(error) }}</AlertDescription>
        </Alert>

        <FormField v-slot="{ componentField }" name="outcome">
          <FormItem>
            <FormLabel>{{ t('payouts.approvals.sortOut.question') }}</FormLabel>
            <FormControl>
              <RadioGroup v-bind="componentField" class="gap-0 overflow-hidden rounded-lg border">
                <Label
                  v-for="o in REVIEW_OUTCOMES"
                  :key="o"
                  class="flex cursor-pointer items-start gap-3 border-b px-3 py-2.5 font-normal last:border-b-0 hover:bg-muted/50 has-data-checked:bg-primary/5"
                >
                  <RadioGroupItem
                    :value="o"
                    class="mt-0.5"
                    :data-testid="`sort-out-outcome-${o}`"
                  />
                  <span class="grid gap-0.5">
                    <span class="text-sm font-medium">{{
                      t(`payouts.approvals.sortOut.outcome.${o}`)
                    }}</span>
                    <span class="text-xs text-muted-foreground">{{
                      t(`payouts.approvals.sortOut.outcomeHint.${o}`)
                    }}</span>
                  </span>
                </Label>
              </RadioGroup>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-if="needsOwner"
          v-slot="{ componentField }"
          name="owner_id"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <Label for="sort-out-owner-search">
              {{ t('payouts.approvals.sortOut.owner') }}<span class="text-destructive">*</span>
            </Label>
            <InputGroup>
              <InputGroupAddon><Search aria-hidden="true" /></InputGroupAddon>
              <InputGroupInput
                id="sort-out-owner-search"
                v-model="search"
                type="search"
                autocomplete="off"
                :placeholder="t('payouts.approvals.sortOut.ownerSearch')"
                data-testid="sort-out-owner-search"
              />
            </InputGroup>
            <FormLabel class="sr-only">{{ t('payouts.approvals.sortOut.ownerList') }}</FormLabel>
            <Alert v-if="owners.isError.value" variant="destructive" role="alert">
              <CircleAlert />
              <AlertDescription>{{ t('payouts.approvals.sortOut.ownersFailed') }}</AlertDescription>
            </Alert>
            <div
              v-else-if="owners.isPending.value && ownerOptions.length === 0"
              class="grid gap-2 rounded-lg border p-2"
            >
              <Skeleton v-for="n in 3" :key="n" class="h-10" />
            </div>
            <Empty v-else-if="ownerOptions.length === 0" class="rounded-lg border py-6">
              <EmptyMedia><UserRound class="size-5" aria-hidden="true" /></EmptyMedia>
              <EmptyDescription>{{ t('payouts.approvals.sortOut.noOwner') }}</EmptyDescription>
            </Empty>
            <FormControl v-else>
              <RadioGroup
                v-bind="componentField"
                class="max-h-60 gap-0 overflow-y-auto rounded-lg border"
                data-testid="sort-out-owner-list"
                @update:model-value="(id) => setFieldValue('owner_id', String(id))"
              >
                <Label
                  v-for="o in ownerOptions"
                  :key="o.id"
                  class="flex cursor-pointer items-center gap-3 border-b px-3 py-2.5 font-normal last:border-b-0 hover:bg-muted/50 has-data-checked:bg-primary/5"
                >
                  <RadioGroupItem :value="o.id" :data-testid="`sort-out-owner-${o.id}`" />
                  <span class="grid min-w-0 gap-0.5">
                    <span class="truncate text-sm font-medium">{{ o.name }}</span>
                    <span v-if="o.code" class="text-xs text-muted-foreground">{{ o.code }}</span>
                  </span>
                </Label>
              </RadioGroup>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-if="isCost" v-slot="{ componentField }" name="category">
          <FormItem>
            <FormLabel>{{ t('payouts.approvals.sortOut.category') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="sort-out-category">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="c in REVIEW_CATEGORIES" :key="c" :value="c">
                  {{ t(`owners.expenses.categories.${c}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-if="values.outcome === 'owner_payout'"
          v-slot="{ componentField }"
          name="method"
        >
          <FormItem>
            <FormLabel>{{ t('payouts.approvals.sortOut.method') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="sort-out-method">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="m in REVIEW_PAYOUT_METHODS" :key="m" :value="m">
                  {{ t(`payouts.methods.${m}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="note" :validate-on-model-update="validateLive">
          <FormItem>
            <FormLabel>{{ t('payouts.approvals.sortOut.note') }}</FormLabel>
            <FormControl>
              <Textarea
                rows="2"
                maxlength="1000"
                data-testid="sort-out-note"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <Alert class="border-info/30 bg-info/10 *:[svg]:text-info">
          <Info />
          <AlertDescription class="text-foreground">
            {{ t('payouts.approvals.sortOut.final') }}
          </AlertDescription>
        </Alert>
      </form>

      <SheetFooter class="mt-0 flex-row justify-end border-t px-6 py-4">
        <Button
          variant="outline"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          @click="open = false"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="sort-out-form"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          data-testid="sort-out-submit"
        >
          <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
          {{ t('payouts.approvals.sortOut.submit') }}
        </Button>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>
