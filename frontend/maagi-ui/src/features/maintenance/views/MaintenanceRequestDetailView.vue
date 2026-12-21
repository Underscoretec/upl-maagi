<template>
  <div class="maintenance-request-detail min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="py-4">
          <div class="flex items-center">
            <button
              @click="goBack"
              class="mr-4 p-2 rounded-md text-gray-500 hover:text-gray-700 hover:bg-gray-100"
            >
              <ArrowLeftIcon class="h-5 w-5" />
            </button>
            <div class="flex-1">
              <div class="flex items-center">
                <h1 class="text-2xl font-bold text-gray-900">
                  {{ selectedRequest?.title || $t('maintenance.agency.detail.title') }}
                </h1>
                <span
                  v-if="selectedRequest"
                  class="ml-4 inline-flex items-center px-3 py-1 rounded-full text-sm font-medium"
                  :class="getStatusClass(selectedRequest.status)"
                >
                  {{ $t(`maintenance.agency.status.${selectedRequest.status}`) }}
                </span>
                <span
                  v-if="selectedRequest?.priority === 'urgent'"
                  class="ml-2 inline-flex items-center px-2 py-1 rounded-full text-xs font-bold bg-red-600 text-white"
                >
                  {{ $t('maintenance.agency.urgency.emergency') }}
                </span>
              </div>
              <p v-if="selectedRequest" class="mt-1 text-sm text-gray-500">
                {{ selectedRequest.propertyName }}<template v-if="unitNumber"> &mdash; {{ $t('maintenance.agency.create.unitLabel') }} {{ unitNumber }}</template> &bull;
                {{ $t('maintenance.agency.detail.fields.requestId') }}: {{ selectedRequest.id.slice(0, 8) }}
              </p>
            </div>

            <!-- Action Buttons -->
            <div v-if="selectedRequest" class="flex items-center gap-2 flex-wrap">
              <!-- New Transition Actions -->
              <button
                v-if="canStartReview"
                @click="openStatusTransitionModal('start_review')"
                class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                <ClipboardDocumentCheckIcon class="h-4 w-4 mr-1.5" />
                {{ $t('maintenance.agency.actions.startReview') }}
              </button>
              <button
                v-if="canStartAssessment"
                @click="openStatusTransitionModal('start_assessment')"
                class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
              >
                <ClipboardDocumentCheckIcon class="h-4 w-4 mr-1.5" />
                {{ $t('maintenance.agency.actions.startAssessment') }}
              </button>

              <!-- Existing Actions -->
              <button
                v-if="canApprove"
                @click="showApproveModal = true"
                class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-green-600 hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500"
              >
                <CheckIcon class="h-4 w-4 mr-1.5" />
                {{ $t('maintenance.agency.actions.approve') }}
              </button>
              <button
                v-if="canReject"
                @click="showRejectModal = true"
                class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-red-600 hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500"
              >
                <XMarkIcon class="h-4 w-4 mr-1.5" />
                {{ $t('maintenance.agency.actions.reject') }}
              </button>
              <button
                v-if="canAssign"
                @click="openAssignModal"
                class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-purple-600 hover:bg-purple-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-purple-500"
              >
                <UserPlusIcon class="h-4 w-4 mr-1.5" />
                {{ $t('maintenance.agency.actions.assign') }}
              </button>

              <!-- More New Transition Actions -->
              <button
                v-if="canStartWork"
                @click="openStatusTransitionModal('start_work')"
                class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-yellow-600 hover:bg-yellow-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-yellow-500"
              >
                <WrenchIcon class="h-4 w-4 mr-1.5" />
                {{ $t('maintenance.agency.actions.startWork') }}
              </button>
              <button
                v-if="canPutOnHold"
                @click="showOnHoldModal = true"
                class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-amber-600 hover:bg-amber-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-amber-500"
              >
                <PauseIcon class="h-4 w-4 mr-1.5" />
                {{ $t('maintenance.agency.actions.putOnHold') }}
              </button>
              <button
                v-if="canResume"
                @click="openStatusTransitionModal('resume')"
                class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-green-600 hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500"
              >
                <PlayIcon class="h-4 w-4 mr-1.5" />
                {{ $t('maintenance.agency.actions.resume') }}
              </button>
              <button
                v-if="canRequireFollowUp"
                @click="showFollowUpModal = true"
                class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-orange-600 hover:bg-orange-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-orange-500"
              >
                <ArrowLeftIcon class="h-4 w-4 mr-1.5" />
                {{ $t('maintenance.agency.actions.requireFollowUp') }}
              </button>
              <button
                v-if="canComplete"
                @click="showCompleteModal = true"
                class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                <CheckCircleIcon class="h-4 w-4 mr-1.5" />
                {{ $t('maintenance.agency.actions.complete') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <!-- Loading State -->
      <div v-if="loading && !selectedRequest" class="flex items-center justify-center py-12">
        <div class="flex items-center space-x-2">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600"></div>
          <span class="text-gray-600">{{ $t('common.loading') }}</span>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-md p-4">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">{{ $t('errors.loadingError') }}</h3>
            <p class="mt-1 text-sm text-red-700">{{ error.message }}</p>
            <button
              @click="loadRequest"
              class="mt-3 text-sm text-red-700 hover:text-red-900 underline"
            >
              {{ $t('actions.retry') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Request Details -->
      <div v-else-if="selectedRequest" class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Main Info (2 columns) -->
        <div class="lg:col-span-2 space-y-6">
          <!-- Request Information -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-5 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ $t('maintenance.agency.detail.sections.requestInfo') }}
              </h3>
            </div>
            <div class="px-5 py-4 space-y-4">
              <div>
                <label class="block text-sm font-medium text-gray-500">{{ $t('maintenance.description') }}</label>
                <p class="mt-1 text-sm text-gray-900">{{ selectedRequest.description }}</p>
              </div>
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-gray-500">{{ $t('maintenance.category') }}</label>
                  <p class="mt-1 text-sm text-gray-900 capitalize">{{ $t(`maintenance.${selectedRequest.category}`) }}</p>
                </div>
                <div>
                  <label class="block text-sm font-medium text-gray-500">{{ $t('maintenance.priority') }}</label>
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium mt-1"
                    :class="getPriorityClass(selectedRequest.priority)"
                  >
                    {{ $t(`maintenance.${selectedRequest.priority}`) }}
                  </span>
                </div>
                <div>
                  <label class="block text-sm font-medium text-gray-500">{{ $t('maintenance.location') }}</label>
                  <p class="mt-1 text-sm text-gray-900">{{ selectedRequest.location }}</p>
                </div>
                <div v-if="selectedRequest.preferredDate">
                  <label class="block text-sm font-medium text-gray-500">{{ $t('maintenance.agency.create.preferredDate') }}</label>
                  <p class="mt-1 text-sm text-gray-900">{{ formatDate(selectedRequest.preferredDate) }}</p>
                </div>
                <div v-else-if="selectedRequest.requestedAt">
                  <label class="block text-sm font-medium text-gray-500">{{ $t('maintenance.agency.detail.fields.requestedDate') }}</label>
                  <p class="mt-1 text-sm text-gray-900">{{ formatDate(selectedRequest.requestedAt) }}</p>
                </div>
              </div>
              <div v-if="selectedRequest.estimatedCost" class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-gray-500">{{ $t('maintenance.agency.detail.fields.estimatedCost') }}</label>
                  <p class="mt-1 text-sm text-gray-900">${{ selectedRequest.estimatedCost.toFixed(2) }}</p>
                </div>
                <div v-if="selectedRequest.actualCost">
                  <label class="block text-sm font-medium text-gray-500">{{ $t('maintenance.agency.detail.fields.actualCost') }}</label>
                  <p class="mt-1 text-sm text-gray-900">${{ selectedRequest.actualCost.toFixed(2) }}</p>
                </div>
              </div>
            </div>
          </div>

          <!--
            Phase 4 — Linked Expense Card
            When this maintenance request is completed with an actual cost, the backend
            automatically creates a pending-approval Expense via the
            WorkOrderCompletedExpenseHandler (maintenance.workorder.completed →
            financial.expenses). This card surfaces that link so finance staff can
            navigate directly to the expense for review/approval.

            TODO(Phase 11): replace the stub below with a real API call to
            GET /api/v1/expenses?source_type=work_order&source_id={workOrderID}
            once ExpenseFilter.SourceID and the corresponding query-param binding are
            added to the backend expense handler. For now FinancialFilters does not
            expose source_id, so we show contextual guidance instead of a live link.
          -->
          <div
            v-if="selectedRequest && selectedRequest.status === 'completed'"
            class="bg-white shadow rounded-lg"
          >
            <div class="px-5 py-4 border-b border-gray-200 flex items-center justify-between">
              <h3 class="text-lg font-medium text-gray-900">
                {{ $t('maintenance.agency.detail.sections.linkedExpense', 'Linked Expense') }}
              </h3>
              <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                {{ $t('maintenance.agency.detail.expense.autoCreated', 'Auto-created') }}
              </span>
            </div>
            <div class="px-5 py-4">
              <!-- Has actual cost → expense was (or will be) auto-created -->
              <div v-if="selectedRequest.actualCost">
                <p class="text-sm text-gray-600">
                  {{ $t(
                    'maintenance.agency.detail.expense.pendingApprovalHint',
                    'An expense has been automatically created for this work order and is awaiting finance team approval.'
                  ) }}
                </p>
                <!-- Navigation hint: direct link available once Phase 11 adds source_id filter -->
                <div class="mt-3 flex items-center gap-3">
                  <router-link
                    to="/expenses"
                    class="inline-flex items-center text-sm font-medium text-blue-600 hover:text-blue-800"
                  >
                    {{ $t('maintenance.agency.detail.expense.viewExpenses', 'View all expenses') }}
                    <svg class="ml-1 h-4 w-4" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5 21 12m0 0-7.5 7.5M21 12H3" />
                    </svg>
                  </router-link>
                  <span class="text-xs text-gray-400">
                    {{ $t('maintenance.agency.detail.expense.filterHint', '(filter by source: work order)') }}
                  </span>
                </div>
              </div>
              <!-- No actual cost → expense will not be created -->
              <div v-else>
                <p class="text-sm text-gray-400 italic">
                  {{ $t(
                    'maintenance.agency.detail.expense.noCostHint',
                    'No actual cost was recorded for this work order — no expense was auto-created.'
                  ) }}
                </p>
              </div>
            </div>
          </div>

          <!-- Hint shown when work order is still in progress -->
          <div
            v-else-if="selectedRequest && selectedRequest.status !== 'completed' && selectedRequest.status !== 'cancelled'"
            class="bg-white shadow rounded-lg border border-dashed border-gray-200"
          >
            <div class="px-5 py-4">
              <p class="text-sm text-gray-400 italic">
                {{ $t(
                  'maintenance.agency.detail.expense.pendingCompletionHint',
                  'An expense will be automatically created once this work order is marked complete with an actual cost.'
                ) }}
              </p>
            </div>
          </div>

          <!-- Property / Lease / Renter Info -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-5 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ $t('maintenance.agency.detail.sections.propertyInfo') }}
              </h3>
            </div>
            <div class="px-5 py-4">
              <!-- Vertical timeline layout with consistent icon sizing -->
              <div class="relative">
                <!-- Vertical connector line spanning all 3 items -->
                <div class="absolute left-[1.125rem] top-10 bottom-4 w-0.5 bg-gray-200"></div>

                <!-- 1. Property & Unit -->
                <router-link
                  :to="propertyDetails ? `/properties/${propertyDetails.id}` : '#'"
                  class="flex items-start gap-3 group relative"
                  :class="propertyDetails ? 'cursor-pointer' : 'pointer-events-none'"
                >
                  <div class="flex-shrink-0 h-9 w-9 bg-gray-100 rounded-full flex items-center justify-center z-10 group-hover:bg-gray-200 transition-colors">
                    <BuildingOfficeIcon class="h-5 w-5 text-gray-600" />
                  </div>
                  <div class="flex-1 min-w-0 pb-1">
                    <div class="flex items-center gap-2 flex-wrap">
                      <h4 class="text-sm font-semibold text-gray-900 group-hover:text-blue-600 transition-colors">
                        {{ propertyDetails?.title || selectedRequest.propertyName }}
                      </h4>
                      <span
                        v-if="propertyDetails?.propertyCode"
                        class="inline-flex items-center px-2 py-0.5 rounded text-xs font-mono font-medium bg-blue-50 text-blue-700"
                      >
                        # {{ propertyDetails.propertyCode }}
                      </span>
                    </div>
                    <div class="mt-0.5 flex items-center text-xs text-gray-500">
                      <MapPinIcon class="h-3.5 w-3.5 mr-1 flex-shrink-0" />
                      {{ propertyAddress }}
                    </div>
                    <div class="mt-1.5 flex items-center gap-2 flex-wrap">
                      <span
                        v-if="propertyDetails?.type"
                        class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-700 capitalize"
                      >
                        {{ propertyTypeLabel }}
                      </span>
                      <span
                        v-if="propertyDetails?.status"
                        class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                        :class="propertyStatusClass"
                      >
                        {{ propertyStatusLabel }}
                      </span>
                    </div>
                    <!-- Property details row -->
                    <div class="grid grid-cols-2 sm:grid-cols-3 gap-x-4 gap-y-2 mt-2">
                      <div v-if="unitNumber || propertyUnits.length > 0">
                        <label class="block text-xs font-medium text-gray-500 uppercase">{{ $t('maintenance.agency.create.unitLabel') }}</label>
                        <!-- Read-only mode -->
                        <div v-if="!isEditingUnit" class="mt-0.5 flex items-center gap-1">
                          <p class="text-sm font-medium text-gray-900">{{ unitNumber || '—' }}</p>
                          <button
                            v-if="propertyUnits.length > 0"
                            @click.prevent.stop="startEditingUnit"
                            class="p-0.5 text-gray-400 hover:text-blue-600 rounded"
                          >
                            <PencilSquareIcon class="h-3.5 w-3.5" />
                          </button>
                        </div>
                        <!-- Edit mode -->
                        <div v-else class="mt-0.5 flex items-center gap-1" @click.prevent.stop>
                          <select
                            v-model="selectedUnitId"
                            class="block w-auto text-sm border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500"
                          >
                            <option :value="null">— {{ t('common.general.none') }} —</option>
                            <option
                              v-for="unit in sortedPropertyUnits"
                              :key="unit.id"
                              :value="unit.id"
                            >
                              {{ unit.unitNumber }}{{ unit.id === leaseResolvedUnitId ? ` (${t('common.general.suggested')})` : '' }}
                            </option>
                          </select>
                          <button @click.prevent.stop="saveUnit" :disabled="unitSaving" class="p-1 text-green-600 hover:text-green-800 disabled:opacity-50">
                            <CheckIcon class="h-4 w-4" />
                          </button>
                          <button @click.prevent.stop="cancelEditingUnit" class="p-1 text-gray-400 hover:text-gray-600">
                            <XMarkIcon class="h-4 w-4" />
                          </button>
                        </div>
                        <!-- Lease suggestion hint -->
                        <p
                          v-if="!isEditingUnit && !unitNumber && leaseResolvedUnitId"
                          class="mt-0.5 text-xs text-amber-600 cursor-pointer hover:underline"
                          @click.prevent.stop="startEditingUnit"
                        >
                          {{ t('maintenance.agency.detail.suggestedUnit') }}
                        </p>
                      </div>
                      <div v-if="propertyDetails?.ownerName">
                        <label class="block text-xs font-medium text-gray-500 uppercase">{{ $t('property.owner') || 'Owner' }}</label>
                        <p class="mt-0.5 text-sm text-gray-900">{{ titledName(propertyDetails.ownerName, propertyDetails.ownerSalutation, t) }}</p>
                      </div>
                      <div v-if="propertyDetails && (propertyDetails.bedrooms > 0 || propertyDetails.bathrooms > 0)">
                        <label class="block text-xs font-medium text-gray-500 uppercase">{{ $t('property.rooms') || 'Rooms' }}</label>
                        <p class="mt-0.5 text-sm text-gray-900">
                          {{ propertyDetails.bedrooms }}br &bull; {{ propertyDetails.bathrooms }}ba
                        </p>
                      </div>
                      <div v-if="propertyDetails?.area && propertyDetails.area > 0">
                        <label class="block text-xs font-medium text-gray-500 uppercase">{{ $t('property.area') || 'Area' }}</label>
                        <p class="mt-0.5 text-sm text-gray-900">{{ propertyDetails.area }} m²</p>
                      </div>
                    </div>
                  </div>
                </router-link>

                <!-- Spacer -->
                <div class="h-3"></div>

                <!-- 2. Lease -->
                <router-link
                  v-if="leaseDetails"
                  :to="`/leasing/leases/${leaseDetails.id}`"
                  class="flex items-start gap-3 group relative cursor-pointer"
                >
                  <div class="flex-shrink-0 h-9 w-9 bg-indigo-100 rounded-full flex items-center justify-center z-10 group-hover:bg-indigo-200 transition-colors">
                    <DocumentTextIcon class="h-5 w-5 text-indigo-600" />
                  </div>
                  <div class="flex-1 min-w-0 pb-1">
                    <div class="flex items-center gap-2 flex-wrap">
                      <p class="text-sm font-medium text-gray-900 group-hover:text-blue-600 transition-colors">
                        {{ leaseDetails.leaseNumber || leaseDetails.id.slice(0, 8) }}
                      </p>
                      <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-700">
                        {{ $t('common.active') }}
                      </span>
                    </div>
                    <div class="mt-0.5 text-xs text-gray-500">
                      <span v-if="leaseDetails.startDate">
                        {{ formatShortDate(leaseDetails.startDate) }} — {{ formatShortDate(leaseDetails.endDate) }}
                      </span>
                    </div>
                  </div>
                </router-link>
                <div v-else class="flex items-start gap-3 relative">
                  <div class="flex-shrink-0 h-9 w-9 bg-gray-100 rounded-full flex items-center justify-center z-10">
                    <DocumentTextIcon class="h-5 w-5 text-gray-400" />
                  </div>
                  <p class="text-sm text-gray-400 pt-2">{{ contextLoading ? ($t('common.loading')) : 'No active lease found' }}</p>
                </div>

                <!-- Spacer -->
                <div class="h-3"></div>

                <!-- 3. Renter -->
                <router-link
                  v-if="selectedRequest.tenantName && leaseDetails?.renterId"
                  :to="`/leasing/renters/${leaseDetails.renterId}`"
                  class="flex items-start gap-3 group relative cursor-pointer"
                >
                  <div class="flex-shrink-0 h-9 w-9 bg-blue-100 rounded-full flex items-center justify-center z-10 group-hover:bg-blue-200 transition-colors">
                    <UserIcon class="h-5 w-5 text-blue-600" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <div class="flex items-center gap-2 flex-wrap">
                      <p class="text-sm font-medium text-gray-900 group-hover:text-blue-600 transition-colors">{{ titledName(selectedRequest.tenantName, selectedRequest.tenantSalutation, t) }}</p>
                      <span
                        v-if="renterCode"
                        class="inline-flex items-center px-2 py-0.5 rounded text-xs font-mono font-medium bg-gray-100 text-gray-600"
                      >
                        {{ renterCode }}
                      </span>
                    </div>
                    <div class="flex items-center gap-3 text-xs text-gray-500 mt-0.5">
                      <span v-if="selectedRequest.tenantEmail">{{ selectedRequest.tenantEmail }}</span>
                      <span v-if="selectedRequest.tenantPhone">{{ selectedRequest.tenantPhone }}</span>
                    </div>
                  </div>
                </router-link>
                <div v-else-if="selectedRequest.tenantName" class="flex items-start gap-3 relative">
                  <div class="flex-shrink-0 h-9 w-9 bg-blue-100 rounded-full flex items-center justify-center z-10">
                    <UserIcon class="h-5 w-5 text-blue-600" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <div class="flex items-center gap-2 flex-wrap">
                      <p class="text-sm font-medium text-gray-900">{{ titledName(selectedRequest.tenantName, selectedRequest.tenantSalutation, t) }}</p>
                      <span
                        v-if="renterCode"
                        class="inline-flex items-center px-2 py-0.5 rounded text-xs font-mono font-medium bg-gray-100 text-gray-600"
                      >
                        {{ renterCode }}
                      </span>
                    </div>
                    <div class="flex items-center gap-3 text-xs text-gray-500 mt-0.5">
                      <span v-if="selectedRequest.tenantEmail">{{ selectedRequest.tenantEmail }}</span>
                      <span v-if="selectedRequest.tenantPhone">{{ selectedRequest.tenantPhone }}</span>
                    </div>
                  </div>
                </div>
                <div v-else class="flex items-start gap-3 relative">
                  <div class="flex-shrink-0 h-9 w-9 bg-gray-100 rounded-full flex items-center justify-center z-10">
                    <UserIcon class="h-5 w-5 text-gray-400" />
                  </div>
                  <p class="text-sm text-gray-400 pt-2">No renter information</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Assignment Info -->
          <div v-if="selectedRequest.assignedContractorId" class="bg-white shadow rounded-lg">
            <div class="px-5 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ $t('maintenance.agency.detail.sections.assignment') }}
              </h3>
            </div>
            <div class="px-5 py-4">
              <div class="flex items-center">
                <div class="flex-shrink-0 h-10 w-10 bg-purple-100 rounded-full flex items-center justify-center">
                  <UserIcon class="h-6 w-6 text-purple-600" />
                </div>
                <div class="ml-4">
                  <p class="text-sm font-medium text-gray-900">{{ selectedRequest.assignedContractorName }}</p>
                  <p class="text-xs text-gray-500">{{ $t('maintenance.contractor') }}</p>
                </div>
                <div class="ml-auto">
                  <button
                    @click="openAssignModal"
                    class="text-sm text-purple-600 hover:text-purple-800"
                  >
                    {{ $t('maintenance.agency.actions.reassign') }}
                  </button>
                </div>
              </div>
              <div v-if="selectedRequest.scheduledDate" class="mt-4">
                <label class="block text-sm font-medium text-gray-500">{{ $t('maintenance.scheduledDate') }}</label>
                <p class="mt-1 text-sm text-gray-900">{{ formatDate(selectedRequest.scheduledDate) }}</p>
              </div>
            </div>
          </div>

          <!-- Attachments Section -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-5 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('maintenance.agency.detail.attachments', 'Attachments') }}
              </h3>
            </div>
            <div class="px-5 py-4">
              <EntityDocumentBrowser
                ref="attachmentBrowserRef"
                entity-type="maintenance_request"
                :entity-id="selectedRequest?.id"
                :title="t('maintenance.agency.detail.attachments', 'Attachments')"
                :show-delete="true"
                :empty-message="t('maintenance.agency.detail.noAttachments', 'No attachments')"
              />

              <!-- Add Attachments -->
              <div class="mt-4 border-t border-gray-100 pt-4">
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('maintenance.agency.detail.addAttachment', 'Add Attachment') }}
                </label>
                <input
                  type="file"
                  multiple
                  accept="image/*,.pdf"
                  class="block w-full text-sm text-gray-500 file:mr-4 file:py-2 file:px-4 file:rounded-md file:border-0 file:text-sm file:font-semibold file:bg-blue-50 file:text-blue-700 hover:file:bg-blue-100"
                  @change="handleAttachmentUpload"
                />
              </div>
            </div>
          </div>
        </div>

        <!-- Sidebar (1 column) -->
        <div class="space-y-6">
          <!-- Status Timeline -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-5 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ $t('maintenance.agency.detail.sections.timeline') }}
              </h3>
            </div>
            <div class="px-5 py-4">
              <div class="flow-root">
                <ul class="-mb-8">
                  <li v-for="(event, index) in statusTimeline" :key="index">
                    <div class="relative pb-8">
                      <span
                        v-if="index !== statusTimeline.length - 1"
                        class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-gray-200"
                      ></span>
                      <div class="relative flex space-x-3">
                        <div>
                          <span
                            class="h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-white"
                            :class="event.iconClass"
                          >
                            <component :is="event.icon" class="h-4 w-4" />
                          </span>
                        </div>
                        <div class="flex min-w-0 flex-1 justify-between space-x-4 pt-1.5">
                          <div>
                            <p class="text-sm text-gray-900">{{ event.title }}</p>
                            <p v-if="event.description" class="text-xs text-gray-500">{{ event.description }}</p>
                          </div>
                          <div class="whitespace-nowrap text-right text-xs text-gray-500">
                            {{ formatRelativeTime(event.date) }}
                          </div>
                        </div>
                      </div>
                    </div>
                  </li>
                </ul>
              </div>
            </div>
          </div>

          <!-- Quick Info -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-5 py-4">
              <dl class="space-y-4">
                <div>
                  <dt class="text-xs font-medium text-gray-500 uppercase">{{ $t('maintenance.agency.detail.fields.submittedDate') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">{{ formatDate(selectedRequest.reportedDate) }}</dd>
                </div>
                <div v-if="selectedRequest.preferredDate">
                  <dt class="text-xs font-medium text-gray-500 uppercase">{{ $t('maintenance.agency.detail.fields.preferredDate') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">{{ formatDate(selectedRequest.preferredDate) }}</dd>
                </div>
                <div v-if="selectedRequest.completedDate">
                  <dt class="text-xs font-medium text-gray-500 uppercase">{{ $t('maintenance.completedDate') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">{{ formatDate(selectedRequest.completedDate) }}</dd>
                </div>
                <div>
                  <dt class="text-xs font-medium text-gray-500 uppercase">{{ $t('common.lastUpdated') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">{{ formatRelativeTime(selectedRequest.lastUpdated) }}</dd>
                </div>
              </dl>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Approve/Reject Modal (shared component) -->
    <ApproveRejectModal
      v-model="showApproveModal"
      mode="approve"
      :request-id="selectedRequest?.id || ''"
      :loading="actionLoading"
      :currency-code="tenantCurrency"
      @approve="handleApprove"
    />
    <ApproveRejectModal
      v-model="showRejectModal"
      mode="reject"
      :request-id="selectedRequest?.id || ''"
      :loading="actionLoading"
      :currency-code="tenantCurrency"
      @reject="handleReject"
    />

    <!-- Assign Modal -->
    <div
      v-if="showAssignModal"
      class="fixed inset-0 z-50 overflow-y-auto"
      @click.self="showAssignModal = false"
    >
      <div class="flex min-h-full items-center justify-center p-4">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"></div>
        <div class="relative bg-white rounded-lg shadow-xl max-w-lg w-full p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">
            {{ $t('maintenance.agency.modals.assign.title') }}
          </h3>
          <p class="text-sm text-gray-500 mb-4">
            {{ $t('maintenance.agency.modals.assign.description') }}
          </p>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('maintenance.agency.modals.assign.selectContractor') }}
              </label>
              <div v-if="loadingContractors" class="p-4 text-center text-sm text-gray-500">
                {{ $t('common.loading') }}
              </div>
              <div v-else class="space-y-2 max-h-48 overflow-y-auto">
                <div
                  v-if="assignContractorList.length === 0"
                  class="p-4 text-center border border-dashed border-gray-300 rounded-lg"
                >
                  <p class="text-sm text-gray-500 mb-3">
                    {{ $t('maintenance.agency.modals.assign.noContractors') }}
                  </p>
                  <button
                    @click="openInlineContractorForm"
                    class="inline-flex items-center px-3 py-1.5 border border-purple-300 text-sm font-medium rounded-md text-purple-700 bg-purple-50 hover:bg-purple-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-purple-500"
                  >
                    <UserPlusIcon class="h-4 w-4 mr-1.5" />
                    {{ $t('maintenance.agency.modals.assign.registerContractor') }}
                  </button>
                </div>
                <div
                  v-for="contractor in assignContractorList"
                  :key="contractor.id"
                  @click="assignForm.contractorId = contractor.id"
                  class="p-3 border rounded-lg cursor-pointer transition-colors"
                  :class="assignForm.contractorId === contractor.id ? 'border-purple-500 bg-purple-50' : 'border-gray-200 hover:bg-gray-50'"
                >
                  <div class="flex items-center justify-between">
                    <div>
                      <p class="text-sm font-medium text-gray-900">{{ contractor.name }}</p>
                      <p class="text-xs text-gray-500">{{ contractor.company }}</p>
                    </div>
                    <div class="text-right">
                      <div v-if="contractor.rating" class="flex items-center">
                        <StarIcon class="h-4 w-4 text-yellow-400" />
                        <span class="text-sm text-gray-600 ml-1">{{ contractor.rating.toFixed(1) }}</span>
                      </div>
                      <p v-if="contractor.specialties.length" class="text-xs text-gray-500">{{ contractor.specialties.join(', ') }}</p>
                    </div>
                  </div>
                </div>
              </div>
              <button
                v-if="assignContractorList.length > 0"
                @click="openInlineContractorForm"
                class="mt-2 inline-flex items-center text-xs text-purple-600 hover:text-purple-800"
              >
                <UserPlusIcon class="h-3.5 w-3.5 mr-1" />
                {{ $t('maintenance.agency.modals.assign.registerContractor') }}
              </button>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.modals.assign.scheduledDate') }}
              </label>
              <input
                v-model="assignForm.scheduledDate"
                type="date"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.modals.assign.notes') }}
              </label>
              <textarea
                v-model="assignForm.notes"
                rows="2"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              ></textarea>
            </div>
          </div>
          <div class="mt-6 flex justify-end space-x-3">
            <button
              @click="showAssignModal = false"
              class="px-4 py-2 text-sm font-medium text-gray-700 hover:text-gray-900"
            >
              {{ $t('common.cancel') }}
            </button>
            <button
              @click="handleAssign"
              :disabled="actionLoading || !assignForm.contractorId"
              class="px-4 py-2 bg-purple-600 text-white text-sm font-medium rounded-md hover:bg-purple-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-purple-500 disabled:opacity-50"
            >
              {{ $t('maintenance.agency.modals.assign.confirm') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Complete Modal -->
    <div
      v-if="showCompleteModal"
      class="fixed inset-0 z-50 overflow-y-auto"
      @click.self="showCompleteModal = false"
    >
      <div class="flex min-h-full items-center justify-center p-4">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"></div>
        <div class="relative bg-white rounded-lg shadow-xl max-w-md w-full p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">
            {{ $t('maintenance.agency.modals.complete.title') }}
          </h3>
          <p class="text-sm text-gray-500 mb-4">
            {{ $t('maintenance.agency.modals.complete.description') }}
          </p>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.modals.complete.completionNotes') }} *
              </label>
              <textarea
                v-model="completeForm.completionNotes"
                rows="3"
                :placeholder="$t('maintenance.agency.modals.complete.completionNotesPlaceholder')"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              ></textarea>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.modals.complete.actualCost') }}
              </label>
              <div class="mt-1 relative rounded-md shadow-sm">
                <input
                  v-model.number="completeForm.actualCost"
                  type="number"
                  :step="costStep"
                  min="0"
                  :placeholder="costPlaceholder"
                  class="block w-full pr-16 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                />
                <div class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none">
                  <span class="text-gray-500 sm:text-sm">{{ tenantCurrency }}</span>
                </div>
              </div>
            </div>
          </div>
          <div class="mt-6 flex justify-end space-x-3">
            <button
              @click="showCompleteModal = false"
              class="px-4 py-2 text-sm font-medium text-gray-700 hover:text-gray-900"
            >
              {{ $t('common.cancel') }}
            </button>
            <button
              @click="handleComplete"
              :disabled="actionLoading || !completeForm.completionNotes"
              class="px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
            >
              {{ $t('maintenance.agency.modals.complete.confirm') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- New Transition Modals -->
    <StatusTransitionModal
      v-if="selectedRequest"
      v-model="showStatusTransitionModal"
      :action="currentTransitionAction"
      :request-id="selectedRequest.id"
      :loading="actionLoading"
      @confirm="handleStatusTransition"
    />

    <OnHoldModal
      v-if="selectedRequest"
      v-model="showOnHoldModal"
      :request-id="selectedRequest.id"
      :loading="actionLoading"
      @confirm="handlePutOnHold"
    />

    <FollowUpModal
      v-if="selectedRequest"
      v-model="showFollowUpModal"
      :request-id="selectedRequest.id"
      :loading="actionLoading"
      @confirm="handleRequireFollowUp"
    />

    <!-- Inline Contractor Registration Modal -->
    <ContractorFormModal
      :show="showContractorFormModal"
      @close="showContractorFormModal = false"
      @save="handleSaveContractor"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { formatTimestamp, formatCalendarDate } from '@/utils/date'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeftIcon,
  CheckIcon,
  XMarkIcon,
  UserPlusIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  UserIcon,
  StarIcon,
  DocumentTextIcon,
  ClockIcon,
  ClipboardDocumentCheckIcon,
  PauseIcon,
  PlayIcon,
  WrenchIcon,
  BuildingOfficeIcon,
  MapPinIcon,
  PencilSquareIcon
} from '@heroicons/vue/24/outline'
import { useMaintenanceAgency } from '../composables/useMaintenanceAgency'
import { propertyApi } from '@/services/propertyApi'
import { leaseApi } from '@/services/leaseApi'
import { renterService } from '@/services/renterService'
import { unitApi } from '@/services/unitApi'
import type { Property, Unit } from '@/types/property'
import type { Lease } from '@/types/lease'
import StatusTransitionModal from '../components/actions/StatusTransitionModal.vue'
import OnHoldModal from '../components/actions/OnHoldModal.vue'
import FollowUpModal from '../components/actions/FollowUpModal.vue'
import ContractorFormModal from '../components/ContractorFormModal.vue'
import { ApproveRejectModal } from '../components'
import EntityDocumentBrowser from '@/features/documents/components/EntityDocumentBrowser.vue'
import { contractorApi } from '@/services/contractorApi'
import type { CreateContractorRequest, UpdateContractorRequest } from '@/types/maintenance'
import type { TransitionAction, ApproveRequestPayload, RejectRequestPayload } from '../types/maintenance'
import { useTenantStore } from '@/stores/tenant'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const tenantStore = useTenantStore()
const tenantCurrency = computed(() => tenantStore.tenantCurrency)
const zeroCurrencies = new Set(['XOF','XAF','JPY','KRW','VND','CLP','ISK','UGX','RWF','GNF','BIF','DJF','KMF','MGA','PYG','VUV'])
const isZeroDecimalCurrency = computed(() => zeroCurrencies.has(tenantCurrency.value))
const costStep = computed(() => isZeroDecimalCurrency.value ? '1' : '0.01')
const costPlaceholder = computed(() => isZeroDecimalCurrency.value ? '0' : '0.00')

// Composable
const {
  selectedRequest,
  contractorOptions,
  availableTransitions,
  loading,
  actionLoading,
  error,
  fetchRequest,
  fetchContractorOptions,
  fetchAvailableTransitions,
  approveRequest,
  rejectRequest,
  assignRequest,
  completeRequest,
  startReview,
  startAssessment,
  putOnHold,
  resumeRequest,
  requireFollowUp,
  startWork,
  updateRequest,
  clearSelectedRequest
} = useMaintenanceAgency()

// Property, lease, and renter details
const propertyDetails = ref<Property | null>(null)
const leaseDetails = ref<Lease | null>(null)
const renterCode = ref<string | null>(null)
const unitNumber = ref<string | null>(null)
const contextLoading = ref(false)

// Unit editing state
const propertyUnits = ref<Unit[]>([])
const selectedUnitId = ref<string | null>(null)
const isEditingUnit = ref(false)
const unitSaving = ref(false)
const leaseResolvedUnitId = ref<string | null>(null)

const sortedPropertyUnits = computed(() =>
  [...propertyUnits.value].sort((a, b) => {
    const aNum = parseInt(a.unitNumber, 10)
    const bNum = parseInt(b.unitNumber, 10)
    if (!isNaN(aNum) && !isNaN(bNum)) return aNum - bNum
    if (!isNaN(aNum)) return -1
    if (!isNaN(bNum)) return 1
    return a.unitNumber.localeCompare(b.unitNumber)
  })
)

// Modal states
const attachmentBrowserRef = ref<InstanceType<typeof EntityDocumentBrowser> | null>(null)
const showApproveModal = ref(false)
const showRejectModal = ref(false)
const showAssignModal = ref(false)
const showCompleteModal = ref(false)
const showStatusTransitionModal = ref(false)
const showOnHoldModal = ref(false)
const showFollowUpModal = ref(false)
const showContractorFormModal = ref(false)
const currentTransitionAction = ref<TransitionAction>('start_review')

// Local contractor list for the assign modal (loaded from contractor API)
const assignContractorList = ref<Array<{ id: string; name: string; company: string; rating: number; hourlyRate: number; specialties: string[] }>>([])
const loadingContractors = ref(false)

// Form states
const assignForm = reactive({
  contractorId: '',
  scheduledDate: '',
  notes: ''
})

const completeForm = reactive({
  completionNotes: '',
  actualCost: undefined as number | undefined
})

// Computed - Use availableTransitions for dynamic button visibility
const canApprove = computed(() =>
  availableTransitions.value?.includes('approve') ?? false
)

const canReject = computed(() =>
  availableTransitions.value?.includes('reject') ?? false
)

const canAssign = computed(() =>
  availableTransitions.value?.includes('assign') ?? false
)

const canComplete = computed(() =>
  availableTransitions.value?.includes('complete') ?? false
)

// New transition computed properties
const canStartReview = computed(() =>
  availableTransitions.value?.includes('start_review') ?? false
)

const canStartAssessment = computed(() =>
  availableTransitions.value?.includes('start_assessment') ?? false
)

const canPutOnHold = computed(() =>
  availableTransitions.value?.includes('put_on_hold') ?? false
)

const canResume = computed(() =>
  availableTransitions.value?.includes('resume') ?? false
)

const canRequireFollowUp = computed(() =>
  availableTransitions.value?.includes('require_follow_up') ?? false
)

const canStartWork = computed(() =>
  availableTransitions.value?.includes('start_work') ?? false
)

// Property display helpers
const propertyAddress = computed(() => {
  if (!propertyDetails.value) return selectedRequest.value?.propertyAddress || ''
  const p = propertyDetails.value
  const parts = [p.neighborhood, p.city].filter(Boolean)
  if (p.address) parts.unshift(p.address)
  return parts.join(', ')
})

const propertyTypeLabel = computed(() => {
  if (!propertyDetails.value) return ''
  const typeMap: Record<string, string> = {
    villa: 'Villa',
    apartment: 'Apartment',
    house: 'House',
    studio: 'Studio',
    commercial: 'Commercial',
    office: 'Office',
    land: 'Land',
    warehouse: 'Warehouse',
    retail: 'Retail',
    residential: 'Residential'
  }
  return typeMap[propertyDetails.value.type] || propertyDetails.value.type
})

const propertyStatusLabel = computed(() => {
  if (!propertyDetails.value) return ''
  const statusMap: Record<string, string> = {
    available: 'Available',
    fully_rented: 'Fully Rented',
    partially_rented: 'Partially Rented',
    under_maintenance: 'Under Maintenance',
    draft: 'Draft',
    sold: 'Sold'
  }
  return statusMap[propertyDetails.value.status] || propertyDetails.value.status
})

const propertyStatusClass = computed(() => {
  if (!propertyDetails.value) return 'bg-gray-100 text-gray-800'
  const classMap: Record<string, string> = {
    available: 'bg-green-100 text-green-800',
    fully_rented: 'bg-blue-100 text-blue-800',
    partially_rented: 'bg-yellow-100 text-yellow-800',
    under_maintenance: 'bg-orange-100 text-orange-800',
    draft: 'bg-gray-100 text-gray-600',
    sold: 'bg-purple-100 text-purple-800'
  }
  return classMap[propertyDetails.value.status] || 'bg-gray-100 text-gray-800'
})

const statusTimeline = computed(() => {
  if (!selectedRequest.value) return []

  const request = selectedRequest.value

  // Define the main workflow steps with distinct colors per status
  const workflowSteps = [
    { status: 'submitted', titleKey: 'maintenance.agency.timeline.submitted', icon: DocumentTextIcon, iconClass: 'bg-blue-100 text-blue-600', completedClass: 'bg-blue-100 text-blue-600' },
    { status: 'reviewing', titleKey: 'maintenance.agency.timeline.reviewing', icon: ClipboardDocumentCheckIcon, iconClass: 'bg-indigo-100 text-indigo-600', completedClass: 'bg-indigo-100 text-indigo-600' },
    { status: 'assessing', titleKey: 'maintenance.agency.timeline.assessing', icon: ClipboardDocumentCheckIcon, iconClass: 'bg-cyan-100 text-cyan-600', completedClass: 'bg-cyan-100 text-cyan-600' },
    { status: 'approved', titleKey: 'maintenance.agency.timeline.approved', icon: CheckIcon, iconClass: 'bg-green-100 text-green-600', completedClass: 'bg-green-100 text-green-600' },
    { status: 'assigned', titleKey: 'maintenance.agency.timeline.assigned', icon: UserIcon, iconClass: 'bg-purple-100 text-purple-600', completedClass: 'bg-purple-100 text-purple-600' },
    { status: 'scheduled', titleKey: 'maintenance.agency.timeline.scheduled', icon: ClockIcon, iconClass: 'bg-orange-100 text-orange-600', completedClass: 'bg-orange-100 text-orange-600' },
    { status: 'in_progress', titleKey: 'maintenance.agency.timeline.in_progress', icon: WrenchIcon, iconClass: 'bg-yellow-100 text-yellow-600', completedClass: 'bg-yellow-100 text-yellow-600' },
    { status: 'completed', titleKey: 'maintenance.agency.timeline.completed', icon: CheckCircleIcon, iconClass: 'bg-emerald-100 text-emerald-600', completedClass: 'bg-emerald-100 text-emerald-600' }
  ]

  // Terminal/branch statuses not in the main flow
  const branchStatuses: Record<string, { titleKey: string; icon: any; iconClass: string }> = {
    rejected: { titleKey: 'maintenance.agency.timeline.rejected', icon: XMarkIcon, iconClass: 'bg-red-100 text-red-600' },
    cancelled: { titleKey: 'maintenance.agency.timeline.cancelled', icon: XMarkIcon, iconClass: 'bg-gray-200 text-gray-600' },
    on_hold: { titleKey: 'maintenance.agency.timeline.on_hold', icon: PauseIcon, iconClass: 'bg-amber-100 text-amber-600' },
    follow_up: { titleKey: 'maintenance.agency.timeline.follow_up', icon: ExclamationTriangleIcon, iconClass: 'bg-orange-100 text-orange-600' }
  }

  const currentStatus = request.status
  const currentStepIndex = workflowSteps.findIndex(s => s.status === currentStatus)
  const isBranchStatus = currentStatus in branchStatuses

  const events: Array<{ title: string; description?: string; date: string; icon: any; iconClass: string }> = []

  // Show all workflow steps up to and including the current status
  const lastStepToShow = isBranchStatus
    ? workflowSteps.findIndex(s => s.status === 'approved') // Show up to approved for branch statuses
    : currentStepIndex

  for (let i = 0; i <= Math.max(lastStepToShow, 0); i++) {
    const step = workflowSteps[i]
    const isCurrent = !isBranchStatus && i === currentStepIndex
    // Completed steps get their own color (not all green) — current step gets a ring effect via its own color
    events.push({
      title: t(step.titleKey),
      description: i === 0 ? `${t('maintenance.reportedBy')} ${request.tenantName || t('maintenance.agency.timeline.tenant')}` :
                   step.status === 'assigned' && request.assignedContractorName ? request.assignedContractorName : undefined,
      date: i === 0 ? request.reportedDate : request.lastUpdated,
      icon: step.icon,
      iconClass: step.iconClass
    })
  }

  // Add branch status as the final step if applicable
  if (isBranchStatus) {
    const branch = branchStatuses[currentStatus]
    events.push({
      title: t(branch.titleKey),
      date: request.lastUpdated,
      icon: branch.icon,
      iconClass: branch.iconClass
    })
  }

  // For completed, also add the completion date
  if (currentStatus === 'completed') {
    const lastEvent = events[events.length - 1]
    if (lastEvent) {
      lastEvent.date = request.completedDate || request.lastUpdated
    }
  }

  return events.reverse()
})

// Lifecycle
onMounted(async () => {
  await loadRequest()
})

watch(() => route.params.id, async () => {
  if (route.params.id) {
    await loadRequest()
  }
})

// Methods
async function loadRequest() {
  const requestId = route.params.id as string
  if (requestId) {
    await fetchRequest(requestId)
    await fetchAvailableTransitions(requestId)
    if (selectedRequest.value?.category) {
      await fetchContractorOptions(selectedRequest.value.category)
    }
    // Fetch property, lease, and renter context in parallel
    if (selectedRequest.value?.propertyId) {
      await loadContext(selectedRequest.value.propertyId)
    }
  }
}

async function loadContext(propertyId: string) {
  contextLoading.value = true
  try {
    // Fetch property details
    try {
      propertyDetails.value = await propertyApi.getProperty(propertyId)
    } catch (err) {
      console.warn('Failed to load property details:', err)
      propertyDetails.value = null
    }

    // Fetch active leases for this property to find the relevant lease
    try {
      const leaseResponse = await leaseApi.getLeases({ propertyId, status: 'active', limit: 50 })
      if (leaseResponse.leases.length > 0) {
        // Match lease to the renter by email from contact_info
        const renterEmail = selectedRequest.value?.tenantEmail
        const renterName = selectedRequest.value?.tenantName
        const matched = leaseResponse.leases.find(l =>
          (renterEmail && l.renterEmail === renterEmail) ||
          (renterName && l.renterName === renterName)
        )
        leaseDetails.value = matched || leaseResponse.leases[0]

        // Fetch renter profile for renter code
        const renterId = leaseDetails.value?.renterId
        if (renterId) {
          try {
            const renterProfile = await renterService.getRenter(renterId)
            renterCode.value = renterProfile?.renter_code || null
          } catch (err) {
            console.warn('Failed to load renter details:', err)
          }
        }
      }
    } catch (err) {
      console.warn('Failed to load lease details:', err)
      leaseDetails.value = null
    }

    // Load units for this property (for the unit selector)
    try {
      const unitResponse = await unitApi.getUnits(propertyId, 1, 100)
      propertyUnits.value = unitResponse.units || []
    } catch (err) {
      console.warn('Failed to load property units:', err)
      propertyUnits.value = []
    }

    // Track lease-resolved unit for suggestion
    if (leaseDetails.value?.unitId) {
      leaseResolvedUnitId.value = leaseDetails.value.unitId
    }

    // Initialize selected unit from request
    selectedUnitId.value = selectedRequest.value?.unitId || null

    // Resolve unit number: try unitId fetch, then lease, then request fallback
    const reqUnitId = selectedRequest.value?.unitId
    if (reqUnitId) {
      try {
        const unit = await unitApi.getUnit(reqUnitId)
        unitNumber.value = unit.unitNumber || null
      } catch (err) {
        console.warn('Failed to load unit details:', err)
        unitNumber.value = leaseDetails.value?.unitNumber || selectedRequest.value?.unitNumber || null
      }
    } else {
      unitNumber.value = leaseDetails.value?.unitNumber || selectedRequest.value?.unitNumber || null
    }
  } finally {
    contextLoading.value = false
  }
}

// Unit editing methods
function startEditingUnit() {
  if (!selectedUnitId.value && leaseResolvedUnitId.value) {
    selectedUnitId.value = leaseResolvedUnitId.value
  }
  isEditingUnit.value = true
}

function cancelEditingUnit() {
  selectedUnitId.value = selectedRequest.value?.unitId || null
  isEditingUnit.value = false
}

async function saveUnit() {
  if (!selectedRequest.value) return
  unitSaving.value = true
  try {
    const updated = await updateRequest(selectedRequest.value.id, {
      unit_id: selectedUnitId.value || null
    })
    if (updated) {
      if (selectedUnitId.value) {
        const unit = propertyUnits.value.find(u => u.id === selectedUnitId.value)
        unitNumber.value = unit?.unitNumber || null
      } else {
        unitNumber.value = null
      }
    }
    isEditingUnit.value = false
  } catch (err) {
    console.error('Failed to save unit:', err)
  } finally {
    unitSaving.value = false
  }
}

function goBack() {
  clearSelectedRequest()
  router.push('/agency/maintenance/requests')
}


async function handleApprove(payload: ApproveRequestPayload) {
  const { files, ...approveData } = payload
  const requestId = selectedRequest.value?.id
  const result = await approveRequest(approveData as ApproveRequestPayload)

  if (result && files && files.length > 0 && requestId) {
    await uploadAttachmentsToRequest(requestId, files)
  }
  if (result) {
    showApproveModal.value = false
    await loadRequest()
    attachmentBrowserRef.value?.fetchFiles()
  }
}

async function handleReject(payload: RejectRequestPayload) {
  const { files, ...rejectData } = payload
  const requestId = selectedRequest.value?.id
  const result = await rejectRequest(rejectData as RejectRequestPayload)

  if (result && files && files.length > 0 && requestId) {
    await uploadAttachmentsToRequest(requestId, files)
  }
  if (result) {
    showRejectModal.value = false
    await loadRequest()
    attachmentBrowserRef.value?.fetchFiles()
  }
}

async function uploadAttachmentsToRequest(requestId: string, files: File[]) {
  try {
    const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
    const formData = new FormData()
    files.forEach((file, index) => {
      formData.append(`attachments[${index}]`, file)
    })
    const resp = await fetch(`/api/v1/maintenance/requests/${requestId}/attachments`, {
      method: 'POST',
      headers: { 'Authorization': `Bearer ${token}` },
      body: formData,
    })
    if (!resp.ok) {
      console.error('Attachment upload failed:', resp.status, await resp.text())
    }
  } catch (err) {
    console.error('Failed to upload attachments:', err)
  }
}

async function loadContractorsForAssign() {
  loadingContractors.value = true
  try {
    const response = await contractorApi.getContractors({ limit: 50 })
    assignContractorList.value = response.contractors.map(c => ({
      id: c.id,
      name: c.name || c.contactName || '',
      company: c.company || c.companyName || '',
      rating: c.rating || c.averageRating || 0,
      hourlyRate: c.rates?.hourlyRate || c.hourlyRate || 0,
      specialties: c.specialties || []
    }))
  } catch (err) {
    console.error('Failed to load contractors:', err)
    assignContractorList.value = []
  } finally {
    loadingContractors.value = false
  }
}

async function openAssignModal() {
  await loadContractorsForAssign()
  showAssignModal.value = true
}

async function handleAssign() {
  if (!selectedRequest.value || !assignForm.contractorId) return

  const result = await assignRequest({
    requestId: selectedRequest.value.id,
    contractorId: assignForm.contractorId,
    scheduledDate: assignForm.scheduledDate || undefined,
    notes: assignForm.notes || undefined
  })

  if (result) {
    showAssignModal.value = false
    assignForm.contractorId = ''
    assignForm.scheduledDate = ''
    assignForm.notes = ''
    await loadRequest()
  }
}

function openInlineContractorForm() {
  showContractorFormModal.value = true
}

async function handleSaveContractor(data: CreateContractorRequest | UpdateContractorRequest) {
  try {
    await contractorApi.createContractor(data as CreateContractorRequest)
    showContractorFormModal.value = false
    // Reload contractors so the new one appears in the assign list
    await loadContractorsForAssign()
  } catch (err) {
    console.error('Failed to create contractor:', err)
  }
}

async function handleComplete() {
  if (!selectedRequest.value || !completeForm.completionNotes) return

  const result = await completeRequest({
    requestId: selectedRequest.value.id,
    completionNotes: completeForm.completionNotes,
    actualCost: completeForm.actualCost
  })

  if (result) {
    showCompleteModal.value = false
    completeForm.completionNotes = ''
    completeForm.actualCost = undefined
    await loadRequest() // Refresh data after successful transition
  }
}

// New transition handlers
function openStatusTransitionModal(action: TransitionAction) {
  currentTransitionAction.value = action
  showStatusTransitionModal.value = true
}

async function handleStatusTransition(requestId: string, files?: File[]) {
  if (!selectedRequest.value) return

  let result = null
  const action = currentTransitionAction.value

  if (action === 'start_review') {
    result = await startReview(requestId)
  } else if (action === 'start_assessment') {
    result = await startAssessment(requestId)
  } else if (action === 'resume') {
    result = await resumeRequest(requestId)
  } else if (action === 'start_work') {
    result = await startWork(requestId)
  }

  if (result) {
    // Upload attachments if provided (assessment/estimation supporting materials)
    if (files && files.length > 0) {
      await uploadAttachmentsToRequest(requestId, files)
    }
    showStatusTransitionModal.value = false
    await loadRequest()
    attachmentBrowserRef.value?.fetchFiles()
  }
}

async function handlePutOnHold(requestId: string, reason: string) {
  if (!selectedRequest.value) return

  const result = await putOnHold(requestId, reason)

  if (result) {
    showOnHoldModal.value = false
    await loadRequest() // Refresh data after successful transition
  }
}

async function handleRequireFollowUp(requestId: string, reason: string) {
  if (!selectedRequest.value) return

  const result = await requireFollowUp(requestId, reason)

  if (result) {
    showFollowUpModal.value = false
    await loadRequest() // Refresh data after successful transition
  }
}

async function handleAttachmentUpload(event: Event) {
  const input = event.target as HTMLInputElement
  if (!input.files || input.files.length === 0 || !selectedRequest.value?.id) return

  const files = Array.from(input.files)
  // Reset input immediately so the user sees the selection was acknowledged
  input.value = ''

  await uploadAttachmentsToRequest(selectedRequest.value.id, files)

  // Refresh the attachment browser to show the new files
  if (attachmentBrowserRef.value) {
    attachmentBrowserRef.value.fetchFiles()
  }
}

function formatDate(dateString: string | undefined | null): string {
  return formatTimestamp(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

function formatRelativeTime(dateString: string | undefined | null): string {
  if (!dateString) return '-'
  const date = new Date(dateString)
  if (isNaN(date.getTime())) return '-'
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  if (diffDays < 7) return `${diffDays}d ago`
  return formatCalendarDate(date)
}

function formatShortDate(dateString: string | undefined | null): string {
  return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}

function getPriorityClass(priority: string): string {
  const classes: Record<string, string> = {
    urgent: 'bg-red-100 text-red-800',
    high: 'bg-orange-100 text-orange-800',
    medium: 'bg-yellow-100 text-yellow-800',
    low: 'bg-green-100 text-green-800'
  }
  return classes[priority] || 'bg-gray-100 text-gray-800'
}

function getStatusClass(status: string): string {
  const classes: Record<string, string> = {
    submitted: 'bg-blue-100 text-blue-800',
    reviewing: 'bg-blue-200 text-blue-900',
    assessing: 'bg-indigo-100 text-indigo-800',
    approved: 'bg-green-100 text-green-800',
    acknowledged: 'bg-indigo-100 text-indigo-800',
    assigned: 'bg-purple-100 text-purple-800',
    scheduled: 'bg-purple-200 text-purple-900',
    in_progress: 'bg-yellow-100 text-yellow-800',
    on_hold: 'bg-amber-100 text-amber-800',
    follow_up: 'bg-orange-100 text-orange-800',
    waiting_parts: 'bg-orange-100 text-orange-800',
    waiting_approval: 'bg-pink-100 text-pink-800',
    completed: 'bg-green-100 text-green-800',
    closed: 'bg-gray-100 text-gray-800',
    cancelled: 'bg-red-100 text-red-800',
    rejected: 'bg-red-200 text-red-900'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}
</script>
