<template>
  <div class="renter-dashboard p-6 max-w-5xl mx-auto">
    <!-- Loading State -->
    <div v-if="isLoading" class="space-y-6">
      <div class="animate-pulse">
        <div class="h-8 bg-gray-200 rounded w-1/3 mb-2"></div>
        <div class="h-4 bg-gray-200 rounded w-1/2 mb-6"></div>
        <div class="h-20 bg-gray-200 rounded mb-6"></div>
        <div class="h-48 bg-gray-200 rounded mb-6"></div>
        <div class="h-10 bg-gray-200 rounded w-2/3 mb-4"></div>
        <div class="h-64 bg-gray-200 rounded"></div>
      </div>
    </div>

    <template v-else>
      <!-- Header -->
      <div class="mb-6">
        <h1 class="text-2xl font-bold text-gray-900">{{ $t('navigation.myHomeDashboard') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ $t('dashboard.renterWelcome', { name: userFullName }) }}
        </p>
      </div>

      <!-- Urgency Banner -->
      <div
        v-if="urgencyBanner"
        class="mb-6 rounded-lg p-4 flex items-center justify-between"
        :class="urgencyBannerStyles"
      >
        <div class="flex items-center gap-3">
          <component :is="urgencyBannerIcon" class="h-6 w-6 flex-shrink-0" />
          <div>
            <p class="font-semibold text-sm">{{ urgencyBanner.message }}</p>
            <p v-if="urgencyBanner.amount" class="text-sm mt-0.5">
              {{ formatCurrency(urgencyBanner.amount, urgencyBanner.currency) }}
              <span v-if="urgencyBanner.due_date"> &middot; {{ formatDate(urgencyBanner.due_date) }}</span>
            </p>
          </div>
        </div>
        <router-link
          v-if="urgencyBanner.type === 'overdue' || urgencyBanner.type === 'due_soon'"
          :to="{ name: 'renter-invoices' }"
          class="text-sm font-medium px-4 py-1.5 rounded-md whitespace-nowrap"
          :class="urgencyBannerActionStyles"
        >
          {{ urgencyBanner.type === 'overdue' ? $t('renter.payment.payOverdue') : $t('renter.payment.payNow') }}
        </router-link>
      </div>

      <!-- Lease / Unit Selector (multi-lease) -->
      <div v-if="leases.length > 1" class="mb-4">
        <div class="flex items-center gap-2 overflow-x-auto pb-1">
          <button
            v-for="lease in leases"
            :key="lease.id"
            @click="selectedLeaseId = lease.id"
            class="flex-shrink-0 px-4 py-2 rounded-lg text-sm font-medium border transition-colors"
            :class="selectedLeaseId === lease.id
              ? 'bg-blue-600 text-white border-blue-600'
              : 'bg-white text-gray-700 border-gray-300 hover:border-blue-400'"
          >
            {{ lease.unitNumber || lease.propertyName }}
          </button>
        </div>
      </div>

      <!-- Unit / Lease Summary Card -->
      <div v-if="selectedLease" class="card mb-6 overflow-hidden">
        <div class="bg-gradient-to-r from-blue-600 to-blue-700 px-6 py-4 text-white">
          <div class="flex items-center justify-between">
            <div>
              <h2 class="text-lg font-semibold">{{ selectedLease.propertyName }}</h2>
              <p class="text-blue-100 text-sm">{{ selectedLease.propertyAddress }}</p>
            </div>
            <span
              class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-white/20 text-white"
            >
              {{ $t(`leases.status.${selectedLease.status}`, getLeaseStatusText(selectedLease.status)) }}
            </span>
          </div>
        </div>
        <div class="px-6 py-4">
          <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-4">
            <!-- Lease / Unit Number -->
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase">{{ selectedLease.unitNumber ? $t('renter.unit.unitNumber', 'Unit') : $t('leases.leaseNumber', 'Lease') }}</p>
              <p class="text-sm font-semibold text-gray-900">{{ selectedLease.unitNumber || selectedLease.leaseNumber || '-' }}</p>
            </div>
            <!-- Bedrooms / Bathrooms -->
            <div v-if="selectedLease.bedrooms != null">
              <p class="text-xs font-medium text-gray-500 uppercase">{{ $t('renter.unit.rooms', 'Rooms') }}</p>
              <p class="text-sm font-semibold text-gray-900">
                {{ selectedLease.bedrooms }} {{ $t('renter.unit.bed', 'Bed') }} / {{ selectedLease.bathrooms ?? '-' }} {{ $t('renter.unit.bath', 'Bath') }}
              </p>
            </div>
            <!-- Floor -->
            <div v-if="selectedLease.floorNumber != null">
              <p class="text-xs font-medium text-gray-500 uppercase">{{ $t('renter.unit.floor', 'Floor') }}</p>
              <p class="text-sm font-semibold text-gray-900">{{ getOrdinalNumber(selectedLease.floorNumber) }}</p>
            </div>
            <!-- Monthly Rent -->
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase">{{ $t('leases.monthlyRent') }}</p>
              <p class="text-sm font-semibold text-gray-900">{{ formatCurrency(selectedLease.rentAmount) }}</p>
            </div>
            <!-- Lease Period -->
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase">{{ $t('renter.lifecycle.leasePeriod', 'Lease Period') }}</p>
              <p class="text-sm font-semibold text-gray-900">{{ formatDateShort(selectedLease.startDate) }} — {{ formatDateShort(selectedLease.endDate) }}</p>
              <p v-if="selectedLease.daysUntilExpiry != null" class="text-xs" :class="leaseExpiryClass">
                {{ leaseExpiryLabel }}
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- Tab Bar -->
      <div class="border-b border-gray-200 mb-6">
        <nav class="-mb-px flex space-x-6 overflow-x-auto" aria-label="Dashboard tabs">
          <button
            v-for="tab in tabs"
            :key="tab.id"
            @click="activeTab = tab.id"
            class="whitespace-nowrap pb-3 px-1 border-b-2 font-medium text-sm transition-colors"
            :class="activeTab === tab.id
              ? 'border-blue-600 text-blue-600'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'"
          >
            <component :is="tab.icon" class="h-4 w-4 inline mr-1.5 -mt-0.5" />
            {{ tab.label }}
            <span v-if="tab.badge" class="ml-1.5 inline-flex items-center px-1.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
              {{ tab.badge }}
            </span>
          </button>
        </nav>
      </div>

      <!-- Tab Content -->

      <!-- Overview Tab -->
      <div v-if="activeTab === 'overview'" class="space-y-6">
        <!-- Account Summary Card -->
        <AccountSummaryCard
          v-if="accountSummary"
          :account-summary="accountSummary"
        />

        <!-- Quick Stats -->
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div class="card p-4 flex items-center gap-3">
            <div class="p-2 bg-green-50 rounded-lg">
              <CurrencyDollarIcon class="h-6 w-6 text-green-600" />
            </div>
            <div>
              <p class="text-xs text-gray-500">{{ $t('renter.payment.nextPayment') }}</p>
              <p class="text-sm font-semibold text-gray-900">{{ formatCurrency(nextRentAmount) }}</p>
              <p class="text-xs text-gray-500">{{ $t('renter.dashboard.due') }} {{ nextRentDate }}</p>
            </div>
          </div>
          <router-link :to="{ name: 'renter-maintenance' }" class="card p-4 flex items-center gap-3 hover:shadow-md transition-shadow">
            <div class="p-2 bg-orange-50 rounded-lg">
              <WrenchScrewdriverIcon class="h-6 w-6 text-orange-600" />
            </div>
            <div>
              <p class="text-xs text-gray-500">{{ $t('renter.dashboard.overviewCards.maintenanceActive') }}</p>
              <p class="text-sm font-semibold text-gray-900">{{ maintenanceActiveCount }}</p>
            </div>
          </router-link>
          <div class="card p-4 flex items-center gap-3">
            <div class="p-2 bg-red-50 rounded-lg">
              <BellIcon class="h-6 w-6 text-red-600" />
            </div>
            <div>
              <p class="text-xs text-gray-500">{{ $t('renter.dashboard.overviewCards.unreadMessages') }}</p>
              <p class="text-sm font-semibold text-gray-900">{{ notificationCount }}</p>
            </div>
          </div>
        </div>

        <!-- Quick Actions + Recent Activity side-by-side -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <!-- Quick Actions Card -->
          <div class="card">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-sm font-semibold text-gray-900">{{ $t('renter.dashboard.quickActions.title', 'Quick Actions') }}</h3>
            </div>
            <div class="p-4 grid grid-cols-2 gap-3">
              <router-link
                :to="{ name: 'renter-invoices' }"
                class="p-3 text-center hover:bg-gray-50 rounded-lg transition-colors"
              >
                <CurrencyDollarIcon class="h-6 w-6 text-green-600 mx-auto mb-1" />
                <p class="text-xs font-medium text-gray-700">{{ $t('renter.payment.payRent') }}</p>
              </router-link>
              <router-link
                :to="{ name: 'renter-maintenance-request', query: selectedLease ? { leaseId: selectedLease.id } : {} }"
                class="p-3 text-center hover:bg-gray-50 rounded-lg transition-colors"
              >
                <WrenchScrewdriverIcon class="h-6 w-6 text-orange-600 mx-auto mb-1" />
                <p class="text-xs font-medium text-gray-700">{{ $t('renter.maintenance.submitRequest') }}</p>
              </router-link>
              <router-link
                :to="{ name: 'renter-profile' }"
                class="p-3 text-center hover:bg-gray-50 rounded-lg transition-colors"
              >
                <UserIcon class="h-6 w-6 text-purple-600 mx-auto mb-1" />
                <p class="text-xs font-medium text-gray-700">{{ $t('renter.profile.title') }}</p>
              </router-link>
              <router-link
                :to="{ name: 'renter-payment-history' }"
                class="p-3 text-center hover:bg-gray-50 rounded-lg transition-colors"
              >
                <ClipboardDocumentListIcon class="h-6 w-6 text-blue-600 mx-auto mb-1" />
                <p class="text-xs font-medium text-gray-700">{{ $t('renter.payment.paymentHistory') }}</p>
              </router-link>
            </div>
          </div>

          <!-- Recent Activity Card -->
          <div class="card">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-sm font-semibold text-gray-900">{{ $t('dashboard.recentUpdates', 'Recent Activity') }}</h3>
            </div>
            <div class="p-6">
              <div class="flow-root">
                <ul class="-mb-8">
                  <li v-for="(item, index) in recentActivity" :key="index">
                    <div class="relative pb-8" :class="{ 'pb-0': index === recentActivity.length - 1 }">
                      <span
                        v-if="index !== recentActivity.length - 1"
                        class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-gray-200"
                        aria-hidden="true"
                      />
                      <div class="relative flex space-x-3">
                        <div>
                          <span class="h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-white" :class="item.iconBg">
                            <component :is="item.icon" class="h-5 w-5 text-white" aria-hidden="true" />
                          </span>
                        </div>
                        <div class="flex min-w-0 flex-1 justify-between space-x-4 pt-1.5">
                          <p class="text-sm text-gray-500">{{ item.text }}</p>
                          <div class="whitespace-nowrap text-right text-sm text-gray-500">{{ item.time }}</div>
                        </div>
                      </div>
                    </div>
                  </li>
                </ul>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Payments Tab -->
      <div v-if="activeTab === 'payments'" class="space-y-4">
        <!-- Account Summary Card (payments tab) -->
        <AccountSummaryCard
          v-if="accountSummary"
          :account-summary="accountSummary"
        />

        <div class="flex items-center justify-between mb-2">
          <h3 class="text-sm font-semibold text-gray-900">{{ $t('renter.payment.paymentHistory') }}</h3>
          <button
            v-if="mobileMoneyGateways.isEnabled.value"
            type="button"
            class="btn-primary text-sm px-4 py-1.5"
            :disabled="!selectedLease || payRentLoading"
            @click="openPayRent"
          >
            {{ $t('renter.payment.payRent') }}
          </button>
        </div>
        <div v-if="paymentsLoading" class="text-center py-12">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
        </div>
        <template v-else>
          <!-- Payment Summary -->
          <div v-if="paymentsSummary" class="grid grid-cols-2 sm:grid-cols-4 gap-4 mb-4">
            <div class="card p-4">
              <p class="text-xs text-gray-500">{{ $t('renter.payment.totalPaid') }}</p>
              <p class="text-lg font-semibold text-gray-900">{{ formatCurrency(paymentsSummary.total_paid || 0) }}</p>
            </div>
            <div class="card p-4">
              <p class="text-xs text-gray-500">{{ $t('renter.payment.totalPayments') }}</p>
              <p class="text-lg font-semibold text-gray-900">{{ paymentsSummary.total_count || 0 }}</p>
            </div>
            <div class="card p-4">
              <p class="text-xs text-gray-500">{{ $t('renter.payment.onTimeRate') }}</p>
              <p class="text-lg font-semibold text-gray-900">{{ paymentsSummary.on_time_rate || 'N/A' }}</p>
            </div>
            <div class="card p-4">
              <p class="text-xs text-gray-500">{{ $t('renter.payment.nextPayment') }}</p>
              <p class="text-lg font-semibold text-gray-900">{{ formatCurrency(nextRentAmount) }}</p>
            </div>
          </div>

          <!-- Payment List -->
          <div class="card overflow-hidden">
            <div v-if="payments.length > 0" class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('renter.payment.dueDate') }}</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('renter.payment.amount') }}</th>
                    <th v-if="hasPaymentsWithFees" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('renter.payments.lateFee') }}</th>
                    <th v-if="hasPaymentsWithFees" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('renter.payments.totalWithFees') }}</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('renter.payment.status.title') }}</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('renter.payment.paymentMethod') }}</th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <tr v-for="payment in payments" :key="payment.payment_id" class="hover:bg-gray-50">
                    <!-- Due date or Opening Balance label -->
                    <td class="px-4 py-4 whitespace-nowrap text-sm text-gray-900">
                      <span v-if="payment.payment_type === 'opening_balance'" class="italic text-gray-500">
                        {{ $t('renter.payments.openingBalance') }}
                      </span>
                      <span v-else>
                        {{ formatDate(payment.due_date) }}
                      </span>
                    </td>
                    <!-- Amount -->
                    <td class="px-4 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                      {{ formatCurrency(payment.amount, payment.currency) }}
                    </td>
                    <!-- Late fee (only when any payment has fees) -->
                    <td v-if="hasPaymentsWithFees" class="px-4 py-4 whitespace-nowrap text-sm">
                      <span v-if="payment.late_fee_applied" class="text-orange-700 font-medium">
                        {{ formatCurrency(payment.late_fee_amount, payment.currency) }}
                        <span class="ml-1 inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-orange-100 text-orange-800">
                          {{ $t('renter.payments.lateFee') }}
                        </span>
                      </span>
                      <span v-else class="text-gray-400">—</span>
                    </td>
                    <!-- Total with fees (only when any payment has fees) -->
                    <td v-if="hasPaymentsWithFees" class="px-4 py-4 whitespace-nowrap text-sm font-semibold text-gray-900">
                      {{ formatCurrency(payment.total_with_fees, payment.currency) }}
                    </td>
                    <!-- Status -->
                    <td class="px-4 py-4 whitespace-nowrap">
                      <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium" :class="getPaymentStatusBadge(payment.status)">
                        {{ $t(`renter.payment.status.${payment.status}`, payment.status) }}
                      </span>
                    </td>
                    <!-- Payment method -->
                    <td class="px-4 py-4 whitespace-nowrap text-sm text-gray-500">
                      <span v-if="payment.payment_type === 'opening_balance'" class="italic text-gray-400">
                        {{ $t('renter.payments.openingBalanceDescription') }}
                      </span>
                      <span v-else>{{ formatPaymentMethod(payment.payment_method ?? undefined) }}</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div v-else class="p-8 text-center">
              <CurrencyDollarIcon class="h-12 w-12 text-gray-400 mx-auto mb-2" />
              <p class="text-gray-500">{{ $t('renter.payment.noRecentPayments') }}</p>
            </div>
          </div>
        </template>
      </div>

      <!-- Maintenance Tab -->
      <div v-if="activeTab === 'maintenance'" class="space-y-4">
        <div class="flex items-center justify-between mb-2">
          <h3 class="text-sm font-semibold text-gray-900">{{ $t('renter.maintenance.activeRequests') }}</h3>
          <router-link
            :to="{ name: 'renter-maintenance-request', query: selectedLease ? { leaseId: selectedLease.id } : {} }"
            class="btn-primary text-sm px-4 py-1.5"
          >
            {{ $t('renter.maintenance.submitRequest') }}
          </router-link>
        </div>
        <div v-if="maintenanceLoading" class="text-center py-12">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
        </div>
        <template v-else>
          <div v-if="paginatedMaintenance.length > 0" class="space-y-3">
            <router-link
              v-for="req in paginatedMaintenance"
              :key="req.request_id || req.id"
              :to="{ name: 'renter-maintenance-detail', params: { id: req.request_id || req.id } }"
              class="card p-4 hover:shadow-md transition-shadow block cursor-pointer"
            >
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-sm font-medium text-gray-900 truncate">{{ req.title }}</p>
                  <p class="text-xs text-gray-500 mt-0.5">{{ req.category }} &middot; {{ formatDate(req.created_at) }}</p>
                </div>
                <div class="flex items-center gap-2 ml-4">
                  <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium" :class="getMaintenanceStatusBadge(req.status)">
                    {{ $t(`renter.maintenance.status.${req.status}`, req.status) }}
                  </span>
                  <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium" :class="getMaintenancePriorityBadge(req.priority)">
                    {{ $t(`renter.maintenance.priority.${req.priority}`, req.priority) }}
                  </span>
                </div>
              </div>
              <p v-if="req.description" class="text-xs text-gray-500 mt-2 line-clamp-2">{{ req.description }}</p>
            </router-link>
          </div>
          <div v-else class="card p-8 text-center">
            <WrenchScrewdriverIcon class="h-12 w-12 text-gray-400 mx-auto mb-2" />
            <p class="text-gray-500">{{ $t('renter.maintenance.noPending', 'No maintenance requests') }}</p>
          </div>

          <!-- Pagination -->
          <div v-if="maintenanceTotalPages > 1" class="flex items-center justify-between mt-4">
            <p class="text-sm text-gray-500">
              {{ $t('renter.maintenance.history.showing', { start: (maintenancePage - 1) * maintenancePageSize + 1, end: Math.min(maintenancePage * maintenancePageSize, maintenanceRequests.length), total: maintenanceRequests.length }) }}
            </p>
            <div class="flex items-center gap-2">
              <button
                @click="maintenancePage--"
                :disabled="maintenancePage <= 1"
                class="px-3 py-1.5 text-sm border rounded-md disabled:opacity-40 hover:bg-gray-50"
              >
                {{ $t('common.previous', 'Previous') }}
              </button>
              <span class="text-sm text-gray-600">{{ maintenancePage }} / {{ maintenanceTotalPages }}</span>
              <button
                @click="maintenancePage++"
                :disabled="maintenancePage >= maintenanceTotalPages"
                class="px-3 py-1.5 text-sm border rounded-md disabled:opacity-40 hover:bg-gray-50"
              >
                {{ $t('common.next', 'Next') }}
              </button>
            </div>
          </div>
        </template>
      </div>

      <!-- Documents Tab -->
      <div v-if="activeTab === 'documents'" class="space-y-4">
        <!-- Document Type Filter -->
        <div class="flex items-center gap-2 mb-2">
          <button
            v-for="dtype in documentTypes"
            :key="dtype.value"
            @click="documentTypeFilter = dtype.value; fetchDocuments()"
            class="px-3 py-1.5 rounded-md text-xs font-medium border transition-colors"
            :class="documentTypeFilter === dtype.value
              ? 'bg-blue-600 text-white border-blue-600'
              : 'bg-white text-gray-600 border-gray-300 hover:border-blue-400'"
          >
            {{ dtype.label }}
          </button>
        </div>

        <!-- Loading -->
        <div v-if="documentsLoading" class="card p-8 text-center">
          <div class="animate-spin h-8 w-8 border-2 border-blue-600 border-t-transparent rounded-full mx-auto mb-2"></div>
          <p class="text-gray-500">{{ $t('common.loading', 'Loading...') }}</p>
        </div>

        <!-- Grouped Document Sections (when "All" is selected) -->
        <template v-else-if="documentTypeFilter === '' && documents.length > 0">
          <div v-for="group in groupedDocuments" :key="group.type" class="space-y-1">
            <h3 class="text-sm font-semibold text-gray-700 mt-4 mb-2">{{ group.label }}</h3>
            <template v-if="group.docs.length > 0">
              <div
                v-for="doc in group.docs"
                :key="doc.document_id || doc.id"
                class="card p-3 flex items-center justify-between hover:bg-gray-50 transition-colors"
              >
                <div class="flex items-center gap-3 min-w-0">
                  <DocumentTextIcon class="h-6 w-6 text-gray-400 flex-shrink-0" />
                  <p class="text-sm text-gray-900 truncate">{{ doc.title || doc.name || doc.document_number || 'Document' }}</p>
                </div>
                <div class="flex items-center gap-1 flex-shrink-0">
                  <button
                    @click="viewDocument(doc)"
                    class="p-1.5 text-gray-400 hover:text-blue-600 rounded-md hover:bg-blue-50 transition-colors"
                    :title="$t('common.view', 'View')"
                  >
                    <EyeIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click="downloadDocument(doc)"
                    class="p-1.5 text-gray-400 hover:text-blue-600 rounded-md hover:bg-blue-50 transition-colors"
                    :title="$t('common.download', 'Download')"
                  >
                    <ArrowDownTrayIcon class="h-4 w-4" />
                  </button>
                </div>
              </div>
            </template>
            <div v-else class="card p-6 text-center">
              <p class="text-sm text-gray-400">{{ $t('renter.documents.noDocuments', 'No documents found') }}</p>
            </div>
          </div>
        </template>

        <!-- Flat Document List (when a specific type is selected) -->
        <div v-else-if="documents.length > 0" class="space-y-1">
          <div
            v-for="doc in documents"
            :key="doc.document_id || doc.id"
            class="card p-3 flex items-center justify-between hover:bg-gray-50 transition-colors"
          >
            <div class="flex items-center gap-3 min-w-0">
              <DocumentTextIcon class="h-6 w-6 text-gray-400 flex-shrink-0" />
              <p class="text-sm text-gray-900 truncate">{{ doc.title || doc.name || doc.document_number || 'Document' }}</p>
            </div>
            <div class="flex items-center gap-1 flex-shrink-0">
              <button
                @click="viewDocument(doc)"
                class="p-1.5 text-gray-400 hover:text-blue-600 rounded-md hover:bg-blue-50 transition-colors"
                :title="$t('common.view', 'View')"
              >
                <EyeIcon class="h-4 w-4" />
              </button>
              <button
                @click="downloadDocument(doc)"
                class="p-1.5 text-gray-400 hover:text-blue-600 rounded-md hover:bg-blue-50 transition-colors"
                :title="$t('common.download', 'Download')"
              >
                <ArrowDownTrayIcon class="h-4 w-4" />
              </button>
            </div>
          </div>
        </div>

        <!-- Empty State -->
        <div v-else class="card p-8 text-center">
          <DocumentTextIcon class="h-12 w-12 text-gray-400 mx-auto mb-2" />
          <p class="text-gray-500">{{ $t('renter.documents.noDocuments', 'No documents found') }}</p>
        </div>
      </div>

      <!-- Empty State (no leases) -->
      <div v-if="!isLoading && leases.length === 0" class="text-center py-12">
        <BuildingOfficeIcon class="h-16 w-16 text-gray-400 mx-auto mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('leases.noLeases', 'No Active Leases') }}</h3>
        <p class="text-gray-500">{{ $t('leases.noLeasesDescription', "You don't have any active lease agreements at the moment.") }}</p>
      </div>
    </template>

    <!-- Document Preview Modal -->
    <Teleport to="body">
      <div
        v-if="showPreviewModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
        @click.self="closePreview"
      >
        <div class="relative mx-4 flex h-[90vh] w-full max-w-4xl flex-col rounded-lg bg-white shadow-xl">
          <!-- Header -->
          <div class="flex items-center justify-between border-b border-gray-200 px-4 py-3">
            <h3 class="truncate text-lg font-medium text-gray-900">{{ previewTitle }}</h3>
            <div class="flex items-center gap-2">
              <a
                v-if="previewUrl"
                :href="previewUrl"
                target="_blank"
                class="rounded p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700"
                :title="$t('common.download', 'Download')"
              >
                <ArrowDownTrayIcon class="h-5 w-5" />
              </a>
              <button
                type="button"
                class="rounded p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700"
                @click="closePreview"
              >
                <XMarkIcon class="h-5 w-5" />
              </button>
            </div>
          </div>

          <!-- Content -->
          <div class="relative flex-1 overflow-hidden bg-gray-50">
            <!-- Loading -->
            <div v-if="previewLoading" class="flex h-full items-center justify-center text-gray-500">
              <div class="text-center">
                <div class="mx-auto mb-2 h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-blue-600"></div>
                <p class="text-sm">{{ $t('common.loading', 'Loading...') }}</p>
              </div>
            </div>

            <!-- PDF Preview -->
            <iframe
              v-else-if="previewUrl"
              :src="previewUrl"
              class="absolute inset-0 h-full w-full border-0"
              :title="previewTitle"
            />

            <!-- Error -->
            <div v-else class="flex h-full items-center justify-center text-gray-500">
              <p class="text-sm">{{ $t('renter.documents.previewUnavailable', 'Preview not available for this document.') }}</p>
            </div>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Pay toward account (per-lease statement balance) -->
    <MobileMoneyPaymentModal
      v-if="showPayRent && selectedLease"
      :visible="showPayRent"
      mode="account"
      :lease-id="selectedLease.id"
      :amount="payRentBalance"
      :currency="payRentCurrency"
      :providers="mobileMoneyGateways.providers.value"
      @close="showPayRent = false"
      @initiated="handlePayRentInitiated"
    />
  </div>
