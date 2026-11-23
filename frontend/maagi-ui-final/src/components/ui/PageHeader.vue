<script setup lang="ts">
/**
 * PageHeader — unified page header with breadcrumb, title, description, and actions.
 *
 * Usage:
 *   <PageHeader
 *     :title="t('page.title')"
 *     :description="t('page.subtitle')"
 *     :breadcrumbs="[{ label: 'Home', path: '/' }, { label: 'Current' }]"
 *   >
 *     <template #actions>
 *       <button>Do something</button>
 *     </template>
 *   </PageHeader>
 */
import type { BreadcrumbItem } from '@/components/ui/Breadcrumb.vue'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'

export type { BreadcrumbItem }

interface Props {
  /** Page title — omit to show only breadcrumbs + actions (e.g. detail pages where entity name is already visible) */
  title?: string
  /** Optional subtitle / description */
  description?: string
  /** Item count shown after the title e.g. "(47)" */
  count?: number
  /** Breadcrumb trail — omit to hide breadcrumbs (e.g. on auth pages) */
  breadcrumbs?: BreadcrumbItem[]
}

defineProps<Props>()

defineSlots<{
  /** Right-aligned action buttons */
  actions?: () => any
  /** Extra content rendered below the header (e.g. tabs, filters) */
  below?: () => any
}>()
</script>

<template>
  <div class="space-y-1 mb-6">
    <!-- Breadcrumb -->
    <Breadcrumb v-if="breadcrumbs && breadcrumbs.length" :items="breadcrumbs" class="!mb-2" />

    <!-- Title row -->
    <div v-if="title || $slots.actions" class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-3">
      <div v-if="title" class="min-w-0 flex-1">
        <h1 class="text-2xl font-semibold tracking-tight text-zinc-900">
          {{ title }}
          <span v-if="count !== undefined" class="text-zinc-500 font-normal text-base sm:text-lg">
            ({{ count }})
          </span>
        </h1>
        <p v-if="description" class="text-xs sm:text-sm text-zinc-500 mt-1">
          {{ description }}
        </p>
      </div>
      <div v-else class="flex-1" />

      <div v-if="$slots.actions" class="flex shrink-0 flex-wrap items-center gap-2">
        <slot name="actions" />
      </div>
    </div>

    <!-- Optional below content (tabs, filters, etc.) -->
    <div v-if="$slots.below">
      <slot name="below" />
    </div>
  </div>
</template>
