<template>
  <div class="text-sm text-[#475569]">
    <template v-if="hasValue">
      <span class="font-mono block leading-tight">{{ formatted.date }}</span>
      <span v-if="!dateOnly && formatted.time" class="text-xs text-[#94A3B8] font-mono block leading-tight">{{ formatted.time }}</span>
    </template>
    <span v-else class="font-mono text-[#94A3B8]">—</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { formatDateTime } from '@/utils/formatDateTime'

const props = withDefaults(
  defineProps<{
    /** ISO 8601 date-time string (e.g. 2026-01-30T17:10:21.264675Z) */
    value?: string | null
    /** When true, only the date is shown (no time line, e.g. for lease start/end dates). */
    dateOnly?: boolean
  }>(),
  { dateOnly: false }
)

const hasValue = computed(() => props.value != null && String(props.value).trim() !== '')
const formatted = computed(() => formatDateTime(props.value))
</script>
