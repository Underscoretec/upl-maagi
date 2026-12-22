<script setup lang="ts">
import { X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ToolbarButton from '@/components/ToolbarButton.vue'

/**
 * "Clear filters" at the end of a list's filter row. The parent shows it only while a
 * filter applies and clears them all on click (search included; the sort is not a filter).
 */
const { t } = useI18n()
</script>

<template>
  <ToolbarButton variant="ghost" class="text-muted-foreground hover:text-foreground">
    <X aria-hidden="true" />
    {{ t('common.filter.clearAll') }}
  </ToolbarButton>
</template>