</template>

<script setup lang="ts">
import { useToast } from '@/composables/useToast'
import { computed, ref, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useSSE } from '@/composables/useSSE'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import {
  CurrencyDollarIcon,
  WrenchScrewdriverIcon,
  CheckCircleIcon,
  CalendarIcon,
  BellIcon,
  BuildingOfficeIcon,
  DocumentTextIcon,
  ClipboardDocumentListIcon,
  UserIcon,
  ExclamationTriangleIcon,
  ExclamationCircleIcon,
  InformationCircleIcon,
  EyeIcon,
  ArrowDownTrayIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import { renterService } from '@/services/renterService'
import { getDefaultCurrency } from '@/utils/currency'
import { formatPaymentMethod as _formatPaymentMethod } from '@/utils/paymentMethod'
import AccountSummaryCard from '../components/payment/AccountSummaryCard.vue'
import MobileMoneyPaymentModal from '../components/payment/MobileMoneyPaymentModal.vue'
import { useRouter } from 'vue-router'
import { paymentApi } from '@/features/renters/services/paymentApi'
import { useMobileMoneyGateways } from '@/features/renters/composables/useMobileMoneyGateways'
import type { PaymentResponse } from '@/types/payments'
import type { AccountSummary, RenterPaymentHistoryItem } from '@/types/payments'

const notify = useToast()

const { t } = useI18n()
const authStore = useAuthStore()

const userFullName = computed(() => authStore.userFullName)

// ── State ──────────────────────────────────────────────
const isLoading = ref(true)

interface DashboardLease {
  id: string
  leaseNumber: string
  propertyName: string
  propertyAddress: string
  unitNumber: string
  unitType?: string
  floorNumber?: number
  bedrooms?: number
  bathrooms?: number
  totalArea?: number
  daysUntilExpiry?: number
  status: string
  rentAmount: number
  paymentDay: number
  startDate: string
  endDate: string
}

const leases = ref<DashboardLease[]>([])
const selectedLeaseId = ref<string>('')
const urgencyBanner = ref<any>(null)
const notificationCount = ref(0)
const maintenanceActiveCount = ref(0)
const dashboardNextPayment = ref<any>(null)
const dashboardRecentPayments = ref<any[]>([])
const accountSummary = ref<AccountSummary | null>(null)

const route = useRoute()
const validTabs = ['overview', 'payments', 'maintenance', 'documents'] as const
type TabId = typeof validTabs[number]
const initialTab = validTabs.includes(route.query.tab as TabId) ? (route.query.tab as TabId) : 'overview'
const activeTab = ref<TabId>(initialTab)

// Tab-specific data
const payments = ref<RenterPaymentHistoryItem[]>([])
const paymentsSummary = ref<any>(null)
const paymentsLoading = ref(false)
const paymentsFetched = ref(false)
const documents = ref<any[]>([])
const documentsLoading = ref(false)
const documentsFetched = ref(false)
const maintenanceRequests = ref<any[]>([])
const maintenanceLoading = ref(false)
const maintenanceFetched = ref(false)
const maintenancePage = ref(1)
const maintenancePageSize = 10
const documentTypeFilter = ref('')

// ── Computed ───────────────────────────────────────────
const selectedLease = computed(() =>
  leases.value.find(l => l.id === selectedLeaseId.value) || leases.value[0]
)

// ---- Pay toward account (per-lease statement balance) ----
const router = useRouter()
const mobileMoneyGateways = useMobileMoneyGateways()
const showPayRent = ref(false)
const payRentLoading = ref(false)
const payRentBalance = ref(0)
const payRentCurrency = ref(getDefaultCurrency())

async function openPayRent(): Promise<void> {
  const lease = selectedLease.value
  if (!lease || payRentLoading.value) return
  payRentLoading.value = true
  try {
    const summary = await paymentApi.getLeasePaymentSummary(lease.id)
    // Nothing owed: the window opens anyway so the renter can pay ahead (kept as
    // credit); the server applies the agency's policy.
    payRentBalance.value = Math.max(0, summary?.balance ?? 0)
    payRentCurrency.value = summary?.currency || payRentCurrency.value
    showPayRent.value = true
  } catch {
    notify.error(t('renter.payment.balanceLoadFailed', 'Could not load your balance. Please try again.'))
  } finally {
    payRentLoading.value = false
  }
}

function handlePayRentInitiated(payment: PaymentResponse): void {
  showPayRent.value = false
  // Push-model provider (no redirect) — go to the in-app status/poll page.
  router.push({ name: 'renter-payment-status', params: { id: payment.id } })
}

const tabs = computed(() => [
  { id: 'overview' as const, label: t('renter.tabs.overview', 'Overview'), icon: BuildingOfficeIcon, badge: null },
  { id: 'payments' as const, label: t('renter.tabs.payments', 'Payments'), icon: CurrencyDollarIcon, badge: null },
  { id: 'maintenance' as const, label: t('renter.tabs.maintenance', 'Maintenance'), icon: WrenchScrewdriverIcon, badge: maintenanceActiveCount.value || null },
  { id: 'documents' as const, label: t('renter.tabs.documents', 'Documents'), icon: DocumentTextIcon, badge: null },
])

const documentTypes = computed(() => [
  { value: '', label: t('common.all', 'All') },
  { value: 'invoice', label: t('renter.documents.invoices', 'Invoices') },
  { value: 'receipt', label: t('renter.documents.receipts', 'Receipts') },
  { value: 'lease_agreement', label: t('renter.documents.leaseAgreement', 'Lease') },
])

const groupedDocuments = computed(() => {
  const groups = [
    { type: 'invoice', label: t('renter.documents.invoices', 'Invoices'), docs: [] as any[] },
    { type: 'receipt', label: t('renter.documents.receipts', 'Receipts'), docs: [] as any[] },
    { type: 'lease_agreement', label: t('renter.documents.leaseAgreement', 'Lease Agreement'), docs: [] as any[] },
  ]
  for (const doc of documents.value) {
    const docType = doc.document_type || doc.type || ''
    const group = groups.find(g => g.type === docType)
    if (group) {
      group.docs.push(doc)
    } else {
      // Unknown type — add to a catch-all at the end
      const other = groups.find(g => g.type === 'other')
      if (other) {
        other.docs.push(doc)
      } else {
        groups.push({ type: 'other', label: t('common.other', 'Other'), docs: [doc] })
      }
    }
  }
  return groups
})

const maintenanceTotalPages = computed(() => Math.ceil(maintenanceRequests.value.length / maintenancePageSize))
const paginatedMaintenance = computed(() => {
  const start = (maintenancePage.value - 1) * maintenancePageSize
  return maintenanceRequests.value.slice(start, start + maintenancePageSize)
})

// Whether any payment in the current view has a late fee applied
const hasPaymentsWithFees = computed(() =>
  payments.value.some(p => p.late_fee_applied)
)

const nextRentAmount = computed(() => {
  if (leases.value.length === 0) return 0
  if (dashboardNextPayment.value?.amount) return dashboardNextPayment.value.amount
  const lease = selectedLease.value
  return lease ? lease.rentAmount : 0
})

const nextRentDate = computed(() => {
  if (dashboardNextPayment.value?.due_date) {
    return formatDate(dashboardNextPayment.value.due_date)
  }
  if (leases.value.length === 0) return 'N/A'
  const lease = selectedLease.value
  if (!lease) return 'N/A'
  const now = new Date()
  const day = lease.paymentDay
  const nextMonth = now.getDate() >= day ? 1 : 0
  const nextPaymentDate = new Date(now.getFullYear(), now.getMonth() + nextMonth, day)
  return formatCalendarDate(nextPaymentDate, { format: { month: 'short', day: 'numeric' } })
})

// Urgency banner styling
const urgencyBannerStyles = computed(() => {
  if (!urgencyBanner.value) return ''
  switch (urgencyBanner.value.type) {
    case 'overdue': return 'bg-red-50 border border-red-200 text-red-800'
    case 'due_soon': return 'bg-orange-50 border border-orange-200 text-orange-800'
    case 'lease_expiring': return 'bg-yellow-50 border border-yellow-200 text-yellow-800'
    default: return 'bg-blue-50 border border-blue-200 text-blue-800'
  }
})

const urgencyBannerActionStyles = computed(() => {
  if (!urgencyBanner.value) return ''
  switch (urgencyBanner.value.type) {
    case 'overdue': return 'bg-red-600 text-white hover:bg-red-700'
    case 'due_soon': return 'bg-orange-600 text-white hover:bg-orange-700'
    default: return 'bg-yellow-600 text-white hover:bg-yellow-700'
  }
})

const urgencyBannerIcon = computed(() => {
  if (!urgencyBanner.value) return ExclamationTriangleIcon
  switch (urgencyBanner.value.type) {
    case 'overdue': return ExclamationCircleIcon
    case 'due_soon': return ExclamationTriangleIcon
    case 'lease_expiring': return CalendarIcon
    default: return InformationCircleIcon
  }
})

const leaseExpiryClass = computed(() => {
  const days = selectedLease.value?.daysUntilExpiry
  if (days == null) return 'text-gray-500'
  if (days < 0) return 'text-red-600 font-medium'
  if (days <= 30) return 'text-orange-600'
  return 'text-gray-500'
})

const leaseExpiryLabel = computed(() => {
  const days = selectedLease.value?.daysUntilExpiry
  if (days == null) return ''
  if (days < 0) return t('renter.lifecycle.leaseExpired', 'Lease expired')
  if (days === 0) return t('renter.lifecycle.expirestoday', 'Expires today')
  if (days === 1) return t('renter.lifecycle.expiresTomorrow', 'Expires tomorrow')
  return t('renter.lifecycle.daysRemaining', { days })
})

const recentActivity = computed(() => {
  const items: Array<{ icon: any; iconBg: string; text: string; time: string }> = []
  for (const payment of dashboardRecentPayments.value.slice(0, 3)) {
    items.push({
      icon: CheckCircleIcon,
      iconBg: payment.status === 'paid' ? 'bg-green-500' : 'bg-orange-500',
      text: `${t('renter.payment.title', 'Payment')} - ${formatCurrency(payment.amount || 0)} (${payment.status})`,
      time: payment.payment_date ? formatDate(payment.payment_date) : '',
    })
  }
  if (items.length === 0) {
    items.push({
      icon: InformationCircleIcon,
      iconBg: 'bg-blue-500',
      text: t('renter.dashboard.noRecentActivity', 'No recent activity'),
      time: '',
    })
  }
  return items
})

// ── Utilities ──────────────────────────────────────────
const formatCurrency = (amount: number, currency = getDefaultCurrency()) => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0
  }).format(amount)
}

