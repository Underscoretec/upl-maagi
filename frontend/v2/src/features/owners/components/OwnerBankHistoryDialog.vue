<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDateTime } from '@/lib/format'
import { BANK_HISTORY_ACTIONS, type BankAccountHistoryEntry } from '../types'

/**
 * Who created, changed, verified, viewed or removed an account, newest first
 * (GET /payment-destinations/{id}/history). Numbers arrive masked by the
 * server; everything is shown as text, never as HTML.
 */
const open = defineModel<boolean>('open', { required: true })
defineProps<{
  /** The account, as the card names it. */
  name: string
  entries: readonly BankAccountHistoryEntry[]
  loading: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ retry: [] }>()

const { t, te, locale } = useI18n()

const actionLabel = (action: string) =>
  (BANK_HISTORY_ACTIONS as readonly string[]).includes(action)
    ? t(`owners.bank.history.actions.${action}`)
    : action

const fieldLabel = (field: string) =>
  te(`owners.bank.history.fields.${field}`) ? t(`owners.bank.history.fields.${field}`) : field

/** A value as one short line of text. */
function show(value: unknown): string {
  if (value === null || value === undefined || value === '') return '—'
  if (typeof value === 'boolean')
    return value ? t('owners.bank.history.yes') : t('owners.bank.history.no')
  const text = typeof value === 'string' ? value : JSON.stringify(value)
  return text.length > 120 ? `${text.slice(0, 119)}…` : text
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-lg" data-testid="owner-bank-history-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('owners.bank.history.title') }}</DialogTitle>
        <DialogDescription>{{ t('owners.bank.history.description', { name }) }}</DialogDescription>
      </DialogHeader>

      <div v-if="loading" class="grid gap-2">
        <Skeleton class="h-12 rounded-md" />
        <Skeleton class="h-12 rounded-md" />
      </div>
      <Alert v-else-if="errorKey" variant="destructive" role="alert">
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          <span>{{ t(errorKey) }}</span>
          <Button variant="outline" size="sm" @click="emit('retry')">{{
            t('common.retry')
          }}</Button>
        </AlertDescription>
      </Alert>
      <p
        v-else-if="entries.length === 0"
        class="text-sm text-muted-foreground"
        data-testid="owner-bank-history-empty"
      >
        {{ t('owners.bank.history.empty') }}
      </p>
      <ol v-else class="grid max-h-[60vh] gap-3 overflow-y-auto pr-1">
        <li
          v-for="entry in entries"
          :key="entry.id"
          class="grid gap-1 border-l-2 pl-3 text-sm"
          data-testid="owner-bank-history-entry"
        >
          <p>
            <span class="font-medium">{{ actionLabel(entry.action) }}</span>
            <span class="text-muted-foreground">
              ·
              {{ entry.changed_by_name || t('owners.bank.history.someone') }}
              · {{ formatDateTime(entry.changed_at, locale) }}</span
            >
          </p>
          <ul
            v-if="entry.action !== 'removed' && Object.keys(entry.changes ?? {}).length > 0"
            class="grid gap-0.5 text-xs text-muted-foreground"
          >
            <li v-for="(change, field) in entry.changes" :key="field">
              {{ fieldLabel(String(field)) }}:
              <template v-if="entry.action === 'created'">{{ show(change?.to) }}</template>
              <template v-else>{{ show(change?.from) }} → {{ show(change?.to) }}</template>
            </li>
          </ul>
        </li>
      </ol>
    </DialogContent>
  </Dialog>
</template>
