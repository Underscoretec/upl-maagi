<script setup lang="ts">
import { computed } from 'vue'
import { useMutation, useQuery } from '@tanstack/vue-query'
import { CircleAlert, FileDown, LoaderCircle } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useAuthStore } from '@/features/auth/store'
import { downloadBlob } from '@/lib/download'
import { comparisonErrorKey, comparisonPdf, conditionKeys, getMoveInReport } from '../condition'
import type { ConditionReport, InspectionTemplate } from '../types'

/** A move-out's saved ratings beside the lease's move-in ones, and the PDF. */
const props = defineProps<{
  leaseId: string
  template: InspectionTemplate
  exit?: ConditionReport
}>()

const { t, te } = useI18n()
const auth = useAuthStore()

const moveIn = useQuery({
  queryKey: conditionKeys.moveIn(props.leaseId),
  queryFn: ({ signal }) => getMoveInReport(props.leaseId, signal),
})

function words(group: 'areas' | 'items' | 'conditions', key: string, label = '') {
  return te(`moves.condition.${group}.${key}`) ? t(`moves.condition.${group}.${key}`) : label || key
}
const rows = computed(() => {
  const at = (report: ConditionReport | null | undefined, area: string, item: string) =>
    report?.items.find((row) => row.area === area && row.item === item)?.condition ?? ''
  return props.template.rooms.flatMap((room) =>
    room.items.flatMap((item) => {
      const entry = at(moveIn.data.value, room.key, item.key)
      const exit = at(props.exit, room.key, item.key)
      if (!entry && !exit) return []
      return [
        {
          id: `${room.key}.${item.key}`,
          name: `${words('areas', room.key, room.label)} · ${words('items', item.key, item.label)}`,
          entry: entry ? words('conditions', entry) : '—',
          exit: exit ? words('conditions', exit) : '—',
          changed: !!entry && !!exit && entry !== exit,
        },
      ]
    }),
  )
})

const pdf = useMutation({
  mutationFn: () => comparisonPdf(props.leaseId, t('moves.condition.document.title')),
  onSuccess: (blob) => downloadBlob(blob, 'condition-report.pdf'),
})
</script>

<template>
  <section class="grid gap-3" data-testid="condition-comparison">
    <h3 class="text-sm font-semibold">{{ t('moves.condition.comparison') }}</h3>
    <Skeleton v-if="moveIn.isPending.value" class="h-16" />
    <p
      v-else-if="moveIn.isError.value"
      class="flex flex-wrap items-center gap-2 text-sm text-destructive"
      role="status"
    >
      {{ t('moves.condition.comparisonFailed') }}
      <Button variant="outline" size="sm" @click="moveIn.refetch()">{{ t('common.retry') }}</Button>
    </p>
    <p v-else-if="!moveIn.data.value" class="text-sm text-muted-foreground">
      {{ t('moves.condition.noMoveIn') }}
    </p>
    <p v-else-if="!rows.length" class="text-sm text-muted-foreground">
      {{ t('moves.condition.nothingToCompare') }}
    </p>
    <div v-else class="overflow-hidden rounded-xl border">
      <Table class="text-table! table-fixed">
        <TableHeader class="bg-muted/50">
          <TableRow class="hover:bg-transparent">
            <TableHead class="pl-3">{{ t('moves.condition.item') }}</TableHead>
            <TableHead class="w-24">{{ t('moves.condition.kinds.entry') }}</TableHead>
            <TableHead class="w-32">{{ t('moves.condition.kinds.exit') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="row in rows"
            :key="row.id"
            :class="row.changed && 'bg-destructive/5'"
            data-testid="comparison-row"
          >
            <TableCell class="pl-3 whitespace-normal wrap-anywhere">{{ row.name }}</TableCell>
            <TableCell class="whitespace-normal">{{ row.entry }}</TableCell>
            <TableCell class="whitespace-normal">
              {{ row.exit }}
              <Badge v-if="row.changed" variant="tag-danger">{{
                t('moves.condition.changed')
              }}</Badge>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <template v-if="auth.can('move:manage')">
      <Button
        variant="outline"
        shape="pill"
        size="sm"
        class="justify-self-start"
        :disabled="pdf.isPending.value"
        data-testid="condition-pdf"
        @click="pdf.mutate()"
      >
        <LoaderCircle v-if="pdf.isPending.value" class="animate-spin" aria-hidden="true" />
        <FileDown v-else aria-hidden="true" />
        {{ t(`moves.condition.document.${pdf.isPending.value ? 'preparing' : 'generate'}`) }}
      </Button>
      <Alert
        v-if="pdf.error.value"
        variant="destructive"
        role="alert"
        data-testid="condition-pdf-error"
      >
        <CircleAlert />
        <AlertDescription>{{ t(comparisonErrorKey(pdf.error.value)) }}</AlertDescription>
      </Alert>
    </template>
  </section>
</template>
