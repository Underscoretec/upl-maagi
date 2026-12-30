<script setup lang="ts">
import { Ellipsis } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { ApiOwner } from '../types'

/**
 * A row's other actions (maagi-ui's row menu): the owner's properties and
 * statements, and activate or deactivate (owners:approve).
 */
defineProps<{ owner: ApiOwner; name: string; canChangeStatus: boolean }>()
const emit = defineEmits<{ status: [status: 'active' | 'inactive'] }>()
const { t } = useI18n()
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <Button
        type="button"
        variant="outline"
        size="icon-sm"
        :aria-label="t('owners.table.more', { name })"
        data-testid="owner-row-menu"
      >
        <Ellipsis />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="min-w-48">
      <DropdownMenuItem as-child>
        <RouterLink
          :to="{ name: 'agency.owners.detail', params: { id: owner.id }, query: { tab: 'properties' } }"
          data-testid="owner-row-properties"
        >
          {{ t('owners.rowMenu.properties') }}
        </RouterLink>
      </DropdownMenuItem>
      <DropdownMenuItem as-child>
        <RouterLink
          :to="{ name: 'agency.owners.detail', params: { id: owner.id }, query: { tab: 'statements' } }"
          data-testid="owner-row-statements"
        >
          {{ t('owners.rowMenu.statements') }}
        </RouterLink>
      </DropdownMenuItem>
      <template v-if="canChangeStatus">
        <DropdownMenuSeparator />
        <DropdownMenuItem
          v-if="owner.status === 'inactive'"
          data-testid="owner-row-activate"
          @select="emit('status', 'active')"
        >
          {{ t('owners.bulk.activate') }}
        </DropdownMenuItem>
        <DropdownMenuItem
          v-else
          variant="destructive"
          data-testid="owner-row-deactivate"
          @select="emit('status', 'inactive')"
        >
          {{ t('owners.bulk.deactivate') }}
        </DropdownMenuItem>
      </template>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
