<template>
  <div class="p-6">
    <!-- Header -->
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('accounts.title') }}</h1>
      <p class="mt-1 text-sm text-gray-500">{{ $t('accounts.subtitle') }}</p>
    </div>

    <!-- Tab Navigation -->
    <div class="border-b border-gray-200 mb-6">
      <nav class="-mb-px flex space-x-8">
        <button
          :class="[
            'py-3 px-1 border-b-2 font-medium text-sm whitespace-nowrap',
            store.activeTab === 'renter'
              ? 'border-primary-500 text-primary-600'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
          ]"
          @click="store.setActiveTab('renter')"
        >
          {{ $t('accounts.tabs.renterLedgers') }}
          <span
            v-if="renterStatsTotal > 0"
            class="ml-2 rounded-full bg-gray-100 px-2.5 py-0.5 text-xs font-medium text-gray-600"
          >
            {{ renterStatsTotal }}
          </span>
        </button>
        <button
          :class="[
            'py-3 px-1 border-b-2 font-medium text-sm whitespace-nowrap',
            store.activeTab === 'owner'
              ? 'border-primary-500 text-primary-600'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
          ]"
          @click="store.setActiveTab('owner')"
        >
          {{ $t('accounts.tabs.ownerTrustLedgers') }}
          <span
            v-if="ownerStatsTotal > 0"
            class="ml-2 rounded-full bg-gray-100 px-2.5 py-0.5 text-xs font-medium text-gray-600"
          >
            {{ ownerStatsTotal }}
          </span>
        </button>
        <button
          :class="[
            'py-3 px-1 border-b-2 font-medium text-sm whitespace-nowrap',
            store.activeTab === 'agency'
              ? 'border-primary-500 text-primary-600'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
          ]"
          @click="store.setActiveTab('agency')"
        >
          {{ $t('accounts.tabs.agencyCashAndPnl') }}
        </button>
      </nav>
    </div>

    <!-- Tab subtitle -->
    <p class="mb-4 text-sm text-gray-500" data-testid="tab-subtitle">
      <template v-if="store.activeTab === 'renter'">{{ $t('accounts.tabs.renterLedgersSubtitle') }}</template>
      <template v-else-if="store.activeTab === 'owner'">{{ $t('accounts.tabs.ownerTrustLedgersSubtitle') }}</template>
      <template v-else>{{ $t('accounts.tabs.agencyCashAndPnlSubtitle') }}</template>
    </p>

    <!-- P10: Shared LedgerFilterBar — mounted on all three tabs.
         On agency tab the full LedgerFilters apply against ledger entries.
         On renter/owner tabs we currently map the subset that the
         account-list endpoints support (status, propertyId). Full parity
         (date_from/to, property_code, renter_code, q, amount range) for
         account lists is tracked as P10b. -->
    <!-- Use :model-value + explicit @update:model-value (NOT v-model) because
         store.ledgerFilters is a Pinia state property and can't be assigned via
         v-model's two-way binding — that produces a Vue render error
         ("Cannot read properties of null reading 'nextSibling'") because the
         Pinia Proxy is marked __v_skip and Vue's renderer can't patch it. -->
    <LedgerFilterBar
      :active-tab="store.activeTab"
      :model-value="store.ledgerFilters"
      @update:model-value="onLedgerFilterChange"
    />

    <!-- Stats Cards - Renter Tab -->
    <div v-if="store.activeTab === 'renter'" class="grid grid-cols-1 gap-4 mb-6" :class="statsGridClass">
      <div class="bg-white rounded-lg border border-gray-200 p-4">
        <p class="text-sm text-gray-500">{{ $t('accounts.stats.totalRenter') }}</p>
        <p class="text-2xl font-bold text-gray-900">{{ renterStatsTotal }}</p>
      </div>
      <div class="bg-white rounded-lg border border-orange-200 p-4 bg-orange-50">
        <p class="text-sm font-medium text-orange-700">{{ $t('accounts.stats.inArrears') }}</p>
        <p class="text-2xl font-bold text-orange-900">
          {{ store.renterStats?.countsByStatus?.in_arrears || 0 }}
        </p>
      </div>
      <div class="bg-white rounded-lg border border-red-200 p-4 bg-red-50">
        <p class="text-sm font-medium text-red-700">{{ $t('accounts.stats.outstanding') }}</p>
        <p class="text-2xl font-bold text-red-900">
          {{ formatMoney(store.totalRenterOutstanding) }}
        </p>
      </div>
      <div v-if="trustBreakdown" data-testid="card-received-from-renters" class="bg-white rounded-lg border border-green-200 p-4 bg-green-50">
        <p class="text-sm font-medium text-green-700">
          {{ $t('accounts.stats.received') }} <span class="font-normal">({{ $t('accounts.stats.toDate') }})</span>
        </p>
        <p class="text-2xl font-bold text-green-900">{{ formatMoney(trustBreakdown.collected) }}</p>
      </div>
    </div>

    <!-- Stats Cards - Owner Tab -->
    <div v-else-if="store.activeTab === 'owner'" class="grid grid-cols-1 gap-4 mb-6" :class="statsGridClass">
      <div class="bg-white rounded-lg border border-gray-200 p-4">
        <p class="text-sm text-gray-500">{{ $t('accounts.stats.totalOwner') }}</p>
        <p class="text-2xl font-bold text-gray-900">{{ ownerStatsTotal }}</p>
      </div>
      <div class="bg-white rounded-lg border border-yellow-200 p-4 bg-yellow-50">
        <p class="text-sm font-medium text-yellow-700">{{ $t('accounts.stats.pendingPayout') }}</p>
        <p class="text-2xl font-bold text-yellow-900">
          {{ store.ownerStats?.countsByStatus?.pending_payout || 0 }}
        </p>
      </div>
      <div class="bg-white rounded-lg border border-blue-200 p-4 bg-blue-50">
        <p class="text-sm font-medium text-blue-700">{{ $t('accounts.stats.owed') }}</p>
        <p class="text-2xl font-bold text-blue-900">
          {{ formatMoney(store.totalOwnerOwed) }}
        </p>
      </div>
      <div v-if="trustBreakdown" data-testid="card-paid-out-to-owners" class="bg-white rounded-lg border border-gray-200 p-4">
        <p class="text-sm text-gray-500">
          {{ $t('accounts.stats.paidOut') }} ({{ $t('accounts.stats.toDate') }})
        </p>
        <p class="text-2xl font-bold text-gray-900">{{ formatMoney(trustBreakdown.paidToOwners) }}</p>
      </div>
    </div>

    <!-- Stats Cards - Agency Tab (includes P2 summary cards at the top) -->
    <div v-if="store.activeTab === 'agency'" class="mb-6">
      <!-- P2: Period summary (commission earned, operating outflow, net position) -->
      <AgencyPeriodSummary
        :summary="store.agencyPeriodSummary"
        :is-custom-period="hasAgencyPeriodFilter"
      />

      <!-- Money in and out of trust cash over the same period. -->
      <AgencyCashFlowPanel
        :cash-flow="store.agencyPeriodSummary?.cashFlow"
        :period-start="store.agencyPeriodSummary?.periodStart || ''"
        :period-end="store.agencyPeriodSummary?.periodEnd || ''"
      />

      <!-- To date: the agency's earnings, and the trust cash with what explains it.
           The month-to-date income/expense cards were dropped: they summed every
           agency entry dated in the month, credit releases and opening balances
           included, so they matched nothing. The period summary above replaces them. -->
      <div class="grid grid-cols-1 md:grid-cols-3 items-start gap-4 mb-4">
        <div class="bg-white rounded-lg border border-gray-200 p-4">
          <p class="text-sm text-gray-500">{{ $t('accounts.stats.netBalance') }}</p>
          <p class="text-2xl font-bold" :class="agencyBalanceClass">
            {{ formatMoney(store.agencyStats?.netBalance || { amount: 0, currency: getDefaultCurrency() }) }}
          </p>
        </div>
        <TrustCashBreakdown
          class="md:col-span-2"
          :trust-cash="store.agencyStats?.trustCash || { amount: 0, currency: getDefaultCurrency() }"
          :breakdown="trustBreakdown"
        />
      </div>
      <!-- Agency ledger is read-only under Phase 2b.
           Income is derived automatically from commissions on rent payments.
           Expenses are recorded via the Expenses module, not this view.
           Manual corrections go through /api/v1/ledger-adjustments (approval-gated). -->
      <p class="mt-2 text-xs text-gray-500 italic">
        {{ $t('accounts.agency.readOnlyHint') }}
      </p>
    </div>

    <!-- Search + Filter Bar (hidden for agency tab) -->
    <div v-if="store.activeTab !== 'agency'" class="mb-6 flex items-center justify-between">
      <div class="flex items-center space-x-4">
        <div class="relative">
          <MagnifyingGlassIcon class="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="store.activeTab === 'renter' ? $t('accounts.search.renter') : $t('accounts.search.owner')"
            class="w-64 rounded-md border-gray-300 pl-10 pr-9 py-2 text-sm focus:border-indigo-500 focus:ring-indigo-500"
          />
          <button
            v-if="searchQuery"
            type="button"
            :aria-label="$t('common.clear')"
            :title="$t('common.clear')"
            class="absolute right-2 top-1/2 -translate-y-1/2 rounded p-0.5 text-gray-400 hover:text-gray-600 focus:outline-none focus:ring-1 focus:ring-indigo-500"
            @click="searchQuery = ''"
          >
            <XMarkIcon class="h-4 w-4" />
          </button>
        </div>
        <div class="flex items-center gap-2">
          <label class="text-sm font-medium text-gray-700">{{ $t('accounts.filter.status') }}:</label>
          <select
            v-model="selectedStatus"
            class="rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @change="onStatusFilter"
          >
            <option value="">{{ $t('accounts.filter.all') }}</option>
            <template v-if="store.activeTab === 'renter'">
              <option value="current">{{ $t('accounts.status.current') }}</option>
              <option value="in_arrears">{{ $t('accounts.status.in_arrears') }}</option>
              <option value="settling">{{ $t('accounts.status.settling') }}</option>
              <option value="awaiting_payment">{{ $t('accounts.status.awaiting_payment') }}</option>
              <option value="awaiting_refund">{{ $t('accounts.status.awaiting_refund') }}</option>
              <option value="settled">{{ $t('accounts.status.settled') }}</option>
            </template>
            <template v-else>
              <option value="active">{{ $t('accounts.status.active') }}</option>
              <option value="pending_payout">{{ $t('accounts.status.pending_payout') }}</option>
              <option value="payout_processing">{{ $t('accounts.status.payout_processing') }}</option>
              <option value="suspended">{{ $t('accounts.status.suspended') }}</option>
              <option value="closed">{{ $t('accounts.status.closed') }}</option>
            </template>
          </select>
        </div>
        <!-- Clear the active search/status selection in one click. -->
        <button
          v-if="searchQuery || selectedStatus"
          type="button"
          class="text-sm font-medium text-indigo-600 hover:text-indigo-800"
          @click="onClearFilters"
        >
          {{ $t('common.clear') }}
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="store.isLoading || store.isLoadingAgency" class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
    </div>

    <!-- Renter Accounts -->
    <template v-else-if="store.activeTab === 'renter'">
      <!-- Empty State -->
      <div v-if="store.renterAccounts.length === 0" class="text-center py-12 bg-white rounded-lg border border-gray-200">
        <BanknotesIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('accounts.empty.renter') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('accounts.empty.renterDescription') }}</p>
      </div>

      <!-- Table -->
      <div v-else class="bg-white rounded-lg border border-gray-200 overflow-hidden">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.renter') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.status') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.balance') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.deposit') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.opened') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="account in store.renterAccounts"
              :key="account.id"
              class="hover:bg-gray-50 cursor-pointer"
              @click="goToAccount('renter', account.id)"
            >
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm font-medium text-gray-900 truncate max-w-[220px]" :title="titledName(account.renterName, account.renterSalutation, t) || '-'">{{ titledName(account.renterName, account.renterSalutation, t) || '-' }}</div>
                <div class="text-xs text-gray-500 truncate max-w-[220px]" :title="account.renterEmail || '-'">{{ account.renterEmail || '-' }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="statusBadgeClass(account.status)">
                  {{ $t(`accounts.status.${account.status}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <span :class="balanceClass(account.balance.amount)">
                  {{ formatMoney(account.balance) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm text-gray-500">
                {{ formatMoney(account.securityDepositHeld) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ formatDate(account.openedAt) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <div class="flex items-center justify-end gap-1">
                  <!-- P4: Open lease cross-link — W4-1: icon-only -->
                  <router-link
                    v-if="account.leaseId"
                    :to="{ name: 'leases-detail', params: { id: account.leaseId } }"
                    class="inline-flex items-center justify-center p-1.5 text-gray-600 hover:text-gray-900 hover:bg-gray-100 rounded-full transition-colors"
                    :title="$t('accounts.actions.openLease')"
                    :aria-label="$t('accounts.actions.openLease')"
                    data-testid="open-lease-btn"
                    @click.stop
                  >
                    <DocumentTextIcon class="h-4 w-4" />
                  </router-link>
                  <!-- P4: View owner side cross-link — W4-1: icon-only -->
                  <button
                    v-if="account.ownerId"
                    class="inline-flex items-center justify-center p-1.5 text-purple-700 hover:text-purple-900 hover:bg-purple-100 rounded-full transition-colors"
                    :title="$t('accounts.actions.viewOwnerSide')"
                    :aria-label="$t('accounts.actions.viewOwnerSide')"
                    data-testid="view-owner-side-btn"
                    @click.stop="goToOwnerSide(account.ownerId)"
                  >
                    <ArrowsRightLeftIcon class="h-4 w-4" />
                  </button>
                  <!-- View account — already icon-only -->
                  <router-link
                    :to="{ name: 'account-detail', params: { id: account.id, type: 'renter' } }"
                    class="inline-flex items-center justify-center p-1.5 text-indigo-600 hover:text-indigo-900 hover:bg-indigo-50 rounded-full transition-colors"
                    :title="$t('accounts.actions.view')"
                    :aria-label="$t('accounts.actions.view')"
                    @click.stop
                  >
                    <EyeIcon class="h-4 w-4" />
                  </router-link>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Owner Accounts -->
    <template v-else-if="store.activeTab === 'owner'">
      <!-- Empty State -->
      <div v-if="store.ownerAccounts.length === 0" class="text-center py-12 bg-white rounded-lg border border-gray-200">
        <BuildingOfficeIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('accounts.empty.owner') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('accounts.empty.ownerDescription') }}</p>
      </div>

      <!-- Table -->
      <div v-else class="bg-white rounded-lg border border-gray-200 overflow-hidden">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.owner') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.status') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.balance') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.commission') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.lastPayout') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="account in store.ownerAccounts"
              :key="account.id"
              class="hover:bg-gray-50 cursor-pointer"
              @click="goToAccount('owner', account.id)"
            >
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center gap-2 min-w-0">
                  <span
                    class="text-sm font-medium text-gray-900 truncate max-w-[200px]"
                    :title="titledName(account.ownerName, account.ownerSalutation, t) || '-'"
                  >{{ titledName(account.ownerName, account.ownerSalutation, t) || '-' }}</span>
                  <!-- Relationship lifecycle: only flagged when NOT active, so
                       the common case stays clean. active owners show nothing. -->
                  <span
                    v-if="account.lifecycle && account.lifecycle !== 'active'"
                    :class="lifecycleBadgeClass(account.lifecycle)"
                  >
                    {{ $t(`accounts.ownerLifecycle.${account.lifecycle}`) }}
                  </span>
                  <span
                    v-if="account.hasNoManagedProperties"
                    :title="$t('owner.badge.no_managed_properties_tooltip')"
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-yellow-100 text-yellow-800"
                  >
                    {{ $t('owner.badge.no_managed_properties') }}
                  </span>
                </div>
                <div class="text-xs text-gray-500 truncate max-w-[220px]" :title="account.ownerEmail || '-'">{{ account.ownerEmail || '-' }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <!-- Accounting state (primary, like Renter Ledgers). Derived from
                     the account's status; account_state is the future stored home. -->
                <span :class="statusBadgeClass(account.status)">
                  {{ $t(`accounts.ownerAccountState.${account.status}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <span class="text-sm font-medium text-gray-900">
                  {{ formatMoney(account.balance) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm text-gray-500">
                {{ account.commissionRate }}%
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ account.lastPayoutDate ? formatDate(account.lastPayoutDate) : '-' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <div class="flex items-center justify-end gap-1">
                  <!-- P3: Generate statement — W4-1: icon-only -->
                  <router-link
                    :to="{ name: 'financial-statements', query: { ownerId: account.ownerId, period: currentMtdString() } }"
                    class="inline-flex items-center justify-center p-1.5 text-blue-600 hover:text-blue-900 hover:bg-blue-100 rounded-full transition-colors"
                    :title="$t('accounts.actions.generateStatement')"
                    :aria-label="$t('accounts.actions.generateStatement')"
                    data-testid="generate-statement-btn"
                    @click.stop
                  >
                    <DocumentChartBarIcon class="h-4 w-4" />
                  </router-link>
                  <!-- P4: View commissions — W4-1: icon-only -->
                  <button
                    class="inline-flex items-center justify-center p-1.5 text-green-700 hover:text-green-900 hover:bg-green-100 rounded-full transition-colors"
                    :title="$t('accounts.actions.viewCommissions')"
                    :aria-label="$t('accounts.actions.viewCommissions')"
                    data-testid="view-commissions-btn"
                    @click.stop="goToOwnerCommissions(account.id)"
                  >
                    <BanknotesIcon class="h-4 w-4" />
                  </button>
                  <!-- P4: Open owner profile — W4-1: icon-only -->
                  <router-link
                    v-if="account.ownerId"
                    :to="{ name: 'owners-detail', params: { id: account.ownerId } }"
                    class="inline-flex items-center justify-center p-1.5 text-gray-600 hover:text-gray-900 hover:bg-gray-100 rounded-full transition-colors"
                    :title="$t('accounts.actions.openOwnerProfile')"
                    :aria-label="$t('accounts.actions.openOwnerProfile')"
                    data-testid="open-owner-profile-btn"
                    @click.stop
                  >
                    <UserIcon class="h-4 w-4" />
                  </router-link>
                  <!-- View account — already icon-only -->
                  <router-link
                    :to="{ name: 'account-detail', params: { id: account.id, type: 'owner' } }"
                    class="inline-flex items-center justify-center p-1.5 text-indigo-600 hover:text-indigo-900 hover:bg-indigo-50 rounded-full transition-colors"
                    :title="$t('accounts.actions.view')"
                    :aria-label="$t('accounts.actions.view')"
                    @click.stop
                  >
                    <EyeIcon class="h-4 w-4" />
                  </router-link>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Agency Ledger -->
    <template v-else-if="store.activeTab === 'agency'">
      <!-- Empty State -->
      <div v-if="store.agencyLedgerEntries.length === 0" class="text-center py-12 bg-white rounded-lg border border-gray-200">
        <BuildingOffice2Icon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('accounts.empty.agency') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('accounts.empty.agencyDescription') }}</p>
      </div>

      <!-- Ledger Table -->
      <div v-else class="bg-white rounded-lg border border-gray-200 overflow-hidden">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.entryModal.date') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.entryModal.description') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.entryModal.category') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.entryType.credit') }} / {{ $t('accounts.entryType.debit') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.balance') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('accounts.table.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="entry in store.agencyLedgerEntries"
              :key="entry.id"
              class="hover:bg-gray-50"
            >
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ formatDate(entry.occurredAt || entry.postedAt) }}
              </td>
              <td class="px-6 py-4 text-sm text-gray-900" :title="entry.description">
                {{ ledgerEntryLabel(entry) }}
                <div v-if="entry.notes" class="text-xs text-gray-500 mt-0.5">{{ entry.notes }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-700">
                  {{ $t(`accounts.movementCategory.${entry.category || 'unknown'}`, entry.category || '') }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="entry.entryType === 'credit' ? 'text-green-600' : 'text-red-600'" class="text-sm font-medium">
                  {{ entry.entryType === 'credit' ? '+' : '-' }}{{ formatMoney({ amount: Math.abs(entry.amount.amount), currency: entry.amount.currency }) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium text-gray-900">
                {{ formatMoney(entry.balance) }}
              </td>
              <!-- P4 + P5: Agency row cross-links -->
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <div class="flex items-center justify-end gap-1">
                  <!-- vendor_payment → "Open expense" (via source_id) -->
                  <router-link
                    v-if="entry.category === 'vendor_payment' && entry.sourceId"
                    :to="{ name: 'expenses-detail', params: { id: entry.sourceId } }"
                    class="inline-flex items-center gap-1 px-2 py-1 text-xs font-medium text-orange-700 bg-orange-50 hover:bg-orange-100 rounded-md transition-colors"
                    :title="$t('accounts.actions.openExpense')"
                    data-testid="open-expense-btn"
                    @click.stop
                  >
                    {{ $t('accounts.actions.openExpense') }}
                  </router-link>
                  <!-- rent_collection → "View owner credit" (owner tab filtered by counterparty) -->
                  <button
                    v-if="entry.category === 'rent_collection' && entry.counterpartyAccountId"
                    class="inline-flex items-center gap-1 px-2 py-1 text-xs font-medium text-purple-700 bg-purple-50 hover:bg-purple-100 rounded-md transition-colors"
                    :title="$t('accounts.actions.viewOwnerCredit')"
                    data-testid="view-owner-credit-btn"
                    @click.stop="goToOwnerCredit(entry.counterpartyAccountId)"
                  >
                    {{ $t('accounts.actions.viewOwnerCredit') }}
                  </button>
                  <!-- P5: View transaction legs modal — icon-only button. -->
                  <button
                    v-if="entry.transactionId"
                    class="inline-flex items-center justify-center p-1.5 text-indigo-700 bg-indigo-50 hover:bg-indigo-100 rounded-md transition-colors"
                    :title="$t('accounts.actions.viewTransaction')"
                    :aria-label="$t('accounts.actions.viewTransaction')"
                    data-testid="view-transaction-btn"
                    @click.stop="openLegsModal(entry.transactionId)"
                  >
                    <MagnifyingGlassPlusIcon class="h-4 w-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Pagination -->
    <div
      v-if="store.activeTab !== 'agency' && store.pagination.totalPages > 1"
      class="mt-4 flex items-center justify-between"
    >
      <p class="text-sm text-gray-700">
        {{ $t('accounts.pagination.showing', {
          from: (store.pagination.page - 1) * store.pagination.pageSize + 1,
          to: Math.min(store.pagination.page * store.pagination.pageSize, store.pagination.totalItems),
          total: store.pagination.totalItems
        }) }}
      </p>
      <div class="flex gap-2">
        <button
          :disabled="store.pagination.page <= 1"
          class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          @click="store.setPage(store.pagination.page - 1)"
        >
          {{ $t('accounts.pagination.previous') }}
        </button>
        <button
          :disabled="store.pagination.page >= store.pagination.totalPages"
          class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          @click="store.setPage(store.pagination.page + 1)"
        >
          {{ $t('accounts.pagination.next') }}
        </button>
      </div>
    </div>

    <!-- Pagination — agency ledger tab. Uses ledgerPagination (entries),
         not the renter/owner account-list pagination. -->
    <div
      v-if="store.activeTab === 'agency' && store.ledgerPagination.totalPages > 1"
      class="mt-4 flex items-center justify-between"
    >
      <p class="text-sm text-gray-700">
        {{ $t('accounts.pagination.showing', {
          from: (store.ledgerPagination.page - 1) * store.ledgerPagination.pageSize + 1,
          to: Math.min(store.ledgerPagination.page * store.ledgerPagination.pageSize, store.ledgerPagination.totalItems),
          total: store.ledgerPagination.totalItems
        }) }}
      </p>
      <div class="flex gap-2">
        <button
          :disabled="store.ledgerPagination.page <= 1"
          class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          @click="store.setLedgerPage(store.ledgerPagination.page - 1)"
        >
          {{ $t('accounts.pagination.previous') }}
        </button>
        <button
          :disabled="store.ledgerPagination.page >= store.ledgerPagination.totalPages"
          class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          @click="store.setLedgerPage(store.ledgerPagination.page + 1)"
        >
          {{ $t('accounts.pagination.next') }}
        </button>
      </div>
    </div>

    <!-- Error Alert — render a localized message; never leak raw API messages or
         technical details to the end user (W1-1 / W3 follow-up). -->
    <div
      v-if="store.error"
      class="mt-4 rounded-md bg-red-50 p-4"
    >
      <p class="text-sm text-red-700">{{ $t('accounts.ledger.errors.load_failed') }}</p>
      <button
        class="mt-1 text-sm font-medium text-red-600 hover:text-red-500"
        @click="store.clearError()"
      >
        {{ $t('accounts.actions.dismiss') }}
      </button>
    </div>

    <!-- Agency Income/Expense modal removed in Phase 2b. Ledger is read-only;
         corrections go through the /ledger-adjustments flow. -->

    <!-- P5: Transaction legs modal -->
    <TransactionLegsModal
      :transaction-id="selectedTxId"
      :is-open="showLegsModal"
      @close="showLegsModal = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useLedgerEntryLabel } from '@/features/financial/composables/useLedgerEntryLabel'
import { formatCalendarDate } from '@/utils/date'
import { useAccountStore } from '@/stores/accountStore'
import { MagnifyingGlassIcon, MagnifyingGlassPlusIcon, BanknotesIcon, BuildingOfficeIcon, BuildingOffice2Icon, EyeIcon, DocumentChartBarIcon, DocumentTextIcon, ArrowsRightLeftIcon, UserIcon, XMarkIcon } from '@heroicons/vue/24/outline'
// PostLedgerEntryModal removed in Phase 2b — ledger is read-only from this view.
import AgencyPeriodSummary from '@/features/financial/components/AgencyPeriodSummary.vue'
import AgencyCashFlowPanel from '@/features/financial/components/AgencyCashFlowPanel.vue'
import TrustCashBreakdown from '@/features/financial/components/TrustCashBreakdown.vue'
import LedgerFilterBar from '@/features/financial/components/LedgerFilterBar.vue'
import type { Money } from '@/types/account'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'
import TransactionLegsModal from '@/features/financial/components/TransactionLegsModal.vue'

const { t, locale } = useI18n()
const { ledgerEntryLabel } = useLedgerEntryLabel()
const router = useRouter()
const route = useRoute()
const store = useAccountStore()
const selectedStatus = ref('')
const searchQuery = ref('')

// P5: Transaction legs modal state
const showLegsModal = ref(false)
const selectedTxId = ref('')

function openLegsModal(transactionId: string) {
  selectedTxId.value = transactionId
  showLegsModal.value = true
}

const renterStatsTotal = computed(() => {
  // Primary: use totalCount from stats endpoint
  if (store.renterStats?.totalCount) return store.renterStats.totalCount
  // Fallback: sum countsByStatus values
  if (store.renterStats?.countsByStatus) {
    const sum = Object.values(store.renterStats.countsByStatus).reduce((s, n) => s + n, 0)
    if (sum > 0) return sum
  }
  // Last resort: count of loaded accounts
  return store.renterAccounts.length
})

const ownerStatsTotal = computed(() => {
  // Primary: use totalCount from stats endpoint
  if (store.ownerStats?.totalCount) return store.ownerStats.totalCount
  // Fallback: sum countsByStatus values
  if (store.ownerStats?.countsByStatus) {
    const sum = Object.values(store.ownerStats.countsByStatus).reduce((s, n) => s + n, 0)
    if (sum > 0) return sum
  }
  // Last resort: count of loaded accounts
  return store.ownerAccounts.length
})

// Server-side renter/owner search. The account-list endpoints accept a free-text
// `q` param (renter_name/renter_email or owner_name/owner_email ILIKE) — so the
// search spans the ENTIRE account set, not just the currently-loaded page. We
// route it through store.setFilters, which merges q into the active tab's filters,
// resets to page 1, and refetches. Debounced so typing doesn't fire a request per
// keystroke. The agency tab has no search box (hidden in the template).
const runSearch = useDebounceFn(() => {
  store.setFilters({ q: searchQuery.value.trim() || undefined })
}, 300)
watch(searchQuery, () => runSearch())

// formatMoney imported from @/utils/currency

function formatDate(dateStr: string): string {
  return formatCalendarDate(dateStr, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

function statusBadgeClass(status: string): string {
  const base = 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium'
  const colors: Record<string, string> = {
    current: 'bg-green-100 text-green-800',
    active: 'bg-green-100 text-green-800',
    in_arrears: 'bg-red-100 text-red-800',
    settling: 'bg-yellow-100 text-yellow-800',
    awaiting_payment: 'bg-orange-100 text-orange-800',
    awaiting_refund: 'bg-blue-100 text-blue-800',
    in_collections: 'bg-red-100 text-red-800',
    settled: 'bg-gray-100 text-gray-800',
    written_off: 'bg-gray-100 text-gray-600',
    pending_payout: 'bg-yellow-100 text-yellow-800',
    payout_processing: 'bg-blue-100 text-blue-800',
    overpaid: 'bg-purple-100 text-purple-800',
    suspended: 'bg-red-100 text-red-800',
    closed: 'bg-gray-100 text-gray-600'
  }
  return `${base} ${colors[status] || 'bg-gray-100 text-gray-800'}`
}

// Owner relationship lifecycle badge (Model B two-axis status model). Projected
// from the engagement portfolio: active=green, draft(Onboarding)=blue,
// dormant(Paused)=amber, inactive=gray.
function lifecycleBadgeClass(lifecycle?: string): string {
  const base = 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium'
  const colors: Record<string, string> = {
    active: 'bg-green-100 text-green-800',
    draft: 'bg-blue-100 text-blue-800',
    dormant: 'bg-yellow-100 text-yellow-800',
    inactive: 'bg-gray-100 text-gray-600'
  }
  return `${base} ${colors[lifecycle || 'draft'] || 'bg-gray-100 text-gray-800'}`
}

function balanceClass(amount: number): string {
  if (amount > 0) return 'text-sm font-medium text-red-600'
  if (amount < 0) return 'text-sm font-medium text-green-600'
  return 'text-sm font-medium text-gray-900'
}

function onStatusFilter() {
  store.setFilters({ status: selectedStatus.value || undefined })
}

// Clear the active search + status selection and reload the full list. Resetting
// searchQuery also fires its debounced watcher, but setFilters here applies the
// cleared state immediately (the later watcher call is an idempotent no-op).
function onClearFilters() {
  searchQuery.value = ''
  selectedStatus.value = ''
  store.setFilters({ q: undefined, status: undefined })
}

function goToAccount(type: 'renter' | 'owner', id: string) {
  router.push({ name: 'account-detail', params: { type, id } })
}

// P4 cross-link helpers

/**
 * "View owner side" — navigates to the owner tab with counterparty_owner_id filter set.
 * The filter resolves to entries where the counterparty is the given owner's account.
 */
function goToOwnerSide(ownerId: string) {
  store.setActiveTab('owner')
  router.push({
    name: 'accounts-list',
    query: { tab: 'owner', counterparty_owner_id: ownerId }
  })
}

/**
 * "View commissions" — navigates to the agency tab filtered to rent_collection entries
 * whose counterparty is this owner account.
 */
function goToOwnerCommissions(ownerAccountId: string) {
  store.setActiveTab('agency')
  router.push({
    name: 'accounts-list',
    query: { tab: 'agency', counterparty_account_id: ownerAccountId, category: 'rent_collection' }
  })
}

/**
 * "View owner credit" (from an agency rent_collection row) — navigates to the owner tab
 * filtered by the counterparty account.
 */
function goToOwnerCredit(counterpartyAccountId: string) {
  store.setActiveTab('owner')
  router.push({
    name: 'accounts-list',
    query: { tab: 'owner', counterparty_account_id: counterpartyAccountId }
  })
}

/** Returns the current calendar month as YYYY-MM (e.g. "2026-05"). */
function currentMtdString(): string {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  return `${y}-${m}`
}

const agencyBalanceClass = computed(() => {
  const balance = store.agencyStats?.netBalance?.amount || 0
  if (balance > 0) return 'text-green-900'
  if (balance < 0) return 'text-red-900'
  return 'text-gray-900'
})

// Trust cash held < 0 ⇒ the records show more disbursed than collected — a
// data-integrity signal (e.g. an import whose payouts span a wider period than
// the rent), surfaced as a warning rather than a hard error.
// To-date money in and out (agency stats); the renter and owner tabs show their side.
const trustBreakdown = computed(() => store.agencyStats?.trustBreakdown)
const statsGridClass = computed(() => (trustBreakdown.value ? 'md:grid-cols-4' : 'md:grid-cols-3'))

// True when the user has narrowed the agency P&L cards to an explicit date
// range (rather than the backend month-to-date default) — drives the period
// sub-line label so "Month to date" isn't shown for a custom window (#1172 UI).
const hasAgencyPeriodFilter = computed(
  () => !!(store.ledgerFilters.dateFrom || store.ledgerFilters.dateTo)
)

// openAgencyModal / closeAgencyModal / handleAgencySubmit removed in Phase 2b.
// The agency ledger is read-only from this UI. Income is derived automatically
// from rent payment commissions, and operating expenses are recorded through
// the Expenses module (/expenses). Any manual correction uses the approval-gated
// /ledger-adjustments flow.


// P10 / P10b: called by LedgerFilterBar whenever any filter changes.
// Re-fetches the relevant account list (renter/owner) or agency ledger.
//
// P10b upgrade: the renter/owner account-list endpoints now accept the full
// filter set (property_code, renter_code, q, date range, amount range) in
// addition to status and property_id.  We map all applicable LedgerFilters
// dimensions to AccountFilters and let the backend silently ignore any params
// that are entry-level concepts (category, entry_type, source_type).
async function onLedgerFilterChange(newFilters?: import('@/types/account').LedgerFilters) {
  // Persist the new filter state in the store via its setter action (NOT via
  // direct mutation, since the Pinia property is __v_skip and Vue can't track
  // an assignment through the v-model channel).
  if (newFilters) {
    store.setLedgerFilters(newFilters)
  }
  store.setPage(1)
  if (store.activeTab === 'renter') {
    const lf = store.ledgerFilters
    // Build the full AccountFilters patch for the renter tab.
    // renter_code and property_code are meaningful here.
    // category, entry_type, source_type are NOT forwarded (entry-level, silently ignored).
    const patch: import('@/types/account').AccountFilters = {
      status:       lf.status       || undefined,
      propertyId:   lf.propertyId   || undefined,
      propertyCode: lf.propertyCode || undefined,
      renterCode:   lf.renterCode   || undefined,
      q:            lf.q            || undefined,
      dateFrom:     lf.dateFrom     || undefined,
      dateTo:       lf.dateTo       || undefined,
      amountMin:    lf.amountMin    !== undefined ? lf.amountMin : undefined,
      amountMax:    lf.amountMax    !== undefined ? lf.amountMax : undefined,
    }
    await store.fetchRenterAccounts(patch)
  } else if (store.activeTab === 'owner') {
    const lf = store.ledgerFilters
    // Build the full AccountFilters patch for the owner tab.
    // renter_code does NOT apply to the owner tab.
    const patch: import('@/types/account').AccountFilters = {
      status:       lf.status       || undefined,
      propertyId:   lf.propertyId   || undefined,
      propertyCode: lf.propertyCode || undefined,
      // renterCode intentionally omitted — not applicable on owner tab
      q:            lf.q            || undefined,
      dateFrom:     lf.dateFrom     || undefined,
      dateTo:       lf.dateTo       || undefined,
      amountMin:    lf.amountMin    !== undefined ? lf.amountMin : undefined,
      amountMax:    lf.amountMax    !== undefined ? lf.amountMax : undefined,
    }
    await store.fetchOwnerAccounts(patch)
  } else {
    // Agency tab: full LedgerFilters forwarded to the ledger endpoint.
    // B12 fix: pass store.ledgerFilters explicitly so filters are actually
    // applied; calling with no args left the agency ledger always unfiltered.
    store.setLedgerPage(1)
    const lf = store.ledgerFilters
    await Promise.all([
      store.fetchAgencyLedgerEntries(lf),
      // #1172 UI: the P&L cards must follow the selected period too — otherwise
      // they stay on the backend MTD default while the ledger below is filtered.
      store.fetchAgencyPeriodSummary(lf.dateFrom || undefined, lf.dateTo || undefined),
    ])
  }
}

onMounted(async () => {
  // P10: seed filter state from URL query params (deep-link support).
  store.applyDeepLinkFilters(route.query as Record<string, string>)

  // Fetch stats for all tabs and accounts for the active tab
  await Promise.all([
    store.fetchRenterAccounts(),
    store.fetchRenterStats(),
    store.fetchOwnerStats(),
    store.fetchAgencyStats()
  ])

  // P2: fetch agency period summary when the agency tab is active on mount.
  // Honour any deep-linked date filter (#1172 UI); falls back to MTD when none.
  if (store.activeTab === 'agency') {
    const lf = store.ledgerFilters
    await store.fetchAgencyPeriodSummary(lf.dateFrom || undefined, lf.dateTo || undefined)
  }
})

// P2: re-fetch agency period summary whenever the user switches to the agency tab.
watch(
  () => store.activeTab,
  async (tab) => {
    if (tab === 'agency' && !store.agencyPeriodSummary) {
      const lf = store.ledgerFilters
      await store.fetchAgencyPeriodSummary(lf.dateFrom || undefined, lf.dateTo || undefined)
    }
  }
)
</script>
