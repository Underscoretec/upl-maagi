<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-8">
        <h1 class="text-2xl font-bold text-gray-900">{{ $t('navigation.propertyOwners') }}</h1>
        <p class="mt-2 text-gray-600">{{ $t('owner.listSubtitle') }}</p>
      </div>

      <!-- Tab Navigation -->
      <div class="mb-6 border-b border-gray-200">
        <nav class="-mb-px flex space-x-8">
          <button
            @click="activeTab = 'owners'"
            :class="[
              activeTab === 'owners'
                ? 'border-primary-500 text-primary-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
              'whitespace-nowrap py-3 px-1 border-b-2 font-medium text-sm'
            ]"
          >
            {{ $t('navigation.propertyOwners') }}
          </button>
          <button
            @click="activeTab = 'groups'"
            :class="[
              activeTab === 'groups'
                ? 'border-primary-500 text-primary-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
              'whitespace-nowrap py-3 px-1 border-b-2 font-medium text-sm'
            ]"
          >
            {{ $t('navigation.ownerGroups.title') }}
          </button>
        </nav>
      </div>

      <!-- Owner Groups Tab -->
      <OwnerGroupsTab v-if="activeTab === 'groups'" />

      <!-- Owners Tab Content -->
      <div v-show="activeTab === 'owners'">
      <!-- Actions Bar -->
      <div class="mb-6 flex items-center justify-between">
        <div class="flex items-center space-x-4">
          <div class="relative">
            <MagnifyingGlassIcon class="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
            <input
              v-model="searchQuery"
              type="text"
              :placeholder="$t('owner.searchPlaceholder')"
              class="w-64 rounded-md border-gray-300 pl-10 pr-4 py-2 text-sm focus:border-primary-500 focus:ring-primary-500"
              @input="debouncedSearch"
            />
          </div>

          <!-- Status Filter -->
          <select
            v-model="statusFilter"
            class="rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
            @change="currentPage = 1"
          >
            <option value="all">{{ $t('owner.statusFilter.label') }}: {{ $t('owner.statusFilter.all') }}</option>
            <option value="active">{{ $t('owner.statusFilter.active') }}</option>
            <option value="inactive">{{ $t('owner.statusFilter.inactive') }}</option>
          </select>

          <!-- Contact Person Filter -->
          <select
            v-model="contactPersonFilter"
            class="rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
            @change="currentPage = 1"
          >
            <option value="all">{{ $t('owner.contactFilter') }}: {{ $t('owner.filterAll') }}</option>
            <option value="has">{{ $t('owner.hasContactPerson') }}</option>
            <option value="none">{{ $t('owner.noContactPerson') }}</option>
          </select>

          <!-- Items per page selector -->
          <select
            v-model="itemsPerPage"
            class="rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
            @change="currentPage = 1"
          >
            <option :value="25">25 {{ $t('owner.perPage') }}</option>
            <option :value="50">50 {{ $t('owner.perPage') }}</option>
            <option :value="100">100 {{ $t('owner.perPage') }}</option>
            <option :value="500">{{ $t('owner.showAll') }}</option>
          </select>
        </div>

        <div class="flex items-center space-x-2">
          <!-- Bulk Actions for Selected Items -->
          <div v-if="selectedOwners.size > 0" class="flex items-center space-x-2 mr-4 bg-blue-50 border border-blue-200 rounded-lg px-4 py-2">
            <span class="text-sm font-medium text-blue-800">{{ selectedOwners.size }} {{ $t('owner.bulk.selected', { count: selectedOwners.size }) }}</span>

            <button
              v-if="selectedActiveOwners.length > 0"
              @click="showBulkDeactivateModal = true"
              class="inline-flex items-center px-3 py-1.5 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
            >
              {{ $t('owner.actions.bulkDeactivate') }}
            </button>

            <button
              v-if="selectedInactiveOwners.length > 0"
              @click="showBulkReactivateModal = true"
              class="inline-flex items-center px-3 py-1.5 border border-green-300 rounded-md shadow-sm text-sm font-medium text-green-700 bg-white hover:bg-green-50"
            >
              {{ $t('owner.actions.bulkReactivate') }}
            </button>

            <button
              @click="exportSelected('csv')"
              class="btn-secondary text-sm py-1.5 px-3"
            >
              {{ $t('owner.exportSelected') }}
            </button>

            <button
              @click="clearSelection"
              class="text-sm text-gray-500 hover:text-gray-700"
            >
              {{ $t('owner.bulk.clearSelection') }}
            </button>
          </div>

          <!-- Bulk Operations Dropdown -->
          <div class="relative" ref="bulkMenuRef">
            <button
              @click="showBulkMenu = !showBulkMenu"
              class="btn-secondary flex items-center space-x-2"
            >
              <ArrowsRightLeftIcon class="h-4 w-4" />
              <span>{{ $t('owner.bulkOperations') }}</span>
              <ChevronDownIcon class="h-4 w-4" />
            </button>

            <div
              v-if="showBulkMenu"
              class="absolute right-0 mt-2 w-48 rounded-md bg-white shadow-lg ring-1 ring-black ring-opacity-5 z-10"
            >
              <div class="py-1">
                <button
                  @click="showImportWizard = true; showBulkMenu = false"
                  class="flex w-full items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  <ArrowUpTrayIcon class="mr-3 h-4 w-4 text-gray-400" />
                  {{ $t('owner.importOwners') }}
                </button>
                <div class="border-t border-gray-100 my-1"></div>
                <button
                  @click="exportOwners('csv'); showBulkMenu = false"
                  class="flex w-full items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  <ArrowDownTrayIcon class="mr-3 h-4 w-4 text-gray-400" />
                  {{ $t('owner.exportCsv') }}
                </button>
                <button
                  @click="exportOwners('json'); showBulkMenu = false"
                  class="flex w-full items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  <ArrowDownTrayIcon class="mr-3 h-4 w-4 text-gray-400" />
                  {{ $t('owner.exportJson') }}
                </button>
                <button
                  @click="exportOwners('excel'); showBulkMenu = false"
                  class="flex w-full items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  <ArrowDownTrayIcon class="mr-3 h-4 w-4 text-gray-400" />
                  {{ $t('owner.exportExcel') }}
                </button>
              </div>
            </div>
          </div>

          <router-link
            :to="{ name: 'owners-create' }"
            class="btn-primary flex items-center space-x-2"
            data-testid="add-owner-button"
          >
            <PlusIcon class="h-4 w-4" />
            <span>{{ $t('navigation.addOwner') }}</span>
          </router-link>
        </div>
      </div>

      <!-- Stats Cards -->
      <div class="mb-8 grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4">
        <div class="card p-6">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <UsersIcon class="h-8 w-8 text-primary-600" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500 truncate">{{ $t('owner.stats.total') }}</p>
              <p class="text-2xl font-semibold text-gray-900">{{ totalOwners }}</p>
              <p class="text-xs text-gray-400 mt-0.5">
                {{ activeOwners }} {{ $t('owner.stats.active') }} / {{ inactiveOwners }} {{ $t('owner.stats.inactive') }}
              </p>
            </div>
          </div>
        </div>

        <div
          class="card p-6 cursor-pointer transition-all hover:ring-2 hover:ring-green-200"
          :class="{ 'ring-2 ring-green-500': statusFilter === 'active' }"
          @click="statusFilter = statusFilter === 'active' ? 'all' : 'active'"
        >
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <CheckCircleIcon class="h-8 w-8 text-green-600" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500 truncate">{{ $t('owner.stats.activeOwners') }}</p>
              <p class="text-2xl font-semibold text-green-600">{{ activeOwners }}</p>
            </div>
          </div>
        </div>

        <div
          class="card p-6 cursor-pointer transition-all hover:ring-2 hover:ring-gray-200"
          :class="{ 'ring-2 ring-gray-500': statusFilter === 'inactive' }"
          @click="statusFilter = statusFilter === 'inactive' ? 'all' : 'inactive'"
        >
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <XCircleIcon class="h-8 w-8 text-gray-400" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500 truncate">{{ $t('owner.stats.inactiveOwners') }}</p>
              <p class="text-2xl font-semibold text-gray-500">{{ inactiveOwners }}</p>
            </div>
          </div>
        </div>

        <div class="card p-6">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <UserIcon class="h-8 w-8 text-blue-600" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500 truncate">{{ $t('owner.stats.individual') }}</p>
              <p class="text-2xl font-semibold text-gray-900">{{ individualOwners }}</p>
              <p class="text-xs text-gray-400 mt-0.5">
                {{ corporateOwners }} {{ $t('owner.stats.corporate') }}
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- Error State -->
      <div v-if="error" class="card p-6 mb-6 bg-red-50 border border-red-200">
        <div class="flex items-center space-x-3">
          <div class="flex-shrink-0">
            <svg class="h-5 w-5 text-red-400" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
            </svg>
          </div>
          <div>
            <h3 class="text-sm font-medium text-red-800">API Error</h3>
            <p class="mt-1 text-sm text-red-700">{{ error }}</p>
            <p v-if="error.includes('not yet implemented')" class="mt-2 text-xs text-red-600">
              <strong>Technical Note:</strong> The backend needs to implement the <code>/owners</code> endpoint according to the Bruno API specification.
            </p>
          </div>
        </div>
      </div>

      <!-- Owners List -->
      <div class="card">
        <!-- Table Header with Selection Info -->
        <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <span class="text-sm text-gray-600">
              {{ $t('owner.showingOfOwners', { shown: paginatedOwners.length, total: filteredOwners.length }) }}
            </span>
          </div>
        </div>

        <!-- Loading State -->
        <div v-if="isLoading" class="flex items-center justify-center py-12">
          <div class="flex items-center space-x-2">
            <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600"></div>
            <span class="text-gray-600">{{ $t('owner.loadingOwners') }}</span>
          </div>
        </div>

        <!-- Empty State -->
        <div v-else-if="filteredOwners.length === 0" class="text-center py-12">
          <UsersIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('owner.noOwnersFound') }}</h3>
          <p class="mt-2 text-gray-500">
            {{ searchQuery ? $t('owner.adjustFilters') : $t('owner.getStarted') }}
          </p>
          <div class="mt-6">
            <router-link :to="{ name: 'owners-create' }" class="btn-primary">
              {{ $t('owner.addFirstOwner') }}
            </router-link>
          </div>
        </div>

        <!-- Owners Table -->
        <div v-else class="overflow-hidden">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th class="w-px py-3 pl-6 pr-0 text-left">
                  <input
                    type="checkbox"
                    :checked="isAllSelected"
                    :indeterminate="isPartiallySelected"
                    @change="toggleSelectAll"
                    class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  />
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.table.owner') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.table.type') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.table.contact') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.table.properties') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.table.status') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.table.actions') }}
                </th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr
                v-for="owner in paginatedOwners"
                :key="owner.id"
                class="hover:bg-gray-50 cursor-pointer transition-colors"
                :class="{ 'bg-primary-50': selectedOwners.has(owner.id) }"
                @click="navigateToOwner(owner.id)"
              >
                <td class="w-px py-4 pl-6 pr-0 whitespace-nowrap" @click.stop>
                  <input
                    type="checkbox"
                    :checked="selectedOwners.has(owner.id)"
                    @change="toggleOwnerSelection(owner.id)"
                    class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  />
                </td>
                <td class="px-6 py-4 whitespace-nowrap max-w-xs">
                  <div class="flex items-center">
                    <div class="flex-shrink-0 h-10 w-10">
                      <div class="h-10 w-10 rounded-full bg-primary-600 flex items-center justify-center">
                        <span class="text-sm font-medium text-white">
                          {{ getOwnerInitials(owner) }}
                        </span>
                      </div>
                    </div>
                    <div class="ml-4 min-w-0">
                      <div class="flex items-center gap-2">
                        <span class="text-sm font-medium text-gray-900 truncate max-w-[180px]" :title="getOwnerTitledName(owner)">
                          {{ getOwnerTitledName(owner) }}
                        </span>
                        <button
                          v-if="owner.ownerCode"
                          @click.stop="copyOwnerCode(owner.ownerCode)"
                          class="flex-shrink-0 inline-flex items-center px-2 py-0.5 rounded text-xs font-mono bg-primary-50 text-primary-700 hover:bg-primary-100 transition-colors cursor-pointer"
                          :title="$t('common.clickToCopy')"
                        >
                          {{ owner.ownerCode }}
                        </button>
                      </div>
                      <div class="text-sm text-gray-500 truncate max-w-[220px]" :title="owner.email">
                        {{ owner.email }}
                      </div>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="getOwnerTypeBadgeClass(owner.ownerType)"
                  >
                    {{ getOwnerTypeLabel(owner.ownerType) }}
                  </span>
                </td>
                <td class="px-6 py-4 text-sm text-gray-900">
                  <div>{{ owner.phone || 'N/A' }}</div>
                  <div v-if="owner.managerName" class="flex items-center mt-1 text-xs text-gray-500">
                    <UserIcon class="h-3 w-3 mr-1 flex-shrink-0" />
                    <span>{{ withSalutation(owner.managerSalutation, owner.managerName, t) }}</span>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                  <span class="font-medium">{{ owner.properties_count || owner.propertiesCount || 0 }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="owner.status === 'active'
                      ? 'bg-green-100 text-green-800'
                      : 'bg-red-100 text-red-800'"
                  >
                    {{ $t(`owner.status.${owner.status}`, owner.status || '') }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium" @click.stop>
                  <div class="flex items-center space-x-2">
                    <router-link
                      :to="{ name: 'owners-detail', params: { id: owner.id } }"
                      class="text-primary-600 hover:text-primary-900"
                      :title="$t('common.view')"
                    >
                      <EyeIcon class="h-4 w-4" />
                    </router-link>
                    <router-link
                      :to="{ name: 'owners-edit', params: { id: owner.id } }"
                      class="text-gray-600 hover:text-gray-900"
                      :title="$t('common.edit')"
                    >
                      <PencilIcon class="h-4 w-4" />
                    </router-link>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div v-if="totalPages > 1" class="px-6 py-4 border-t border-gray-200 flex items-center justify-between bg-gray-50">
          <div class="flex items-center space-x-2">
            <span class="text-sm font-medium text-gray-700">
              {{ $t('common.pageOf', { current: currentPage, total: totalPages }) }}
            </span>
          </div>

          <div class="flex items-center space-x-2">
            <button
              @click="goToPage(1)"
              :disabled="currentPage === 1"
              class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            >
              {{ $t('common.first') }}
            </button>
            <button
              @click="goToPage(currentPage - 1)"
              :disabled="currentPage === 1"
              class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            >
              <ChevronLeftIcon class="h-4 w-4" />
            </button>

            <!-- Page Numbers -->
            <div class="flex items-center space-x-1">
              <button
                v-for="page in visiblePages"
                :key="page"
                @click="goToPage(page)"
                :class="[
                  'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
                  page === currentPage
                    ? 'bg-primary-600 text-white shadow-sm'
                    : 'border border-gray-300 bg-white text-gray-700 shadow-sm hover:bg-gray-100'
                ]"
              >
                {{ page }}
              </button>
            </div>

            <button
              @click="goToPage(currentPage + 1)"
              :disabled="currentPage === totalPages"
              class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            >
              <ChevronRightIcon class="h-4 w-4" />
            </button>
            <button
              @click="goToPage(totalPages)"
              :disabled="currentPage === totalPages"
              class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            >
              {{ $t('common.last') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Import Wizard Modal -->
      <BulkImportWizard
        :is-open="showImportWizard"
        initial-type="owners"
        @update:is-open="showImportWizard = $event"
        @import-completed="handleImportSuccess"
      />

      <!-- Bulk Deactivate Modal -->
      <div v-if="showBulkDeactivateModal" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
        <div class="flex items-end justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" aria-hidden="true" @click="showBulkDeactivateModal = false"></div>
          <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

          <div class="relative inline-block px-4 pt-5 pb-4 overflow-hidden text-left align-bottom bg-white rounded-lg shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-2xl sm:w-full sm:p-6">
            <div class="sm:flex sm:items-start">
              <div class="mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-yellow-100 sm:mx-0 sm:h-10 sm:w-10">
                <ExclamationTriangleIcon class="w-6 h-6 text-yellow-600" aria-hidden="true" />
              </div>
              <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left w-full">
                <h3 class="text-lg font-medium leading-6 text-gray-900">
                  {{ $t('owner.deactivation.bulkTitle') }}
                </h3>
                <div class="mt-2">
                  <p class="text-sm text-gray-500">
                    {{ $t('owner.deactivation.bulkConfirmMessage', { count: selectedActiveOwners.length }) }}
                  </p>
                  <ul class="mt-3 max-h-40 overflow-y-auto space-y-1 text-sm text-gray-700">
                    <li v-for="owner in selectedActiveOwners" :key="owner.id" class="flex items-center">
                      <span class="w-2 h-2 bg-blue-500 rounded-full mr-2"></span>
                      {{ getOwnerDisplayName(owner) }}
                    </li>
                  </ul>
                  <div class="mt-4 bg-yellow-50 border border-yellow-200 rounded-md p-3">
                    <p class="text-sm text-yellow-800">{{ $t('owner.deactivation.consequences') }}</p>
                  </div>
                  <div class="mt-4">
                    <label class="block text-sm font-medium text-gray-700 mb-2">
                      {{ $t('owner.deactivation.reasonLabel') }}
                    </label>
                    <textarea
                      v-model="bulkDeactivationReason"
                      rows="2"
                      class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                      :placeholder="$t('owner.deactivation.reasonPlaceholder')"
                    ></textarea>
                  </div>
                </div>
              </div>
            </div>

            <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
              <button
                type="button"
                @click="handleBulkDeactivate"
                :disabled="isBulkProcessing"
                class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-yellow-600 text-base font-medium text-white hover:bg-yellow-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-yellow-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <span v-if="isBulkProcessing">{{ $t('common.processing') }}...</span>
                <span v-else>{{ $t('owner.deactivation.bulkConfirmButton', { count: selectedActiveOwners.length }) }}</span>
              </button>
              <button
                type="button"
                @click="showBulkDeactivateModal = false"
                :disabled="isBulkProcessing"
                class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:mt-0 sm:w-auto sm:text-sm sm:mr-3"
              >
                {{ $t('common.cancel') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Bulk Reactivate Modal -->
      <div v-if="showBulkReactivateModal" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
        <div class="flex items-end justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" aria-hidden="true" @click="showBulkReactivateModal = false"></div>
          <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

          <div class="relative inline-block px-4 pt-5 pb-4 overflow-hidden text-left align-bottom bg-white rounded-lg shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-2xl sm:w-full sm:p-6">
            <div class="sm:flex sm:items-start">
              <div class="mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-green-100 sm:mx-0 sm:h-10 sm:w-10">
                <CheckCircleIcon class="w-6 h-6 text-green-600" aria-hidden="true" />
              </div>
              <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left w-full">
                <h3 class="text-lg font-medium leading-6 text-gray-900">
                  {{ $t('owner.reactivation.title') }}
                </h3>
                <div class="mt-2">
                  <p class="text-sm text-gray-500">
                    {{ $t('owner.reactivation.confirmMessage', { name: selectedInactiveOwners.length + ' owner(s)' }) }}
                  </p>
                  <ul class="mt-3 max-h-40 overflow-y-auto space-y-1 text-sm text-gray-700">
                    <li v-for="owner in selectedInactiveOwners" :key="owner.id" class="flex items-center">
                      <span class="w-2 h-2 bg-green-500 rounded-full mr-2"></span>
                      {{ getOwnerDisplayName(owner) }}
                    </li>
                  </ul>
                </div>
              </div>
            </div>

            <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
              <button
                type="button"
                @click="handleBulkReactivate"
                :disabled="isBulkProcessing"
                class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-green-600 text-base font-medium text-white hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <span v-if="isBulkProcessing">{{ $t('common.processing') }}...</span>
                <span v-else>{{ $t('owner.reactivation.confirmButton') }}</span>
              </button>
              <button
                type="button"
                @click="showBulkReactivateModal = false"
                :disabled="isBulkProcessing"
                class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:mt-0 sm:w-auto sm:text-sm sm:mr-3"
              >
                {{ $t('common.cancel') }}
              </button>
            </div>
          </div>
        </div>
      </div>
      </div><!-- end v-show owners tab -->
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted, watch, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { withSalutation } from '@/utils/salutation'
import { useToast } from '@/composables/useToast'
import {
  UsersIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  UserIcon,
  BuildingOfficeIcon,
  UserGroupIcon,
  EyeIcon,
  PencilIcon,
  ArrowUpTrayIcon,
  ArrowDownTrayIcon,
  ArrowsRightLeftIcon,
  ChevronDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import { useOwnerStore, type OwnerType, type Owner } from '@/stores/owner'
import { useAuthStore } from '@/stores/auth'
import { ownerService } from '@/services/ownerService'
import BulkImportWizard from '@/features/import/components/BulkImportWizard.vue'
import OwnerGroupsTab from '@/features/owners/components/tabs/OwnerGroupsTab.vue'

const route = useRoute()
const activeTab = ref<'owners' | 'groups'>('owners')
const router = useRouter()
const toast = useToast()
const { t, te } = useI18n()

// Stores
const ownerStore = useOwnerStore()
const authStore = useAuthStore()

// Reactive data
const searchQuery = ref('')
const statusFilter = ref((route.query.status as string) || 'active')
const contactPersonFilter = ref('all')
const showImportWizard = ref(false)
const showBulkMenu = ref(false)
const bulkMenuRef = ref<HTMLElement | null>(null)

// Bulk deactivation/reactivation
const showBulkDeactivateModal = ref(false)
const showBulkReactivateModal = ref(false)
const bulkDeactivationReason = ref('')
const isBulkProcessing = ref(false)

// Pagination state
const currentPage = ref(1)
const itemsPerPage = ref(50)

// Selection state
const selectedOwners = ref<Set<string>>(new Set())

// Debounce timer
let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null

// Computed properties
const isLoading = computed(() => ownerStore.isLoading)
const owners = computed(() => ownerStore.owners)
const error = computed(() => ownerStore.error)

const filteredOwners = computed(() => {
  let result = owners.value

  // Apply status filter
  if (statusFilter.value !== 'all') {
    result = result.filter(owner => owner.status === statusFilter.value)
  }

  // Apply contact person filter
  if (contactPersonFilter.value === 'has') {
    result = result.filter(owner => owner.managerName && owner.managerName.trim() !== '')
  } else if (contactPersonFilter.value === 'none') {
    result = result.filter(owner => !owner.managerName || owner.managerName.trim() === '')
  }

  // Apply search query
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(owner =>
      matchesSearch(owner.firstName, query) ||
      matchesSearch(owner.lastName, query) ||
      matchesSearch(`${owner.firstName ?? ''} ${owner.lastName ?? ''}`, query) ||
      matchesSearch(owner.companyName, query) ||
      matchesSearch(owner.email, query) ||
      matchesSearch(owner.phone, query) ||
      matchesSearch(owner.managerName, query) ||
      matchesSearch(owner.ownerCode, query)
    )
  }

  // Sort alphabetically by last name
  result = result.slice().sort((a, b) => {
    const lastA = (a.lastName || '').toLowerCase()
    const lastB = (b.lastName || '').toLowerCase()
    if (lastA !== lastB) return lastA.localeCompare(lastB)
    const firstA = (a.firstName || '').toLowerCase()
    const firstB = (b.firstName || '').toLowerCase()
    return firstA.localeCompare(firstB)
  })

  return result
})

// Pagination computed
const totalPages = computed(() => Math.ceil(filteredOwners.value.length / itemsPerPage.value))

const paginatedOwners = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage.value
  const end = start + itemsPerPage.value
  return filteredOwners.value.slice(start, end)
})

const visiblePages = computed(() => {
  const pages: number[] = []
  const maxVisible = 5
  let start = Math.max(1, currentPage.value - Math.floor(maxVisible / 2))
  const end = Math.min(totalPages.value, start + maxVisible - 1)

  if (end - start + 1 < maxVisible) {
    start = Math.max(1, end - maxVisible + 1)
  }

  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  return pages
})

// Selection computed
const isAllSelected = computed(() =>
  paginatedOwners.value.length > 0 &&
  paginatedOwners.value.every(owner => selectedOwners.value.has(owner.id))
)

const isPartiallySelected = computed(() =>
  paginatedOwners.value.some(owner => selectedOwners.value.has(owner.id)) &&
  !isAllSelected.value
)

const totalOwners = computed(() => owners.value.length)
const activeOwners = computed(() => owners.value.filter(owner => owner.status === 'active').length)
const inactiveOwners = computed(() => owners.value.filter(owner => owner.status === 'inactive').length)
const individualOwners = computed(() => ownerStore.individualOwners.length)
const corporateOwners = computed(() => ownerStore.corporateOwners.length)
const jointTenancyOwners = computed(() =>
  owners.value.filter(owner => owner.ownerType === 'joint_tenancy').length
)

// Selected owners filtering
const selectedActiveOwners = computed(() =>
  owners.value.filter(owner => selectedOwners.value.has(owner.id) && owner.status === 'active')
)

const selectedInactiveOwners = computed(() =>
  owners.value.filter(owner => selectedOwners.value.has(owner.id) && owner.status === 'inactive')
)

// Helper functions for display
const nonIndividualTypes = ['corporate', 'company', 'trust', 'partnership', 'joint_tenancy']

function getOwnerDisplayName(owner: any) {
  if (nonIndividualTypes.includes(owner.ownerType)) {
    return owner.companyName || 'Company Name Not Available'
  } else {
    if (owner.firstName || owner.lastName) {
      return `${owner.firstName || ''} ${owner.lastName || ''}`.trim()
    }
    return 'Name Not Available'
  }
}

// Row name with the owner's title in front. A represented owner keeps its
// company name; its manager's title goes on the contact line instead.
function getOwnerTitledName(owner: any) {
  const name = getOwnerDisplayName(owner)
  return nonIndividualTypes.includes(owner.ownerType) ? name : withSalutation(owner.salutation, name, t)
}

function getOwnerInitials(owner: any) {
  if (nonIndividualTypes.includes(owner.ownerType)) {
    const companyName = owner.companyName || ''
    const words = companyName.split(' ')
    if (words.length >= 2) {
      return `${words[0][0] || ''}${words[1][0] || ''}`.toUpperCase()
    }
    return (companyName[0] || owner.email?.[0] || '?').toUpperCase()
  } else {
    const firstInitial = owner.firstName?.[0] || ''
    const lastInitial = owner.lastName?.[0] || ''
    if (firstInitial || lastInitial) {
      return `${firstInitial}${lastInitial}`.toUpperCase()
    }
    return (owner.email?.[0] || '?').toUpperCase()
  }
}

// Owner type badge styling — labels use i18n, classes are static
const ownerTypeBadgeClasses: Record<OwnerType, string> = {
  individual: 'bg-green-100 text-green-800',
  company: 'bg-blue-100 text-blue-800',
  trust: 'bg-purple-100 text-purple-800',
  partnership: 'bg-indigo-100 text-indigo-800',
  joint_tenancy: 'bg-orange-100 text-orange-800',
}

function getOwnerTypeLabel(ownerType: OwnerType): string {
  const key = `owner.ownerType.${ownerType}`
  return te(key) ? t(key) : ownerType
}

function getOwnerTypeBadgeClass(ownerType: OwnerType): string {
  return ownerTypeBadgeClasses[ownerType] || 'bg-gray-100 text-gray-800'
}

// Copy owner code to clipboard
async function copyOwnerCode(code: string) {
  try {
    await navigator.clipboard.writeText(code)
    toast.success(t('common.copiedToClipboard'))
  } catch (err) {
    console.error('Failed to copy:', err)
    toast.error(t('common.copyFailed'))
  }
}

// Navigation
function navigateToOwner(ownerId: string) {
  router.push({ name: 'owners-detail', params: { id: ownerId } })
}

// Pagination methods
function goToPage(page: number) {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

// Selection methods
function toggleOwnerSelection(ownerId: string) {
  if (selectedOwners.value.has(ownerId)) {
    selectedOwners.value.delete(ownerId)
  } else {
    selectedOwners.value.add(ownerId)
  }
  // Trigger reactivity
  selectedOwners.value = new Set(selectedOwners.value)
}

function toggleSelectAll() {
  if (isAllSelected.value) {
    // Deselect all on current page
    paginatedOwners.value.forEach(owner => {
      selectedOwners.value.delete(owner.id)
    })
  } else {
    // Select all on current page
    paginatedOwners.value.forEach(owner => {
      selectedOwners.value.add(owner.id)
    })
  }
  // Trigger reactivity
  selectedOwners.value = new Set(selectedOwners.value)
}

function clearSelection() {
  selectedOwners.value = new Set()
}

// Search debounce
function debouncedSearch() {
  if (searchDebounceTimer) {
    clearTimeout(searchDebounceTimer)
  }
  searchDebounceTimer = setTimeout(() => {
    currentPage.value = 1 // Reset to first page on search
  }, 300)
}

// Export functionality.
//
// CSV / Excel formats now hit the unified server-side endpoint
// (`GET /owners?format=csv`). Server-side is authoritative because the
// previous client-side composition only included whatever owners were on
// the current page — broken for any tenant with more than `page_size`
// owners. The server walks the full filtered set and carries the
// `legacy_owner_id` column needed by the legacy-migration bundle.
//
// JSON kept client-side for now (no JSON endpoint variant; same shape as
// the list response, and operators rarely use JSON exports).
async function exportOwners(format: 'csv' | 'json' | 'excel') {
  const timestamp = new Date().toISOString().split('T')[0]
  const filename = `owners_export_${timestamp}`

  if (format === 'csv' || format === 'excel') {
    try {
      const blob = await ownerService.exportOwnersCSV({
        // The server applies the same filter set as the JSON list.
        // searchQuery isn't currently wired through the JSON list either
        // (it's a client-side filter), so we don't pass it here — keeping
        // parity with what the JSON tab returns.
      })
      downloadBlob(blob, `${filename}.csv`)
    } catch (err) {
      toast.error(t('owner.exportFailed', 'Failed to export owners'))
      console.error('[owners] CSV export failed:', err)
    }
    return
  }

  // JSON branch — kept client-side for now (no server JSON variant).
  const dataToExport = filteredOwners.value.map(owner => ({
    owner_id: owner.id,
    owner_code: owner.ownerCode || '',
    email: owner.email,
    first_name: owner.firstName || '',
    last_name: owner.lastName || '',
    owner_type: owner.ownerType,
    company_name: owner.companyName || '',
    manager_name: owner.managerName || '',
    phone: owner.phone || '',
    secondary_phone: owner.secondaryPhone || '',
    status: owner.status,
    properties_count: owner.properties_count || owner.propertiesCount || 0,
    created_at: owner.createdAt,
    updated_at: owner.updatedAt
  }))
  exportAsJSON(dataToExport, filename)
}

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}

function exportSelected(format: 'csv' | 'json' | 'excel') {
  const selectedData = owners.value
    .filter(owner => selectedOwners.value.has(owner.id))
    .map(owner => ({
      owner_id: owner.id,
      owner_code: owner.ownerCode || '',
      email: owner.email,
      first_name: owner.firstName || '',
      last_name: owner.lastName || '',
      owner_type: owner.ownerType,
      company_name: owner.companyName || '',
      manager_name: owner.managerName || '',
      phone: owner.phone || '',
      secondary_phone: owner.secondaryPhone || '',
      status: owner.status,
      properties_count: owner.properties_count || owner.propertiesCount || 0,
      created_at: owner.createdAt,
      updated_at: owner.updatedAt
    }))

  const timestamp = new Date().toISOString().split('T')[0]
  const filename = `owners_selected_${timestamp}`

  if (format === 'csv') {
    exportAsCSV(selectedData, filename)
  } else if (format === 'json') {
    exportAsJSON(selectedData, filename)
  } else if (format === 'excel') {
    exportAsCSV(selectedData, filename)
  }
}

function exportAsCSV(data: any[], filename: string) {
  if (data.length === 0) {
    alert('No data to export')
    return
  }

  const headers = Object.keys(data[0])
  const csvContent = [
    headers.join(','),
    ...data.map(row =>
      headers.map(header => {
        const value = row[header]
        if (typeof value === 'string' && (value.includes(',') || value.includes('"'))) {
          return `"${value.replace(/"/g, '""')}"`
        }
        return value ?? ''
      }).join(',')
    )
  ].join('\n')

  downloadFile(csvContent, `${filename}.csv`, 'text/csv')
}

function exportAsJSON(data: any[], filename: string) {
  const jsonContent = JSON.stringify(data, null, 2)
  downloadFile(jsonContent, `${filename}.json`, 'application/json')
}

function downloadFile(content: string, filename: string, mimeType: string) {
  const blob = new Blob([content], { type: mimeType })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
}

// Close dropdown when clicking outside
function handleClickOutside(event: MouseEvent) {
  if (bulkMenuRef.value && !bulkMenuRef.value.contains(event.target as Node)) {
    showBulkMenu.value = false
  }
}

// Bulk action handlers
async function handleBulkDeactivate() {
  if (selectedActiveOwners.value.length === 0) return

  isBulkProcessing.value = true

  try {
    const ownerIds = selectedActiveOwners.value.map(o => o.id)
    const result = await ownerStore.bulkDeactivateOwners(
      ownerIds,
      bulkDeactivationReason.value || undefined
    )

    if (result.success) {
      toast.success(t('owner.messages.bulkDeactivateSuccess', { count: result.count }))
      showBulkDeactivateModal.value = false
      bulkDeactivationReason.value = ''
      clearSelection()
    }
  } catch (error) {
    console.error('Failed to bulk deactivate owners:', error)
    toast.error(t('common.error') || 'Failed to deactivate owners')
  } finally {
    isBulkProcessing.value = false
  }
}

async function handleBulkReactivate() {
  if (selectedInactiveOwners.value.length === 0) return

  isBulkProcessing.value = true

  try {
    const ownerIds = selectedInactiveOwners.value.map(o => o.id)
    const result = await ownerStore.bulkReactivateOwners(ownerIds)

    if (result.success) {
      toast.success(t('owner.messages.bulkReactivateSuccess', { count: result.count }))
      showBulkReactivateModal.value = false
      clearSelection()
    }
  } catch (error) {
    console.error('Failed to bulk reactivate owners:', error)
    toast.error(t('common.error') || 'Failed to reactivate owners')
  } finally {
    isBulkProcessing.value = false
  }
}

// Methods
function handleImportSuccess() {
  showImportWizard.value = false
  loadOwners(true)
  console.log('Owner import completed successfully')
}

// Wait for auth to be initialized
async function waitForAuth(): Promise<boolean> {
  const maxWait = 3000
  const startTime = Date.now()

  while (!authStore.isInitialized && Date.now() - startTime < maxWait) {
    await new Promise(resolve => setTimeout(resolve, 50))
  }

  if (!authStore.isInitialized) {
    console.warn('OwnerListView: Auth initialization timeout')
    try {
      await authStore.initialize()
    } catch (error) {
      console.error('OwnerListView: Failed to initialize auth:', error)
      return false
    }
  }

  return authStore.isAuthenticated
}

// Fetch owners function
async function loadOwners(force = false) {
  console.log('OwnerListView: loadOwners called, force:', force, 'current count:', owners.value.length)

  const authReady = await waitForAuth()
  if (!authReady) {
    console.warn('OwnerListView: Auth not ready, skipping fetch')
    return
  }

  if (!force && owners.value.length > 0) {
    console.log('OwnerListView: Already have owners, skipping fetch')
    return
  }

  console.log('OwnerListView: Loading owners...')

  try {
    await ownerStore.fetchOwners()
    console.log('OwnerListView: Owners fetched, current count:', owners.value.length)
  } catch (error) {
    console.error('OwnerListView: Error fetching owners:', error)
  }
}

// Lifecycle
onMounted(async () => {
  console.log('OwnerListView: Component mounted, current owner count:', owners.value.length)
  document.addEventListener('click', handleClickOutside)
  await loadOwners()
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
  if (searchDebounceTimer) {
    clearTimeout(searchDebounceTimer)
  }
})

// Watch route to refresh when navigating back
watch(
  () => route.path,
  (newPath, oldPath) => {
    if (newPath === '/owners' && oldPath !== '/owners') {
      console.log('OwnerListView: Navigated back to /owners from', oldPath)
      loadOwners()
    }
  }
)

// Sync status filter to URL query so it persists across navigations
watch(statusFilter, (val) => {
  const query = { ...route.query }
  if (val && val !== 'active') {
    query.status = val
  } else {
    delete query.status
  }
  router.replace({ query })
})

// Reset page when filters change
watch(filteredOwners, () => {
  if (currentPage.value > totalPages.value && totalPages.value > 0) {
    currentPage.value = totalPages.value
  }
})
</script>
