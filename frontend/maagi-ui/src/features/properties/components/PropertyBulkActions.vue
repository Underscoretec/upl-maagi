<template>
  <transition
    enter-active-class="transition ease-out duration-200"
    enter-from-class="opacity-0 translate-y-1"
    enter-to-class="opacity-100 translate-y-0"
    leave-active-class="transition ease-in duration-150"
    leave-from-class="opacity-100 translate-y-0"
    leave-to-class="opacity-0 translate-y-1"
  >
    <div v-if="selectedCount > 0" class="fixed bottom-0 left-0 right-0 z-40 md:left-64">
      <div class="bg-primary-600 shadow-lg border-t border-primary-700">
        <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
          <div class="flex items-center justify-between">
            <!-- Selection Info -->
            <div class="flex items-center space-x-4">
              <div class="flex items-center space-x-2 text-white">
                <input
                  type="checkbox"
                  :checked="allSelected"
                  @change="$emit('toggle-all')"
                  class="h-5 w-5 text-primary-600 bg-white border-white rounded focus:ring-2 focus:ring-white focus:ring-offset-2 focus:ring-offset-primary-600"
                />
                <span class="font-medium">
                  {{ $t('property.bulk.selected', { count: selectedCount }) }}
                </span>
              </div>

              <button
                @click="$emit('clear-selection')"
                class="text-sm text-primary-100 hover:text-white transition-colors"
              >
                {{ $t('property.bulk.clearSelection') }}
              </button>
            </div>

            <!-- Bulk Actions -->
            <div class="flex items-center space-x-3">
              <!-- Update Status -->
              <div class="relative" ref="statusDropdownRef">
                <button
                  @click="toggleStatusDropdown"
                  class="btn-bulk"
                  :disabled="loading"
                >
                  <ArchiveBoxIcon class="h-5 w-5 mr-2" />
                  {{ $t('property.bulk.updateStatus') }}
                  <ChevronDownIcon class="h-4 w-4 ml-2" />
                </button>

                <!-- Status Dropdown -->
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform opacity-100 scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <div
                    v-if="showStatusDropdown"
                    class="absolute bottom-full mb-2 right-0 w-48 bg-white rounded-md shadow-lg ring-1 ring-black ring-opacity-5 z-50"
                  >
                    <div class="py-1">
                      <button
                        v-for="status in propertyStatuses"
                        :key="status.value"
                        @click="handleStatusUpdate(status.value)"
                        class="block w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 transition-colors"
                      >
                        {{ status.label }}
                      </button>
                    </div>
                  </div>
                </transition>
              </div>

              <!-- Assign Manager -->
              <button
                @click="$emit('assign-manager')"
                class="btn-bulk"
                :disabled="loading"
              >
                <UserIcon class="h-5 w-5 mr-2" />
                {{ $t('property.bulk.assignManager') }}
              </button>

              <!-- Update Rent -->
              <button
                @click="showRentModal = true"
                class="btn-bulk"
                :disabled="loading"
              >
                <CurrencyDollarIcon class="h-5 w-5 mr-2" />
                {{ $t('property.bulk.updateRent') }}
              </button>

              <!-- Export -->
              <button
                @click="$emit('export-selected')"
                class="btn-bulk"
                :disabled="loading"
              >
                <ArrowDownTrayIcon class="h-5 w-5 mr-2" />
                {{ $t('property.bulk.export') }}
              </button>

              <!-- Delete -->
              <button
                @click="confirmBulkDelete"
                class="btn-bulk-danger"
                :disabled="loading"
              >
                <TrashIcon class="h-5 w-5 mr-2" />
                {{ $t('property.bulk.delete') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </transition>

  <!-- Bulk Rent Update Modal -->
  <BulkRentUpdateModal
    v-if="showRentModal"
    :selected-count="selectedCount"
    :loading="loading"
    @confirm="handleRentUpdate"
    @cancel="showRentModal = false"
  />

  <!-- Bulk Delete Confirmation Modal -->
  <ConfirmationModal
    v-if="showDeleteModal"
    :title="$t('property.bulk.deleteTitle')"
    :message="$t('property.bulk.deleteMessage', { count: selectedCount })"
    :confirm-text="$t('property.bulk.deleteConfirm')"
    :cancel-text="$t('common.cancel')"
    danger
    :loading="loading"
    @confirm="handleBulkDelete"
    @cancel="showDeleteModal = false"
  />
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArchiveBoxIcon,
  UserIcon,
  CurrencyDollarIcon,
  ArrowDownTrayIcon,
  TrashIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import BulkRentUpdateModal from './BulkRentUpdateModal.vue'
import ConfirmationModal from '@/components/common/ConfirmationModal.vue'

const { t } = useI18n()

// Props
interface Props {
  selectedCount: number
  allSelected: boolean
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  loading: false
})

// Emits
const emit = defineEmits<{
  'toggle-all': []
  'clear-selection': []
  'update-status': [status: string]
  'assign-manager': []
  'update-rent': [percentage: number]
  'export-selected': []
  'delete-selected': []
}>()

// Component state
const showStatusDropdown = ref(false)
const showRentModal = ref(false)
const showDeleteModal = ref(false)
const statusDropdownRef = ref<HTMLElement | null>(null)

// Property statuses
const propertyStatuses = computed(() => [
  { value: 'available', label: t('property.status.available') },
  { value: 'rented', label: t('property.status.rented') },
  { value: 'sold', label: t('property.status.sold') },
  { value: 'maintenance', label: t('property.status.maintenance') },
  { value: 'pending', label: t('property.status.pending') },
  { value: 'draft', label: t('property.status.draft') }
])

// Methods
function toggleStatusDropdown() {
  showStatusDropdown.value = !showStatusDropdown.value
}

function handleStatusUpdate(status: string) {
  showStatusDropdown.value = false
  emit('update-status', status)
}

function handleRentUpdate(percentage: number) {
  showRentModal.value = false
  emit('update-rent', percentage)
}

function confirmBulkDelete() {
  showDeleteModal.value = true
}

function handleBulkDelete() {
  showDeleteModal.value = false
  emit('delete-selected')
}

// Click outside handler for status dropdown
function handleClickOutside(event: MouseEvent) {
  if (statusDropdownRef.value && !statusDropdownRef.value.contains(event.target as Node)) {
    showStatusDropdown.value = false
  }
}

// Lifecycle
onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.btn-bulk {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-700 hover:bg-primary-800 rounded-md transition-colors disabled:opacity-50 disabled:cursor-not-allowed;
}

.btn-bulk-danger {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-red-600 hover:bg-red-700 rounded-md transition-colors disabled:opacity-50 disabled:cursor-not-allowed;
}
</style>
