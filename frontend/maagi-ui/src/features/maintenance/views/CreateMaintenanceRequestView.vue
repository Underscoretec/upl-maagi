<template>
  <div class="create-maintenance-request min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-3xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="py-4">
          <div class="flex items-center justify-between">
            <div class="flex items-center">
              <router-link
                :to="{ name: 'agency-maintenance-requests' }"
                class="mr-4 text-gray-400 hover:text-gray-500"
              >
                <ArrowLeftIcon class="h-5 w-5" />
              </router-link>
              <div>
                <h1 class="text-2xl font-bold text-gray-900">
                  {{ $t('maintenance.agency.create.title') }}
                </h1>
                <p class="mt-1 text-sm text-gray-500">
                  {{ $t('maintenance.agency.create.subtitle') }}
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Form -->
    <div class="max-w-3xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <form @submit.prevent="handleSubmit" class="space-y-6">

        <!-- Section 1: Renter Identification -->
        <div class="bg-white shadow rounded-lg p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-1">
            {{ $t('maintenance.agency.create.renterSection') }}
          </h3>
          <p class="text-sm text-gray-500 mb-4">
            {{ $t('maintenance.agency.create.renterSectionHelp') }}
          </p>

          <!-- Search Input -->
          <div v-if="!selectedRenter" class="relative" ref="renterSearchContainer">
            <label for="renterSearch" class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('maintenance.agency.create.renterSearch') }} *
            </label>
            <div class="relative">
              <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                <MagnifyingGlassIcon class="h-4 w-4 text-gray-400" />
              </div>
              <input
                id="renterSearch"
                v-model="renterSearchQuery"
                type="text"
                autocomplete="off"
                :placeholder="$t('maintenance.agency.create.renterSearchPlaceholder')"
                class="block w-full pl-9 pr-4 py-2 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                @input="onRenterSearchInput"
                @focus="showRenterDropdown = true"
              />
              <div v-if="renterSearchLoading" class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none">
                <div class="animate-spin h-4 w-4 border-2 border-blue-500 border-t-transparent rounded-full"></div>
              </div>
            </div>

            <!-- Renter Dropdown -->
            <div
              v-if="showRenterDropdown && (renterSearchResults.length > 0 || renterSearchQuery.length >= 2)"
              class="absolute z-50 mt-1 w-full bg-white border border-gray-200 rounded-lg shadow-lg max-h-72 overflow-y-auto"
            >
              <ul class="py-1">
                <li
                  v-for="renter in renterSearchResults"
                  :key="renter.id"
                  class="px-4 py-3 hover:bg-gray-50 cursor-pointer border-b border-gray-100 last:border-0"
                  @mousedown.prevent="selectRenter(renter)"
                >
                  <div class="flex items-center justify-between">
                    <div>
                      <p class="text-sm font-medium text-gray-900">
                        {{ renterDisplayName(renter) }}
                      </p>
                      <p class="text-xs text-gray-500 mt-0.5">{{ renter.email }}</p>
                    </div>
                    <div class="text-right ml-4 flex-shrink-0">
                      <span v-if="renter.renter_code" class="inline-block text-xs bg-gray-100 text-gray-600 px-2 py-0.5 rounded font-mono">
                        {{ renter.renter_code }}
                      </span>
                      <p v-if="renter.phone" class="text-xs text-gray-400 mt-0.5">{{ renter.phone }}</p>
                    </div>
                  </div>
                </li>
                <li
                  v-if="renterSearchResults.length === 0 && !renterSearchLoading && renterSearchQuery.length >= 2"
                  class="px-4 py-3 text-sm text-gray-500 text-center"
                >
                  {{ $t('maintenance.agency.create.noRentersFound') }}
                </li>
                <li
                  v-if="renterSearchQuery.length < 2 && renterSearchResults.length === 0"
                  class="px-4 py-3 text-sm text-gray-400 text-center"
                >
                  {{ $t('maintenance.agency.create.renterSearchHint') }}
                </li>
              </ul>
            </div>
          </div>

          <!-- Selected Renter Card -->
          <div v-if="selectedRenter" class="bg-blue-50 border border-blue-200 rounded-lg p-4">
            <div class="flex items-start justify-between">
              <div class="flex items-start space-x-3">
                <div class="flex-shrink-0 mt-0.5">
                  <UserCircleIcon class="h-8 w-8 text-blue-400" />
                </div>
                <div>
                  <p class="text-sm font-semibold text-gray-900">{{ renterDisplayName(selectedRenter) }}</p>
                  <p class="text-sm text-gray-600">{{ selectedRenter.email }}</p>
                  <div class="flex flex-wrap items-center gap-x-3 gap-y-1 mt-1">
                    <span v-if="selectedRenter.phone" class="text-xs text-gray-500">
                      {{ selectedRenter.phone }}
                    </span>
                    <span v-if="selectedRenter.renter_code" class="inline-block text-xs bg-blue-100 text-blue-700 px-2 py-0.5 rounded font-mono">
                      {{ selectedRenter.renter_code }}
                    </span>
                  </div>
                </div>
              </div>
              <button
                type="button"
                class="flex-shrink-0 ml-2 text-blue-400 hover:text-red-500 transition-colors"
                :title="$t('maintenance.agency.create.clearRenter')"
                @click="clearRenter"
              >
                <XMarkIcon class="h-5 w-5" />
              </button>
            </div>
          </div>
        </div>

        <!-- Section 2: Property & Lease (visible after renter selected) -->
        <Transition name="section-fade">
          <div v-if="selectedRenter" class="bg-white shadow rounded-lg p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-1">
              {{ $t('maintenance.agency.create.propertySection') }}
            </h3>
            <p class="text-sm text-gray-500 mb-4">
              {{ $t('maintenance.agency.create.propertySectionHelp') }}
            </p>

            <!-- Lease loading state -->
            <div v-if="leasesLoading" class="flex items-center justify-center py-8 text-gray-500">
              <div class="animate-spin h-5 w-5 border-2 border-blue-500 border-t-transparent rounded-full mr-3"></div>
              <span class="text-sm">{{ $t('maintenance.agency.create.loadingLeases') }}</span>
            </div>

            <!-- No active leases message -->
            <div
              v-else-if="!leasesLoading && activeLeases.length === 0"
              class="rounded-lg bg-amber-50 border border-amber-200 p-4"
            >
              <div class="flex items-start space-x-3">
                <ExclamationTriangleIcon class="h-5 w-5 text-amber-500 flex-shrink-0 mt-0.5" />
                <div>
                  <p class="text-sm font-medium text-amber-800">
                    {{ $t('maintenance.agency.create.noActiveLeases') }}
                  </p>
                  <p class="text-sm text-amber-700 mt-1">
                    {{ $t('maintenance.agency.create.noActiveLeasesHelp') }}
                  </p>
                </div>
              </div>
            </div>

            <!-- Lease selection cards -->
            <div v-else-if="!leasesLoading && activeLeases.length > 0" class="space-y-3">
              <p class="text-sm font-medium text-gray-700 mb-2">
                {{ $t('maintenance.agency.create.selectLease') }}
              </p>

              <div
                v-for="lease in activeLeases"
                :key="lease.id"
                class="border rounded-lg p-4 cursor-pointer transition-colors"
                :class="selectedLease?.id === lease.id
                  ? 'border-blue-500 bg-blue-50'
                  : 'border-gray-200 hover:border-blue-300 hover:bg-gray-50'"
                @click="selectLease(lease)"
              >
                <div class="flex items-start justify-between">
                  <div class="flex-1 min-w-0">
                    <div class="flex items-center space-x-2">
                      <BuildingOfficeIcon class="h-4 w-4 text-gray-400 flex-shrink-0" />
                      <p class="text-sm font-medium text-gray-900 truncate">
                        {{ lease.propertyName || $t('common.unknown') }}
                      </p>
                    </div>
                    <p v-if="lease.propertyAddress" class="text-xs text-gray-500 mt-1 ml-6">
                      {{ lease.propertyAddress }}
                    </p>
                    <div class="flex flex-wrap items-center gap-x-3 gap-y-1 mt-2 ml-6">
                      <span v-if="lease.unitNumber" class="text-xs text-gray-600">
                        {{ $t('maintenance.agency.create.unitLabel') }}: <span class="font-medium">{{ lease.unitNumber }}</span>
                      </span>
                      <span class="text-xs text-gray-400">|</span>
                      <span class="text-xs text-gray-600 font-mono">{{ lease.leaseNumber }}</span>
                      <span v-if="lease.rentAmount" class="text-xs text-gray-500">
                        &mdash; {{ formatRentAmount(lease.rentAmount, lease.rentCurrency) }}
                      </span>
                    </div>
                  </div>
                  <div class="flex-shrink-0 ml-3">
                    <div
                      class="w-5 h-5 rounded-full border-2 flex items-center justify-center"
                      :class="selectedLease?.id === lease.id
                        ? 'border-blue-500 bg-blue-500'
                        : 'border-gray-300'"
                    >
                      <CheckIcon v-if="selectedLease?.id === lease.id" class="h-3 w-3 text-white" />
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Unit Number (editable, auto-filled from lease) -->
            <div v-if="selectedLease" class="mt-4">
              <label for="unitNumber" class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.create.unitLabel') }}
              </label>
              <input
                id="unitNumber"
                v-model="formData.unitNumber"
                type="text"
                :placeholder="$t('maintenance.agency.create.unitPlaceholder')"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              />
              <p class="mt-1 text-xs text-gray-400">
                {{ $t('maintenance.agency.create.unitHelp') }}
              </p>
            </div>
          </div>
        </Transition>

        <!-- Section 3: Request Details (visible after property/lease selected) -->
        <Transition name="section-fade">
          <div v-if="selectedLease" class="bg-white shadow rounded-lg p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">
              {{ $t('maintenance.agency.create.detailsSection') }}
            </h3>

            <div class="grid grid-cols-1 gap-4">
              <!-- Title -->
              <div>
                <label for="title" class="block text-sm font-medium text-gray-700">
                  {{ $t('maintenance.agency.create.title_field') }} *
                </label>
                <input
                  id="title"
                  v-model="formData.title"
                  type="text"
                  required
                  maxlength="200"
                  :placeholder="$t('maintenance.agency.create.titlePlaceholder')"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                />
              </div>

              <!-- Description -->
              <div>
                <label for="description" class="block text-sm font-medium text-gray-700">
                  {{ $t('maintenance.agency.create.description') }} *
                </label>
                <textarea
                  id="description"
                  v-model="formData.description"
                  required
                  rows="4"
                  :placeholder="$t('maintenance.agency.create.descriptionPlaceholder')"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                ></textarea>
              </div>

              <!-- Location -->
              <div>
                <label for="location" class="block text-sm font-medium text-gray-700">
                  {{ $t('maintenance.agency.create.location') }} *
                </label>
                <input
                  id="location"
                  v-model="formData.location"
                  type="text"
                  required
                  :placeholder="$t('maintenance.agency.create.locationPlaceholder')"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                />
              </div>

              <!-- Category and Priority -->
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <!-- Category -->
                <div>
                  <label for="category" class="block text-sm font-medium text-gray-700">
                    {{ $t('maintenance.agency.list.filters.category') }} *
                  </label>
                  <select
                    id="category"
                    v-model="formData.category"
                    required
                    class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  >
                    <option value="">{{ $t('common.select') }}</option>
                    <option value="plumbing">{{ $t('maintenance.plumbing') }}</option>
                    <option value="electrical">{{ $t('maintenance.electrical') }}</option>
                    <option value="hvac">{{ $t('maintenance.hvac') }}</option>
                    <option value="appliance">{{ $t('maintenance.appliance') }}</option>
                    <option value="carpentry">{{ $t('maintenance.carpentry') }}</option>
                    <option value="painting">{{ $t('maintenance.painting') }}</option>
                    <option value="flooring">{{ $t('maintenance.flooring') }}</option>
                    <option value="roofing">{{ $t('maintenance.roofing') }}</option>
                    <option value="landscaping">{{ $t('maintenance.landscaping') }}</option>
                    <option value="security">{{ $t('maintenance.security') }}</option>
                    <option value="cleaning">{{ $t('maintenance.cleaning') }}</option>
                    <option value="general">{{ $t('maintenance.general') }}</option>
                  </select>
                </div>

                <!-- Priority -->
                <div>
                  <label for="priority" class="block text-sm font-medium text-gray-700">
                    {{ $t('maintenance.priority') }} *
                  </label>
                  <select
                    id="priority"
                    v-model="formData.priority"
                    required
                    class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  >
                    <option value="">{{ $t('common.select') }}</option>
                    <option value="low">{{ $t('maintenance.low') }}</option>
                    <option value="medium">{{ $t('maintenance.medium') }}</option>
                    <option value="high">{{ $t('maintenance.high') }}</option>
                    <option value="urgent">{{ $t('maintenance.urgent') }}</option>
                  </select>
                </div>
              </div>

              <!-- Preferred Date -->
              <div>
                <label for="preferredDate" class="block text-sm font-medium text-gray-700">
                  {{ $t('maintenance.agency.create.preferredDate') }}
                </label>
                <input
                  id="preferredDate"
                  v-model="formData.preferredDate"
                  type="date"
                  :min="minDate"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                />
              </div>
            </div>
          </div>
        </Transition>

        <!-- Section 4: Additional Options (always visible but depends on full form validity to submit) -->
        <Transition name="section-fade">
          <div v-if="selectedLease" class="bg-white shadow rounded-lg p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">
              {{ $t('maintenance.agency.create.optionsSection') }}
            </h3>

            <div class="space-y-4">
              <!-- Emergency Contact -->
              <div>
                <label for="emergencyContact" class="block text-sm font-medium text-gray-700">
                  {{ $t('maintenance.agency.create.emergencyContact') }}
                </label>
                <input
                  id="emergencyContact"
                  v-model="formData.emergencyContact"
                  type="text"
                  :placeholder="$t('maintenance.agency.create.emergencyContactPlaceholder')"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                />
              </div>

              <!-- Checkboxes -->
              <div class="flex flex-wrap gap-6">
                <label class="inline-flex items-center cursor-pointer">
                  <input
                    v-model="formData.tenantVisible"
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                  />
                  <span class="ml-2 text-sm text-gray-700">
                    {{ $t('maintenance.agency.create.tenantVisible') }}
                  </span>
                </label>
                <label class="inline-flex items-center cursor-pointer">
                  <input
                    v-model="formData.warrantyIssue"
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                  />
                  <span class="ml-2 text-sm text-gray-700">
                    {{ $t('maintenance.agency.create.warrantyIssue') }}
                  </span>
                </label>
              </div>
            </div>
          </div>
        </Transition>

        <!-- Section 5: Photo Attachments (visible after lease selected) -->
        <Transition name="section-fade">
          <div v-if="selectedLease" class="bg-white shadow rounded-lg p-6">
            <div class="space-y-2">
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.create.attachPhotos', 'Attach Photos') }}
              </label>
              <p class="text-xs text-gray-500">
                {{ $t('maintenance.agency.create.attachPhotosHint', 'Add photos of the issue (optional)') }}
              </p>
              <div
                class="border-2 border-dashed border-gray-300 rounded-lg p-6 text-center hover:border-blue-400 transition-colors cursor-pointer"
                @click="triggerFileInput"
                @dragover.prevent="isDragging = true"
                @dragleave="isDragging = false"
                @drop.prevent="handleFileDrop"
                :class="{ 'border-blue-400 bg-blue-50': isDragging }"
              >
                <input
                  ref="fileInputRef"
                  type="file"
                  multiple
                  accept="image/*,.pdf,.heic"
                  class="hidden"
                  @change="handleFileSelect"
                />
                <div class="text-gray-400">
                  <svg class="mx-auto h-10 w-10 mb-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 16v-8m0 0l-3 3m3-3l3 3M2 12c0 5.523 4.477 10 10 10s10-4.477 10-10S17.523 2 12 2 2 6.477 2 12z" />
                  </svg>
                  <p class="text-sm">{{ $t('maintenance.agency.create.dragDrop', 'Drag and drop or click to select') }}</p>
                  <p class="text-xs mt-1">{{ $t('maintenance.agency.create.maxFiles', 'Maximum 5 files, 10 MB each') }}</p>
                </div>
              </div>

              <!-- Preview selected files -->
              <div v-if="selectedFiles.length > 0" class="grid grid-cols-3 gap-3 mt-3">
                <div v-for="(file, index) in selectedFiles" :key="index" class="relative group">
                  <img
                    v-if="file.preview"
                    :src="file.preview"
                    :alt="file.name"
                    class="w-full h-24 object-cover rounded-lg border border-gray-200"
                  />
                  <div v-else class="w-full h-24 flex items-center justify-center bg-gray-100 rounded-lg border border-gray-200">
                    <span class="text-xs text-gray-500 truncate px-2">{{ file.name }}</span>
                  </div>
                  <button
                    type="button"
                    @click="removeFile(index)"
                    class="absolute -top-2 -right-2 bg-red-500 text-white rounded-full w-5 h-5 flex items-center justify-center text-xs opacity-0 group-hover:opacity-100 transition-opacity"
                  >
                    &times;
                  </button>
                </div>
              </div>
            </div>
          </div>
        </Transition>

        <!-- Error Message -->
        <div v-if="error" class="bg-red-50 border border-red-200 rounded-md p-4">
          <div class="flex">
            <ExclamationTriangleIcon class="h-5 w-5 text-red-400 flex-shrink-0" />
            <div class="ml-3">
              <h3 class="text-sm font-medium text-red-800">
                {{ $t('maintenance.agency.create.error') }}
              </h3>
              <p class="mt-1 text-sm text-red-700">{{ friendlyErrorMessage }}</p>
            </div>
          </div>
        </div>

        <!-- Form Actions -->
        <div class="flex items-center justify-end space-x-3">
          <router-link
            :to="{ name: 'agency-maintenance-requests' }"
            class="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            {{ $t('common.cancel') }}
          </router-link>
          <button
            type="submit"
            :disabled="actionLoading || !isFormValid"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span v-if="actionLoading" class="mr-2">
              <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white"></div>
            </span>
            {{ $t('maintenance.agency.create.submit') }}
          </button>
        </div>

      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue'
