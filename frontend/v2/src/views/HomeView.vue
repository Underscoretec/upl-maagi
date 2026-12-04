<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'

const { t } = useI18n()
</script>

<template>
  <section
    class="mx-auto flex max-w-2xl flex-1 flex-col items-center justify-center gap-6 px-4 py-16 text-center"
  >
    <h1 class="text-4xl font-semibold tracking-tight sm:text-5xl">{{ t('home.title') }}</h1>
    <p class="text-lg text-muted-foreground">{{ t('home.description') }}</p>
    <p class="text-sm text-muted-foreground">{{ t('home.body') }}</p>
    <Button as-child size="lg">
      <RouterLink :to="{ name: 'login' }">{{ t('home.getStarted') }}</RouterLink>
    </Button>
  </section>
</template>
