<template>
  <div class="overflow-x-auto">
    <table class="min-w-full divide-y divide-gray-200">
      <thead class="bg-gray-50">
        <tr>
          <!-- Checkbox column for bulk selection -->
          <th v-if="selectable" scope="col" class="w-12 px-4 py-3">
            <input
              type="checkbox"
              :checked="isAllSelected"
              :indeterminate="isIndeterminate"
              @change="toggleSelectAll"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              :title="isAllSelected ? t('common.deselectAll') : t('common.selectAll')"
            />
          </th>
          <th
            scope="col"
            class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:bg-gray-100"
            @click="handleSort('leaseNumber')"
          >
            <div class="flex items-center gap-1">
              {{ t('leases.leaseNumber') }}
              <SortIcon :direction="getSortDirection('leaseNumber')" />
            </div>
          </th>
          <th
            scope="col"
            class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
          >
            {{ t('leases.renterLabel') }}
          </th>
          <th
            scope="col"
            class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:bg-gray-100"
            @click="handleSort('startDate')"
          >
            <div class="flex items-center gap-1">
              {{ t('leases.startDate') }}
              <SortIcon :direction="getSortDirection('startDate')" />
            </div>
          </th>
          <th
            scope="col"
            class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:bg-gray-100"
            @click="handleSort('endDate')"
          >
            <div class="flex items-center gap-1">
              {{ t('leases.endDate') }}
              <SortIcon :direction="getSortDirection('endDate')" />
            </div>
          </th>
          <th
            scope="col"
            class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:bg-gray-100"
            @click="handleSort('rentAmount')"
          >
            <div class="flex items-center gap-1">
              {{ t('leases.monthlyRent') }}
              <SortIcon :direction="getSortDirection('rentAmount')" />
            </div>
          </th>
          <th
            scope="col"
            class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
          >
            {{ t('common.status') }}
          </th>
          <th scope="col" class="relative px-6 py-3">
            <span class="sr-only">{{ t('common.actionsTitle') }}</span>
          </th>
        </tr>
      </thead>
      <tbody class="bg-white divide-y divide-gray-200">
        <tr
          v-for="lease in leases"
          :key="lease.id"
          class="hover:bg-gray-50 cursor-pointer"
          :class="{ 'bg-primary-50': isSelected(lease.id) }"
          @click="handleRowClick($event, lease)"
          @keydown.enter="emit('row-click', lease)"
          tabindex="0"
        >
          <!-- Checkbox for bulk selection -->
          <td v-if="selectable" class="w-12 px-4 py-4" @click.stop>
            <input
              type="checkbox"
              :checked="isSelected(lease.id)"
              @change="toggleSelect(lease.id)"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
          </td>
          <!-- Lease Number -->
          <td class="px-6 py-4">
            <div class="max-w-[10rem]">
              <p class="text-sm font-medium text-gray-900 truncate" :title="lease.leaseNumber || (lease.id ? lease.id.slice(-8).toUpperCase() : '-')">
                {{ lease.leaseNumber || (lease.id ? lease.id.slice(-8).toUpperCase() : '-') }}
              </p>
              <p v-if="lease.propertyName" class="text-xs text-gray-500 truncate" :title="lease.propertyName">
                {{ lease.propertyName }}
              </p>
            </div>
          </td>

          <!-- Renter -->
          <td class="px-6 py-4">
            <div class="flex items-center gap-2">
              <div class="h-8 w-8 shrink-0 rounded-full bg-gray-200 flex items-center justify-center">
                <UserIcon class="h-4 w-4 text-gray-500" />
              </div>
              <div class="min-w-0 max-w-[12rem]">
                <p class="text-sm text-gray-900 truncate" :title="lease.renterName || lease.tenantName || t('leases.unknownRenter')">
                  {{ titledName(lease.renterName || lease.tenantName, lease.renterSalutation, t) || t('leases.unknownRenter') }}
                </p>
                <p v-if="lease.renterEmail || lease.tenantEmail" class="text-xs text-gray-500 truncate" :title="lease.renterEmail || lease.tenantEmail">
                  {{ lease.renterEmail || lease.tenantEmail }}
                </p>
              </div>
            </div>
          </td>

          <!-- Start Date -->
          <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
            {{ formatDate(lease.startDate) }}
          </td>

          <!-- End Date -->
          <td class="px-6 py-4 whitespace-nowrap">
            <div>
              <p class="text-sm" :class="getEndDateClass(lease)">
                {{ formatDate(lease.endDate) }}
              </p>
              <p v-if="getDaysRemaining(lease) !== null" class="text-xs" :class="getDaysRemainingClass(lease)">
                <template v-if="getDaysRemaining(lease)! > 0">
                  {{ getDaysRemaining(lease) }} {{ t('leases.daysRemaining') }}
                </template>
                <template v-else-if="getDaysRemaining(lease) === 0">
                  {{ t('leases.dashboard.expiringWidget.expiresToday') }}
                </template>
                <template v-else>
                  {{ t('leases.dashboard.expiringWidget.expired') }}
                </template>
              </p>
            </div>
          </td>

          <!-- Rent Amount -->
          <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
            {{ formatCurrency(lease.rentAmount) }}
          </td>

          <!-- Status -->
          <td class="px-6 py-4 whitespace-nowrap">
            <LeaseStatusBadge :status="lease.status" />
          </td>

          <!-- Actions -->
          <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
            <div class="flex items-center justify-end gap-2">
              <button
                @click.stop="emit('view', lease)"
                class="text-primary-600 hover:text-primary-900"
                :title="t('leases.actions.view')"
              >
                <EyeIcon class="h-5 w-5" />
              </button>
              <button
                v-if="canRenew(lease)"
                @click.stop="emit('renew', lease)"
                class="text-green-600 hover:text-green-900"
                :title="t('leases.actions.renew')"
              >
                <ArrowPathIcon class="h-5 w-5" />
              </button>
              <button
                @click.stop="toggleMenu(lease.id)"
                class="text-gray-400 hover:text-gray-600"
                :title="t('common.moreActions')"
              >
                <EllipsisVerticalIcon class="h-5 w-5" />
              </button>

              <!-- Dropdown Menu -->
              <div
                v-if="openMenuId === lease.id"
                class="absolute right-0 mt-2 w-48 rounded-md shadow-lg bg-white ring-1 ring-black ring-opacity-5 z-10"
              >
                <div class="py-1" role="menu">
                  <button
                    @click.stop="handleAction('viewProperty', lease)"
                    class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                    role="menuitem"
                  >
                    {{ t('leases.actions.viewProperty') }}
                  </button>
                  <button
                    v-if="lease.unitId"
                    @click.stop="handleAction('viewUnit', lease)"
                    class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                    role="menuitem"
                  >
                    {{ t('leases.actions.viewUnit') }}
                  </button>
                  <button
                    v-if="lease.renterId || lease.tenantId"
                    @click.stop="handleAction('viewRenter', lease)"
                    class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                    role="menuitem"
                  >
                    {{ t('leases.actions.viewRenter') }}
                  </button>

                  <!-- Quick Status Change Section -->
                  <hr class="my-1" />
                  <p class="px-4 py-1 text-xs text-gray-400 uppercase">{{ t('leases.actions.changeStatus') }}</p>
                  <button
                    v-if="lease.status === 'draft'"
                    @click.stop="handleAction('signLease', lease)"
                    class="w-full text-left px-4 py-2 text-sm text-indigo-600 hover:bg-indigo-50"
                    role="menuitem"
                  >
                    {{ t('leases.actions.signLease') }}
                  </button>
                  <button
                    v-if="lease.status === 'draft'"
                    @click.stop="handleAction('setActive', lease)"
                    class="w-full text-left px-4 py-2 text-sm text-green-600 hover:bg-green-50"
                    role="menuitem"
                  >
                    {{ t('leases.actions.setActive') }}
                  </button>
                  <button
                    v-if="lease.status === 'draft'"
                    @click.stop="handleAction('setPending', lease)"
                    class="w-full text-left px-4 py-2 text-sm text-yellow-600 hover:bg-yellow-50"
                    role="menuitem"
                  >
                    {{ t('leases.actions.setPending') }}
                  </button>
                  <button
                    v-if="lease.status === 'pending' || lease.status === 'pending_approval'"
                    @click.stop="handleAction('setActive', lease)"
                    class="w-full text-left px-4 py-2 text-sm text-green-600 hover:bg-green-50"
                    role="menuitem"
                  >
                    {{ t('leases.actions.approve') }}
                  </button>
                  <button
                    v-if="lease.status === 'active' || lease.status === 'expiring_soon'"
                    @click.stop="handleAction('setExpired', lease)"
                    class="w-full text-left px-4 py-2 text-sm text-orange-600 hover:bg-orange-50"
                    role="menuitem"
                  >
                    {{ t('leases.actions.markExpired') }}
                  </button>

                  <!-- Document Generation Section -->
                  <hr class="my-1" />
                  <p class="px-4 py-1 text-xs text-gray-400 uppercase">{{ t('leases.actions.documents') }}</p>
                  <button
                    v-if="lease.status === 'active' || lease.status === 'expiring_soon'"
                    @click.stop="handleAction('generateInvoice', lease)"
                    class="w-full text-left px-4 py-2 text-sm text-blue-600 hover:bg-blue-50 flex items-center gap-2"
                    role="menuitem"
                  >
                    <DocumentTextIcon class="h-4 w-4" />
                    {{ t('leases.actions.generateInvoice') }}
                  </button>
                  <button
                    v-if="lease.status === 'active' || lease.status === 'expiring_soon'"
                    @click.stop="handleAction('generateReceipt', lease)"
                    class="w-full text-left px-4 py-2 text-sm text-blue-600 hover:bg-blue-50 flex items-center gap-2"
                    role="menuitem"
                  >
                    <DocumentTextIcon class="h-4 w-4" />
                    {{ t('leases.actions.generateReceipt') }}
                  </button>

                  <hr class="my-1" />
                  <button
                    v-if="canTerminate(lease)"
                    @click.stop="handleAction('terminate', lease)"
                    class="w-full text-left px-4 py-2 text-sm text-red-600 hover:bg-red-50"
                    role="menuitem"
                  >
                    {{ t('leases.actions.terminate') }}
                  </button>
                </div>
              </div>
            </div>
          </td>
        </tr>

        <!-- Empty State -->
        <tr v-if="leases.length === 0">
          <td :colspan="selectable ? 8 : 7" class="px-6 py-12 text-center">
            <DocumentTextIcon class="h-12 w-12 text-gray-300 mx-auto mb-4" />
            <p class="text-gray-500">{{ t('leases.empty.noLeases') }}</p>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import { ref, h, defineComponent, watch, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import {
  UserIcon,
  EyeIcon,
  ArrowPathIcon,
  EllipsisVerticalIcon,
  DocumentTextIcon,
  ChevronUpIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import LeaseStatusBadge from './LeaseStatusBadge.vue'
import type { Lease } from '@/types/lease'

// Sort icon component using render function (no runtime template compilation needed)
const SortIcon = defineComponent({
  props: {
    direction: {
      type: String as () => 'asc' | 'desc' | null,
      default: null
    }
  },
  setup(props) {
    return () => h('span', { class: 'flex flex-col' }, [
      h(ChevronUpIcon, {
        class: ['h-3 w-3', props.direction === 'asc' ? 'text-primary-600' : 'text-gray-300']
      }),
      h(ChevronDownIcon, {
        class: ['h-3 w-3 -mt-1', props.direction === 'desc' ? 'text-primary-600' : 'text-gray-300']
      })
    ])
  }
})

const props = defineProps<{
  leases: Lease[]
  sortBy?: string
  sortDirection?: 'asc' | 'desc'
  selectable?: boolean
  selectedIds?: string[]
}>()

// Debug: Log props on component mount and when they change
console.log('LeaseTable mounted with leases:', props.leases)
console.log('LeaseTable leases length:', props.leases?.length)

// Watch for prop changes
watch(() => props.leases, (newLeases) => {
  console.log('LeaseTable props.leases changed:', newLeases)
  console.log('LeaseTable props.leases length:', newLeases?.length)
}, { immediate: true, deep: true })

const emit = defineEmits<{
  'row-click': [lease: Lease]
  view: [lease: Lease]
  renew: [lease: Lease]
  action: [action: string, lease: Lease]
  sort: [field: string]
  'update:selectedIds': [ids: string[]]
  'selection-change': [ids: string[]]
}>()

const { t, locale } = useI18n()
const openMenuId = ref<string | null>(null)

// ============================================================
// Selection Logic
// ============================================================

// Computed: Check if all current leases are selected
const isAllSelected = computed(() => {
  if (!props.selectable || props.leases.length === 0) return false
  const selectedSet = new Set(props.selectedIds || [])
  return props.leases.every(lease => selectedSet.has(lease.id))
})

// Computed: Check if some but not all are selected (for indeterminate state)
const isIndeterminate = computed(() => {
  if (!props.selectable || props.leases.length === 0) return false
  const selectedSet = new Set(props.selectedIds || [])
  const selectedCount = props.leases.filter(lease => selectedSet.has(lease.id)).length
  return selectedCount > 0 && selectedCount < props.leases.length
})

// Check if a specific lease is selected
function isSelected(leaseId: string): boolean {
  return (props.selectedIds || []).includes(leaseId)
}

// Toggle select all leases on current page
function toggleSelectAll() {
  const currentIds = props.leases.map(l => l.id)
  let newSelection: string[]

  if (isAllSelected.value) {
    // Deselect all current page items
    newSelection = (props.selectedIds || []).filter(id => !currentIds.includes(id))
  } else {
    // Select all current page items (keep previously selected from other pages)
    const existingSelection = new Set(props.selectedIds || [])
    currentIds.forEach(id => existingSelection.add(id))
    newSelection = Array.from(existingSelection)
  }

  emit('update:selectedIds', newSelection)
  emit('selection-change', newSelection)
}

// Toggle selection for a single lease
function toggleSelect(leaseId: string) {
  const currentSelection = props.selectedIds || []
  let newSelection: string[]

  if (currentSelection.includes(leaseId)) {
    newSelection = currentSelection.filter(id => id !== leaseId)
  } else {
    newSelection = [...currentSelection, leaseId]
  }

  emit('update:selectedIds', newSelection)
  emit('selection-change', newSelection)
}

// Handle row click - emit row-click if not clicking checkbox
function handleRowClick(event: MouseEvent, lease: Lease) {
  // Don't emit row-click if clicking on checkbox area
  const target = event.target as HTMLElement
  if (target.tagName === 'INPUT' || target.closest('input')) {
    return
  }
  emit('row-click', lease)
}

// ============================================================
// Sorting
// ============================================================

// Toggle dropdown menu
function toggleMenu(leaseId: string) {
  openMenuId.value = openMenuId.value === leaseId ? null : leaseId
}

// Handle sort
function handleSort(field: string) {
  emit('sort', field)
}

// Get sort direction for column
function getSortDirection(field: string): 'asc' | 'desc' | null {
  if (props.sortBy === field) {
    return props.sortDirection || null
  }
  return null
}

// Handle menu action
function handleAction(action: string, lease: Lease) {
  openMenuId.value = null
  emit('action', action, lease)
}

// Check if lease can be renewed
function canRenew(lease: Lease): boolean {
  return ['active', 'expiring_soon'].includes(lease.status)
}

// Check if lease can be terminated
function canTerminate(lease: Lease): boolean {
  return ['active', 'expiring_soon'].includes(lease.status)
}

// Calculate days remaining
function getDaysRemaining(lease: Lease): number | null {
  if (!lease.endDate) return null
  const endDate = new Date(lease.endDate)
  const now = new Date()
  return Math.ceil((endDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
}

// Get end date styling
function getEndDateClass(lease: Lease): string {
  const days = getDaysRemaining(lease)
  if (days === null) return 'text-gray-900'
  if (days <= 0) return 'text-red-600'
  if (days <= 7) return 'text-red-600'
  if (days <= 30) return 'text-orange-600'
  return 'text-gray-900'
}

// Get days remaining styling
function getDaysRemainingClass(lease: Lease): string {
  const days = getDaysRemaining(lease)
  if (days === null) return 'text-gray-500'
  if (days <= 0) return 'text-red-500'
  if (days <= 7) return 'text-red-500'
  if (days <= 30) return 'text-orange-500'
  return 'text-gray-500'
}

function formatDate(dateString: string | undefined | null): string {
  return formatCalendarDate(dateString, { locale: locale.value })
}

// Format currency
function formatCurrency(amount: number, currency: string = getDefaultCurrency()): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

// Close menu on outside click
document.addEventListener('click', () => {
  openMenuId.value = null
})
</script>