import { isOrganizationCategory } from '@/utils/partyCategory'
import { useRouter } from 'vue-router'
import {
  ArrowLeftIcon,
  ExclamationTriangleIcon,
  MagnifyingGlassIcon,
  XMarkIcon,
  UserCircleIcon,
  BuildingOfficeIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import { useMaintenanceAgency } from '../composables/useMaintenanceAgency'
import { renterService } from '@/services/renterService'
import { leaseApi } from '@/services/leaseApi'
import type { MaintenanceCategory, MaintenancePriority } from '../types/maintenance'
import type { Lease } from '@/types/lease'

// ---- Types ----

interface RenterResult {
  id: string
  first_name?: string
  last_name?: string
  company_name?: string
  email: string
  phone: string
  renter_code?: string
  renter_type: string
}

// ---- Router & composables ----

const router = useRouter()

const { actionLoading, error, createRequest } = useMaintenanceAgency()

// ---- File upload state ----

const fileInputRef = ref<HTMLInputElement | null>(null)
const isDragging = ref(false)
const selectedFiles = ref<{ file: File; name: string; preview: string | null }[]>([])

function triggerFileInput() {
  fileInputRef.value?.click()
}

function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files) {
    addFiles(Array.from(input.files))
  }
}

function handleFileDrop(event: DragEvent) {
  isDragging.value = false
  if (event.dataTransfer?.files) {
    addFiles(Array.from(event.dataTransfer.files))
  }
}

