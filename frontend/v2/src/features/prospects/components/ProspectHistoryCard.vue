<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { formatDateTime } from '@/lib/format'
import { prospectEnumLabel, prospectStatusTone, writtenReason } from '../display'
import type { ApiProspect } from '../types'

/**
 * The prospect's stages so far, newest first, on a timeline with each stage's
 * colour (as the old app), and the reason when one was given.
 */
const props = defineProps<{ prospect: ApiProspect }>()

const { t, te, locale } = useI18n()

const entries = computed(() =>
  [...(props.prospect.status_history ?? [])]
    .sort((a, b) => b.transition_at.localeCompare(a.transition_at))
    .map((entry, index) => ({
      key: `${entry.transition_at}-${index}`,
      status: prospectEnumLabel(t, te, 'statuses', entry.to_status),
      dot: prospectStatusTone(entry.to_status).dot,
      at: formatDateTime(entry.transition_at, locale.value),
      reason: writtenReason(entry.reason),
    })),
)
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="prospect-history">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('prospects.detail.sections.history') }}</h2>
      </CardTitle>
    </CardHeader>
    <CardContent class="px-4 sm:px-6">
      <ol v-if="entries.length > 0" class="grid">
        <li
          v-for="(entry, index) in entries"
          :key="entry.key"
          class="flex gap-3 text-sm"
          data-testid="prospect-history-entry"
        >
          <div class="flex flex-col items-center" aria-hidden="true">
            <span
              class="mt-1 size-3 shrink-0 rounded-full"
              :class="entry.dot"
              data-testid="prospect-history-dot"
            />
            <span v-if="index < entries.length - 1" class="mt-1 min-h-6 w-px flex-1 bg-border" />
          </div>
          <div class="grid min-w-0 gap-0.5 pb-4">
            <span class="font-medium">{{ entry.status }}</span>
            <span class="text-xs text-muted-foreground tabular-nums">{{ entry.at }}</span>
            <span
              v-if="entry.reason"
              class="text-xs whitespace-pre-line text-muted-foreground italic"
              >{{ entry.reason }}</span
            >
          </div>
        </li>
      </ol>
      <p v-else class="text-sm text-muted-foreground">{{ t('prospects.detail.noHistory') }}</p>
    </CardContent>
  </Card>
</template>
