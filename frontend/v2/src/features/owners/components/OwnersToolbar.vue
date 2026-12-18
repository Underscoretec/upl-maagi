<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronDown, Download, Plus } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import FilterPill from '@/components/FilterPill.vue'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuthStore } from '@/features/auth/store'
import { PLACEHOLDER_STAFF } from '../placeholders'
import { OWNER_STATUSES, type OwnerStatus } from '../types'

/** Filters on the left; bulk actions and "Add owner" on the right. */
const status = defineModel<OwnerStatus | null>('status', { default: null })

const { t } = useI18n()
const auth = useAuthStore()

const statusOptions = computed(() =>
  OWNER_STATUSES.map((value) => ({ value, label: t(`owners.statuses.${value}`) })),
)

// PLACEHOLDER: GET /owners cannot filter by contact person yet; choosing one changes nothing.
const contactPerson = ref<string | null>(null)
const contactOptions = PLACEHOLDER_STAFF.map((name) => ({ value: name, label: name }))
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <FilterPill
      :model-value="status"
      :label="t('owners.filters.status')"
      :options="statusOptions"
      data-testid="status-filter"
      @update:model-value="status = $event as OwnerStatus | null"
    />
    <FilterPill
      v-model="contactPerson"
      :label="t('owners.filters.contactPerson')"
      :options="contactOptions"
    />

    <div class="ml-auto flex flex-wrap items-center justify-end gap-2">
      <!-- PLACEHOLDER: bulk actions are not built yet. -->
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="outline" size="lg" class="rounded-full px-3">
            <Download />
            {{ t('owners.actions.bulk') }}
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="min-w-48">
          <DropdownMenuLabel class="text-xs font-normal text-muted-foreground">
            {{ t('common.comingSoon') }}
          </DropdownMenuLabel>
          <DropdownMenuItem disabled>{{ t('owners.actions.export') }}</DropdownMenuItem>
          <DropdownMenuItem disabled>{{ t('owners.actions.changeStatus') }}</DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button size="lg" class="rounded-full px-3" data-testid="add-owner">
            <Plus />
            {{ t('owners.actions.add') }}
            <ChevronDown />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-auto min-w-56">
          <DropdownMenuItem v-if="auth.can('owners:create')" as-child>
            <RouterLink :to="{ name: 'agency.owners.new' }" data-testid="new-owner">
              {{ t('owners.actions.addOne') }}
            </RouterLink>
          </DropdownMenuItem>
          <!-- PLACEHOLDER: importing owners is not built yet. -->
          <DropdownMenuItem disabled class="justify-between gap-4 whitespace-nowrap">
            {{ t('owners.actions.import') }}
            <span class="text-xs text-muted-foreground">{{ t('common.comingSoon') }}</span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  </div>
</template>
