<script setup lang="ts">
import { useTranslation } from 'i18next-vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import Icon from '@/components/ui/Icon.vue'

const { t } = useTranslation()
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="t('admin.security.navLabel', 'Security')"
      :description="t('admin.security.subtitle', 'Platform security settings, sessions, and policies.')"
      :breadcrumbs="[{ label: t('admin.security.navLabel', 'Security') }]"
    />

    <div
      class="bg-white dark:bg-card border border-zinc-100 dark:border-slate-700 rounded-xl shadow-sm overflow-hidden flex flex-col items-center justify-center min-h-[320px] text-center px-6 py-12"
    >
      <div class="w-14 h-14 rounded-full bg-zinc-100 dark:bg-slate-800 flex items-center justify-center mb-4">
        <Icon icon="mdi:shield-check" class="w-7 h-7 text-zinc-400 dark:text-slate-500" />
      </div>
      <h3 class="text-lg font-semibold text-foreground mb-1">{{ t('admin.security.comingSoon', 'Security settings coming soon') }}</h3>
      <p class="text-sm text-muted-foreground max-w-md">
        {{ t('admin.security.comingSoonDescription', 'When backend support is available, this page will let you manage platform-wide security policies, session rules, and compliance settings.') }}
      </p>
    </div>
  </div>
</template>
