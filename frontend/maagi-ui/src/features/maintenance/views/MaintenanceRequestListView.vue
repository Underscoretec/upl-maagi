<template>
  <div class="maintenance-request-list min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="py-4">
          <div class="flex items-center justify-between">
            <div>
              <h1 class="text-2xl font-bold text-gray-900">
                {{ $t('maintenance.agency.list.title') }}
              </h1>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('maintenance.agency.list.subtitle') }}
              </p>
            </div>
            <div class="flex items-center space-x-3">
              <!-- Filter Toggle -->
              <button
                @click="showFilters = !showFilters"
                class="inline-flex items-center px-3 py-2 border shadow-sm text-sm font-medium rounded-md focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
                :class="hasActiveFilters ? 'border-blue-500 text-blue-700 bg-blue-50' : 'border-gray-300 text-gray-700 bg-white hover:bg-gray-50'"
              >
                <FunnelIcon class="h-4 w-4 mr-2" />
                {{ $t('maintenance.agency.list.filters.title') }}
                <span
                  v-if="hasActiveFilters"
                  class="ml-2 bg-blue-600 text-white text-xs font-bold px-1.5 py-0.5 rounded-full"
                >
                  !
                </span>
              </button>

              <!-- Refresh -->
              <button
                @click="refreshData"
                :disabled="loading"
                class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
              >
                <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loading }" />
              </button>

              <!-- Create Request -->
              <router-link
                :to="{ name: 'agency-maintenance-request-create' }"
                class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                <PlusIcon class="h-4 w-4 mr-2" />
                {{ $t('maintenance.agency.dashboard.quickActions.createRequest') }}
              </router-link>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Filter Panel -->
    <div
      v-if="showFilters"
      class="bg-white border-b border-gray-200 shadow-sm"
    >
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <!-- Status Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('maintenance.agency.list.filters.status') }}
            </label>
            <select
              v-model="localFilters.status"
              multiple
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            >
              <option value="submitted">{{ $t('maintenance.agency.status.submitted') }}</option>
              <option value="reviewing">{{ $t('maintenance.agency.status.reviewing') }}</option>
              <option value="assessing">{{ $t('maintenance.agency.status.assessing') }}</option>
              <option value="approved">{{ $t('maintenance.agency.status.approved') }}</option>
              <option value="rejected">{{ $t('maintenance.agency.status.rejected') }}</option>
              <option value="assigned">{{ $t('maintenance.agency.status.assigned') }}</option>
              <option value="scheduled">{{ $t('maintenance.agency.status.scheduled') }}</option>
              <option value="in_progress">{{ $t('maintenance.agency.status.in_progress') }}</option>
              <option value="on_hold">{{ $t('maintenance.agency.status.on_hold') }}</option>
              <option value="completed">{{ $t('maintenance.agency.status.completed') }}</option>
              <option value="follow_up">{{ $t('maintenance.agency.status.follow_up') }}</option>
              <option value="cancelled">{{ $t('maintenance.agency.status.cancelled') }}</option>
            </select>
          </div>

          <!-- Category Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('maintenance.agency.list.filters.category') }}
            </label>
            <select
              v-model="localFilters.category"
              multiple
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            >
              <option value="plumbing">{{ $t('maintenance.plumbing') }}</option>
              <option value="electrical">{{ $t('maintenance.electrical') }}</option>
              <option value="hvac">{{ $t('maintenance.hvac') }}</option>
              <option value="appliance">{{ $t('maintenance.appliance') }}</option>
              <option value="carpentry">{{ $t('maintenance.carpentry') }}</option>
              <option value="painting">{{ $t('maintenance.painting') }}</option>
              <option value="security">{{ $t('maintenance.security') }}</option>
              <option value="general">{{ $t('maintenance.general') }}</option>
            </select>
          </div>

          <!-- Priority Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('maintenance.agency.list.filters.priority') }}
            </label>
            <select
              v-model="localFilters.priority"
              multiple
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            >
              <option value="urgent">{{ $t('maintenance.urgent') }}</option>
              <option value="high">{{ $t('maintenance.high') }}</option>
              <option value="medium">{{ $t('maintenance.medium') }}</option>
              <option value="low">{{ $t('maintenance.low') }}</option>
            </select>
          </div>

          <!-- Search -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('common.search') }}
            </label>
            <div class="relative">
              <MagnifyingGlassIcon class="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-gray-400" />
              <input
                v-model="localFilters.search"
                type="text"
                :placeholder="$t('maintenance.agency.list.filters.search')"
                class="block w-full pl-10 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              />
            </div>
          </div>
        </div>

        <!-- Filter Toggles -->
        <div class="mt-4 flex flex-wrap items-center gap-4">
          <label class="inline-flex items-center">
            <input
              v-model="localFilters.isEmergency"
              type="checkbox"
              class="rounded border-gray-300 text-red-600 focus:ring-red-500"
            />
            <span class="ml-2 text-sm text-gray-700">
              {{ $t('maintenance.agency.list.filters.emergencyOnly') }}
            </span>
          </label>
          <label class="inline-flex items-center">
            <input
              v-model="localFilters.isOverdue"
              type="checkbox"
              class="rounded border-gray-300 text-yellow-600 focus:ring-yellow-500"
            />
            <span class="ml-2 text-sm text-gray-700">
              {{ $t('maintenance.agency.list.filters.overdueOnly') }}
            </span>
          </label>
          <label class="inline-flex items-center">
            <input
              v-model="localFilters.isUnassigned"
              type="checkbox"
              class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
            />
            <span class="ml-2 text-sm text-gray-700">
              {{ $t('maintenance.agency.list.filters.unassignedOnly') }}
            </span>
          </label>
        </div>

        <!-- Filter Actions -->
        <div class="mt-4 flex items-center justify-end space-x-3">
          <button
            @click="clearFilters"
            class="text-sm text-gray-600 hover:text-gray-900"
          >
            {{ $t('maintenance.agency.list.filters.clear') }}
          </button>
          <button
            @click="applyFilters"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            {{ $t('maintenance.agency.list.filters.apply') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <!-- Summary Bar -->
      <div class="mb-4 flex items-center justify-between">
        <p class="text-sm text-gray-600">
          {{ $t('common.showing') }}
          <span class="font-medium">{{ requests.length }}</span>
          {{ $t('common.of') }}
          <span class="font-medium">{{ pagination.total }}</span>
          {{ $t('maintenance.requests') }}
        </p>
        <div class="flex items-center space-x-4">
          <!-- Group by -->
          <div class="flex items-center space-x-2">
            <label class="text-sm text-gray-600 whitespace-nowrap">
              {{ $t('maintenance.agency.list.views.groupBy') }}
            </label>
            <select
              v-model="groupBy"
              class="rounded-md border-gray-300 text-sm focus:border-blue-500 focus:ring-blue-500"
            >
              <option value="none">{{ $t('maintenance.agency.list.views.groupByNone') }}</option>
              <option value="property">{{ $t('maintenance.agency.list.views.groupByProperty') }}</option>
              <option value="renter">{{ $t('maintenance.agency.list.views.groupByRenter') }}</option>
            </select>
          </div>
          <!-- Sort -->
          <select
            v-model="sortBy"
            @change="handleSort"
            class="rounded-md border-gray-300 text-sm focus:border-blue-500 focus:ring-blue-500"
          >
            <option value="reportedDate">{{ $t('maintenance.agency.list.columns.reportedDate') }}</option>
            <option value="priority">{{ $t('maintenance.priority') }}</option>
            <option value="status">{{ $t('maintenance.agency.list.columns.status') }}</option>
          </select>
          <button
            @click="toggleSortOrder"
            class="p-2 text-gray-500 hover:text-gray-700"
          >
            <BarsArrowDownIcon v-if="sortOrder === 'desc'" class="h-5 w-5" />
            <BarsArrowUpIcon v-else class="h-5 w-5" />
          </button>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading && !requests.length" class="flex items-center justify-center py-12">
        <div class="flex items-center space-x-2">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600"></div>
          <span class="text-gray-600">{{ $t('common.loading') }}</span>
        </div>
      </div>

      <!-- Empty State -->
      <div
        v-else-if="!requests.length"
        class="bg-white rounded-lg shadow-sm border border-gray-200 p-12 text-center"
      >
        <InboxIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-4 text-lg font-medium text-gray-900">
          {{ hasActiveFilters ? $t('maintenance.agency.list.emptyFiltered') : $t('maintenance.agency.list.empty') }}
        </h3>
        <p class="mt-2 text-sm text-gray-500">
          {{ hasActiveFilters ? 'Try adjusting your filters' : 'No maintenance requests have been submitted yet.' }}
        </p>
        <div v-if="hasActiveFilters" class="mt-4">
          <button
            @click="clearFilters"
            class="text-sm text-blue-600 hover:text-blue-800"
          >
            {{ $t('maintenance.agency.list.filters.clear') }}
          </button>
        </div>
      </div>

      <!-- Request List -->
      <div v-else>

        <!-- Grouped View -->
        <template v-if="groupBy !== 'none'">
          <div
            v-for="group in groupedRequests"
            :key="group.key"
            class="mb-4 bg-white shadow-sm rounded-lg overflow-x-auto"
          >
            <!-- Group Header -->
            <button
              class="w-full flex items-center justify-between px-6 py-3 bg-gray-50 border-b border-gray-200 text-left hover:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-inset focus:ring-blue-500"
              :aria-expanded="!collapsedGroups.has(group.key)"
              @click="toggleGroup(group.key)"
            >
              <span class="text-sm font-semibold text-gray-700">{{ group.label }}</span>
              <div class="flex items-center space-x-3">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                  {{ group.requests.length }}
                </span>
                <ChevronDownIcon
                  class="h-4 w-4 text-gray-400 transition-transform duration-150"
                  :class="{ 'rotate-180': !collapsedGroups.has(group.key) }"
                />
              </div>
            </button>

            <!-- Group Rows -->
            <table v-if="!collapsedGroups.has(group.key)" class="min-w-full divide-y divide-gray-200">
              <thead class="bg-white">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('maintenance.agency.list.columns.property') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('maintenance.agency.list.columns.title') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('maintenance.agency.list.columns.category') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('maintenance.agency.list.columns.priority') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('maintenance.agency.list.columns.status') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('maintenance.agency.list.columns.reportedDate') }}
                  </th>
                  <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('maintenance.agency.list.columns.actions') }}
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr
                  v-for="request in group.requests"
                  :key="request.id"
                  class="hover:bg-gray-50 cursor-pointer"
                  @click="viewRequest(request.id)"
                >
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">{{ request.propertyName }}</div>
                    <div class="text-xs text-gray-500">{{ request.unitNumber ? `Unit ${request.unitNumber}` : request.propertyAddress }}</div>
                  </td>
                  <td class="px-6 py-4">
                    <div class="text-sm text-gray-900 truncate max-w-xs">{{ request.title }}</div>
                    <div v-if="request.tenantName" class="text-xs text-gray-500">{{ titledName(request.tenantName, request.tenantSalutation, $t) }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800 capitalize">
                      {{ $t(`maintenance.${request.category}`) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                      :class="getPriorityClass(request.priority)"
                    >
                      {{ $t(`maintenance.${request.priority}`) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                      :class="getStatusClass(request.status)"
                    >
                      {{ $t(`maintenance.agency.status.${request.status}`) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {{ formatDate(request.reportedDate) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right">
                    <div class="flex items-center justify-end space-x-1">
                      <button
                        @click.stop="viewRequest(request.id)"
                        :title="$t('maintenance.agency.actions.view')"
                        class="p-1.5 rounded-md text-gray-400 hover:text-blue-600 hover:bg-blue-50"
                      >
                        <EyeIcon class="h-4 w-4" />
                      </button>
                      <button
                        v-if="request.status === 'submitted'"
                        @click.stop="quickApprove(request)"
                        :title="$t('maintenance.agency.actions.approve')"
                        class="p-1.5 rounded-md text-gray-400 hover:text-green-600 hover:bg-green-50"
                      >
                        <CheckCircleIcon class="h-4 w-4" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>

        <!-- Flat (ungrouped) View -->
        <div v-else class="bg-white shadow-sm rounded-lg overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('maintenance.agency.list.columns.property') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('maintenance.agency.list.columns.title') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('maintenance.agency.list.columns.category') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('maintenance.agency.list.columns.priority') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('maintenance.agency.list.columns.status') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('maintenance.agency.list.columns.reportedDate') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('maintenance.agency.list.columns.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="request in requests"
              :key="request.id"
              class="hover:bg-gray-50 cursor-pointer"
              @click="viewRequest(request.id)"
            >
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm font-medium text-gray-900">{{ request.propertyName }}</div>
                <div class="text-xs text-gray-500">{{ request.unitNumber ? `Unit ${request.unitNumber}` : request.propertyAddress }}</div>
              </td>
              <td class="px-6 py-4">
                <div class="text-sm text-gray-900 truncate max-w-xs">{{ request.title }}</div>
                <div v-if="request.tenantName" class="text-xs text-gray-500">{{ titledName(request.tenantName, request.tenantSalutation, $t) }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800 capitalize">
                  {{ $t(`maintenance.${request.category}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getPriorityClass(request.priority)"
                >
                  {{ $t(`maintenance.${request.priority}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getStatusClass(request.status)"
                >
                  {{ $t(`maintenance.agency.status.${request.status}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ formatDate(request.reportedDate) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <div class="flex items-center justify-end space-x-1">
                  <button
                    @click.stop="viewRequest(request.id)"
                    :title="$t('maintenance.agency.actions.view')"
                    class="p-1.5 rounded-md text-gray-400 hover:text-blue-600 hover:bg-blue-50"
                  >
                    <EyeIcon class="h-4 w-4" />
                  </button>
                  <button
                    v-if="request.status === 'submitted'"
                    @click.stop="quickApprove(request)"
                    :title="$t('maintenance.agency.actions.approve')"
                    class="p-1.5 rounded-md text-gray-400 hover:text-green-600 hover:bg-green-50"
                  >
                    <CheckCircleIcon class="h-4 w-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Pagination -->
        <div class="bg-white px-4 py-3 border-t border-gray-200 sm:px-6">
          <div class="flex items-center justify-between">
            <!-- Mobile pagination -->
            <div class="flex-1 flex justify-between sm:hidden">
              <button
                @click="prevPage"
                :disabled="!pagination.hasPrev"
                class="relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
              >
                {{ $t('common.previous') }}
              </button>
              <button
                @click="nextPage"
                :disabled="!pagination.hasNext"
                class="ml-3 relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
              >
                {{ $t('common.next') }}
              </button>
            </div>
            <!-- Desktop pagination -->
            <div class="hidden sm:flex-1 sm:flex sm:items-center sm:justify-between">
              <div class="flex items-center space-x-4">
                <!-- Items per page selector -->
                <div class="flex items-center space-x-2">
                  <label class="text-sm text-gray-700">{{ $t('common.show') || 'Show' }}</label>
                  <select
                    v-model.number="pageSize"
                    @change="handlePageSizeChange"
                    class="rounded-md border-gray-300 text-sm focus:border-blue-500 focus:ring-blue-500"
                  >
                    <option :value="10">10</option>
                    <option :value="25">25</option>
                    <option :value="50">50</option>
                    <option :value="100">100</option>
                  </select>
                  <span class="text-sm text-gray-700">{{ $t('common.perPage') || 'per page' }}</span>
                </div>
                <!-- Items count display -->
                <p class="text-sm text-gray-700">
                  {{ $t('common.showing') || 'Showing' }}
                  <span class="font-medium">{{ paginationStart }}</span>
                  {{ $t('common.to') || 'to' }}
                  <span class="font-medium">{{ paginationEnd }}</span>
                  {{ $t('common.of') }}
                  <span class="font-medium">{{ pagination.total }}</span>
                  {{ $t('common.results') || 'results' }}
                </p>
              </div>
              <div>
                <nav class="relative z-0 inline-flex rounded-md shadow-sm -space-x-px" aria-label="Pagination">
                  <!-- First page button -->
                  <button
                    @click="goToPage(1)"
                    :disabled="pagination.page === 1"
                    class="relative inline-flex items-center px-2 py-2 rounded-l-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                    :title="$t('common.pagination.first') || 'First'"
                  >
                    <ChevronDoubleLeftIcon class="h-5 w-5" />
                  </button>
                  <!-- Previous button -->
                  <button
                    @click="prevPage"
                    :disabled="!pagination.hasPrev"
                    class="relative inline-flex items-center px-2 py-2 border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <ChevronLeftIcon class="h-5 w-5" />
                  </button>
                  <!-- Page numbers -->
                  <template v-for="pageNum in visiblePages" :key="pageNum">
                    <span
                      v-if="pageNum === '...'"
                      class="relative inline-flex items-center px-4 py-2 border border-gray-300 bg-white text-sm font-medium text-gray-700"
                    >
                      ...
                    </span>
                    <button
                      v-else
                      @click="goToPage(pageNum as number)"
                      :class="[
                        'relative inline-flex items-center px-4 py-2 border text-sm font-medium',
                        pagination.page === pageNum
                          ? 'z-10 bg-blue-50 border-blue-500 text-blue-600'
                          : 'bg-white border-gray-300 text-gray-500 hover:bg-gray-50'
                      ]"
                    >
                      {{ pageNum }}
                    </button>
                  </template>
                  <!-- Next button -->
                  <button
                    @click="nextPage"
                    :disabled="!pagination.hasNext"
                    class="relative inline-flex items-center px-2 py-2 border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <ChevronRightIcon class="h-5 w-5" />
                  </button>
                  <!-- Last page button -->
                  <button
                    @click="goToPage(pagination.totalPages)"
                    :disabled="pagination.page === pagination.totalPages"
                    class="relative inline-flex items-center px-2 py-2 rounded-r-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                    :title="$t('common.pagination.last') || 'Last'"
                  >
                    <ChevronDoubleRightIcon class="h-5 w-5" />
                  </button>
                </nav>
              </div>
            </div>
          </div>
        </div>
      </div><!-- end flat view -->
      </div><!-- end v-else (has requests) -->
    </div><!-- end main content -->

    <!-- Approve Modal -->
    <ApproveRejectModal
      v-model="showApproveModal"
      mode="approve"
      :request-id="approveTargetId"
      :loading="actionLoading"
      @approve="handleQuickApprove"
    />
  </div><!-- end root -->
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { useSSE } from '@/composables/useSSE'
import {
  PlusIcon,
  ArrowPathIcon,
  FunnelIcon,
  MagnifyingGlassIcon,
  InboxIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronDoubleLeftIcon,
  ChevronDoubleRightIcon,
  ChevronDownIcon,
  BarsArrowDownIcon,
  BarsArrowUpIcon,
  EyeIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import { useMaintenanceAgency } from '../composables/useMaintenanceAgency'
import { ApproveRejectModal } from '../components'
import type { AgencyMaintenanceFilters, ApproveRequestPayload, MaintenanceRequest } from '../types/maintenance'

const router = useRouter()
const route = useRoute()

// Composable
const {
  requests,
  pagination,
  loading,
  actionLoading,
  hasActiveFilters,
  fetchRequests,
  setFilters,
  resetFilters,
  setPage,
  setPageSize: setComposablePageSize,
  setSorting,
  approveRequest,
  resumePolling,
  pausePolling,
  debouncedSearch
} = useMaintenanceAgency()

// Modal state
const showApproveModal = ref(false)
const approveTargetId = ref('')

// Local state
const showFilters = ref(false)
const sortBy = ref<'reportedDate' | 'priority' | 'status'>('reportedDate')
const sortOrder = ref<'asc' | 'desc'>('desc')
const pageSize = ref(10)
const groupBy = ref<'none' | 'property' | 'renter'>('none')
const collapsedGroups = ref<Set<string>>(new Set())

// Computed properties for pagination
const paginationStart = computed(() => {
  if (pagination.value.total === 0) return 0
  return (pagination.value.page - 1) * pagination.value.limit + 1
})

const paginationEnd = computed(() => {
  return Math.min(pagination.value.page * pagination.value.limit, pagination.value.total)
})

const visiblePages = computed(() => {
  const totalPages = pagination.value.totalPages
  const currentPage = pagination.value.page
  const pages: (number | string)[] = []

  if (totalPages <= 7) {
    // Show all pages if 7 or fewer
    for (let i = 1; i <= totalPages; i++) {
      pages.push(i)
    }
  } else {
    // Always show first page
    pages.push(1)

    if (currentPage > 3) {
      pages.push('...')
    }

    // Show pages around current
    const start = Math.max(2, currentPage - 1)
    const end = Math.min(totalPages - 1, currentPage + 1)

    for (let i = start; i <= end; i++) {
      pages.push(i)
    }

    if (currentPage < totalPages - 2) {
      pages.push('...')
    }

    // Always show last page
    if (totalPages > 1) {
      pages.push(totalPages)
    }
  }

  return pages
})

interface RequestGroup {
  key: string
  label: string
  requests: typeof requests.value
}

const groupedRequests = computed((): RequestGroup[] => {
  if (groupBy.value === 'none') return []

  const groups = new Map<string, RequestGroup>()

  for (const request of requests.value) {
    let key: string
    let label: string

    if (groupBy.value === 'property') {
      key = request.propertyName || 'unknown'
      label = request.propertyName || 'Unknown Property'
    } else {
      // renter
      key = request.tenantName || 'unassigned'
      label = request.tenantName || 'No Renter'
    }

    if (!groups.has(key)) {
      groups.set(key, { key, label, requests: [] })
    }
    groups.get(key)!.requests.push(request)
  }

  return Array.from(groups.values()).sort((a, b) => a.label.localeCompare(b.label))
})

function toggleGroup(key: string) {
  if (collapsedGroups.value.has(key)) {
    collapsedGroups.value.delete(key)
  } else {
    collapsedGroups.value.add(key)
  }
}

const localFilters = reactive<Partial<AgencyMaintenanceFilters>>({
  status: [],
  category: [],
  priority: [],
  search: '',
  isEmergency: false,
  isOverdue: false,
  isUnassigned: false
})

// Initialize from URL query params
// Live: a new or updated maintenance request (e.g. a renter submitting from the portal) arrives over
// SSE (/api/v1/realtime/sse/maintenance, event maintenance_update); refetch, debounced.
let sseRefetchTimer: ReturnType<typeof setTimeout> | null = null
useSSE({
  endpoint: 'maintenance',
  events: ['maintenance_update'],
  onEvent: () => {
    if (sseRefetchTimer) clearTimeout(sseRefetchTimer)
    sseRefetchTimer = setTimeout(() => { void fetchRequests() }, 800)
  },
})
onUnmounted(() => {
  if (sseRefetchTimer) clearTimeout(sseRefetchTimer)
})

onMounted(async () => {
  parseQueryParams()
  applyFilters() // Apply parsed filters to composable state
  await fetchRequests()
  resumePolling()
})

onUnmounted(() => {
  pausePolling()
})

// Watch for route changes
watch(() => route.query, () => {
  parseQueryParams()
  applyFilters() // Apply parsed filters to composable state
  fetchRequests()
}, { deep: true })

// Watch for search input changes with debounce
watch(() => localFilters.search, (newSearch) => {
  if (newSearch !== undefined) {
    debouncedSearch(newSearch)
  }
})

// Methods
function parseQueryParams() {
  const query = route.query

  // Helper to parse comma-separated or array query params
  const parseArrayParam = (param: string | string[] | undefined): string[] => {
    if (!param) return []
    if (Array.isArray(param)) return param.flatMap(p => p.split(','))
    return param.split(',').filter(s => s.trim())
  }

  if (query.status) {
    localFilters.status = parseArrayParam(query.status as string | string[])
  }
  if (query.category) {
    localFilters.category = parseArrayParam(query.category as string | string[])
  }
  if (query.priority) {
    localFilters.priority = parseArrayParam(query.priority as string | string[])
  }
  if (query.urgency === 'emergency') {
    localFilters.isEmergency = true
  }
  if (query.isOverdue === 'true') {
    localFilters.isOverdue = true
  }
  if (query.search) {
    localFilters.search = query.search as string
  }
}

function applyFilters() {
  setFilters({
    status: localFilters.status?.length ? localFilters.status as any : undefined,
    category: localFilters.category?.length ? localFilters.category as any : undefined,
    priority: localFilters.priority?.length ? localFilters.priority as any : undefined,
    search: localFilters.search || undefined,
    isEmergency: localFilters.isEmergency || undefined,
    isOverdue: localFilters.isOverdue || undefined,
    isUnassigned: localFilters.isUnassigned || undefined
  })
}

function clearFilters() {
  localFilters.status = []
  localFilters.category = []
  localFilters.priority = []
  localFilters.search = ''
  localFilters.isEmergency = false
  localFilters.isOverdue = false
  localFilters.isUnassigned = false
  resetFilters()
}

async function refreshData() {
  await fetchRequests()
}

function viewRequest(id: string) {
  router.push(`/agency/maintenance/requests/${id}`)
}

function quickApprove(request: { id: string; title: string }) {
  approveTargetId.value = request.id
  showApproveModal.value = true
}

async function handleQuickApprove(payload: ApproveRequestPayload) {
  const result = await approveRequest(payload)
  if (result) {
    showApproveModal.value = false
    approveTargetId.value = ''
  }
}

function handleSort() {
  setSorting(sortBy.value, sortOrder.value)
}

function toggleSortOrder() {
  sortOrder.value = sortOrder.value === 'desc' ? 'asc' : 'desc'
  handleSort()
}

function prevPage() {
  if (pagination.value.hasPrev) {
    setPage(pagination.value.page - 1)
  }
}

function nextPage() {
  if (pagination.value.hasNext) {
    setPage(pagination.value.page + 1)
  }
}

function goToPage(page: number) {
  if (page >= 1 && page <= pagination.value.totalPages) {
    setPage(page)
  }
}

function handlePageSizeChange() {
  setComposablePageSize(pageSize.value)
}

function formatDate(dateString: string | undefined | null): string {
  return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}

function getPriorityClass(priority: string): string {
  const classes: Record<string, string> = {
    urgent: 'bg-red-100 text-red-800',
    high: 'bg-orange-100 text-orange-800',
    medium: 'bg-yellow-100 text-yellow-800',
    low: 'bg-green-100 text-green-800'
  }
  return classes[priority] || 'bg-gray-100 text-gray-800'
}

function getStatusClass(status: string): string {
  const classes: Record<string, string> = {
    submitted: 'bg-blue-100 text-blue-800',
    reviewing: 'bg-indigo-100 text-indigo-800',
    assessing: 'bg-purple-100 text-purple-800',
    approved: 'bg-primary-100 text-primary-800',
    rejected: 'bg-red-100 text-red-800',
    assigned: 'bg-violet-100 text-violet-800',
    scheduled: 'bg-cyan-100 text-cyan-800',
    in_progress: 'bg-yellow-100 text-yellow-800',
    on_hold: 'bg-gray-100 text-gray-600',
    completed: 'bg-green-100 text-green-800',
    follow_up: 'bg-orange-100 text-orange-800',
    cancelled: 'bg-red-100 text-red-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}
</script>
