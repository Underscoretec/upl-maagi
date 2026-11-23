<template>
  <transition
    enter-active-class="transition ease-out duration-200"
    enter-from-class="opacity-0 translate-y-1"
    enter-to-class="opacity-100 translate-y-0"
    leave-active-class="transition ease-in duration-150"
    leave-from-class="opacity-100 translate-y-0"
    leave-to-class="opacity-0 translate-y-1"
  >
    <div
      v-if="selectedCount > 0"
      class="fixed bottom-0 left-0 right-0 z-40 md:left-64"
      role="region"
      aria-label="Bulk operations toolbar"
    >
      <div class="bg-primary-600 shadow-lg border-t border-primary-700">
        <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
          <div class="flex items-center justify-between flex-wrap gap-4">
            <!-- Selection Info -->
            <div class="flex items-center space-x-4">
              <div class="flex items-center space-x-2 text-white">
                <span class="font-medium" data-testid="selection-count">
                  {{ $t('properties.bulk.selected', { count: selectedCount }) }}
                </span>
              </div>

              <button
                type="button"
                @click="handleClearSelection"
                class="text-sm text-primary-100 hover:text-white transition-colors focus:outline-none focus:ring-2 focus:ring-white focus:ring-offset-2 focus:ring-offset-primary-600 rounded px-2 py-1"
                :aria-label="$t('properties.bulk.clearSelection')"
              >
                {{ $t('properties.bulk.clearSelection') }}
              </button>
            </div>

            <!-- Bulk Action Buttons -->
            <div class="flex items-center space-x-3 flex-wrap">
              <!-- Import Button -->
              <button
                type="button"
                @click="handleImport"
                class="btn-bulk"
                :disabled="loading"
                :aria-label="$t('properties.bulk.import')"
              >
                <ArrowUpTrayIcon class="h-5 w-5 mr-2" aria-hidden="true" />
                {{ $t('properties.bulk.import') }}
              </button>

              <!-- Export Button -->
              <button
                type="button"
                @click="handleExport"
                class="btn-bulk"
                :disabled="loading"
                :aria-label="$t('properties.bulk.export')"
              >
                <ArrowDownTrayIcon class="h-5 w-5 mr-2" aria-hidden="true" />
                {{ $t('properties.bulk.export') }}
              </button>

              <!-- Update Status Dropdown -->
              <div class="relative" ref="statusDropdownRef">
                <button
                  type="button"
                  @click="toggleStatusDropdown"
                  class="btn-bulk"
                  :disabled="loading"
                  :aria-expanded="showStatusDropdown"
                  :aria-haspopup="true"
                  :aria-label="$t('properties.bulk.updateStatus')"
                >
                  <ArchiveBoxIcon class="h-5 w-5 mr-2" aria-hidden="true" />
                  {{ $t('properties.bulk.updateStatus') }}
                  <ChevronDownIcon class="h-4 w-4 ml-2" aria-hidden="true" />
                </button>

                <!-- Status Dropdown Menu -->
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
                    role="menu"
                    aria-orientation="vertical"
                  >
                    <div class="py-1">
                      <button
                        v-for="status in propertyStatuses"
                        :key="status.value"
                        type="button"
                        @click="handleUpdateStatus(status.value)"
                        class="block w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 transition-colors focus:outline-none focus:bg-gray-100"
                        role="menuitem"
                      >
                        {{ status.label }}
                      </button>
                    </div>
                  </div>
                </transition>
              </div>

              <!-- Delete Button -->
              <button
                type="button"
                @click="handleDelete"
                class="btn-bulk-danger"
                :disabled="loading"
                :aria-label="$t('properties.bulk.delete')"
              >
                <TrashIcon class="h-5 w-5 mr-2" aria-hidden="true" />
                {{ $t('properties.bulk.delete') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </transition>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowUpTrayIcon,
  ArrowDownTrayIcon,
  ArchiveBoxIcon,
  TrashIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'

const { t } = useI18n()

// Props
interface Props {
  selectedCount: number
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  loading: false
})

// Emits
const emit = defineEmits<{
  'import': []
  'export': []
  'update-status': [status: string]
  'delete': []
  'clear-selection': []
}>()

// Component state
const showStatusDropdown = ref(false)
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

// Event Handlers
function handleImport() {
  emit('import')
}

function handleExport() {
  emit('export')
}

function handleUpdateStatus(status: string) {
  showStatusDropdown.value = false
  emit('update-status', status)
}

function handleDelete() {
  emit('delete')
}

function handleClearSelection() {
  emit('clear-selection')
}

function toggleStatusDropdown() {
  showStatusDropdown.value = !showStatusDropdown.value
}

// Click outside handler for status dropdown
function handleClickOutside(event: MouseEvent) {
  if (statusDropdownRef.value && !statusDropdownRef.value.contains(event.target as Node)) {
    showStatusDropdown.value = false
  }
}

// Keyboard navigation for dropdown
function handleKeyDown(event: KeyboardEvent) {
  if (showStatusDropdown.value && event.key === 'Escape') {
    showStatusDropdown.value = false
  }
}

// Lifecycle
onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', handleKeyDown)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', handleKeyDown)
})
</script>

<style scoped>
.btn-bulk {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-700 hover:bg-primary-800 rounded-md transition-colors disabled:opacity-50 disabled:cursor-not-allowed focus:outline-none focus:ring-2 focus:ring-white focus:ring-offset-2 focus:ring-offset-primary-600;
}

.btn-bulk-danger {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-red-600 hover:bg-red-700 rounded-md transition-colors disabled:opacity-50 disabled:cursor-not-allowed focus:outline-none focus:ring-2 focus:ring-white focus:ring-offset-2 focus:ring-offset-red-600;
}
</style>