function addFiles(files: File[]) {
  const maxFiles = 5
  const maxSize = 10 * 1024 * 1024 // 10 MB
  for (const file of files) {
    if (selectedFiles.value.length >= maxFiles) break
    if (file.size > maxSize) continue
    const preview = file.type.startsWith('image/') ? URL.createObjectURL(file) : null
    selectedFiles.value.push({ file, name: file.name, preview })
  }
}

function removeFile(index: number) {
  const removed = selectedFiles.value.splice(index, 1)
  if (removed[0]?.preview) {
    URL.revokeObjectURL(removed[0].preview)
  }
}

// ---- Renter search state ----

const renterSearchQuery = ref('')
const renterSearchResults = ref<RenterResult[]>([])
const renterSearchLoading = ref(false)
const showRenterDropdown = ref(false)
const selectedRenter = ref<RenterResult | null>(null)
const renterSearchContainer = ref<HTMLElement | null>(null)

let renterSearchTimer: ReturnType<typeof setTimeout> | null = null

// ---- Lease state ----

const activeLeases = ref<Lease[]>([])
const leasesLoading = ref(false)
const selectedLease = ref<Lease | null>(null)
const selectedLeaseUnitId = ref<string | null>(null)

// ---- Form data ----

const formData = reactive({
  unitNumber: '',
  title: '',
  description: '',
  location: '',
  category: '' as MaintenanceCategory | '',
  priority: '' as MaintenancePriority | '',
  preferredDate: '',
  emergencyContact: '',
  tenantVisible: true,
  warrantyIssue: false
})

