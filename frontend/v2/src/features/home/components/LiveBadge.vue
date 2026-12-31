<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'

/** Shown while a Home page is connected to an event stream. */
const { t } = useI18n()
</script>

<template>
  <Badge variant="success" data-testid="live-badge">
    <span class="size-1.5 rounded-full bg-success motion-safe:animate-pulse" aria-hidden="true" />
    {{ t('dashboard.live') }}
  </Badge>
</template>
