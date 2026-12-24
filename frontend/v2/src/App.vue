<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import 'vue-sonner/style.css'

import RouteProgress from '@/components/RouteProgress.vue'
import { Toaster } from '@/components/ui/sonner'
import { useTheme } from '@/composables/useTheme'

const { t } = useI18n()
const { resolved } = useTheme()
</script>

<template>
  <RouteProgress />
  <RouterView />
  <Toaster
    :theme="resolved === 'dark' ? 'dark' : 'light'"
    position="top-right"
    close-button
    :container-aria-label="t('common.notifications.label')"
    :toast-options="{
      classes: { toast: 'rounded-2xl' },
      closeButtonAriaLabel: t('common.notifications.dismiss'),
    }"
  />
</template>