// ---- Computed ----

const minDate = computed(() => {
  return new Date().toISOString().split('T')[0]
})

const isFormValid = computed(() => {
  return (
    !!selectedRenter.value &&
    !!selectedLease.value &&
    formData.title.trim().length > 0 &&
    formData.description.trim().length > 0 &&
    formData.location.trim().length > 0 &&
    !!formData.category &&
    !!formData.priority
  )
})

const friendlyErrorMessage = computed(() => {
  if (!error.value) return ''
  const msg = error.value.message || ''
  if (msg.includes('Invalid request payload') || msg.includes('Bad Request') || msg.includes('requestor_id')) {
    return t('maintenance.agency.create.errorCheckFields', 'Please check all required fields and try again.')
  }
  if (msg.includes('not authenticated') || msg.includes('Unauthorized')) {
    return t('maintenance.agency.create.errorSessionExpired', 'Your session has expired. Please log in again.')
  }
  return t('maintenance.agency.create.errorUnexpected', 'An unexpected error occurred. Please try again.')
})

// ---- Helpers ----

function renterDisplayName(renter: RenterResult): string {
  if (isOrganizationCategory(renter.renter_type) && renter.company_name) {
    return renter.company_name
  }
  const parts = [renter.first_name, renter.last_name].filter(Boolean)
  return parts.length > 0 ? parts.join(' ') : renter.email
}

