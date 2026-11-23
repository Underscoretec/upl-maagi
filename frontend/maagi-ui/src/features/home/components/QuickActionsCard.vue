<!--
  QuickActionsCard — the shared "Quick actions" card used by both the Dashboard
  (Overview) and My Work. Raised, 3-D action buttons that deep-link into create
  flows. Extracted so both surfaces stay identical and translated from one place.
-->
<template>
  <section class="card flex flex-col" data-testid="quick-actions-card">
    <div class="px-5 border-b border-gray-200 flex items-center gap-2" :class="compact ? 'py-3' : 'py-4'">
      <BoltIcon class="h-5 w-5 text-primary-500" aria-hidden="true" />
      <h2 class="text-base font-semibold text-gray-900">{{ title || t('home.overview.quickActions.title') }}</h2>
    </div>
    <div class="flex-1 min-h-0 overflow-y-auto flex flex-col [justify-content:safe_center]" :class="compact ? 'p-2 gap-1.5' : 'p-3 gap-2.5'">
      <router-link
        v-for="action in actions"
        :key="action.id"
        :to="action.to"
        :data-testid="`quick-action-${action.id}`"
        :class="compact ? 'py-2' : 'py-2.5'"
        class="group flex items-center gap-3 rounded-xl border border-gray-200 bg-white px-3.5 shadow-sm hover:shadow-md hover:border-primary-300 hover:-translate-y-px transition-all"
      >
        <component :is="action.icon" class="h-4 w-4 text-primary-600 flex-shrink-0" aria-hidden="true" />
        <span class="flex-1 text-sm font-medium text-gray-700 group-hover:text-gray-900">{{ action.label }}</span>
        <ArrowRightIcon class="h-3.5 w-3.5 text-gray-300 group-hover:text-primary-400" aria-hidden="true" />
      </router-link>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { BoltIcon, ArrowRightIcon } from '@heroicons/vue/24/outline'

defineProps<{
  actions: Array<{ id: string; label: string; icon: Component; to: RouteLocationRaw }>
  title?: string
  /** Tighter spacing, for the Overview's right rail where height is fixed. */
  compact?: boolean
}>()

const { t } = useI18n()
</script>
