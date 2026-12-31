<script setup lang="ts">
import { useId } from 'vue'
import { ArrowRight } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import type { RouteLocationRaw } from 'vue-router'

import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useCanOpen } from '../composables/useCanOpen'

/** The surface every dashboard block shares: title, "View details" and its loading state. */
defineProps<{ title: string; to?: RouteLocationRaw; loading?: boolean }>()

const { t } = useI18n()
const canOpen = useCanOpen()
const titleId = useId()
</script>

<template>
  <Card class="min-w-0 gap-0 py-0" role="region" :aria-labelledby="titleId">
    <header class="flex flex-wrap items-center justify-between gap-x-2 gap-y-1 px-4 pt-4">
      <h2 :id="titleId" class="text-base font-semibold">{{ title }}</h2>
      <slot name="action">
        <Button v-if="to && canOpen(to)" variant="link" size="sm" class="h-auto p-0" as-child>
          <RouterLink :to="to" :aria-label="t('dashboard.viewDetailsOf', { name: title })">
            {{ t('dashboard.viewDetails') }}<ArrowRight aria-hidden="true" />
          </RouterLink>
        </Button>
      </slot>
    </header>
    <div v-if="loading" class="grid gap-2 p-4" role="status" aria-busy="true">
      <Skeleton class="h-8 w-full" />
      <Skeleton class="h-8 w-full" />
      <Skeleton class="h-8 w-2/3" />
    </div>
    <div v-else class="p-4">
      <slot />
    </div>
  </Card>
</template>
