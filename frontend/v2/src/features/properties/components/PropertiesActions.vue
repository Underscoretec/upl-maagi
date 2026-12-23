<script setup lang="ts">
import { ref } from 'vue'
import { ChevronDown, Download, LoaderCircle, Plus, RefreshCw } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ToolbarButton from '@/components/ToolbarButton.vue'
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuthStore } from '@/features/auth/store'

/** The properties page's actions, top right above the figures: refresh, export, "Add property". */
defineProps<{
  /** A refetch is running: the refresh icon turns. */
  refreshing?: boolean
  /** An export is under way. */
  exporting?: boolean
}>()
const emit = defineEmits<{ refresh: []; export: [includeAll: boolean]; import: [] }>()

const { t } = useI18n()
const auth = useAuthStore()
/** Also export the sold, terminated and inactive properties (off by default, like the server). */
const includeAll = ref(false)
</script>

<template>
  <div class="flex flex-wrap items-center justify-end gap-2" data-testid="properties-actions">
    <ToolbarButton :disabled="refreshing" data-testid="properties-refresh" @click="emit('refresh')">
      <RefreshCw :class="refreshing && 'animate-spin motion-reduce:animate-none'" />
      {{ t('properties.actions.refresh') }}
    </ToolbarButton>

    <DropdownMenu>
      <DropdownMenuTrigger as-child>
        <ToolbarButton :disabled="exporting" data-testid="properties-export-menu">
          <LoaderCircle v-if="exporting" class="animate-spin motion-reduce:animate-none" />
          <Download v-else />
          {{ exporting ? t('properties.export.exporting') : t('properties.actions.export') }}
        </ToolbarButton>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" class="w-72">
        <DropdownMenuLabel class="text-xs font-normal whitespace-normal text-muted-foreground">
          {{ t('properties.export.scope') }}
        </DropdownMenuLabel>
        <DropdownMenuCheckboxItem
          v-model="includeAll"
          data-testid="properties-export-all-statuses"
          @select.prevent
        >
          {{ t('properties.export.includeAll') }}
        </DropdownMenuCheckboxItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem
          :disabled="exporting"
          data-testid="properties-export"
          @select="emit('export', includeAll)"
        >
          {{ t('properties.actions.exportCsv') }}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>

    <DropdownMenu v-if="auth.can('properties:create') || auth.can('tenant:bulk_import')">
      <DropdownMenuTrigger as-child>
        <ToolbarButton variant="default" data-testid="add-property">
          <Plus />
          {{ t('properties.actions.add') }}
          <ChevronDown />
        </ToolbarButton>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" class="w-auto min-w-56">
        <DropdownMenuItem v-if="auth.can('properties:create')" as-child>
          <RouterLink :to="{ name: 'agency.properties.new' }" data-testid="new-property">
            {{ t('properties.actions.addOne') }}
          </RouterLink>
        </DropdownMenuItem>
        <DropdownMenuItem
          v-if="auth.can('tenant:bulk_import')"
          data-testid="properties-import"
          @select="emit('import')"
        >
          {{ t('properties.actions.import') }}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  </div>
</template>
