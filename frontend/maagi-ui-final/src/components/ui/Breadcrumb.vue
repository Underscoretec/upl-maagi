<script setup lang="ts">
import { ChevronRight, Home } from 'lucide-vue-next'
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'

const { t } = useTranslation()
const router = useRouter()

export interface BreadcrumbItem {
  label: string
  path?: string
  /** Vue Router location; resolved to path when path is not set */
  to?: { name: string; params?: Record<string, string>; query?: Record<string, string | string[] | undefined> } | { path: string }
}

interface Props {
  items: BreadcrumbItem[]
}

const props = defineProps<Props>()

function itemPath(item: BreadcrumbItem, index: number): string | undefined {
  if (item.path) return item.path
  if (item.to) return router.resolve(item.to).path
  return undefined
}

const homeItem = computed(() => ({
  label: t('common.labels.home', 'Home'),
  path: '/',
}))
</script>

<template>
  <nav :aria-label="t('common.navigation.breadcrumb', 'Breadcrumb')" class="mb-6 min-w-0 overflow-x-auto">
    <ol class="flex items-center gap-1.5 text-sm whitespace-nowrap">
      <!-- Home Icon -->
      <li class="shrink-0">
        <a
          href="/"
          class="flex items-center text-zinc-500 hover:text-zinc-900 transition-colors"
        >
          <Home class="w-3.5 h-3.5 sm:w-4 sm:h-4" />
          <span class="sr-only">{{ t('common.labels.home', 'Home') }}</span>
        </a>
      </li>

      <li v-for="(item, index) in items" :key="index" class="flex items-center gap-1.5 min-w-0 shrink-0">
        <ChevronRight class="w-3.5 h-3.5 sm:w-4 sm:h-4 text-zinc-300 shrink-0" />
        <a
          v-if="itemPath(item, index) && index < items.length - 1"
          :href="itemPath(item, index)"
          class="text-zinc-500 hover:text-zinc-900 transition-colors truncate max-w-[120px] sm:max-w-none"
        >
          {{ item.label }}
        </a>
        <span v-else class="text-zinc-900 font-medium truncate max-w-[150px] sm:max-w-none">{{ item.label }}</span>
      </li>
    </ol>
  </nav>
</template>

<style scoped>
/* Breadcrumb styling */
</style>
