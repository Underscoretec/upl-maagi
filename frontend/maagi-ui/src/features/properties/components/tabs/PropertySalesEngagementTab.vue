<template>
  <div class="space-y-4">
    <EngagementHeader :engagement="engagement" />

    <!-- Sub-tab navigation -->
    <div class="border-b border-gray-200">
      <nav class="-mb-px flex space-x-6" aria-label="Sales sub-tabs">
        <button
          v-for="sub in subTabs"
          :key="sub.id"
          @click="activeSubTab = sub.id"
          :class="[
            activeSubTab === sub.id
              ? 'border-primary-500 text-primary-600'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
            'whitespace-nowrap pb-3 px-1 border-b-2 text-sm font-medium transition-colors'
          ]"
        >
          {{ t(`engagements.sales.${sub.id}`) }}
        </button>
      </nav>
    </div>

    <!-- Sub-tab content -->
    <div>
      <!-- Listing Details -->
      <div v-if="activeSubTab === 'listing'">
        <div v-if="loading" class="bg-gray-50 rounded-lg p-6">
          <p class="text-sm text-gray-500">Loading listing...</p>
        </div>

        <!-- No listing state -->
        <div v-else-if="!listing" class="bg-gray-50 rounded-lg p-8 text-center">
          <div class="max-w-sm mx-auto">
            <svg
              class="mx-auto h-12 w-12 text-gray-400"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              aria-hidden="true"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"
              />
            </svg>
            <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('engagements.sales.noListing') }}</h3>
            <p class="mt-1 text-sm text-gray-500">{{ t('engagements.sales.noListingDescription') }}</p>
            <div class="mt-6">
              <button
                type="button"
                @click="handleCreateListing"
                :disabled="creating"
                class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
              >
                {{ creating ? t('engagements.sales.creatingListing') : t('engagements.sales.createListing') }}
              </button>
            </div>
          </div>
        </div>

        <!-- Listing exists -->
        <div v-else class="bg-white shadow rounded-lg overflow-hidden">
          <div class="px-6 py-4 border-b border-gray-200 flex justify-between items-center">
            <div>
              <h3 class="text-lg font-medium text-gray-900">{{ listing.title }}</h3>
              <span
                :class="[
                  'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium mt-1',
                  getStatusBadgeClass(listing.status)
                ]"
              >
                {{ t(`engagements.sales.status.${listing.status}`) }}
              </span>
            </div>
            <div class="flex gap-2">
              <button
                v-if="listing.status === 'draft'"
                @click="handleSaveAndPublish"
                :disabled="publishing || !draftForm.askingPrice"
                class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-green-600 hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500 disabled:opacity-50"
              >
                {{ publishing ? t('engagements.sales.actions.publishing') : t('engagements.sales.actions.publish') }}
              </button>
              <button
                v-if="listing.status === 'draft'"
                @click="handleSaveDraft"
                :disabled="saving"
                class="inline-flex items-center px-3 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
              >
                {{ saving ? t('engagements.sales.actions.saving') : t('engagements.sales.actions.saveDraft') }}
              </button>
              <button
                v-if="listing.status === 'active'"
                @click="handlePauseListing"
                :disabled="publishing"
                class="inline-flex items-center gap-1.5 px-3 py-2 border border-amber-300 text-sm font-medium rounded-md text-amber-700 bg-amber-50 hover:bg-amber-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-amber-500 disabled:opacity-50"
              >
                <PauseIcon class="h-4 w-4" />
                {{ t('engagements.sales.actions.pause') }}
              </button>
              <button
                v-if="listing.status === 'active' || listing.status === 'paused'"
                @click="handleWithdrawListing"
                :disabled="publishing"
                class="inline-flex items-center gap-1.5 px-3 py-2 border border-red-300 text-sm font-medium rounded-md text-red-700 bg-red-50 hover:bg-red-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 disabled:opacity-50"
              >
                <XCircleIcon class="h-4 w-4" />
                {{ t('engagements.sales.actions.withdraw') }}
              </button>
            </div>
          </div>

          <!-- Draft: editable form -->
          <div v-if="listing.status === 'draft'" class="px-6 py-4 space-y-4">
            <p class="text-sm text-amber-700 bg-amber-50 border border-amber-200 rounded-md px-3 py-2">
              {{ t('engagements.sales.draftNotice') }}
            </p>
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('engagements.sales.askingPrice') }} <span class="text-red-500">*</span>
                </label>
                <div class="flex gap-2">
                  <input
                    v-model.number="draftForm.askingPrice"
                    type="number"
                    min="0"
                    step="1000"
                    :placeholder="t('engagements.sales.askingPricePlaceholder')"
                    class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                  />
                  <select
                    v-model="draftForm.currency"
                    class="block w-24 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                  >
                    <option value="XOF">XOF</option>
                    <option value="USD">USD</option>
                    <option value="EUR">EUR</option>
                  </select>
                </div>
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('engagements.commissionRate') }}
                </label>
                <div class="relative">
                  <input
                    v-model.number="draftForm.commissionRate"
                    type="number"
                    min="0"
                    max="100"
                    step="0.5"
                    class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm pr-8"
                  />
                  <span class="absolute inset-y-0 right-0 flex items-center pr-3 text-gray-500 text-sm">%</span>
                </div>
              </div>
              <div class="col-span-2">
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('engagements.sales.description') }}
                </label>
                <textarea
                  v-model="draftForm.description"
                  rows="3"
                  :placeholder="t('engagements.sales.descriptionPlaceholder')"
                  class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                />
              </div>
            </div>
          </div>

          <!-- Non-draft: read-only details -->
          <div v-else class="px-6 py-4 grid grid-cols-2 gap-6">
            <div>
              <h4 class="text-sm font-medium text-gray-700 mb-3">Property Details</h4>
              <dl class="space-y-2">
                <div v-if="listing.asking_price">
                  <dt class="text-xs text-gray-500">{{ t('engagements.sales.askingPrice') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">
                    {{ formatCurrency(listing.asking_price) }}
                  </dd>
                </div>
                <div v-if="listing.minimum_offer">
                  <dt class="text-xs text-gray-500">{{ t('engagements.sales.minimumOffer') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">
                    {{ formatCurrency(listing.minimum_offer) }}
                  </dd>
                </div>
                <div>
                  <dt class="text-xs text-gray-500">{{ t('engagements.commissionRate') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ listing.commission_rate }}%</dd>
                </div>
                <div v-if="listing.bedrooms">
                  <dt class="text-xs text-gray-500">{{ t('engagements.sales.bedrooms') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ listing.bedrooms }}</dd>
                </div>
                <div v-if="listing.bathrooms">
                  <dt class="text-xs text-gray-500">{{ t('engagements.sales.bathrooms') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ listing.bathrooms }}</dd>
                </div>
                <div v-if="listing.area_sqm">
                  <dt class="text-xs text-gray-500">{{ t('engagements.sales.areaSqm') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ listing.area_sqm }} m²</dd>
                </div>
                <div v-if="listing.year_built">
                  <dt class="text-xs text-gray-500">{{ t('engagements.sales.yearBuilt') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ listing.year_built }}</dd>
                </div>
              </dl>
            </div>

            <div>
              <h4 class="text-sm font-medium text-gray-700 mb-3">Listing Metrics</h4>
              <dl class="space-y-2">
                <div>
                  <dt class="text-xs text-gray-500">{{ t('engagements.sales.views') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ listing.view_count }}</dd>
                </div>
                <div>
                  <dt class="text-xs text-gray-500">{{ t('engagements.sales.inquiries') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ listing.inquiry_count }}</dd>
                </div>
                <div>
                  <dt class="text-xs text-gray-500">{{ t('engagements.sales.viewingCount') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ listing.viewing_count }}</dd>
                </div>
              </dl>
            </div>
          </div>

          <div v-if="listing.description && listing.status !== 'draft'" class="px-6 py-4 border-t border-gray-200">
            <h4 class="text-sm font-medium text-gray-700 mb-2">Description</h4>
            <p class="text-sm text-gray-600">{{ listing.description }}</p>
          </div>
        </div>
      </div>

      <!-- Viewings -->
      <div v-else-if="activeSubTab === 'viewings'">
        <div v-if="loadingViewings" class="bg-gray-50 rounded-lg p-6">
          <p class="text-sm text-gray-500">Loading viewings...</p>
        </div>

        <!-- Schedule viewing form (inline) -->
        <div v-if="showViewingForm" class="bg-white shadow rounded-lg p-6 mb-4">
          <h3 class="text-sm font-medium text-gray-900 mb-4">{{ t('engagements.sales.scheduleViewing') }}</h3>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('engagements.sales.viewerName') }} <span class="text-red-500">*</span></label>
              <input v-model="viewingForm.viewer_name" type="text" class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm" />
            </div>
            <div>
              <label for="viewer-phone" class="block text-sm font-medium text-gray-700 mb-1">{{ t('engagements.sales.viewerPhone') }}</label>
              <PhoneInput id="viewer-phone" v-model="viewingForm.viewer_phone" @update:valid="viewerPhoneValid = $event" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('engagements.sales.scheduledAt') }} <span class="text-red-500">*</span></label>
              <input v-model="viewingForm.scheduled_at" type="datetime-local" class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('engagements.sales.viewingType') }}</label>
              <select v-model="viewingForm.viewing_type" class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm">
                <option value="in_person">{{ t('engagements.sales.types.in_person') }}</option>
                <option value="virtual">{{ t('engagements.sales.types.virtual') }}</option>
                <option value="self_guided">{{ t('engagements.sales.types.self_guided') }}</option>
              </select>
            </div>
            <div class="col-span-2">
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('engagements.sales.agentNotes') }}</label>
              <textarea
                v-model="viewingForm.agent_notes"
                rows="2"
                :placeholder="t('engagements.sales.agentNotesPlaceholder')"
                class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
              />
            </div>
          </div>
          <div class="flex justify-end gap-2 mt-4">
            <button @click="showViewingForm = false" class="px-3 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50">
              {{ t('engagements.sales.actions.cancel') }}
            </button>
            <button
              @click="handleSubmitViewing"
              :disabled="schedulingViewing || !viewerPhoneValid || !viewingForm.viewer_name || !viewingForm.scheduled_at"
              class="inline-flex items-center gap-1.5 px-3 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50"
            >
              <CalendarDaysIcon class="h-4 w-4" />
              {{ schedulingViewing ? t('engagements.sales.scheduling') : t('engagements.sales.scheduleViewing') }}
            </button>
          </div>
        </div>

        <!-- No viewings state -->
        <div v-if="!loadingViewings && !viewings.length && !showViewingForm" class="bg-gray-50 rounded-lg p-8 text-center">
          <div class="max-w-sm mx-auto">
            <svg
              class="mx-auto h-12 w-12 text-gray-400"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              aria-hidden="true"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
              />
            </svg>
            <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('engagements.sales.noViewings') }}</h3>
            <p class="mt-1 text-sm text-gray-500">{{ t('engagements.sales.noViewingsDescription') }}</p>
            <div class="mt-6">
              <button
                type="button"
                @click="showViewingForm = true"
                class="inline-flex items-center gap-1.5 px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
              >
                <CalendarDaysIcon class="h-4 w-4" />
                {{ t('engagements.sales.scheduleViewing') }}
              </button>
            </div>
          </div>
        </div>

        <!-- Viewings table -->
        <div v-if="!loadingViewings && viewings.length" class="bg-white shadow rounded-lg overflow-hidden">
          <div class="px-6 py-4 border-b border-gray-200 flex justify-between items-center">
            <h3 class="text-lg font-medium text-gray-900">{{ t('engagements.sales.viewings') }}</h3>
            <button
              v-if="!showViewingForm"
              type="button"
              @click="showViewingForm = true"
              class="inline-flex items-center gap-1.5 px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              <CalendarDaysIcon class="h-4 w-4" />
              {{ t('engagements.sales.scheduleViewing') }}
            </button>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.sales.viewerName') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.sales.scheduledAt') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.sales.viewingType') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.table.status') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.sales.rating') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.table.actions') }}
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr v-for="viewing in viewings" :key="viewing.id">
                  <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                    {{ viewing.viewer_name }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {{ formatDateTime(viewing.scheduled_at) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {{ t(`engagements.sales.types.${viewing.viewing_type}`) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span
                      :class="[
                        'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                        getViewingStatusBadgeClass(viewing.status)
                      ]"
                    >
                      {{ t(`engagements.sales.status.${viewing.status}`) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    <span v-if="viewing.rating">{{ viewing.rating }}/5</span>
                    <span v-else class="text-gray-400">-</span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <div class="flex items-center justify-end gap-1.5">
                      <button
                        v-if="viewing.status === 'scheduled'"
                        @click="handleConfirmViewing(viewing.id)"
                        class="inline-flex items-center gap-1 px-2.5 py-1.5 border border-green-300 text-xs font-medium rounded-md text-green-700 bg-green-50 hover:bg-green-100"
                        :title="t('engagements.sales.actions.confirm')"
                      >
                        <CheckCircleIcon class="h-3.5 w-3.5" />
                        {{ t('engagements.sales.actions.confirm') }}
                      </button>
                      <button
                        v-if="viewing.status === 'confirmed'"
                        @click="handleCompleteViewing(viewing.id)"
                        class="inline-flex items-center gap-1 px-2.5 py-1.5 border border-primary-300 text-xs font-medium rounded-md text-primary-700 bg-primary-50 hover:bg-primary-100"
                        :title="t('engagements.sales.actions.complete')"
                      >
                        <CheckIcon class="h-3.5 w-3.5" />
                        {{ t('engagements.sales.actions.complete') }}
                      </button>
                      <button
                        v-if="viewing.status === 'scheduled' || viewing.status === 'confirmed'"
                        @click="handleCancelViewing(viewing.id)"
                        class="inline-flex items-center gap-1 px-2.5 py-1.5 border border-red-300 text-xs font-medium rounded-md text-red-700 bg-red-50 hover:bg-red-100"
                        :title="t('engagements.sales.actions.cancel')"
                      >
                        <XMarkIcon class="h-3.5 w-3.5" />
                        {{ t('engagements.sales.actions.cancel') }}
                      </button>
                      <button
                        v-if="viewing.status === 'confirmed'"
                        @click="handleMarkNoShow(viewing.id)"
                        class="inline-flex items-center gap-1 px-2.5 py-1.5 border border-amber-300 text-xs font-medium rounded-md text-amber-700 bg-amber-50 hover:bg-amber-100"
                        :title="t('engagements.sales.actions.noShow')"
                      >
                        <ExclamationTriangleIcon class="h-3.5 w-3.5" />
                        {{ t('engagements.sales.actions.noShow') }}
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- Offers -->
      <div v-else-if="activeSubTab === 'offers'">
        <div v-if="loadingOffers" class="bg-gray-50 rounded-lg p-6">
          <p class="text-sm text-gray-500">Loading offers...</p>
        </div>

        <!-- No offers state -->
        <div v-else-if="!offers.length" class="bg-gray-50 rounded-lg p-8 text-center">
          <div class="max-w-sm mx-auto">
            <svg
              class="mx-auto h-12 w-12 text-gray-400"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              aria-hidden="true"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
              />
            </svg>
            <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('engagements.sales.noOffers') }}</h3>
            <p class="mt-1 text-sm text-gray-500">{{ t('engagements.sales.noOffersDescription') }}</p>
          </div>
        </div>

        <!-- Offers table -->
        <div v-else class="bg-white shadow rounded-lg overflow-hidden">
          <div class="px-6 py-4 border-b border-gray-200">
            <h3 class="text-lg font-medium text-gray-900">{{ t('engagements.sales.offers') }}</h3>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.sales.buyerName') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.sales.offerAmount') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.table.status') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.sales.submittedAt') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.sales.expiresAt') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('engagements.table.actions') }}
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr v-for="offer in offers" :key="offer.id">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">{{ offer.buyer_name }}</div>
                    <div v-if="offer.cash_offer" class="text-xs text-green-600 mt-1">
                      {{ t('engagements.sales.cashOffer') }}
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">{{ formatCurrency(offer.offer_amount) }}</div>
                    <div v-if="offer.counter_amount" class="text-xs text-gray-500 mt-1">
                      Counter: {{ formatCurrency(offer.counter_amount) }}
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span
                      :class="[
                        'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                        getOfferStatusBadgeClass(offer.status)
                      ]"
                    >
                      {{ t(`engagements.sales.status.${offer.status}`) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {{ offer.submitted_at ? formatDateTime(offer.submitted_at) : '-' }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {{ offer.expires_at ? formatDateTime(offer.expires_at) : '-' }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                    <button
                      v-if="offer.status === 'pending' || offer.status === 'countered'"
                      @click="handleAcceptOffer(offer.id)"
                      class="text-green-600 hover:text-green-900"
                    >
                      {{ t('engagements.sales.actions.accept') }}
                    </button>
                    <button
                      v-if="offer.status === 'pending'"
                      @click="handleRejectOffer(offer.id)"
                      class="text-red-600 hover:text-red-900"
                    >
                      {{ t('engagements.sales.actions.reject') }}
                    </button>
                    <button
                      v-if="offer.status === 'pending'"
                      @click="handleCounterOffer(offer.id)"
                      class="text-primary-600 hover:text-primary-900"
                    >
                      {{ t('engagements.sales.actions.counter') }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import PhoneInput from '@/shared/components/PhoneInput.vue'
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PauseIcon, XCircleIcon, CalendarDaysIcon, CheckCircleIcon, CheckIcon, XMarkIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import EngagementHeader from './EngagementHeader.vue'
import { salesApi } from '@/services/salesApi'
import type { Property } from '@/types/property'
import type { Engagement } from '@/types/engagement'
import type { SalesListing, SalesViewing, SalesOffer, MoneyAmount } from '@/types/sales'
import { getDefaultCurrency } from '@/utils/currency'
import { formatDateTime as _formatDateTime } from '@/utils/date'

const props = defineProps<{
  property: Property
  engagement: Engagement
}>()

const { t, locale } = useI18n()
const activeSubTab = ref('listing')

const subTabs = [
  { id: 'listing' },
  { id: 'viewings' },
  { id: 'offers' }
]

// State
const loading = ref(false)
const loadingViewings = ref(false)
const loadingOffers = ref(false)
const publishing = ref(false)
const saving = ref(false)
const creating = ref(false)
const listing = ref<SalesListing | null>(null)

// Draft editing form
const draftForm = ref({
  askingPrice: null as number | null,
  currency: getDefaultCurrency(),
  commissionRate: 5,
  description: '',
})

const initDraftForm = (l: SalesListing) => {
  draftForm.value.askingPrice = l.asking_price?.amount ?? null
  draftForm.value.currency = l.asking_price?.currency || getDefaultCurrency()
  draftForm.value.commissionRate = l.commission_rate || 5
  draftForm.value.description = l.description || ''
}
const viewings = ref<SalesViewing[]>([])
const offers = ref<SalesOffer[]>([])

// Viewing form
const showViewingForm = ref(false)
const schedulingViewing = ref(false)
const viewingForm = ref({
  viewer_name: '',
  viewer_phone: '',
  scheduled_at: '',
  viewing_type: 'in_person',
  agent_notes: '',
})

// Load data
onMounted(async () => {
  await loadListing()
  await loadViewings()
  await loadOffers()
})

const loadListing = async () => {
  loading.value = true
  try {
    const listings = await salesApi.getListingsByEngagement(props.engagement.id)
    listing.value = listings.length > 0 ? listings[0] : null
    if (listing.value && listing.value.status === 'draft') {
      initDraftForm(listing.value)
    }
  } catch (error) {
    console.error('Failed to load listing:', error)
  } finally {
    loading.value = false
  }
}

const loadViewings = async () => {
  loadingViewings.value = true
  try {
    viewings.value = await salesApi.getViewingsByEngagement(props.engagement.id)
  } catch (error) {
    console.error('Failed to load viewings:', error)
  } finally {
    loadingViewings.value = false
  }
}

const loadOffers = async () => {
  loadingOffers.value = true
  try {
    offers.value = await salesApi.getOffersByEngagement(props.engagement.id)
  } catch (error) {
    console.error('Failed to load offers:', error)
  } finally {
    loadingOffers.value = false
  }
}

// Handlers
const handleCreateListing = async () => {
  creating.value = true
  try {
    listing.value = await salesApi.createListing({
      property_id: props.property.id,
      engagement_id: props.engagement.id,
      listing_type: 'sale',
      title: props.property.title || 'Draft listing',
    })
  } catch (error) {
    console.error('Failed to create listing:', error)
  } finally {
    creating.value = false
  }
}

const buildUpdateRequest = () => ({
  asking_price: draftForm.value.askingPrice
    ? { amount: draftForm.value.askingPrice, currency: draftForm.value.currency }
    : undefined,
  commission_rate: draftForm.value.commissionRate,
  description: draftForm.value.description || undefined,
})

const handleSaveDraft = async () => {
  if (!listing.value) return
  saving.value = true
  try {
    listing.value = await salesApi.updateListing(listing.value.id, buildUpdateRequest())
  } catch (error) {
    console.error('Failed to save draft:', error)
  } finally {
    saving.value = false
  }
}

const handleSaveAndPublish = async () => {
  if (!listing.value) return
  publishing.value = true
  try {
    // Save first, then publish
    await salesApi.updateListing(listing.value.id, buildUpdateRequest())
    listing.value = await salesApi.publishListing(listing.value.id)
  } catch (error) {
    console.error('Failed to publish listing:', error)
  } finally {
    publishing.value = false
  }
}

const handlePauseListing = async () => {
  if (!listing.value) return
  publishing.value = true
  try {
    listing.value = await salesApi.pauseListing(listing.value.id)
  } catch (error) {
    console.error('Failed to pause listing:', error)
  } finally {
    publishing.value = false
  }
}

const handleWithdrawListing = async () => {
  if (!listing.value) return
  publishing.value = true
  try {
    listing.value = await salesApi.withdrawListing(listing.value.id)
  } catch (error) {
    console.error('Failed to withdraw listing:', error)
  } finally {
    publishing.value = false
  }
}

const viewerPhoneValid = ref(true)

const handleSubmitViewing = async () => {
  if (!listing.value || !viewerPhoneValid.value) return
  schedulingViewing.value = true
  try {
    await salesApi.scheduleViewing({
      listing_id: listing.value.id,
      engagement_id: props.engagement.id,
      viewer_name: viewingForm.value.viewer_name,
      viewer_phone: viewingForm.value.viewer_phone || undefined,
      scheduled_at: new Date(viewingForm.value.scheduled_at).toISOString(),
      viewing_type: viewingForm.value.viewing_type,
      agent_notes: viewingForm.value.agent_notes || undefined,
    })
    showViewingForm.value = false
    viewingForm.value = { viewer_name: '', viewer_phone: '', scheduled_at: '', viewing_type: 'in_person', agent_notes: '' }
    await loadViewings()
  } catch (error) {
    console.error('Failed to schedule viewing:', error)
  } finally {
    schedulingViewing.value = false
  }
}

const handleConfirmViewing = async (id: string) => {
  try {
    await salesApi.confirmViewing(id)
    await loadViewings()
  } catch (error) {
    console.error('Failed to confirm viewing:', error)
  }
}

const handleCompleteViewing = async (id: string) => {
  try {
    await salesApi.completeViewing(id, {})
    await loadViewings()
  } catch (error) {
    console.error('Failed to complete viewing:', error)
  }
}

const handleCancelViewing = async (id: string) => {
  try {
    await salesApi.cancelViewing(id)
    await loadViewings()
  } catch (error) {
    console.error('Failed to cancel viewing:', error)
  }
}

const handleMarkNoShow = async (id: string) => {
  try {
    await salesApi.markViewingNoShow(id)
    await loadViewings()
  } catch (error) {
    console.error('Failed to mark no-show:', error)
  }
}

const handleAcceptOffer = async (id: string) => {
  try {
    await salesApi.acceptOffer(id)
    await loadOffers()
  } catch (error) {
    console.error('Failed to accept offer:', error)
  }
}

const handleRejectOffer = async (id: string) => {
  try {
    await salesApi.rejectOffer(id)
    await loadOffers()
  } catch (error) {
    console.error('Failed to reject offer:', error)
  }
}

const handleCounterOffer = (id: string) => {
  // TODO: Open counter offer modal
  console.log('Counter offer:', id)
}

// Utility functions
const formatCurrency = (amount: MoneyAmount | undefined): string => {
  if (!amount) return '-'
  const currency = amount.currency || getDefaultCurrency()
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
  }).format(amount.amount)
}

const formatDateTime = (dateString: string | undefined) => _formatDateTime(dateString, locale.value)

const getStatusBadgeClass = (status: string): string => {
  const classes: Record<string, string> = {
    draft: 'bg-gray-100 text-gray-800',
    active: 'bg-green-100 text-green-800',
    paused: 'bg-yellow-100 text-yellow-800',
    sold: 'bg-blue-100 text-blue-800',
    expired: 'bg-red-100 text-red-800',
    withdrawn: 'bg-gray-100 text-gray-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

const getViewingStatusBadgeClass = (status: string): string => {
  const classes: Record<string, string> = {
    scheduled: 'bg-blue-100 text-blue-800',
    confirmed: 'bg-green-100 text-green-800',
    completed: 'bg-gray-100 text-gray-800',
    cancelled: 'bg-red-100 text-red-800',
    no_show: 'bg-yellow-100 text-yellow-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

const getOfferStatusBadgeClass = (status: string): string => {
  const classes: Record<string, string> = {
    pending: 'bg-yellow-100 text-yellow-800',
    accepted: 'bg-green-100 text-green-800',
    rejected: 'bg-red-100 text-red-800',
    countered: 'bg-blue-100 text-blue-800',
    withdrawn: 'bg-gray-100 text-gray-800',
    expired: 'bg-red-100 text-red-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}
</script>
