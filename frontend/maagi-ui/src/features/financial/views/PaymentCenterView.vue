<template>
  <div class="p-6 space-y-6">
    <!-- Title block — mirrors OwnerListView: title and subtitle sit alone
         in their own row so the actions bar below column-aligns cleanly. -->
    <div>
      <div class="flex flex-wrap items-center gap-3">
        <h1 class="text-3xl font-bold text-gray-900">{{ t('paymentCenter.title') }}</h1>
        <span
          v-if="isLive"
          class="inline-flex items-center gap-1.5 rounded-full bg-green-50 px-2.5 py-0.5 text-xs font-medium text-green-700 ring-1 ring-inset ring-green-600/20"
          :title="t('paymentCenter.live.hint')"
          data-testid="payment-center-live"
        >
          <span class="h-1.5 w-1.5 rounded-full bg-green-500" aria-hidden="true" />
          {{ t('paymentCenter.live.label') }}
        </span>
      </div>
      <p class="mt-2 text-gray-600">{{ t('paymentCenter.subtitle') }}</p>
    </div>

    <!-- Tabs — the same underline tabs as the other agency screens. Funds is the
         owner funds view; the others filter the disbursement list below. -->
    <div class="border-b border-gray-200">
      <nav class="-mb-px flex gap-6 overflow-x-auto" role="tablist" :aria-label="t('paymentCenter.title')" data-testid="payment-center-tabs">
        <button
          v-for="tabDef in PAYMENT_CENTER_TABS"
          :key="tabDef.value"
          type="button"
          role="tab"
          :aria-selected="activeTab === tabDef.value"
          :disabled="tabDef.disabled"
          class="inline-flex items-center gap-2 whitespace-nowrap border-b-2 px-1 py-3 text-sm font-medium"
          :class="tabClasses(tabDef)"
          :data-testid="`payment-center-tab-${tabDef.value}`"
          :title="tabDef.disabled ? t('paymentCenter.tabs.comingSoon') : undefined"
          @click="setActiveTab(tabDef.value)"
        >
          <component :is="TAB_ICONS[tabDef.value]" class="h-5 w-5" aria-hidden="true" />
          {{ t(`paymentCenter.tabs.${tabDef.value}`) }}
          <span
            v-if="tabDef.disabled"
            class="rounded-full bg-gray-100 px-2 py-0.5 text-xs font-semibold text-gray-400"
          >{{ t('paymentCenter.tabs.comingSoon') }}</span>
          <span
            v-else-if="tabDef.value !== 'funds'"
            class="rounded-full px-2 py-0.5 text-xs font-semibold"
            :class="activeTab === tabDef.value ? 'bg-primary-100 text-primary-700' : 'bg-gray-100 text-gray-600'"
          >{{ tabCounts[tabDef.value] }}</span>
        </button>
      </nav>
    </div>

    <!-- Toolbar for the selected tab — one search (owners on Funds, disbursements
         elsewhere) and only the actions that make sense on this tab.
         Search on the left, primary actions on the right,
         same justify-between pattern as the rest of the agency screens.
         The search input has flex-1 max-w-md so it grows up to a sensible
         cap on wide screens but shrinks gracefully when actions need room. -->
    <div class="flex items-center justify-between gap-4 flex-wrap">
      <!-- Search — moved out of the filter chip row into the actions bar. Batches and the
           approvals queue have no search: they are short lists of their own. -->
      <div v-if="activeTab !== 'approvals' && activeTab !== 'batches'" class="relative flex-1 min-w-[240px] max-w-md">
        <span class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3 text-gray-400">
          <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M8 4a4 4 0 100 8 4 4 0 000-8zM2 8a6 6 0 1110.89 3.476l4.817 4.817a1 1 0 01-1.414 1.414l-4.816-4.816A6 6 0 012 8z" clip-rule="evenodd" />
          </svg>
        </span>
        <input
          v-if="activeTab === 'funds'"
          v-model="fundsSearch"
          type="search"
          class="block w-full rounded-md border border-gray-300 bg-white py-2 pl-9 pr-9 text-sm placeholder-gray-400 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          :placeholder="t('paymentCenter.funds.search')"
          :aria-label="t('paymentCenter.funds.search')"
          data-testid="funds-search"
        />
        <input
          v-else
          v-model="searchInput"
          type="search"
          class="block w-full rounded-md border border-gray-300 bg-white py-2 pl-9 pr-9 text-sm placeholder-gray-400 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          :placeholder="t('paymentCenter.search.placeholder')"
          :aria-label="t('paymentCenter.search.ariaLabel')"
          data-testid="search-input"
          @input="onSearchInput"
        />
        <button
          v-if="activeTab === 'funds' ? fundsSearch : searchInput"
          type="button"
          class="absolute inset-y-0 right-0 flex items-center pr-3 text-gray-400 hover:text-gray-600"
          :aria-label="t('paymentCenter.search.clear')"
          data-testid="search-clear"
          @click="activeTab === 'funds' ? (fundsSearch = '') : clearSearch()"
        >
          <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
          </svg>
        </button>
      </div>

      <!-- Action buttons — right-aligned -->
      <div class="flex items-center gap-2 flex-wrap justify-end" data-testid="header-cta-group">
        <!-- Generate statement: opens the statement panel without leaving the page. -->
        <button
          v-if="activeTab === 'history'"
          type="button"
          class="inline-flex items-center gap-1.5 px-3 py-2 border border-gray-300 text-sm font-medium rounded-md bg-white text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-blue-500"
          data-testid="generate-statement-btn"
          @click="openStatementPanel()"
        >
          <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
          </svg>
          {{ t('paymentCenter.actions.generateStatement') }}
        </button>

        <!-- Prepare a wave — Phase 3 will wire the bulk-selection workspace.
             For now it routes to the disbursement list pre-filtered to
             payee_type=owner + status=draft as a soft entry point. -->
        <button
          v-if="activeTab === 'funds' && !fundsAsOf"
          type="button"
          class="inline-flex items-center gap-1.5 px-3 py-2 border border-gray-300 text-sm font-medium rounded-md bg-white text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-blue-500"
          @click="prepareWave"
          data-testid="prepare-wave-btn"
        >
          <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l4-4 4 4M7 4v16M21 16l-4 4-4-4M17 20V4" />
          </svg>
          {{ t('paymentCenter.actions.prepareWave') }}
        </button>

        <!-- Bank file upload — Phase 4 (bank reconciliation feed). Disabled
             with a tooltip until the feature lands so operators see what's
             coming without thinking it's broken. -->
        <button
          v-if="activeTab === 'payables'"
          type="button"
          class="inline-flex items-center gap-1.5 px-3 py-2 border border-gray-200 text-sm font-medium rounded-md bg-gray-50 text-gray-400 cursor-not-allowed"
          :title="t('paymentCenter.actions.uploadBankFileComingSoon')"
          disabled
          data-testid="upload-bank-file-btn"
        >
          <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12" />
          </svg>
          {{ t('paymentCenter.actions.uploadBankFile') }}
        </button>

        <button
          v-if="(activeTab === 'funds' && !fundsAsOf) || activeTab === 'payables'"
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2 border border-gray-300 text-sm font-medium rounded-md bg-white text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          data-testid="pay-tax-btn"
          @click="showPayTax = true"
        >
          {{ t('paymentCenter.payTax.action') }}
        </button>

        <button
          v-if="(activeTab === 'funds' && !fundsAsOf) || activeTab === 'payables'"
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          @click="showModal = true"
          data-testid="new-disbursement-btn"
        >
          <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          {{ t('paymentCenter.newDisbursement') }}
        </button>
      </div>
    </div>

    <PaymentCenterFundsTab
      v-if="activeTab === 'funds'"
      ref="fundsTab"
      :search="fundsSearch"
      :as-of="fundsAsOf"
      @update:as-of="setFundsAsOf"
      @disburse="openOwnerDisbursement"
      @prepare-batch="openBatchPlan"
    />

    <PaymentCenterBatchesTab
      v-else-if="activeTab === 'batches'"
      ref="batchesTab"
      @loaded="batchCount = $event"
    />

    <PaymentCenterApprovalsTab
      v-else-if="activeTab === 'approvals'"
      ref="approvalsTab"
      @loaded="approvalsCount = $event"
      @open-disbursement="openDetail"
      @view-batch="viewBatchById"
      @disburse="openOwnerDisbursement"
      @changed="onApprovalsChanged"
    />

    <template v-else>
    <!-- Payables: one card per step, in the Funds card style; each filters the list below. -->
    <div v-if="activeTab === 'payables'" class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4" data-testid="payables-steps">
      <PaymentCenterKpiCard
        v-for="card in stepCards"
        :key="card.key"
        :label="card.label"
        :value="card.value"
        :sub="card.sub"
        :icon="card.icon"
        :tone="card.tone"
        :active="payablesStep === card.key"
        :data-testid="`payables-step-${card.key}`"
        @click="setPayablesStep(card.key)"
      />
    </div>

    <!-- Filters: payee type on both lists; status and the period on History. -->
    <div class="flex flex-wrap items-center gap-x-5 gap-y-3" data-testid="list-filters">
      <label class="flex items-center gap-2 text-sm text-gray-600" for="payee-type-filter">
        {{ t('paymentCenter.filters.typeLabel') }}
        <select
          id="payee-type-filter"
          :value="activeTypeFilter"
          class="rounded-md border-gray-300 py-1.5 pr-8 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
          data-testid="type-filter"
          @change="setTypeFilter(($event.target as HTMLSelectElement).value as TypeFilterValue)"
        >
          <option v-for="typeOpt in typeOptions" :key="typeOpt.value" :value="typeOpt.value">
            {{ t(`paymentCenter.filters.type.${typeOpt.value}`) }}
          </option>
        </select>
      </label>

      <label v-if="activeTab === 'history' && !historyBills" class="flex items-center gap-2 text-sm text-gray-600" for="history-status-filter">
        {{ t('paymentCenter.filters.statusLabel') }}
        <select
          id="history-status-filter"
          :value="activeStatusFilter"
          class="rounded-md border-gray-300 py-1.5 pr-8 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
          data-testid="status-filter"
          @change="setStatusFilter(($event.target as HTMLSelectElement).value as StatusFilterValue)"
        >
          <option v-for="statusOpt in statusOptions" :key="statusOpt.value" :value="statusOpt.value">
            {{ t(`paymentCenter.filters.status.${statusOpt.value}`) }}
          </option>
        </select>
      </label>

      <!-- History period: the day the money left -->
      <div v-if="activeTab === 'history'" class="flex flex-wrap items-center gap-2 text-sm text-gray-600" data-testid="history-period">
        <span>{{ t('paymentCenter.history.period') }}</span>
        <label class="sr-only" for="history-paid-from">{{ t('paymentCenter.history.from') }}</label>
        <input
          id="history-paid-from"
          v-model="paidFrom"
          type="date"
          class="rounded-md border-gray-300 py-1.5 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
          data-testid="history-paid-from"
          @change="applyPaidPeriod"
        />
        <span class="text-gray-400">–</span>
        <label class="sr-only" for="history-paid-to">{{ t('paymentCenter.history.to') }}</label>
        <input
          id="history-paid-to"
          v-model="paidTo"
          type="date"
          class="rounded-md border-gray-300 py-1.5 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
          data-testid="history-paid-to"
          @change="applyPaidPeriod"
        />
        <button
          v-if="paidFrom || paidTo"
          type="button"
          class="text-xs font-medium text-primary-700 hover:underline"
          data-testid="history-period-clear"
          @click="clearPaidPeriod"
        >{{ t('paymentCenter.history.clear') }}</button>
      </div>
    </div>

    <!-- History totals: every payment matching the filters, and supplier bills paid in the period. -->
    <div v-if="activeTab === 'history' && !historyBills" class="flex flex-wrap items-center gap-x-6 gap-y-1 text-sm text-gray-600" data-testid="history-totals">
      <span v-if="pagination && pagination.amountTotal != null" data-testid="history-total">
        {{ t('paymentCenter.history.bills.payments', { count: pagination.total }, pagination.total) }} ·
        <span class="font-semibold tabular-nums text-gray-900">{{ formatMoney({ amount: fromMinorUnits(pagination.amountTotal, pagination.currency || 'XOF'), currency: pagination.currency || 'XOF' }) }}</span>
      </span>
      <span v-if="paidBills.count" data-testid="history-bills-summary">
        {{ t('paymentCenter.history.bills.summary', { count: paidBills.count }, paidBills.count) }} ·
        <span class="font-semibold tabular-nums text-gray-900">{{ formatMoney({ amount: fromMinorUnits(paidBills.total, paidBills.currency), currency: paidBills.currency }) }}</span>
        <button type="button" class="ml-1 font-medium text-primary-700 hover:underline" data-testid="history-bills-show" @click="setTypeFilter('bills')">
          {{ t('paymentCenter.history.bills.show') }}
        </button>
      </span>
    </div>
    <PayablesBillsPanel
      v-if="historyBills"
      ref="historyBillsPanel"
      mode="paid"
      :paid-from="paidFrom"
      :paid-to="paidTo"
    />

    <!-- Supplier bills approved and not yet paid: obligations with no disbursement yet. -->
    <PayablesBillsPanel
      v-if="activeTab === 'payables' && (payablesStep === '' || payablesStep === 'bills')"
      ref="billsPanel"
      @loaded="billsCount = $event"
      @summary="billsTotal = $event.total"
      @paid="onBillPaid"
      @prepare="prepareBillPayment"
    />

    <!-- Bulk toolbar (shown when rows are selected) -->
    <div
      v-if="selectedIds.size > 0 && !billsOnly"
      class="flex items-center gap-4 px-4 py-3 bg-blue-50 rounded-lg border border-blue-200"
      data-testid="bulk-toolbar"
    >
      <span class="text-sm font-medium text-blue-800">
        {{ t('paymentCenter.bulk.selected', { count: selectedIds.size }) }}
      </span>
      <button
        type="button"
        class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:opacity-50"
        :disabled="isBulkActing"
        @click="bulkRequestSignature"
        data-testid="bulk-request-signature-btn"
      >
        {{ t('paymentCenter.bulk.requestSignature', { count: selectedIds.size }) }}
      </button>
    </div>

    <!-- Table -->
    <div v-if="!billsOnly" class="bg-white rounded-lg shadow overflow-hidden">
      <!-- Loading state -->
      <div v-if="store.loading && store.items.length === 0" class="py-16 text-center" data-testid="loading">
        <div class="inline-flex items-center gap-2 text-gray-500">
          <div class="animate-spin rounded-full h-5 w-5 border-b-2 border-blue-600" />
          <span class="text-sm">{{ t('paymentCenter.loading') }}</span>
        </div>
      </div>

      <!-- Empty state -->
      <div
        v-else-if="store.items.length === 0"
        class="py-16 px-6 text-center"
        data-testid="empty-state"
      >
        <svg class="mx-auto h-12 w-12 text-gray-300" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z" />
        </svg>
        <p class="mt-3 text-sm font-medium text-gray-700">{{ t('paymentCenter.empty') }}</p>
        <p class="mt-2 text-xs text-gray-500 max-w-md mx-auto">{{ t('paymentCenter.emptyHint') }}</p>
      </div>

      <!-- Empty state — disbursements exist, but none match the active sub-tab. -->
      <div
        v-else-if="tabFilteredItems.length === 0"
        class="py-16 px-6 text-center"
        data-testid="tab-empty-state"
      >
        <svg class="mx-auto h-12 w-12 text-gray-300" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z" />
        </svg>
        <p class="mt-3 text-sm font-medium text-gray-700">{{ t('paymentCenter.emptyTab') }}</p>
      </div>

      <!-- Table content -->
      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th v-if="activeTab !== 'history'" scope="col" class="relative px-4 py-3 w-8">
                <input
                  type="checkbox"
                  class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                  :checked="allSelected"
                  :aria-label="t('paymentCenter.table.selectAll')"
                  @change="toggleSelectAll"
                />
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('paymentCenter.table.payee') }}
              </th>
              <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('paymentCenter.table.amount') }}
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('paymentCenter.payables.funding') }}
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider hidden sm:table-cell">
                {{ t('paymentCenter.table.destination') }}
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider hidden md:table-cell">
                {{ t('paymentCenter.table.method') }}
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('paymentCenter.table.status') }}
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider hidden lg:table-cell">
                {{ activeTab === 'history' ? t('paymentCenter.history.date') : t('paymentCenter.table.age') }}
              </th>
              <th scope="col" class="relative px-4 py-3 w-10">
                <span class="sr-only">{{ t('paymentCenter.table.actions') }}</span>
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-100">
            <template v-for="item in tabFilteredItems" :key="item.id">
              <!-- Main row -->
              <tr
                class="hover:bg-gray-50 cursor-pointer"
                @click="openDetail(item.id)"
                :data-testid="`disbursement-row-${item.id}`"
              >
                <td v-if="activeTab !== 'history'" class="px-4 py-2.5" @click.stop>
                  <input
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                    :checked="selectedIds.has(item.id)"
                    @change="toggleSelect(item.id)"
                  />
                </td>
                <td class="min-w-[14rem] px-4 py-2.5">
                  <div class="flex min-w-0 items-center gap-3">
                    <span
                      class="flex h-8 w-8 flex-none items-center justify-center rounded-lg bg-gray-100 text-gray-500"
                      :title="t(`paymentCenter.filters.type.${item.payeeType}`)"
                    >
                      <component :is="payeeTypeIcon(item.payeeType)" class="h-4 w-4" aria-hidden="true" />
                    </span>
                    <div class="min-w-0">
                      <span class="block truncate text-sm font-medium text-gray-900" :title="payeeMeta(item).name">
                        {{ payeeMeta(item).name }}
                      </span>
                      <span class="block truncate text-xs text-gray-500">
                        {{ t(`paymentCenter.filters.type.${item.payeeType}`) }}<template v-if="payeeMeta(item).code"> · {{ payeeMeta(item).code }}</template>
                      </span>
                    </div>
                  </div>
                </td>
                <td class="px-4 py-2.5 text-right">
                  <span class="text-sm font-semibold text-gray-900 whitespace-nowrap">
                    {{ formatMoney(item.amount) }}
                  </span>
                </td>
                <td class="px-4 py-2.5" :data-testid="`disbursement-funding-${item.id}`">
                  <span class="inline-flex items-center gap-1.5 whitespace-nowrap text-sm text-gray-700">
                    <span class="h-2 w-2 flex-none rounded-full" :class="FUNDING_DOT[fundingSource(item)]" aria-hidden="true" />
                    {{ t(`paymentCenter.funding.${fundingSource(item)}`) }}
                  </span>
                  <p v-if="item.funding?.advance" class="mt-0.5 whitespace-nowrap text-xs text-amber-800">
                    {{ t('paymentCenter.payables.plusAdvance', { amount: formatMoney(fromMinorUnits(item.funding.advance, item.amount.currency), item.amount.currency) }) }}
                    · {{ t(`paymentCenter.batches.advanceStatus.${item.funding.advanceStatus || 'requested'}`) }}
                  </p>
                  <button
                    v-if="item.funding?.batchId"
                    type="button"
                    class="mt-0.5 block text-xs font-medium text-primary-700 underline hover:no-underline"
                    @click.stop="viewBatchById(item.funding.batchId)"
                  >{{ item.funding.batchReference }}</button>
                </td>
                <td class="px-4 py-2.5 hidden sm:table-cell">
                  <span class="text-sm text-gray-500 truncate block max-w-[120px]">
                    {{ destinationText(item) }}
                  </span>
                </td>
                <td class="px-4 py-2.5 hidden md:table-cell">
                  <span class="text-sm text-gray-700">
                    {{ t(`disbursement.method.${item.method}`) }}
                  </span>
                </td>
                <td class="px-4 py-2.5">
                  <span
                    class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                    :class="statusBadgeClass(item.status)"
                  >
                    {{ t(`disbursement.status.${item.status}`) }}
                  </span>
                </td>
                <td class="px-4 py-2.5 hidden lg:table-cell">
                  <span v-if="activeTab === 'history'" class="whitespace-nowrap text-xs text-gray-600" :data-testid="`paid-on-${item.id}`">{{ paidOn(item) }}</span>
                  <span v-else class="text-xs text-gray-500">{{ formatAge(item.createdAt) }}</span>
                </td>
                <td class="px-4 py-2.5" @click.stop>
                  <div class="flex items-center gap-1">
                    <button
                      v-if="activeTab === 'history' && item.payeeType === 'owner'"
                      type="button"
                      class="rounded-md p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700 focus:outline-none focus:ring-2 focus:ring-blue-500"
                      :aria-label="t('paymentCenter.statementPanel.rowAction')"
                      :title="t('paymentCenter.statementPanel.rowAction')"
                      :data-testid="`statement-btn-${item.id}`"
                      @click.stop="openStatementPanel({ ownerId: item.payeeId, period: statementPeriod(item) })"
                    >
                      <DocumentTextIcon class="h-4 w-4" aria-hidden="true" />
                    </button>
                    <DisbursementTransitionMenu
                      :disbursement="item"
                      @transitioned="onTransitioned"
                    />
                  </div>
                </td>
              </tr>

            </template>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Pagination -->
    <div
      v-if="!billsOnly && pagination && pagination.totalPages > 1"
      class="flex items-center justify-between"
      data-testid="pagination"
    >
      <p class="text-sm text-gray-500">
        {{ t('paymentCenter.pagination.page', { page: pagination.page, total: pagination.totalPages }) }}
      </p>
      <div class="flex gap-2">
        <button
          type="button"
          class="px-3 py-1.5 text-sm border border-gray-300 rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          :disabled="!pagination.hasPrevious"
          @click="goToPage(pagination.page - 1)"
        >
          {{ t('paymentCenter.pagination.previous') }}
        </button>
        <button
          v-for="pg in visiblePages"
          :key="pg"
          type="button"
          class="px-3 py-1.5 text-sm border rounded-md"
          :class="pg === pagination.page ? 'border-blue-500 bg-blue-600 text-white' : 'border-gray-300 bg-white text-gray-700 hover:bg-gray-50'"
          @click="goToPage(pg)"
        >
          {{ pg }}
        </button>
        <button
          type="button"
          class="px-3 py-1.5 text-sm border border-gray-300 rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          :disabled="!pagination.hasNext"
          @click="goToPage(pagination.page + 1)"
        >
          {{ t('paymentCenter.pagination.next') }}
        </button>
      </div>
    </div>

    </template>

    <!-- RecordDisbursementModal -->
    <RecordDisbursementModal
      v-model="showModal"
      :prefill="modalPrefill"
      @created="onDisbursementCreated"
      @batch-created="onModalBatch"
      @pay-tax="showPayTax = true"
    />

    <PayTaxDialog v-model:open="showPayTax" @created="onTaxPaymentsCreated" />

    <!-- Detail drawer (row click → slide-over) -->
    <PaymentCenterStatementPanel
      :open="statementPanel.open"
      :owner-id="statementPanel.ownerId"
      :period="statementPanel.period"
      @close="statementPanel.open = false"
    />

    <DisbursementDetailDrawer
      v-model="detailOpen"
      :disbursement-id="detailId"
      @transitioned="onDetailTransitioned"
    />

    <!-- Prepare a batch: funding plan for the selected owners -->
    <BatchPlanDrawer
      v-model="showWaveDrawer"
      :owners="batchOwners"
      @created="onBatchCreated"
      @view="viewBatch"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, nextTick, onMounted, onUnmounted, watch, type Component } from 'vue'
