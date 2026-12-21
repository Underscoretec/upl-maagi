<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft, FileText } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate, formatMoney } from '@/lib/format'
import { useOwnerDetail, useOwnerStatements } from '../composables/useOwnerDetails'
import { statementStatusVariant } from '../display'
import type { OwnerStatement } from '../types'

/**
 * The owner's statements (`owners/:id/statements`), opened from "View
 * statements" on the details page. Read-only for now: the PDF download is not
 * built (how the file is returned is still to be confirmed with the backend).
 */
const props = defineProps<{ id: string }>()

const { t, te, locale } = useI18n()

const { displayName } = useOwnerDetail(() => props.id)
const { list, setPage, listErrorKey } = useOwnerStatements(() => props.id)

const name = computed(() => displayName.value || t('owners.statements.unknownOwner'))
const rows = computed(() => list.data.value?.items ?? [])

const statusLabel = (status: string) =>
  te(`owners.statements.status.${status}`) ? t(`owners.statements.status.${status}`) : status

function period(s: OwnerStatement) {
  const start = s.period_start ? formatDate(s.period_start, locale.value) : ''
  const end = s.period_end ? formatDate(s.period_end, locale.value) : ''
  if (!start && !end) return t('owners.statements.noPeriod')
  return t('owners.statements.period', { start: start || '…', end: end || '…' })
}
const amount = (s: OwnerStatement) =>
  formatMoney({ amount: s.amount_due, currency: s.currency }, locale.value)
</script>

<template>
  <div
    class="mx-auto grid w-full min-w-0 max-w-screen-2xl grid-cols-1 gap-4 py-2"
    data-testid="owner-statements-page"
  >
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.owners.detail', params: { id } }"
        ><ArrowLeft />{{ t('owners.statements.back') }}</RouterLink
      >
    </Button>

    <header class="grid gap-0.5">
      <h1 class="text-lg font-medium">{{ t('owners.statements.title') }}</h1>
      <p class="text-sm wrap-break-word text-muted-foreground">
        {{ t('owners.statements.subtitle', { name }) }}
      </p>
    </header>

    <div v-if="list.isPending.value" class="grid gap-2" data-testid="owner-statements-loading">
      <Skeleton v-for="n in 4" :key="n" class="h-16 rounded-xl" />
    </div>

    <Alert
      v-else-if="listErrorKey"
      variant="destructive"
      role="alert"
      data-testid="owner-statements-error"
    >
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(listErrorKey) }}</span>
        <Button variant="outline" size="sm" @click="list.refetch()">
          {{ t('owners.statements.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <p
      v-else-if="rows.length === 0"
      class="rounded-xl border p-6 text-center text-sm text-muted-foreground"
      data-testid="owner-statements-empty"
    >
      {{ t('owners.statements.empty') }}
    </p>

    <template v-else>
      <ul class="grid gap-2">
        <li
          v-for="statement in rows"
          :key="statement.id"
          class="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-xl border bg-background p-3 text-sm dark:bg-input/10"
          data-testid="owner-statement-row"
        >
          <span
            class="grid size-10 shrink-0 place-items-center rounded-lg border text-muted-foreground"
            aria-hidden="true"
          >
            <FileText class="size-5" />
          </span>
          <div class="grid min-w-0 flex-1 basis-40 gap-0.5">
            <span class="font-medium wrap-break-word">{{ statement.statement_number }}</span>
            <span class="text-xs text-muted-foreground">{{ period(statement) }}</span>
          </div>
          <Badge :variant="statementStatusVariant(statement.status)">
            {{ statusLabel(statement.status) }}
          </Badge>
          <span class="min-w-24 text-right font-medium tabular-nums max-sm:ml-auto">
            {{ amount(statement) }}
          </span>
        </li>
      </ul>
      <ListPagination
        v-if="list.data.value"
        :page="list.data.value.page"
        :page-size="list.data.value.pageSize"
        :total="list.data.value.total"
        :total-pages="list.data.value.totalPages"
        @update:page="setPage"
      />
    </template>
  </div>
</template>
