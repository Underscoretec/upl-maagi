<template>
  <div class="p-6 space-y-6">
    <!-- Title block — mirrors OwnerListView: title and subtitle sit alone
         in their own row so the actions bar below column-aligns cleanly. -->
    <div>
      <h1 class="text-3xl font-bold text-gray-900">{{ t('paymentCenter.title') }}</h1>
      <p class="mt-2 text-gray-600">{{ t('paymentCenter.subtitle') }}</p>
    </div>

    <!-- Actions bar — search on the left, primary actions on the right,
         same justify-between pattern as the rest of the agency screens.
         The search input has flex-1 max-w-md so it grows up to a sensible
         cap on wide screens but shrinks gracefully when actions need room. -->
    <div class="flex items-center justify-between gap-4 flex-wrap">
      <!-- Search — moved out of the filter chip row into the actions bar. -->
      <div class="relative flex-1 min-w-[240px] max-w-md">
        <span class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3 text-gray-400">
          <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M8 4a4 4 0 100 8 4 4 0 000-8zM2 8a6 6 0 1110.89 3.476l4.817 4.817a1 1 0 01-1.414 1.414l-4.816-4.816A6 6 0 012 8z" clip-rule="evenodd" />
          </svg>
        </span>
        <input
          v-model="searchInput"
          type="search"
          class="block w-full rounded-md border border-gray-300 bg-white py-2 pl-9 pr-9 text-sm placeholder-gray-400 focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
          :placeholder="t('paymentCenter.search.placeholder')"
          :aria-label="t('paymentCenter.search.ariaLabel')"
          data-testid="search-input"
          @input="onSearchInput"
        />
        <button
          v-if="searchInput"
          type="button"
          class="absolute inset-y-0 right-0 flex items-center pr-3 text-gray-400 hover:text-gray-600"
          :aria-label="t('paymentCenter.search.clear')"
          data-testid="search-clear"
          @click="clearSearch"
        >
          <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
          </svg>
        </button>
      </div>

      <!-- Action buttons — right-aligned -->
      <div class="flex items-center gap-2 flex-wrap justify-end" data-testid="header-cta-group">
        <!-- Generate statement — jumps to the existing statement-generation flow.
             Statements typically precede owner payouts; surfacing the CTA here
             keeps the operator's workflow linear. -->
        <router-link
          :to="{ name: 'financial-statements' }"
          class="inline-flex items-center gap-1.5 px-3 py-2 border border-gray-300 text-sm font-medium rounded-md bg-white text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-blue-500"
          data-testid="generate-statement-btn"
        >
          <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
          </svg>
          {{ t('paymentCenter.actions.generateStatement') }}
        </router-link>

        <!-- Prepare a wave — Phase 3 will wire the bulk-selection workspace.
             For now it routes to the disbursement list pre-filtered to
             payee_type=owner + status=draft as a soft entry point. -->
        <button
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

    <!-- Sub-tabs — a filter-chip bar over the disbursement list below. This is
         a client-side view filter over whatever is already loaded in
         `store.items` (and the KPI strip) — no new backend call. The existing
         Type/Status filter chips further refine *within* a tab, since they
         still drive the backend fetch itself. "Batches" has no grouping data
         source yet (disbursements aren't tagged with a wave/batch id), so it
         renders disabled with a "soon" affordance rather than faking data. -->
    <div
      class="flex flex-wrap items-center gap-1 border-b border-gray-200"
      data-testid="payment-center-tabs"
      role="tablist"
    >
      <button
        v-for="tabDef in PAYMENT_CENTER_TABS"
        :key="tabDef.value"
        type="button"
        role="tab"
        :aria-selected="activeTab === tabDef.value"
        :disabled="tabDef.disabled"
        class="inline-flex items-center gap-1.5 px-3 py-2 text-sm font-medium border-b-2 -mb-px transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1"
        :class="tabClasses(tabDef)"
        :data-testid="`payment-center-tab-${tabDef.value}`"
        :title="tabDef.disabled ? t('paymentCenter.tabs.comingSoon') : undefined"
        @click="setActiveTab(tabDef.value)"
      >
        {{ t(`paymentCenter.tabs.${tabDef.value}`) }}
        <span
          v-if="!tabDef.disabled"
          class="inline-flex items-center justify-center min-w-[1.25rem] px-1 rounded-full text-xs"
          :class="activeTab === tabDef.value ? 'bg-blue-100 text-blue-700' : 'bg-gray-100 text-gray-600'"
        >
          {{ tabCounts[tabDef.value] }}
        </span>
        <span
          v-else
          class="inline-flex items-center px-1.5 rounded-full text-[10px] font-medium bg-gray-100 text-gray-400"
        >
          {{ t('paymentCenter.tabs.comingSoon') }}
        </span>
      </button>
    </div>

    <!-- KPI strip — always rendered (zero-state styling when there's no
         backlog) so the surface visibly explains what's being tracked.
         When `kpis` itself hasn't loaded yet, render an empty placeholder
         row to avoid a vertical layout jump. -->
    <div
      class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-5 gap-4"
      data-testid="kpi-strip"
    >
      <div
        :class="kpiTileClasses(kpis?.pendingSignatureCount ?? 0, 'border-yellow-400')"
        data-testid="kpi-pending-signature"
      >
        <p class="text-xs font-medium text-gray-500 truncate" :title="t('paymentCenter.kpi.pendingSignature')">
          {{ t('paymentCenter.kpi.pendingSignature') }}
        </p>
        <p :class="kpiCountClasses(kpis?.pendingSignatureCount ?? 0)">{{ kpis?.pendingSignatureCount ?? 0 }}</p>
        <p class="text-xs text-gray-500">{{ formatMoney({ amount: kpis?.pendingSignatureTotal ?? 0, currency: kpis?.currency ?? 'XOF' }) }}</p>
      </div>

      <div
        :class="kpiTileClasses(kpis?.pendingDepositCount ?? 0, 'border-blue-400')"
        data-testid="kpi-pending-deposit"
      >
        <p class="text-xs font-medium text-gray-500 truncate" :title="t('paymentCenter.kpi.pendingDeposit')">
          {{ t('paymentCenter.kpi.pendingDeposit') }}
        </p>
        <p :class="kpiCountClasses(kpis?.pendingDepositCount ?? 0)">{{ kpis?.pendingDepositCount ?? 0 }}</p>
        <p class="text-xs text-gray-500">{{ formatMoney({ amount: kpis?.pendingDepositTotal ?? 0, currency: kpis?.currency ?? 'XOF' }) }}</p>
      </div>

      <div
        :class="kpiTileClasses(kpis?.pendingConfirmationCount ?? 0, 'border-indigo-400')"
        data-testid="kpi-pending-confirmation"
      >
        <p class="text-xs font-medium text-gray-500 truncate" :title="t('paymentCenter.kpi.pendingConfirmation')">
          {{ t('paymentCenter.kpi.pendingConfirmation') }}
        </p>
        <p :class="kpiCountClasses(kpis?.pendingConfirmationCount ?? 0)">{{ kpis?.pendingConfirmationCount ?? 0 }}</p>
        <p class="text-xs text-gray-500">{{ formatMoney({ amount: kpis?.pendingConfirmationTotal ?? 0, currency: kpis?.currency ?? 'XOF' }) }}</p>
      </div>

      <div
        :class="kpiTileClasses(kpis?.pendingValidationCount ?? 0, 'border-purple-400')"
        data-testid="kpi-pending-validation"
      >
        <p class="text-xs font-medium text-gray-500 truncate" :title="t('paymentCenter.kpi.pendingValidation')">
          {{ t('paymentCenter.kpi.pendingValidation') }}
        </p>
        <p :class="kpiCountClasses(kpis?.pendingValidationCount ?? 0)">{{ kpis?.pendingValidationCount ?? 0 }}</p>
        <p class="text-xs text-gray-500">{{ formatMoney({ amount: kpis?.pendingValidationTotal ?? 0, currency: kpis?.currency ?? 'XOF' }) }}</p>
      </div>

      <div
        :class="kpiTileClasses(kpis?.dueWithin7dCount ?? 0, 'border-red-400')"
        data-testid="kpi-due-7d"
      >
        <p class="text-xs font-medium text-gray-500 truncate" :title="t('paymentCenter.kpi.dueWithin7d')">
          {{ t('paymentCenter.kpi.dueWithin7d') }}
        </p>
        <p :class="kpiCountClasses(kpis?.dueWithin7dCount ?? 0)">{{ kpis?.dueWithin7dCount ?? 0 }}</p>
        <p class="text-xs text-gray-500">{{ formatMoney({ amount: kpis?.dueWithin7dTotal ?? 0, currency: kpis?.currency ?? 'XOF' }) }}</p>
      </div>
    </div>

    <!-- Filters (search now lives in the actions bar above) -->
    <div class="flex flex-col gap-3">
      <!-- Type filter chips — prefixed with row label so the leading
           "Tous" chip is unambiguous (otherwise both rows show "Tous" with
           no context). -->
      <div class="flex flex-wrap items-center gap-2" data-testid="type-filter">
        <span class="text-xs font-semibold text-gray-500 uppercase tracking-wide mr-1">
          {{ t('paymentCenter.filters.typeLabel') }}
        </span>
        <button
          v-for="typeOpt in TYPE_FILTER_OPTIONS"
          :key="typeOpt.value"
          type="button"
          class="inline-flex items-center px-3 py-1.5 rounded-full text-xs font-medium border transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
          :class="[
            activeTypeFilter === typeOpt.value
              ? 'border-blue-500 bg-blue-600 text-white'
              : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 hover:bg-gray-50'
          ]"
          :data-testid="`type-chip-${typeOpt.value}`"
          @click="setTypeFilter(typeOpt.value)"
        >
          {{ t(`paymentCenter.filters.type.${typeOpt.value}`) }}
        </button>
      </div>

      <!-- Status filter chips -->
      <div class="flex flex-wrap items-center gap-2" data-testid="status-filter">
        <span class="text-xs font-semibold text-gray-500 uppercase tracking-wide mr-1">
          {{ t('paymentCenter.filters.statusLabel') }}
        </span>
        <button
          v-for="statusOpt in STATUS_FILTER_OPTIONS"
          :key="statusOpt.value"
          type="button"
          class="inline-flex items-center px-3 py-1.5 rounded-full text-xs font-medium border transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
          :class="[
            activeStatusFilter === statusOpt.value
              ? 'border-blue-500 bg-blue-600 text-white'
              : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 hover:bg-gray-50'
          ]"
          :data-testid="`status-chip-${statusOpt.value}`"
          @click="setStatusFilter(statusOpt.value)"
        >
          {{ t(`paymentCenter.filters.status.${statusOpt.value}`) }}
        </button>
      </div>
    </div>

    <!-- Bulk toolbar (shown when rows are selected) -->
    <div
      v-if="selectedIds.size > 0"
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
    <div class="bg-white rounded-lg shadow overflow-hidden">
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
              <th scope="col" class="relative px-4 py-3 w-8">
                <input
                  type="checkbox"
                  class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                  :checked="allSelected"
                  :aria-label="t('paymentCenter.table.selectAll')"
                  @change="toggleSelectAll"
                />
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('paymentCenter.table.type') }}
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('paymentCenter.table.payee') }}
              </th>
              <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('paymentCenter.table.amount') }}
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
                {{ t('paymentCenter.table.age') }}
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
                <td class="px-4 py-3" @click.stop>
                  <input
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                    :checked="selectedIds.has(item.id)"
                    @change="toggleSelect(item.id)"
                  />
                </td>
                <td class="px-4 py-3">
                  <span class="text-base">{{ payeeTypeIcon(item.payeeType) }}</span>
                </td>
                <td class="px-4 py-3">
                  <div class="min-w-0">
                    <span
                      class="block text-sm font-medium text-gray-900 truncate max-w-[220px]"
                      :title="payeeMeta(item).name"
                    >
                      {{ payeeMeta(item).name }}
                    </span>
                    <span
                      v-if="payeeMeta(item).code"
                      class="block text-xs font-mono text-gray-500 truncate max-w-[220px]"
                      :title="payeeMeta(item).code"
                    >
                      {{ payeeMeta(item).code }}
                    </span>
                  </div>
                </td>
                <td class="px-4 py-3 text-right">
                  <span class="text-sm font-semibold text-gray-900 whitespace-nowrap">
                    {{ formatMoney(item.amount) }}
                  </span>
                </td>
                <td class="px-4 py-3 hidden sm:table-cell">
                  <span class="text-sm text-gray-500 truncate block max-w-[120px]">
                    {{ item.destinationSnapshot ? (item.destinationSnapshot as Record<string, unknown>).label as string || t('paymentCenter.table.noDestination') : t('paymentCenter.table.noDestination') }}
                  </span>
                </td>
                <td class="px-4 py-3 hidden md:table-cell">
                  <span class="text-sm text-gray-700">
                    {{ t(`disbursement.method.${item.method}`) }}
                  </span>
                </td>
                <td class="px-4 py-3">
                  <span
                    class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                    :class="statusBadgeClass(item.status)"
                  >
                    {{ t(`disbursement.status.${item.status}`) }}
                  </span>
                </td>
                <td class="px-4 py-3 hidden lg:table-cell">
                  <span class="text-xs text-gray-500">{{ formatAge(item.createdAt) }}</span>
                </td>
                <td class="px-4 py-3" @click.stop>
                  <DisbursementTransitionMenu
                    :disbursement="item"
                    @transitioned="onTransitioned"
                  />
                </td>
              </tr>

            </template>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Pagination -->
    <div
      v-if="pagination && pagination.totalPages > 1"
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

    <!-- RecordDisbursementModal -->
    <RecordDisbursementModal
      v-model="showModal"
      @created="onDisbursementCreated"
    />

    <!-- Detail drawer (row click → slide-over) -->
    <DisbursementDetailDrawer
      v-model="detailOpen"
      :disbursement-id="detailId"
      @transitioned="onDetailTransitioned"
    />

    <!-- Prepare-a-wave workspace -->
    <PrepareWaveDrawer
      v-model="showWaveDrawer"
      @created="onWaveCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useDisbursementsStore } from '@/stores/disbursements'