import {
  BanknotesIcon,
  BuildingLibraryIcon,
  ClockIcon,
  DocumentTextIcon,
  HomeModernIcon,
  PaperAirplaneIcon,
  PencilSquareIcon,
  ReceiptPercentIcon,
  RectangleStackIcon,
  ShieldCheckIcon,
  UserIcon,
  WalletIcon,
  WrenchScrewdriverIcon,
} from '@heroicons/vue/24/outline'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useDisbursementsStore } from '@/stores/disbursements'
import type { Disbursement } from '@/stores/disbursements'
import type { DisbursementStatus } from '@/services/disbursementApi'
import type { DisbursementPayeeType } from '@/services/disbursementApi'
import { formatMoney } from '@/utils/currency'
import { debounce } from '@/utils/debounce'
import PayTaxDialog from '../components/tax/PayTaxDialog.vue'
import RecordDisbursementModal from '../components/disbursements/RecordDisbursementModal.vue'
import DisbursementTransitionMenu from '../components/disbursements/DisbursementTransitionMenu.vue'
import PaymentCenterStatementPanel from '../components/statements/PaymentCenterStatementPanel.vue'
import DisbursementDetailDrawer from '../components/disbursements/DisbursementDetailDrawer.vue'
import BatchPlanDrawer from '../components/batches/BatchPlanDrawer.vue'
import PaymentCenterBatchesTab from '../components/batches/PaymentCenterBatchesTab.vue'
import PaymentCenterApprovalsTab from '../components/approvals/PaymentCenterApprovalsTab.vue'
import { paymentExceptionsApi } from '@/services/paymentExceptionsApi'
import PayablesBillsPanel from '../components/payables/PayablesBillsPanel.vue'
import type { Expense } from '@/features/expenses/types/expense'
import { expensesApiClient } from '@/features/expenses/services/expenseApi'
import { FUNDING_DOT, type FundingKey } from '../components/payables/funding'
import PaymentCenterKpiCard, { type KpiTone } from '../components/PaymentCenterKpiCard.vue'
import { disbursementApi } from '@/services/disbursementApi'
import { useSSE } from '@/composables/useSSE'
import { fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { disbursementBatchesApi, type DisbursementBatch } from '@/services/disbursementBatchesApi'
import PaymentCenterFundsTab from '../components/funds/PaymentCenterFundsTab.vue'
import type { OwnerFundsSummary } from '@/services/ownerFundsApi'

const { t } = useI18n()
const store = useDisbursementsStore()
const route = useRoute()
const router = useRouter()

// ─── Prepare-a-wave CTA ───────────────────────────────────────────────────────
// Opens the wave-builder drawer. The drawer fetches owners with a positive
// account balance (= agency owes them money), lets the operator multi-select,
// and bulk-creates draft disbursements in one pass.

// From the toolbar: every owner with money to disburse. From the Funds footer: the selection.
function prepareWave(): void {
  openBatchPlan(fundsTab.value?.readyOwners() ?? [])
}

function openBatchPlan(owners: OwnerFundsSummary[]): void {
  batchOwners.value = owners
  showWaveDrawer.value = true
}

async function onBatchCreated(): Promise<void> {
  // The new drafts reduce what owners have available and appear in Payables.
  void fundsTab.value?.reload()
  void batchesTab.value?.reload()
  await Promise.all([store.fetchList(), store.fetchKPIs()])
}

async function viewBatch(batch: DisbursementBatch): Promise<void> {
  showWaveDrawer.value = false
  await viewBatchById(batch.id)
}

// More than the owner had available with an advance: the modal prepared a batch; show it.
async function onModalBatch(batch: DisbursementBatch): Promise<void> {
  await onBatchCreated()
  await viewBatchById(batch.id)
}

async function viewBatchById(id: string): Promise<void> {
  setActiveTab('batches')
  await nextTick()
  void batchesTab.value?.open(id)
}

// An advance approved or rejected from the queue changes batches and payables.
async function onApprovalsChanged(): Promise<void> {
  disbursementBatchesApi.list().then(b => { batchCount.value = b.length }).catch(() => undefined)
  await Promise.all([store.fetchList(), store.fetchKPIs()])
}

// ─── State ────────────────────────────────────────────────────────────────────

const showModal = ref(false)
const showPayTax = ref(false)
const showWaveDrawer = ref(false)
const batchOwners = ref<OwnerFundsSummary[]>([])
const batchesTab = ref<InstanceType<typeof PaymentCenterBatchesTab> | null>(null)
const batchCount = ref(0)
const approvalsCount = ref(0)
const billsCount = ref(0)
const payablesTotal = ref(0)
const historyTotal = ref(0)
const approvalsTab = ref<InstanceType<typeof PaymentCenterApprovalsTab> | null>(null)
const billsPanel = ref<InstanceType<typeof PayablesBillsPanel> | null>(null)

// Tab chips count every payable and every past payment, not just the loaded page.
async function refreshCounts(): Promise<void> {
  const [payables, history] = await Promise.all([
    disbursementApi.list({ statuses: PAYABLE_STATUSES, pageSize: 1 }).catch(() => null),
    disbursementApi.list({ statuses: HISTORY_STATUSES, pageSize: 1 }).catch(() => null),
  ])
  if (payables) payablesTotal.value = payables.total
  if (history) historyTotal.value = history.total
  try {
    paidBillsAllTime.value = (await expensesApiClient.listExpenses({ status: 'paid' }, 1, 1)).total
  } catch {
    // keep the last count
  }
}

// ─── Live updates ─────────────────────────────────────────────────────────────
// Any payment write in the agency (a disbursement signed, an advance approved, bank details added,
// a batch sent) is announced on the financial SSE stream; the page refetches what it shows.
let liveTimer: ReturnType<typeof setTimeout> | null = null
function scheduleLiveRefresh(): void {
  if (liveTimer) clearTimeout(liveTimer)
  liveTimer = setTimeout(() => { void refreshLive() }, 800)
}

async function refreshLive(): Promise<void> {
  void refreshCounts()
  disbursementBatchesApi.list().then(b => { batchCount.value = b.length }).catch(() => undefined)
  paymentExceptionsApi.list().then(l => { approvalsCount.value = l.actionTotal }).catch(() => undefined)
  void fundsTab.value?.reload()
  void batchesTab.value?.reload()
  void approvalsTab.value?.reload()
  void billsPanel.value?.reload()
  void historyBillsPanel.value?.reload()
  if (activeTab.value === 'history') void refreshPaidBills()
  const payeeType = activeTypeFilter.value === 'all' || activeTypeFilter.value === 'bills' ? undefined : activeTypeFilter.value
  await Promise.all([store.fetchList(), store.fetchKPIs(payeeType)])
}

const { isConnected: isLive } = useSSE({ endpoint: 'financial', events: ['financial_update'], onEvent: () => scheduleLiveRefresh() })
const selectedIds = ref<Set<string>>(new Set())
const isBulkActing = ref(false)

// Detail drawer state, mirrored to the URL via ?d=<id> for deep linking.
const detailOpen = ref(false)
const detailId = ref<string | null>(null)

// Search box, 300ms debounce. The input value updates immediately for
// responsive typing; the fetch is delayed so we don't burn a request per
// keystroke on a 2k-row dataset.
const searchInput = ref('')

// 'bills' (History only): supplier bills paid, which are expenses rather than disbursements.
type TypeFilterValue = DisbursementPayeeType | 'all' | 'bills'
type StatusFilterValue = DisbursementStatus | 'all'

const activeTypeFilter = ref<TypeFilterValue>('all')
const activeStatusFilter = ref<StatusFilterValue>('all')

// ─── Constants ────────────────────────────────────────────────────────────────

const TYPE_FILTER_OPTIONS: { value: TypeFilterValue }[] = [
  { value: 'all' },
  { value: 'owner' },
  { value: 'vendor' },
  { value: 'renter' },
  { value: 'tax_authority' },
  { value: 'other' },
]


// ─── Sub-tabs (F1 remap) ────────────────────────────────────────────────────
// A filter-chip bar over the list, read client-side from whatever
// `store.items` already holds — no new backend endpoint. The disbursement
// lifecycle has no literal "blocked" or "pending approval" status, so
// Approvals/Blocked map onto the closest existing statuses
// (pending_signature / failed respectively). "Batches" has no data source
// yet — disbursements aren't tagged with a wave/batch id — so it's rendered
// disabled rather than faked.

type PaymentCenterTab =
  | 'funds'
  | 'payables'
  | 'batches'
  | 'approvals'
  | 'history'

interface PaymentCenterTabDef {
  value: PaymentCenterTab
  disabled?: boolean
}

const TAB_ICONS: Record<PaymentCenterTab, Component> = {
  funds: WalletIcon,
  payables: ReceiptPercentIcon,
  batches: RectangleStackIcon,
  approvals: ShieldCheckIcon,
  history: ClockIcon,
}

const PAYMENT_CENTER_TABS: PaymentCenterTabDef[] = [
  { value: 'funds' },
  { value: 'payables' },
  { value: 'batches' },
  { value: 'approvals' },
  { value: 'history' },
]

// Older deep links (Control Center, bookmarks) used per-payee and per-state tabs.
const LEGACY_TABS: Record<string, PaymentCenterTab> = {
  owners: 'funds',
  vendors: 'payables',
  blocked: 'approvals',
}

// "Payables" = everything not yet sent. Once the bank or operator confirms a
// disbursement it moves to "History", so each one is in exactly one of them.
const PAYABLE_STATUSES: DisbursementStatus[] = ['draft', 'pending_signature', 'deposited']
const HISTORY_STATUSES: DisbursementStatus[] = ['confirmed', 'cancelled', 'failed']

// The statuses a list tab asks the server for, so its counts and pages are complete.
function tabStatuses(tab: PaymentCenterTab): DisbursementStatus[] {
  return tab === 'history' ? HISTORY_STATUSES : PAYABLE_STATUSES
}

const statusOptions = computed<{ value: StatusFilterValue }[]>(() => [
  { value: 'all' },
  ...tabStatuses(activeTab.value).map(value => ({ value })),
])

// ─── Payables steps ───────────────────────────────────────────────────────────
// One card per step of a payment not yet sent; clicking one filters the list to it.
type PayablesStep = '' | 'draft' | 'pending_signature' | 'deposited' | 'bills'
const payablesStep = ref<PayablesStep>('')
const billsTotal = ref(0)
const billsOnly = computed(() =>
  (activeTab.value === 'payables' && payablesStep.value === 'bills') || historyBills.value)
// History can show supplier bills paid instead of disbursements ("Supplier bills" in the payee list).
const historyBills = computed(() => activeTab.value === 'history' && activeTypeFilter.value === 'bills')
const historyBillsPanel = ref<InstanceType<typeof PayablesBillsPanel> | null>(null)
const paidBills = ref({ count: 0, total: 0, currency: 'XOF' })
const paidBillsAllTime = ref(0)

const typeOptions = computed<{ value: TypeFilterValue }[]>(() =>
  activeTab.value === 'history' ? [...TYPE_FILTER_OPTIONS, { value: 'bills' }] : TYPE_FILTER_OPTIONS)

/** Supplier bills paid in the History period (count and exact total). */
async function refreshPaidBills(): Promise<void> {
  try {
    const res = await expensesApiClient.listExpenses({
      status: 'paid', ...(paidFrom.value ? { paid_from: paidFrom.value } : {}), ...(paidTo.value ? { paid_to: paidTo.value } : {}),
    }, 1, 1)
    paidBills.value = { count: res.total, total: res.amount_total ?? 0, currency: res.currency || 'XOF' }
  } catch {
    paidBills.value = { count: 0, total: 0, currency: 'XOF' }
  }
}

async function onBillPaid(): Promise<void> {
  void refreshCounts()
}

const stepCards = computed<Array<{ key: Exclude<PayablesStep, ''>; label: string; value: string; sub: string; icon: Component; tone: KpiTone }>>(() => {
  const k = kpis.value
  const cur = k?.currency ?? 'XOF'
  const step = (count: number | undefined, total: number | undefined) => ({
    value: formatMoney({ amount: total ?? 0, currency: cur }),
    sub: t('paymentCenter.payables.steps.count', { count: count ?? 0 }, count ?? 0),
  })
  return [
    { key: 'draft', label: t('paymentCenter.payables.steps.draft'), icon: PencilSquareIcon, tone: 'indigo', ...step(k?.pendingSignatureCount, k?.pendingSignatureTotal) },
    { key: 'pending_signature', label: t('paymentCenter.payables.steps.pending_signature'), icon: ClockIcon, tone: 'amber', ...step(k?.pendingDepositCount, k?.pendingDepositTotal) },
    { key: 'deposited', label: t('paymentCenter.payables.steps.deposited'), icon: PaperAirplaneIcon, tone: 'blue', ...step(k?.pendingConfirmationCount, k?.pendingConfirmationTotal) },
    { key: 'bills', label: t('paymentCenter.payables.steps.bills'), icon: DocumentTextIcon, tone: 'violet', value: formatMoney({ amount: billsTotal.value, currency: cur }), sub: t('paymentCenter.payables.bills.total', { count: billsCount.value }, billsCount.value) },
  ]
})

async function setPayablesStep(step: Exclude<PayablesStep, ''>): Promise<void> {
  payablesStep.value = payablesStep.value === step ? '' : step
  selectedIds.value = new Set()
  if (payablesStep.value === 'bills') return
  await setStatusFilter(payablesStep.value === '' ? 'all' : payablesStep.value)
}

const paidFrom = ref('')
const paidTo = ref('')

async function applyPaidPeriod(): Promise<void> {
  void refreshPaidBills()
  if (historyBills.value) return // the panel follows the period itself
  store.setFilter({ paidFrom: paidFrom.value || undefined, paidTo: paidTo.value || undefined, page: 1 })
  await store.fetchList()
}

function clearPaidPeriod(): Promise<void> {
  paidFrom.value = ''
  paidTo.value = ''
  return applyPaidPeriod()
}

// The statement side panel: opened bare, or for one owner and month.
const statementPanel = ref<{ open: boolean; ownerId: string | null; period: string | null }>({ open: false, ownerId: null, period: null })

function openStatementPanel(target?: { ownerId: string; period: string | null }): void {
  statementPanel.value = { open: true, ownerId: target?.ownerId || null, period: target?.period ?? null }
}

/** The month (YYYY-MM) of the date the History "Date" column shows. */
function statementPeriod(item: Disbursement): string | null {
  const at = item.depositedAt ?? item.confirmedAt ?? item.cancelledAt ?? item.failedAt ?? item.createdAt
  const m = /^(\d{4}-\d{2})/.exec(at ?? '')
  return m ? m[1] : null
}

/** The day the money left (or the payment was stopped). */
function paidOn(item: Disbursement): string {
  const at = item.depositedAt ?? item.confirmedAt ?? item.cancelledAt ?? item.failedAt
  return at ? formatCalendarDate(at) : '—'
}

// The account a payment goes to. Cash, cheque and other methods have none. A
// payment still being prepared needs one before it is sent; one already sent
// without it (imported history) went to an account that was never recorded.
const METHODS_WITH_ACCOUNT = new Set(['bank_transfer', 'mobile_money', 'wire_swift'])
const STATUSES_BEFORE_SENDING = new Set(['draft', 'pending_signature'])
function destinationText(item: Disbursement): string {
  const label = (item.destinationSnapshot as Record<string, unknown> | null | undefined)?.label
  if (typeof label === 'string' && label) return label
  if (!METHODS_WITH_ACCOUNT.has(item.method)) return '—'
  return STATUSES_BEFORE_SENDING.has(item.status)
    ? t('paymentCenter.table.noDestination')
    : t('paymentCenter.table.accountNotRecorded')
}

function fundingSource(item: Disbursement): FundingKey {
  return (item.funding?.source ?? 'agency_funds') as FundingKey
}

const activeTab = ref<PaymentCenterTab>('funds')

function matchesTab(item: Disbursement, tab: PaymentCenterTab): boolean {
  switch (tab) {
    case 'payables':
      return PAYABLE_STATUSES.includes(item.status)
    case 'history':
      return HISTORY_STATUSES.includes(item.status)
    default:
      return false
  }
}

// ─── Computed ─────────────────────────────────────────────────────────────────

const kpis = computed(() => store.kpis)
const pagination = computed(() => store.pagination)

// Counts shown on each tab chip — computed over `store.items`, i.e. the
// currently loaded page. Disabled tabs (no data source) always count 0.
const tabCounts = computed<Record<PaymentCenterTab, number>>(() => {
  const counts = {} as Record<PaymentCenterTab, number>
  for (const tabDef of PAYMENT_CENTER_TABS) {
    counts[tabDef.value] = tabDef.value === 'batches'
      ? batchCount.value
      : tabDef.value === 'approvals'
        ? approvalsCount.value
        : tabDef.value === 'payables'
          ? payablesTotal.value + billsCount.value
          : tabDef.value === 'history'
            ? historyTotal.value + paidBillsAllTime.value
            : 0
  }
  return counts
})

const tabFilteredItems = computed(() => store.items.filter(i => matchesTab(i, activeTab.value)))

const allSelected = computed(() =>
  tabFilteredItems.value.length > 0 && tabFilteredItems.value.every(i => selectedIds.value.has(i.id))
)

const visiblePages = computed(() => {
  if (!pagination.value) return []
  const { page, totalPages } = pagination.value
  const pages: number[] = []
  for (let p = Math.max(1, page - 2); p <= Math.min(totalPages, page + 2); p++) {
    pages.push(p)
  }
  return pages
})

// ─── Methods ──────────────────────────────────────────────────────────────────

function payeeTypeIcon(type: DisbursementPayeeType): Component {
  const icons: Record<DisbursementPayeeType, Component> = {
    owner: HomeModernIcon,
    vendor: WrenchScrewdriverIcon,
    renter: UserIcon,
    tax_authority: BuildingLibraryIcon,
    other: DocumentTextIcon,
  }
  return icons[type] ?? BanknotesIcon
}

/**
 * Extracts the display name and identifier code from a disbursement's payee
 * snapshot. The cell renders name on line 1 and code on line 2 — property is
 * intentionally NOT surfaced here, because the snapshot only captures ONE
 * property even when the owner has several, which would be misleading.
 */
function payeeMeta(item: Disbursement): { name: string; code: string } {
  const snap = (item.payeeSnapshot ?? {}) as Record<string, unknown>
  const rawName = (snap.name ?? snap.display_name ?? snap.first_name) as string | undefined
  const code = (snap.code as string | undefined) ?? ''
  return {
    name: rawName && rawName.trim() !== '' ? titledName(rawName, item.payeeSalutation, t) : item.payeeId,
    code,
  }
}

function statusBadgeClass(status: DisbursementStatus): string {
  const map: Record<DisbursementStatus, string> = {
    draft: 'bg-gray-100 text-gray-700',
    pending_signature: 'bg-yellow-100 text-yellow-800',
    deposited: 'bg-blue-100 text-blue-800',
    confirmed: 'bg-green-100 text-green-800',
    cancelled: 'bg-gray-100 text-gray-600',
    failed: 'bg-red-100 text-red-700',
  }
  return map[status] ?? 'bg-gray-100 text-gray-700'
}

function formatAge(createdAt: string): string {
  const now = Date.now()
  const created = new Date(createdAt).getTime()
  const diffMs = now - created
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))
  return diffDays === 0 ? t('paymentCenter.table.ageToday') : t('paymentCenter.table.ageDays', { count: diffDays }, diffDays)
}

