<template>
  <div class="min-w-0 overflow-x-auto" data-testid="owner-table-wrap">
    <table class="w-full table-fixed border-collapse text-left" :style="{ minWidth: extras > 0 ? `${860 + extras * 130}px` : undefined }" data-testid="owner-table" :aria-busy="loading">
      <caption class="sr-only">{{ t('ownerDirectory.table.caption') }}</caption>
      <colgroup>
        <col style="width: 44px" />
        <col :style="{ width: widths.owner }" />
        <col v-for="c in columns" :key="c" :style="widthOf(c)" />
        <col style="width: 48px" />
      </colgroup>
      <thead class="bg-gray-50 text-xs font-medium uppercase tracking-wider text-gray-500">
        <tr>
          <th scope="col" class="py-3 pl-3 pr-0">
            <input
              ref="headerCheckbox"
              type="checkbox"
              class="h-5 w-5 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              :checked="pageSelected"
              :aria-label="t('ownerDirectory.row.selectAll')"
              data-testid="select-page"
              @change="emit('toggle-page')"
            />
          </th>
          <th scope="col" class="px-3 py-3" :aria-sort="ariaSort('owner')">
            <SortHeader column="owner" :label="t('ownerDirectory.table.owner')" :sort-by="sortBy" :sort-order="sortOrder" @sort="emit('sort', $event)" />
          </th>
          <th v-for="c in columns" :key="c" scope="col" class="px-3 py-3" :class="c === 'properties' ? 'text-center' : ''" :aria-sort="ariaSort(c)">
            <SortHeader v-if="SORTABLE[c]" :column="c" :label="t(`ownerDirectory.table.${c}`)" :sort-by="sortBy" :sort-order="sortOrder" @sort="emit('sort', $event)" />
            <template v-else>{{ t(`ownerDirectory.table.${c}`) }}</template>
          </th>
          <th scope="col" class="py-3 pr-2"><span class="sr-only">{{ t('ownerDirectory.table.actions') }}</span></th>
        </tr>
      </thead>
      <tbody>
        <template v-if="loading && items.length === 0">
          <tr v-for="n in 6" :key="`sk-${n}`" class="border-t border-gray-100" aria-hidden="true" data-testid="owner-skeleton-row">
            <td :colspan="columns.length + 3" class="px-3 py-4"><div class="h-9 animate-pulse rounded-lg bg-gray-100" /></td>
          </tr>
        </template>
        <tr
          v-for="o in items"
          :key="o.id"
          class="border-t border-gray-100 align-middle transition-colors hover:bg-gray-50"
          :class="[selected.has(o.id) ? 'bg-blue-50/60' : '', loading ? 'opacity-60' : '']"
          :data-testid="`owner-row-${o.id}`"
        >
          <td class="py-3 pl-3 pr-0">
            <input
              type="checkbox"
              class="h-5 w-5 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              :checked="selected.has(o.id)"
              :aria-label="t('ownerDirectory.row.select', { name: nameOf(o) })"
              :data-testid="`select-${o.id}`"
              @change="emit('toggle', o.id)"
            />
          </td>
          <td class="px-3 py-3">
            <OwnerIdentity :owner="o" size="sm" clickable @select="emit('open-quick', o)" />
            <p v-if="stacked" class="mt-1 pl-[2.875rem]"><OwnerTypePill :code="o.owner_type" :label="typeLabel(o.owner_type)" /></p>
          </td>
          <td v-for="c in columns" :key="c" class="px-3 py-3 text-sm text-gray-800" :class="c === 'properties' ? 'text-center' : ''">
            <OwnerTypePill v-if="c === 'type'" :code="o.owner_type" :label="typeLabel(o.owner_type)" />
            <OwnerContactCell v-else-if="c === 'contact'" :owner="o" />
            <button
              v-else-if="c === 'properties'"
              type="button"
              class="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg px-2 font-semibold text-primary-700 hover:bg-blue-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
              :aria-label="t('ownerDirectory.row.openProperties', { name: nameOf(o), count: o.properties_count ?? 0 })"
              :data-testid="`properties-link-${o.id}`"
              @click="emit('open-properties', o)"
            >
              {{ o.properties_count ?? 0 }}
            </button>
            <OwnerStatusBadge v-else-if="c === 'status'" :active="isActive(o)" />
            <span v-else-if="c === 'email'" class="block break-all">{{ o.email || '—' }}</span>
            <span v-else-if="c === 'created'">{{ o.created_at ? formatCalendarDate(o.created_at) : '—' }}</span>
            <OwnerProfilePills v-else-if="c === 'engagements'" :owner="o" kind="engagements" />
            <OwnerProfilePills v-else-if="c === 'taxProfile'" :owner="o" kind="tax" />
            <OwnerProfilePills v-else-if="c === 'payoutStatus'" :owner="o" kind="payout" />
          </td>
          <td class="py-2 pr-2 text-right">
            <OwnerRowMenu
              :owner-id="o.id"
              :name="nameOf(o)"
              :reference="o.owner_code ?? ''"
              :category-label="categoryLabel(o.owner_type)"
              :active="isActive(o)"
              :can="can"
              @action="(a) => emit('row-action', a, o)"
            />
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
/**
 * The owners table: fixed layout (selection 44 px, owner 30 %, type 18 %, contact 25 %, properties
 * 100 px, status 110 px, actions 48 px). Long names wrap; the page never scrolls sideways.
 */