import type { Disbursement, DisbursementStatus } from '@/stores/disbursements'
import type { DisbursementPayeeType } from '@/services/disbursementApi'
import { formatMoney } from '@/utils/currency'
import { debounce } from '@/utils/debounce'
import RecordDisbursementModal from '../components/disbursements/RecordDisbursementModal.vue'
import DisbursementTransitionMenu from '../components/disbursements/DisbursementTransitionMenu.vue'
import DisbursementDetailDrawer from '../components/disbursements/DisbursementDetailDrawer.vue'
import PrepareWaveDrawer from '../components/disbursements/PrepareWaveDrawer.vue'

const { t } = useI18n()
const store = useDisbursementsStore()
const route = useRoute()
const router = useRouter()

// ─── KPI tile styling ──────────────────────────────────────────────────────────
// The strip is always rendered (zero-state styling when there's no backlog) so
// the surface visibly explains what's being tracked. Empty tiles use muted
// borders + dimmer text so they read as "no current backlog" rather than as
// alarming red zeros.

function kpiTileClasses(count: number, accentBorder: string): string[] {
  const base = ['bg-white', 'rounded-lg', 'shadow', 'p-4', 'border-l-4']
  return count > 0
    ? [...base, accentBorder]
    : [...base, 'border-gray-200', 'opacity-70']
}