const formatDate = (dateString: string) => {
  if (!dateString) return ''
  return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}

const formatDateShort = (dateString: string) => {
  if (!dateString) return ''
  return formatCalendarDate(dateString, { format: { month: 'short', year: 'numeric' } })
}

const formatPaymentMethod = (method?: string) => _formatPaymentMethod(method, t)

const getOrdinalNumber = (num: number) => {
  const suffixes = ['th', 'st', 'nd', 'rd']
  const v = num % 100
  return num + (suffixes[(v - 20) % 10] || suffixes[v] || suffixes[0])
}

const getLeaseStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    active: 'Active', expiring_soon: 'Expiring Soon', expired: 'Expired',
    terminated: 'Terminated', draft: 'Draft', pending_approval: 'Pending'
  }
  return statusMap[status] || status
}

const getPaymentStatusBadge = (status: string) => {
  const map: Record<string, string> = {
    paid: 'bg-green-100 text-green-800', completed: 'bg-green-100 text-green-800',
    pending: 'bg-yellow-100 text-yellow-800', overdue: 'bg-red-100 text-red-800',
    failed: 'bg-red-100 text-red-800', cancelled: 'bg-gray-100 text-gray-800',
  }
  return map[status] || 'bg-gray-100 text-gray-800'
}

const getMaintenanceStatusBadge = (status: string) => {
  const map: Record<string, string> = {
    submitted: 'bg-blue-100 text-blue-800', acknowledged: 'bg-blue-100 text-blue-800',
    in_progress: 'bg-yellow-100 text-yellow-800', assigned: 'bg-purple-100 text-purple-800',
    completed: 'bg-green-100 text-green-800', cancelled: 'bg-gray-100 text-gray-800',
    on_hold: 'bg-orange-100 text-orange-800',
  }
  return map[status] || 'bg-gray-100 text-gray-800'
}

