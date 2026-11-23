<template>
  <div class="p-6">
    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error State -->
    <div v-else-if="error || !currentLease" class="text-center py-12 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
      <p class="text-gray-600 mb-4">{{ t('leases.errors.fetchOneFailed') }}</p>
      <div class="flex justify-center gap-4">
        <button @click="loadLease" class="btn-outline">
          {{ t('common.retry') }}
        </button>
        <button @click="goBack" class="btn-outline">
          {{ t('common.back') }}
        </button>
      </div>
    </div>

    <!-- Lease Detail -->
    <div v-else>
      <!-- Breadcrumb Navigation -->
      <nav class="mb-6">
        <ol class="flex items-center space-x-2 text-sm">
          <li v-for="(crumb, index) in breadcrumbs" :key="index" class="flex items-center">
            <router-link
              v-if="crumb.to && !crumb.current"
              :to="crumb.to"
              class="text-primary-600 hover:text-primary-700"
            >
              {{ crumb.label }}
            </router-link>
            <span v-else class="text-gray-500" :class="{ 'font-medium text-gray-900': crumb.current }">
              {{ crumb.label }}
            </span>
            <ChevronRightIcon v-if="index < breadcrumbs.length - 1" class="h-4 w-4 mx-2 text-gray-400" />
          </li>
        </ol>
      </nav>

      <!-- Page Header -->
      <div class="flex flex-col lg:flex-row lg:items-start lg:justify-between gap-4 mb-6">
        <div class="flex items-start gap-4">
          <button
            @click="goBack"
            class="p-2 rounded-lg hover:bg-gray-100"
            :aria-label="t('common.back')"
          >
            <ArrowLeftIcon class="h-6 w-6 text-gray-600" />
          </button>
          <div>
            <div class="flex items-center gap-3">
              <h1 class="text-2xl font-bold text-gray-900">
                {{ currentLease.leaseNumber || (currentLease.id ? currentLease.id.slice(-8).toUpperCase() : t('leases.lease')) }}
              </h1>
              <LeaseStatusBadge :status="currentLease.status" />
              <span
                v-if="preActivationSubStatus"
                class="inline-flex items-center rounded-full bg-blue-50 text-blue-700 border border-blue-200 px-2.5 py-0.5 text-xs font-medium"
                data-testid="lease-sub-status"
              >
                {{ t(`leases.subStatus.${preActivationSubStatus}`) }}
              </span>
            </div>
            <p class="mt-1 text-sm text-gray-500">
              {{ currentLease.propertyName || t('leases.unknownProperty') }}
              <span v-if="currentLease.unitNumber">
                &bull; {{ t('leases.unitLabel', { unit: currentLease.unitNumber }) }}
              </span>
            </p>
          </div>
        </div>

        <!-- Quick Actions -->
        <div class="flex flex-wrap gap-2">
          <button
            v-if="canRenew"
            @click="handleRenew"
            class="btn-primary flex items-center gap-2"
          >
            <ArrowPathIcon class="h-5 w-5" />
            {{ t('leases.actions.renew') }}
          </button>
          <router-link
            v-if="currentLease.status === 'active'"
            :to="{ name: 'accounts-list', query: { tab: 'renter', leaseId: currentLease.id } }"
            class="btn-outline flex items-center gap-2"
          >
            <BanknotesIcon class="h-5 w-5" />
            {{ t('leases.actions.viewAccount') }}
          </router-link>
          <button
            @click="handleEdit"
            class="btn-outline flex items-center gap-2"
          >
            <PencilIcon class="h-5 w-5" />
            {{ t('common.edit') }}
          </button>
          <div class="relative">
            <button
              @click="showMoreActions = !showMoreActions"
              class="btn-outline flex items-center gap-2"
            >
              <EllipsisVerticalIcon class="h-5 w-5" />
              {{ t('common.more') }}
            </button>
            <div
              v-if="showMoreActions"
              class="absolute right-0 mt-2 w-48 rounded-md shadow-lg bg-white ring-1 ring-black ring-opacity-5 z-10"
            >
              <div class="py-1">
                <button
                  @click="handleSendReminder"
                  class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  {{ t('leases.actions.sendReminder') }}
                </button>
                <button
                  @click="handleDownload"
                  class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  {{ t('leases.actions.downloadAgreement') }}
                </button>
                <button
                  v-if="canTransfer"
                  @click="handleTransferLease"
                  class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  <span class="flex items-center gap-2">
                    <ArrowsRightLeftIcon class="h-4 w-4" />
                    {{ t('leases.actions.transferLease') }}
                  </span>
                </button>
                <hr class="my-1" />
                <button
                  v-if="canTerminate"
                  @click="handleTerminate"
                  class="w-full text-left px-4 py-2 text-sm text-red-600 hover:bg-red-50"
                >
                  {{ t('leases.actions.terminate') }}
                </button>
                <button
                  v-if="canCancel"
                  @click="handleCancel"
                  class="w-full text-left px-4 py-2 text-sm text-red-600 hover:bg-red-50"
                >
                  {{ t('common.cancel') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Activation flow — guides Signature → Initial payment → Activation for a
           pre-active lease (driven by the computed sub_status). -->
      <LeaseActivationPanel
        v-if="preActivationSubStatus"
        :lease="currentLease"
        :activating="isActivating"
        @sign="showSignModal = true"
        @record-payment="onRecordPayment"
        @activate="onActivate"
      />

      <!-- Mark as Signed modal (attach the out-of-band signed contract URL). -->
      <div
        v-if="showSignModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
        @click.self="showSignModal = false"
      >
        <div class="w-full max-w-md rounded-lg bg-white p-5 shadow-xl" data-testid="lease-sign-modal">
          <h3 class="text-base font-semibold text-gray-900">{{ t('leases.activation.signModal.title') }}</h3>
          <label class="label mt-4 block">{{ t('leases.activation.signModal.urlLabel') }}</label>
          <input
            v-model="signUrl"
            type="url"
            class="input"
            :placeholder="t('leases.activation.signModal.urlPlaceholder')"
            :disabled="!!signFile"
            data-testid="lease-sign-url"
          />
          <p class="mt-1 text-xs text-gray-500">{{ t('leases.activation.signModal.help') }}</p>

          <!-- Interim to e-sign: upload the signed contract instead of pasting a URL. -->
          <div class="mt-3 border-t border-gray-100 pt-3">
            <label class="label block">{{ t('leases.activation.signModal.uploadLabel') }}</label>
            <input
              type="file"
              accept="application/pdf,image/jpeg,image/png"
              class="mt-1 block w-full text-sm text-gray-600 file:mr-3 file:rounded-md file:border-0 file:bg-primary-50 file:px-3 file:py-1.5 file:text-primary-700"
              data-testid="lease-sign-file"
              @change="onSignFileChange"
            />
            <p v-if="signFile" class="mt-1 text-xs text-gray-500">{{ signFile.name }}</p>
            <p class="mt-2 text-xs text-gray-400">{{ t('leases.activation.signModal.esignSoon') }}</p>
          </div>

          <div class="mt-5 flex justify-end gap-2">
            <button type="button" class="btn btn-secondary" @click="closeSignModal">
              {{ t('leases.activation.signModal.cancel') }}
            </button>
            <button
              type="button"
              class="btn btn-primary"
              :disabled="(!signUrl && !signFile) || isSigning"
              data-testid="lease-sign-confirm"
              @click="submitSign"
            >
              {{ isSigning ? t('common.saving') : t('leases.activation.signModal.confirm') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Quick Navigation Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
        <!-- Property Card -->
        <div
          class="bg-white rounded-lg border p-4 hover:shadow-md transition-all cursor-pointer"
          @click="navigateToPropertyFromLease(currentLease)"
        >
          <div class="flex items-center gap-3">
            <div class="p-2 bg-blue-100 rounded-lg">
              <BuildingOfficeIcon class="h-6 w-6 text-blue-600" />
            </div>
            <div class="flex-1 min-w-0">
              <p class="text-xs text-gray-500">{{ t('leases.propertyLabel') }}</p>
              <p class="font-medium text-gray-900 truncate">
                {{ currentLease.propertyName }}
              </p>
            </div>
            <ChevronRightIcon class="h-5 w-5 text-gray-400" />
          </div>
        </div>

        <!-- Unit Card -->
        <div
          v-if="currentLease.unitId"
          class="bg-white rounded-lg border p-4 hover:shadow-md transition-all cursor-pointer"
          @click="navigateToUnitFromLease(currentLease)"
        >
          <div class="flex items-center gap-3">
            <div class="p-2 bg-purple-100 rounded-lg">
              <HomeIcon class="h-6 w-6 text-purple-600" />
            </div>
            <div class="flex-1 min-w-0">
              <p class="text-xs text-gray-500">{{ t('leases.unit') }}</p>
              <p class="font-medium text-gray-900 truncate">
                {{ t('leases.unitLabel', { unit: currentLease.unitNumber }) }}
              </p>
            </div>
            <ChevronRightIcon class="h-5 w-5 text-gray-400" />
          </div>
        </div>

        <!-- Renter Card -->
        <div
          v-if="currentLease.renterId || currentLease.tenantId"
          class="bg-white rounded-lg border p-4 hover:shadow-md transition-all cursor-pointer"
          @click="navigateToRenterFromLease(currentLease)"
        >
          <div class="flex items-center gap-3">
            <div class="p-2 bg-green-100 rounded-lg">
              <UserIcon class="h-6 w-6 text-green-600" />
            </div>
            <div class="flex-1 min-w-0">
              <p class="text-xs text-gray-500">{{ t('leases.renterLabel') }}</p>
              <p class="font-medium text-gray-900 truncate">
                {{ currentLease.renterName || currentLease.tenantName }}
              </p>
            </div>
            <ChevronRightIcon class="h-5 w-5 text-gray-400" />
          </div>
        </div>
      </div>

      <!-- Design A: first-payment activation gate banner removed.
           The first-payment row appears as the first entry inside the
           Payments tab with a "Première facture" chip and an expandable
           line-items breakdown. When the lease is in `pending` status
           and that row isn't paid, the activate action returns 409
           LEASE_FIRST_PAYMENT_NOT_COLLECTED which the existing toast
           pipeline surfaces. No standalone banner needed. -->

      <!-- Tabs -->
      <div class="bg-white rounded-lg border">
        <div class="border-b">
          <nav class="flex -mb-px overflow-x-auto">
            <button
              v-for="tab in tabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              class="px-6 py-4 text-sm font-medium whitespace-nowrap"
              :class="activeTab === tab.id
                ? 'border-b-2 border-primary-600 text-primary-600'
                : 'text-gray-500 hover:text-gray-700 hover:border-gray-300'"
            >
              {{ tab.label }}
            </button>
          </nav>
        </div>

        <!-- Tab Content -->
        <div class="p-6">
          <!-- Overview Tab -->
          <div v-if="activeTab === 'overview'">
            <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
              <!-- Lease Information -->
              <div>
                <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('leases.detail.leaseInformation') }}</h3>
                <dl class="space-y-4">
                  <div class="flex justify-between">
                    <dt class="text-sm text-gray-500">{{ t('leases.startDate') }}</dt>
                    <dd class="text-sm font-medium text-gray-900">{{ formatDate(currentLease.startDate) }}</dd>
                  </div>
                  <div class="flex justify-between">
                    <dt class="text-sm text-gray-500">{{ t('leases.endDate') }}</dt>
                    <dd class="text-sm font-medium" :class="endDateClass">{{ formatDate(currentLease.endDate) }}</dd>
                  </div>
                  <div class="flex justify-between">
                    <dt class="text-sm text-gray-500">{{ t('leases.leaseDuration') }}</dt>
                    <dd class="text-sm font-medium text-gray-900">{{ leaseDuration }}</dd>
                  </div>
                  <div v-if="daysRemaining !== null" class="flex justify-between">
                    <dt class="text-sm text-gray-500">{{ t('leases.daysRemaining') }}</dt>
                    <dd class="text-sm font-medium" :class="daysRemainingClass">{{ daysRemaining }}</dd>
                  </div>
                </dl>
              </div>

              <!-- Financial Information -->
              <div>
                <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('leases.detail.financialDetails') }}</h3>
                <dl class="space-y-4">
                  <div class="flex justify-between">
                    <dt class="text-sm text-gray-500">{{ t('leases.monthlyRent') }}</dt>
                    <dd class="text-sm font-medium text-gray-900">{{ formatCurrency(currentLease.rentAmount) }}</dd>
                  </div>
                  <!-- Recurring Charges (combined as one line) -->
                  <div v-if="currentLease.recurringCharges && currentLease.recurringCharges.length > 0" class="flex justify-between">
                    <dt class="text-sm text-gray-500">
                      {{ currentLease.recurringCharges.map((c: any) => c.name).join(', ') }}
                    </dt>
                    <dd class="text-sm font-medium text-gray-900">{{ formatCurrency(currentLease.recurringCharges.reduce((sum: number, c: any) => sum + c.amount, 0)) }}</dd>
                  </div>
                  <!-- Total Monthly Charges (shown when there are recurring fees) -->
                  <div v-if="currentLease.totalMonthlyCharges && currentLease.totalMonthlyCharges > currentLease.rentAmount" class="flex justify-between border-t pt-3">
                    <dt class="text-sm font-semibold text-gray-700">{{ t('leases.totalMonthlyCharges') }}</dt>
                    <dd class="text-sm font-bold text-gray-900">{{ formatCurrency(currentLease.totalMonthlyCharges) }}</dd>
                  </div>
                  <div class="flex justify-between">
                    <dt class="text-sm text-gray-500">{{ t('leases.securityDeposit') }}</dt>
                    <dd class="text-sm font-medium text-gray-900">{{ formatCurrency(currentLease.securityDeposit || 0) }}</dd>
                  </div>
                  <div v-if="currentLease.depositCustody" class="flex justify-between" data-testid="lease-deposit-custody">
                    <dt class="text-sm text-gray-500">{{ t('leases.wizard.basicInfo.depositCustody') }}</dt>
                    <dd class="text-sm font-medium text-gray-900">{{ t(`leases.wizard.basicInfo.depositCustodyOptions.${currentLease.depositCustody}`) }}</dd>
                  </div>
                  <div class="flex justify-between">
                    <dt class="text-sm text-gray-500">{{ t('leases.paymentFrequency') }}</dt>
                    <dd class="text-sm font-medium text-gray-900">{{ frequencyLabel(currentLease.paymentFrequency) }}</dd>
                  </div>
                  <div class="flex justify-between">
                    <dt class="text-sm text-gray-500">{{ t('leases.dueDate') }}</dt>
                    <dd class="text-sm font-medium text-gray-900">{{ currentLease.paymentDay || 1 }} {{ t('common.ofMonth') }}</dd>
                  </div>
                </dl>
              </div>
            </div>

            <!-- Auto-Renewal Card -->
            <LeaseAutoRenewalCard :lease="currentLease" @opted-out="loadLease" />

            <!-- Agency commission: effective rate, its source, and this lease's own rate -->
            <CommissionRateCard
              class="mt-6"
              scope="lease"
              :scope-id="currentLease.id"
              :unit-label="currentLease.unitNumber"
              :chain="{
                leaseId: currentLease.id,
                unitId: currentLease.unitId,
                propertyId: currentLease.propertyId,
                engagementId: currentLease.engagementId,
              }"
            />
          </div>

          <!-- Design A: standalone First Payment tab removed. The first
               payment is now a regular rent_payments row (with a special
               "Première facture" chip) inside the Payments tab below. -->

          <!-- Payments Tab -->
          <div v-else-if="activeTab === 'payments'">
            <!-- Phase 3.2 — per-lease cadence + first-payment override.
                 Lives at the top of the Payments tab (per the
                 first_payment_in_payments_tab convention — see memory). -->
            <LeasePaymentTermsCard
              v-if="currentLease"
              :lease-id="currentLease.id"
              :lease-override="leasePaymentOverride"
              class="mb-6"
              @updated="onLeasePaymentTermsUpdated"
            />

            <!-- Send the renter a secure link to pay without signing in. -->
            <LeasePaymentLinkCard
              v-if="currentLease && currentLease.status === 'active'"
              :lease-id="currentLease.id"
              class="mb-6"
            />

            <!-- Loading -->
            <div v-if="paymentsLoading" class="text-center py-12">
              <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
              <p class="mt-3 text-sm text-gray-500">{{ t('leases.detail.loadingPayments') }}</p>
            </div>

            <!-- Error -->
            <div v-else-if="paymentsError" class="text-center py-8">
              <ExclamationTriangleIcon class="h-8 w-8 text-red-400 mx-auto mb-2" />
              <p class="text-sm text-gray-600">{{ t('leases.detail.paymentsFailed') }}</p>
              <button @click="loadPayments" class="mt-2 text-sm text-primary-600 hover:text-primary-700">
                {{ t('common.retry') }}
              </button>
            </div>

            <!-- Payment List -->
            <div v-else>
              <!-- Payment Summary Card -->
              <LeasePaymentSummaryCard
                :lease-id="currentLease.id"
                :lease-start-date="currentLease.startDate"
                :lease-end-date="currentLease.endDate"
              />

              <!-- Invoice Preview Section (collapsible, feature-flagged) -->
              <InvoicePreviewSection
                v-if="invoicePreviewEnabled && showInvoicePreview"
                :lease-id="currentLease.id"
                :currency="currentLease.currency || 'XOF'"
                @close="showInvoicePreview = false"
                @invoice-created="onInvoiceCreated"
              />

              <!-- Filter + Record Payment button -->
              <div class="flex items-center justify-between mb-4">
                <select
                  v-model="paymentStatusFilter"
                  class="text-sm border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500"
                >
                  <!--
                    Values must match the literal payment.status strings emitted by the API
                    (rent_payments.status). Labels use the payments.* i18n namespace so they
                    stay in sync with the badge label helper. Bug: the previous version used
                    leases.status.active / leases.expired / leases.cancelled which never matched
                    actual payment statuses, and was missing partial / overpaid entirely.
                  -->
                  <option value="all">{{ t('leases.detail.allStatuses') }}</option>
                  <option value="paid">{{ t('payments.paid') }}</option>
                  <option value="partial">{{ t('payments.partial') }}</option>
                  <option value="overpaid">{{ t('payments.overpaid') }}</option>
                  <option value="pending">{{ t('payments.pending') }}</option>
                  <option value="overdue">{{ t('payments.overdue') }}</option>
                  <option value="cancelled">{{ t('payments.cancelled') }}</option>
                </select>
                <div v-if="currentLease && ['active', 'expiring_soon'].includes(currentLease.status)" class="flex items-center gap-2">
                  <button
                    v-if="invoicePreviewEnabled"
                    @click="showInvoicePreview = !showInvoicePreview"
                    class="btn-secondary flex items-center gap-2 text-sm"
                    :class="{ 'ring-2 ring-primary-500': showInvoicePreview }"
                  >
                    <DocumentTextIcon class="h-4 w-4" />
                    {{ t('leases.invoice.createInvoice') }}
                  </button>
                  <button
                    @click="openRecordPayment(null)"
                    class="btn-primary flex items-center gap-2 text-sm"
                  >
                    <BanknotesIcon class="h-4 w-4" />
                    {{ t('leases.detail.recordPayment') }}
                  </button>
                </div>
              </div>

              <!-- Empty State -->
              <div v-if="filteredPayments.length === 0" class="text-center py-8">
                <BanknotesIcon class="h-10 w-10 text-gray-300 mx-auto mb-3" />
                <p class="text-sm text-gray-500">{{ t('leases.detail.noPayments') }}</p>
              </div>

              <!-- Desktop Table — 8 columns (Period · Status · Amount Due ·
                   Amount Paid · Paid On · Method · Recorded By · Actions).
                   The proposal's original 5-column layout dropped Due Date
                   (redundant with Period for the common monthly cadence).
                   Paid On / Method / Recorded By brought back because
                   operators scan by date, method, and accountability at a
                   glance — Notes + cheque ref stay in the timeline drawer.
                   Actions column trails the row to keep the badge cell
                   uncluttered. -->
              <div v-else class="hidden md:block overflow-x-auto">
                <table class="min-w-full divide-y divide-gray-200">
                  <thead class="bg-gray-50">
                    <tr>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.payment.period') }}</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('common.status') }}</th>
                      <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">{{ t('leases.detail.amountDue') }}</th>
                      <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">{{ t('leases.detail.amountPaid') }}</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.detail.paidOn') }}</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.detail.method') }}</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.detail.recordedBy') }}</th>
                      <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">
                        <span class="sr-only">{{ t('common.actionsTitle') }}</span>
                      </th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-200 bg-white">
                    <template v-for="payment in filteredPayments" :key="payment.id">
                    <tr
                      class="hover:bg-gray-50 cursor-pointer"
                      :data-testid="`payment-row-${payment.id}`"
                      :class="payment.payment_kind === 'first_payment' ? 'bg-indigo-50/30' : ''"
                      @click="openTimelineDrawer(payment)"
                    >
                      <!-- Period — invoice-mode rows show the invoice's billed
                           period + invoice number; schedule rows fall back to the
                           lease-relative label. -->
                      <td class="px-4 py-3 text-sm whitespace-nowrap">
                        <div class="flex items-center gap-2">
                          <span
                            v-if="payment.payment_kind === 'first_payment'"
                            class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-semibold uppercase tracking-wide bg-indigo-100 text-indigo-700"
                            :data-testid="`first-payment-chip-${payment.id}`"
                            :title="firstPaymentBreakdownTitle(payment)"
                          >
                            {{ t('leases.firstInvoice.chip') }}
                          </span>
                          <span v-else-if="formatBillingPeriod(payment)" class="font-medium text-gray-900">
                            {{ formatBillingPeriod(payment) }}
                          </span>
                          <span v-else class="text-gray-400">—</span>
                          <button
                            v-if="payment.payment_kind === 'first_payment' && (payment.line_items?.length ?? 0) > 0"
                            type="button"
                            class="text-indigo-600 hover:text-indigo-800 text-xs underline"
                            :data-testid="`first-payment-toggle-${payment.id}`"
                            @click.stop="toggleFirstPaymentBreakdown(payment.id)"
                          >
                            {{ expandedFirstPayments[payment.id] ? t('common.collapse') : t('common.details') }}
                          </button>
                        </div>
                        <!-- Invoice-mode rows: the row id IS the invoice id, so
                             link the number to the invoice detail (which has a
                             PDF preview). Stop propagation so it doesn't also
                             open the row's settlement drawer. -->
                        <router-link
                          v-if="payment.invoice_number"
                          :to="{ name: 'financial-invoice-detail', params: { id: payment.id } }"
                          class="text-xs text-indigo-600 hover:text-indigo-800 hover:underline mt-0.5 font-mono inline-flex items-center gap-0.5"
                          :data-testid="`invoice-link-${payment.id}`"
                          :title="t('leases.payment.viewInvoice')"
                          @click.stop
                        >
                          {{ payment.invoice_number }}
                          <span aria-hidden="true">↗</span>
                        </router-link>
                      </td>
                      <!-- Status -->
                      <td class="px-4 py-3 whitespace-nowrap">
                        <span
                          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                          :class="clearanceBadgeClass(payment)"
                        >
                          {{ clearanceBadgeLabel(payment) }}
                        </span>
                      </td>
                      <!-- Amount -->
                      <td class="px-4 py-3 text-sm text-gray-900 text-right whitespace-nowrap">
                        {{ formatCurrency(payment.amount_due?.amount || 0) }}
                      </td>
                      <!-- Paid — for pending-clearance cheques, show the
                           pending amount as a sub-line (amber) so the operator
                           sees the staged amount while waiting for clearance.
                           Cleared/applied amount goes on the main line. -->
                      <td class="px-4 py-3 text-sm text-right whitespace-nowrap" :class="amountColumnClass(payment)">
                        <div>{{ amountColumnValue(payment) }}</div>
                        <div
                          v-if="payment.clearance_status === 'pending' && (payment.pending_amount ?? 0) > 0"
                          class="text-xs text-amber-700 font-normal"
                        >
                          {{ t('lease.payment.pending_subtitle', { amount: formatCurrency(payment.pending_amount ?? 0) }) }}
                        </div>
                        <!-- Partial settlement — show the still-outstanding balance
                             as a sub-line so the operator sees what remains. -->
                        <div
                          v-else-if="rowOutstanding(payment) > 0 && (payment.amount_paid?.amount ?? 0) > 0"
                          class="text-xs text-gray-500 font-normal"
                          :data-testid="`outstanding-subline-${payment.id}`"
                        >
                          {{ t('leases.payment.remaining', { amount: formatCurrency(rowOutstanding(payment)) }) }}
                        </div>
                      </td>
                      <!-- Paid On — fall back to created_at for pending-clearance
                           rows (the cheque was staged but not yet cleared, so
                           paid_date is null until clearance). -->
                      <td class="px-4 py-3 text-sm text-gray-500 whitespace-nowrap">
                        <span v-if="payment.paid_date">{{ formatDate(payment.paid_date) }}</span>
                        <span v-else-if="payment.clearance_status === 'pending' && payment.created_at">
                          {{ formatDate(payment.created_at) }}
                        </span>
                        <span v-else>—</span>
                      </td>
                      <!-- Method — fall back to pending_payment_method when the
                           applied payment_method isn't set yet (cheque staged
                           but pre-clearance). -->
                      <td class="px-4 py-3 text-sm text-gray-500 whitespace-nowrap">
                        {{ resolvedPaymentMethod(payment) }}
                      </td>
                      <!-- Recorded By — covers both fully-applied and
                           pending-clearance rows; em-dash only for never-touched. -->
                      <td class="px-4 py-3 text-sm text-gray-500 whitespace-nowrap">
                        {{ (payment.paid_date || payment.clearance_status === 'pending')
                            ? (payment.updated_by_name || payment.created_by_name || '—')
                            : '—' }}
                      </td>
                      <!-- Actions — moved out of Statut to its own column so the
                           badge cell stays uncluttered. -->
                      <td class="px-4 py-3 text-right whitespace-nowrap" @click.stop>
                        <button
                          v-if="canRecordPayment(payment.status)"
                          type="button"
                          class="inline-flex items-center px-2.5 py-1 text-xs font-medium rounded text-indigo-700 bg-indigo-50 hover:bg-indigo-100"
                          @click="openRecordPayment(payment)"
                        >
                          {{ t('leases.detail.recordPayment') }}
                        </button>
                      </td>
                    </tr>
                    <!-- Première facture line-items breakdown (expanded) -->
                    <tr
                      v-if="payment.payment_kind === 'first_payment' && expandedFirstPayments[payment.id] && payment.line_items?.length"
                      :key="payment.id + '-details'"
                      class="bg-indigo-50/60"
                      :data-testid="`first-payment-breakdown-${payment.id}`"
                    >
                      <td :colspan="8" class="px-4 py-3 text-sm">
                        <div class="ml-2 border-l-2 border-indigo-200 pl-3">
                          <p class="text-xs font-semibold uppercase tracking-wide text-indigo-700 mb-2">
                            {{ t('leases.firstInvoice.breakdownHeading') }}
                          </p>
                          <table class="min-w-full text-xs">
                            <tbody>
                              <tr v-for="(item, idx) in payment.line_items" :key="idx" class="border-b border-indigo-100 last:border-b-0">
                                <td class="py-1 pr-3 text-gray-700">
                                  <span class="inline-block w-2 h-2 rounded-full mr-2" :class="lineItemDotClass(item.kind)"></span>
                                  {{ item.label }}
                                </td>
                                <td class="py-1 pr-3 text-gray-500 text-right">{{ item.quantity }}×</td>
                                <td class="py-1 pr-3 text-gray-500 text-right">{{ formatCurrency(item.unit_price) }}</td>
                                <td class="py-1 text-gray-900 font-medium text-right">{{ formatCurrency(item.amount) }}</td>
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

              <!-- Mobile Cards -->
              <div class="md:hidden space-y-3">
                <div
                  v-for="payment in filteredPayments"
                  :key="payment.id"
                  class="border rounded-lg p-4"
                >
                  <div class="flex justify-between items-start mb-2">
                    <span class="text-sm font-medium text-gray-900">{{ formatDate(payment.due_date) }}</span>
                    <span
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                      :class="clearanceBadgeClass(payment)"
                    >
                      {{ clearanceBadgeLabel(payment) }}
                    </span>
                  </div>
                  <div class="grid grid-cols-2 gap-2 text-sm">
                    <div>
                      <p class="text-gray-500">{{ t('leases.detail.amountDue') }}</p>
                      <p class="font-medium text-gray-900">{{ formatCurrency(payment.amount_due?.amount || 0) }}</p>
                    </div>
                    <div>
                      <p class="text-gray-500">{{ t('leases.detail.amountPaid') }}</p>
                      <p :class="payment.amount_paid?.amount ? 'font-medium text-green-600' : 'text-gray-400'">
                        {{ payment.amount_paid?.amount ? formatCurrency(payment.amount_paid.amount) : '-' }}
                      </p>
                    </div>
                  </div>
                  <div v-if="payment.payment_method || payment.payment_notes" class="mt-2 text-xs text-gray-500">
                    <span v-if="payment.payment_method">{{ formatPaymentMethod(payment.payment_method) }}</span>
                    <span v-if="payment.payment_method && payment.payment_notes"> &bull; </span>
                    <span v-if="payment.payment_notes">{{ payment.payment_notes }}</span>
                  </div>
                  <div v-if="payment.late_fee_applied" class="mt-1 text-xs text-red-600">
                    {{ t('leases.detail.lateFee') }}: {{ formatCurrency(payment.late_fee_amount?.amount || 0) }}
                  </div>
                  <div v-if="payment.paid_date && payment.updated_by_name" class="mt-1 text-xs text-gray-500">
                    {{ t('leases.detail.recordedBy') }}: {{ payment.updated_by_name }}
                  </div>
                  <div v-if="canRecordPayment(payment.status)" class="mt-3">
                    <button
                      @click="openRecordPayment(payment)"
                      class="w-full inline-flex justify-center items-center px-3 py-1.5 text-xs font-medium rounded text-indigo-700 bg-indigo-50 hover:bg-indigo-100"
                    >
                      {{ t('leases.detail.recordPayment') }}
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Amendments Tab -->
          <div v-else-if="activeTab === 'amendments'">
            <LeaseAmendmentsTab
              :lease-id="currentLease.id"
              :lease-status="currentLease.status"
              @amendment-created="loadLease"
            />
          </div>

          <!-- Transfers Tab -->
          <div v-else-if="activeTab === 'transfers'">
            <LeaseTransfersTab
              :lease-id="currentLease.id"
              :lease-status="currentLease.status"
              @transfer-created="loadLease"
            />
          </div>

          <!-- Documents Tab -->
          <div v-else-if="activeTab === 'documents'">
            <!-- Generate Actions with Month Picker -->
            <div class="flex flex-wrap items-end gap-3 mb-4">
              <div>
                <label class="block text-xs font-medium text-gray-500 mb-1">{{ t('leases.documents.billingMonth') }}</label>
                <input
                  v-model="docBillingMonth"
                  type="month"
                  lang="fr-FR"
                  class="rounded-md border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500"
                />
              </div>
              <button
                @click="handleGenerateInvoice"
                :disabled="docGeneration.isGenerating.value"
                class="btn-outline flex items-center gap-2 text-sm"
              >
                <DocumentTextIcon class="h-4 w-4" />
                {{ t('leases.actions.generateInvoice') }}
              </button>
              <button
                @click="handleGenerateReceipt"
                :disabled="docGeneration.isGenerating.value"
                class="btn-outline flex items-center gap-2 text-sm"
              >
                <DocumentTextIcon class="h-4 w-4" />
                {{ t('leases.actions.generateReceipt') }}
              </button>
            </div>

            <!-- Bulk Action Bar -->
            <BulkActionBar
              :selected-count="allSelectedDocIds.length"
              @delete="bulkDeleteConfirmVisible = true"
            />

            <!-- Grouped Document Browser -->
            <div :key="docBrowserKey" class="space-y-6">
              <!-- Invoices Section -->
              <EntityDocumentBrowser
                ref="invoiceBrowserRef"
                entity-type="lease"
                :entity-id="currentLease.id"
                :title="t('leases.documents.invoices')"
                :name-filter="'INV-'"
                :empty-message="t('leases.documents.noInvoices')"
                :show-delete="true"
                :show-bulk-select="true"
                :show-entity-context="false"
                @selection-changed="(ids) => (selectedInvoiceIds = ids)"
              />
              <!-- Receipts Section -->
              <EntityDocumentBrowser
                ref="receiptBrowserRef"
                entity-type="lease"
                :entity-id="currentLease.id"
                :title="t('leases.documents.receipts')"
                :name-filter="'REC-'"
                :empty-message="t('leases.documents.noReceipts')"
                :show-delete="true"
                :show-bulk-select="true"
                :show-entity-context="false"
                @selection-changed="(ids) => (selectedReceiptIds = ids)"
              />
              <!-- Other Documents -->
              <EntityDocumentBrowser
                ref="otherDocBrowserRef"
                entity-type="lease"
                :entity-id="currentLease.id"
                :title="t('leases.documents.otherDocuments')"
                :exclude-name-prefixes="['INV-', 'REC-']"
                :empty-message="t('leases.documents.noOtherDocuments')"
                :show-delete="true"
                :show-bulk-select="true"
                :show-entity-context="false"
                @selection-changed="(ids) => (selectedOtherIds = ids)"
              />
            </div>

            <!-- Bulk Delete Confirmation Dialog -->
            <Teleport to="body">
              <div
                v-if="bulkDeleteConfirmVisible"
                class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
                role="alertdialog"
                @click.self="bulkDeleteConfirmVisible = false"
              >
                <div class="mx-4 w-full max-w-sm rounded-lg bg-white p-6 shadow-xl">
                  <p class="mb-1 text-base font-semibold text-gray-900">
                    {{ t('documents.hub.bulkActions.confirmBulkDelete', { count: allSelectedDocIds.length }) }}
                  </p>
                  <p class="mb-4 text-sm text-gray-500">
                    {{ t('documents.hub.bulkActions.confirmMessage') }}
                  </p>
                  <div class="flex justify-end gap-2">
                    <button
                      type="button"
                      class="rounded-md border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
                      :disabled="bulkDeleteInProgress"
                      @click="bulkDeleteConfirmVisible = false"
                    >
                      {{ t('common.cancel', 'Cancel') }}
                    </button>
                    <button
                      type="button"
                      class="inline-flex items-center gap-1.5 rounded-md bg-red-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-red-700 disabled:opacity-60"
                      :disabled="bulkDeleteInProgress"
                      @click="handleBulkDelete"
                    >
                      <span v-if="bulkDeleteInProgress" class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent" aria-hidden="true" />
                      {{ t('documents.hub.bulkActions.deleteSelected', { count: allSelectedDocIds.length }) }}
                    </button>
                  </div>
                </div>
              </div>
            </Teleport>
          </div>

          <!-- History / Timeline Tab -->
          <div v-else-if="activeTab === 'history'">
            <!-- Loading (if payments not yet loaded) -->
            <div v-if="paymentsLoading" class="text-center py-12">
              <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
              <p class="mt-3 text-sm text-gray-500">{{ t('common.loading') }}</p>
            </div>

            <!-- Empty State -->
            <div v-else-if="timelineEvents.length === 0" class="text-center py-8">
              <ClockIcon class="h-10 w-10 text-gray-300 mx-auto mb-3" />
              <p class="text-sm text-gray-500">{{ t('leases.detail.noTimelineEvents') }}</p>
            </div>

            <!-- Timeline -->
            <div v-else class="flow-root">
              <ul class="-mb-8">
                <li v-for="(event, index) in timelineEvents" :key="index">
                  <div class="relative pb-8">
                    <!-- Connector line -->
                    <span
                      v-if="index !== timelineEvents.length - 1"
                      class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-gray-200"
                    ></span>

                    <div class="relative flex space-x-3">
                      <!-- Icon -->
                      <div>
                        <span
                          class="h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-white"
                          :class="event.iconClass"
                        >
                          <component :is="event.icon" class="h-4 w-4" />
                        </span>
                      </div>

                      <!-- Content -->
                      <div class="flex min-w-0 flex-1 justify-between space-x-4 pt-1.5">
                        <div>
                          <p class="text-sm font-medium text-gray-900">{{ event.title }}</p>
                          <p v-if="event.description" class="text-xs text-gray-500 mt-0.5">
                            {{ event.description }}
                          </p>
                        </div>
                        <div class="whitespace-nowrap text-right text-xs text-gray-500">
                          <time :datetime="event.date">{{ formatRelativeTime(event.date) }}</time>
                          <p class="text-gray-400">{{ formatDate(event.date) }}</p>
                        </div>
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

    <!-- Record Payment Modal -->
    <RecordPaymentModal
      :is-open="showRecordPayment"
      :payment="selectedPayment"
      :lease-id="currentLease?.id ?? ''"
      :client-id="currentLease?.renterId"
      :has-next-period="hasNextPeriodAfterSelected"
      @close="closeRecordPayment"
      @recorded="onPaymentRecorded"
    />

    <!-- Payment Timeline Drawer -->
    <PaymentTimelineDrawer
      ref="timelineDrawerRef"
      v-model="showTimelineDrawer"
      :payment="timelineDrawerPayment"
      :refresh-key="timelineRefreshKey"
      @clear="onTimelineClear"
      @reverse="onTimelineReverse"
      @clear-event="onTimelineClearEvent"
    />

    <!-- Clear / Reverse dialogs -->
    <ClearPaymentDialog
      v-model="showClearDialog"
      :payment="actionPayment"
      :event-id="clearEventId"
      @cleared="onPaymentCleared"
    />
    <ReversePaymentDialog
      v-model="showReverseDialog"
      :payment="actionPayment"
      @reversed="onPaymentReversed"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { formatCalendarDate } from '@/utils/date'
