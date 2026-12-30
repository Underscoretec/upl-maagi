<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import ToolbarButton from '@/components/ToolbarButton.vue'
import { formatNumber } from '@/lib/format'
import { REQUEST_TABS, type RequestCounts, type RequestTabId } from '../requests/types'

/** "All - 2", "Submitted - 1"…: one press shows those rows. */
defineProps<{ counts?: RequestCounts; active?: RequestTabId }>()
const emit = defineEmits<{ show: [tab: RequestTabId] }>()

const { t, locale } = useI18n()
</script>

<template>
  <div class="flex flex-wrap gap-2" role="group" :aria-label="t('maintenance.requests.tabs.label')">
    <ToolbarButton
      v-for="tab in REQUEST_TABS"
      :key="tab.id"
      :variant="active === tab.id ? 'default' : 'outline'"
      :aria-pressed="active === tab.id"
      :data-testid="`request-tab-${tab.id}`"
      @click="emit('show', tab.id)"
    >
      {{ t(`maintenance.requests.tabs.${tab.id}`) }}
      <template v-if="counts">- {{ formatNumber(counts[tab.id], locale) }}</template>
    </ToolbarButton>
  </div>
</template>