const getMaintenancePriorityBadge = (priority: string) => {
  const map: Record<string, string> = {
    urgent: 'bg-red-100 text-red-800', high: 'bg-orange-100 text-orange-800',
    medium: 'bg-yellow-100 text-yellow-800', low: 'bg-green-100 text-green-800',
  }
  return map[priority] || 'bg-gray-100 text-gray-800'
}


// ── Data Fetching ──────────────────────────────────────
const dashboardLoaded = ref(false)

const fetchDashboardData = async () => {
  try {
    // Only show loading skeleton on very first load, not on re-mounts
    if (!dashboardLoaded.value) isLoading.value = true
    const home = await renterService.getMyHome()

    leases.value = (home.leases || []).map((l: any) => ({
      id: l.id || l.lease_id,
      leaseNumber: l.lease_number || '',
      propertyName: l.property_name,
      propertyAddress: l.property_address,
      unitNumber: l.unit_number,
      unitType: l.unit_type,
      floorNumber: l.floor_number,
      bedrooms: l.bedrooms,
      bathrooms: l.bathrooms,
      totalArea: l.total_area,
      daysUntilExpiry: l.days_until_expiry,
      status: l.status,
      rentAmount: l.monthly_rent_amount || l.rent_amount || l.monthly_rent || 0,
      paymentDay: l.payment_day || 1,
      startDate: l.start_date,
      endDate: l.end_date,
    }))

    if (leases.value.length > 0 && !selectedLeaseId.value) {
      selectedLeaseId.value = leases.value[0].id
    }

    urgencyBanner.value = home.urgency_banner || null
    maintenanceActiveCount.value = home.active_maintenance_count || 0
    notificationCount.value = home.unread_message_count || 0
    dashboardNextPayment.value = home.next_payment
    dashboardRecentPayments.value = home.recent_payments || []
    accountSummary.value = home.account_summary || null
    dashboardLoaded.value = true
  } catch (error) {
    console.error('Failed to fetch dashboard data:', error)
    // Don't clear existing data on timeout/error — keep stale data visible
  } finally {
    isLoading.value = false
  }
}