import {
  ArrowLeftIcon,
  ArrowPathIcon,
  PencilIcon,
  EllipsisVerticalIcon,
  ChevronRightIcon,
  ExclamationTriangleIcon,
  BuildingOfficeIcon,
  HomeIcon,
  UserIcon,
  BanknotesIcon,
  DocumentTextIcon,
  ClockIcon,
  CheckCircleIcon,
  XCircleIcon,
  CalendarIcon,
  CurrencyDollarIcon,
  ArrowsRightLeftIcon
} from '@heroicons/vue/24/outline'
import LeaseStatusBadge from '../components/LeaseStatusBadge.vue'
import RecordPaymentModal from '../components/RecordPaymentModal.vue'
import PaymentTimelineDrawer from '../components/PaymentTimelineDrawer.vue'
import ClearPaymentDialog from '../components/ClearPaymentDialog.vue'
import ReversePaymentDialog from '../components/ReversePaymentDialog.vue'
import EntityDocumentBrowser from '@/features/documents/components/EntityDocumentBrowser.vue'
import BulkActionBar from '@/features/documents/components/BulkActionBar.vue'
import LeaseAmendmentsTab from '../components/LeaseAmendmentsTab.vue'
import LeaseTransfersTab from '../components/LeaseTransfersTab.vue'
import LeaseAutoRenewalCard from '../components/LeaseAutoRenewalCard.vue'
import CommissionRateCard from '@/features/commissions/components/CommissionRateCard.vue'
import LeaseActivationPanel from '../components/LeaseActivationPanel.vue'
import { leaseApi, isFirstPaymentRequiredError } from '@/services/leaseApi'
import LeasePaymentSummaryCard from '../components/LeasePaymentSummaryCard.vue'
import InvoicePreviewSection from '../components/InvoicePreviewSection.vue'
import { entityFileApi } from '@/services/entityFileApi'
import { paymentApi } from '@/features/renters/services/paymentApi'
import type { RentPayment } from '@/types/payments'
import { useLease } from '../composables/useLease'
import { useLeaseNavigation } from '../composables/useLeaseNavigation'
import { useDocumentGeneration } from '@/composables/useDocumentGeneration'
import { useWorkflow } from '@/composables/useWorkflow'
import { subscribe, connect, type UnsubscribeFunction } from '@/services/websocket.service'
import { useToast } from '@/composables/useToast'
import LeasePaymentTermsCard from '../components/LeasePaymentTermsCard.vue'
import LeasePaymentLinkCard from '../components/LeasePaymentLinkCard.vue'
import type { PaymentProfile } from '@/services/leaseDefaultsApi'
import { getDefaultCurrency } from '@/utils/currency'
import { formatPaymentMethod as _formatPaymentMethod } from '@/utils/paymentMethod'
import { formatDateTime as _formatDateTime } from '@/utils/date'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()

