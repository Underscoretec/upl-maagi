<script setup lang="ts">
import { CircleAlert, Printer } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'
import { getRenterStatementPreview, renterKeys } from '../api'
import { isRetryable, renterErrorKey } from '../errors'
import { printHtml } from '../print'
import type { StatementFilters } from '../types'

/** The statement as the server lays it out; nothing is saved. Mounted only while open. */
const props = defineProps<{ id: string; filters: StatementFilters }>()
const emit = defineEmits<{ close: [] }>()

const { t, locale } = useI18n()
const preview = useQuery({
  queryKey: [...renterKeys.statement(props.id, props.filters, locale.value), 'preview'],
  queryFn: ({ signal }) => getRenterStatementPreview(props.id, props.filters, signal),
  staleTime: 0,
  gcTime: 0,
  retry: false,
})
</script>

<template>
  <Dialog :open="true" @update:open="emit('close')">
    <DialogContent class="sm:max-w-3xl" data-testid="statement-preview">
      <DialogHeader class="pr-8">
        <DialogTitle>{{ t('renters.statement.preview') }}</DialogTitle>
        <DialogDescription>{{ t('renters.statement.previewDescription') }}</DialogDescription>
      </DialogHeader>
      <div class="grid h-[65vh] place-items-center overflow-hidden rounded-lg border bg-white">
        <Spinner v-if="preview.isFetching.value" />
        <!-- sandbox="": no scripts, no access to this page. Never v-html. -->
        <iframe
          v-else-if="preview.data.value"
          :srcdoc="preview.data.value"
          sandbox=""
          :title="t('renters.statement.preview')"
          class="size-full"
        />
        <Alert v-else variant="destructive" role="alert" class="m-4 w-auto">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center gap-3">
            {{ t(renterErrorKey(preview.error.value)) }}
            <Button
              v-if="isRetryable(preview.error.value)"
              variant="outline"
              size="sm"
              @click="preview.refetch()"
            >
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>
      </div>
      <DialogFooter v-if="preview.data.value">
        <Button @click="printHtml(preview.data.value!)">
          <Printer aria-hidden="true" />{{ t('renters.statement.print') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
