<template>
  <div class="p-6 max-w-5xl mx-auto" data-testid="customizations-view">
    <!-- Page Header -->
    <div class="mb-8">
      <div class="flex items-center gap-3 mb-2">
        <h1 class="text-2xl font-bold text-gray-900">
          {{ t('customizations.title') }}
        </h1>
        <span
          class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-amber-100 text-amber-800 border border-amber-200"
        >
          {{ t('customizations.previewBadge') }}
        </span>
      </div>
      <p class="text-sm text-gray-500 max-w-3xl">{{ t('customizations.subtitle') }}</p>
      <router-link
        :to="{ name: 'settings-accounting' }"
        class="inline-block mt-3 text-sm text-primary-600 hover:text-primary-800"
        data-testid="link-to-classic"
      >
        {{ t('customizations.compareLink') }}
      </router-link>
    </div>

    <!-- 6 Logical Groups -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      <component
        v-for="group in groups"
        :key="group.id"
        :is="group.to ? 'router-link' : 'div'"
        :to="group.to"
        :data-testid="`group-tile-${group.id}`"
        :class="[
          'group relative block rounded-lg border bg-white p-5 shadow-sm transition',
          group.to
            ? 'border-gray-200 hover:border-primary-400 hover:shadow-md cursor-pointer'
            : 'border-dashed border-gray-200 opacity-60 cursor-default',
        ]"
      >
        <div class="flex items-start justify-between">
          <div class="text-2xl leading-none">{{ group.emoji }}</div>
          <span
            v-if="!group.to"
            class="text-[10px] uppercase font-medium text-gray-400 px-1.5 py-0.5 border border-gray-300 rounded"
          >
            {{ t('customizations.groups.comingSoon') }}
          </span>
        </div>
        <h3 class="mt-3 font-medium text-gray-900">
          {{ t(`customizations.groups.${group.id}.title`) }}
        </h3>
        <p class="mt-1 text-sm text-gray-500">
          {{ t(`customizations.groups.${group.id}.description`) }}
        </p>
      </component>
    </div>

    <!-- Preview of the country-adaptive-forms substrate (Phase M1). -->
    <div class="mt-6 flex justify-end">
      <router-link
        :to="{ name: 'customizations-schemas' }"
        class="text-sm text-primary-600 hover:text-primary-800"
        data-testid="link-to-schemas"
      >
        🌍 {{ t('customizations.schemas.title') }} →
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

interface Group {
  id: 'financial' | 'legal' | 'operations' | 'identity' | 'branding' | 'approvals'
  emoji: string
  to: { name: string } | null
}

const groups = computed<Group[]>(() => [
  { id: 'financial', emoji: '💰', to: { name: 'customizations-financial' } },
  { id: 'legal', emoji: '⚖️', to: null },
  { id: 'operations', emoji: '⚙️', to: null },
  { id: 'identity', emoji: '👥', to: null },
  { id: 'branding', emoji: '🎨', to: null },
  { id: 'approvals', emoji: '✅', to: null },
])
</script>