function kpiCountClasses(count: number): string[] {
  return count > 0
    ? ['mt-1', 'text-2xl', 'font-bold', 'text-gray-900']
    : ['mt-1', 'text-2xl', 'font-bold', 'text-gray-400']
}

// ─── Prepare-a-wave CTA ───────────────────────────────────────────────────────
// Opens the wave-builder drawer. The drawer fetches owners with a positive
// account balance (= agency owes them money), lets the operator multi-select,
// and bulk-creates draft disbursements in one pass.

function prepareWave(): void {
  showWaveDrawer.value = true
}

async function onWaveCreated(): Promise<void> {
  // Refresh the list + KPI strip so the new drafts surface immediately.
  await Promise.all([store.fetchList(), store.fetchKPIs()])
}

// ─── State ────────────────────────────────────────────────────────────────────

const showModal = ref(false)
const showWaveDrawer = ref(false)
const selectedIds = ref<Set<string>>(new Set())
const isBulkActing = ref(false)

// Detail drawer state, mirrored to the URL via ?d=<id> for deep linking.
const detailOpen = ref(false)
const detailId = ref<string | null>(null)

// Search box, 300ms debounce. The input value updates immediately for
// responsive typing; the fetch is delayed so we don't burn a request per
// keystroke on a 2k-row dataset.
const searchInput = ref('')

