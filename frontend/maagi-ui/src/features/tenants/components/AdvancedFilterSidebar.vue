<template>
  <div
    :class="[
      'fixed inset-y-0 right-0 z-50 w-96 overflow-y-auto bg-white shadow-xl transform transition-transform duration-300 ease-in-out',
      show ? 'translate-x-0' : 'translate-x-full'
    ]"
    data-testid="advanced-filter-sidebar"
  >
    <!-- Header -->
    <div class="flex items-center justify-between p-6 border-b border-gray-200">
      <div class="flex items-center">
        <AdjustmentsHorizontalIcon class="h-6 w-6 text-gray-600 mr-3" />
        <h2 class="text-lg font-medium text-gray-900">
          {{ $t('tenant.filters.advanced.title') }}
        </h2>
      </div>
      <button
        @click="$emit('close')"
        class="rounded-md bg-white text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
        data-testid="close-button"
      >
        <XMarkIcon class="h-6 w-6" />
      </button>
    </div>

    <!-- Quick filters -->
    <div class="p-6 border-b border-gray-200">
      <h3 class="text-sm font-medium text-gray-900 mb-3">
        {{ $t('tenant.filters.quickFilters') }}
      </h3>
      <div class="space-y-2">
        <button
          v-for="preset in quickFilters"
          :key="preset.id"
          @click="applyQuickFilter(preset.id)"
          class="w-full flex items-center justify-between p-3 text-left bg-gray-50 hover:bg-gray-100 rounded-lg transition-colors"
          :data-testid="`quick-filter-${preset.id}`"
        >
          <div class="flex items-center">
            <component :is="preset.icon" class="h-4 w-4 text-gray-600 mr-3" />
            <div>
              <div class="text-sm font-medium text-gray-900">{{ preset.name }}</div>
              <div class="text-xs text-gray-500">{{ preset.description }}</div>
            </div>
          </div>
          <ChevronRightIcon class="h-4 w-4 text-gray-400" />
        </button>
      </div>
    </div>

    <!-- Filter form -->
    <div class="p-6 space-y-6">
      <!-- Search -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">
          {{ $t('tenant.filters.search') }}
        </label>
        <input
          v-model="filters.search"
          type="text"
          class="w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
          :placeholder="$t('tenant.filters.searchPlaceholder')"
          data-testid="search-input"
        />
      </div>

      <!-- Status filter -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">
          {{ $t('tenant.filters.status') }}
        </label>
        <div class="space-y-2">
          <label
            v-for="status in filterOptions.status"
            :key="status.value"
            class="flex items-center"
          >
            <input
              v-model="filters.status"
              :value="status.value"
              type="checkbox"
              class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            <span class="ml-2 text-sm text-gray-700">
              <span
                :class="[
                  'inline-block w-2 h-2 rounded-full mr-2',
                  `bg-${status.color}-500`
                ]"
              />
              {{ status.label }}
            </span>
          </label>
        </div>
      </div>

      <!-- Plan filter -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">
          {{ $t('tenant.filters.plan') }}
        </label>
        <div class="space-y-2">
          <label
            v-for="plan in filterOptions.plan"
            :key="plan.value"
            class="flex items-center"
          >
            <input
              v-model="filters.plan"
              :value="plan.value"
              type="checkbox"
              class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            <span class="ml-2 text-sm text-gray-700">{{ plan.label }}</span>
          </label>
        </div>
      </div>

      <!-- Health score range -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">
          {{ $t('tenant.filters.healthScore') }}
        </label>
        <div class="px-3">
          <div class="flex items-center space-x-4">
            <input
              v-model.number="filters.healthScore.min"
              type="range"
              min="0"
              max="100"
              class="flex-1"
            />
            <input
              v-model.number="filters.healthScore.max"
              type="range"
              min="0"
              max="100"
              class="flex-1"
            />
          </div>
          <div class="flex justify-between text-xs text-gray-500 mt-1">
            <span>{{ filters.healthScore.min }}%</span>
            <span>{{ filters.healthScore.max }}%</span>
          </div>
        </div>
      </div>

      <!-- User count range -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">
          {{ $t('tenant.filters.userCount') }}
        </label>
        <div class="flex space-x-2">
          <input
            v-model.number="filters.userCount.min"
            type="number"
            min="0"
            class="w-20 border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
            :placeholder="$t('tenant.filters.min')"
          />
          <span class="text-gray-500 self-center">-</span>
          <input
            v-model.number="filters.userCount.max"
            type="number"
            min="0"
            class="w-20 border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
            :placeholder="$t('tenant.filters.max')"
          />
        </div>
      </div>

      <!-- Date range -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">
          {{ $t('tenant.filters.dateRange') }}
        </label>
        <div class="space-y-3">
          <select
            v-model="filters.dateRange.field"
            class="w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
          >
            <option
              v-for="field in filterOptions.dateFields"
              :key="field.value"
              :value="field.value"
            >
              {{ field.label }}
            </option>
          </select>
          <div class="flex space-x-2">
            <input
              v-model="filters.dateRange.start"
              type="date"
              class="flex-1 border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
            />
            <input
              v-model="filters.dateRange.end"
              type="date"
              class="flex-1 border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
            />
          </div>
        </div>
      </div>

      <!-- Sort options -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">
          {{ $t('tenant.filters.sortBy') }}
        </label>
        <div class="flex space-x-2">
          <select
            v-model="filters.sortBy"
            class="flex-1 border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
          >
            <option
              v-for="option in filterOptions.sortBy"
              :key="option.value"
              :value="option.value"
            >
              {{ option.label }}
            </option>
          </select>
          <button
            @click="toggleSortOrder"
            :class="[
              'px-3 py-2 border border-gray-300 rounded-md shadow-sm bg-white text-sm font-medium focus:outline-none focus:ring-2 focus:ring-primary-500',
              filters.sortOrder === 'asc' ? 'text-gray-700' : 'text-gray-700'
            ]"
            :title="filters.sortOrder === 'asc' ? $t('tenant.filters.ascending') : $t('tenant.filters.descending')"
          >
            <component
              :is="filters.sortOrder === 'asc' ? ChevronUpIcon : ChevronDownIcon"
              class="h-4 w-4"
            />
          </button>
        </div>
      </div>
    </div>

    <!-- Footer actions -->
    <div class="border-t border-gray-200 p-6 space-y-3">
      <!-- Filter stats -->
      <div v-if="hasActiveFilters" class="text-sm text-gray-600">
        {{ $t('tenant.filters.activeFilters', { count: activeFilterCount }) }}
      </div>

      <!-- Save/Load filters -->
      <div class="flex space-x-2">
        <button
          @click="showSaveDialog = true"
          :disabled="!hasActiveFilters"
          class="flex-1 inline-flex justify-center items-center px-3 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <BookmarkIcon class="h-4 w-4 mr-2" />
          {{ $t('tenant.filters.save') }}
        </button>
        <div class="relative">
          <button
            @click="showLoadMenu = !showLoadMenu"
            :disabled="savedFilters.length === 0"
            class="flex-1 inline-flex justify-center items-center px-3 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <FolderOpenIcon class="h-4 w-4 mr-2" />
            {{ $t('tenant.filters.load') }}
          </button>

          <!-- Load menu dropdown -->
          <div
            v-if="showLoadMenu"
            class="absolute bottom-full mb-2 right-0 w-64 bg-white rounded-md shadow-lg ring-1 ring-black ring-opacity-5"
          >
            <div class="py-1">
              <button
                v-for="saved in savedFilters"
                :key="saved.name"
                @click="loadSavedFilters(saved.name); showLoadMenu = false"
                class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 flex items-center justify-between"
              >
                <span>{{ saved.name }}</span>
                <button
                  @click.stop="deleteSavedFilters(saved.name)"
                  class="p-1 text-gray-400 hover:text-red-600"
                >
                  <TrashIcon class="h-3 w-3" />
                </button>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Action buttons -->
      <div class="flex space-x-3">
        <button
          @click="resetFilters"
          class="flex-1 inline-flex justify-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          data-testid="reset-button"
        >
          {{ $t('tenant.filters.reset') }}
        </button>
        <button
          @click="$emit('apply')"
          class="flex-1 inline-flex justify-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          data-testid="apply-button"
        >
          {{ $t('tenant.filters.apply') }}
        </button>
      </div>
    </div>

    <!-- Save dialog -->
    <div
      v-if="showSaveDialog"
      class="fixed inset-0 z-60 flex items-center justify-center p-4 bg-black bg-opacity-50"
    >
      <div class="bg-white rounded-lg p-6 w-full max-w-sm">
        <h3 class="text-lg font-medium text-gray-900 mb-4">
          {{ $t('tenant.filters.saveDialog.title') }}
        </h3>
        <input
          v-model="saveFilterName"
          type="text"
          class="w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm mb-4"
          :placeholder="$t('tenant.filters.saveDialog.placeholder')"
          @keyup.enter="handleSaveFilter"
        />
        <div class="flex justify-end space-x-3">
          <button
            @click="showSaveDialog = false; saveFilterName = ''"
            class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50"
          >
            {{ $t('common.actions.cancel') }}
          </button>
          <button
            @click="handleSaveFilter"
            :disabled="!saveFilterName.trim()"
            class="px-4 py-2 bg-primary-600 border border-transparent rounded-md text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ $t('common.actions.save') }}
          </button>
        </div>
      </div>
    </div>
  </div>

  <!-- Backdrop -->
  <div
    v-if="show"
    class="fixed inset-0 z-40 bg-gray-500 bg-opacity-75"
    @click="$emit('close')"
  />
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  XMarkIcon,
  AdjustmentsHorizontalIcon,
  ChevronRightIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  BookmarkIcon,
  FolderOpenIcon,
  TrashIcon,
  CheckCircleIcon,
  ClockIcon,
  ExclamationTriangleIcon,
  BuildingOffice2Icon,
  SparklesIcon,
  PauseIcon
} from '@heroicons/vue/24/outline'
import { useAdvancedTenantFiltering } from '../composables/useAdvancedTenantFiltering'

interface Props {
  show: boolean
}

interface Emits {
  (e: 'close'): void
  (e: 'apply'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
const {
  filters,
  savedFilters,
  quickFilters,
  filterOptions,
  hasActiveFilters,
  activeFilterCount,
  applyQuickFilter,
  resetFilters,
  saveCurrentFilters,
  loadSavedFilters,
  deleteSavedFilters
} = useAdvancedTenantFiltering()

// Local state
const showSaveDialog = ref(false)
const showLoadMenu = ref(false)
const saveFilterName = ref('')

// Methods
const toggleSortOrder = () => {
  filters.value.sortOrder = filters.value.sortOrder === 'asc' ? 'desc' : 'asc'
}

const handleSaveFilter = () => {
  if (saveFilterName.value.trim()) {
    saveCurrentFilters(saveFilterName.value.trim())
    showSaveDialog.value = false
    saveFilterName.value = ''
  }
}
</script>