const fetchPayments = async () => {
  paymentsLoading.value = true
  try {
    const leaseId = selectedLease.value?.id
    const result = await renterService.getMyPayments({
      lease_id: leaseId,
      limit: 20,
    })
    // API returns { items: [...], total, page, ... } via SendPaginatedResponse
    payments.value = result.items || result.payments || []
    paymentsSummary.value = result.summary || null
  } catch (error) {
    console.error('Failed to fetch payments:', error)
  } finally {
    paymentsLoading.value = false
    paymentsFetched.value = true
  }
}

const fetchMaintenance = async () => {
  maintenanceLoading.value = true
  try {
    const result = await renterService.getMyMaintenance({ limit: 20 })
    // API returns { requests: [...], pagination } - unwrapped by the service
    maintenanceRequests.value = result.items || result.requests || []
  } catch (error) {
    console.error('Failed to fetch maintenance:', error)
  } finally {
    maintenanceLoading.value = false
    maintenanceFetched.value = true
  }
}


const fetchDocuments = async () => {
  documentsLoading.value = true
  try {
    const params: any = { limit: 50 }
    if (documentTypeFilter.value) params.type = documentTypeFilter.value
    const result = await renterService.getMyDocuments(params)
    documents.value = result.items || result.documents || result.data || []
  } catch (error) {
    console.error('Failed to fetch documents:', error)
    documents.value = []
  } finally {
    documentsLoading.value = false
    documentsFetched.value = true
  }
}

