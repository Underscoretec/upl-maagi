<template>
  <div class="relative">
    <label :for="inputId" class="block text-sm font-medium text-gray-700 mb-1">
      {{ t('expenses.vendor.label') }}
    </label>
    <div class="relative">
      <input
        :id="inputId"
        ref="inputRef"
        v-model="query"
        type="search"
        :placeholder="t('expenses.vendor.placeholder')"
        autocomplete="off"
        class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
        :aria-expanded="showDropdown"
        aria-autocomplete="list"
        :aria-controls="listId"
        @input="handleInput"
        @focus="showDropdown = true"
        @blur="handleBlur"
        @keydown.down.prevent="moveFocus(1)"
        @keydown.up.prevent="moveFocus(-1)"
        @keydown.enter.prevent="selectFocused"
        @keydown.esc="showDropdown = false"
      />
      <div
        v-if="isLoading"
        class="pointer-events-none absolute inset-y-0 right-2 flex items-center"
        aria-hidden="true"
      >
        <div class="h-4 w-4 animate-spin rounded-full border-2 border-primary-500 border-t-transparent" />
      </div>
    </div>

    <!-- Dropdown -->
    <ul
      v-if="showDropdown && (vendors.length || query.length >= 2)"
      :id="listId"
      role="listbox"
      :aria-label="t('expenses.vendor.listLabel')"
      class="absolute z-20 mt-1 w-full bg-white rounded-md border border-gray-200 shadow-lg max-h-56 overflow-y-auto"
    >
      <li
        v-for="(vendor, idx) in vendors"
        :key="vendor.id"
        role="option"
        :aria-selected="focusedIdx === idx"
        :class="[
          'px-3 py-2 text-sm cursor-pointer',
          focusedIdx === idx ? 'bg-primary-50 text-primary-900' : 'text-gray-800 hover:bg-gray-50',
        ]"
        @mousedown.prevent="selectVendor(vendor)"
      >
        <span class="font-medium">{{ vendor.display_name }}</span>
        <span class="text-xs text-gray-400 ml-2">{{ t(`vendors.kind.${vendor.vendor_kind}`) }}</span>
      </li>

      <li v-if="!vendors.length && query.length >= 2 && !isLoading" class="px-3 py-2 text-sm text-gray-500">
        {{ t('expenses.vendor.noResults') }}
      </li>

      <!-- Inline create -->
      <li
        v-if="query.length >= 1"
        role="option"
        class="px-3 py-2 text-sm cursor-pointer text-primary-600 hover:bg-primary-50 border-t border-gray-100"
        @mousedown.prevent="emit('createVendor', query)"
      >
        <PlusIcon class="h-4 w-4 inline-block mr-1" aria-hidden="true" />
        {{ t('expenses.vendor.createNew', { name: query }) }}
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PlusIcon } from '@heroicons/vue/24/outline'
import { vendorsApiClient } from '../services/vendorApi'
import type { Vendor } from '../types/vendor'

const props = defineProps<{
  modelValue: string | null
  /** The chosen vendor's name, shown when the form opens with a vendor already set. */
  initialName?: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', vendorId: string | null): void
  (e: 'vendorSelected', vendor: Vendor): void
  (e: 'createVendor', name: string): void
}>()

const { t } = useI18n()
const inputId = 'vendor-autocomplete'
const listId = 'vendor-autocomplete-list'

const query = ref(props.initialName ?? '')
const vendors = ref<Vendor[]>([])
const isLoading = ref(false)
const showDropdown = ref(false)
const focusedIdx = ref(-1)
let debounceTimer: ReturnType<typeof setTimeout> | null = null

async function search(q: string) {
  if (q.length < 2) {
    vendors.value = []
    return
  }
  isLoading.value = true
  try {
    const result = await vendorsApiClient.listVendors({ search: q }, 1, 10)
    vendors.value = result.vendors
  } catch {
    vendors.value = []
  } finally {
    isLoading.value = false
  }
}

function handleInput() {
  focusedIdx.value = -1
  showDropdown.value = true
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => search(query.value), 250)
}

function handleBlur() {
  setTimeout(() => {
    showDropdown.value = false
  }, 150)
}

function selectVendor(vendor: Vendor) {
  query.value = vendor.display_name
  showDropdown.value = false
  emit('update:modelValue', vendor.id)
  emit('vendorSelected', vendor)
}

function moveFocus(dir: 1 | -1) {
  focusedIdx.value = Math.max(-1, Math.min(vendors.value.length - 1, focusedIdx.value + dir))
}

function selectFocused() {
  if (focusedIdx.value >= 0 && vendors.value[focusedIdx.value]) {
    selectVendor(vendors.value[focusedIdx.value])
  }
}
</script>