const {
  currentLease,
  isLoading,
  error,
  fetchLeaseById,
  formatDate,
  clearCurrentLease
} = useLease()

// Show the computed pre-activation gate as a chip only for the three
// draft/pending sub-states; terminal sub-states just mirror `status` (already
// shown by the status badge), so we suppress them to avoid a redundant chip.
const preActivationSubStatus = computed(() => {
  const s = currentLease.value?.subStatus
  return s === 'ready_for_signature' || s === 'awaiting_initial_payment' || s === 'ready_to_activate'
    ? s
    : undefined
})

const {
  navigateToPropertyFromLease,
  navigateToUnitFromLease,
  navigateToRenterFromLease,
  generateLeaseBreadcrumbs,
  goBack
} = useLeaseNavigation()

// Document generation
const docGeneration = useDocumentGeneration()
const toast = useToast()
const docBrowserKey = ref(0)
// Default billing month to current month (YYYY-MM format for <input type="month">)
const now = new Date()
const docBillingMonth = ref(`${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`)

// Bulk document selection: one Set per browser section, merged for the total count
const selectedInvoiceIds = ref<string[]>([])
const selectedReceiptIds = ref<string[]>([])
const selectedOtherIds = ref<string[]>([])

const allSelectedDocIds = computed<string[]>(() => [
  ...selectedInvoiceIds.value,
  ...selectedReceiptIds.value,
  ...selectedOtherIds.value,
])

