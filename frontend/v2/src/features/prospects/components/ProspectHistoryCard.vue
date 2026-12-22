<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { formatDateTime } from '@/lib/format'
import { prospectEnumLabel, writtenReason } from '../display'
import type { ApiProspect } from '../types'

/** The prospect's stages so far, newest first, with the reason when one was given. */
const props = defineProps<{ prospect: ApiProspect }>()

const { t, te, locale } = useI18n()

const entries = computed(() =>
  [...(props.prospect.status_history ?? [])]
    .sort((a, b) => b.transition_at.localeCompare(a.transition_at))
    .map((entry, index) => ({
      key: `${entry.transition_at}-${index}`,
      status: prospectEnumLabel(t, te, 'statuses', entry.to_status),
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
      <ol v-if="entries.length > 0" class="grid gap-4">
        <li
          v-for="(entry, index) in entries"
          :key="entry.key"
          class="relative grid gap-0.5 pl-5 text-sm"
          data-testid="prospect-history-entry"
        >
          <span
            class="absolute top-1.5 left-0 size-2 rounded-full"
            :class="index === 0 ? 'bg-primary' : 'bg-muted-foreground/40'"
            aria-hidden="true"
          />
          <span class="font-medium">{{ entry.status }}</span>
          <span class="text-xs text-muted-foreground tabular-nums">{{ entry.at }}</span>
          <span v-if="entry.reason" class="whitespace-pre-line text-muted-foreground">{{
            entry.reason
          }}</span>
        </li>
      </ol>
      <p v-else class="text-sm text-muted-foreground">{{ t('prospects.detail.noHistory') }}</p>
    </CardContent>
  </Card>
</template>
