<template>
  <div class="owner-finances-view p-6">
    <!-- Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ $t('owner.finances.title') }}</h1>
          <p class="mt-1 text-sm text-gray-500">
            {{ $t('owner.portal.overview') }}
          </p>
        </div>
        <router-link :to="{ name: 'owner-portal-home' }" class="btn-outline">
          {{ $t('owner.portal.backToDashboard') }}
        </router-link>
      </div>
    </div>

    <!-- Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-8">
      <!-- Gross Collected -->
      <div class="card p-5 bg-green-50 border border-green-200">
        <p class="text-xs font-medium text-gray-500 uppercase">
          {{ $t('owner.finances.summary.totalCollected') }}
        </p>
        <p class="mt-1 text-xl font-semibold text-gray-900">
          {{ formatMoney(summaryPaidAmount) }}
        </p>
        <p v-if="paymentSummary?.paid_count" class="mt-0.5 text-xs text-gray-500">
          {{ paymentSummary.paid_count }} {{ $t('owner.finances.summary.payments') }}
        </p>
      </div>

      <!-- Expected (Pending) -->
      <div class="card p-5 bg-blue-50 border border-blue-200">
        <p class="text-xs font-medium text-gray-500 uppercase">
          {{ $t('owner.finances.summary.expectedRent') }}
        </p>
        <p class="mt-1 text-xl font-semibold text-gray-900">
          {{ formatMoney(summaryPendingAmount) }}
        </p>
        <p v-if="paymentSummary?.pending_count" class="mt-0.5 text-xs text-gray-500">
          {{ paymentSummary.pending_count }} {{ $t('owner.finances.summary.scheduled') }}
        </p>
      </div>

      <!-- Overdue -->
      <div class="card p-5" :class="summaryOverdueCount > 0 ? 'bg-red-50 border border-red-200' : 'bg-gray-50 border border-gray-200'">
        <p class="text-xs font-medium text-gray-500 uppercase">
          {{ $t('owner.finances.summary.overdue') }}
        </p>
        <p class="mt-1 text-xl font-semibold" :class="summaryOverdueCount > 0 ? 'text-red-600' : 'text-gray-900'">
          {{ summaryOverdueCount > 0 ? formatMoney(summaryOverdueAmount) : '—' }}
        </p>
        <p v-if="summaryOverdueCount > 0" class="mt-0.5 text-xs text-red-600">
          {{ summaryOverdueCount }} {{ $t('owner.finances.summary.overdueItems') }}
        </p>
      </div>

      <!-- Collection Rate -->
      <div class="card p-5 bg-purple-50 border border-purple-200">
        <p class="text-xs font-medium text-gray-500 uppercase">
          {{ $t('owner.finances.summary.collectionRate') }}
        </p>
        <p class="mt-1 text-xl font-semibold text-gray-900">
          {{ collectionRateFormatted }}
        </p>
        <p class="mt-0.5 text-xs text-gray-500">
          {{ $t('owner.finances.summary.currentYear') }}
        </p>
      </div>
    </div>

    <!-- Tab Bar -->
    <div class="border-b border-gray-200 mb-6">
      <nav class="-mb-px flex space-x-8" :aria-label="$t('owner.finances.title')">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          class="whitespace-nowrap py-4 px-1 text-sm font-medium transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500"
          :class="
            activeTab === tab.id
              ? 'border-b-2 border-primary-500 text-primary-600'
              : 'border-b-2 border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
          "
          :aria-current="activeTab === tab.id ? 'page' : undefined"
          @click="selectTab(tab.id)"
        >
          {{ $t(tab.labelKey) }}
        </button>
      </nav>
    </div>

    <!-- ===== PAYMENTS TAB ===== -->
    <div v-show="activeTab === 'payments'">
      <!-- Filters -->
      <div class="card mb-6">
        <div class="p-4">
          <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
            <!-- Status Filter -->
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">
                {{ $t('owner.portal.filters.status') }}
              </label>
              <select
                v-model="paymentsFilters.status"
                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
                @change="applyPaymentsFilters"
              >
                <option value="">{{ $t('owner.portal.filters.allStatuses') }}</option>
                <option value="paid">{{ $t('owner.portal.paymentStatuses.paid') }}</option>
                <option value="pending">{{ $t('owner.portal.paymentStatuses.pending') }}</option>
                <option value="overdue">{{ $t('owner.portal.paymentStatuses.overdue') }}</option>
                <option value="partial">{{ $t('owner.portal.paymentStatuses.partial') }}</option>
              </select>
            </div>

            <!-- Property Filter -->
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">
                {{ $t('owner.portal.filters.property') }}
              </label>
              <select
                v-model="paymentsFilters.property_id"
                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
                @change="applyPaymentsFilters"
              >
                <option value="">{{ $t('owner.portal.filters.allProperties') }}</option>
              </select>
            </div>

            <!-- Month Filter -->
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">
                {{ $t('owner.portal.filters.month') }}
              </label>
              <input
                v-model="paymentsFilters.month_year"
                type="month"
                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
                @change="applyPaymentsFilters"
              />
            </div>

            <!-- Clear Filters -->
            <div class="flex items-end">
              <button
                type="button"
                class="w-full btn-outline"
                @click="clearPaymentsFilters"
              >
                {{ $t('owner.portal.filters.clearFilters') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Payments Table Card -->
      <div class="card">
        <div class="overflow-x-auto">
          <!-- Loading Skeleton -->
          <div v-if="paymentsLoading" class="p-6 space-y-3" aria-busy="true" :aria-label="$t('owner.portal.loading')">
            <div v-for="i in 5" :key="i" class="animate-pulse flex space-x-4">
              <div class="flex-1 h-4 bg-gray-200 rounded"></div>
              <div class="w-24 h-4 bg-gray-200 rounded"></div>
              <div class="w-24 h-4 bg-gray-200 rounded"></div>
              <div class="w-20 h-4 bg-gray-200 rounded"></div>
              <div class="w-16 h-4 bg-gray-200 rounded"></div>
            </div>
          </div>

          <!-- Error State -->
          <div v-else-if="paymentsError" class="text-center py-12">
            <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" aria-hidden="true" />
            <h3 class="text-lg font-medium text-gray-900 mb-2">
              {{ $t('owner.portal.error') }}
            </h3>
            <p class="text-sm text-gray-500 mb-4">{{ paymentsError }}</p>
            <button type="button" class="btn-primary" @click="loadPaymentsTab">
              {{ $t('owner.portal.retry') }}
            </button>
          </div>

          <!-- Payments Table -->
          <table v-else-if="payments.length > 0" class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.portal.table.property') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.portal.table.renter') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.portal.table.period') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.portal.table.amount') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.portal.table.status') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.portal.table.leasePeriod') }}
                </th>
                <th scope="col" class="relative px-6 py-3">
                  <span class="sr-only">{{ $t('owner.portal.table.viewDetails') }}</span>
                </th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr
                v-for="payment in payments"
                :key="payment.id"
                class="hover:bg-gray-50 transition-colors"
              >
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center">
                    <BuildingOfficeIcon class="h-5 w-5 text-gray-400 mr-2 flex-shrink-0" aria-hidden="true" />
                    <span class="text-sm font-medium text-gray-900">
                      {{ payment.property_address }}
                    </span>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                  {{ titledName(payment.renter_display_name, payment.renter_salutation, t) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                  {{ formatMonthYear(payment.month_year) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="text-sm font-semibold text-gray-900">
                    {{ formatMoney(payment.monthly_rent_amount) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="getPaymentStatusBadge(payment.payment_status)"
                  >
                    {{ $t(`owner.portal.paymentStatuses.${payment.payment_status}`) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ formatDate(payment.lease_start_date) }} - {{ formatDate(payment.lease_end_date) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                  <button
                    type="button"
                    class="text-primary-600 hover:text-primary-900"
                    @click="viewPaymentDetails(payment)"
                  >
                    {{ $t('owner.portal.table.viewDetails') }}
                  </button>
                </td>
              </tr>
            </tbody>
          </table>

          <!-- Empty State -->
          <div v-else class="text-center py-12">
            <CurrencyDollarIcon class="h-16 w-16 text-gray-400 mx-auto mb-4" aria-hidden="true" />
            <h3 class="text-lg font-medium text-gray-900 mb-2">
              {{ $t('owner.portal.noPayments') }}
            </h3>
            <p class="text-sm text-gray-500">{{ $t('owner.portal.noPaymentsDesc') }}</p>
          </div>
        </div>

        <!-- Pagination -->
        <div v-if="payments.length > 0" class="px-6 py-4 border-t border-gray-200">
          <div class="flex items-center justify-between">
            <p class="text-sm text-gray-500">
              {{
                $t('owner.portal.pagination.showing', {
                  from: (paymentsCurrentPage - 1) * paymentsPageSize + 1,
                  to: Math.min(paymentsCurrentPage * paymentsPageSize, paymentsTotalRecords),
                  total: paymentsTotalRecords
                })
              }}
            </p>
            <div class="flex space-x-2">
              <button
                type="button"
                :disabled="paymentsCurrentPage === 1"
                class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                @click="previousPaymentsPage"
              >
                {{ $t('owner.portal.pagination.previous') }}
              </button>
              <button
                type="button"
                :disabled="paymentsCurrentPage >= paymentsTotalPages"
                class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                @click="nextPaymentsPage"
              >
                {{ $t('owner.portal.pagination.next') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- ===== STATEMENTS TAB ===== -->
    <div v-show="activeTab === 'statements'">
      <!-- Loading Skeleton -->
      <div v-if="statementsLoading" class="card p-6 space-y-3" aria-busy="true" :aria-label="$t('owner.portal.loading')">
        <div v-for="i in 5" :key="i" class="animate-pulse flex space-x-4">
          <div class="w-28 h-4 bg-gray-200 rounded"></div>
          <div class="flex-1 h-4 bg-gray-200 rounded"></div>
          <div class="w-20 h-4 bg-gray-200 rounded"></div>
          <div class="w-24 h-4 bg-gray-200 rounded"></div>
          <div class="w-16 h-4 bg-gray-200 rounded"></div>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="statementsError" class="card text-center py-12">
        <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" aria-hidden="true" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('owner.portal.error') }}</h3>
        <p class="text-sm text-gray-500 mb-4">{{ statementsError }}</p>
        <button type="button" class="btn-primary" @click="loadStatementsTab">
          {{ $t('owner.portal.retry') }}
        </button>
      </div>

      <!-- Empty State -->
      <div v-else-if="statements.length === 0" class="card text-center py-12">
        <DocumentTextIcon class="h-16 w-16 text-gray-400 mx-auto mb-4" aria-hidden="true" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">
          {{ $t('owner.finances.noStatements') }}
        </h3>
      </div>

      <!-- Statements Table -->
      <div v-else class="card overflow-hidden">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.financial.statementNumber') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.financial.period') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.financial.type') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.financial.grossAmount') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.financial.netAmount') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.portal.table.status') }}
              </th>
              <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                <span class="sr-only">{{ $t('owner.properties.actions') }}</span>
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="statement in statements"
              :key="statement.id"
              class="hover:bg-gray-50 transition-colors"
            >
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                {{ getStatementNumber(statement) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ formatStatementPeriod(statement) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ getStatementType(statement) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ formatMoney(getStatementGross(statement)) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm font-semibold text-gray-900">
                {{ formatMoney(getStatementNet(statement)) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="getStatementStatusClass(getStatementStatus(statement))">
                  {{ getStatementStatus(statement) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <div class="flex items-center justify-end gap-3">
                  <!-- View -->
                  <button
                    type="button"
                    class="text-primary-600 hover:text-primary-900"
                    :title="$t('owner.financial.viewStatement')"
                    :aria-label="$t('owner.financial.viewStatement')"
                    @click="viewStatement(statement)"
                  >
                    <EyeIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  <!-- Download -->
                  <button
                    v-if="hasDocumentPath(statement)"
                    type="button"
                    class="text-primary-600 hover:text-primary-900"
                    :title="$t('owner.financial.downloadStatement')"
                    :aria-label="$t('owner.financial.downloadStatement')"
                    @click="downloadStatement(statement)"
                  >
                    <ArrowDownTrayIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  <!-- Send -->
                  <button
                    v-if="isStatementSendable(statement)"
                    type="button"
                    class="text-green-600 hover:text-green-900"
                    :title="$t('owner.financial.sendStatement')"
                    :aria-label="$t('owner.financial.sendStatement')"
                    @click="sendStatement(statement)"
                  >
                    <PaperAirplaneIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Send Statement Modal -->
      <div
        v-if="sendingStatement !== null"
        class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
        role="dialog"
        aria-modal="true"
        :aria-label="$t('owner.financial.sendStatement')"
        @click.self="sendingStatement = null"
      >
        <div class="bg-white rounded-lg shadow-xl max-w-md w-full p-6" @click.stop>
          <h3 class="text-lg font-medium text-gray-900 mb-4">
            {{ $t('owner.financial.sendStatement') }}
          </h3>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('owner.financial.deliveryMethod') }}
              </label>
              <select
                v-model="sendMethod"
                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option value="email">{{ $t('owner.financial.sendByEmail') }}</option>
                <option value="whatsapp">{{ $t('owner.financial.sendByWhatsApp') }}</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('owner.financial.format') }}
              </label>
              <select
                v-model="sendFormat"
                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option value="pdf">PDF</option>
                <option value="html">HTML</option>
              </select>
            </div>
          </div>
          <div class="mt-6 flex justify-end space-x-3">
            <button
              type="button"
              class="px-4 py-2 text-gray-700 hover:text-gray-900 font-medium"
              @click="sendingStatement = null"
            >
              {{ $t('owner.cancel') }}
            </button>
            <button
              type="button"
              :disabled="sendingInProgress"
              class="px-4 py-2 bg-primary-600 text-white rounded-md hover:bg-primary-700 disabled:opacity-50 font-medium"
              @click="confirmSendStatement"
            >
              {{ sendingInProgress ? $t('owner.portal.loading') : $t('owner.financial.send') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- ===== EXPENSES TAB ===== -->
    <div v-show="activeTab === 'expenses'">
      <!-- Loading Skeleton -->
      <div v-if="expensesLoading" class="space-y-6" aria-busy="true" :aria-label="$t('owner.portal.loading')">
        <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
          <div v-for="i in 4" :key="i" class="card p-4 animate-pulse">
            <div class="h-3 bg-gray-200 rounded w-2/3 mb-3"></div>
            <div class="h-6 bg-gray-200 rounded w-1/2"></div>
          </div>
        </div>
        <div class="card p-6 space-y-3">
          <div v-for="i in 5" :key="i" class="animate-pulse flex space-x-4">
            <div class="w-24 h-4 bg-gray-200 rounded"></div>
            <div class="w-28 h-4 bg-gray-200 rounded"></div>
            <div class="flex-1 h-4 bg-gray-200 rounded"></div>
            <div class="w-20 h-4 bg-gray-200 rounded"></div>
          </div>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="expensesError" class="card text-center py-12">
        <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" aria-hidden="true" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('owner.portal.error') }}</h3>
        <p class="text-sm text-gray-500 mb-4">{{ expensesError }}</p>
        <button type="button" class="btn-primary" @click="loadExpensesTab">
          {{ $t('owner.portal.retry') }}
        </button>
      </div>

      <template v-else>
        <!-- Expense Summary Cards -->
        <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
          <div class="card p-4">
            <p class="text-xs font-medium text-gray-500 uppercase tracking-wider mb-1">
              {{ $t('owner.finances.expenses.commission') }}
            </p>
            <p class="text-xl font-semibold text-gray-900">
              {{ formatMoney(expenseSummary.commission) }}
            </p>
          </div>
          <div class="card p-4">
            <p class="text-xs font-medium text-gray-500 uppercase tracking-wider mb-1">
              {{ $t('owner.finances.expenses.works') }}
            </p>
            <p class="text-xl font-semibold text-gray-900">
              {{ formatMoney(expenseSummary.works) }}
            </p>
          </div>
          <div class="card p-4">
            <p class="text-xs font-medium text-gray-500 uppercase tracking-wider mb-1">
              {{ $t('owner.finances.expenses.taxes') }}
            </p>
            <p class="text-xl font-semibold text-gray-900">
              {{ formatMoney(expenseSummary.taxes) }}
            </p>
          </div>
          <div class="card p-4">
            <p class="text-xs font-medium text-gray-500 uppercase tracking-wider mb-1">
              {{ $t('owner.finances.expenses.other') }}
            </p>
            <p class="text-xl font-semibold text-gray-900">
              {{ formatMoney(expenseSummary.other) }}
            </p>
          </div>
        </div>

        <!-- Expenses Filters -->
        <div class="card mb-4">
          <div class="p-4">
            <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
              <!-- Property Filter -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ $t('owner.portal.filters.property') }}
                </label>
                <select
                  v-model="expensesFilters.property_id"
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
                  @change="applyExpensesFilters"
                >
                  <option value="">{{ $t('owner.portal.filters.allProperties') }}</option>
                </select>
              </div>

              <!-- From Date -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ $t('owner.financial.startDate') }}
                </label>
                <input
                  v-model="expensesFilters.from_date"
                  type="date"
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
                  @change="applyExpensesFilters"
                />
              </div>

              <!-- To Date -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ $t('owner.financial.endDate') }}
                </label>
                <input
                  v-model="expensesFilters.to_date"
                  type="date"
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
                  @change="applyExpensesFilters"
                />
              </div>
            </div>
          </div>
        </div>

        <!-- Expenses Table -->
        <div class="card overflow-hidden">
          <!-- Empty State -->
          <div v-if="expenseRows.length === 0" class="text-center py-12">
            <BanknotesIcon class="h-16 w-16 text-gray-400 mx-auto mb-4" aria-hidden="true" />
            <h3 class="text-lg font-medium text-gray-900 mb-2">
              {{ $t('owner.finances.noExpenses') }}
            </h3>
          </div>

          <table v-else class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.financial.date') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.financial.category') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.financial.description') }}
                </th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('owner.financial.totalAmount') }}
                </th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr
                v-for="expense in expenseRows"
                :key="expense.id"
                class="hover:bg-gray-50 transition-colors"
              >
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                  {{ formatDate(expense.expenseDate) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800">
                    {{ formatExpenseCategory(expense.category) }}
                  </span>
                </td>
                <td class="px-6 py-4 text-sm text-gray-900">
                  {{ expense.description }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-semibold text-gray-900">
                  {{ formatMoney(expense.amountValue) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { formatCalendarDate } from '@/utils/date'
import {
  CurrencyDollarIcon,
  BuildingOfficeIcon,
  ExclamationTriangleIcon,
  DocumentTextIcon,
  EyeIcon,
  ArrowDownTrayIcon,
  PaperAirplaneIcon,
  BanknotesIcon
} from '@heroicons/vue/24/outline'
import { useOwnerPortal } from '@/composables/useOwnerPortal'
import { ownerFinancialService } from '@/services/ownerFinancialService'
import { useAuthStore } from '@/stores/auth'
import { formatMoney } from '@/utils/currency'
import type { TenantPaymentStatus, PaymentStatusFilters } from '@/types/ownerPortal'
import type { MonthlyStatement, FinancialSummary, ExpenseCategory } from '@/types/ownerFinancial'
import type { SendStatementRequest } from '@/services/ownerFinancialService'

// ===== Tab types =====
type TabId = 'payments' | 'statements' | 'expenses'

interface TabConfig {
  id: TabId
  labelKey: string
}

/**
 * The REST API returns snake_case properties; the TypeScript MonthlyStatement
 * model uses camelCase. This interface covers the fields we access that are
 * specific to the raw API response shape.
 */
interface StatementApiShape {
  statement_number?: string
  statement_type?: string
  gross_rental_income?: number
  net_amount?: number
  document_path?: string
  status?: string
  period?: {
    start_date?: string
    end_date?: string
    month?: number
    year?: number
  }
}

/** Normalised row used in the expenses table. */
interface ExpenseRow {
  id: string
  expenseDate: string
  category: string
  description: string
  /** Numeric value extracted from the Money object. */
  amountValue: number
}

// ===== Composables / stores =====
const { t, locale } = useI18n()
const authStore = useAuthStore()

const {
  payments,
  paymentsLoading,
  paymentsError,
  paymentSummary,
  totalPaidAmount,
  totalOverdueAmount,
  fetchPayments,
  fetchOverduePayments
} = useOwnerPortal()

// ===== Tab config =====
const tabs: TabConfig[] = [
  { id: 'payments', labelKey: 'owner.finances.tabs.payments' },
  { id: 'statements', labelKey: 'owner.finances.tabs.statements' },
  { id: 'expenses', labelKey: 'owner.finances.tabs.expenses' }
]

const activeTab = ref<TabId>('payments')

/** Track which tabs have already been loaded to avoid redundant fetches. */
const loadedTabs = ref<Set<TabId>>(new Set())

// ===== Payments state =====
const paymentsFilters = ref<PaymentStatusFilters & { month_year?: string }>({
  status: undefined,
  property_id: undefined,
  month_year: undefined
})
const paymentsCurrentPage = ref(1)
const paymentsPageSize = ref(20)
const paymentsTotalRecords = ref(0)

const paymentsTotalPages = computed(() =>
  Math.ceil(paymentsTotalRecords.value / paymentsPageSize.value)
)

// Use backend aggregate summary when available, fallback to page-level computeds
const summaryPaidAmount = computed(() => paymentSummary.value?.total_paid_amount ?? totalPaidAmount.value)
const summaryOverdueAmount = computed(() => paymentSummary.value?.total_overdue_amount ?? totalOverdueAmount.value)
const summaryPendingAmount = computed(() => paymentSummary.value?.total_pending_amount ?? 0)
const summaryOverdueCount = computed(() => paymentSummary.value?.overdue_count ?? 0)

const collectionRateFormatted = computed(() => {
  const paid = summaryPaidAmount.value
  const total = paid + summaryPendingAmount.value + summaryOverdueAmount.value
  if (total === 0) return '—'
  return Math.round((paid / total) * 100) + '%'
})

// ===== Statements state =====
const statements = ref<MonthlyStatement[]>([])
const statementsLoading = ref(false)
const statementsError = ref<string | null>(null)
const sendingStatement = ref<MonthlyStatement | null>(null)
const sendMethod = ref<'email' | 'whatsapp' | 'sms'>('email')
const sendFormat = ref<'pdf' | 'html'>('pdf')
const sendingInProgress = ref(false)

// ===== Expenses state =====
const financialSummary = ref<FinancialSummary | null>(null)
const expensesLoading = ref(false)
const expensesError = ref<string | null>(null)
const expensesFilters = ref<{ property_id: string; from_date: string; to_date: string }>({
  property_id: '',
  from_date: '',
  to_date: ''
})

/**
 * Derive a flat list of expense rows from the financial summary's
 * expensesByCategory map. Only categories with a non-zero amount are shown.
 */
const expenseRows = computed<ExpenseRow[]>(() => {
  if (!financialSummary.value?.expensesByCategory) return []
  return Object.entries(financialSummary.value.expensesByCategory)
    .filter(([, money]) => money.amount > 0)
    .map(([category, money], index) => ({
      id: `expense-${index}`,
      expenseDate: financialSummary.value?.period.startDate ?? '',
      category,
      description: category.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase()),
      amountValue: money.amount
    }))
})

const expenseSummary = computed(() => {
  const byCategory = financialSummary.value?.expensesByCategory ?? {}
  const get = (cats: ExpenseCategory[]) =>
    cats.reduce((sum, c) => sum + (byCategory[c]?.amount ?? 0), 0)
  return {
    commission: get(['MANAGEMENT_FEES']),
    works: get(['MAINTENANCE', 'REPAIRS']),
    taxes: get(['PROPERTY_TAXES']),
    other: get(['LEGAL_FEES', 'INSURANCE', 'UTILITIES', 'SECURITY', 'CLEANING', 'ADVERTISING', 'OTHER'])
  }
})

// ===== Owner ID =====
const ownerId = computed<string>(() => {
  const user = authStore.user as Record<string, unknown> | null
  return (user?.id as string) ?? ''
})

// ===== Tab navigation =====
const selectTab = (tabId: TabId): void => {
  activeTab.value = tabId
  if (!loadedTabs.value.has(tabId)) {
    if (tabId === 'statements') loadStatementsTab()
    else if (tabId === 'expenses') loadExpensesTab()
  }
}

// ===== Payment methods =====
const loadPaymentsTab = async (): Promise<void> => {
  const filterParams: PaymentStatusFilters = {
    ...paymentsFilters.value,
    page: paymentsCurrentPage.value,
    limit: paymentsPageSize.value
  }

  // Strip empty-string values before sending to the API.
  const cleaned = Object.fromEntries(
    Object.entries(filterParams).filter(([, v]) => v !== '' && v !== undefined)
  ) as PaymentStatusFilters

  const response = await fetchPayments(cleaned)
  paymentsTotalRecords.value = response.pagination?.total ?? payments.value.length
  loadedTabs.value.add('payments')
}

const applyPaymentsFilters = async (): Promise<void> => {
  paymentsCurrentPage.value = 1
  await loadPaymentsTab()
}

const clearPaymentsFilters = async (): Promise<void> => {
  paymentsFilters.value = { status: undefined, property_id: undefined, month_year: undefined }
  paymentsCurrentPage.value = 1
  await loadPaymentsTab()
}

const nextPaymentsPage = async (): Promise<void> => {
  if (paymentsCurrentPage.value < paymentsTotalPages.value) {
    paymentsCurrentPage.value++
    await loadPaymentsTab()
  }
}

const previousPaymentsPage = async (): Promise<void> => {
  if (paymentsCurrentPage.value > 1) {
    paymentsCurrentPage.value--
    await loadPaymentsTab()
  }
}

// Intentionally unused parameter — placeholder for future detail view.
const viewPaymentDetails = (_payment: TenantPaymentStatus): void => { /* no-op */ }

// ===== Statement accessors =====
// These helpers normalise access to both camelCase (TS model) and snake_case
// (API response) field names so TypeScript remains happy without unsafe casts
// in the template.

const asApiShape = (s: MonthlyStatement): StatementApiShape =>
  s as unknown as StatementApiShape

const getStatementNumber = (s: MonthlyStatement): string =>
  asApiShape(s).statement_number ?? s.statementNumber ?? '-'

const getStatementType = (s: MonthlyStatement): string =>
  asApiShape(s).statement_type ?? ''

const getStatementGross = (s: MonthlyStatement): number => {
  const api = asApiShape(s)
  if (api.gross_rental_income !== undefined) return api.gross_rental_income
  return s.totalRentCollected?.amount ?? 0
}

const getStatementNet = (s: MonthlyStatement): number => {
  const api = asApiShape(s)
  if (api.net_amount !== undefined) return api.net_amount
  return s.netAmount?.amount ?? 0
}

const getStatementStatus = (s: MonthlyStatement): string =>
  asApiShape(s).status ?? (s.status as string) ?? ''

const hasDocumentPath = (s: MonthlyStatement): boolean =>
  Boolean(asApiShape(s).document_path ?? s.pdfUrl)

const isStatementSendable = (s: MonthlyStatement): boolean => {
  const status = getStatementStatus(s)
  return status === 'issued' || status === 'finalized' || status === 'GENERATED' || status === 'SENT'
}

// ===== Statement methods =====
const loadStatementsTab = async (): Promise<void> => {
  if (!ownerId.value) {
    statementsError.value = 'Owner ID not available'
    return
  }
  statementsLoading.value = true
  statementsError.value = null
  try {
    const response = await ownerFinancialService.listStatements(ownerId.value, {
      sort_by: 'period_start_date',
      sort_order: 'desc',
      limit: 50
    })
    // Exclude auto-generated draft statements from the owner's view.
    statements.value = response.statements.filter(
      (s) => getStatementStatus(s).toLowerCase() !== 'draft'
    )
    loadedTabs.value.add('statements')
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : undefined
    statementsError.value = message ?? t('owner.financial.loadStatementsFailed')
  } finally {
    statementsLoading.value = false
  }
}

const viewStatement = (statement: MonthlyStatement): void => {
  const url = asApiShape(statement).document_path ?? statement.pdfUrl
  if (url) window.open(url, '_blank')
}

const downloadStatement = (statement: MonthlyStatement): void => {
  const url = asApiShape(statement).document_path ?? statement.pdfUrl
  if (url) window.open(url, '_blank')
}

const sendStatement = (statement: MonthlyStatement): void => {
  sendingStatement.value = statement
}

const confirmSendStatement = async (): Promise<void> => {
  if (!sendingStatement.value || !ownerId.value) return
  sendingInProgress.value = true
  try {
    const req: SendStatementRequest = {
      delivery_method: sendMethod.value,
      format: sendFormat.value
    }
    await ownerFinancialService.sendStatement(ownerId.value, sendingStatement.value.id, req)
    sendingStatement.value = null
    await loadStatementsTab()
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : undefined
    statementsError.value = message ?? t('owner.financial.sendStatementFailed')
  } finally {
    sendingInProgress.value = false
  }
}

// ===== Expenses methods =====
const loadExpensesTab = async (): Promise<void> => {
  if (!ownerId.value) {
    expensesError.value = 'Owner ID not available'
    return
  }
  expensesLoading.value = true
  expensesError.value = null
  try {
    const summary = await ownerFinancialService.getFinancialSummary(ownerId.value, {
      period_start: expensesFilters.value.from_date || undefined,
      period_end: expensesFilters.value.to_date || undefined
    })
    financialSummary.value = summary
    loadedTabs.value.add('expenses')
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : undefined
    expensesError.value = message ?? t('owner.portal.error')
  } finally {
    expensesLoading.value = false
  }
}

const applyExpensesFilters = async (): Promise<void> => {
  loadedTabs.value.delete('expenses')
  await loadExpensesTab()
}

// ===== Formatting helpers =====
const getPaymentStatusBadge = (status: string): string => {
  const badgeMap: Record<string, string> = {
    paid: 'bg-green-100 text-green-800',
    pending: 'bg-yellow-100 text-yellow-800',
    overdue: 'bg-red-100 text-red-800',
    partial: 'bg-orange-100 text-orange-800'
  }
  return badgeMap[status] ?? 'bg-gray-100 text-gray-800'
}

const getStatementStatusClass = (status: string): string => {
  const base = 'inline-flex px-2 py-1 text-xs font-semibold rounded-full'
  const colors: Record<string, string> = {
    paid: `${base} bg-green-100 text-green-800`,
    sent: `${base} bg-yellow-100 text-yellow-800`,
    SENT: `${base} bg-yellow-100 text-yellow-800`,
    finalized: `${base} bg-blue-100 text-blue-800`,
    issued: `${base} bg-blue-100 text-blue-800`,
    GENERATED: `${base} bg-blue-100 text-blue-800`,
    draft: `${base} bg-gray-100 text-gray-800`,
    DRAFT: `${base} bg-gray-100 text-gray-800`
  }
  return colors[status] ?? `${base} bg-gray-100 text-gray-800`
}

const formatDate = (dateString: string): string => {
  return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}

const formatMonthYear = (monthYear: string): string => {
  if (!monthYear) return '-'
  const [year, month] = monthYear.split('-')
  return formatCalendarDate(new Date(Date.UTC(parseInt(year, 10), parseInt(month, 10) - 1, 1)), { format: { month: 'long', year: 'numeric' } })
}

const formatStatementPeriod = (statement: MonthlyStatement): string => {
  const api = asApiShape(statement)
  const period = api.period

  if (period?.start_date && period?.end_date) {
    const start = new Date(period.start_date)
    const end = new Date(period.end_date)
    if (!isNaN(start.getTime()) && !isNaN(end.getTime())) {
      return `${formatCalendarDate(start)} - ${formatCalendarDate(end)}`
    }
  }
  if (period?.month && period?.year) {
    return formatCalendarDate(new Date(Date.UTC(period.year, period.month - 1, 1)), { format: { month: 'long', year: 'numeric' } })
  }
  // Fallback to the TS model's month/year fields
  if (statement.month && statement.year) {
    return formatCalendarDate(new Date(Date.UTC(statement.year, statement.month - 1, 1)), { format: { month: 'long', year: 'numeric' } })
  }
  return '-'
}

const formatExpenseCategory = (category: string): string =>
  category.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase())

// ===== Lifecycle =====
onMounted(async () => {
  await Promise.all([loadPaymentsTab(), fetchOverduePayments()])
})
</script>
