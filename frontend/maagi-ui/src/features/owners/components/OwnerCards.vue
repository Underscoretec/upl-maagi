<template>
  <ul class="space-y-3" data-testid="owner-cards" :aria-busy="loading">
    <template v-if="loading && items.length === 0">
      <li v-for="n in 4" :key="`sk-${n}`" class="h-28 animate-pulse rounded-xl border border-gray-100 bg-gray-50" aria-hidden="true" />
    </template>
    <li
      v-for="o in items"
      :key="o.id"
      class="rounded-xl border bg-white p-3"
      :class="[selected.has(o.id) ? 'border-blue-300 bg-blue-50/50' : 'border-gray-200', loading ? 'opacity-60' : '']"
      :data-testid="`owner-card-${o.id}`"
    >
      <div class="flex items-start gap-2">
        <input
          v-if="selectionMode"
          type="checkbox"
          class="mt-3 h-6 w-6 flex-none rounded border-gray-300 text-primary-600 focus:ring-primary-500"
          :checked="selected.has(o.id)"
          :aria-label="t('ownerDirectory.row.select', { name: nameOf(o) })"
          :data-testid="`select-${o.id}`"
          @change="emit('toggle', o.id)"
        />
        <div class="min-w-0 flex-1">
          <OwnerIdentity :owner="o" size="sm" clickable @select="emit('open-quick', o)" />
          <p class="mt-1 flex flex-wrap items-center gap-2 pl-[2.875rem] text-xs text-gray-500">
            <OwnerTypePill :code="o.owner_type" :label="typeLabel(o.owner_type)" />
          </p>
        </div>
        <OwnerRowMenu
          :owner-id="o.id"
          :name="nameOf(o)"
          :reference="o.owner_code ?? ''"
          :category-label="categoryLabel(o.owner_type)"
          :active="(o.status ?? 'active') === 'active'"
          :can="can"
          @action="(a) => emit('row-action', a, o)"
        />
      </div>
      <div class="mt-2 grid grid-cols-[minmax(0,1fr)_auto] items-start gap-x-3 gap-y-1 border-t border-gray-100 pt-2">
        <OwnerContactCell :owner="o" />
        <OwnerStatusBadge class="justify-self-end" :active="(o.status ?? 'active') === 'active'" />
        <span />
        <button
          type="button"
          class="min-h-[44px] justify-self-end rounded-lg px-2 text-sm font-semibold text-primary-700 hover:bg-blue-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
          :data-testid="`properties-link-${o.id}`"
          @click="emit('open-properties', o)"
        >
          {{ t('ownerDirectory.row.propertiesCount', { count: o.properties_count ?? 0 }, o.properties_count ?? 0) }}
        </button>
      </div>
    </li>
  </ul>
</template>

<script setup lang="ts">
/** The owners as cards below 768 px: identity, type and reference, contact, status, properties. */
import { useI18n } from 'vue-i18n'
import OwnerIdentity from '@/shared/components/OwnerIdentity.vue'
import { ownerDisplayName } from '@/shared/utils/ownerIdentity'
import type { DirectoryOwner } from '../utils/ownerDirectory'
import OwnerStatusBadge from './directory/OwnerStatusBadge.vue'
import OwnerTypePill from './directory/OwnerTypePill.vue'
import OwnerContactCell from './directory/OwnerContactCell.vue'
import OwnerRowMenu, { type RowAction, type RowPermissions } from './directory/OwnerRowMenu.vue'

defineProps<{
  items: DirectoryOwner[]
  selected: Set<string>
  selectionMode: boolean
  loading: boolean
  typeLabel: (code?: string | null) => string
  categoryLabel: (code?: string | null) => string
  can: RowPermissions
}>()
const emit = defineEmits<{
  (e: 'toggle', id: string): void
  (e: 'open-quick', owner: DirectoryOwner): void
  (e: 'open-properties', owner: DirectoryOwner): void
  (e: 'row-action', action: RowAction, owner: DirectoryOwner): void
}>()

const { t } = useI18n()
const nameOf = (o: DirectoryOwner) => ownerDisplayName(o)
</script>
