<template>
  <div class="p-6">
    <!-- Header with Year Selector -->
    <div class="mb-6 flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">
          {{ t('propertyTax.reports.title') }}
        </h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ t('propertyTax.reports.subtitle') }}
        </p>
      </div>
      <div class="flex items-center space-x-4">
        <select
          v-model="selectedYear"
          class="block rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
          @change="loadReports"
        >
          <option v-for="year in availableYears" :key="year" :value="year">
            {{ year }}
          </option>
        </select>
        <button
          @click="loadReports"
          class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
        >
          <ArrowPathIcon class="h-4 w-4 mr-2" />
          {{ t('common.refresh') }}
        </button>

        <!-- PDF Generation Dropdown -->
        <div class="relative" ref="pdfDropdownRef">
          <button
            @click="showPdfMenu = !showPdfMenu"
            class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
            :disabled="isGeneratingPdf"
          >
            <template v-if="isGeneratingPdf">
              <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
              {{ t('propertyTax.reports.generating') }}
            </template>
            <template v-else>
              <DocumentArrowDownIcon class="h-4 w-4 mr-2" />
              {{ t('propertyTax.reports.generatePdf') }}
              <ChevronDownIcon class="h-4 w-4 ml-2" />
            </template>
          </button>

          <!-- Dropdown Menu -->
          <div
            v-if="showPdfMenu"
            class="absolute right-0 mt-2 w-64 rounded-md shadow-lg bg-white ring-1 ring-black ring-opacity-5 z-50"
          >
            <div class="py-1" role="menu">
              <button
                @click="openOwnerStatementModal"
                class="flex items-center w-full px-4 py-3 text-sm text-gray-700 hover:bg-gray-100"
                role="menuitem"
              >
                <UserIcon class="h-5 w-5 mr-3 text-gray-400" />
                <div class="text-left">
                  <div class="font-medium">{{ t('propertyTax.reports.ownerStatement') }}</div>
                  <div class="text-xs text-gray-500">{{ t('propertyTax.reports.ownerStatementDesc') }}</div>
                </div>
              </button>
              <button
                @click="generateYearlySummaryPdf"
                class="flex items-center w-full px-4 py-3 text-sm text-gray-700 hover:bg-gray-100"
                role="menuitem"
              >
                <DocumentChartBarIcon class="h-5 w-5 mr-3 text-gray-400" />
                <div class="text-left">
                  <div class="font-medium">{{ t('propertyTax.reports.yearlySummary') }}</div>
                  <div class="text-xs text-gray-500">{{ t('propertyTax.reports.yearlySummaryDesc') }}</div>
                </div>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Owner Statement Modal -->
      <div v-if="showOwnerModal" class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:p-0">
          <div class="fixed inset-0 transition-opacity" @click="closeOwnerModal">
            <div class="absolute inset-0 bg-gray-500 opacity-75"></div>
          </div>

          <div class="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
            <div class="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
              <div class="flex items-center mb-4">
                <DocumentArrowDownIcon class="h-6 w-6 text-blue-600 mr-3" />
                <h3 class="text-lg font-medium text-gray-900">
                  {{ t('propertyTax.reports.generateOwnerStatement') }}
                </h3>
              </div>

              <div class="space-y-4">
                <!-- Owner Selection -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ t('propertyTax.reports.selectOwner') }}
                  </label>
                  <select
                    v-model="selectedOwnerForPdf"
                    class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  >
                    <option value="">{{ t('propertyTax.reports.chooseOwner') }}</option>
                    <option
                      v-for="owner in ownerStatusReport?.owners || []"
                      :key="owner.owner_id"
                      :value="JSON.stringify({ id: owner.owner_id, code: owner.owner_code, name: owner.owner_name })"
                    >
                      {{ owner.owner_code }} - {{ titledName(owner.owner_name, owner.owner_salutation, t) || 'Unknown' }}
                    </option>
                  </select>
                </div>

                <!-- Language Selection -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ t('propertyTax.reports.language') }}
                  </label>
                  <select
                    v-model="pdfLanguage"
                    class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  >
                    <option value="en">English</option>
                    <option value="fr">Français</option>
                  </select>
                </div>
              </div>
            </div>

            <div class="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
              <button
                @click="generateOwnerStatementPdf"
                :disabled="!selectedOwnerForPdf || isGeneratingPdf"
                class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-blue-600 text-base font-medium text-white hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <template v-if="isGeneratingPdf">
                  <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
                  {{ t('propertyTax.reports.generating') }}
                </template>
                <template v-else>
                  <DocumentArrowDownIcon class="h-4 w-4 mr-2" />
                  {{ t('propertyTax.reports.generate') }}
                </template>
              </button>
              <button
                @click="closeOwnerModal"
                class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:mt-0 sm:ml-3 sm:w-auto sm:text-sm"
              >
                {{ t('common.cancel') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center h-64">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
    </div>

    <template v-else>
      <!-- Error Alert -->
      <div v-if="error" class="mb-6 bg-red-50 border border-red-200 rounded-md p-4">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">{{ t('common.error') }}</h3>
            <p class="mt-1 text-sm text-red-700">{{ error }}</p>
          </div>
        </div>
      </div>

      <!-- Report Type Tabs -->
      <div class="mb-6 border-b border-gray-200">
        <nav class="-mb-px flex space-x-8 overflow-x-auto" aria-label="Tabs">
          <button
            v-for="tab in tabs"
            :key="tab.id"
            @click="activeTab = tab.id"
            :class="[
              activeTab === tab.id
                ? 'border-blue-500 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
              'whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm'
            ]"
          >
            <component :is="tab.icon" class="h-5 w-5 inline-block mr-2" />
            {{ tab.name }}
          </button>
        </nav>
      </div>

      <!-- Declaration fees: what the agency charges against the legal scale -->
      <DeclarationFeesReport v-if="activeTab === 'declarationFees'" :year="selectedYear" />

      <!-- Tax rates for the selected year (read-only) -->
      <TaxRatesPanel v-if="activeTab === 'taxRates'" :year="selectedYear" />

      <!-- Collection Summary Tab -->
      <div v-if="activeTab === 'collection'" class="space-y-6">
        <template v-if="collectionSummary">
          <!-- Summary Cards -->
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
            <div class="bg-white shadow rounded-lg p-4">
              <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.reports.totalAssessed') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-gray-900">
                {{ formatMoney(collectionSummary.total_assessed) }}
              </dd>
            </div>
            <div class="bg-white shadow rounded-lg p-4">
              <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.reports.totalCollected') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-green-600">
                {{ formatMoney(collectionSummary.total_collected) }}
              </dd>
            </div>
            <div class="bg-white shadow rounded-lg p-4">
              <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.reports.totalOutstanding') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-red-600">
                {{ formatMoney(collectionSummary.total_outstanding) }}
              </dd>
            </div>
            <div class="bg-white shadow rounded-lg p-4">
              <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.reports.collectionRate') }}</dt>
              <dd class="mt-1 text-2xl font-semibold" :class="getRateClass(collectionSummary.collection_rate)">
                {{ collectionSummary.collection_rate.toFixed(1) }}%
              </dd>
            </div>
          </div>

          <!-- Quarterly Breakdown -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">{{ t('propertyTax.reports.quarterlyBreakdown') }}</h3>
            </div>
            <div class="p-6">
              <div class="overflow-x-auto">
                <table class="min-w-full divide-y divide-gray-200">
                  <thead>
                    <tr>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                        {{ t('propertyTax.reports.quarter') }}
                      </th>
                      <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                        {{ t('propertyTax.reports.assessed') }}
                      </th>
                      <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                        {{ t('propertyTax.reports.collected') }}
                      </th>
                      <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                        {{ t('propertyTax.reports.outstanding') }}
                      </th>
                      <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                        {{ t('propertyTax.reports.rate') }}
                      </th>
                      <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                        {{ t('propertyTax.reports.status') }}
                      </th>
                    </tr>
                  </thead>
                  <tbody class="bg-white divide-y divide-gray-200">
                    <tr v-for="quarter in collectionSummary.quarterly_summary" :key="quarter.quarter">
                      <td class="px-4 py-4 whitespace-nowrap">
                        <span class="font-medium text-gray-900">{{ quarter.quarter_name }}</span>
                        <span class="ml-2 text-sm text-gray-500">{{ formatDate(quarter.due_date) }}</span>
                      </td>
                      <td class="px-4 py-4 whitespace-nowrap text-right text-sm text-gray-900">
                        {{ formatMoney(quarter.assessed) }}
                      </td>
                      <td class="px-4 py-4 whitespace-nowrap text-right text-sm text-green-600">
                        {{ formatMoney(quarter.collected) }}
                      </td>
                      <td class="px-4 py-4 whitespace-nowrap text-right text-sm text-red-600">
                        {{ formatMoney(quarter.outstanding) }}
                      </td>
                      <td class="px-4 py-4 whitespace-nowrap text-center">
                        <span :class="['px-2 py-1 text-xs font-medium rounded-full', getRateBadgeClass(quarter.rate)]">
                          {{ quarter.rate.toFixed(1) }}%
                        </span>
                      </td>
                      <td class="px-4 py-4 whitespace-nowrap text-center text-xs">
                        <span class="text-green-600">{{ quarter.paid_count }} paid</span>
                        <span v-if="quarter.partial_count > 0" class="ml-1 text-orange-500">/ {{ quarter.partial_count }} partial</span>
                        <span v-if="quarter.overdue_count > 0" class="ml-1 text-red-500">/ {{ quarter.overdue_count }} overdue</span>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </template>
        <div v-else class="text-center py-12 text-gray-500">
          {{ t('propertyTax.reports.noData') }}
        </div>
      </div>

      <!-- Payment Trends Tab -->
      <div v-if="activeTab === 'trends'" class="space-y-6">
        <template v-if="paymentTrends">
          <!-- Summary -->
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div class="bg-white shadow rounded-lg p-4">
              <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.reports.totalPayments') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-gray-900">
                {{ formatMoney(paymentTrends.total_payments) }}
              </dd>
            </div>
            <div class="bg-white shadow rounded-lg p-4">
              <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.reports.paymentCount') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-blue-600">
                {{ paymentTrends.payment_count }}
              </dd>
            </div>
            <div class="bg-white shadow rounded-lg p-4">
              <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.reports.avgPerPayment') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-gray-900">
                {{ paymentTrends.payment_count > 0
                   ? formatMoney({ amount: Math.round(paymentTrends.total_payments.amount / paymentTrends.payment_count), currency: paymentTrends.total_payments.currency })
                   : '-' }}
              </dd>
            </div>
          </div>

          <!-- Monthly Breakdown -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">{{ t('propertyTax.reports.monthlyTrends') }}</h3>
            </div>
            <div class="p-6">
              <!-- Horizontal bar chart with labels on right -->
              <div class="space-y-4">
                <div v-for="month in paymentTrends.monthly_totals" :key="month.month" class="group">
                  <div class="flex items-center justify-between mb-1">
                    <span class="text-sm font-medium text-gray-700">{{ month.month_name }}</span>
                    <span class="text-sm font-semibold text-gray-900">
                      {{ formatMoney(month.amount) }}
                      <span class="text-gray-500 font-normal">({{ month.count }} {{ month.count === 1 ? 'payment' : 'payments' }})</span>
                    </span>
                  </div>
                  <div class="w-full bg-gray-100 rounded-full h-3">
                    <div
                      class="bg-blue-500 h-3 rounded-full transition-all duration-300 group-hover:bg-blue-600"
                      :style="{ width: Math.max(getBarWidth(month.amount.amount), month.amount.amount > 0 ? 2 : 0) + '%' }"
                    ></div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Quarterly Summary -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">{{ t('propertyTax.reports.quarterlyTrends') }}</h3>
            </div>
            <div class="p-6">
              <div class="grid grid-cols-4 gap-4">
                <div v-for="quarter in paymentTrends.quarterly_totals" :key="quarter.quarter"
                     class="bg-gray-50 rounded-lg p-4 text-center">
                  <div class="text-lg font-semibold text-gray-900">{{ quarter.quarter_name }}</div>
                  <div class="mt-2 text-xl font-bold text-blue-600">{{ formatMoney(quarter.amount) }}</div>
                  <div class="mt-1 text-sm text-gray-500">{{ quarter.count }} payments</div>
                </div>
              </div>
            </div>
          </div>
        </template>
        <div v-else class="text-center py-12 text-gray-500">
          {{ t('propertyTax.reports.noData') }}
        </div>
      </div>

      <!-- Delinquency Tab -->
      <div v-if="activeTab === 'delinquency'" class="space-y-6">
        <template v-if="delinquencyReport">
          <!-- Summary -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div class="bg-white shadow rounded-lg p-4">
              <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.reports.totalOverdue') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-red-600">
                {{ formatMoney(delinquencyReport.total_overdue) }}
              </dd>
            </div>
            <div class="bg-white shadow rounded-lg p-4">
              <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.reports.overdueAccounts') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-gray-900">
                {{ delinquencyReport.account_count }}
              </dd>
            </div>
          </div>

          <!-- Delinquent Accounts Table -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">{{ t('propertyTax.reports.delinquentAccounts') }}</h3>
            </div>
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.reports.owner') }}
                    </th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.reports.property') }}
                    </th>
                    <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.reports.balance') }}
                    </th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.reports.daysPastDue') }}
                    </th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.reports.legal') }}
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <tr v-for="account in delinquencyReport.accounts" :key="account.declaration_id">
                    <td class="px-4 py-4 whitespace-nowrap">
                      <div class="text-sm font-medium text-gray-900">{{ titledName(account.owner_name, account.owner_salutation, t) || account.owner_code }}</div>
                      <div class="text-xs text-gray-500">{{ account.owner_code }}</div>
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap">
                      <div class="text-sm text-gray-900">{{ account.property_name || account.property_code || '-' }}</div>
                      <div class="text-xs text-gray-500">{{ account.tax_center }}</div>
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-right text-sm font-medium text-red-600">
                      {{ formatMoney(account.balance) }}
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-center">
                      <span :class="['px-2 py-1 text-xs font-medium rounded-full', getDaysPastDueClass(account.days_past_due)]">
                        {{ account.days_past_due }} days
                      </span>
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-center">
                      <span v-if="account.has_legal_proceeding" class="text-red-500">
                        <ExclamationCircleIcon class="h-5 w-5 inline" />
                      </span>
                      <span v-else class="text-gray-300">-</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div v-if="delinquencyReport.accounts.length === 0" class="p-6 text-center text-gray-500">
              {{ t('propertyTax.reports.noDelinquentAccounts') }}
            </div>
          </div>
        </template>
        <div v-else class="text-center py-12 text-gray-500">
          {{ t('propertyTax.reports.noData') }}
        </div>
      </div>

      <!-- Owner Status Tab -->
      <div v-if="activeTab === 'owners'" class="space-y-6">
        <template v-if="ownerStatusReport">
          <!-- Summary -->
          <div class="bg-white shadow rounded-lg p-4">
            <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.reports.totalOwners') }}</dt>
            <dd class="mt-1 text-2xl font-semibold text-gray-900">
              {{ ownerStatusReport.total_owners }}
            </dd>
          </div>

          <!-- Owners Table with Expandable Rows -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">{{ t('propertyTax.reports.ownerPaymentStatus') }}</h3>
            </div>
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="w-8 px-2"></th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.reports.owner') }}
                    </th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.reports.properties') }}
                    </th>
                    <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.reports.assessed') }}
                    </th>
                    <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.reports.paid') }}
                    </th>
                    <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.reports.balance') }}
                    </th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.reports.status') }}
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <template v-for="owner in ownerStatusReport.owners" :key="owner.owner_id">
                    <!-- Owner Row -->
                    <tr class="hover:bg-gray-50 cursor-pointer" @click="toggleOwnerExpansion(owner.owner_id)">
                      <td class="px-2 py-4 whitespace-nowrap">
                        <button class="p-1 hover:bg-gray-100 rounded">
                          <ChevronRightIcon
                            class="h-4 w-4 text-gray-400 transition-transform"
                            :class="{ 'rotate-90': expandedOwners.has(owner.owner_id) }"
                          />
                        </button>
                      </td>
                      <td class="px-4 py-4 whitespace-nowrap">
                        <div class="text-sm font-medium text-gray-900">{{ titledName(owner.owner_name, owner.owner_salutation, t) || owner.owner_code }}</div>
                        <div class="text-xs text-gray-500">{{ owner.owner_code }}</div>
                      </td>
                      <td class="px-4 py-4 whitespace-nowrap text-center text-sm text-gray-900">
                        {{ owner.property_count }}
                      </td>
                      <td class="px-4 py-4 whitespace-nowrap text-right text-sm text-gray-900">
                        {{ formatMoney(owner.total_assessed) }}
                      </td>
                      <td class="px-4 py-4 whitespace-nowrap text-right text-sm text-green-600">
                        {{ formatMoney(owner.total_paid) }}
                      </td>
                      <td class="px-4 py-4 whitespace-nowrap text-right text-sm"
                          :class="owner.balance.amount > 0 ? 'text-red-600' : 'text-gray-600'">
                        {{ formatMoney(owner.balance) }}
                      </td>
                      <td class="px-4 py-4 whitespace-nowrap text-center">
                        <span :class="['px-2 py-1 text-xs font-medium rounded-full', getStatusBadgeClass(owner.status)]">
                          {{ t(`propertyTax.status.${owner.status}`) }}
                        </span>
                      </td>
                    </tr>
                    <!-- Property Sub-rows (shown when expanded) -->
                    <tr v-if="expandedOwners.has(owner.owner_id) && (owner.properties?.length ?? 0) > 0">
                      <td colspan="7" class="px-0 py-0">
                        <div class="bg-gray-50 border-l-4 border-blue-500 ml-4">
                          <table class="min-w-full">
                            <tbody class="divide-y divide-gray-200">
                              <tr v-for="property in owner.properties" :key="property.declaration_id" class="text-sm">
                                <td class="w-8 px-2"></td>
                                <td class="px-4 py-3">
                                  <div class="font-medium text-gray-700">{{ property.property_name || property.property_code || 'Property' }}</div>
                                  <div class="text-xs text-gray-500">
                                    <span v-if="property.property_code">{{ property.property_code }}</span>
                                    <span v-if="property.tax_center" class="ml-2">• {{ property.tax_center }}</span>
                                  </div>
                                </td>
                                <td class="px-4 py-3 text-center text-gray-500">-</td>
                                <td class="px-4 py-3 text-right text-gray-700">{{ formatMoney(property.assessed) }}</td>
                                <td class="px-4 py-3 text-right text-green-600">{{ formatMoney(property.paid) }}</td>
                                <td class="px-4 py-3 text-right" :class="property.balance.amount > 0 ? 'text-red-600' : 'text-gray-500'">
                                  {{ formatMoney(property.balance) }}
                                </td>
                                <td class="px-4 py-3 text-center">
                                  <span :class="['px-2 py-1 text-xs font-medium rounded-full', getStatusBadgeClass(property.status)]">
                                    {{ t(`propertyTax.status.${property.status}`) }}
                                  </span>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </div>
                      </td>
                    </tr>
                  </template>
                </tbody>
              </table>
            </div>
            <div v-if="ownerStatusReport.owners.length === 0" class="p-6 text-center text-gray-500">
              {{ t('propertyTax.reports.noOwners') }}
            </div>
          </div>
        </template>
        <div v-else class="text-center py-12 text-gray-500">
          {{ t('propertyTax.reports.noData') }}
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { formatCalendarDate } from '@/utils/date'
import {
  ArrowPathIcon,
  ExclamationTriangleIcon,
  ExclamationCircleIcon,
  ChartBarIcon,
  ClipboardDocumentListIcon,
  UsersIcon,
  CurrencyDollarIcon,
  ChevronRightIcon,
  ChevronDownIcon,
  DocumentArrowDownIcon,
  DocumentChartBarIcon,
  UserIcon,
  BanknotesIcon,
  ScaleIcon
} from '@heroicons/vue/24/outline'
import DeclarationFeesReport from '../components/DeclarationFeesReport.vue'
import TaxRatesPanel from '../components/TaxRatesPanel.vue'
import propertyTaxApi, {
  type CollectionSummaryReport,
  type DelinquencyReport,
  type PaymentTrendsReport,
  type OwnerStatusReport,
  type GenerateOwnerStatementRequest,
  type GenerateYearlySummaryRequest
} from '@/services/propertyTaxApi'
import { buildDocumentDownloadUrl } from '@/services/apiClient'
import { formatMoney } from '@/utils/currency'

const { t } = useI18n()

// State
const selectedYear = ref(new Date().getFullYear())
const activeTab = ref('collection')
const isLoading = ref(false)
const error = ref<string | null>(null)

// Report data
const collectionSummary = ref<CollectionSummaryReport | null>(null)
const delinquencyReport = ref<DelinquencyReport | null>(null)
const paymentTrends = ref<PaymentTrendsReport | null>(null)
const ownerStatusReport = ref<OwnerStatusReport | null>(null)

// Expanded owners tracking for owner status report
const expandedOwners = ref<Set<string>>(new Set())

// PDF generation state
const showPdfMenu = ref(false)
const showOwnerModal = ref(false)
const isGeneratingPdf = ref(false)
const pdfLanguage = ref<'en' | 'fr'>('en')
const selectedOwnerForPdf = ref('')
const pdfDropdownRef = ref<HTMLElement | null>(null)
const pdfError = ref<string | null>(null)
const pdfSuccess = ref<string | null>(null)

// Toggle owner expansion
function toggleOwnerExpansion(ownerId: string) {
  if (expandedOwners.value.has(ownerId)) {
    expandedOwners.value.delete(ownerId)
  } else {
    expandedOwners.value.add(ownerId)
  }
  // Force reactivity update
  expandedOwners.value = new Set(expandedOwners.value)
}

// Tab configuration
const tabs = [
  { id: 'collection', name: t('propertyTax.reports.collectionSummary'), icon: ChartBarIcon },
  { id: 'trends', name: t('propertyTax.reports.paymentTrends'), icon: CurrencyDollarIcon },
  { id: 'delinquency', name: t('propertyTax.reports.delinquency'), icon: ClipboardDocumentListIcon },
  { id: 'owners', name: t('propertyTax.reports.ownerStatus'), icon: UsersIcon },
  { id: 'declarationFees', name: t('tax.fiscal.report.tab'), icon: BanknotesIcon },
  { id: 'taxRates', name: t('tax.fiscal.rates.tab'), icon: ScaleIcon }
]

// Available years (current year and 4 previous years)
const availableYears = computed(() => {
  const currentYear = new Date().getFullYear()
  return Array.from({ length: 5 }, (_, i) => currentYear - i)
})

// Load reports
async function loadReports() {
  isLoading.value = true
  error.value = null

  try {
    // Load all reports in parallel
    const [collection, delinquency, trends, owners] = await Promise.all([
      propertyTaxApi.getCollectionSummary(selectedYear.value).catch(() => null),
      propertyTaxApi.getDelinquencyReport(selectedYear.value).catch(() => null),
      propertyTaxApi.getPaymentTrends(selectedYear.value).catch(() => null),
      propertyTaxApi.getOwnerStatusReport(selectedYear.value, 100, 0).catch(() => null)
    ])

    collectionSummary.value = collection
    delinquencyReport.value = delinquency
    paymentTrends.value = trends
    ownerStatusReport.value = owners
  } catch (err: any) {
    error.value = err.message || t('common.error')
    console.error('Failed to load reports:', err)
  } finally {
    isLoading.value = false
  }
}

// formatMoney imported from @/utils/currency

// Format date
function formatDate(dateStr: string): string {
  return formatCalendarDate(dateStr, { format: { day: '2-digit', month: 'short' } })
}

// Get max amount for bar width calculation
const maxMonthlyAmount = computed(() => {
  if (!paymentTrends.value) return 1
  const max = Math.max(...paymentTrends.value.monthly_totals.map(m => m.amount.amount))
  return max > 0 ? max : 1
})

function getBarWidth(amount: number): number {
  return (amount / maxMonthlyAmount.value) * 100
}

// Style helpers
function getRateClass(rate: number): string {
  if (rate >= 80) return 'text-green-600'
  if (rate >= 50) return 'text-orange-500'
  return 'text-red-600'
}

function getRateBadgeClass(rate: number): string {
  if (rate >= 80) return 'bg-green-100 text-green-800'
  if (rate >= 50) return 'bg-orange-100 text-orange-800'
  return 'bg-red-100 text-red-800'
}

function getDaysPastDueClass(days: number): string {
  if (days > 90) return 'bg-red-100 text-red-800'
  if (days > 30) return 'bg-orange-100 text-orange-800'
  return 'bg-yellow-100 text-yellow-800'
}

function getStatusBadgeClass(status: string): string {
  switch (status) {
    case 'paid':
      return 'bg-green-100 text-green-800'
    case 'partial':
      return 'bg-orange-100 text-orange-800'
    case 'overdue':
      return 'bg-red-100 text-red-800'
    case 'pending':
    default:
      return 'bg-gray-100 text-gray-800'
  }
}

// PDF Generation Functions
function openOwnerStatementModal() {
  showPdfMenu.value = false
  showOwnerModal.value = true
  selectedOwnerForPdf.value = ''
}

function closeOwnerModal() {
  showOwnerModal.value = false
  selectedOwnerForPdf.value = ''
}

async function generateOwnerStatementPdf() {
  if (!selectedOwnerForPdf.value) return

  isGeneratingPdf.value = true
  pdfError.value = null
  pdfSuccess.value = null

  try {
    const ownerData = JSON.parse(selectedOwnerForPdf.value)
    const request: GenerateOwnerStatementRequest = {
      owner_id: ownerData.id,
      owner_code: ownerData.code,
      year: selectedYear.value,
      language: pdfLanguage.value
    }

    const response = await propertyTaxApi.generateOwnerStatement(request)

    // Show success message
    pdfSuccess.value = t('propertyTax.reports.pdfGenerated')

    // If there's a download URL, open it
    if (response.pdf_download_url) {
      window.open(response.pdf_download_url, '_blank')
    } else if (response.document_id) {
      // Construct download URL using helper (handles dev/prod differences)
      const downloadUrl = buildDocumentDownloadUrl(response.document_id)
      window.open(downloadUrl, '_blank')
    }

    closeOwnerModal()
  } catch (err: any) {
    console.error('Failed to generate owner statement:', err)
    pdfError.value = err.message || t('propertyTax.reports.pdfGenerationFailed')
  } finally {
    isGeneratingPdf.value = false
  }
}

async function generateYearlySummaryPdf() {
  showPdfMenu.value = false
  isGeneratingPdf.value = true
  pdfError.value = null
  pdfSuccess.value = null

  try {
    const request: GenerateYearlySummaryRequest = {
      year: selectedYear.value,
      language: pdfLanguage.value
    }

    const response = await propertyTaxApi.generateYearlySummary(request)

    // Show success message
    pdfSuccess.value = t('propertyTax.reports.pdfGenerated')

    // If there's a download URL, open it
    if (response.pdf_download_url) {
      window.open(response.pdf_download_url, '_blank')
    } else if (response.document_id) {
      // Construct download URL using helper (handles dev/prod differences)
      const downloadUrl = buildDocumentDownloadUrl(response.document_id)
      window.open(downloadUrl, '_blank')
    }
  } catch (err: any) {
    console.error('Failed to generate yearly summary:', err)
    pdfError.value = err.message || t('propertyTax.reports.pdfGenerationFailed')
  } finally {
    isGeneratingPdf.value = false
  }
}

// Close dropdown when clicking outside
function handleClickOutside(event: MouseEvent) {
  if (pdfDropdownRef.value && !pdfDropdownRef.value.contains(event.target as Node)) {
    showPdfMenu.value = false
  }
}

// Load reports on mount
onMounted(() => {
  loadReports()
  document.addEventListener('click', handleClickOutside)
})

// Cleanup
onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>
