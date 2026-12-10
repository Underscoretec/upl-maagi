<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center py-20">
      <div class="flex items-center space-x-2">
        <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600"></div>
        <span class="text-gray-600">{{ t('common.loading') }}</span>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <div class="bg-red-50 border border-red-200 rounded-md p-4">
        <p class="text-sm text-red-700">{{ error }}</p>
      </div>
    </div>

    <div v-else-if="currentProspect">
      <!-- Header -->
      <div class="bg-white shadow-sm border-b border-gray-200">
        <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div class="py-4">
            <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
              <!-- Left: back arrow + title + status pill -->
              <div class="flex items-center gap-3">
                <button
                  @click="goBack"
                  class="p-2 rounded-md text-gray-500 hover:text-gray-700 hover:bg-gray-100"
                  :title="t('common.back')"
                >
                  <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M10 19l-7-7m0 0l7-7m-7 7h18"
                    />
                  </svg>
                </button>
                <h1 class="text-2xl font-bold text-gray-900">
                  {{ withSalutation(currentProspect.salutation, `${currentProspect.first_name} ${currentProspect.last_name}`, t) }}
                </h1>
                <span
                  :class="statusBadgeClass(currentProspect.status)"
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                >
                  {{ t(`prospects.status.${currentProspect.status}`) }}
                </span>
              </div>

              <!-- Right: action buttons -->
              <div class="flex items-center gap-2 flex-wrap">
                <button
                  v-if="canApprove"
                  @click="handleApprove"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-green-600 rounded-md hover:bg-green-700"
                >
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M5 13l4 4L19 7"
                    />
                  </svg>
                  {{ t('prospects.approve') }}
                </button>

                <button
                  v-if="canScheduleVisit"
                  @click="showVisitPropertySelector = true"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-indigo-600 rounded-md hover:bg-indigo-700"
                >
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
                    />
                  </svg>
                  {{ t('prospects.actions.schedule_visit') }}
                </button>

                <button
                  v-if="canSubmitApplication"
                  @click="showApplicationModal = true"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700"
                >
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
                    />
                  </svg>
                  {{ t('prospects.submitApplication') }}
                </button>

                <button
                  v-if="canStartVetting"
                  @click="showStartVettingModal = true"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700"
                >
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4"
                    />
                  </svg>
                  {{ t('prospects.startVetting', 'Start Vetting') }}
                </button>

                <button
                  v-if="canCreateLease"
                  @click="handleCreateLease"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700"
                >
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z"
                    />
                  </svg>
                  {{ t('prospects.actions.create_lease', 'Create Lease') }}
                </button>

                <button
                  v-if="canRecordPayment"
                  @click="openPaymentModal"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-cyan-600 rounded-md hover:bg-cyan-700"
                >
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z"
                    />
                  </svg>
                  {{ t('prospects.actions.record_payment', 'Record Payment') }}
                </button>

                <button
                  v-if="canConvertToRenter"
                  @click="showConvertModal = true"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-green-600 rounded-md hover:bg-green-700"
                >
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"
                    />
                  </svg>
                  {{ t('prospects.convertToRenter', 'Convert to Renter') }}
                </button>

                <button
                  v-if="canReject"
                  @click="showRejectModal = true"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-red-600 rounded-md hover:bg-red-700"
                >
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M6 18L18 6M6 6l12 12"
                    />
                  </svg>
                  {{ t('prospects.reject') }}
                </button>

                <button
                  v-if="canViewVetting"
                  @click="showVettingStatus = true"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
                >
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
                    />
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z"
                    />
                  </svg>
                  {{ t('prospects.viewVettingStatus') }}
                </button>

                <!-- Config-driven stage actions -->
                <template v-for="action in newStageActions" :key="action">
                  <button
                    @click="handleAdvance(action)"
                    class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700"
                  >
                    {{ getActionLabel(action) }}
                  </button>
                </template>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Main Content — 2-column grid -->
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <!-- Left column: 2/3 width -->
          <div class="lg:col-span-2 space-y-6">
            <!-- Basic Information card -->
            <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
              <h2 class="text-lg font-semibold text-gray-900 mb-4">
                {{ t('prospects.basicInfo') }}
              </h2>
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm text-gray-500">{{ t('prospects.email') }}</label>
                  <p class="text-sm font-medium text-gray-900 mt-0.5">
                    {{ currentProspect.email }}
                  </p>
                </div>
                <div>
                  <label class="block text-sm text-gray-500">{{ t('prospects.phone') }}</label>
                  <p class="text-sm font-medium text-gray-900 mt-0.5">
                    {{ currentProspect.phone_number || '-' }}
                  </p>
                </div>
                <div>
                  <label class="block text-sm text-gray-500">{{
                    t('prospects.sourceLabel')
                  }}</label>
                  <p class="text-sm font-medium text-gray-900 mt-0.5">
                    {{ t(`prospects.source.${currentProspect.source}`) }}
                  </p>
                </div>
                <div>
                  <label class="block text-sm text-gray-500">{{
                    t('prospects.desiredMoveDate')
                  }}</label>
                  <p class="text-sm font-medium text-gray-900 mt-0.5">
                    {{ currentProspect.desired_move_date || '-' }}
                  </p>
                </div>
                <div class="col-span-2" v-if="currentProspect.budget_range">
                  <label class="block text-sm text-gray-500">{{ t('prospects.budget') }}</label>
                  <p class="text-sm font-medium text-gray-900 mt-0.5">
                    {{ formatBudget(currentProspect.budget_range) }}
                  </p>
                </div>
              </div>
            </div>

            <!-- Application Data card -->
            <div
              v-if="currentProspect.application_data"
              class="bg-white rounded-lg shadow-sm border border-gray-200 p-6"
            >
              <h2 class="text-lg font-semibold text-gray-900 mb-4">
                {{ t('prospects.applicationInfo') }}
              </h2>
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm text-gray-500">{{ t('prospects.employer') }}</label>
                  <p class="text-sm font-medium text-gray-900 mt-0.5">
                    {{ currentProspect.application_data.employment_info.employer_name }}
                  </p>
                </div>
                <div>
                  <label class="block text-sm text-gray-500">{{ t('prospects.jobTitle') }}</label>
                  <p class="text-sm font-medium text-gray-900 mt-0.5">
                    {{ currentProspect.application_data.employment_info.job_title }}
                  </p>
                </div>
                <div>
                  <label class="block text-sm text-gray-500">{{ t('prospects.income') }}</label>
                  <p class="text-sm font-medium text-gray-900 mt-0.5">
                    {{
                      formatCurrency(
                        currentProspect.application_data.employment_info.annual_income || 0,
                      )
                    }}/year
                  </p>
                </div>
              </div>
            </div>

            <!-- Property & Unit card (matching maintenance detail pattern) -->
            <div
              v-if="currentProspect.interested_properties?.length"
              class="bg-white rounded-lg shadow-sm border border-gray-200 p-6"
            >
              <h2 class="text-lg font-semibold text-gray-900 mb-4">
                {{ t('prospects.interestedProperties', "Biens d'intérêt") }}
              </h2>

              <div
                v-for="(propId, idx) in currentProspect.interested_properties"
                :key="propId"
                :class="{ 'pt-4 mt-4 border-t border-gray-200': idx > 0 }"
                class="space-y-4"
              >
                <!-- Property row -->
                <div class="flex items-start gap-3">
                  <div
                    class="flex-shrink-0 mt-1 w-10 h-10 rounded-full bg-gray-100 flex items-center justify-center"
                  >
                    <svg
                      class="w-5 h-5 text-gray-500"
                      fill="none"
                      viewBox="0 0 24 24"
                      stroke="currentColor"
                    >
                      <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        stroke-width="2"
                        d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"
                      />
                    </svg>
                  </div>
                  <div class="flex-1 min-w-0">
                    <div class="flex items-center gap-2">
                      <span class="text-sm font-semibold text-blue-600">{{
                        propertyDetails[propId]?.title || '...'
                      }}</span>
                      <span
                        v-if="propertyDetails[propId]?.propertyCode"
                        class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-mono font-medium bg-gray-100 text-gray-600"
                      >
                        # {{ propertyDetails[propId].propertyCode }}
                      </span>
                    </div>
                    <p
                      v-if="
                        propertyDetails[propId]?.address || propertyDetails[propId]?.neighborhood
                      "
                      class="text-xs text-gray-500 mt-0.5"
                    >
                      📍
                      {{
                        [
                          propertyDetails[propId]?.neighborhood,
                          propertyDetails[propId]?.address,
                          propertyDetails[propId]?.city,
                        ]
                          .filter(Boolean)
                          .join(', ')
                      }}
                    </p>
                    <div v-if="propertyDetails[propId]?.type" class="flex items-center gap-2 mt-1">
                      <span
                        class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-600"
                      >
                        {{ propertyDetails[propId].type }}
                      </span>
                      <span
                        v-if="propertyDetails[propId]?.status"
                        class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-green-100 text-green-700"
                      >
                        {{
                          t(
                            `properties.status.${propertyDetails[propId].status}`,
                            propertyDetails[propId].status,
                          )
                        }}
                      </span>
                    </div>
                  </div>
                </div>

                <!-- Unit row (if property has unit details) -->
                <div
                  v-if="propertyDetails[propId]"
                  class="flex items-start gap-3 ml-5 pl-5 border-l-2 border-gray-200"
                >
                  <div class="flex-1">
                    <div class="grid grid-cols-3 gap-4 text-sm">
                      <div>
                        <span class="text-xs text-gray-500 uppercase tracking-wide">{{
                          t('prospects.propertyUnit', 'Unité')
                        }}</span>
                        <p class="font-semibold text-gray-900 mt-0.5">
                          {{ propertyDetails[propId].propertyCode || propId.substring(0, 8) }}
                        </p>
                      </div>
                      <div v-if="propertyDetails[propId].bedrooms">
                        <span class="text-xs text-gray-500 uppercase tracking-wide">{{
                          t('prospects.propertyRooms', 'Pièces')
                        }}</span>
                        <p class="font-medium text-gray-900 mt-0.5">
                          {{ propertyDetails[propId].bedrooms }}ch ·
                          {{ propertyDetails[propId].bathrooms || 0 }}sdb
                        </p>
                      </div>
                      <div v-if="propertyDetails[propId].area">
                        <span class="text-xs text-gray-500 uppercase tracking-wide">{{
                          t('prospects.propertySurface', 'Surface')
                        }}</span>
                        <p class="font-medium text-gray-900 mt-0.5">
                          {{ propertyDetails[propId].area }} m²
                        </p>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Lease row — shown once, outside the property loop -->
              <div
                v-if="currentProspect.lease_id"
                class="flex items-start gap-3 ml-5 pl-5 border-l-2 border-gray-200 mt-4"
              >
                <div
                  class="flex-shrink-0 mt-0.5 w-8 h-8 rounded-full bg-blue-50 flex items-center justify-center"
                >
                  <svg
                    class="w-4 h-4 text-blue-500"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
                    />
                  </svg>
                </div>
                <div>
                  <p class="text-sm font-semibold text-gray-900">
                    {{
                      leaseDetails?.lease_number ||
                      currentProspect.lease_id.substring(0, 13) + '...'
                    }}
                    <span
                      class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium ml-1"
                      :class="
                        leaseDetails?.status === 'active'
                          ? 'bg-green-100 text-green-700'
                          : 'bg-amber-100 text-amber-700'
                      "
                    >
                      {{
                        leaseDetails?.status
                          ? t(`prospects.status.${leaseDetails.status}`, leaseDetails.status)
                          : t('prospects.status.lease_created', 'Draft')
                      }}
                    </span>
                  </p>
                  <p v-if="leaseDetails?.start_date" class="text-xs text-gray-500 mt-0.5">
                    {{ formatDate(leaseDetails.start_date) }} —
                    {{ leaseDetails.end_date ? formatDate(leaseDetails.end_date) : '...' }}
                  </p>
                </div>
              </div>
            </div>

            <!-- Documents card -->
            <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
              <h2 class="text-lg font-semibold text-gray-900 mb-4">
                {{ t('prospects.documents', 'Documents') }}
              </h2>
              <div class="space-y-6">
                <!-- Contrat de bail (lease-scoped — the contract + any lease documents).
                     The contract is generated at create_lease against the lease entity,
                     so it is not surfaced by the prospect-scoped sections below. -->
                <EntityDocumentBrowser
                  v-if="currentProspect?.lease_id"
                  entity-type="lease"
                  :entity-id="currentProspect.lease_id"
                  :title="t('prospects.documentSections.contract', 'Contrat de bail')"
                  :empty-message="
                    t('prospects.documentSections.noContract', 'Aucun contrat généré')
                  "
                />
                <!-- Factures (Invoices + Proforma) -->
                <EntityDocumentBrowser
                  entity-type="prospect"
                  :entity-id="prospectId"
                  :title="t('prospects.documentSections.invoices', 'Factures')"
                  :exclude-document-types="['receipts']"
                  :empty-message="
                    t('prospects.documentSections.noInvoices', 'Aucune facture générée')
                  "
                />
                <!-- Quittances (Receipts) -->
                <EntityDocumentBrowser
                  entity-type="prospect"
                  :entity-id="prospectId"
                  :title="t('prospects.documentSections.receipts', 'Quittances')"
                  :document-types="['receipts']"
                  :empty-message="
                    t('prospects.documentSections.noReceipts', 'Aucune quittance générée')
                  "
                />
              </div>
            </div>
          </div>

          <!-- Right column: 1/3 width — Status Timeline -->
          <div class="lg:col-span-1">
            <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
              <h2 class="text-lg font-semibold text-gray-900 mb-4">
                {{ t('prospects.statusHistory') }}
              </h2>
              <div class="space-y-0">
                <div
                  v-for="(transition, index) in reversedStatusHistory"
                  :key="index"
                  class="flex gap-3"
                >
                  <!-- Color-coded dot + vertical connector -->
                  <div class="flex flex-col items-center">
                    <div
                      :class="timelineDotClass(transition.to_status)"
                      class="w-3 h-3 rounded-full mt-1 flex-shrink-0"
                    ></div>
                    <div
                      v-if="index < reversedStatusHistory.length - 1"
                      class="w-px flex-1 bg-gray-200 mt-1 min-h-[1.5rem]"
                    ></div>
                  </div>
                  <!-- Content -->
                  <div class="pb-4">
                    <p class="text-sm font-medium text-gray-900">
                      {{ t(`prospects.status.${transition.to_status}`, transition.to_status) }}
                    </p>
                    <p class="text-xs text-gray-500">
                      {{ formatDateTime(transition.transition_at) }}
                    </p>
                    <p v-if="transition.reason" class="text-xs text-gray-400 mt-0.5 italic">
                      {{
                        t(
                          `prospects.reasons.${transition.reason.replace(/\s+/g, '_')}`,
                          transition.reason,
                        )
                      }}
                    </p>
                  </div>
                </div>
                <!-- Empty state -->
                <p v-if="!reversedStatusHistory.length" class="text-sm text-gray-400 italic">
                  {{ t('prospects.noStatusHistory', 'No history yet') }}
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Modals -->
    <ApplicationSubmissionModal
      v-if="showApplicationModal"
      :prospect-id="prospectId"
      :interested-properties="currentProspect?.interested_properties || []"
      @close="showApplicationModal = false"
      @submitted="handleApplicationSubmitted"
    />

    <PropertySelectorModal
      :is-open="showVisitPropertySelector"
      :selected-property-ids="currentProspect?.interested_properties || []"
      :max-selections="3"
      :engagement-type="currentProspect?.engagement_type || 'rental'"
      @close="showVisitPropertySelector = false"
      @confirm="handleVisitPropertiesSelected"
    />

    <!-- Visit scheduling: date/time selection after property selection -->
    <CreateEventModal
      :is-open="showVisitScheduleModal"
      :initial-date="null"
      :initial-title="visitEventInitialTitle"
      :initial-location="visitEventInitialLocation"
      :initial-event-type="'viewing'"
      :initial-description="`Prospect: ${currentProspect?.first_name} ${currentProspect?.last_name}`"
      @close="showVisitScheduleModal = false"
      @created="handleVisitEventCreated"
    />

    <VettingStatusModal
      v-if="showVettingStatus"
      :prospect-id="prospectId"
      @close="showVettingStatus = false"
    />

    <RejectProspectModal
      v-if="showRejectModal"
      :prospect-id="prospectId"
      @close="showRejectModal = false"
      @rejected="handleRejected"
    />

    <StartVettingModal
      v-if="showStartVettingModal"
      :prospect-id="prospectId"
      @close="showStartVettingModal = false"
      @started="handleVettingStarted"
    />

    <ConvertToRenterModal
      v-if="showConvertModal"
      :prospect-id="prospectId"
      @close="showConvertModal = false"
      @converted="handleConverted"
    />

    <!-- Record Payment Modal (reuses lease payment modal) -->
    <RecordPaymentModal
      :is-open="showPaymentModal"
      :payment="invoicePayment || prefilledPayment"
      :lease-id="currentProspect?.lease_id || ''"
      :client-id="clientId"
      @close="showPaymentModal = false"
      @recorded="handlePaymentRecorded"
    />

    <!-- Create-lease form (prospect flow) — drives the proforma lifecycle (draft, sent,
         agreed) and emits `submit` once the proforma is agreed. Party + property come
         pre-filled. -->
    <div
      v-if="showLeaseWizard"
      class="fixed inset-0 z-50 overflow-y-auto bg-black/50 p-4 sm:p-8"
      role="dialog"
      aria-modal="true"
      :aria-label="t('prospects.actions.create_lease', 'Create Lease')"
    >
      <div class="mx-auto max-w-[1320px]">
        <CreateLeaseForm
          mode="prospect"
          :prospect-id="prospectId"
          :property-id="prospectPropertyId"
          @submit="onLeaseWizardSubmit"
          @cancel="showLeaseWizard = false"
        />
      </div>
    </div>

    <!-- Approve Modal with Notes -->
    <div
      v-if="showApproveModal"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      @click.self="cancelApproveProspect"
    >
      <div class="bg-white rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
        <div class="text-center mb-4">
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-green-100">
            <svg
              class="h-6 w-6 text-green-600"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M5 13l4 4L19 7"
              />
            </svg>
          </div>
          <h3 class="mt-3 text-lg font-semibold text-gray-900">{{ t('prospects.approve') }}</h3>
          <p class="mt-1 text-sm text-gray-500">{{ t('prospects.confirmApprove') }}</p>
        </div>

        <div class="mb-4">
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('prospects.approvalNotes', 'Notes (optional)') }}
          </label>
          <textarea
            v-model="approvalNotes"
            rows="3"
            class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:ring-2 focus:ring-green-500 focus:border-green-500"
            :placeholder="
              t('prospects.approvalNotesPlaceholder', 'Add notes about the approval decision...')
            "
          ></textarea>
        </div>

        <div class="flex justify-end gap-3">
          <button
            @click="cancelApproveProspect"
            class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            @click="confirmApproveProspect"
            :disabled="approvingProspect"
            class="px-4 py-2 text-sm font-medium text-white bg-green-600 rounded-md hover:bg-green-700 disabled:opacity-50"
          >
            {{
              approvingProspect ? t('common.processing', 'Processing...') : t('prospects.approve')
            }}
          </button>
        </div>
      </div>
    </div>

    <!-- Approval Success Modal with Inline PDF Preview -->
    <div
      v-if="showApprovalSuccess"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      role="dialog"
      aria-modal="true"
      :aria-label="
        documentModalContext === 'lease_created'
          ? t('prospects.leaseCreatedSuccess.title', 'Lease Created')
          : t('prospects.approvalSuccess.title', 'Prospect Approved')
      "
      @click.self="closeApprovalSuccess"
    >
      <div
        class="relative bg-white rounded-lg shadow-xl w-full max-w-4xl mx-4 flex flex-col"
        style="height: 90vh"
      >
        <!-- Header -->
        <div
          class="flex items-center justify-between border-b border-gray-200 px-5 py-3 flex-shrink-0"
        >
          <div class="flex items-center gap-3">
            <div class="flex h-8 w-8 items-center justify-center rounded-full bg-green-100">
              <svg
                class="h-4 w-4 text-green-600"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                aria-hidden="true"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M5 13l4 4L19 7"
                />
              </svg>
            </div>
            <div>
              <h3 class="text-lg font-semibold text-gray-900">
                {{
                  documentModalContext === 'lease_created'
                    ? t('prospects.leaseCreatedSuccess.title', 'Lease Created')
                    : t('prospects.approvalSuccess.title', 'Prospect Approved')
                }}
              </h3>
              <p v-if="generatedDocuments.length" class="text-sm text-gray-500">
                {{ generatedDocuments[0].document_number || generatedDocuments[0].name }}
              </p>
            </div>
          </div>
          <div class="flex items-center gap-2">
            <a
              v-if="documentPreviewUrl"
              :href="documentPreviewUrl"
              target="_blank"
              class="rounded p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700"
              :title="t('documents.workflowOutputs.download', 'Download')"
            >
              <svg
                class="h-5 w-5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                aria-hidden="true"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
                />
              </svg>
            </a>
            <button
              @click="closeApprovalSuccess"
              class="rounded p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700"
              :aria-label="t('common.close', 'Close')"
            >
              <svg
                class="h-5 w-5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                aria-hidden="true"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M6 18L18 6M6 6l12 12"
                />
              </svg>
            </button>
          </div>
        </div>

        <!-- Content -->
        <div class="flex-1 overflow-hidden bg-gray-50 relative">
          <!-- Generating spinner (before generator has resolved either way) -->
          <div v-if="generatingDocument" class="flex h-full items-center justify-center">
            <div class="text-center">
              <div
                class="mx-auto mb-3 h-10 w-10 animate-spin rounded-full border-2 border-gray-300 border-t-green-600"
              ></div>
              <p class="text-sm text-gray-600">
                {{
                  documentModalContext === 'lease_created'
                    ? t('prospects.leaseCreatedSuccess.generating', 'Generating first invoice...')
                    : t('prospects.approvalSuccess.generating', 'Generating proforma invoice...')
                }}
              </p>
            </div>
          </div>

          <!-- Terminal state: generator returned no document. Most common reason:
               the workflow stage has no enabled document_outputs OR the
               referenced template hasn't been uploaded for this tenant yet. -->
          <div
            v-else-if="generatedDocuments.length === 0"
            class="flex h-full items-center justify-center px-6"
          >
            <div class="text-center max-w-md">
              <div
                class="mx-auto mb-3 flex h-10 w-10 items-center justify-center rounded-full bg-amber-50"
              >
                <svg
                  class="h-5 w-5 text-amber-600"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                  aria-hidden="true"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M12 9v2m0 4h.01M5 19h14a2 2 0 001.84-2.75L13.74 4a2 2 0 00-3.48 0l-7.1 12.25A2 2 0 005 19z"
                  />
                </svg>
              </div>
              <p class="text-sm font-medium text-gray-900">
                {{
                  documentModalContext === 'lease_created'
                    ? t(
                        'prospects.leaseCreatedSuccess.noDocument.title',
                        'No invoice was generated',
                      )
                    : t('prospects.approvalSuccess.noDocument.title', 'No proforma was generated')
                }}
              </p>
              <p class="mt-2 text-sm text-gray-600">
                {{
                  documentModalContext === 'lease_created'
                    ? t(
                        'prospects.leaseCreatedSuccess.noDocument.body',
                        'Upload a template for this document type in Documents → Templates, or enable the workflow output, to auto-generate one.',
                      )
                    : t(
                        'prospects.approvalSuccess.noDocument.body',
                        'Upload a template for this document type in Documents → Templates, or enable the workflow output, to auto-generate one on the next approval.',
                      )
                }}
              </p>
            </div>
          </div>

          <!-- PDF Preview via iframe -->
          <iframe
            v-else-if="documentPreviewUrl"
            :src="documentPreviewUrl"
            class="absolute inset-0 h-full w-full border-0"
            :title="generatedDocuments[0]?.document_number || 'Document'"
          />

          <!-- Fallback: document arrived but no preview URL yet -->
          <div v-else class="flex h-full items-center justify-center">
            <div class="text-center">
              <p class="text-sm text-gray-600">
                {{
                  t(
                    'prospects.approvalSuccess.documentsGenerated',
                    'The following documents were generated:',
                  )
                }}
              </p>
              <p class="mt-2 text-lg font-medium text-gray-900">
                {{ generatedDocuments[0]?.document_number }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { withSalutation } from '@/utils/salutation'
import { useProspects } from '@/composables/useProspects'
import { useWorkflow } from '@/composables/useWorkflow'
import { subscribe } from '@/services/websocket.service'
import ApplicationSubmissionModal from '../components/ApplicationSubmissionModal.vue'
import PropertySelectorModal from '@/shared/components/PropertySelectorModal.vue'
import type { SelectedProperty } from '@/shared/components/PropertySelectorModal.vue'
import VettingStatusModal from '../components/VettingStatusModal.vue'
import RejectProspectModal from '../components/RejectProspectModal.vue'
import StartVettingModal from '../components/StartVettingModal.vue'
import ConvertToRenterModal from '../components/ConvertToRenterModal.vue'
import RecordPaymentModal from '@/features/leases/components/RecordPaymentModal.vue'
import CreateLeaseForm from '@/features/leases/components/CreateLeaseForm.vue'
import type { CreateLeaseRequest } from '@/types/lease'
import { paymentApi } from '@/features/renters/services/paymentApi'
import EntityDocumentBrowser from '@/features/documents/components/EntityDocumentBrowser.vue'
import CreateEventModal from '@/features/calendar/components/CreateEventModal.vue'
import { propertyApi } from '@/services/propertyApi'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate, formatDateTime as _formatDateTime } from '@/utils/date'
import type { RentPayment } from '@/types/payments'
import { useToast } from '@/composables/useToast'
import { apiErrorMessage } from '@/utils/apiErrorMessage'

