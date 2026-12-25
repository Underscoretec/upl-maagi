<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import type { ScheduleAction } from '../api'
import type { ApiSchedule } from '../types'

/** "Are you sure?" before deleting or running now. */
const props = defineProps<{
  request: { action: ScheduleAction; targets: ApiSchedule[] } | null
  pending: boolean
}>()
const emit = defineEmits<{ confirm: []; cancel: [] }>()

const { t } = useI18n()
const action = computed(() => (props.request?.action === 'run' ? 'run' : 'delete'))
const count = computed(() => props.request?.targets.length ?? 0)
const names = computed(() => props.request?.targets.map((s) => s.name).join(', ') ?? '')
</script>

<template>
  <ConfirmActionDialog
    :open="!!request"
    :title="t(`schedules.confirm.${action}.title`, count)"
    :description="t(`schedules.confirm.${action}.description`, { names })"
    :confirm-label="t(`schedules.confirm.${action}.confirm`)"
    :destructive="action === 'delete'"
    :pending="pending"
    @confirm="emit('confirm')"
    @cancel="emit('cancel')"
  />
</template>