function formatRentAmount(amount: number, currency: string): string {
  try {
    return new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)
  } catch {
    return `${amount} ${currency}`
  }
}

// ---- Renter search ----

function onRenterSearchInput() {
  showRenterDropdown.value = true
  if (renterSearchTimer) clearTimeout(renterSearchTimer)

  if (renterSearchQuery.value.trim().length < 2) {
    renterSearchResults.value = []
    return
  }

  renterSearchTimer = setTimeout(() => {
    performRenterSearch(renterSearchQuery.value.trim())
  }, 300)
}

async function performRenterSearch(query: string) {
  renterSearchLoading.value = true
  try {
    const response = await renterService.getRenters(1, 20, { search: query })
    renterSearchResults.value = response.renters as RenterResult[]
  } catch (err) {
    console.error('Failed to search renters:', err)
    renterSearchResults.value = []
  } finally {
    renterSearchLoading.value = false
  }
}

function selectRenter(renter: RenterResult) {
  selectedRenter.value = renter
  renterSearchQuery.value = ''
  renterSearchResults.value = []
  showRenterDropdown.value = false
  loadRenterLeases(renter.id)
}

function clearRenter() {
  selectedRenter.value = null
  selectedLease.value = null
  selectedLeaseUnitId.value = null
  activeLeases.value = []
  renterSearchQuery.value = ''
  // Reset form details that depend on the renter/lease
  formData.unitNumber = ''
}

