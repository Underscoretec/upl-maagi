<script setup lang="ts">
import PageTitle from '@/components/ui/PageTitle.vue'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import { ClipboardList } from 'lucide-vue-next'
import { useTranslation } from 'i18next-vue'
const { t } = useTranslation()
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <Breadcrumb :items="[{ label: 'Audit trail', to: { name: 'audit-trail' } }]" />
    <div class="mt-2 mb-6">
      <PageTitle
        :title="$t('pages.auditTrail.title')"
        :subtitle="$t('pages.auditTrail.subtitle')"
      />
    </div>

    <div
      class="bg-white dark:bg-card border border-zinc-100 dark:border-slate-700 rounded-xl shadow-sm overflow-hidden flex flex-col items-center justify-center min-h-[320px] text-center px-6 py-12"
    >
      <div class="w-14 h-14 rounded-full bg-zinc-100 dark:bg-slate-800 flex items-center justify-center mb-4">
        <ClipboardList class="w-7 h-7 text-zinc-400 dark:text-slate-500" />
      </div>
      <h3 class="text-lg font-semibold text-foreground mb-1">{{ t('pages.auditTrail.comingSoonTitle', 'Audit log coming soon') }}</h3>
      <p class="text-sm text-muted-foreground max-w-md">
        {{ t('pages.auditTrail.comingSoonBody', 'When backend support is available, this page will show login events and key actions for compliance and support.') }}
      </p>
    </div>
  </div>
</template>
