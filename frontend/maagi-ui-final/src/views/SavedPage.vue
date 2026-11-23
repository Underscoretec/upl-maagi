<script setup lang="ts">
import { useTranslation } from 'i18next-vue'
import PageTitle from '@/components/ui/PageTitle.vue'

const { t } = useTranslation()
</script>

<template>
  <div class="">
    <PageTitle
      :title="t('features.navigation.savedProperties')"
      size="lg"
    />
    <div class="bg-white rounded-lg shadow p-6">
      <p class="text-zinc-600">{{ $t('common.comingSoonMessage') }}</p>
    </div>
  </div>
</template>

<style scoped></style>