const bulkDeleteConfirmVisible = ref(false)
const bulkDeleteInProgress = ref(false)

// Refs to browser instances so we can refresh and clear selection after bulk delete
const invoiceBrowserRef = ref<InstanceType<typeof EntityDocumentBrowser> | null>(null)
const receiptBrowserRef = ref<InstanceType<typeof EntityDocumentBrowser> | null>(null)
const otherDocBrowserRef = ref<InstanceType<typeof EntityDocumentBrowser> | null>(null)

async function handleBulkDelete() {
  if (allSelectedDocIds.value.length === 0 || bulkDeleteInProgress.value) return
  bulkDeleteInProgress.value = true
  try {
    const result = await entityFileApi.bulkDeleteFiles(allSelectedDocIds.value)
    toast.success(t('documents.hub.bulkActions.bulkDeleteSuccess', { count: result.deleted }))
    // Clear per-section selection and refresh lists
    invoiceBrowserRef.value?.clearSelection()
    receiptBrowserRef.value?.clearSelection()
    otherDocBrowserRef.value?.clearSelection()
    invoiceBrowserRef.value?.fetchFiles()
    receiptBrowserRef.value?.fetchFiles()
    otherDocBrowserRef.value?.fetchFiles()
  } catch {
    toast.error(t('documents.hub.bulkActions.bulkDeleteError'))
  } finally {
    bulkDeleteInProgress.value = false
    bulkDeleteConfirmVisible.value = false
  }
}