// Document preview modal state
const previewUrl = ref<string | null>(null)
const previewTitle = ref('')
const showPreviewModal = ref(false)
const previewLoading = ref(false)

const viewDocument = async (doc: any) => {
  const docId = doc.id || doc.document_id
  const docType = doc.document_type || doc.type || 'receipt'
  previewTitle.value = doc.title || doc.name || doc.document_number || 'Document'
  previewLoading.value = true
  showPreviewModal.value = true
  previewUrl.value = null

  try {
    const url = await renterService.downloadDocument(docId, docType)
    previewUrl.value = url || null
  } catch (error) {
    console.error('Failed to load document preview:', error)
    previewUrl.value = null
  } finally {
    previewLoading.value = false
  }
}

const closePreview = () => {
  showPreviewModal.value = false
  previewUrl.value = null
  previewTitle.value = ''
}

const downloadDocument = async (doc: any) => {
  try {
    const docId = doc.id || doc.document_id
    const docType = doc.document_type || doc.type || 'receipt'
    const url = await renterService.downloadDocument(docId, docType)
    if (url) {
      // Force download by creating a temporary link
      const link = document.createElement('a')
      link.href = url
      link.download = doc.title || doc.name || 'document'
      link.target = '_blank'
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
    }
  } catch (error) {
    console.error('Failed to download document:', error)
  }
}

