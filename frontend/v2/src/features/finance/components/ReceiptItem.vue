<script setup lang="ts">
import { FileImage, FileText } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { formatFileSize } from '@/lib/format'

/** One receipt in a list: its icon, name and size, with its actions in the slot. */
defineProps<{ name: string; size?: number; type?: string }>()
const { locale } = useI18n()
</script>

<template>
  <li class="flex items-center gap-3 rounded-lg border p-2" data-testid="receipt-item">
    <span
      class="flex size-9 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground"
      aria-hidden="true"
    >
      <component :is="type?.startsWith('image/') ? FileImage : FileText" class="size-4" />
    </span>
    <span class="grid min-w-0 flex-1 gap-0.5">
      <span class="truncate text-table font-medium" :title="name">{{ name }}</span>
      <span v-if="size" class="text-xs text-muted-foreground">
        {{ formatFileSize(size, locale) }}
      </span>
    </span>
    <div class="flex shrink-0 gap-1">
      <slot />
    </div>
  </li>
</template>