const { t, locale } = useI18n()
const toast = useToast()
const route = useRoute()
const router = useRouter()

const prospectId = computed(() => route.params.id as string)

const {
  currentProspect,
  loading,
  error,
  fetchProspect,
  updateProspect,
  approveProspect,
  startVetting,
  convertToRenter,
} = useProspects()

const { canPerformAction, availableActions, loadTransitions, executeTransition, isTerminal } =
  useWorkflow('prospect_to_renter')

const showApplicationModal = ref(false)
const showVettingStatus = ref(false)
const showRejectModal = ref(false)
const showStartVettingModal = ref(false)
const showConvertModal = ref(false)
const showVisitPropertySelector = ref(false)
const showPaymentModal = ref(false)
const showVisitScheduleModal = ref(false)
// Create-lease form: runs the proforma lifecycle for this prospect and then triggers the
// prospect's create_lease transition. Pre-filled with the prospect + its first interested property.
const showLeaseWizard = ref(false)
const prospectPropertyId = computed<string>(
  () => currentProspect.value?.interested_properties?.[0] || '',
)
const pendingVisitProperties = ref<SelectedProperty[]>([])
const visitEventInitialTitle = ref('')
const visitEventInitialLocation = ref('')

// The issued first invoice, loaded as a settleable payment row (carries
// invoice_id) when the payment modal opens — so RecordPaymentModal settles it via
// invoice-settlement (client_id = the lease's renter) instead of the deprecated
// rent_payments path. Mirrors LeaseDetailView's record-payment flow.
const invoicePayment = ref<RentPayment | null>(null)
// client_id for invoice-settlement is the renter profile id, created on the
// prospect at create_lease.
const clientId = computed<string>(
  () => (currentProspect.value as { renter_profile_id?: string } | null)?.renter_profile_id || '',
)

