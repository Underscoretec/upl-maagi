<template>
  <div class="min-h-screen bg-gray-50">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Header -->
      <div class="mb-8">
        <h1 class="text-3xl font-bold text-gray-900">{{ $t('owner.financial.statementOfAccount') }}</h1>
        <p class="mt-2 text-gray-600">{{ $t('navigation.statementsReportsDescription') }}</p>
      </div>

      <!-- Statement type tabs -->
      <div class="mb-6 border-b border-gray-200">
        <nav class="-mb-px flex gap-6" aria-label="Tabs">
          <button
            type="button"
            :class="[
              'whitespace-nowrap border-b-2 px-1 py-3 text-sm font-medium',
              activeTab === 'owner'
                ? 'border-blue-600 text-blue-600'
                : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'
            ]"
            :aria-selected="activeTab === 'owner'"
            role="tab"
            @click="activeTab = 'owner'"
          >
            {{ $t('financial.tabs.ownerStatements') }}
          </button>
          <button
            type="button"
            :class="[
              'whitespace-nowrap border-b-2 px-1 py-3 text-sm font-medium',
              activeTab === 'renter'
                ? 'border-blue-600 text-blue-600'
                : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'
            ]"
            :aria-selected="activeTab === 'renter'"
            role="tab"
            @click="activeTab = 'renter'"
          >
            {{ $t('financial.tabs.renterStatements') }}
          </button>
        </nav>
      </div>

      <template v-if="activeTab === 'owner'">
      <!-- Owner Selector -->
      <div class="card p-6 mb-6 overflow-visible">
        <label class="block text-sm font-medium text-gray-700 mb-2">
          {{ $t('financial.dashboard.selectOwner') }}
        </label>
        <div class="flex items-center gap-4">
          <div class="relative flex-1 max-w-md">
            <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400" />
            <input
              v-model="ownerSearch"
              type="text"
              :placeholder="$t('financial.dashboard.searchOwnerPlaceholder')"
              class="block w-full pl-10 pr-3 py-2 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              @input="debouncedSearchOwners"
            />
          </div>
          <button
            v-if="selectedOwner"
            @click="clearOwner"
            class="text-sm text-gray-500 hover:text-gray-700"
          >
            {{ $t('common.clearFilters') }}
          </button>
        </div>

        <!-- Owner dropdown results -->
        <div v-if="showOwnerDropdown && ownerResults.length > 0" class="relative mt-1 max-w-md">
          <div class="absolute z-50 w-full bg-white border border-gray-200 rounded-md shadow-lg max-h-60 overflow-y-auto">
            <button
              v-for="owner in ownerResults"
              :key="owner.id"
              class="w-full text-left px-4 py-3 hover:bg-gray-50 border-b border-gray-100 last:border-b-0"
              @click="selectOwner(owner)"
            >
              <div class="flex items-center gap-2">
                <span class="text-sm font-medium text-gray-900">{{ owner.name }}</span>
                <span v-if="owner.ownerCode" class="text-xs font-mono text-gray-400">{{ owner.ownerCode }}</span>
              </div>
              <div class="text-xs text-gray-500">{{ owner.email || owner.phone || '' }}</div>
            </button>
          </div>
        </div>

        <!-- Selected owner badge -->
        <div v-if="selectedOwner" class="mt-3 flex items-center gap-2">
          <span class="inline-flex items-center gap-1 px-3 py-1 rounded-full text-sm font-medium bg-blue-100 text-blue-800">
            <UserIcon class="h-4 w-4" />
            {{ displayOwnerName }}
            <span v-if="selectedOwner.ownerCode" class="font-mono text-xs text-blue-600">({{ selectedOwner.ownerCode }})</span>
          </span>
        </div>
      </div>

      <!-- No owner selected state -->
      <div v-if="!selectedOwner" class="card p-6">
        <div class="text-center py-12">
          <UserGroupIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('financial.dashboard.selectOwnerPrompt') }}</h3>
          <p class="mt-2 text-gray-500">{{ $t('financial.dashboard.selectOwnerDescription') }}</p>
        </div>
      </div>

      <!-- Loading -->
      <div v-else-if="statementsLoading" class="card p-6">
        <div class="flex justify-center items-center py-12">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
        </div>
      </div>

      <!-- Error (only for load-level errors) -->
      <div v-else-if="error" class="card p-6">
        <div class="text-center py-12">
          <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('common.error') }}</h3>
          <p class="mt-2 text-gray-500">{{ error }}</p>
          <div class="mt-6">
            <button @click="loadStatements" class="btn-primary">{{ $t('common.retry') }}</button>
          </div>
        </div>
      </div>

      <!-- Owner selected - show content -->
      <template v-else>
        <!-- Quick Actions -->
        <div class="card p-6 mb-6">
          <div class="flex justify-between items-center">
            <div>
              <h2 class="text-lg font-medium text-gray-900">{{ $t('owner.financial.quickActions') }}</h2>
              <p class="mt-1 text-sm text-gray-500">{{ $t('owner.financial.manageStatements') }}</p>
            </div>
            <button
              @click="showGenerator = true"
              class="btn-primary inline-flex items-center"
            >
              <DocumentPlusIcon class="h-5 w-5 mr-2" />
              {{ $t('owner.financial.generateStatement') }}
            </button>
          </div>
        </div>

        <!-- Filters -->
        <div class="card p-6 mb-6">
          <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('owner.financial.statementType') }}
              </label>
              <select
                v-model="filters.statement_type"
                @change="loadStatements"
                class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
              >
                <option value="">{{ $t('common.all') }}</option>
                <option value="monthly">{{ $t('owner.financial.monthly') }}</option>
                <option value="quarterly">{{ $t('owner.financial.quarterly') }}</option>
                <option value="annual">{{ $t('owner.financial.annual') }}</option>
              </select>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('common.status') }}
              </label>
              <select
                v-model="filters.status"
                @change="loadStatements"
                class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
              >
                <option value="">{{ $t('common.all') }}</option>
                <option value="draft">{{ $t('owner.financial.draft') }}</option>
                <option value="finalized">{{ $t('owner.financial.finalized') }}</option>
                <option value="sent">{{ $t('owner.financial.sent') }}</option>
                <option value="paid">{{ $t('owner.financial.paid') }}</option>
              </select>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('owner.financial.startDate') }}
              </label>
              <div class="flex gap-2">
                <select
                  v-model="filters.period_start_month"
                  @change="onPeriodFilterChange"
                  class="flex-1 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm"
                >
                  <option value="">{{ $t('common.month') || 'Month' }}</option>
                  <option v-for="m in 12" :key="m" :value="m">{{ monthLabel(m) }}</option>
                </select>
                <select
                  v-model="filters.period_start_year"
                  @change="onPeriodFilterChange"
                  class="w-24 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm"
                >
                  <option value="">{{ $t('common.year') || 'Year' }}</option>
                  <option v-for="y in yearOptions" :key="y" :value="y">{{ y }}</option>
                </select>
              </div>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('owner.financial.endDate') }}
              </label>
              <div class="flex gap-2">
                <select
                  v-model="filters.period_end_month"
                  @change="onPeriodFilterChange"
                  class="flex-1 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm"
                >
                  <option value="">{{ $t('common.month') || 'Month' }}</option>
                  <option v-for="m in 12" :key="m" :value="m">{{ monthLabel(m) }}</option>
                </select>
                <select
                  v-model="filters.period_end_year"
                  @change="onPeriodFilterChange"
                  class="w-24 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm"
                >
                  <option value="">{{ $t('common.year') || 'Year' }}</option>
                  <option v-for="y in yearOptions" :key="y" :value="y">{{ y }}</option>
                </select>
              </div>
            </div>
          </div>

          <div v-if="hasActiveFilters" class="mt-4">
            <button
              @click="clearFilters"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ $t('common.clearFilters') }}
            </button>
          </div>
        </div>

        <!-- Statements Table -->
        <div class="card overflow-hidden">
          <div v-if="statements.length === 0" class="text-center py-12">
            <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('owner.financial.noStatements') }}</h3>
            <p class="mt-2 text-gray-500">{{ $t('owner.financial.noStatementsDescription') }}</p>
          </div>

          <div v-else>
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('owner.financial.period') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('owner.financial.statementType') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('owner.financial.grossIncome') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('owner.financial.netAmount') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('common.status') }}
                  </th>
                  <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('common.actionsTitle') }}
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr v-for="statement in statements" :key="statement.id" class="hover:bg-gray-50">
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                    {{ formatStatementPeriod(statement) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 capitalize">
                    {{ getStatementType(statement) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                    {{ formatMoney(getGrossIncome(statement)) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 font-medium">
                    {{ formatMoney(getNetAmount(statement)) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span :class="getStatusClass(getStatus(statement))">
                      {{ $t(`financial.status.${getStatus(statement)}`, getStatus(statement)) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <div class="flex items-center justify-end gap-1">
                      <button
                        @click="viewStatement(statement)"
                        class="p-1.5 text-gray-400 hover:text-blue-600 rounded-md hover:bg-blue-50 transition-colors"
                        :title="$t('common.view')"
                      >
                        <EyeIcon class="h-5 w-5" />
                      </button>
                      <button
                        @click="downloadStatement(statement)"
                        class="p-1.5 text-gray-400 hover:text-green-600 rounded-md hover:bg-green-50 transition-colors"
                        :title="$t('common.download')"
                      >
                        <ArrowDownTrayIcon class="h-5 w-5" />
                      </button>
                      <button
                        @click="deleteStatement(statement)"
                        class="p-1.5 text-gray-400 hover:text-red-600 rounded-md hover:bg-red-50 transition-colors"
                        :title="$t('common.delete')"
                      >
                        <TrashIcon class="h-5 w-5" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>

            <!-- Pagination -->
            <div v-if="totalStatements > pageSize" class="bg-white px-4 py-3 border-t border-gray-200 sm:px-6">
              <div class="flex items-center justify-between">
                <p class="text-sm text-gray-700">
                  {{ $t('common.showing') }}
                  <span class="font-medium">{{ (currentPage - 1) * pageSize + 1 }}</span>
                  {{ $t('common.to') }}
                  <span class="font-medium">{{ Math.min(currentPage * pageSize, totalStatements) }}</span>
                  {{ $t('common.of') }}
                  <span class="font-medium">{{ totalStatements }}</span>
                  {{ $t('common.results') }}
                </p>
                <div class="flex space-x-2">
                  <button
                    @click="previousPage"
                    :disabled="currentPage === 1"
                    class="px-3 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
                  >
                    {{ $t('common.previous') }}
                  </button>
                  <button
                    @click="nextPage"
                    :disabled="currentPage * pageSize >= totalStatements"
                    class="px-3 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
                  >
                    {{ $t('common.next') }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>
      </template>

      <!-- Renter Statements (Avis d'échéance) -->
      <template v-else-if="activeTab === 'renter'">
        <!-- Renter filter -->
        <div class="card p-6 mb-6 overflow-visible">
          <label class="block text-sm font-medium text-gray-700 mb-2">
            {{ $t('financial.renterStatements.filterLabel') }}
          </label>
          <div class="flex flex-wrap items-center gap-4">
            <div class="relative flex-1 max-w-md">
              <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400" />
              <input
                v-model="renterSearch"
                type="text"
                :placeholder="$t('financial.renterStatements.searchPlaceholder')"
                class="block w-full pl-10 pr-3 py-2 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                @input="debouncedSearchRenters"
              />
            </div>
            <button
              v-if="selectedRenter"
              @click="clearRenterFilter"
              class="text-sm text-gray-500 hover:text-gray-700"
            >
              {{ $t('common.clearFilters') }}
            </button>
            <label class="inline-flex items-center gap-2 text-sm text-gray-700">
              <input
                v-model="showAllPeriods"
                type="checkbox"
                class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                @change="onRenterFiltersChange"
              />
              {{ $t('financial.renterStatements.showAllPeriods') }}
            </label>
          </div>

          <!-- Renter dropdown results -->
          <div v-if="showRenterDropdown && renterResults.length > 0" class="relative mt-1 max-w-md">
            <div class="absolute z-50 w-full bg-white border border-gray-200 rounded-md shadow-lg max-h-60 overflow-y-auto">
              <button
                v-for="renter in renterResults"
                :key="renter.id"
                class="w-full text-left px-4 py-3 hover:bg-gray-50 border-b border-gray-100 last:border-b-0"
                @click="selectRenter(renter)"
              >
                <div class="flex items-center gap-2">
                  <span class="text-sm font-medium text-gray-900">{{ renter.name }}</span>
                  <span v-if="renter.renterCode" class="text-xs font-mono text-gray-400">{{ renter.renterCode }}</span>
                </div>
                <div class="text-xs text-gray-500">{{ renter.email || renter.phone || '' }}</div>
              </button>
            </div>
          </div>

          <!-- Selected renter badge -->
          <div v-if="selectedRenter" class="mt-3 flex items-center gap-2">
            <span class="inline-flex items-center gap-1 px-3 py-1 rounded-full text-sm font-medium bg-blue-100 text-blue-800">
              <UserIcon class="h-4 w-4" />
              {{ selectedRenter.name }}
              <span v-if="selectedRenter.renterCode" class="font-mono text-xs text-blue-600">({{ selectedRenter.renterCode }})</span>
            </span>
          </div>
          <p v-if="!showAllPeriods" class="mt-3 text-xs text-gray-500">{{ $t('financial.renterStatements.latestOnlyHint') }}</p>
        </div>

        <!-- Loading -->
        <div v-if="renterStatementsLoading" class="card p-6">
          <div class="flex justify-center items-center py-12">
            <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
          </div>
        </div>

        <!-- Error -->
        <div v-else-if="renterStatementsError" class="card p-6">
          <div class="text-center py-12">
            <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('common.error') }}</h3>
            <p class="mt-2 text-gray-500">{{ renterStatementsError }}</p>
            <div class="mt-6">
              <button @click="loadRenterStatements" class="btn-primary">{{ $t('common.retry') }}</button>
            </div>
          </div>
        </div>

        <!-- Renter statements table -->
        <div v-else class="card overflow-hidden">
          <div v-if="renterStatements.length === 0" class="text-center py-12">
            <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('financial.renterStatements.empty') }}</h3>
            <p class="mt-2 text-gray-500">{{ $t('financial.renterStatements.emptyDescription') }}</p>
          </div>

          <div v-else class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('financial.renterStatements.columns.renter') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('financial.renterStatements.columns.property') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('financial.renterStatements.columns.period') }}
                  </th>
                  <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('financial.renterStatements.columns.totalDue') }}
                  </th>
                  <th class="relative px-6 py-3">
                    <span class="sr-only">{{ $t('common.actionsTitle') }}</span>
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr
                  v-for="rs in renterStatements"
                  :key="rs.id"
                  :class="[
                    'transition-colors',
                    rs.invoice_id ? 'hover:bg-gray-50 cursor-pointer' : 'hover:bg-gray-50',
                    renterPreviewLoadingId === rs.id ? 'opacity-60' : ''
                  ]"
                  tabindex="0"
                  @click="previewRenterStatement(rs)"
                  @keydown.enter="previewRenterStatement(rs)"
                >
                  <td class="px-6 py-4">
                    <p class="text-sm font-medium text-gray-900 truncate max-w-[240px]" :title="rs.client_name || ''">{{ rs.client_name || '-' }}</p>
                    <p class="text-xs font-mono text-gray-400 truncate max-w-[240px]">{{ rs.statement_number }}</p>
                  </td>
                  <td class="px-6 py-4">
                    <p class="text-sm text-gray-900 truncate max-w-[260px]" :title="rs.property_name || ''">{{ rs.property_name || '-' }}</p>
                    <p v-if="rs.lease_number" class="text-xs text-gray-500 truncate max-w-[260px]">{{ rs.lease_number }}</p>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">{{ formatRenterStatementPeriod(rs) }}</td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900 text-right">{{ moneyRS(rs.total_due, rs.currency) }}</td>
                  <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <div class="flex items-center justify-end gap-1">
                      <PermissionGuard requires-permission="financial:update">
                        <button
                          v-if="!rs.has_pdf"
                          @click.stop="generateRenterStatementRow(rs)"
                          :disabled="renterGenerateLoadingId === rs.id"
                          class="p-1.5 text-gray-400 hover:text-green-600 rounded-md hover:bg-green-50 transition-colors disabled:opacity-50"
                          :title="$t('financial.renterStatements.actions.generate')"
                        >
                          <DocumentPlusIcon class="h-5 w-5" />
                        </button>
                      </PermissionGuard>
                      <button
                        v-if="rs.has_pdf"
                        @click.stop="downloadRenterStatement(rs)"
                        :disabled="renterDownloadLoadingId === rs.id"
                        class="p-1.5 text-gray-400 hover:text-green-600 rounded-md hover:bg-green-50 transition-colors disabled:opacity-50"
                        :title="$t('financial.renterStatements.actions.download')"
                      >
                        <ArrowDownTrayIcon class="h-5 w-5" />
                      </button>
                      <PermissionGuard requires-permission="financial:update">
                        <button
                          v-if="rs.has_pdf"
                          @click.stop="sendRenterStatementRow(rs)"
                          :disabled="renterSendLoadingId === rs.id || !rs.can_send"
                          class="p-1.5 text-gray-400 hover:text-blue-600 rounded-md hover:bg-blue-50 transition-colors disabled:opacity-40 disabled:cursor-not-allowed disabled:hover:text-gray-400 disabled:hover:bg-transparent"
                          :title="rs.can_send ? $t('financial.renterStatements.actions.send') : $t('financial.renterStatements.actions.sendNoEmail')"
                        >
                          <PaperAirplaneIcon class="h-5 w-5" />
                        </button>
                      </PermissionGuard>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>

            <!-- Pagination — same First/Prev/pages/Next/Last pattern as LeaseListView, plus the
                 page-size selector from PropertyPagination.vue. Neither is a store-agnostic shared
                 component (PropertyPagination is hard-wired to usePropertyStore()), so the pattern
                 is replicated locally rather than imported. -->
            <div v-if="renterStatements.length > 0" class="px-4 py-3 border-t border-gray-200 sm:px-6 flex flex-col sm:flex-row items-center justify-between gap-3 bg-gray-50 rounded-b-lg">
              <div class="flex items-center gap-4">
                <p class="text-sm text-gray-700">
                  {{ $t('common.showing') }}
                  <span class="font-medium">{{ renterPaginationStart }}</span>
                  {{ $t('common.to') }}
                  <span class="font-medium">{{ renterPaginationEnd }}</span>
                  {{ $t('common.of') }}
                  <span class="font-medium">{{ renterStatementsTotal }}</span>
                  {{ $t('common.results') }}
                </p>
                <div class="flex items-center gap-2">
                  <label for="renterPageSize" class="text-sm text-gray-700">{{ $t('common.show') }}:</label>
                  <select
                    id="renterPageSize"
                    v-model.number="renterPageSize"
                    @change="onRenterFiltersChange"
                    class="border border-gray-300 rounded-md text-sm py-1 px-2 focus:ring-primary-500 focus:border-primary-500"
                  >
                    <option v-for="size in renterPageSizeOptions" :key="size" :value="size">{{ size }}</option>
                  </select>
                  <span class="text-sm text-gray-700">{{ $t('common.perPage') }}</span>
                </div>
              </div>

              <div v-if="renterTotalPages > 1" class="flex items-center gap-2">
                <button
                  @click="goToRenterPage(1)"
                  :disabled="renterCurrentPage === 1"
                  class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
                >
                  {{ $t('common.first') }}
                </button>
                <button
                  @click="goToRenterPage(renterCurrentPage - 1)"
                  :disabled="renterCurrentPage === 1"
                  class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
                >
                  <ChevronLeftIcon class="h-4 w-4" />
                </button>

                <div class="hidden md:flex items-center gap-1">
                  <button
                    v-for="page in renterVisiblePages"
                    :key="page"
                    @click="goToRenterPage(page)"
                    :class="[
                      'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
                      page === renterCurrentPage
                        ? 'bg-primary-600 text-white shadow-sm'
                        : 'border border-gray-300 bg-white text-gray-700 shadow-sm hover:bg-gray-100'
                    ]"
                  >
                    {{ page }}
                  </button>
                </div>
                <div class="md:hidden text-sm text-gray-700">
                  {{ renterCurrentPage }} / {{ renterTotalPages }}
                </div>

                <button
                  @click="goToRenterPage(renterCurrentPage + 1)"
                  :disabled="renterCurrentPage >= renterTotalPages"
                  class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
                >
                  <ChevronRightIcon class="h-4 w-4" />
                </button>
                <button
                  @click="goToRenterPage(renterTotalPages)"
                  :disabled="renterCurrentPage >= renterTotalPages"
                  class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
                >
                  {{ $t('common.last') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Renter Statement Preview Modal (HTML avis d'échéance) -->
    <div
      v-if="showRenterPreview && renterPreviewUrl"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="closeRenterPreview"
    >
      <div class="bg-white rounded-lg w-full max-w-4xl h-[85vh] flex flex-col">
        <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-medium text-gray-900">{{ $t('financial.renterStatements.actions.preview') }}</h3>
          <button @click="closeRenterPreview" class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100">
            <XMarkIcon class="h-5 w-5" />
          </button>
        </div>
        <div class="flex-1 overflow-hidden">
          <iframe :src="renterPreviewUrl" class="w-full h-full border-0" />
        </div>
      </div>
    </div>

    <!-- Statement PDF Preview Modal -->
    <div
      v-if="showPreview && previewBlobUrl"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="closePreview"
    >
      <div class="bg-white rounded-lg w-full max-w-4xl h-[85vh] flex flex-col">
        <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-medium text-gray-900 truncate">{{ previewFileName }}</h3>
          <div class="flex items-center gap-2">
            <a
              :href="previewBlobUrl"
              :download="previewFileName"
              class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
              :title="$t('common.download')"
            >
              <ArrowDownTrayIcon class="h-5 w-5" />
            </a>
            <button @click="closePreview" class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
        </div>
        <div class="flex-1 overflow-hidden">
          <iframe
            :src="previewBlobUrl"
            class="w-full h-full border-0"
            type="application/pdf"
          />
        </div>
      </div>
    </div>

    <!-- Statement Generator Modal -->
    <div
      v-if="showGenerator && selectedOwner"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="showGenerator = false"
    >
      <div class="bg-white rounded-lg max-w-4xl w-full max-h-[90vh] overflow-y-auto">
        <div class="p-6">
          <div class="flex justify-between items-center mb-6">
            <div>
              <h2 class="text-2xl font-bold text-gray-900">{{ $t('owner.financial.statementGenerator') }}</h2>
              <p class="mt-1 text-sm text-gray-500">{{ selectedOwner.name }}</p>
            </div>
            <button @click="showGenerator = false" class="text-gray-400 hover:text-gray-600">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>
          <StatementGenerator
            :owner-id="selectedOwner.id"
            mode="single"
            @success="onGenerateSuccess"
            @error="onGenerateError"
            @close="showGenerator = false"
          />
        </div>
      </div>
    </div>

    <!-- Delete Confirmation Modal -->
    <div
      v-if="showDeleteModal"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="showDeleteModal = false"
    >
      <div class="bg-white rounded-lg max-w-md w-full p-6">
        <div class="flex items-start gap-4">
          <div class="flex-shrink-0 w-10 h-10 rounded-full bg-red-100 flex items-center justify-center">
            <ExclamationTriangleIcon class="h-5 w-5 text-red-600" />
          </div>
          <div class="flex-1">
            <h3 class="text-lg font-medium text-gray-900">{{ $t('owner.financial.deleteStatementTitle') }}</h3>
            <p class="mt-2 text-sm text-gray-500">{{ $t('owner.financial.confirmDeleteStatement') }}</p>
          </div>
        </div>
        <div class="mt-6 flex justify-end gap-3">
          <button
            @click="showDeleteModal = false"
            class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
          >
            {{ $t('common.cancel') }}
          </button>
          <button
            @click="confirmDelete"
            :disabled="deleteLoading"
            class="px-4 py-2 text-sm font-medium text-white bg-red-600 border border-transparent rounded-md hover:bg-red-700 disabled:opacity-50"
          >
            {{ deleteLoading ? $t('common.deleting') : $t('common.delete') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Toast notification for action errors -->
    <Transition
      enter-active-class="transition ease-out duration-300"
      enter-from-class="translate-y-2 opacity-0"
      enter-to-class="translate-y-0 opacity-100"
      leave-active-class="transition ease-in duration-200"
      leave-from-class="translate-y-0 opacity-100"
      leave-to-class="translate-y-2 opacity-0"
    >
      <div
        v-if="actionError"
        class="fixed bottom-4 right-4 z-50 max-w-sm bg-red-50 border border-red-200 rounded-lg shadow-lg p-4"
      >
        <div class="flex items-start gap-3">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400 flex-shrink-0 mt-0.5" />
          <div class="flex-1">
            <p class="text-sm text-red-800">{{ actionError }}</p>
          </div>
          <button @click="actionError = ''" class="text-red-400 hover:text-red-600">
            <XMarkIcon class="h-4 w-4" />
          </button>
        </div>
      </div>
    </Transition>

    <!-- Toast notification for action success -->
    <Transition
      enter-active-class="transition ease-out duration-300"
      enter-from-class="translate-y-2 opacity-0"
      enter-to-class="translate-y-0 opacity-100"
      leave-active-class="transition ease-in duration-200"
      leave-from-class="translate-y-0 opacity-100"
      leave-to-class="translate-y-2 opacity-0"
    >
      <div
        v-if="actionSuccess"
        class="fixed bottom-4 right-4 z-50 max-w-sm bg-green-50 border border-green-200 rounded-lg shadow-lg p-4"
      >
        <div class="flex items-start gap-3">
          <CheckCircleIcon class="h-5 w-5 text-green-500 flex-shrink-0 mt-0.5" />
          <div class="flex-1">
            <p class="text-sm text-green-800">{{ actionSuccess }}</p>
          </div>
          <button @click="actionSuccess = ''" class="text-green-400 hover:text-green-600">
            <XMarkIcon class="h-4 w-4" />
          </button>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { formatCalendarDate } from '@/utils/date'
import { ownerFinancialService } from '@/services/ownerFinancialService'
import { ownerService } from '@/services/ownerService'
import { renterService } from '@/services/renterService'
import { apiClient } from '@/services/apiClient'
import type { MonthlyStatement } from '@/types/ownerFinancial'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { financialApi, type RenterStatementDTO } from '@/services/financialApi'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import {
  DocumentTextIcon,
  DocumentPlusIcon,
  ExclamationTriangleIcon,
  XMarkIcon,
  MagnifyingGlassIcon,
  UserIcon,
  UserGroupIcon,
  ArrowDownTrayIcon,
  PaperAirplaneIcon,
  CheckCircleIcon,
  TrashIcon,
  EyeIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import StatementGenerator from '@/features/owners/components/statements/StatementGenerator.vue'

const { t, locale: currentLocale } = useI18n()
const route = useRoute()

// Active statements tab: 'owner' (existing, default) or 'renter' (new avis d'échéance list)
const activeTab = ref<'owner' | 'renter'>('owner')

// Owner selection
const ownerSearch = ref('')
const ownerResults = ref<Array<{ id: string; name: string; ownerCode?: string; email?: string; phone?: string }>>([])
const selectedOwner = ref<{ id: string; name: string; ownerCode?: string } | null>(null)
const showOwnerDropdown = ref(false)

/**
 * Resolved display name for the selected owner chip.
 *
 * Priority:
 * 1. selectedOwner.name — pre-computed by ownerService.computeOwnerName() which
 *    prioritises company_name over first_name+last_name
 * 2. i18n fallback 'statement.owner.unnamed' — only when name is empty/whitespace
 */
const displayOwnerName = computed(() =>
  selectedOwner.value?.name?.trim() || t('statement.owner.unnamed')
)

// Statements data
const statementsLoading = ref(false)
const error = ref('')
const statements = ref<MonthlyStatement[]>([])
const totalStatements = ref(0)
const currentPage = ref(1)
const pageSize = 10
const showGenerator = ref(false)

// Preview state (blob-based — fetches PDF via document download endpoint)
const previewBlobUrl = ref<string | null>(null)
const previewFileName = ref('')
const showPreview = ref(false)

// Action-level error toast (doesn't replace page content)
const actionError = ref('')
let actionErrorTimeout: ReturnType<typeof setTimeout> | null = null
function showActionError(msg: string) {
  actionError.value = msg
  if (actionErrorTimeout) clearTimeout(actionErrorTimeout)
  actionErrorTimeout = setTimeout(() => { actionError.value = '' }, 6000)
}

// Action-level success toast
const actionSuccess = ref('')
let actionSuccessTimeout: ReturnType<typeof setTimeout> | null = null
function showActionSuccess(msg: string) {
  actionSuccess.value = msg
  if (actionSuccessTimeout) clearTimeout(actionSuccessTimeout)
  actionSuccessTimeout = setTimeout(() => { actionSuccess.value = '' }, 5000)
}

// Delete confirmation modal
const showDeleteModal = ref(false)
const deleteTargetStatement = ref<any>(null)
const deleteLoading = ref(false)

function closePreview() {
  showPreview.value = false
  if (previewBlobUrl.value) {
    URL.revokeObjectURL(previewBlobUrl.value)
    previewBlobUrl.value = null
  }
}

const filters = ref({
  statement_type: '',
  status: '',
  period_start_month: '' as string | number,
  period_start_year: '' as string | number,
  period_end_month: '' as string | number,
  period_end_year: '' as string | number
})

// Deep-link support: ?ownerId=…&period=YYYY-MM
onMounted(async () => {
  const ownerIdParam = route.query.ownerId as string | undefined
  const periodParam = route.query.period as string | undefined

  if (ownerIdParam) {
    try {
      const owner = await ownerService.getOwner(ownerIdParam)
      selectedOwner.value = {
        id: owner.id,
        name: ownerService.computeOwnerName(owner),
        ownerCode: owner.owner_code,
      }
      // Pre-fill period filter if a YYYY-MM string is provided
      if (periodParam && /^\d{4}-\d{2}$/.test(periodParam)) {
        const [yearStr, monthStr] = periodParam.split('-')
        filters.value.period_start_month = parseInt(monthStr, 10)
        filters.value.period_start_year = parseInt(yearStr, 10)
        filters.value.period_end_month = parseInt(monthStr, 10)
        filters.value.period_end_year = parseInt(yearStr, 10)
      }
      await loadStatements()
    } catch {
      // Owner not found or fetch failed — leave the selector empty so the user can search manually
    }
  }
})

let searchTimeout: ReturnType<typeof setTimeout> | null = null

function debouncedSearchOwners() {
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(searchOwners, 300)
}

async function searchOwners() {
  const query = ownerSearch.value.trim()
  if (query.length < 2) {
    ownerResults.value = []
    showOwnerDropdown.value = false
    return
  }

  try {
    const result = await ownerService.getOwners({ search: query, page: 1, limit: 10 })
    ownerResults.value = result.owners.map(o => ({
      id: o.id,
      name: ownerService.computeOwnerName(o),
      ownerCode: o.owner_code,
      email: o.email,
      phone: o.phone
    }))
    showOwnerDropdown.value = true
  } catch (err) {
    console.warn('Failed to search owners:', err)
    ownerResults.value = []
  }
}

function selectOwner(owner: { id: string; name: string; ownerCode?: string }) {
  selectedOwner.value = owner
  ownerSearch.value = ''
  showOwnerDropdown.value = false
  ownerResults.value = []
  currentPage.value = 1
  loadStatements()
}

function clearOwner() {
  selectedOwner.value = null
  statements.value = []
  totalStatements.value = 0
  error.value = ''
}

// Year options for selectors
const yearOptions = (() => {
  const current = new Date().getFullYear()
  const years = []
  for (let y = current; y >= 2020; y--) years.push(y)
  return years
})()

const hasActiveFilters = computed(() => {
  const f = filters.value
  return f.statement_type || f.status || f.period_start_month || f.period_start_year || f.period_end_month || f.period_end_year
})

function monthLabel(m: number): string {
  // Render month name only (e.g. "janv." / "Jan"). formatCalendarDate defaults
  // include year + day; we use Intl.DateTimeFormat directly to avoid the
  // year-2000 + day-1 leaking into the dropdown labels.
  return new Intl.DateTimeFormat(currentLocale.value || 'fr', {
    month: 'short',
    timeZone: 'UTC',
  }).format(new Date(Date.UTC(2000, m - 1, 1)))
}

function onPeriodFilterChange() {
  currentPage.value = 1
  loadStatements()
}

async function loadStatements() {
  if (!selectedOwner.value) return

  statementsLoading.value = true
  error.value = ''
  try {
    // Build API filters
    const apiFilters: Record<string, any> = {
      page: currentPage.value,
      limit: pageSize
    }
    if (filters.value.statement_type) apiFilters.statement_type = filters.value.statement_type
    if (filters.value.status) apiFilters.payment_status = filters.value.status
    if (filters.value.period_start_month && filters.value.period_start_year) {
      apiFilters.period_start = `${filters.value.period_start_year}-${String(filters.value.period_start_month).padStart(2, '0')}-01`
    }
    if (filters.value.period_end_month && filters.value.period_end_year) {
      const endMonth = Number(filters.value.period_end_month)
      const endYear = Number(filters.value.period_end_year)
      const lastDay = new Date(endYear, endMonth, 0).getDate()
      apiFilters.period_end = `${endYear}-${String(endMonth).padStart(2, '0')}-${lastDay}`
    }

    const response = await ownerFinancialService.listStatements(selectedOwner.value.id, apiFilters)
    statements.value = response.statements || []
    totalStatements.value = response.total || 0
  } catch (err: any) {
    if (err.response?.status === 404 || err.response?.status === 501) {
      statements.value = []
      totalStatements.value = 0
    } else {
      error.value = err.message || t('common.error')
    }
  } finally {
    statementsLoading.value = false
  }
}

function clearFilters() {
  filters.value = {
    statement_type: '',
    status: '',
    period_start_month: '',
    period_start_year: '',
    period_end_month: '',
    period_end_year: ''
  }
  currentPage.value = 1
  loadStatements()
}

function previousPage() {
  if (currentPage.value > 1) {
    currentPage.value--
    loadStatements()
  }
}

function nextPage() {
  if (currentPage.value * pageSize < totalStatements.value) {
    currentPage.value++
    loadStatements()
  }
}

// Statement field accessors — handle both camelCase (type) and snake_case (API response)
function formatStatementPeriod(s: any): string {
  // The API returns period as a nested object: { month, year, start_date, end_date }
  const period = s.period ?? {}
  const month = period.month ?? s.month
  const year = period.year ?? s.year
  if (month && year) {
    return formatCalendarDate(new Date(Date.UTC(year, month - 1, 1)), { format: { month: 'long', year: 'numeric' } })
  }
  // Fallback: try period start/end dates (nested or flat)
  const startDate = period.start_date ?? s.period_start
  const endDate = period.end_date ?? s.period_end
  if (startDate && endDate) {
    const start = new Date(startDate)
    const end = new Date(endDate)
    if (!isNaN(start.getTime()) && !isNaN(end.getTime())) {
      return `${formatCalendarDate(start)} - ${formatCalendarDate(end)}`
    }
  }
  return '-'
}

function getStatementType(s: any): string {
  const raw = s.statement_type || s.statementType || 'monthly'
  const typeMap: Record<string, string> = {
    monthly: t('owner.financial.monthly'),
    quarterly: t('owner.financial.quarterly'),
    annual: t('owner.financial.annual'),
  }
  return typeMap[raw] || raw
}

function getGrossIncome(s: any): { amount: number; currency: string } | null {
  // Backend serialises the field as gross_rental_income (per OwnerStatement domain
  // model — see OwnerStatementDetailView.vue which already uses this name). The
  // gross_income / totalRentCollected fallbacks remain in case older endpoints
  // or list shapes still emit those.
  return s.gross_rental_income || s.gross_income || s.totalRentCollected || null
}

function getNetAmount(s: any): { amount: number; currency: string } | null {
  return s.net_amount || s.netAmount || null
}

function getStatus(s: any): string {
  return (s.status || 'draft').toLowerCase()
}

// formatMoney imported from @/utils/currency

function getStatusClass(status: string): string {
  const s = status.toLowerCase()
  const classes: Record<string, string> = {
    draft: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-gray-100 text-gray-800',
    generated: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-blue-100 text-blue-800',
    finalized: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-blue-100 text-blue-800',
    issued: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-blue-100 text-blue-800',
    sent: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-yellow-100 text-yellow-800',
    paid: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800',
    acknowledged: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800'
  }
  return classes[s] || classes.draft
}

/**
 * Fetch statement PDF as blob from the dedicated backend endpoint.
 * The backend proxies the PDF from S3 storage directly, avoiding CORS issues
 * with any S3-compatible backend (AWS, Garage, MinIO).
 */
async function fetchStatementPdf(statement: any, inline = false): Promise<Blob> {
  const path = `/owners/${selectedOwner.value!.id}/statements/${statement.id}/pdf${inline ? '?inline=true' : ''}`
  const response = await apiClient.get(path, { responseType: 'blob' })
  return response.data
}

async function viewStatement(statement: any) {
  if (!selectedOwner.value) return
  try {
    const blob = await fetchStatementPdf(statement, true)
    // Revoke previous blob URL if any
    if (previewBlobUrl.value) URL.revokeObjectURL(previewBlobUrl.value)
    previewBlobUrl.value = URL.createObjectURL(blob)
    previewFileName.value = `${statement.statement_number || statement.statementNumber || statement.id}.pdf`
    showPreview.value = true
  } catch (err: any) {
    showActionError(err.message || t('common.error'))
  }
}

async function downloadStatement(statement: any) {
  if (!selectedOwner.value) return
  try {
    const blob = await fetchStatementPdf(statement)
    const blobUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = blobUrl
    a.download = `${statement.statement_number || statement.statementNumber || statement.id}.pdf`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(blobUrl)
  } catch (err: any) {
    showActionError(err.message || t('common.error'))
  }
}

function deleteStatement(statement: any) {
  if (!selectedOwner.value) return
  deleteTargetStatement.value = statement
  showDeleteModal.value = true
}

async function confirmDelete() {
  if (!selectedOwner.value || !deleteTargetStatement.value) return
  deleteLoading.value = true
  try {
    await apiClient.delete(`/owners/${selectedOwner.value.id}/statements/${deleteTargetStatement.value.id}`)
    showDeleteModal.value = false
    deleteTargetStatement.value = null
    loadStatements()
  } catch (err: any) {
    showActionError(err.message || t('common.error'))
    showDeleteModal.value = false
  } finally {
    deleteLoading.value = false
  }
}

function onGenerateSuccess() {
  showGenerator.value = false
  loadStatements()
}

function onGenerateError(errorMessage: string) {
  error.value = errorMessage
}

// ---------------------------------------------------------------------------
// Renter Statements (Avis d'échéance) tab
// ---------------------------------------------------------------------------

const renterSearch = ref('')
const renterResults = ref<Array<{ id: string; name: string; renterCode?: string; email?: string; phone?: string }>>([])
const selectedRenter = ref<{ id: string; name: string; renterCode?: string } | null>(null)
const showRenterDropdown = ref(false)
const showAllPeriods = ref(false)

const renterStatementsLoading = ref(false)
const renterStatementsError = ref('')
const renterStatements = ref<RenterStatementDTO[]>([])
const renterStatementsTotal = ref(0)
const renterCurrentPage = ref(1)
const renterTotalPages = ref(1)
const renterPageSize = ref(10)
const renterPageSizeOptions = [10, 25, 50, 100]

const renterPreviewLoadingId = ref<string | null>(null)
const renterGenerateLoadingId = ref<string | null>(null)
const renterDownloadLoadingId = ref<string | null>(null)
const renterSendLoadingId = ref<string | null>(null)

const showRenterPreview = ref(false)
const renterPreviewUrl = ref<string | null>(null)

/** Mirrors ownerService.computeOwnerName — company name takes priority over first/last name. */
function computeRenterName(r: { company_name?: string; first_name?: string; last_name?: string }): string {
  if (r.company_name?.trim()) return r.company_name.trim()
  return [r.first_name, r.last_name].filter(Boolean).join(' ').trim()
}

let renterSearchTimeout: ReturnType<typeof setTimeout> | null = null

function debouncedSearchRenters() {
  if (renterSearchTimeout) clearTimeout(renterSearchTimeout)
  renterSearchTimeout = setTimeout(searchRenters, 300)
}

async function searchRenters() {
  const query = renterSearch.value.trim()
  if (query.length < 2) {
    renterResults.value = []
    showRenterDropdown.value = false
    return
  }

  try {
    const result = await renterService.getRenters(1, 10, { search: query })
    renterResults.value = result.renters.map((r: any) => ({
      id: r.id,
      name: computeRenterName(r),
      renterCode: r.renter_code,
      email: r.email,
      phone: r.phone
    }))
    showRenterDropdown.value = true
  } catch (err) {
    console.warn('Failed to search renters:', err)
    renterResults.value = []
  }
}

function selectRenter(renter: { id: string; name: string; renterCode?: string }) {
  selectedRenter.value = renter
  renterSearch.value = ''
  showRenterDropdown.value = false
  renterResults.value = []
  renterCurrentPage.value = 1
  loadRenterStatements()
}

function clearRenterFilter() {
  selectedRenter.value = null
  renterCurrentPage.value = 1
  loadRenterStatements()
}

function onRenterFiltersChange() {
  renterCurrentPage.value = 1
  loadRenterStatements()
}

async function loadRenterStatements() {
  renterStatementsLoading.value = true
  renterStatementsError.value = ''
  try {
    const page = await financialApi.getRenterStatements({
      renterId: selectedRenter.value?.id,
      latestPerLease: !showAllPeriods.value,
      page: renterCurrentPage.value,
      pageSize: renterPageSize.value
    })
    renterStatements.value = page.items
    renterStatementsTotal.value = page.total
    renterTotalPages.value = page.totalPages || 1
  } catch (err: any) {
    renterStatementsError.value = err.message || t('financial.renterStatements.toasts.loadFailed')
  } finally {
    renterStatementsLoading.value = false
  }
}

/** Result-range label ("Showing 1 to 10 of 42") — mirrors PropertyPagination.vue's startIndex/endIndex. */
const renterPaginationStart = computed(() => (renterCurrentPage.value - 1) * renterPageSize.value + 1)
const renterPaginationEnd = computed(() => Math.min(renterCurrentPage.value * renterPageSize.value, renterStatementsTotal.value))

/** Windowed page numbers (max 5, centered on current) — mirrors LeaseListView.vue's visiblePages. */
const renterVisiblePages = computed(() => {
  const total = renterTotalPages.value
  const current = renterCurrentPage.value
  let start = Math.max(1, current - 2)
  const end = Math.min(total, start + 4)
  if (end - start < 4) {
    start = Math.max(1, end - 4)
  }
  return Array.from({ length: end - start + 1 }, (_, i) => start + i)
})

function goToRenterPage(page: number) {
  if (page < 1 || page > renterTotalPages.value || page === renterCurrentPage.value) return
  renterCurrentPage.value = page
  loadRenterStatements()
}

function formatRenterStatementPeriod(rs: RenterStatementDTO): string {
  return `${formatCalendarDate(rs.period_start)} - ${formatCalendarDate(rs.period_end)}`
}

function moneyRS(amountMinor: number, currency: string): string {
  return formatMoney(fromMinorUnits(amountMinor, currency), currency)
}

async function previewRenterStatement(rs: RenterStatementDTO) {
  if (!rs.invoice_id) return
  renterPreviewLoadingId.value = rs.id
  try {
    // Stream the actual avis PDF inline (same-origin), matching the renter
    // portal preview — not the HTML invoice preview.
    const blob = await financialApi.getRenterStatementDocumentBlob(rs.id)
    if (renterPreviewUrl.value) URL.revokeObjectURL(renterPreviewUrl.value)
    renterPreviewUrl.value = URL.createObjectURL(blob)
    showRenterPreview.value = true
  } catch (err: any) {
    showActionError(err.message || t('financial.renterStatements.toasts.previewFailed'))
  } finally {
    renterPreviewLoadingId.value = null
  }
}

function closeRenterPreview() {
  showRenterPreview.value = false
  if (renterPreviewUrl.value) {
    URL.revokeObjectURL(renterPreviewUrl.value)
    renterPreviewUrl.value = null
  }
}

async function generateRenterStatementRow(rs: RenterStatementDTO) {
  renterGenerateLoadingId.value = rs.id
  try {
    const updated = await financialApi.generateRenterStatement(rs.id)
    const idx = renterStatements.value.findIndex(s => s.id === rs.id)
    if (idx !== -1) renterStatements.value[idx] = updated
  } catch (err: any) {
    showActionError(err.message || t('financial.renterStatements.toasts.generateFailed'))
  } finally {
    renterGenerateLoadingId.value = null
  }
}

async function downloadRenterStatement(rs: RenterStatementDTO) {
  renterDownloadLoadingId.value = rs.id
  try {
    // Save the PDF as a file (same-origin blob) rather than opening a new tab.
    const blob = await financialApi.getRenterStatementDocumentBlob(rs.id)
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${rs.statement_number || 'avis'}.pdf`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  } catch (err: any) {
    showActionError(err.message || t('financial.renterStatements.toasts.downloadFailed'))
  } finally {
    renterDownloadLoadingId.value = null
  }
}

async function sendRenterStatementRow(rs: RenterStatementDTO) {
  if (!rs.can_send) return
  renterSendLoadingId.value = rs.id
  try {
    const updated = await financialApi.sendRenterStatement(rs.id)
    const idx = renterStatements.value.findIndex(s => s.id === rs.id)
    if (idx !== -1) renterStatements.value[idx] = updated
    showActionSuccess(t('financial.renterStatements.toasts.sendSuccess', { email: rs.recipient_email || '' }))
  } catch (err: any) {
    showActionError(err.message || t('financial.renterStatements.toasts.sendFailed'))
  } finally {
    renterSendLoadingId.value = null
  }
}

// Lazy-load renter statements the first time the tab is opened.
let renterStatementsLoaded = false
watch(activeTab, (tab) => {
  if (tab === 'renter' && !renterStatementsLoaded) {
    renterStatementsLoaded = true
    loadRenterStatements()
  }
})
</script>
