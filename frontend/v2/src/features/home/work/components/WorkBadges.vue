<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { GROUP_BADGE, groupOf, PRIORITY_BADGE } from '../display'

const props = defineProps<{ workType?: string; priority?: string }>()

const { t, te } = useI18n()

const group = computed(() => (props.workType ? groupOf(props.workType) : undefined))
const priorityKey = computed(() => `myWork.priorities.${props.priority}`)
</script>

<template>
  <Badge v-if="group" :variant="GROUP_BADGE[group]">{{ t(`myWork.groups.${group}`) }}</Badge>
  <Badge v-if="priority !== undefined" :variant="PRIORITY_BADGE[priority] ?? 'muted'">
    {{ te(priorityKey) ? t(priorityKey) : t('myWork.noValue') }}
  </Badge>
</template>