// Workflow-driven transitions
const {
  loadTransitions: loadWorkflowTransitions,
  canPerformAction,
  availableActions,
  loading: workflowLoading
} = useWorkflow('lease_lifecycle')

// Local state
const activeTab = ref('overview')
const showMoreActions = ref(false)
const invoicePreviewEnabled = import.meta.env.VITE_FEATURE_INVOICE_PREVIEW === 'true'
const showInvoicePreview = ref(false)

// Payment history state
const rentPayments = ref<RentPayment[]>([])
const paymentsLoading = ref(false)
const paymentsError = ref(false)
const paymentStatusFilter = ref<string>('all')
const paymentsLoaded = ref(false)

// Record payment modal state
const showRecordPayment = ref(false)
const selectedPayment = ref<RentPayment | null>(null)

// Payment timeline drawer state
const showTimelineDrawer = ref(false)
const timelineDrawerPayment = ref<RentPayment | null>(null)
// Bumped after every mutation (record / clear / reverse) — kept as a
// secondary safety net for the drawer's prop watcher. The primary refresh
// mechanism is the explicit drawerRef.refresh() call below.
const timelineRefreshKey = ref(0)
// Imperative handle to the drawer so the parent can force a refetch
// regardless of whether Vue's prop reactivity detected the change.
const timelineDrawerRef = ref<{ refresh: () => void } | null>(null)