function openDetail(id: string): void {
  detailId.value = id
  detailOpen.value = true
  // Reflect selection in the URL so the operator can share / refresh-and-stay.
  void router.replace({ query: { ...route.query, d: id } })
}

function toggleSelect(id: string): void {
  const next = new Set(selectedIds.value)
  if (next.has(id)) {
    next.delete(id)
  } else {
    next.add(id)
  }
  selectedIds.value = next
}

function toggleSelectAll(): void {
  if (allSelected.value) {
    selectedIds.value = new Set()
  } else {
    selectedIds.value = new Set(tabFilteredItems.value.map(i => i.id))
  }
}

// ─── Sub-tab selection ────────────────────────────────────────────────────────

function tabClasses(tabDef: PaymentCenterTabDef): string[] {
  if (tabDef.disabled) {
    return ['border-transparent', 'text-gray-300', 'cursor-not-allowed']
  }
  return activeTab.value === tabDef.value
    ? ['border-primary-600', 'text-primary-600']
    : ['border-transparent', 'text-gray-500', 'hover:border-gray-300', 'hover:text-gray-700']
}

function setActiveTab(tab: PaymentCenterTab): void {
  const tabDef = PAYMENT_CENTER_TABS.find(t => t.value === tab)
  if (tabDef?.disabled) return
  activeTab.value = tab
  // Clear row selection on tab switch — selected rows may no longer be visible.
  selectedIds.value = new Set()
  // Payables and History each ask the server for their own steps.
  if (tab === 'payables' || tab === 'history') {
    activeStatusFilter.value = 'all'
    payablesStep.value = ''
    if (tab !== 'history' && activeTypeFilter.value === 'bills') activeTypeFilter.value = 'all'
    if (tab === 'history') void refreshPaidBills()
    // The period belongs to History.
    if (tab !== 'history') {
      paidFrom.value = ''
      paidTo.value = ''
    }
    store.setFilter({ status: undefined, statuses: tabStatuses(tab), paidFrom: paidFrom.value || undefined, paidTo: paidTo.value || undefined, page: 1 })
    void store.fetchList()
  }
  // Keep ?tab= in sync so the view can be bookmarked and linked to.
  // The as-of day belongs to the Funds tab only.
  const { tab: _omit, as_of: asOf, ...rest } = route.query
  void router.replace({ query: tab === 'funds' ? (asOf ? { ...rest, as_of: asOf } : rest) : { ...rest, tab } })
}