type TypeFilterValue = DisbursementPayeeType | 'all'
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

const STATUS_FILTER_OPTIONS: { value: StatusFilterValue }[] = [
  { value: 'all' },
  { value: 'draft' },
  { value: 'pending_signature' },
  { value: 'deposited' },
  { value: 'confirmed' },
  { value: 'validated' },
  { value: 'cancelled' },
  { value: 'failed' },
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
  | 'payables'
  | 'owners'
  | 'vendors'
  | 'batches'
  | 'approvals'
  | 'blocked'
  | 'history'

interface PaymentCenterTabDef {
  value: PaymentCenterTab
  disabled?: boolean
}

const PAYMENT_CENTER_TABS: PaymentCenterTabDef[] = [
  { value: 'payables' },
  { value: 'owners' },
  { value: 'vendors' },
  { value: 'batches', disabled: true },
  { value: 'approvals' },
  { value: 'blocked' },
  { value: 'history' },
]

// "Payables" = everything not yet paid out or terminally resolved.
const PAYABLE_STATUSES: DisbursementStatus[] = ['draft', 'pending_signature', 'deposited', 'confirmed']
// "History" = resolved, one way or another (validated/confirmed/cancelled —
// per the F1 remap spec; failed is tracked separately under "Blocked").
const HISTORY_STATUSES: DisbursementStatus[] = ['validated', 'confirmed', 'cancelled']

const activeTab = ref<PaymentCenterTab>('payables')

function matchesTab(item: Disbursement, tab: PaymentCenterTab): boolean {
  switch (tab) {
    case 'payables':
      return PAYABLE_STATUSES.includes(item.status)
    case 'owners':
      return item.payeeType === 'owner'
    case 'vendors':
      return item.payeeType === 'vendor'
    case 'batches':
      // No wave/batch grouping field on the disbursement model yet.
      return false
    case 'approvals':
      return item.status === 'pending_signature'
    case 'blocked':
      return item.status === 'failed'
    case 'history':
      return HISTORY_STATUSES.includes(item.status)
    default:
      return true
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
    counts[tabDef.value] = tabDef.disabled ? 0 : store.items.filter(i => matchesTab(i, tabDef.value)).length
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

function payeeTypeIcon(type: DisbursementPayeeType): string {
  const icons: Record<DisbursementPayeeType, string> = {
    owner: '🏠',
    vendor: '🔧',
    renter: '👤',
    tax_authority: '🏛️',
    other: '📋',
  }
  return icons[type] ?? '💳'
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
    name: rawName && rawName.trim() !== '' ? rawName : item.payeeId,
    code,
  }
}

function statusBadgeClass(status: DisbursementStatus): string {
  const map: Record<DisbursementStatus, string> = {
    draft: 'bg-gray-100 text-gray-700',
    pending_signature: 'bg-yellow-100 text-yellow-800',
    deposited: 'bg-blue-100 text-blue-800',
    confirmed: 'bg-indigo-100 text-indigo-800',
    validated: 'bg-green-100 text-green-800',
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
  if (diffDays === 0) return '< 1j'
  return `${diffDays}j`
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
    ? ['border-blue-600', 'text-blue-700']
    : ['border-transparent', 'text-gray-500', 'hover:text-gray-700', 'hover:border-gray-300', 'cursor-pointer']
}

function setActiveTab(tab: PaymentCenterTab): void {
  const tabDef = PAYMENT_CENTER_TABS.find(t => t.value === tab)
  if (tabDef?.disabled) return
  activeTab.value = tab
  // Clear row selection on tab switch — selected rows may no longer be visible.
  selectedIds.value = new Set()
}

async function setTypeFilter(value: TypeFilterValue): Promise<void> {
  activeTypeFilter.value = value
  store.setFilter({ payeeType: value === 'all' ? undefined : value, page: 1 })
  await store.fetchList()
}

async function setStatusFilter(value: StatusFilterValue): Promise<void> {
  activeStatusFilter.value = value
  store.setFilter({ status: value === 'all' ? undefined : value, page: 1 })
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
  // Store already updates items in-place; nothing extra to do here.
}

function onDetailTransitioned(): void {
  // The drawer re-fetched the single item; refresh the list + KPIs so the
  // surrounding context (status badge, "to validate" counter) stays in sync.
  void store.fetchList()
  void store.fetchKPIs()
}

function onDisbursementCreated(_disbursement: Disbursement): void {
  // List and KPIs already refreshed by the store.create action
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
  const initialTab = typeof route.query.tab === 'string' ? route.query.tab : null
  if (initialTab && PAYMENT_CENTER_TABS.some(t => t.value === initialTab)) {
    activeTab.value = initialTab as PaymentCenterTab
  }
  await Promise.all([
    store.fetchList(),
    store.fetchKPIs(),
  ])
})
</script>
