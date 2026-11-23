<template>
  <div class="space-y-6">
    <!-- Dashboard Header -->
    <div class="bg-white shadow rounded-lg p-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">
            {{ t('paymentCenter.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500">
            {{ t('paymentCenter.subtitle') }}
          </p>
        </div>
        <div class="flex items-center space-x-3">
          <!-- Period Selector -->
          <div data-testid="period-selector" class="flex items-center space-x-2">
            <select
              v-model="selectedMonth"
              @change="updatePeriod"
              class="rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            >
              <option
                v-for="month in months"
                :key="month.value"
                :value="month.value"
              >
                {{ month.label }}
              </option>
            </select>
            <select
              v-model="selectedYear"
              @change="updatePeriod"
              class="rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            >
              <option
                v-for="year in years"
                :key="year"
                :value="year"
              >
                {{ year }}
              </option>
            </select>
          </div>
          
          <!-- Actions -->
          <button
            data-testid="create-payment-batch-btn"
            @click="openBatchPreview"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            <PlusIcon class="h-4 w-4 mr-2" />
            {{ t('financial.dashboard.createBatch') }}
          </button>
          
          <button
            @click="refreshDashboard"
            :disabled="loading"
            class="inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <ArrowPathIcon 
              class="h-4 w-4 mr-2" 
              :class="{ 'animate-spin': loading }"
            />
            {{ t('common.refresh') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading && !dashboardData" data-testid="loading" class="text-center py-12">
      <div class="inline-flex items-center">
        <ArrowPathIcon class="h-5 w-5 animate-spin text-blue-500 mr-2" />
        <span class="text-gray-600">{{ t('common.loading') }}</span>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="storeError" class="bg-red-50 border border-red-200 rounded-md p-4">
      <div class="flex">
        <ExclamationTriangleIcon class="h-5 w-5 text-red-400 mt-0.5 mr-3" />
        <div>
          <h3 class="text-sm font-medium text-red-800">
            {{ t('financial.dashboard.error.title') }}
          </h3>
          <p class="mt-1 text-sm text-red-700">
            {{ t('financial.dashboard.error.generic') }}
          </p>
          <button
            @click="clearErrors"
            class="mt-2 text-sm text-red-600 hover:text-red-500 underline"
          >
            {{ t('common.dismiss') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Dashboard Content -->
    <div v-else-if="dashboardData" class="space-y-6">

      <!-- P0a: Empty-period banner — shown when no transactions found for the period -->
      <div
        v-if="kpiEmptyPeriod && !showAllTime"
        data-testid="empty-period-banner"
        class="bg-yellow-50 border border-yellow-200 rounded-md p-4"
      >
        <div class="flex items-center justify-between">
          <div class="flex items-center">
            <ExclamationTriangleIcon class="h-5 w-5 text-yellow-400 mr-3 flex-shrink-0" />
            <p class="text-sm text-yellow-800">
              {{ t('paymentCenter.kpi.noDataForPeriod') }}
            </p>
          </div>
          <button
            data-testid="view-all-time-btn"
            @click="switchToAllTime"
            class="ml-4 text-sm font-medium text-yellow-700 hover:text-yellow-900 underline whitespace-nowrap"
          >
            {{ t('paymentCenter.kpi.viewAllTime') }}
          </button>
        </div>
      </div>

      <!-- Key Metrics Cards — P0a: use effectiveKPI (real data from financial.transactions) -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        <!-- Total Rent Collected -->
        <MetricCard
          dataTestId="metric-card-rent-collected"
          :title="t('financial.metrics.totalRentCollected')"
          :value="effectiveKPI ? formatMoney(effectiveKPI.total_rent_collected) : formatMoney(dashboardData?.totalRentCollected)"
          :description="statementsCountLabel"
          color="blue"
          icon="CurrencyDollarIcon"
          :clickable="true"
          @click="navigateToStatements()"
        />

        <!-- Total Commissions -->
        <MetricCard
          dataTestId="metric-card-commissions"
          :title="t('financial.metrics.totalCommissions')"
          :value="effectiveKPI ? formatMoney(effectiveKPI.total_commissions) : formatMoney(dashboardData?.totalCommissions)"
          :description="statementsCountLabel"
          color="green"
          icon="ChartBarIcon"
          :clickable="true"
          @click="navigateToStatements()"
        />

        <!-- Total Expenses -->
        <MetricCard
          dataTestId="metric-card-expenses"
          :title="t('financial.metrics.totalExpenses')"
          :value="effectiveKPI ? formatMoney(effectiveKPI.total_expenses) : formatMoney(dashboardData?.totalExpenses)"
          :description="statementsCountLabel"
          color="orange"
          icon="ReceiptPercentIcon"
          :clickable="true"
          @click="navigateToStatements()"
        />

        <!-- Net Revenue -->
        <MetricCard
          dataTestId="metric-card-net-revenue"
          :title="t('financial.metrics.netRevenue')"
          :value="effectiveKPI ? formatMoney(effectiveKPI.net_revenue) : formatMoney(dashboardData?.netRevenue)"
          :description="statementsCountLabel"
          color="purple"
          icon="TrendingUpIcon"
          :clickable="true"
          @click="navigateToStatements()"
        />
      </div>

      <!-- Per-Owner Breakdown -->
      <div
        v-if="dashboardData.statementBreakdown?.length"
        data-testid="statement-breakdown"
        class="bg-white shadow rounded-lg p-6"
      >
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg font-medium text-gray-900">
            {{ t('financial.dashboard.ownerBreakdown', { count: dashboardData.statementBreakdown.length }) }}
          </h2>
          <button
            class="text-sm text-blue-600 hover:text-blue-800 font-medium"
            @click="navigateToStatements()"
          >
            {{ t('financial.dashboard.viewAllStatements') }}
          </button>
        </div>
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead>
              <tr>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('common.owner') }}
                </th>
                <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('financial.metrics.totalRentCollected') }}
                </th>
                <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('financial.metrics.totalCommissions') }}
                </th>
                <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('financial.metrics.totalExpenses') }}
                </th>
                <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('financial.metrics.netRevenue') }}
                </th>
                <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('common.status') }}
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <tr
                v-for="row in dashboardData.statementBreakdown"
                :key="row.owner_id"
                class="hover:bg-gray-50 cursor-pointer"
                @click="navigateToOwnerStatements(row.owner_id)"
              >
                <td class="px-4 py-3 text-sm font-medium text-gray-900">{{ row.owner_name }}</td>
                <td class="px-4 py-3 text-sm text-right text-gray-700">{{ formatMoney(row.rent_collected) }}</td>
                <td class="px-4 py-3 text-sm text-right text-gray-700">{{ formatMoney(row.commission) }}</td>
                <td class="px-4 py-3 text-sm text-right text-gray-700">{{ formatMoney(row.expenses) }}</td>
                <td class="px-4 py-3 text-sm text-right font-medium text-gray-900">{{ formatMoney(row.net_amount) }}</td>
                <td class="px-4 py-3 text-sm text-center">
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="getStatementStatusClass(row.status)"
                  >
                    {{ t('financial.status.' + row.status.toLowerCase()) }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Collection Performance -->
      <div data-testid="collection-performance" class="bg-white shadow rounded-lg p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-4">
          {{ t('financial.dashboard.collectionPerformance') }}
        </h2>
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div class="text-center">
            <div class="text-2xl font-bold text-green-600">
              {{ Math.round(effectiveKPI?.collection_rate ?? dashboardData?.collectionRate ?? 0) }}%
            </div>
            <div class="text-sm text-gray-500 mt-1">
              {{ t('financial.metrics.collectionRate') }}
            </div>
            <div class="w-full bg-gray-200 rounded-full h-2 mt-2">
              <div
                class="bg-green-600 h-2 rounded-full"
                :style="{ width: `${Math.min(effectiveKPI?.collection_rate ?? dashboardData?.collectionRate ?? 0, 100)}%` }"
              />
            </div>
          </div>

          <div class="text-center">
            <div class="text-2xl font-bold text-blue-600">
              {{ effectiveKPI?.average_days_to_collect ?? dashboardData?.averageDaysToCollect ?? 0 }}
            </div>
            <div class="text-sm text-gray-500 mt-1">
              {{ t('financial.metrics.averageDaysToCollect') }}
            </div>
          </div>

          <div class="text-center">
            <div class="text-2xl font-bold text-red-600">
              {{ effectiveKPI ? formatMoney(effectiveKPI.overdue_amount) : formatMoney(dashboardData?.overdueAmount) }}
            </div>
            <div class="text-sm text-gray-500 mt-1">
              {{ t('financial.metrics.overdueAmount') }}
            </div>
          </div>
        </div>
      </div>

      <!-- Payment Status Overview -->
      <div data-testid="payment-status-overview" class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Owner Payments Status -->
        <div class="bg-white shadow rounded-lg p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">
            {{ t('financial.dashboard.ownerPayments') }}
          </h3>
          <div class="space-y-4">
            <div class="flex items-center justify-between">
              <div class="flex items-center">
                <div class="w-3 h-3 bg-yellow-400 rounded-full mr-3" />
                <span class="text-sm text-gray-600">
                  {{ t('financial.status.scheduled') }}
                </span>
              </div>
              <div class="flex items-center space-x-2">
                <span class="text-sm font-medium text-gray-900">
                  {{ dashboardData.scheduledPayments }}
                </span>
                <span class="text-xs text-gray-500">
                  {{ t('common.payments') }}
                </span>
              </div>
            </div>
            
            <div class="flex items-center justify-between">
              <div class="flex items-center">
                <div class="w-3 h-3 bg-green-500 rounded-full mr-3" />
                <span class="text-sm text-gray-600">
                  {{ t('financial.status.completed') }}
                </span>
              </div>
              <div class="flex items-center space-x-2">
                <span class="text-sm font-medium text-gray-900">
                  {{ dashboardData.completedPayments }}
                </span>
                <span class="text-xs text-gray-500">
                  {{ t('common.payments') }}
                </span>
              </div>
            </div>
            
            <div class="flex items-center justify-between">
              <div class="flex items-center">
                <div class="w-3 h-3 bg-blue-500 rounded-full mr-3" />
                <span class="text-sm text-gray-600">
                  {{ t('financial.status.pending') }}
                </span>
              </div>
              <div class="flex items-center space-x-2">
                <span class="text-sm font-medium text-gray-900">
                  {{ dashboardData.pendingPayments }}
                </span>
                <span class="text-xs text-gray-500">
                  {{ t('common.payments') }}
                </span>
              </div>
            </div>
            
            <div class="pt-3 border-t border-gray-200">
              <div class="flex items-center justify-between">
                <span class="text-sm font-medium text-gray-900">
                  {{ t('financial.metrics.totalPayoutAmount') }}
                </span>
                <span class="text-sm font-bold text-gray-900">
                  {{ formatMoney(dashboardData.totalPayoutAmount) }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Upcoming Schedule -->
        <div class="bg-white shadow rounded-lg p-6">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-medium text-gray-900">
              {{ t('financial.dashboard.upcomingSchedule') }}
            </h3>
            <router-link
              to="/financial/payments"
              class="text-sm text-blue-600 hover:text-blue-500"
            >
              {{ t('common.viewAll') }}
            </router-link>
          </div>
          
          <div v-if="dashboardData.upcomingSchedule.length === 0" class="text-center py-8">
            <CalendarIcon class="mx-auto h-12 w-12 text-gray-400" />
            <p class="mt-2 text-sm text-gray-500">
              {{ t('financial.dashboard.noUpcomingSchedule') }}
            </p>
          </div>
          
          <div v-else class="space-y-3">
            <div
              v-for="schedule in dashboardData.upcomingSchedule.slice(0, 5)"
              :key="schedule.id"
              class="flex items-center justify-between py-2 px-3 bg-gray-50 rounded-md"
            >
              <div class="flex-1 min-w-0">
                <div class="text-sm font-medium text-gray-900 truncate">
                  {{ schedule.owner_name }}
                </div>
                <div class="text-xs text-gray-500">
                  {{ formatDate(schedule.due_date) }}
                </div>
              </div>
              <div class="flex items-center space-x-2">
                <span class="text-sm font-medium text-gray-900">
                  {{ formatMoney(schedule.amount_due) }}
                </span>
                <span
                  class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                  :class="getStatementStatusClass(schedule.status)"
                >
                  {{ t('financial.status.' + schedule.status.toLowerCase()) }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Quick Actions -->
      <div data-testid="quick-actions" class="bg-white shadow rounded-lg p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">
          {{ t('financial.dashboard.quickActions') }}
        </h3>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <button
            @click="openBatchPreview"
            class="flex items-center p-3 border border-gray-200 rounded-lg hover:border-blue-500 hover:bg-blue-50 transition-colors"
          >
            <PlusIcon class="h-5 w-5 text-blue-600 mr-3" />
            <span class="text-sm text-gray-700">{{ t('financial.dashboard.createBatch') }}</span>
          </button>

          <router-link
            to="/financial/accounts"
            class="flex items-center p-3 border border-gray-200 rounded-lg hover:border-blue-500 hover:bg-blue-50 transition-colors"
          >
            <CreditCardIcon class="h-5 w-5 text-blue-600 mr-3" />
            <span class="text-sm text-gray-700">{{ t('financial.dashboard.viewOwnerAccounts') }}</span>
          </router-link>

          <router-link
            to="/financial/statements"
            class="flex items-center p-3 border border-gray-200 rounded-lg hover:border-blue-500 hover:bg-blue-50 transition-colors"
          >
            <DocumentTextIcon class="h-5 w-5 text-blue-600 mr-3" />
            <span class="text-sm text-gray-700">{{ t('financial.dashboard.generateStatement') }}</span>
          </router-link>

          <router-link
            to="/financial/transfers"
            class="flex items-center p-3 border border-gray-200 rounded-lg hover:border-blue-500 hover:bg-blue-50 transition-colors"
          >
            <ArrowRightIcon class="h-5 w-5 text-blue-600 mr-3" />
            <span class="text-sm text-gray-700">{{ t('financial.dashboard.manageTransfers') }}</span>
          </router-link>
        </div>

        <!-- Ad-hoc payment recording actions -->
        <div class="mt-4 grid grid-cols-1 md:grid-cols-3 gap-4">
          <button
            data-testid="record-owner-payout-btn"
            @click="showOwnerPayoutModal = true"
            class="flex items-center p-3 border border-gray-200 rounded-lg hover:border-green-500 hover:bg-green-50 transition-colors"
          >
            <svg class="h-5 w-5 text-green-600 mr-3 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M2.25 18.75a60.07 60.07 0 0 1 15.797 2.101c.727.198 1.453-.342 1.453-1.096V18.75M3.75 4.5v.75A.75.75 0 0 1 3 6h-.75m0 0v-.375c0-.621.504-1.125 1.125-1.125H20.25M2.25 6v9m18-10.5v.75c0 .414.336.75.75.75h.75m-1.5-1.5h.375c.621 0 1.125.504 1.125 1.125v9.75c0 .621-.504 1.125-1.125 1.125h-.375m1.5-1.5H21a.75.75 0 0 0-.75.75v.75m0 0H3.75m0 0h-.375a1.125 1.125 0 0 1-1.125-1.125V15m1.5 1.5v-.75A.75.75 0 0 0 3 15h-.75M15 10.5a3 3 0 1 1-6 0 3 3 0 0 1 6 0Zm3 0h1.5a.75.75 0 0 1 0 1.5H18m-4.5 0a3 3 0 1 1-6 0" />
            </svg>
            <span class="text-sm text-gray-700">{{ t('paymentCenter.actions.recordOwnerPayout') }}</span>
          </button>

          <button
            data-testid="record-vendor-payment-btn"
            @click="showVendorPaymentModal = true"
            class="flex items-center p-3 border border-gray-200 rounded-lg hover:border-blue-500 hover:bg-blue-50 transition-colors"
          >
            <svg class="h-5 w-5 text-blue-600 mr-3 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M11.42 15.17 17.25 21A2.652 2.652 0 0 0 21 17.25l-5.877-5.877M11.42 15.17l2.496-3.03c.317-.384.74-.626 1.208-.766M11.42 15.17l-4.655 5.653a2.548 2.548 0 1 1-3.586-3.586l5.653-4.655m5.585-5.586.074-.072a2.652 2.652 0 0 1 3.752 0 2.65 2.65 0 0 1 0 3.748l-.073.074-5.754-3.75Z" />
            </svg>
            <span class="text-sm text-gray-700">{{ t('paymentCenter.actions.recordVendorPayment') }}</span>
          </button>

          <button
            data-testid="record-renter-refund-btn"
            @click="showRenterRefundModal = true"
            class="flex items-center p-3 border border-gray-200 rounded-lg hover:border-purple-500 hover:bg-purple-50 transition-colors"
          >
            <svg class="h-5 w-5 text-purple-600 mr-3 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M9 15 3 9m0 0 6-6M3 9h12a6 6 0 0 1 0 12h-3" />
            </svg>
            <span class="text-sm text-gray-700">{{ t('paymentCenter.actions.recordRenterRefund') }}</span>
          </button>
        </div>
      </div>

      <!-- Recent Activity -->
      <div data-testid="recent-activity" class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Recent Payments -->
        <div class="bg-white shadow rounded-lg p-6">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-medium text-gray-900">
              {{ t('financial.dashboard.recentPayments') }}
            </h3>
            <router-link
              to="/financial/payments"
              class="text-sm text-blue-600 hover:text-blue-500"
            >
              {{ t('common.viewAll') }}
            </router-link>
          </div>
          
          <div v-if="dashboardData.recentPayments.length === 0" class="text-center py-8">
            <CreditCardIcon class="mx-auto h-12 w-12 text-gray-400" />
            <p class="mt-2 text-sm text-gray-500">
              {{ t('financial.dashboard.noRecentPayments') }}
            </p>
          </div>
          
          <div v-else class="space-y-3">
            <div
              v-for="payment in dashboardData.recentPayments"
              :key="payment.id"
              class="flex items-center justify-between py-3 border-b border-gray-200 last:border-b-0"
            >
              <div class="flex-1 min-w-0">
                <p class="text-sm font-medium text-gray-900 truncate">
                  {{ payment.owner_name || 'Owner' }}
                </p>
                <p class="text-xs text-gray-500">
                  {{ formatDate(payment.paid_date || payment.due_date) }}
                </p>
              </div>
              <div class="flex items-center space-x-2">
                <span class="text-sm font-medium text-gray-900">
                  {{ formatMoney(payment.amount_due) }}
                </span>
                <span 
                  class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                  :class="getPaymentStatusClass(payment.status)"
                >
                  {{ t('financial.status.' + payment.status.toLowerCase()) }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Recent Statements -->
        <div class="bg-white shadow rounded-lg p-6">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-medium text-gray-900">
              {{ t('financial.dashboard.recentStatements') }}
            </h3>
            <router-link
              to="/financial/statements"
              class="text-sm text-blue-600 hover:text-blue-500"
            >
              {{ t('common.viewAll') }}
            </router-link>
          </div>
          
          <div v-if="dashboardData.recentStatements.length === 0" class="text-center py-8">
            <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
            <p class="mt-2 text-sm text-gray-500">
              {{ t('financial.dashboard.noRecentStatements') }}
            </p>
          </div>
          
          <div v-else class="space-y-3">
            <div
              v-for="statement in dashboardData.recentStatements"
              :key="statement.id"
              class="flex items-center justify-between py-3 border-b border-gray-200 last:border-b-0"
            >
              <div class="flex-1 min-w-0">
                <p class="text-sm font-medium text-gray-900">
                  {{ statement.statement_number }}
                </p>
                <p class="text-xs text-gray-500">
                  {{ formatDate(statement.issued_date) }}
                </p>
              </div>
              <div class="flex items-center space-x-2">
                <span class="text-sm font-medium text-gray-900">
                  {{ formatMoney(statement.amount_due) }}
                </span>
                <span 
                  class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                  :class="getStatementStatusClass(statement.status)"
                >
                  {{ t('financial.status.' + statement.status.toLowerCase()) }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- P6: Batch Payout Preview — shown before the create call is made -->
    <div
      v-if="showBatchPreview"
      class="fixed inset-0 z-50 overflow-y-auto"
      role="dialog"
      aria-modal="true"
      data-testid="batch-preview-overlay"
    >
      <div class="flex min-h-screen items-center justify-center px-4">
        <div
          class="fixed inset-0 bg-gray-500 bg-opacity-75"
          aria-hidden="true"
          @click="cancelBatchPreview"
        />
        <div class="relative z-10 w-full max-w-3xl rounded-lg bg-white p-6 shadow-xl">
          <BatchPayoutPreview
            :rows="batchPreviewRows"
            @confirm="confirmAndCreateBatch"
            @cancel="cancelBatchPreview"
          />
        </div>
      </div>
    </div>

    <!-- P6: Batch Payout Status — shown while a batch is in progress or completed with failures -->
    <div
      v-if="activeBatchId"
      class="fixed inset-0 z-50 overflow-y-auto"
      role="dialog"
      aria-modal="true"
      data-testid="batch-status-overlay"
    >
      <div class="flex min-h-screen items-center justify-center px-4">
        <div
          class="fixed inset-0 bg-gray-500 bg-opacity-75"
          aria-hidden="true"
          @click="dismissBatchStatus"
        />
        <div class="relative z-10 w-full max-w-3xl rounded-lg bg-white p-6 shadow-xl">
          <BatchPayoutStatus
            :batch-id="activeBatchId"
          />
          <div class="mt-4 flex justify-end">
            <button
              type="button"
              class="text-sm text-gray-500 hover:text-gray-700 underline"
              @click="dismissBatchStatus"
            >
              {{ t('common.close') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Create Payment Batch Modal (original — opens after preview confirm) -->
    <CreatePaymentBatchModal
      :isOpen="showCreateBatchModal"
      @close="showCreateBatchModal = false"
      @created="onBatchCreated"
    />

    <!-- Ad-hoc payment modals -->
    <RecordOwnerPayoutModal
      v-if="showOwnerPayoutModal"
      @close="showOwnerPayoutModal = false"
      @recorded="onRecorded"
    />
    <RecordVendorPaymentModal
      v-if="showVendorPaymentModal"
      @close="showVendorPaymentModal = false"
      @recorded="onRecorded"
    />
    <RecordRenterRefundModal
      v-if="showRenterRefundModal"
      @close="showRenterRefundModal = false"
      @recorded="onRecorded"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'
import OwnerPaymentService from '@/services/ownerPaymentService'
import MetricCard from '@/shared/components/MetricCard.vue'
import CreatePaymentBatchModal from './CreatePaymentBatchModal.vue'
import BatchPayoutPreview from './BatchPayoutPreview.vue'
import BatchPayoutStatus from './BatchPayoutStatus.vue'
import RecordOwnerPayoutModal from './RecordOwnerPayoutModal.vue'
import RecordVendorPaymentModal from './RecordVendorPaymentModal.vue'
import RecordRenterRefundModal from './RecordRenterRefundModal.vue'
import type { PaymentBatch, BatchPreviewRow } from '@/types/ownerFinancial'
import type { Money } from '@/types/api'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

// Icons
import {
  PlusIcon,
  ArrowPathIcon,
  ArrowRightIcon,
  ExclamationTriangleIcon,
  CalendarIcon,
  CreditCardIcon,
  DocumentTextIcon
} from '@heroicons/vue/24/outline'

const { t, locale } = useI18n()
const router = useRouter()
const financialStore = useOwnerFinancialStore()

// ===== REACTIVE STATE =====

const showCreateBatchModal = ref(false)
const showOwnerPayoutModal = ref(false)
const showVendorPaymentModal = ref(false)
const showRenterRefundModal = ref(false)

// P6: Batch preview state
const showBatchPreview = ref(false)
// Rows derived from dashboardData.statementBreakdown when preview opens
const batchPreviewRows = ref<BatchPreviewRow[]>([])
// P6: Active batch ID — set when a batch is newly created or resumed
const activeBatchId = ref<string | null>(null)

// P0a: "all-time" toggle — activated from the empty-period banner.
const showAllTime = ref(false)

// Period selection — default to LAST COMPLETED month (P0a: avoids forward-month 0-data issue).
function lastCompletedMonth(): { month: number; year: number } {
  const now = new Date()
  const m = now.getMonth() // 0-based, so this is already "previous month" in 0-based land
  if (m === 0) {
    return { month: 12, year: now.getFullYear() - 1 }
  }
  return { month: m, year: now.getFullYear() }
}
const _defaultPeriod = lastCompletedMonth()
const selectedMonth = ref(_defaultPeriod.month)
const selectedYear = ref(_defaultPeriod.year)

// ===== COMPUTED PROPERTIES =====

const currentMonthName = computed(() => {
  const monthKeys = [
    'january', 'february', 'march', 'april', 'may', 'june',
    'july', 'august', 'september', 'october', 'november', 'december'
  ]
  return t(`common.months.${monthKeys[selectedMonth.value - 1]}`)
})

const currentYear = computed(() => selectedYear.value)

const months = computed(() => [
  { value: 1, label: t('common.months.january') },
  { value: 2, label: t('common.months.february') },
  { value: 3, label: t('common.months.march') },
  { value: 4, label: t('common.months.april') },
  { value: 5, label: t('common.months.may') },
  { value: 6, label: t('common.months.june') },
  { value: 7, label: t('common.months.july') },
  { value: 8, label: t('common.months.august') },
  { value: 9, label: t('common.months.september') },
  { value: 10, label: t('common.months.october') },
  { value: 11, label: t('common.months.november') },
  { value: 12, label: t('common.months.december') }
])

const years = computed(() => {
  const currentYear = new Date().getFullYear()
  const years = []
  for (let i = currentYear - 2; i <= currentYear + 1; i++) {
    years.push(i)
  }
  return years
})

// Store state (must use storeToRefs for reactivity)
const {
  dashboardData,
  loading,
  error: storeError,
  paymentCenterKPI,
  kpiLoading
} = storeToRefs(financialStore)

// P0a: KPI derived values — use all-time fallback when primary period is empty.
const effectiveKPI = computed(() => {
  if (!paymentCenterKPI.value) return null
  if (!paymentCenterKPI.value.has_data && paymentCenterKPI.value.all_time_fallback) {
    return paymentCenterKPI.value.all_time_fallback
  }
  return paymentCenterKPI.value
})

// True when the current period returned no KPI data.
const kpiEmptyPeriod = computed(() =>
  paymentCenterKPI.value !== null && !paymentCenterKPI.value.has_data
)

const statementsCountLabel = computed(() => {
  const count = dashboardData.value?.scheduledPayments ?? 0
  return count > 0
    ? t('financial.dashboard.fromStatements', { count })
    : ''
})

// ===== METHODS =====

// formatMoney imported from @/utils/currency

function formatDate(dateString: string | null | undefined): string {
  return formatCalendarDate(dateString, { locale: locale.value })
}

function getPaymentStatusClass(status: string): string {
  const classes: Record<string, string> = {
    pending: 'bg-yellow-100 text-yellow-800',
    scheduled: 'bg-blue-100 text-blue-800',
    in_progress: 'bg-purple-100 text-purple-800',
    completed: 'bg-green-100 text-green-800',
    paid: 'bg-green-100 text-green-800',
    failed: 'bg-red-100 text-red-800',
    disputed: 'bg-orange-100 text-orange-800',
    cancelled: 'bg-gray-100 text-gray-800'
  }
  return classes[status.toLowerCase()] || 'bg-gray-100 text-gray-800'
}

function getStatementStatusClass(status: string): string {
  const classes: Record<string, string> = {
    draft: 'bg-gray-100 text-gray-800',
    issued: 'bg-blue-100 text-blue-800',
    sent: 'bg-indigo-100 text-indigo-800',
    viewed: 'bg-purple-100 text-purple-800',
    paid: 'bg-green-100 text-green-800',
    disputed: 'bg-red-100 text-red-800',
    cancelled: 'bg-gray-100 text-gray-800'
  }
  return classes[status.toLowerCase()] || 'bg-gray-100 text-gray-800'
}

function navigateToStatements(): void {
  router.push({
    name: 'financial-statements',
    query: {
      month: String(selectedMonth.value),
      year: String(selectedYear.value)
    }
  })
}

function navigateToOwnerStatements(ownerId: string): void {
  router.push({
    name: 'owner-statements',
    params: { id: ownerId }
  })
}

function updatePeriod(): void {
  showAllTime.value = false
  loadDashboard()
}

function refreshDashboard(): void {
  loadDashboard()
}

function switchToAllTime(): void {
  showAllTime.value = true
  financialStore.fetchPaymentCenterKPI({ allTime: true })
}

function clearErrors(): void {
  financialStore.clearErrors()
}

// P6: Open preview step first — build preview rows from the current statement
// breakdown. If there is no breakdown data yet we fall back to an empty list
// (the preview table shows an empty state) and let the user confirm anyway.
function openBatchPreview(): void {
  const period = `${selectedYear.value}-${String(selectedMonth.value).padStart(2, '0')}`
  batchPreviewRows.value = (dashboardData.value?.statementBreakdown ?? []).map(row => ({
    owner_id: row.owner_id,
    owner_name: row.owner_name,
    period,
    amount: {
      amount: row.net_amount?.amount ?? 0,
      currency: row.net_amount?.currency ?? 'XOF'
    },
    statement_period_covered: period
  }))
  showBatchPreview.value = true
}

function cancelBatchPreview(): void {
  showBatchPreview.value = false
  batchPreviewRows.value = []
}

// Called when the operator clicks "Confirm & run" in the preview.
function confirmAndCreateBatch(): void {
  showBatchPreview.value = false
  batchPreviewRows.value = []
  // Open the existing modal which performs the actual API call.
  showCreateBatchModal.value = true
}

function dismissBatchStatus(): void {
  activeBatchId.value = null
}

function onBatchCreated(batch: PaymentBatch): void {
  showCreateBatchModal.value = false
  // P6: Show live status for the newly created batch.
  if (batch?.id) {
    activeBatchId.value = batch.id
  }
  // Refresh dashboard to show updated data
  loadDashboard()
}

function onRecorded(): void {
  // Re-fetch dashboard so new transaction appears in recent activity
  loadDashboard()
}

async function loadDashboard(): Promise<void> {
  // Fetch KPIs from the new endpoint (P0a) — this is the primary data source.
  const kpiParams = showAllTime.value
    ? { allTime: true }
    : { month: selectedMonth.value, year: selectedYear.value }
  await financialStore.fetchPaymentCenterKPI(kpiParams)

  // Also load the legacy dashboard for the statement breakdown / recent activity sections.
  await financialStore.fetchFinancialDashboard({
    month: selectedMonth.value,
    year: selectedYear.value
  })
}

// ===== LIFECYCLE =====

onMounted(() => {
  loadDashboard()
})

// Watch for period changes
watch([selectedMonth, selectedYear], () => {
  loadDashboard()
})
</script>

<style scoped>
.animate-spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
</style>