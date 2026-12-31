<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import type { WorkAction, WorkRow } from '../rows'
import WorkBadges from './WorkBadges.vue'
import WorkDue from './WorkDue.vue'
import WorkRowActions from './WorkRowActions.vue'

/** The queue: a table where there is room, cards on a narrow screen. */
defineProps<{ rows: WorkRow[]; canWrite: boolean; busy: ReadonlySet<string> }>()
const emit = defineEmits<{ action: [action: WorkAction, row: WorkRow] }>()

const { t } = useI18n()
const COLUMNS = ['task', 'type', 'unit', 'priority', 'due'] as const
</script>

<template>
  <div class="@container">
    <Table class="hidden @2xl:table">
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead
            v-for="column in COLUMNS"
            :key="column"
            class="text-muted-foreground first:pl-4"
            :class="column === 'unit' && 'hidden @4xl:table-cell'"
          >
            {{ t(`myWork.columns.${column}`) }}
          </TableHead>
          <TableHead class="pr-4 text-right">
            <span class="sr-only">{{ t('myWork.columns.actions') }}</span>
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="row in rows" :key="row.item.id" data-testid="work-row">
          <TableCell class="max-w-72 pl-4 whitespace-normal">
            <div class="min-w-40 wrap-anywhere">
              <RouterLink
                v-if="row.link"
                :to="row.link"
                class="rounded-sm font-medium hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
                >{{ row.title }}</RouterLink
              >
              <p v-else class="font-medium">{{ row.title }}</p>
              <p v-if="row.item.subtitle" class="text-xs text-muted-foreground">
                {{ row.item.subtitle }}
              </p>
              <!-- Under the title while the table has no room for its own column. -->
              <p v-if="row.item.unit_label" class="text-xs text-muted-foreground @4xl:hidden">
                {{ t('myWork.unit', { n: row.item.unit_label }) }}
              </p>
            </div>
          </TableCell>
          <TableCell><WorkBadges :work-type="row.item.work_type" /></TableCell>
          <TableCell class="hidden text-muted-foreground @4xl:table-cell">
            {{ row.item.unit_label ? t('myWork.unit', { n: row.item.unit_label }) : '—' }}
          </TableCell>
          <TableCell><WorkBadges :priority="row.item.priority" /></TableCell>
          <TableCell><WorkDue :due="row.item.due_at" /></TableCell>
          <TableCell class="pr-4 text-right">
            <WorkRowActions
              :row="row"
              :can-write="canWrite"
              :busy="busy.has(row.item.id)"
              @action="emit('action', $event, row)"
            />
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>

    <ul class="divide-y @2xl:hidden">
      <li v-for="row in rows" :key="row.item.id" class="grid gap-2 p-4" data-testid="work-card">
        <!-- A wide action ("Open request") moves under the title rather than squeezing it. -->
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0 flex-1 basis-48">
            <p class="font-medium wrap-anywhere">{{ row.title }}</p>
            <p v-if="row.item.subtitle" class="text-xs wrap-anywhere text-muted-foreground">
              {{ row.item.subtitle }}
            </p>
          </div>
          <WorkRowActions
            :row="row"
            :can-write="canWrite"
            :busy="busy.has(row.item.id)"
            @action="emit('action', $event, row)"
          />
        </div>
        <div class="flex flex-wrap items-center gap-2 text-xs">
          <WorkBadges :work-type="row.item.work_type" :priority="row.item.priority" />
          <span v-if="row.item.unit_label" class="text-muted-foreground">
            {{ t('myWork.unit', { n: row.item.unit_label }) }}
          </span>
          <WorkDue v-if="row.item.due_at" :due="row.item.due_at" />
        </div>
      </li>
    </ul>
  </div>
</template>
