<script setup lang="ts">
import { Construction } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'

// Every menu page that is not built yet: its title (from the route) and a note.
const { t } = useI18n()
const route = useRoute()
</script>

<template>
  <div class="grid gap-6 py-2">
    <h1 class="text-2xl font-semibold tracking-tight">
      {{ route.meta.titleKey ? t(route.meta.titleKey) : '' }}
    </h1>
    <div
      class="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-16 text-center"
      data-testid="coming-soon"
    >
      <span class="flex size-12 items-center justify-center rounded-full bg-muted">
        <Construction class="size-6 text-muted-foreground" />
      </span>
      <p class="font-medium">{{ t('agency.comingSoon.title') }}</p>
      <p class="max-w-sm text-sm text-muted-foreground">{{ t('agency.comingSoon.description') }}</p>
    </div>
  </div>
</template>
