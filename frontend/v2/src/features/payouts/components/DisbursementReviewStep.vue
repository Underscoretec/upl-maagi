<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Textarea } from '@/components/ui/textarea'
import { formatMoney } from '@/lib/format'
import { numberTail } from '../display'
import type { ApprovedBill, DisbursementMethod, PayeeType, PaymentDestination } from '../types'

/**
 * Step 3, review: what will be paid, to whom, from where, what happens next
 * (draft, signature, sent, paid) and a note.
 */
const props = defineProps<{
  payeeType: PayeeType
  payeeName: string
  currency: string
  /** Minor units. */
  amount: number
  /** The agency advance in it (minor units), 0 when none. */
  advance: number
  bills: ApprovedBill[]
  destination: PaymentDestination | null
  method: DisbursementMethod
}>()

const { t, locale } = useI18n()
const money = (amount: number) => formatMoney({ amount, currency: props.currency }, locale.value)

const rows = computed(() => {
  const list: { id: string; label: string; value: string }[] = [
    { id: 'payTo', label: t('payouts.new.review.payTo'), value: props.payeeName },
    {
      id: 'for',
      label: t('payouts.new.review.for'),
      value:
        props.payeeType === 'vendor'
          ? t('payouts.new.review.bills', { count: props.bills.length }, props.bills.length)
          : t(`payouts.new.review.purpose.${props.payeeType}`),
    },
    {
      id: 'into',
      label: t('payouts.new.review.into'),
      value: props.destination
        ? [props.destination.label, numberTail(props.destination)].filter(Boolean).join(' · ')
        : t('payouts.new.review.byHand', { method: t(`payouts.methods.${props.method}`) }),
    },
    {
      id: 'chargedTo',
      label: t('payouts.new.review.chargedTo'),
      value: t(`payouts.new.review.source.${props.payeeType}`),
    },
  ]
  if (props.advance > 0)
    list.push({
      id: 'advance',
      label: t('payouts.new.review.advance'),
      value: money(props.advance),
    })
  return list
})

// A disbursement's life: a draft, signed, sent (deposited), paid (confirmed).
const STAGES = ['draft', 'pending_signature', 'deposited', 'confirmed'] as const
</script>

<template>
  <div class="grid gap-5" data-testid="disbursement-review-step">
    <dl class="divide-y overflow-hidden rounded-xl border" data-testid="disbursement-review">
      <div
        v-for="row in rows"
        :key="row.id"
        class="flex items-baseline justify-between gap-4 px-4 py-2.5 text-sm"
      >
        <dt class="text-muted-foreground">{{ row.label }}</dt>
        <dd class="text-right" :data-testid="`review-${row.id}`">{{ row.value }}</dd>
      </div>
      <div class="flex items-baseline justify-between gap-4 px-4 py-3">
        <dt class="text-sm text-muted-foreground">{{ t('payouts.new.review.amount') }}</dt>
        <dd class="text-xl font-semibold tabular-nums text-success" data-testid="review-amount">
          {{ money(amount) }}
        </dd>
      </div>
    </dl>

    <section class="grid gap-3" :aria-label="t('payouts.new.review.nextTitle')">
      <p class="text-sm font-medium">{{ t('payouts.new.review.nextTitle') }}</p>
      <ol class="flex items-center gap-2 text-xs" data-testid="disbursement-next-steps">
        <template v-for="(stage, index) in STAGES" :key="stage">
          <li
            class="flex items-center gap-1.5"
            :class="index === 0 ? 'font-medium text-primary' : 'text-muted-foreground'"
            :aria-current="index === 0 ? 'step' : undefined"
          >
            <span
              class="flex size-5 items-center justify-center rounded-full border text-[10px] tabular-nums"
              :class="
                index === 0 ? 'border-primary bg-primary text-primary-foreground' : 'bg-background'
              "
              aria-hidden="true"
              >{{ index + 1 }}</span
            >
            {{ t(`payouts.disbursementStatus.${stage}`) }}
          </li>
          <li v-if="index < STAGES.length - 1" class="h-px flex-1 bg-border" aria-hidden="true" />
        </template>
      </ol>
      <p class="text-xs text-muted-foreground">
        {{ t(advance > 0 ? 'payouts.new.review.nextAdvance' : 'payouts.new.review.next') }}
      </p>
    </section>

    <!-- "Other" gave its reason on step 2: it is the note. -->
    <FormField v-if="payeeType !== 'other'" v-slot="{ componentField }" name="notes">
      <FormItem>
        <FormLabel>{{ t('payouts.new.notes') }}</FormLabel>
        <FormControl>
          <Textarea
            rows="3"
            maxlength="500"
            :placeholder="t('payouts.new.notesPlaceholder')"
            data-testid="disbursement-notes"
            v-bind="componentField"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
  </div>
</template>