// ---- Lease loading ----

async function loadRenterLeases(renterId: string) {
  leasesLoading.value = true
  activeLeases.value = []
  selectedLease.value = null

  try {
    const response = await leaseApi.getLeases({ renterId, status: 'active' })
    activeLeases.value = response.leases || []

    // Auto-select if there is only one active lease
    if (activeLeases.value.length === 1) {
      selectLease(activeLeases.value[0])
    }
  } catch (err) {
    console.error('Failed to load leases for renter:', err)
    activeLeases.value = []
  } finally {
    leasesLoading.value = false
  }
}

function selectLease(lease: Lease) {
  selectedLease.value = lease
  formData.unitNumber = lease.unitNumber || ''
  selectedLeaseUnitId.value = lease.unitId || null
}

// ---- Click-outside handler ----

function handleClickOutside(event: MouseEvent) {
  if (renterSearchContainer.value && !renterSearchContainer.value.contains(event.target as Node)) {
    showRenterDropdown.value = false
  }
}

// ---- Form submission ----

async function handleSubmit() {
  if (!isFormValid.value || !selectedLease.value) return

  // Build payload matching backend's CreateMaintenanceRequestRequest (snake_case JSON tags)
  const requestData: Record<string, any> = {
    property_id: selectedLease.value.propertyId,
    ...(selectedLeaseUnitId.value ? { unit_id: selectedLeaseUnitId.value } : {}),
    title: formData.title.trim(),
    description: formData.description.trim(),
    category: formData.category,
    priority: formData.priority,
    location: formData.location.trim(),
    requestor_type: 'agent',
    is_warranty_claim: formData.warrantyIssue,
    contact_info: {
      name: selectedRenter.value ? renterDisplayName(selectedRenter.value) : '',
      email: selectedRenter.value?.email || '',
      phone: selectedRenter.value?.phone || formData.emergencyContact || '',
    },
  }

  if (formData.preferredDate) {
    requestData.preferred_date = new Date(formData.preferredDate).toISOString()
  }

  const result = await createRequest(requestData, selectedFiles.value.map(f => f.file))

  if (result) {
    router.push({ name: 'agency-maintenance-request-detail', params: { id: result.id } })
  }
}

// ---- Lifecycle ----

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
  if (renterSearchTimer) clearTimeout(renterSearchTimer)
  // Revoke any object URLs created for image previews
  selectedFiles.value.forEach(f => {
    if (f.preview) URL.revokeObjectURL(f.preview)
  })
})
</script>

<style scoped>
.section-fade-enter-active,
.section-fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.section-fade-enter-from,
.section-fade-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}
</style>
