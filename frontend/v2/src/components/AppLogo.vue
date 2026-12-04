<script setup lang="ts">
import { Building } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<template>
  <RouterLink :to="{ name: 'home' }" class="flex items-center gap-2 font-semibold">
    <span
      class="flex size-8 items-center justify-center rounded-md bg-primary text-primary-foreground"
    >
      <Building class="size-4" />
    </span>
    {{ t('common.appName') }}
  </RouterLink>
</template>
