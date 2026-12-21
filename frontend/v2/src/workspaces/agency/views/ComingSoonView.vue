<script setup lang="ts">
import { Construction } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'

// Every menu page that is not built yet: its title (from the route) and a note.
const { t } = useI18n()
const route = useRoute()
</script>

<template>
  <div class="grid gap-6 py-2">
    <h1 class="text-2xl font-semibold tracking-tight">
      {{ route.meta.titleKey ? t(route.meta.titleKey) : '' }}
    </h1>
    <Empty data-testid="coming-soon" class="border py-16">
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <Construction class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{ t('agency.comingSoon.title') }}</EmptyTitle>
        <EmptyDescription>{{ t('agency.comingSoon.description') }}</EmptyDescription>
      </EmptyHeader>
    </Empty>
  </div>
</template>