// Clear / Reverse dialog state (shared "action payment" so both dialogs
// reference the same selected row; only one dialog is open at a time).
const showClearDialog = ref(false)
const showReverseDialog = ref(false)
const actionPayment = ref<RentPayment | null>(null)
// When set, the clear dialog targets a single pending_recorded event
// (per-cheque selective clearance). Nil → bulk clear of the row's full
// pending amount.
const clearEventId = ref<string | null>(null)

function openTimelineDrawer(payment: RentPayment) {
  timelineDrawerPayment.value = payment
  showTimelineDrawer.value = true
}

function onTimelineClear(payment: RentPayment) {
  actionPayment.value = payment
  clearEventId.value = null // bulk clear
  showTimelineDrawer.value = false
  showClearDialog.value = true
}

function onTimelineClearEvent(payment: RentPayment, eventId: string) {
  actionPayment.value = payment
  clearEventId.value = eventId // selective clearance for this one pending event
  showTimelineDrawer.value = false
  showClearDialog.value = true
}

function onTimelineReverse(payment: RentPayment) {
  actionPayment.value = payment
  showTimelineDrawer.value = false
  showReverseDialog.value = true
}

// After any mutation that refreshes the payments list, re-bind the timeline
// drawer's payment ref to the latest version of the same row AND bump the
// refresh key. Without the rebind the drawer holds the stale pre-update
// object; without the key bump the drawer can miss the refetch if Vue's
// reactivity doesn't detect the object swap in time.
function rebindTimelinePayment(paymentId: string | undefined) {
  if (!paymentId) return
  const fresh = filteredPayments.value.find((p) => p.id === paymentId)
  if (fresh) {
    timelineDrawerPayment.value = fresh
  }
  timelineRefreshKey.value += 1
  // Imperative refresh — bypass Vue's reactivity entirely. Guarantees the
  // drawer re-runs its events fetch even if the prop didn't visibly change.
  timelineDrawerRef.value?.refresh()
}

async function onPaymentCleared(p: RentPayment) {
  showClearDialog.value = false
  actionPayment.value = null
  clearEventId.value = null
  // Refresh the payments list so the row's new state (cleared, AmountPaid
  // updated, badge flips to green) is reflected.
  await loadPayments()
  rebindTimelinePayment(p?.id)
}

async function onPaymentReversed(p: RentPayment) {
  showReverseDialog.value = false
  actionPayment.value = null
  await loadPayments()
  rebindTimelinePayment(p?.id)
}

// Phase 3.2 — per-lease cadence override (read from currentLease.settings).
// The card auto-loads tenant defaults itself; the parent only feeds the
// per-lease override. Updates emitted by the card refresh local state so
// repeat renders show the latest values without a round-trip.
const leasePaymentOverride = ref<PaymentProfile | null>(null)
watch(
  () => (currentLease.value as any)?.settings?.payment_profile,
  (raw) => {
    if (!raw) { leasePaymentOverride.value = null; return }
    leasePaymentOverride.value = {
      basis: raw.basis,
      frequency: raw.frequency,
      dueDay: raw.due_day,
      dueDayOverflow: raw.due_day_overflow,
      firstPayment: raw.first_payment
        ? {
            depositMonths: raw.first_payment.deposit_months,
            prepaidRentMonths: raw.first_payment.prepaid_rent_months ?? null,
            feeCodes: raw.first_payment.fee_codes ?? [],
          }
        : undefined,
    }
  },
  { immediate: true }
)
function onLeasePaymentTermsUpdated(profile: PaymentProfile) {
  leasePaymentOverride.value = profile
}

// Design A removed the firstPayment prefetch + activation banner. The first
// payment is now a regular rent_payments row visible directly in the
// Payments tab; the 409 from /activate is surfaced via the existing toast
// pipeline using error code LEASE_FIRST_PAYMENT_NOT_COLLECTED.

// Localised display for cadence frequency on the Info tab. Falls back to
// 'monthly' when blank, and to the raw value when the i18n key is missing.
function frequencyLabel(freq?: string): string {
  const v = freq || 'monthly'
  const key = `leasePaymentTerms.frequency.${v}`
  const localised = t(key)
  return localised === key ? v : localised
}

// Première facture (Design A) — first-payment row UI helpers in the Payments
// table. payment_kind==='first_payment' rows get a chip + an inline
// line-items breakdown that the operator can expand.
const expandedFirstPayments = ref<Record<string, boolean>>({})
function toggleFirstPaymentBreakdown(id: string) {
  expandedFirstPayments.value = { ...expandedFirstPayments.value, [id]: !expandedFirstPayments.value[id] }
}
function lineItemDotClass(kind?: string): string {
  switch (kind) {
    case 'deposit':      return 'bg-emerald-500'
    case 'prepaid_rent': return 'bg-indigo-500'
    case 'fee':          return 'bg-amber-500'
    case 'rent':         return 'bg-blue-500'
    default:             return 'bg-gray-400'
  }
}
function firstPaymentBreakdownTitle(payment: RentPayment): string {
  const count = payment.line_items?.length ?? 0
  return t('leases.firstInvoice.chipTooltip', { count })
}

// Tabs
const tabs = computed(() => [
  { id: 'overview', label: t('leases.detail.leaseInformation') },
  { id: 'payments', label: t('leases.detail.payments') },
  { id: 'amendments', label: t('leases.amendments.title') },
  { id: 'transfers', label: t('leases.transfers.title') },
  { id: 'documents', label: t('leases.detail.documents') },
  { id: 'history', label: t('leases.detail.timeline') }
])

// Breadcrumbs
const breadcrumbs = computed(() => {
  if (!currentLease.value) return []
  return generateLeaseBreadcrumbs(currentLease.value)
})

// Workflow-driven action availability
const canRenew = computed(() => canPerformAction('renew'))
const canTerminate = computed(() => canPerformAction('terminate'))
const canCancel = computed(() => canPerformAction('cancelled'))

// Transfer is not a workflow transition; keep status-based check
const canTransfer = computed(() => {
  return currentLease.value && ['active', 'expiring_soon'].includes(currentLease.value.status)
})

