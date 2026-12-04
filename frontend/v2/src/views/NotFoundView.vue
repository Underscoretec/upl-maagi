<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'

const { t } = useI18n()
</script>

<template>
  <section class="flex flex-1 flex-col items-center justify-center gap-4 p-6 text-center">
    <p class="text-5xl font-semibold text-muted-foreground">404</p>
    <h1 class="text-xl font-semibold">{{ t('common.notFound.title') }}</h1>
    <p class="max-w-sm text-sm text-muted-foreground">{{ t('common.notFound.description') }}</p>
    <Button as-child variant="outline">
      <!-- Named route: the current :locale param is reused automatically. -->
      <RouterLink :to="{ name: 'home' }">{{ t('common.notFound.backHome') }}</RouterLink>
    </Button>
  </section>
</template>
