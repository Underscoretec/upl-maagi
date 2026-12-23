<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import type { BulkLeaseAction } from '../api'
import type { ApiLeaseListItem } from '../types'
import LeaseBulkDialog from './LeaseBulkDialog.vue'

/** What can be done with the selected leases: only what fits all of them. */
const props = defineProps<{ leases: ApiLeaseListItem[] }>()
const emit = defineEmits<{ clear: [] }>()

const { t } = useI18n()

const every = (...statuses: string[]) => props.leases.every((l) => statuses.includes(l.status))
const actions = computed<BulkLeaseAction['status'][]>(() => {
  if (every('active')) return ['terminated']
  if (every('pending')) return ['active', 'cancelled']
  if (every('draft', 'pending')) return ['cancelled']
  return []
})
const KEY = { active: 'activate', cancelled: 'cancel', terminated: 'terminate' } as const

/** What the dialog acts on, frozen when it opens: the list may reload under it. */
const running = shallowRef<{
  status: BulkLeaseAction['status']
  leases: ApiLeaseListItem[]
} | null>(null)
</script>

<template>
  <div
    class="mb-3 flex flex-wrap items-center gap-2 rounded-xl border bg-muted/50 px-4 py-2 text-sm"
    data-testid="lease-bulk-bar"
  >
    <span class="font-medium">{{ t('leases.bulk.selected', { n: leases.length }) }}</span>
    <span v-if="!actions.length" class="text-muted-foreground">{{ t('leases.bulk.mixed') }}</span>
    <Button
      v-for="status in actions"
      :key="status"
      size="sm"
      :variant="status === 'active' ? 'default' : 'destructive'"
      :data-testid="`lease-bulk-${KEY[status]}`"
      @click="running = { status, leases }"
    >
      {{ t(`leases.bulk.${KEY[status]}.button`) }}
    </Button>
    <Button variant="ghost" size="sm" class="ml-auto" @click="emit('clear')">
      {{ t('leases.bulk.clear') }}
    </Button>

    <LeaseBulkDialog
      v-if="running"
      :status="running.status"
      :leases="running.leases"
      @close="running = null"
      @done="emit('clear')"
    />
  </div>
</template>
