<script setup lang="ts">
import { computed } from 'vue'
import { TriangleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { formatDate } from '@/lib/format'
import { dueOf } from '../display'

const props = defineProps<{ due?: string | null }>()

const { t, locale } = useI18n()
const due = computed(() => dueOf(props.due))
</script>

<template>
  <span v-if="!due" class="text-muted-foreground">—</span>
  <span
    v-else
    class="inline-flex items-center gap-1 whitespace-nowrap tabular-nums"
    :class="due.overdue ? 'font-medium text-destructive' : 'text-muted-foreground'"
  >
    <TriangleAlert v-if="due.overdue" class="size-3.5 shrink-0" aria-hidden="true" />
    {{ due.today ? t('myWork.today') : formatDate(due.day, locale) }}
    <span v-if="due.overdue" class="sr-only">{{ t('myWork.overdue') }}</span>
  </span>
</template>
