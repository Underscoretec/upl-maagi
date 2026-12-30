<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { formatDateTime } from '@/lib/format'
import type { RequestMessage } from '../requests/types'

/** The messages the server sent about the request, newest first, as it wrote them. */
defineProps<{ messages: RequestMessage[] }>()

const { t, locale } = useI18n()
</script>

<template>
  <section class="grid gap-3 rounded-xl border bg-card p-3" data-testid="request-messages">
    <h2 class="text-sm font-semibold">{{ t('maintenance.requests.detail.messages') }}</h2>
    <p v-if="!messages.length" class="text-table text-muted-foreground">
      {{ t('maintenance.requests.detail.noMessages') }}
    </p>
    <ol v-else class="grid divide-y">
      <li
        v-for="(item, index) in messages"
        :key="index"
        class="grid gap-1 py-2.5 text-table first:pt-0 last:pb-0"
      >
        <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
          <span class="flex flex-wrap items-center gap-2 font-medium wrap-anywhere">
            {{ item.subject }}
            <Badge v-if="item.internal" variant="muted">
              {{ t('maintenance.requests.detail.internal') }}
            </Badge>
          </span>
          <span class="text-xs text-muted-foreground">
            {{ formatDateTime(item.sentAt, locale) }}
          </span>
        </div>
        <p class="text-muted-foreground whitespace-pre-line wrap-anywhere">{{ item.message }}</p>
      </li>
    </ol>
  </section>
</template>