async function loadInvoicePayment() {
  const leaseId = currentProspect.value?.lease_id
  if (!leaseId) {
    invoicePayment.value = null
    return
  }
  try {
    // Source the obligation from the lease-scoped endpoint, which surfaces the
    // issued first invoice (invoice_id + amount_due = the invoice total). The old
    // rent-payments projection is empty in invoice-first mode, so it silently fell
    // back to the budget — a wrong amount, and no invoice link to settle.
    const rows = await paymentApi.getLeaseObligations(leaseId)
    invoicePayment.value =
      rows.find(
        (p) => p.invoice_id && ['overdue', 'pending', 'partial', 'sent'].includes(String(p.status)),
      ) ||
      rows.find((p) => p.invoice_id) ||
      null
  } catch {
    invoicePayment.value = null
  }
}

async function openPaymentModal() {
  await loadInvoicePayment()
  showPaymentModal.value = true
}

// Fallback prefill when no issued first invoice is found (e.g. flag off /
// schedule-mode): an ad-hoc row keyed off the budget. Used only if
// invoicePayment is null.
const prefilledPayment = computed<RentPayment | null>(() => {
  const budget = currentProspect.value?.budget_range?.max
  if (!budget?.amount || budget.amount <= 0) return null

  const cur = budget.currency || getDefaultCurrency()
  return {
    id: '', // Empty ID → modal creates a new payment (ad-hoc mode)
    lease_id: currentProspect.value?.lease_id || '',
    due_date: new Date().toISOString(),
    amount_due: { amount: budget.amount, currency: cur },
    amount_paid: { amount: 0, currency: cur },
    late_fee_applied: false,
    late_fee_amount: { amount: 0, currency: cur },
    status: 'pending',
  } as RentPayment
})

