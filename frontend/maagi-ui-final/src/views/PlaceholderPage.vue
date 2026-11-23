<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'

const route = useRoute()
const { t } = useTranslation()
const title = computed(() => (route.meta.title as string) || t('pages.placeholder.defaultTitle', 'Page'))
const subtitle = computed(() => (route.meta.subtitle as string) || t('pages.placeholder.defaultSubtitle', 'This page is a placeholder. Content will be added when the feature is wired.'))
const breadcrumbLabel = computed(() => (route.meta.breadcrumb as string) || title.value)
</script>

<template>
  <div class="max-w-2xl">
    <Breadcrumb :items="[{ label: breadcrumbLabel }]" />
    <PageTitle :title="title" :subtitle="subtitle" />
    <p class="mt-4 text-zinc-500">{{ t('pages.placeholder.message', 'This feature is coming soon.') }}</p>
  </div>
</template>