// ─── Disburse from the Funds tab ──────────────────────────────────────────────

const fundsTab = ref<InstanceType<typeof PaymentCenterFundsTab> | null>(null)
const fundsSearch = ref('')
// A past calendar day (YYYY-MM-DD) to look at the funds as they stood then, or '' for today.
// Kept in ?as_of= so the view can be shared.
const fundsAsOf = ref(isPastDay(route.query.as_of) ? route.query.as_of : '')

function isPastDay(value: unknown): value is string {
  if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
  const now = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return value < `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
}

function setFundsAsOf(day: string): void {
  fundsAsOf.value = isPastDay(day) ? day : ''
  const { as_of: _omit, ...rest } = route.query
  void router.replace({ query: fundsAsOf.value ? { ...rest, as_of: fundsAsOf.value } : rest })
}
const modalPrefill = ref<{ payeeType?: DisbursementPayeeType; payeeId?: string; billIds?: string[] } | undefined>(undefined)

/** Pay a vendor's bill through a vendor payment: New Disbursement on that vendor and bill. */
function prepareBillPayment(bill: Expense): void {
  if (!bill.vendor_id) return
  modalPrefill.value = { payeeType: 'vendor', payeeId: bill.vendor_id, billIds: [bill.id] }
  showModal.value = true
}

function openOwnerDisbursement(owner: OwnerFundsSummary): void {
  modalPrefill.value = { payeeType: 'owner', payeeId: owner.ownerId }
  showModal.value = true
}

watch(showModal, (open) => {
  if (!open) modalPrefill.value = undefined
})

async function setTypeFilter(value: TypeFilterValue): Promise<void> {
  activeTypeFilter.value = value
  if (value === 'bills') return // the paid bills panel loads itself
  const payeeType = value === 'all' ? undefined : value
  store.setFilter({ payeeType, page: 1 })
  // The Payables step cards count the chosen payee type only.
  if (activeTab.value === 'payables') void store.fetchKPIs(payeeType)
  await store.fetchList()
}

async function setStatusFilter(value: StatusFilterValue): Promise<void> {
  activeStatusFilter.value = value
  store.setFilter(value === 'all'
    ? { status: undefined, statuses: tabStatuses(activeTab.value), page: 1 }
    : { status: value, page: 1 })
  await store.fetchList()
}

async function goToPage(page: number): Promise<void> {
  store.setFilter({ page })
  await store.fetchList()
}

// Debounced search — fire the fetch 300ms after the operator stops typing.
// The trimmed value is normalised to `undefined` when empty so the backend
// query drops the WHERE predicate entirely (rather than ILIKE '%%' which
// matches everything but still pays the cost of evaluating the clause).
const fetchSearch = debounce((q: string) => {
  const trimmed = q.trim()
  store.setFilter({ q: trimmed === '' ? undefined : trimmed, page: 1 })
  void store.fetchList()
}, 300)

function onSearchInput(): void {
  fetchSearch(searchInput.value)
}

function clearSearch(): void {
  searchInput.value = ''
  // Skip the debounce — clearing should feel instant.
  store.setFilter({ q: undefined, page: 1 })
  void store.fetchList()
}

async function bulkRequestSignature(): Promise<void> {
  isBulkActing.value = true
  const eligibleIds = [...selectedIds.value].filter(id => {
    const item = store.items.find(i => i.id === id)
    return item?.status === 'draft'
  })
  const results = await Promise.allSettled(
    eligibleIds.map(id => store.transition(id, 'request_signature'))
  )
  // Clear successful ones from selection
  const failed = results.filter(r => r.status === 'rejected')
  if (failed.length === 0) {
    selectedIds.value = new Set()
  }
  isBulkActing.value = false
}

function onTransitioned(_updated: Disbursement): void {
  // Store already updates items in-place; a step change can move it between Payables and History.
  void refreshCounts()
}

function onDetailTransitioned(): void {
  // The drawer re-fetched the single item; refresh the list + KPIs so the
  // surrounding context (status badge, "to validate" counter) stays in sync.
  void refreshCounts()
  void store.fetchList()
  void store.fetchKPIs()
}

function onTaxPaymentsCreated(): void {
  // New drafts reserve tax money: lists, counters and the Funds tab change.
  void refreshCounts()
  void store.fetchList()
  void store.fetchKPIs()
  void fundsTab.value?.reload()
}

function onDisbursementCreated(_disbursement: Disbursement): void {
  // List and KPIs already refreshed by the store.create action; the owner's
  // Available changes, so refresh the Funds tab too. A vendor payment marks its bills in progress.
  void fundsTab.value?.reload()
  void billsPanel.value?.reload()
}

// Keep the URL ?d=<id> param in sync with the drawer open state. Clearing
// `d` when the drawer closes lets the operator navigate away cleanly.
watch(detailOpen, (open) => {
  if (!open && route.query.d) {
    const { d: _omit, ...rest } = route.query
    void router.replace({ query: rest })
    detailId.value = null
  }
})

// ─── Lifecycle ────────────────────────────────────────────────────────────────

onMounted(async () => {
  // Deep-linked detail view: open the drawer if ?d=<id> is present at load.
  const initialId = typeof route.query.d === 'string' ? route.query.d : null
  if (initialId) {
    detailId.value = initialId
    detailOpen.value = true
  }
  // Deep-linked sub-tab (e.g. from the Control Center cockpit's "Open
  // Payment Center" actions — ?tab=owners, ?tab=vendors, etc.).
  const rawTab = typeof route.query.tab === 'string' ? route.query.tab : null
  const initialTab = rawTab ? (LEGACY_TABS[rawTab] ?? rawTab) : null
  if (initialTab && PAYMENT_CENTER_TABS.some(t => t.value === initialTab && !t.disabled)) {
    activeTab.value = initialTab as PaymentCenterTab
  }
  // The Batches chip shows how many batches exist before the tab is opened.
  disbursementBatchesApi.list().then(b => { batchCount.value = b.length }).catch(() => undefined)
  // The approvals chip shows how many items need someone before the tab is opened.
  paymentExceptionsApi.list().then(l => { approvalsCount.value = l.actionTotal }).catch(() => undefined)
  void refreshCounts()
  if (activeTab.value === 'history') void refreshPaidBills()
  store.setFilter({ status: undefined, statuses: tabStatuses(activeTab.value), page: 1 })
  await Promise.all([
    store.fetchList(),
    store.fetchKPIs(),
  ])
})

onUnmounted(() => {
  if (liveTimer) clearTimeout(liveTimer)
})
</script>