// Days remaining
const daysRemaining = computed(() => {
  if (!currentLease.value?.endDate) return null
  const endDate = new Date(currentLease.value.endDate)
  const now = new Date()
  return Math.ceil((endDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
})

// Lease duration
const leaseDuration = computed(() => {
  if (!currentLease.value?.startDate || !currentLease.value?.endDate) return 'N/A'
  const start = new Date(currentLease.value.startDate)
  const end = new Date(currentLease.value.endDate)
  const months = (end.getFullYear() - start.getFullYear()) * 12 + (end.getMonth() - start.getMonth())
  return `${months} ${t('common.units.months')}`
})

// End date styling
const endDateClass = computed(() => {
  if (daysRemaining.value === null) return 'text-gray-900'
  if (daysRemaining.value <= 0) return 'text-red-600'
  if (daysRemaining.value <= 7) return 'text-red-600'
  if (daysRemaining.value <= 30) return 'text-orange-600'
  return 'text-gray-900'
})

// Days remaining styling
const daysRemainingClass = computed(() => {
  if (daysRemaining.value === null) return 'text-gray-500'
  if (daysRemaining.value <= 0) return 'text-red-600'
  if (daysRemaining.value <= 7) return 'text-red-600'
  if (daysRemaining.value <= 30) return 'text-orange-600'
  return 'text-green-600'
})

// Filtered payments
const filteredPayments = computed(() => {
  if (paymentStatusFilter.value === 'all') return rentPayments.value
  return rentPayments.value.filter(p => p.status === paymentStatusFilter.value)
})

// Payment status badge classes
function paymentStatusClass(status: string): string {
  const classes: Record<string, string> = {
    completed: 'bg-green-100 text-green-800',
    paid: 'bg-green-100 text-green-800',
    // Overpaid (Bug #463) — distinct treatment from paid so operators see at
    // a glance that a credit was issued; emerald is brighter than the standard
    // green to signal "more than expected" without using a warning colour.
    overpaid: 'bg-emerald-100 text-emerald-800 ring-1 ring-emerald-300',
    pending: 'bg-yellow-100 text-yellow-800',
    overdue: 'bg-red-100 text-red-800',
    partial: 'bg-orange-100 text-orange-800',
    failed: 'bg-red-100 text-red-800',
    processing: 'bg-blue-100 text-blue-800',
    cancelled: 'bg-gray-100 text-gray-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

// Translated payment status label. Falls back to the raw status string if the
// i18n key is missing so unknown statuses still render readably.
function paymentStatusLabel(status: string): string {
  const key = `payments.${status}`
  const translated = t(key)
  return translated === key ? status : translated
}

// Wave 2 async-clearance: when clearance_status is non-default, surface it as
// the badge so operators see "À l'encaissement" / "Annulé" instead of the
// legacy status. Cleared payments fall through to the existing status badge.
function clearanceBadgeClass(payment: any): string {
  const cs = payment?.clearance_status
  if (cs === 'pending') return 'bg-amber-100 text-amber-800'
  if (cs === 'reversed') return 'bg-red-100 text-red-800'
  if (overdueDays(payment) > 0) return 'bg-red-100 text-red-800'
  if ((payment.status === 'completed' || payment.status === 'paid') && isPrepaid(payment)) {
    return 'bg-emerald-100 text-emerald-800 ring-1 ring-emerald-300'
  }
  return paymentStatusClass(payment.status)
}

function clearanceBadgeLabel(payment: any): string {
  const cs = payment?.clearance_status
  if (cs === 'pending') return t('lease.payment.badge.pending_clearance')
  if (cs === 'reversed') return t('lease.payment.badge.reversed')
  const od = overdueDays(payment)
  if (od > 0) return t('leases.payment.badge.overdueDays', { n: od })
  if ((payment.status === 'completed' || payment.status === 'paid') && isPrepaid(payment)) {
    return t('leases.payment.badge.paidPrepaid')
  }
  if (payment.status === 'pending' && !payment.amount_paid?.amount) {
    return t('leases.payment.badge.upcoming')
  }
  return paymentStatusLabel(payment.status)
}

// Phase 5.2 — overdue + prepaid derivation per proposal §8 / Appendix C.2.
function overdueDays(payment: any): number {
  if (!payment?.late_after) return 0
  const paid = payment.amount_paid?.amount ?? 0
  const due = payment.amount_due?.amount ?? 0
  if (paid >= due && due > 0) return 0
  const cutoff = new Date(payment.late_after)
  const ms = Date.now() - cutoff.getTime()
  if (ms <= 0) return 0
  return Math.floor(ms / (1000 * 60 * 60 * 24))
}

function isPrepaid(payment: any): boolean {
  const first = payment?.applications?.[0]
  if (!first || !payment?.due_date) return false
  return new Date(first.received_at) < new Date(payment.due_date)
}

// "Montant Payé" column — pending payments have AmountPaid=0 (Option B) so
// render a dash; the pending amount is shown as a subtitle.
function amountColumnValue(payment: any): string {
  if (payment.amount_paid?.amount) return formatCurrency(payment.amount_paid.amount)
  return '-'
}

function amountColumnClass(payment: any): string {
  if (payment.amount_paid?.amount) return 'text-green-600 font-medium'
  return 'text-gray-400'
}

// Payment method display
const formatPaymentMethod = (method?: string) => _formatPaymentMethod(method, t)

// Resolve the method to display on the row. When the row is pending clearance
// the live action is the STAGED payment, so show its pending_payment_method
// first — otherwise a prior applied payment_method (e.g. an earlier partial in a
// different method, or a stale allocation) would mislabel the cheque the operator
// is waiting to clear. Otherwise prefer the applied payment_method (set once a
// sync payment processes or a cheque clears), then fall back to
// pending_payment_method. Em-dash only when nothing's known.
function resolvedPaymentMethod(payment: any): string {
  const m = payment.clearance_status === 'pending'
    ? (payment.pending_payment_method || payment.payment_method)
    : (payment.payment_method || payment.pending_payment_method)
  if (!m) return '—'
  return formatPaymentMethod(m)
}

// Timeline events derived from lease + payments
interface TimelineEvent {
  type: string
  title: string
  description?: string
  date: string
  icon: any
  iconClass: string
}

const timelineEvents = computed<TimelineEvent[]>(() => {
  const events: TimelineEvent[] = []
  const lease = currentLease.value
  if (!lease) return events

  // Lease lifecycle events
  if (lease.createdAt) {
    events.push({
      type: 'lease_created',
      title: t('leases.detail.timelineEvents.leaseCreated'),
      description: lease.leaseNumber || lease.id.slice(-8).toUpperCase(),
      date: lease.createdAt,
      icon: DocumentTextIcon,
      iconClass: 'bg-blue-100 text-blue-600'
    })
  }

  if (lease.startDate) {
    const startDate = new Date(lease.startDate)
    const now = new Date()
    if (startDate <= now) {
      events.push({
        type: 'lease_started',
        title: t('leases.detail.timelineEvents.leaseStarted'),
        date: lease.startDate,
        icon: CheckCircleIcon,
        iconClass: 'bg-green-100 text-green-600'
      })
    }
  }

  if (lease.endDate) {
    const endDate = new Date(lease.endDate)
    const now = new Date()
    if (endDate <= now && ['expired', 'terminated'].includes(lease.status)) {
      events.push({
        type: lease.status === 'terminated' ? 'lease_terminated' : 'lease_expired',
        title: lease.status === 'terminated'
          ? t('leases.detail.timelineEvents.leaseTerminated')
          : t('leases.detail.timelineEvents.leaseExpired'),
        date: lease.endDate,
        icon: XCircleIcon,
        iconClass: 'bg-red-100 text-red-600'
      })
    }
  }

  if (lease.status === 'renewed') {
    events.push({
      type: 'lease_renewed',
      title: t('leases.detail.timelineEvents.leaseRenewed'),
      date: lease.updatedAt || lease.endDate || lease.startDate,
      icon: ArrowPathIcon,
      iconClass: 'bg-purple-100 text-purple-600'
    })
  }

  // Payment events
  for (const payment of rentPayments.value) {
    if (payment.status === 'completed' && payment.paid_date) {
      events.push({
        type: 'payment_received',
        title: t('leases.detail.timelineEvents.paymentReceived'),
        description: formatCurrency(payment.amount_paid?.amount || 0),
        date: payment.paid_date,
        icon: CurrencyDollarIcon,
        iconClass: 'bg-green-100 text-green-600'
      })
    } else if ((payment.status as string) === 'overdue') {
      events.push({
        type: 'payment_overdue',
        title: t('leases.detail.timelineEvents.paymentOverdue'),
        description: formatCurrency(payment.amount_due?.amount || 0),
        date: payment.due_date,
        icon: ExclamationTriangleIcon,
        iconClass: 'bg-red-100 text-red-600'
      })
    } else if (payment.status === 'pending') {
      events.push({
        type: 'payment_due',
        title: t('leases.detail.timelineEvents.paymentDue'),
        description: formatCurrency(payment.amount_due?.amount || 0),
        date: payment.due_date,
        icon: ClockIcon,
        iconClass: 'bg-yellow-100 text-yellow-600'
      })
    }
  }

  // Sort by date descending
  events.sort((a, b) => new Date(b.date).getTime() - new Date(a.date).getTime())
  return events
})

// Relative time formatting
function formatRelativeTime(dateString: string): string {
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)

  if (diffMs < 0) {
    // Future date
    const absDays = Math.abs(diffDays)
    if (absDays === 0) return t('leases.dashboard.expiringWidget.expiresToday')
    return `in ${absDays}d`
  }
  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  if (diffDays < 7) return `${diffDays}d ago`

  return formatCalendarDate(date, { format: { month: 'short', day: 'numeric', year: date.getFullYear() !== now.getFullYear() ? 'numeric' : undefined } })
}

// Fetch rent payments
async function loadPayments() {
  if (!currentLease.value) return
  paymentsLoading.value = true
  paymentsError.value = false
  try {
    const result = await paymentApi.getRentPaymentHistory(currentLease.value.id)
    rentPayments.value = result.payments
    paymentsLoaded.value = true
  } catch {
    paymentsError.value = true
  } finally {
    paymentsLoading.value = false
  }
}

// Format currency
function formatCurrency(amount: number, currency: string = getDefaultCurrency()): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

// Billed period label for a row. Invoice-mode rows carry the real invoice
// period; schedule rows fall back to the lease-relative label. When the invoice
// spans more than one month (bi-monthly / quarterly cadence), show the full
// span (e.g. "Mar – Apr 2026", "Nov 2025 – Jan 2026") rather than just the
// start month.
function formatBillingPeriod(payment: RentPayment): string {
  if (!payment.period_start) return payment.period?.label || ''
  const start = new Date(payment.period_start)
  if (isNaN(start.getTime())) return payment.period?.label || ''
  // period_start/period_end are calendar dates (UTC midnight). Use the shared
  // UTC-safe formatter so a negative-offset viewer doesn't see Aug 1 as Jul 31
  // (which would render a bogus 2-month span for a single-month invoice), and
  // compare with getUTC* for the same reason.
  const monthYear = (iso: string) =>
    formatCalendarDate(iso, { locale: locale.value, format: { year: 'numeric', month: 'short', day: undefined } })
  const end = payment.period_end ? new Date(payment.period_end) : null
  if (end && !isNaN(end.getTime())) {
    const sameMonth = start.getUTCFullYear() === end.getUTCFullYear() && start.getUTCMonth() === end.getUTCMonth()
    if (!sameMonth) {
      // Same-year spans drop the redundant year on the start label.
      const startLabel = start.getUTCFullYear() === end.getUTCFullYear()
        ? formatCalendarDate(payment.period_start, { locale: locale.value, format: { month: 'short', day: undefined, year: undefined } })
        : monthYear(payment.period_start)
      return `${startLabel} – ${monthYear(payment.period_end as string)}`
    }
  }
  return monthYear(payment.period_start)
}

// Still-outstanding balance on a row (billed − paid), floored at 0.
function rowOutstanding(payment: RentPayment): number {
  return Math.max(0, (payment.amount_due?.amount ?? 0) - (payment.amount_paid?.amount ?? 0))
}

// Format date with time for transaction timestamps (paid_at, created_at, etc.)
const formatDateTime = (dateString: string) => _formatDateTime(dateString, locale.value)

// Record payment helpers
function canRecordPayment(status: string): boolean {
  return ['pending', 'partial', 'overdue'].includes(status)
}

function openRecordPayment(payment: RentPayment | null) {
  selectedPayment.value = payment
  showRecordPayment.value = true
}

function closeRecordPayment() {
  showRecordPayment.value = false
  selectedPayment.value = null
}

// ── Activation flow (Signature → Initial payment → Activation) ──
const isActivating = ref(false)
const showSignModal = ref(false)
const isSigning = ref(false)
const signUrl = ref('')
const signFile = ref<File | null>(null)

function onSignFileChange(e: Event) {
  const input = e.target as HTMLInputElement
  signFile.value = input.files?.[0] ?? null
}

function closeSignModal() {
  showSignModal.value = false
  signUrl.value = ''
  signFile.value = null
}

// "Record Initial Payment" → open the record-payment modal on the initial-obligation
// row: schedule-mode has a first_payment rent_payments row; invoice-mode surfaces the
// first invoice as an invoice-backed row (has invoice_id, settled via invoice-settlement).
async function onRecordPayment() {
  activeTab.value = 'payments'
  // The payments tab loads its rows lazily (watch on activeTab), so the list is
  // empty the instant this runs — await the load before picking the obligation
  // row, otherwise no target is found and we'd only switch tabs without opening
  // the modal (forcing a second manual "Record Payment" click).
  if (!paymentsLoaded.value) {
    await loadPayments()
  }
  const rows = rentPayments.value as any[]
  const target =
    rows.find((p) => p.payment_kind === 'first_payment') ||
    rows.find((p) => p.invoice_id && (p.status === 'overdue' || p.status === 'pending' || p.status === 'partial')) ||
    rows.find((p) => p.invoice_id)
  if (target) openRecordPayment(target as RentPayment)
}

async function submitSign() {
  if (!currentLease.value || (!signUrl.value && !signFile.value)) return
  isSigning.value = true
  try {
    // Interim to e-sign: if a signed contract was uploaded, store it via the
    // documents module and sign with the resulting URL; else use the pasted URL.
    let url = signUrl.value
    if (signFile.value) {
      const docs = await leaseApi.uploadLeaseDocuments(currentLease.value.id, [signFile.value])
      url = docs?.[0]?.url || ''
      if (!url) throw new Error('upload-failed')
    }
    await leaseApi.signLease(currentLease.value.id, url)
    toast.success(t('leases.activation.signModal.success'))
    closeSignModal()
    await loadLease()
  } catch {
    toast.error(t('leases.activation.errors.activateFailed'))
  } finally {
    isSigning.value = false
  }
}

async function onActivate() {
  if (!currentLease.value) return
  isActivating.value = true
  try {
    await leaseApi.activateLease(currentLease.value.id)
    toast.success(t('leases.activation.success'))
    await loadLease()
  } catch (err) {
    if (isFirstPaymentRequiredError(err)) {
      toast.error(t('leases.activation.errors.firstPaymentRequired'))
      activeTab.value = 'payments'
    } else {
      toast.error(t('leases.activation.errors.activateFailed'))
    }
  } finally {
    isActivating.value = false
  }
}

async function onPaymentRecorded(split?: import('@/features/renters/services/paymentApi').ProcessPaymentSplitResponse) {
  const recordedId = selectedPayment.value?.id
  closeRecordPayment()
  // Phase 5.3 — when the backend ran the overpayment-policy path, render
  // the split-success toast instead of the generic confirmation. `split.policy`
  // is the policy actually applied (apply-to-next may fall back server-side).
  if (split && split.overflow_amount?.amount) {
    const boundLabel = split.bound_payment?.period?.label
      || formatDate(split.bound_payment?.due_date ?? '')
      || ''
    const amountText = formatCurrency(split.overflow_amount.amount, split.overflow_amount.currency)
    if (split.policy === 'apply-to-next' && split.overflow_payment) {
      const overflowLabel = split.overflow_payment.period?.label
        || formatDate(split.overflow_payment.due_date)
        || ''
      toast.success(
        t('leases.detail.splitSuccessApplyToNext', { bound: boundLabel, overflow: overflowLabel, amount: amountText }),
      )
    } else {
      toast.success(
        t('leases.detail.splitSuccessHoldAsCredit', { bound: boundLabel, amount: amountText }),
      )
    }
  } else {
    toast.success(t('leases.detail.paymentRecorded'))
  }
  await loadPayments()
  // Refresh the lease too so the computed sub_status advances (e.g. first payment
  // collected → ready_to_activate) and the activation panel updates.
  await loadLease()
  // If the timeline drawer is open on the same row, point it at the freshly
  // loaded payment object so its `updated_at` watcher refetches the events.
  rebindTimelinePayment(recordedId)
}

// Phase 5.3 — does the lease have a scheduled period AFTER the one selected
// for record-payment? Drives the apply-to-next radio's enabled state in the
// modal. Period index is the lease-anchored, 1-based ordinal (Phase 1).
const hasNextPeriodAfterSelected = computed(() => {
  const sel = selectedPayment.value
  if (!sel?.period?.index) return false
  return rentPayments.value.some(p => (p.period?.index ?? 0) > sel.period!.index)
})

function onInvoiceCreated() {
  showInvoicePreview.value = false
  loadPayments()
}

// Load lease and workflow transitions
async function loadLease() {
  const leaseId = route.params.id as string
  if (leaseId) {
    await fetchLeaseById(leaseId)
    // Load workflow transitions after lease is fetched
    await loadWorkflowTransitions(leaseId).catch(() => {
      // Workflow transitions are non-critical; degrade gracefully
    })
  }
}

// Action handlers
function handleRenew() {
  if (currentLease.value) {
    router.push({
      name: 'leases-detail',
      params: { id: currentLease.value.id },
      query: { action: 'renew' }
    })
  }
}

function handleEdit() {
  if (currentLease.value) {
    router.push({
      name: 'leases-edit',
      params: { id: currentLease.value.id }
    })
  }
}

function handleTerminate() {
  showMoreActions.value = false
  // TODO: Open terminate confirmation modal
}

function handleCancel() {
  showMoreActions.value = false
  // TODO: Open cancel confirmation modal
}

function handleSendReminder() {
  showMoreActions.value = false
  // TODO: Open send reminder modal
}

function handleDownload() {
  showMoreActions.value = false
  // TODO: Download lease agreement
}

function handleTransferLease() {
  showMoreActions.value = false
  activeTab.value = 'transfers'
}

// Document generation handlers
async function handleGenerateInvoice() {
  if (!currentLease.value) return
  try {
    await docGeneration.generateDocument({
      document_type: 'invoice',
      title: `Invoice - ${currentLease.value.leaseNumber || currentLease.value.id.slice(-8)}`,
      entity_ref: `rental_invoice:${currentLease.value.id}`,
      language: 'fr',
      data: { billingMonth: docBillingMonth.value },
    })
    docBrowserKey.value++
  } catch {
    // Error handled by composable toast
  }
}

async function handleGenerateReceipt() {
  if (!currentLease.value) return
  try {
    await docGeneration.generateDocument({
      document_type: 'receipt',
      title: `Receipt - ${currentLease.value.leaseNumber || currentLease.value.id.slice(-8)}`,
      entity_ref: `lease:${currentLease.value.id}`,
      language: 'fr',
      data: { billingMonth: docBillingMonth.value },
    })
    docBrowserKey.value++
  } catch {
    // Error handled by composable toast
  }
}

// WebSocket: Real-time document generation notification
let unsubscribeWs: UnsubscribeFunction | null = null

// Initialize
onMounted(async () => {
  await loadLease()

  // Check for action query param
  if (route.query.action === 'renew' && canRenew.value) {
    // TODO: Open renew modal
  }

  // Subscribe to real-time events for this lease
  connect()

  // Listen for document generated → show toast and refresh document browser
  // Events arrive double-wrapped: EventEnvelope → domain event → payload
  // Structure: data.payload.payload.related_entity (NATSEventBus envelope > outbox event > domain data)
  unsubscribeWs = subscribe<Record<string, any>>('document.generated', (_topic, data) => {
    if (!currentLease.value) return
    const leaseId = currentLease.value.id
    // Unwrap: try deepest nesting first, then shallower
    const innerPayload = data.payload?.payload ?? data.payload ?? data
    const relatedEntity = innerPayload.related_entity as string | undefined
    if (relatedEntity?.includes(leaseId)) {
      toast.success(t('leases.documents.downloadReady'))
      // Force re-render of document browser to show new document
      docBrowserKey.value++
    }
  })
})

onUnmounted(() => {
  unsubscribeWs?.()
})

// Load payments when switching to payments or history tab
watch(activeTab, (tab) => {
  if ((tab === 'payments' || tab === 'history') && !paymentsLoaded.value) {
    loadPayments()
  }
})

// Cleanup
watch(() => route.params.id, (newId) => {
  if (newId) {
    paymentsLoaded.value = false
    rentPayments.value = []
    loadLease()
  }
})
</script>
