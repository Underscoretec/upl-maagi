<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { useAuthStore } from '@/features/auth/store'

// Placeholder until the agency dashboard is designed.
const { t } = useI18n()
const auth = useAuthStore()
</script>

<template>
  <div class="grid gap-1 py-2">
    <p class="text-sm text-muted-foreground">{{ auth.user?.agencyName }}</p>
    <h1 class="text-2xl font-semibold tracking-tight" data-testid="workspace-welcome">
      {{ t('workspace.welcome', { name: auth.user?.fullName ?? '' }) }}
    </h1>
    <p class="text-sm text-muted-foreground">{{ t('agency.home.placeholder') }}</p>
  </div>
</template>
