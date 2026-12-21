<script setup lang="ts">
import { Lock } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'

/**
 * A titled card of the owner details page. `sensitive` adds the lock tag the
 * design puts on cards that show identity or bank data; the `actions` slot sits
 * on the right of the title.
 */
defineProps<{ title: string; description?: string; sensitive?: boolean }>()

const { t } = useI18n()
</script>

<template>
  <section class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10">
    <header class="flex flex-wrap items-start justify-between gap-2">
      <div class="grid gap-0.5">
        <h3 class="text-sm font-medium">{{ title }}</h3>
        <p v-if="description" class="text-xs text-muted-foreground">{{ description }}</p>
      </div>
      <div class="flex items-center gap-2">
        <slot name="actions" />
        <Badge v-if="sensitive" variant="warning">
          <Lock aria-hidden="true" />
          {{ t('owners.detail.sensitive') }}
        </Badge>
      </div>
    </header>
    <slot />
  </section>
</template>