// ── Tab data loading ───────────────────────────────────
watch(activeTab, (tab) => {
  if (tab === 'payments' && !paymentsFetched.value) fetchPayments()
  if (tab === 'maintenance' && !maintenanceFetched.value) fetchMaintenance()
  if (tab === 'documents' && !documentsFetched.value) fetchDocuments()
})

watch(selectedLeaseId, () => {
  // Refresh tab data when lease changes (reset fetched flags so data reloads)
  paymentsFetched.value = false
  documentsFetched.value = false
  if (activeTab.value === 'payments') fetchPayments()
  if (activeTab.value === 'documents') fetchDocuments()
})

// ── Lifecycle ──────────────────────────────────────────
onMounted(async () => {
  await fetchDashboardData()
  mobileMoneyGateways.load() // gate the "Pay Rent" button on enabled gateways
  // If the initial tab (from query param) needs data, fetch it now
  if (activeTab.value === 'payments' && !paymentsFetched.value) fetchPayments()
  if (activeTab.value === 'maintenance' && !maintenanceFetched.value) fetchMaintenance()
  if (activeTab.value === 'documents' && !documentsFetched.value) fetchDocuments()
})

useSSE({
  endpoint: 'renter-dashboard',
  events: ['payment-received', 'maintenance-update', 'message-received'],
  onEvent: () => {
    fetchDashboardData()
  },
})
</script>
