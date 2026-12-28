<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import { Skeleton } from '@/components/ui/skeleton'
import { formatMoney } from '@/lib/format'
import { firstInvoiceLineLabel, leaseEnumLabel } from '../../display'
import type { ApiFirstInvoicePreview } from '../../types'

/**
 * The first payment the renter will be asked for, as the agency's rules
 * compose it for what the form holds now (GET /settings/config/first-invoice),
 * and the billing rhythm the lease will follow. The server computes it: the
 * page never adds anything up itself.
 */
const props = defineProps<{
  preview: ApiFirstInvoicePreview | undefined
  /** No valid rent yet: there is nothing to compose. */
  waitingForRent: boolean
  loading: boolean
  error: boolean
  updating: boolean
  /** Chosen on the form: shown instead of the agency's. */
  frequency?: string
  dueDay?: number
}>()
const emit = defineEmits<{ retry: [] }>()

const { t, te, locale } = useI18n()
const money = (amount: number) =>
  formatMoney({ amount, currency: props.preview?.currency ?? '' }, locale.value)

/** A profile rule's value by name (the resolved agency settings). */
const rule = (name: string) => props.preview?.profile_rules?.find((r) => r.name === name)?.value
const frequency = computed(() => {
  const value = props.frequency || rule('frequency')
  return typeof value === 'string' ? leaseEnumLabel(t, te, 'frequencies', value) : null
})
const dueDay = computed(() => {
  const value = Number(props.dueDay || rule('due_day'))
  return Number.isInteger(value) && value > 0 ? value : null
})
const lines = computed(() => (props.waitingForRent ? [] : (props.preview?.lines ?? [])))
</script>

<template>
  <Card class="gap-4 py-4 sm:py-6 lg:sticky lg:top-4" data-testid="lease-form-preview">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle
        ><h2 class="text-base font-medium">{{ t('leases.form.preview.title') }}</h2></CardTitle
      >
      <CardDescription>{{ t('leases.form.preview.description') }}</CardDescription>
    </CardHeader>
    <CardContent class="grid gap-4 px-4 sm:px-6" :aria-busy="updating">
      <dl
        v-if="frequency || dueDay"
        class="grid grid-cols-2 gap-3 text-sm"
        data-testid="lease-form-cadence"
      >
        <div v-if="frequency" class="grid content-start gap-0.5">
          <dt class="text-xs text-muted-foreground">{{ t('leases.form.preview.frequency') }}</dt>
          <dd>{{ frequency }}</dd>
        </div>
        <div v-if="dueDay" class="grid content-start gap-0.5">
          <dt class="text-xs text-muted-foreground">{{ t('leases.form.preview.dueDay') }}</dt>
          <dd>{{ t('leases.detail.rent.dayOfMonth', { day: dueDay }) }}</dd>
        </div>
      </dl>
      <Separator v-if="frequency || dueDay" />

      <Alert v-if="error" variant="destructive" role="alert" data-testid="lease-form-preview-error">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('leases.form.preview.error') }}
          <Button type="button" variant="outline" size="sm" @click="emit('retry')">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>

      <p
        v-else-if="waitingForRent"
        class="text-sm text-muted-foreground"
        data-testid="lease-form-preview-waiting"
      >
        {{ t('leases.form.preview.enterRent') }}
      </p>

      <div v-else-if="loading" class="grid gap-2">
        <Skeleton v-for="n in 4" :key="n" class="h-5" />
      </div>

      <template v-else-if="preview">
        <ul
          class="grid gap-2 text-sm transition-opacity"
          :class="updating && 'opacity-60'"
          data-testid="lease-form-preview-lines"
        >
          <li
            v-for="(line, index) in lines"
            :key="`${line.code}-${index}`"
            class="flex items-start justify-between gap-3"
            data-testid="lease-form-preview-line"
          >
            <span class="min-w-0">
              {{ firstInvoiceLineLabel(t, locale, line) }}
              <span v-if="line.quantity > 1" class="block text-xs text-muted-foreground">
                {{
                  t('leases.form.preview.quantity', {
                    n: line.quantity,
                    price: money(line.unit_price_minor),
                  })
                }}
              </span>
            </span>
            <span class="shrink-0 tabular-nums" :class="line.total_minor < 0 && 'text-success'">
              {{ money(line.total_minor) }}
            </span>
          </li>
        </ul>
        <Separator />
        <div class="flex items-baseline justify-between gap-3">
          <span class="text-sm font-medium">{{ t('leases.form.preview.total') }}</span>
          <span class="text-lg font-semibold tabular-nums" data-testid="lease-form-preview-total">
            {{ money(preview.total_minor) }}
          </span>
        </div>
      </template>
    </CardContent>
  </Card>
</template>