import { computed, ref, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import OwnerIdentity from '@/shared/components/OwnerIdentity.vue'
import { ownerDisplayName } from '@/shared/utils/ownerIdentity'
import { formatCalendarDate } from '@/utils/date'
import { SORTABLE, type DirectoryOwner, type OptionalColumn, type SortField, type SortOrder } from '../utils/ownerDirectory'
import OwnerProfilePills from './directory/OwnerProfilePills.vue'
import SortHeader from './directory/SortHeader.vue'
import OwnerStatusBadge from './directory/OwnerStatusBadge.vue'
import OwnerTypePill from './directory/OwnerTypePill.vue'
import OwnerContactCell from './directory/OwnerContactCell.vue'
import OwnerRowMenu, { type RowAction, type RowPermissions } from './directory/OwnerRowMenu.vue'

const props = defineProps<{
  items: DirectoryOwner[]
  columns: OptionalColumn[]
  selected: Set<string>
  pageSelected: boolean
  pagePartial: boolean
  loading: boolean
  sortBy: SortField | ''
  sortOrder: SortOrder
  /** Type shown under the owner's name instead of its own column (narrower screens). */
  stacked: boolean
  typeLabel: (code?: string | null) => string
  categoryLabel: (code?: string | null) => string
  can: RowPermissions
}>()
const emit = defineEmits<{
  (e: 'toggle', id: string): void
  (e: 'toggle-page'): void
  (e: 'sort', column: string): void
  (e: 'open-quick', owner: DirectoryOwner): void
  (e: 'open-properties', owner: DirectoryOwner): void
  (e: 'row-action', action: RowAction, owner: DirectoryOwner): void
}>()

const { t } = useI18n()
const headerCheckbox = ref<HTMLInputElement | null>(null)
watchEffect(() => {
  if (headerCheckbox.value) headerCheckbox.value.indeterminate = props.pagePartial
})

const ariaSort = (column: string): 'ascending' | 'descending' | 'none' | undefined =>
  SORTABLE[column] ? (props.sortBy === SORTABLE[column] ? (props.sortOrder === 'asc' ? 'ascending' : 'descending') : 'none') : undefined

const nameOf = (o: DirectoryOwner) => ownerDisplayName(o)
const isActive = (o: DirectoryOwner) => (o.status ?? 'active') === 'active'

const extras = computed(() => props.columns.filter((c) => !['type', 'contact', 'properties', 'status'].includes(c)).length)
// Remaining space is shared 30 / 18 / 25; extra columns take their share from them.
// Extra columns have fixed widths and take their share from the three; the table keeps a minimum width and scrolls inside its card when the card is narrower.
const widths = computed(() => (extras.value > 0 ? { owner: '24%', type: '12%', contact: '20%' } : { owner: '30%', type: '18%', contact: '25%' }))

function widthOf(c: OptionalColumn): Record<string, string> {
  if (c === 'type') return { width: widths.value.type }
  if (c === 'contact') return { width: widths.value.contact }
  if (c === 'properties') return { width: '100px' }
  if (c === 'status') return { width: '110px' }
  if (c === 'email') return { width: '200px' }
  return { width: '120px' }
}
</script>
