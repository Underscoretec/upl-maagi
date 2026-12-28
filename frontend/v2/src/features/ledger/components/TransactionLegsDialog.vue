<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatDateTime } from '@/lib/format'
import { ledgerErrorKey, ledgerKeys, listLegs } from '../api'
import { accountTypeLabel, entryTypeLabel, signedMoney } from '../display'

/** Every leg of one transaction, across the accounts it touched (old app: the legs modal). */
const transactionId = defineModel<string>('transactionId', { required: true })

const { t, te, locale } = useI18n()
const open = computed({
  get: () => !!transactionId.value,
  set: (value) => {
    if (!value) transactionId.value = ''
  },
})
const legs = useQuery({
  queryKey: computed(() => ledgerKeys.legs(transactionId.value)),
  queryFn: ({ signal }) => listLegs(transactionId.value, signal),
  enabled: computed(() => !!transactionId.value),
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-3xl" data-testid="ledger-legs-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('ledger.legs.title') }}</DialogTitle>
        <DialogDescription class="font-mono text-xs">{{ transactionId }}</DialogDescription>
      </DialogHeader>
      <div class="max-h-[60vh] overflow-auto">
        <div v-if="legs.isPending.value" class="grid gap-2">
          <Skeleton v-for="i in 3" :key="i" class="h-8" />
        </div>
        <Alert v-else-if="legs.isError.value" variant="destructive" data-testid="ledger-legs-error">
          <CircleAlert />
          <AlertDescription>
            {{ t(ledgerErrorKey(legs.error.value, te, 'ledger.legs.error')) }}
          </AlertDescription>
        </Alert>
        <p
          v-else-if="(legs.data.value ?? []).length === 0"
          class="py-6 text-center text-sm text-muted-foreground"
        >
          {{ t('ledger.legs.empty') }}
        </p>
        <Table v-else>
          <TableHeader>
            <TableRow>
              <TableHead>{{ t('ledger.legs.leg') }}</TableHead>
              <TableHead>{{ t('ledger.legs.account') }}</TableHead>
              <TableHead>{{ t('ledger.legs.type') }}</TableHead>
              <TableHead class="text-right">{{ t('ledger.legs.amount') }}</TableHead>
              <TableHead>{{ t('ledger.legs.description') }}</TableHead>
              <TableHead>{{ t('ledger.legs.date') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="(leg, index) in legs.data.value"
              :key="leg.id"
              :data-testid="`ledger-leg-${index}`"
            >
              <TableCell class="tabular-nums">{{ leg.leg_index ?? index + 1 }}</TableCell>
              <TableCell>
                <Badge variant="muted">{{ accountTypeLabel(t, te, leg.account_type) }}</Badge>
              </TableCell>
              <TableCell>{{ entryTypeLabel(t, te, leg.entry_type) }}</TableCell>
              <TableCell class="text-right tabular-nums">
                {{ signedMoney(leg.amount, locale) }}
              </TableCell>
              <TableCell class="max-w-64 truncate" :title="leg.description">
                {{ leg.description }}
              </TableCell>
              <TableCell class="whitespace-nowrap text-muted-foreground">
                {{ formatDateTime(leg.occurred_at, locale) }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
      <DialogFooter>
        <Button variant="outline" class="rounded-full" @click="open = false">
          {{ t('ledger.legs.close') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