// Workflow-driven computed properties for action button visibility
const canScheduleVisit = computed(() => canPerformAction('schedule_visit'))
const canSubmitApplication = computed(() => canPerformAction('submit_application'))
const canStartVetting = computed(() => canPerformAction('start_vetting'))
const canApprove = computed(() => {
  const status = currentProspect.value?.status || ''
  // Never show approve for already-approved or post-approval statuses
  if (
    [
      'approved',
      'lease_created',
      'payment_received',
      'pre_delivery',
      'delivering',
      'keys_handed_over',
      'renter',
      'rejected',
    ].includes(status)
  )
    return false
  return canPerformAction('approve') || status === 'in_vetting'
})
const canCreateLease = computed(() => canPerformAction('create_lease'))
const canConvertToRenter = computed(() => canPerformAction('convert_to_renter'))
const canRecordPayment = computed(() => canPerformAction('record_payment'))
// Reject is only meaningful before approval — not after
const canReject = computed(() => {
  const status = currentProspect.value?.status || ''
  const postApprovalStatuses = [
    'approved',
    'lease_created',
    'payment_received',
    'pre_delivery',
    'delivering',
    'keys_handed_over',
    'renter',
  ]
  if (postApprovalStatuses.includes(status)) return false
  return canPerformAction('rejected')
})
// Vetting status is only relevant during the vetting phase
const canViewVetting = computed(() =>
  ['applicant', 'in_vetting'].includes(currentProspect.value?.status || ''),
)

