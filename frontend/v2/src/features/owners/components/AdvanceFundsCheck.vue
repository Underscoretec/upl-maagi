<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { formatMoney } from '@/lib/format'
import type { AdvanceFundsCheck } from '../types'

/** How a requested amount splits between the owner's reserve and an advance. Nothing before an amount is typed. */
const props = defineProps<{
  checking: boolean
  result: AdvanceFundsCheck | null
  errorKey: string | null
}>()
const emit = defineEmits<{ retry: [] }>()

const { t, locale } = useI18n()

const money = (m: { amount: number; currency: string }) =>
  formatMoney({ amount: m.amount, currency: m.currency }, locale.value)
const covered = computed(() => !!props.result && props.result.to_advance.amount <= 0)
</script>

<template>
  <div v-if="checking || result || errorKey" aria-live="polite" data-testid="owner-advance-check">
    <div
      v-if="checking"
      class="grid gap-2 rounded-lg border p-3"
      data-testid="owner-advance-checking"
    >
      <span class="sr-only">{{ t('owners.advances.form.checking') }}</span>
      <Skeleton v-for="n in 3" :key="n" class="h-5" />
    </div>
    <Alert v-else-if="errorKey" variant="destructive" data-testid="owner-advance-check-error">
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button type="button" variant="outline" size="sm" @click="emit('retry')">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>
    <template v-else-if="result">
      <dl class="divide-y rounded-lg border px-3 text-sm">
        <div class="flex items-center justify-between gap-3 py-2.5">
          <dt class="text-muted-foreground">{{ t('owners.advances.form.reserve') }}</dt>
          <dd class="tabular-nums" data-testid="owner-advance-reserve">
            {{ money(result.reserve) }}
          </dd>
        </div>
        <div class="flex items-center justify-between gap-3 py-2.5">
          <dt class="text-muted-foreground">{{ t('owners.advances.form.fromReserve') }}</dt>
          <dd class="tabular-nums">{{ money(result.from_reserve) }}</dd>
        </div>
        <div class="flex items-center justify-between gap-3 py-2.5">
          <dt class="font-medium">{{ t('owners.advances.form.toAdvance') }}</dt>
          <dd class="text-base font-semibold tabular-nums" data-testid="owner-advance-to-advance">
            {{ money(result.to_advance) }}
          </dd>
        </div>
      </dl>
      <p v-if="covered" class="mt-2 text-sm text-success" data-testid="owner-advance-not-needed">
        {{ t('owners.advances.form.noAdvance') }}
      </p>
      <p v-else-if="result.from_reserve.amount > 0" class="mt-2 text-sm text-muted-foreground">
        {{ t('owners.advances.form.partial') }}
      </p>
    </template>
  </div>
</template>
