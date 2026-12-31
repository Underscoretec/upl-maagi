<script setup lang="ts">
import { computed } from 'vue'
import { ArrowRight, Banknote, Building2, FileText, Handshake, UserPlus, Wrench } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { useCanOpen } from '../composables/useCanOpen'
import DashboardCard from './DashboardCard.vue'

const { t } = useI18n()
const canOpen = useCanOpen()

const ACTIONS = [
  { id: 'addProperty', icon: Building2, to: { name: 'agency.properties.new' } },
  { id: 'addOwner', icon: UserPlus, to: { name: 'agency.owners.new' } },
  { id: 'newLease', icon: FileText, to: { name: 'agency.leases.new' } },
  { id: 'recordPayment', icon: Banknote, to: { name: 'agency.ledger' } },
  { id: 'newEngagement', icon: Handshake, to: { name: 'agency.engagements.new' } },
  { id: 'createWorkOrder', icon: Wrench, to: { name: 'agency.maintenanceRequests.new' } },
]

const actions = computed(() => ACTIONS.filter((action) => canOpen(action.to)))
</script>

<template>
  <DashboardCard
    v-if="actions.length"
    :title="t('dashboard.actions.title')"
    data-testid="quick-actions"
  >
    <ul class="grid gap-2">
      <li v-for="action in actions" :key="action.id">
        <Button
          variant="outline"
          class="h-auto min-h-11 w-full justify-start gap-3 px-2 py-1.5 whitespace-normal"
          as-child
        >
          <RouterLink :to="action.to" :data-testid="`action-${action.id}`">
            <span
              class="flex size-7 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary"
              aria-hidden="true"
            >
              <component :is="action.icon" class="size-4" />
            </span>
            <span class="min-w-0 flex-1 text-left break-words">
              {{ t(`dashboard.actions.${action.id}`) }}
            </span>
            <ArrowRight class="text-muted-foreground" aria-hidden="true" />
          </RouterLink>
        </Button>
      </li>
    </ul>
  </DashboardCard>
</template>