// Actions handled by dedicated buttons/modals — don't show as config-driven buttons
const knownActions = [
  'submit_application',
  'start_vetting',
  'approve',
  'convert_to_renter',
  'rejected',
  'closed',
  'reopen',
  // Transitions with dedicated handlers
  'schedule_visit',
  'create_lease',
  'record_payment',
]
const newStageActions = computed(() =>
  availableActions.value.filter((action) => !knownActions.includes(action)),
)

function actionToStage(action: string): string {
  return action.replace(/^advance_to_/, '')
}

function getActionLabel(action: string): string {
  const key = `prospects.actions.${action}`
  const translated = t(key, '')
  if (translated && translated !== key) return translated
  // Fallback: convert snake_case to Title Case
  return action.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())
}

const prospectDocuments = ref<any[]>([])
const propertyDetails = ref<Record<string, any>>({})
const leaseDetails = ref<any>(null)

async function loadPropertyDetails() {
  const props = currentProspect.value?.interested_properties || []
  for (const propId of props) {
    if (propertyDetails.value[propId]) continue // already loaded
    try {
      const prop = await propertyApi.getProperty(propId)
      propertyDetails.value[propId] = prop
    } catch {
      /* ignore — show ID fallback */
    }
  }
}

async function loadLeaseDetails() {
  const leaseId = currentProspect.value?.lease_id
  if (!leaseId) return
  try {
    const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
    const resp = await fetch(`/api/v1/leases/${leaseId}`, {
      headers: { Authorization: `Bearer ${token}`, Accept: 'application/json' },
      credentials: 'include',
    })
    if (resp.ok) {
      const json = await resp.json()
      leaseDetails.value = json?.data?.lease || json?.data || null
    }
  } catch {
    /* ignore */
  }
}

async function loadProspectDocuments() {
  try {
    const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
    const entityRef = `prospect:${prospectId.value}`
    const headers: Record<string, string> = { Accept: 'application/json' }
    if (token) headers['Authorization'] = `Bearer ${token}`
    const resp = await fetch(
      `/api/v1/documents?related_entity=${encodeURIComponent(entityRef)}&limit=20&sort_order=desc`,
      { headers, credentials: 'include' },
    )
    if (resp.ok) {
      const json = await resp.json()
      prospectDocuments.value = json?.data?.items || json?.data?.documents || []
    }
  } catch {
    /* non-critical */
  }
}

async function viewDocument(docId: string) {
  try {
    const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
    const headers: Record<string, string> = { Accept: 'application/json' }
    if (token) headers['Authorization'] = `Bearer ${token}`
    const resp = await fetch(`/api/v1/documents/${docId}/presigned`, {
      headers,
      credentials: 'include',
    })
    if (resp.ok) {
      const json = await resp.json()
      const url = json?.data?.url || json?.data?.presigned_url
      if (url) window.open(url, '_blank')
    }
  } catch {
    /* ignore */
  }
}

function formatDate(dateStr: string | null | undefined): string {
  return formatCalendarDate(dateStr, { locale: locale.value })
}

onMounted(async () => {
  await fetchProspect(prospectId.value)
  await loadTransitions(prospectId.value)
  await loadProspectDocuments()
  await loadPropertyDetails()
  await loadLeaseDetails()
})

function goBack() {
  router.push({ name: 'prospects' })
}

const showApproveModal = ref(false)
const approvingProspect = ref(false)
const approvalNotes = ref('')
const showApprovalSuccess = ref(false)
const generatedDocuments = ref<any[]>([])
const documentPreviewUrl = ref<string | null>(null)
const documentModalContext = ref<'approval' | 'lease_created'>('approval')
// True while waitForDocumentGeneration is pending. Flips to false either when
// a document arrives OR when the 10s polling fallback resolves with [] (no
// template configured / workflow output disabled). Drives the modal's terminal
// "no document configured" state instead of spinning forever.
const generatingDocument = ref(false)

function handleApprove() {
  showApproveModal.value = true
}

async function confirmApproveProspect() {
  approvingProspect.value = true
  try {
    // Subscribe to document.generated events BEFORE triggering approval
    // so we cannot miss the event if generation is fast.
    const docsPromise = waitForDocumentGeneration()

    await approveProspect(prospectId.value)
    showApproveModal.value = false
    approvalNotes.value = ''

    // Show the success modal immediately with a spinner while the document generates
    documentModalContext.value = 'approval'
    generatingDocument.value = true
    showApprovalSuccess.value = true

    // Wait for the WebSocket notification (or timeout after 10s)
    const generatedDocs = await docsPromise
    if (generatedDocs.length > 0) {
      generatedDocuments.value = generatedDocs
      loadDocumentPreview(generatedDocs[0].id)
    }
    // Terminal state — either we have docs or we know the generator produced none
    // (no template / workflow output disabled). Either way the spinner is done.
    generatingDocument.value = false

    await fetchProspect(prospectId.value)
    await loadTransitions(prospectId.value)
    await loadProspectDocuments()
  } catch (e) {
    console.error('Failed to approve prospect:', e)
    showApprovalSuccess.value = false
    generatingDocument.value = false
  } finally {
    approvingProspect.value = false
  }
}

// Subscribe to WebSocket for document.generated events and return a promise
// that resolves when a matching document arrives (or times out after 10s).
function waitForDocumentGeneration(): Promise<any[]> {
  return new Promise((resolve) => {
    const entityRef = `prospect:${prospectId.value}`
    let resolved = false

    // Subscribe to document events via WebSocket.
    // Handler signature: (topic, data, message)
    const unsubscribe = subscribe('document.generated', (_topic: string, data: any) => {
      // Check if this document is for our prospect
      if (data?.related_entity === entityRef || data?.entity_ref === entityRef) {
        if (!resolved) {
          resolved = true
          unsubscribe()
          // Fetch the full document details
          fetchDocumentDetails(data.id || data.document_id)
            .then((doc) => {
              resolve(doc ? [doc] : [data])
            })
            .catch(() => resolve([data]))
        }
      }
    })

    // Timeout after 10 seconds — fall back to querying the documents API directly
    setTimeout(async () => {
      if (!resolved) {
        resolved = true
        unsubscribe()
        try {
          const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
          const headers: Record<string, string> = { Accept: 'application/json' }
          if (token) headers['Authorization'] = `Bearer ${token}`
          const resp = await fetch(
            `/api/v1/documents?related_entity=${encodeURIComponent(entityRef)}&limit=5&sort_order=desc`,
            { headers, credentials: 'include' },
          )
          if (resp.ok) {
            const json = await resp.json()
            const items = json?.data?.items || json?.data?.documents || []
            resolve(items)
          } else {
            resolve([])
          }
        } catch {
          resolve([])
        }
      }
    }, 10000)
  })
}

async function fetchDocumentDetails(docId: string): Promise<any | null> {
  try {
    const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
    const headers: Record<string, string> = { Accept: 'application/json' }
    if (token) headers['Authorization'] = `Bearer ${token}`
    const resp = await fetch(`/api/v1/documents/${docId}`, { headers, credentials: 'include' })
    if (resp.ok) {
      const json = await resp.json()
      return json?.data || null
    }
  } catch {
    /* ignore */
  }
  return null
}

function cancelApproveProspect() {
  showApproveModal.value = false
  approvalNotes.value = ''
}

function closeApprovalSuccess() {
  showApprovalSuccess.value = false
  generatedDocuments.value = []
  documentPreviewUrl.value = null
}

async function loadDocumentPreview(documentId: string) {
  try {
    const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
    const headers: Record<string, string> = { Accept: 'application/json' }
    if (token) headers['Authorization'] = `Bearer ${token}`
    const resp = await fetch(`/api/v1/documents/${documentId}/presigned`, {
      headers,
      credentials: 'include',
    })
    if (resp.ok) {
      const json = await resp.json()
      documentPreviewUrl.value = json?.data?.url || json?.data?.presigned_url || null
    }
  } catch {
    // Non-critical: fallback shown in template
  }
}

async function handleApplicationSubmitted() {
  showApplicationModal.value = false
  await fetchProspect(prospectId.value)
  await loadTransitions(prospectId.value)
}

async function handleRejected() {
  showRejectModal.value = false
  await fetchProspect(prospectId.value)
  await loadTransitions(prospectId.value)
}

async function handleVettingStarted() {
  showStartVettingModal.value = false
  await fetchProspect(prospectId.value)
  await loadTransitions(prospectId.value)
}

async function handleConverted() {
  showConvertModal.value = false
  await fetchProspect(prospectId.value)
  await loadTransitions(prospectId.value)
}

async function handlePaymentRecorded() {
  showPaymentModal.value = false
  // Transition prospect to payment_received after payment is recorded
  try {
    await executeTransition(prospectId.value, 'record_payment')
  } catch {
    // Non-fatal — payment was recorded even if transition fails
  }
  await fetchProspect(prospectId.value)
  await loadTransitions(prospectId.value)
}

async function handleAdvance(action: string) {
  try {
    await executeTransition(prospectId.value, action)
    await fetchProspect(prospectId.value)
    await loadTransitions(prospectId.value)
  } catch (e) {
    // Error is surfaced via useWorkflow's error ref
  }
}

// Open the create-lease form pre-filled from this prospect (party + interested
// property). The operator saves and sends proforma versions; once one is agreed the
// form hands control to onLeaseWizardSubmit, which runs the create_lease transition.
function handleCreateLease() {
  showLeaseWizard.value = true
}

// `payload` is absent when the prospect has a proforma: the backend finalizes the agreed
// draft lease as-is. It is only present for a prospect that never went through a proforma.
async function onLeaseWizardSubmit(payload?: CreateLeaseRequest) {
  showLeaseWizard.value = false
  try {
    // Subscribe to document.generated events BEFORE triggering the transition
    const docsPromise = waitForDocumentGeneration()

    await executeTransition(prospectId.value, 'create_lease', undefined, payload)

    // Show the preview modal immediately with spinner. generatingDocument gates
    // the spinner vs the "no document" message — without it the modal flashes the
    // missing-template message while the first invoice is still being generated.
    documentModalContext.value = 'lease_created'
    showApprovalSuccess.value = true
    generatedDocuments.value = []
    documentPreviewUrl.value = null
    generatingDocument.value = true

    // Wait for the first invoice via WebSocket
    const generatedDocs = await docsPromise
    generatingDocument.value = false
    if (generatedDocs.length > 0) {
      generatedDocuments.value = generatedDocs
      loadDocumentPreview(generatedDocs[0].id)
    }

    await fetchProspect(prospectId.value)
    await loadTransitions(prospectId.value)
    await loadProspectDocuments()
  } catch (e) {
    console.error('Failed to create lease:', e)
    generatingDocument.value = false
    showApprovalSuccess.value = false
    // Surface the error to the user. Maps backend code (e.g.
    // PROPERTY_NO_RENTAL_ENGAGEMENT) to a localized message when known.
    toast.error(
      apiErrorMessage(e, t, 'prospects.errors.createLeaseFailed'),
      t('prospects.errors.createLeaseFailedTitle', 'Could not create lease'),
    )
  }
}

async function handleVisitPropertiesSelected(properties: SelectedProperty[]) {
  showVisitPropertySelector.value = false

  // Save properties first
  try {
    await updateProspect(prospectId.value, {
      interested_properties: properties.map((p) => p.propertyId),
    })
  } catch (e) {
    console.error('Failed to save interested properties:', e)
    toast.error(
      apiErrorMessage(e, t, 'prospects.errors.saveInterestedPropertiesFailed'),
      t('prospects.errors.saveInterestedPropertiesFailedTitle', 'Could not save selection'),
    )
    return
  }

  // Store selected properties for the scheduling step, then open the calendar modal
  pendingVisitProperties.value = properties
  visitEventInitialTitle.value = `Visite: ${properties[0]?.propertyTitle || ''} - ${currentProspect.value?.first_name} ${currentProspect.value?.last_name}`
  visitEventInitialLocation.value = properties[0]?.propertyTitle || ''
  showVisitScheduleModal.value = true
}

async function handleVisitEventCreated() {
  showVisitScheduleModal.value = false

  // Now complete the transition to visiting status
  try {
    await executeTransition(prospectId.value, 'schedule_visit')
    await fetchProspect(prospectId.value)
    await loadPropertyDetails()
    await loadTransitions(prospectId.value)
  } catch (e) {
    console.error('Failed to transition to visiting:', e)
  }
}

function formatCurrency(amount: number) {
  return formatMoney(amount, getDefaultCurrency())
}

const formatDateTime = (date: string | null | undefined) => _formatDateTime(date, locale.value)

const reversedStatusHistory = computed(() => {
  if (!currentProspect.value?.status_history) return []
  return [...currentProspect.value.status_history].reverse()
})

function timelineDotClass(status: string): string {
  const colors: Record<string, string> = {
    prospect: 'bg-blue-500',
    visiting: 'bg-indigo-500',
    applicant: 'bg-amber-500',
    in_vetting: 'bg-purple-500',
    approved: 'bg-green-500',
    lease_created: 'bg-teal-500',
    payment_received: 'bg-cyan-500',
    pre_delivery: 'bg-orange-500',
    delivering: 'bg-lime-500',
    keys_handed_over: 'bg-emerald-500',
    renter: 'bg-green-600',
    rejected: 'bg-red-500',
    closed: 'bg-gray-500',
  }
  return colors[status] || 'bg-gray-400'
}

function statusBadgeClass(status: string): string {
  const classes: Record<string, string> = {
    prospect: 'bg-blue-100 text-blue-800',
    visiting: 'bg-indigo-100 text-indigo-800',
    applicant: 'bg-amber-100 text-amber-800',
    in_vetting: 'bg-purple-100 text-purple-800',
    approved: 'bg-green-100 text-green-800',
    lease_created: 'bg-teal-100 text-teal-800',
    payment_received: 'bg-cyan-100 text-cyan-800',
    pre_delivery: 'bg-orange-100 text-orange-800',
    delivering: 'bg-lime-100 text-lime-800',
    keys_handed_over: 'bg-emerald-100 text-emerald-800',
    renter: 'bg-green-200 text-green-900',
    rejected: 'bg-red-100 text-red-800',
    closed: 'bg-gray-100 text-gray-800',
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function formatBudget(range: any): string {
  if (!range?.min?.amount && !range?.max?.amount) return '-'
  const min = range.min?.amount ? formatMoney(range.min.amount, range.min.currency) : ''
  const max = range.max?.amount ? formatMoney(range.max.amount, range.max.currency) : ''
  if (min && max) return `${min} - ${max}`
  return min || max
}
</script>
