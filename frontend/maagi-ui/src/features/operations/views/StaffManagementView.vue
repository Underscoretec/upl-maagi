<template>
  <div class="staff-management-view min-h-screen bg-gray-50">
    <!-- Invitations hub header + tabs -->
    <div class="bg-white border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-6">
        <h1 class="text-3xl font-bold text-gray-900">{{ t('invitations.hub.title') }}</h1>
        <p class="mt-2 text-sm text-gray-600">{{ t('invitations.hub.subtitle') }}</p>
        <nav class="mt-6 -mb-px flex gap-6 overflow-x-auto" :aria-label="t('invitations.hub.tabsAria')">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            type="button"
            @click="activeTab = tab.key"
            :class="[
              activeTab === tab.key
                ? 'border-blue-600 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
              'whitespace-nowrap border-b-2 py-3 px-1 text-sm font-medium focus:outline-none'
            ]">
            {{ t(tab.labelKey) }}
          </button>
        </nav>
      </div>
    </div>

    <!-- Staff panel -->
    <div v-show="activeTab === 'staff'">
    <!-- Page Header -->
    <div class="bg-white border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
        <div class="flex items-center justify-between">
          <div>
            <h1 class="text-3xl font-bold text-gray-900">{{ t('staff.title') }}</h1>
            <p class="mt-2 text-sm text-gray-600">
              {{ t('staff.subtitle') }}
            </p>
          </div>
          <button
            @click="showInviteModal = true"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500">
            <svg class="w-5 h-5 mr-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6" />
            </svg>
            {{ t('staff.inviteMember') }}
          </button>
        </div>

        <!-- Stats -->
        <div class="mt-6 grid grid-cols-1 gap-5 sm:grid-cols-4">
          <div class="bg-blue-50 overflow-hidden rounded-lg px-4 py-3">
            <div class="text-sm font-medium text-blue-600">{{ t('staff.stats.totalMembers') }}</div>
            <div class="mt-1 text-2xl font-semibold text-blue-900">{{ totalUsers }}</div>
          </div>
          <div class="bg-green-50 overflow-hidden rounded-lg px-4 py-3">
            <div class="text-sm font-medium text-green-600">{{ t('staff.stats.active') }}</div>
            <div class="mt-1 text-2xl font-semibold text-green-900">{{ activeUsers }}</div>
          </div>
          <div class="bg-yellow-50 overflow-hidden rounded-lg px-4 py-3">
            <div class="text-sm font-medium text-yellow-600">{{ t('staff.stats.pending') }}</div>
            <div class="mt-1 text-2xl font-semibold text-yellow-900">{{ pendingUsersCount }}</div>
          </div>
          <div class="bg-gray-50 overflow-hidden rounded-lg px-4 py-3">
            <div class="text-sm font-medium text-gray-600">{{ t('staff.stats.inactive') }}</div>
            <div class="mt-1 text-2xl font-semibold text-gray-900">{{ inactiveUsers }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Filters and Search -->
      <div class="bg-white rounded-lg shadow mb-6 p-4">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-4">
          <!-- Search -->
          <div class="sm:col-span-2">
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('staff.filters.searchLabel') }}</label>
            <input
              v-model="searchQuery"
              type="text"
              :placeholder="t('staff.filters.searchPlaceholder')"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              @input="debouncedSearch">
          </div>

          <!-- Status Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('staff.filters.statusLabel') }}</label>
            <select
              v-model="filters.status"
              @change="fetchUsers"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm">
              <option value="">{{ t('staff.filters.allStatuses') }}</option>
              <option value="active">{{ t('staff.statuses.active') }}</option>
              <option value="pending">{{ t('staff.statuses.pending') }}</option>
              <option value="invited">{{ t('staff.statuses.invited') }}</option>
              <option value="inactive">{{ t('staff.statuses.inactive') }}</option>
              <option value="suspended">{{ t('staff.statuses.suspended') }}</option>
            </select>
          </div>

          <!-- Role Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('staff.filters.roleLabel') }}</label>
            <select
              v-model="filters.role"
              @change="fetchUsers"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm">
              <option value="">{{ t('staff.filters.allRoles') }}</option>
              <option v-for="role in assignableRoles" :key="role.id" :value="role.id">
                {{ t(`team.invitations.roles.${role.slug}`, role.name) }}
              </option>
            </select>
          </div>
        </div>
      </div>

      <!-- User Table -->
      <div class="bg-white shadow rounded-lg overflow-hidden">
        <div v-if="isLoading" class="p-8 text-center">
          <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
          <p class="mt-2 text-sm text-gray-600">{{ t('staff.loading') }}</p>
        </div>

        <div v-else-if="allMembers.length === 0" class="p-8 text-center">
          <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z" />
          </svg>
          <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('staff.empty.title') }}</h3>
          <p class="mt-1 text-sm text-gray-500">{{ t('staff.empty.description') }}</p>
          <div class="mt-6">
            <button
              @click="showInviteModal = true"
              class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700">
              <svg class="w-5 h-5 mr-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6" />
              </svg>
              {{ t('staff.inviteFirstMember') }}
            </button>
          </div>
        </div>

        <div v-else>
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('staff.table.member') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('staff.table.role') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('staff.table.status') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('staff.table.lastActive') }}
                </th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider w-24">
                  {{ t('staff.table.actions') }}
                </th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr v-for="member in allMembers" :key="member.id" class="hover:bg-gray-50">
                <td class="px-6 py-4">
                  <div class="flex items-center min-w-0">
                    <div class="flex-shrink-0 h-10 w-10">
                      <div
                        :class="member.isInvitation ? 'bg-yellow-100' : 'bg-blue-100'"
                        class="h-10 w-10 rounded-full flex items-center justify-center">
                        <span
                          :class="member.isInvitation ? 'text-yellow-600' : 'text-blue-600'"
                          class="text-sm font-medium">{{ member.initials }}</span>
                      </div>
                    </div>
                    <div class="ml-4 min-w-0">
                      <div class="text-sm font-medium text-gray-900 truncate">
                        {{ member.fullName }}
                      </div>
                      <div class="text-sm text-gray-500 truncate">{{ member.email }}</div>
                      <span v-if="member.isInvitation" class="text-xs text-yellow-600">{{ t('staff.invitationPending') }}</span>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div v-if="member.roles && member.roles.length > 0" class="flex flex-wrap gap-1">
                    <span
                      v-for="role in member.roles.slice(0, 2)"
                      :key="role.id"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                      {{ t(`team.invitations.roles.${role.slug}`, role.name) }}
                    </span>
                    <span
                      v-if="member.roles.length > 2"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800">
                      +{{ member.roles.length - 2 }}
                    </span>
                  </div>
                  <span v-else class="text-sm text-gray-400">{{ t('staff.noRoleAssigned') }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    :class="getStatusClass(member.status)"
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium">
                    {{ getStatusLabel(member.status) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ member.isInvitation ? t('staff.awaitingResponse') : formatDate(member.lastLoginAt) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium w-24 flex-shrink-0">
                  <div class="flex items-center justify-end gap-2">
                    <template v-if="member.isInvitation">
                      <!-- Resend invitation -->
                      <button
                        @click="resendInvitation(member.invitationId)"
                        :disabled="resendingId === member.invitationId"
                        class="inline-flex items-center p-1.5 rounded-md text-blue-600 hover:bg-blue-50 hover:text-blue-800 transition-colors disabled:opacity-50"
                        :title="t('staff.tooltips.resendInvitation')">
                        <svg v-if="resendingId === member.invitationId" class="animate-spin w-4 h-4" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                          <path stroke-linecap="round" stroke-linejoin="round" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                        </svg>
                      </button>
                      <!-- Revoke invitation -->
                      <button
                        @click="promptRevokeInvitation(member.invitationId, member.email)"
                        :disabled="revokingId === member.invitationId"
                        class="inline-flex items-center p-1.5 rounded-md text-red-500 hover:bg-red-50 hover:text-red-700 transition-colors disabled:opacity-50"
                        :title="t('staff.tooltips.revokeInvitation')">
                        <svg v-if="revokingId === member.invitationId" class="animate-spin w-4 h-4" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                          <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
                        </svg>
                      </button>
                    </template>
                    <template v-else>
                      <!-- Edit user -->
                      <button
                        @click="editUser(member)"
                        class="inline-flex items-center p-1.5 rounded-md text-blue-600 hover:bg-blue-50 hover:text-blue-800 transition-colors"
                        :title="t('staff.tooltips.editUser')">
                        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                          <path stroke-linecap="round" stroke-linejoin="round" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                        </svg>
                      </button>
                      <!-- More actions dropdown -->
                      <div class="relative" ref="menuRefs">
                        <button
                          @click.stop="toggleUserMenu(member.id)"
                          class="inline-flex items-center p-1.5 rounded-md text-gray-400 hover:bg-gray-100 hover:text-gray-600 transition-colors"
                          :title="t('staff.tooltips.moreActions')">
                          <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                            <path d="M10 6a2 2 0 110-4 2 2 0 010 4zM10 12a2 2 0 110-4 2 2 0 010 4zM10 18a2 2 0 110-4 2 2 0 010 4z" />
                          </svg>
                        </button>
                        <div
                          v-if="activeMenuId === member.id"
                          class="absolute right-0 mt-1 w-48 bg-white rounded-md shadow-lg ring-1 ring-black ring-opacity-5 z-50">
                          <div class="py-1">
                            <button
                              @click="deactivateUser(member)"
                              class="flex items-center w-full px-4 py-2 text-sm text-gray-700 hover:bg-gray-100">
                              <svg class="w-4 h-4 mr-2 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
                              </svg>
                              {{ member.status === 'active' ? t('staff.actions.deactivate') : t('staff.actions.activate') }}
                            </button>
                            <button
                              @click="resetPassword(member)"
                              class="flex items-center w-full px-4 py-2 text-sm text-gray-700 hover:bg-gray-100">
                              <svg class="w-4 h-4 mr-2 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z" />
                              </svg>
                              {{ t('staff.actions.resetPassword') }}
                            </button>
                          </div>
                        </div>
                      </div>
                    </template>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>

          <!-- Pagination -->
          <div class="bg-white px-4 py-3 flex items-center justify-between border-t border-gray-200 sm:px-6">
            <div class="flex-1 flex justify-between sm:hidden">
              <button
                @click="previousPage"
                :disabled="currentPage === 1"
                class="relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50">
                {{ t('staff.pagination.previous') }}
              </button>
              <button
                @click="nextPage"
                :disabled="!hasMore"
                class="ml-3 relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50">
                {{ t('staff.pagination.next') }}
              </button>
            </div>
            <div class="hidden sm:flex-1 sm:flex sm:items-center sm:justify-between">
              <div>
                <p class="text-sm text-gray-700">
                  {{ t('staff.pagination.showing') }}
                  <span class="font-medium">{{ (currentPage - 1) * pageSize + 1 }}</span>
                  {{ t('staff.pagination.to') }}
                  <span class="font-medium">{{ Math.min(currentPage * pageSize, totalUsers) }}</span>
                  {{ t('staff.pagination.of') }}
                  <span class="font-medium">{{ totalUsers }}</span>
                  {{ t('staff.pagination.results') }}
                </p>
              </div>
              <div>
                <nav class="relative z-0 inline-flex rounded-md shadow-sm -space-x-px" aria-label="Pagination">
                  <button
                    @click="previousPage"
                    :disabled="currentPage === 1"
                    class="relative inline-flex items-center px-2 py-2 rounded-l-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50">
                    {{ t('staff.pagination.previous') }}
                  </button>
                  <button
                    @click="nextPage"
                    :disabled="!hasMore"
                    class="relative inline-flex items-center px-2 py-2 rounded-r-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50">
                    {{ t('staff.pagination.next') }}
                  </button>
                </nav>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    </div>
    <!-- /Staff panel -->

    <!-- Owners panel -->
    <div v-show="activeTab === 'owners'">
      <PartyInvitationsPanel party-type="owner" />
    </div>

    <!-- Renters panel -->
    <div v-show="activeTab === 'renters'">
      <PartyInvitationsPanel party-type="renter" />
    </div>

    <!-- Vendors panel (infra-ready, not active yet) -->
    <div v-show="activeTab === 'vendors'">
      <PartyInvitationsPanel party-type="vendor" />
    </div>

    <!-- Team Invitation Modal (reuses existing email-based invitation system) -->
    <TeamInvitationModal
      :is-open="showInviteModal"
      @close="closeInviteModal"
      @success="handleInvitationSuccess"
    />

    <!-- Revoke Invitation Confirmation Modal -->
    <ConfirmationModal
      :visible="showRevokeModal"
      :title="t('staff.revokeModal.title')"
      :message="t('staff.revokeModal.message', { email: revokeTargetEmail })"
      :confirm-text="t('staff.revokeModal.confirm')"
      :cancel-text="t('staff.revokeModal.cancel')"
      variant="danger"
      @confirm="confirmRevokeInvitation"
      @cancel="cancelRevokeInvitation"
    />

    <!-- Edit User Modal -->
    <div v-if="showEditModal" class="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50 flex items-center justify-center p-4" @click.self="closeEditModal">
      <div class="relative bg-white rounded-lg shadow-xl max-w-2xl w-full max-h-[90vh] overflow-y-auto">
        <!-- Modal Header -->
        <div class="sticky top-0 bg-white border-b border-gray-200 px-6 py-4 flex items-center justify-between">
          <div>
            <h3 class="text-lg font-semibold text-gray-900">{{ t('staff.editModal.title') }}</h3>
            <p class="text-sm text-gray-500 mt-1">{{ t('staff.editModal.subtitle') }}</p>
          </div>
          <button
            @click="closeEditModal"
            class="text-gray-400 hover:text-gray-500 focus:outline-none">
            <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <!-- Modal Body -->
        <form @submit.prevent="handleEditSubmit" class="px-6 py-4">
          <div class="space-y-4">
            <!-- Email (read-only) -->
            <div>
              <label for="edit-email" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('staff.editModal.emailLabel') }}
              </label>
              <input
                id="edit-email"
                v-model="editForm.email"
                type="email"
                readonly
                class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm bg-gray-50 text-gray-500 cursor-not-allowed"
              />
              <p class="mt-1 text-xs text-gray-500">{{ t('staff.editModal.emailReadOnly') }}</p>
            </div>

            <!-- First Name & Last Name -->
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label for="edit-first-name" class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('staff.editModal.firstNameLabel') }} <span class="text-red-500">*</span>
                </label>
                <input
                  id="edit-first-name"
                  v-model="editForm.firstName"
                  type="text"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                  :disabled="editLoading"
                />
                <p v-if="editErrors.firstName" class="mt-1 text-sm text-red-600">{{ editErrors.firstName }}</p>
              </div>
              <div>
                <label for="edit-last-name" class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('staff.editModal.lastNameLabel') }} <span class="text-red-500">*</span>
                </label>
                <input
                  id="edit-last-name"
                  v-model="editForm.lastName"
                  type="text"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                  :disabled="editLoading"
                />
                <p v-if="editErrors.lastName" class="mt-1 text-sm text-red-600">{{ editErrors.lastName }}</p>
              </div>
            </div>

            <!-- Phone -->
            <div>
              <label for="edit-phone" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('staff.editModal.phoneLabel') }}
              </label>
              <input
                id="edit-phone"
                v-model="editForm.phone"
                type="tel"
                class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                placeholder="+1 (555) 123-4567"
                :disabled="editLoading"
              />
            </div>

            <!-- Role Selection -->
            <div>
              <label for="edit-role" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('staff.editModal.roleLabel') }} <span class="text-red-500">*</span>
              </label>
              <select
                id="edit-role"
                v-model="editForm.roleId"
                required
                class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                :disabled="editLoading || assignableRoles.length === 0">
                <option value="">{{ t('staff.editModal.selectRole') }}</option>
                <option v-for="role in assignableRoles" :key="role.id" :value="role.id">
                  {{ t(`team.invitations.roles.${role.slug}`, role.name) }}
                </option>
              </select>
              <p v-if="editErrors.roleId" class="mt-1 text-sm text-red-600">{{ editErrors.roleId }}</p>
            </div>

            <!-- Status -->
            <div>
              <label for="edit-status" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('staff.editModal.statusLabel') }} <span class="text-red-500">*</span>
              </label>
              <select
                id="edit-status"
                v-model="editForm.status"
                required
                class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                :disabled="editLoading">
                <option value="">{{ t('staff.editModal.selectStatus') }}</option>
                <option value="active">{{ t('staff.statuses.active') }}</option>
                <option value="inactive">{{ t('staff.statuses.inactive') }}</option>
                <option value="suspended">{{ t('staff.statuses.suspended') }}</option>
                <option value="pending">{{ t('staff.statuses.pending') }}</option>
                <option value="invited">{{ t('staff.statuses.invited') }}</option>
              </select>
              <p v-if="editErrors.status" class="mt-1 text-sm text-red-600">{{ editErrors.status }}</p>
            </div>
          </div>

          <!-- Error Message -->
          <div v-if="editErrors.general" class="mt-4 p-3 bg-red-50 border border-red-200 rounded-md">
            <p class="text-sm text-red-800">{{ editErrors.general }}</p>
          </div>

          <!-- Success Message -->
          <div v-if="editSuccess" class="mt-4 p-3 bg-green-50 border border-green-200 rounded-md">
            <p class="text-sm text-green-800">{{ editSuccess }}</p>
          </div>

          <!-- Modal Footer -->
          <div class="mt-6 flex items-center justify-end gap-3 pt-4 border-t border-gray-200">
            <button
              type="button"
              @click="closeEditModal"
              class="px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              :disabled="editLoading">
              {{ t('staff.editModal.cancel') }}
            </button>
            <button
              type="submit"
              class="px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed inline-flex items-center"
              :disabled="editLoading">
              <svg v-if="editLoading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ editLoading ? t('staff.editModal.saving') : t('staff.editModal.saveChanges') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { formatTimestamp } from '@/utils/date'
import { userManagementApi } from '@/services/userManagementApi'
import { teamInvitationService } from '@/services/teamInvitation.service'
import { useToast } from '@/composables/useToast'
import TeamInvitationModal from '@/components/team/TeamInvitationModal.vue'
import ConfirmationModal from '@/components/common/ConfirmationModal.vue'
import PartyInvitationsPanel from '@/features/operations/components/PartyInvitationsPanel.vue'
import type { TeamInvitation } from '@/types/teamInvitation'

const { t } = useI18n()
const { success: toastSuccess, error: toastError } = useToast()

const route = useRoute()

// Invitations hub tabs — the Staff tab holds the existing staff management
// screen; Owners/Renters/Vendors are party-type-aware invitation panels over
// the unified invitation surface.
type HubTab = 'staff' | 'owners' | 'renters' | 'vendors'
const activeTab = ref<HubTab>('staff')
const tabs: Array<{ key: HubTab; labelKey: string }> = [
  { key: 'staff', labelKey: 'invitations.tabs.staff' },
  { key: 'owners', labelKey: 'invitations.tabs.owners' },
  { key: 'renters', labelKey: 'invitations.tabs.renters' },
  { key: 'vendors', labelKey: 'invitations.tabs.vendors' }
]

// State
const isLoading = ref(true)
const users = ref<any[]>([])
const pendingInvitations = ref<TeamInvitation[]>([])
const roles = ref<any[]>([])
// Assignable roles = every agency-category role the backend returns (permission-
// filtered server-side), excluding system roles. Dynamic — new agency roles
// (e.g. collections_agent, agency_staff) appear automatically, no hardcoded list.
const assignableRoles = computed(() =>
  roles.value.filter((role) => String(role.category || '').toLowerCase() === 'agency' && !role.isSystemRole)
)

const totalUsers = ref(0)
const currentPage = ref(1)
const pageSize = ref(20)
const hasMore = ref(false)
const searchQuery = ref('')
const filters = ref({
  status: '',
  role: ''
})
const showInviteModal = ref(false)
const activeMenuId = ref<string | null>(null)
const resendingId = ref<string | null>(null)
const revokingId = ref<string | null>(null)
const showRevokeModal = ref(false)
const revokeTargetId = ref<string | null>(null)
const revokeTargetEmail = ref('')

// Edit form state
const showEditModal = ref(false)
const editForm = ref({
  id: '',
  email: '',
  firstName: '',
  lastName: '',
  phone: '',
  roleId: '',
  status: ''
})
const editLoading = ref(false)
const editErrors = ref<Record<string, string>>({})
const editSuccess = ref('')

// Look up a role's display name from slug, falling back to a formatted slug
function getRoleDisplayName(slug: string): string {
  const found = roles.value.find((r: any) => r.slug === slug)
  if (found) return found.name
  // Fallback: convert slug to title case (e.g. "leasing_agent" → "Leasing Agent")
  return slug.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase())
}

// Computed - combine users and pending invitations for display
const allMembers = computed(() => {
  // Convert pending invitations to user-like objects for unified display
  const invitedMembers = pendingInvitations.value
    .filter(inv => inv.status === 'pending')
    .map(inv => ({
      id: `invitation-${inv.id}`,
      invitationId: inv.id,
      email: inv.email,
      fullName: inv.email, // Use email as name since they haven't registered yet
      firstName: '',
      lastName: '',
      initials: inv.email.substring(0, 2).toUpperCase(),
      status: 'invited',
      roles: inv.role ? [{ id: inv.role, name: getRoleDisplayName(inv.role), slug: inv.role }] : [],
      lastActiveAt: null,
      lastLoginAt: null,
      createdAt: inv.createdAt,
      isInvitation: true
    }))

  // Combine users and invited members
  return [...users.value, ...invitedMembers]
})

const activeUsers = computed(() => users.value.filter(u => u.status === 'active').length)
const pendingUsersCount = computed(() => {
  // Count users with pending status + pending invitations
  const pendingUserCount = users.value.filter(u => u.status === 'pending').length
  const pendingInvCount = pendingInvitations.value.filter(inv => inv.status === 'pending').length
  return pendingUserCount + pendingInvCount
})
const inactiveUsers = computed(() => users.value.filter(u => u.status === 'inactive' || u.status === 'suspended').length)

// Methods
async function fetchUsers() {
  isLoading.value = true
  try {
    const filterObj: any = {}

    if (searchQuery.value) {
      filterObj.search = searchQuery.value
    }

    if (filters.value.status) {
      filterObj.status = [filters.value.status]
    }

    if (filters.value.role) {
      filterObj.roles = [filters.value.role]
    }

    const response = await userManagementApi.getUsers(
      filterObj,
      { field: 'created_at', direction: 'desc' },
      currentPage.value,
      pageSize.value
    )

    console.log('[StaffManagementView] API Response:', response)
    console.log('[StaffManagementView] Users:', response.users)
    console.log('[StaffManagementView] Total:', response.total)

    // Filter out external users (owners, renters, vendors) — they are managed via their own screens
    const EXTERNAL_PROFILES = ['OWNER_PORTAL', 'owner_portal', 'RENTER_PORTAL', 'renter_portal', 'VENDOR_PORTAL', 'vendor_portal']
    const EXTERNAL_ROLES = ['property_owner', 'tenant', 'renter', 'vendor', 'service_provider']
    const allUsers = response.users || []
    users.value = allUsers.filter((u: any) => {
      if (u.uiProfile && EXTERNAL_PROFILES.includes(u.uiProfile)) return false
      // Exclude users whose ONLY roles are external (e.g., owners with multiple roles should still be excluded
      // if all their roles are external)
      if (u.roles?.length > 0 && u.roles.every((r: any) => EXTERNAL_ROLES.includes(r.slug))) return false
      return true
    })
    totalUsers.value = users.value.length
    hasMore.value = response.hasMore || false
  } catch (error) {
    console.error('Failed to fetch users:', error)
  } finally {
    isLoading.value = false
  }
}

async function fetchRoles() {
  try {
    roles.value = await userManagementApi.getRoles()
  } catch (error) {
    console.error('Failed to fetch roles:', error)
  }
}

async function fetchInvitations() {
  try {
    // Fetch only pending invitations
    const invitations = await teamInvitationService.listInvitations({ status: 'pending' })
    console.log('[StaffManagementView] Invitations:', invitations)
    pendingInvitations.value = invitations || []
  } catch (error) {
    console.error('Failed to fetch invitations:', error)
    pendingInvitations.value = []
  }
}

async function resendInvitation(invitationId: string) {
  resendingId.value = invitationId
  try {
    await teamInvitationService.resendInvitation(invitationId)
    toastSuccess(t('staff.toasts.invitationResentMessage'), t('staff.toasts.invitationResentTitle'))
  } catch (error: any) {
    console.error('Failed to resend invitation:', error)
    toastError(error.message || t('staff.toasts.resendFailedMessage'), t('staff.toasts.resendFailedTitle'))
  } finally {
    resendingId.value = null
  }
}

function promptRevokeInvitation(invitationId: string, email: string) {
  revokeTargetId.value = invitationId
  revokeTargetEmail.value = email
  showRevokeModal.value = true
}

async function confirmRevokeInvitation() {
  if (!revokeTargetId.value) return
  revokingId.value = revokeTargetId.value
  showRevokeModal.value = false
  try {
    await teamInvitationService.revokeInvitation(revokeTargetId.value)
    // Remove from local list immediately so UI updates
    pendingInvitations.value = pendingInvitations.value.filter(inv => inv.id !== revokeTargetId.value)
    toastSuccess(
      t('staff.toasts.invitationRevokedMessage', { email: revokeTargetEmail.value }),
      t('staff.toasts.invitationRevokedTitle')
    )
  } catch (error: any) {
    console.error('Failed to revoke invitation:', error)
    toastError(error.message || t('staff.toasts.revokeFailedMessage'), t('staff.toasts.revokeFailedTitle'))
  } finally {
    revokingId.value = null
    revokeTargetId.value = null
    revokeTargetEmail.value = ''
  }
}

function cancelRevokeInvitation() {
  showRevokeModal.value = false
  revokeTargetId.value = null
  revokeTargetEmail.value = ''
}

let searchTimeout: NodeJS.Timeout
function debouncedSearch() {
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    currentPage.value = 1
    fetchUsers()
  }, 300)
}

function previousPage() {
  if (currentPage.value > 1) {
    currentPage.value--
    fetchUsers()
  }
}

function nextPage() {
  if (hasMore.value) {
    currentPage.value++
    fetchUsers()
  }
}

function editUser(user: any) {
  // Populate edit form with user data
  editForm.value = {
    id: user.id,
    email: user.email,
    firstName: user.firstName,
    lastName: user.lastName,
    phone: user.phone || '',
    roleId: user.roles && user.roles.length > 0 ? user.roles[0].id : '',
    status: user.status
  }
  showEditModal.value = true
}

function toggleUserMenu(memberId: string) {
  activeMenuId.value = activeMenuId.value === memberId ? null : memberId
}

function closeMenus() {
  activeMenuId.value = null
}

async function deactivateUser(member: any) {
  closeMenus()
  const newStatus = member.status === 'active' ? 'inactive' : 'active'
  const confirmKey = newStatus === 'active' ? 'staff.confirmations.activate' : 'staff.confirmations.deactivate'
  if (!confirm(t(confirmKey, { name: member.fullName }))) {
    return
  }
  try {
    await userManagementApi.updateUser(member.id, { status: newStatus })
    await fetchUsers()
  } catch (error) {
    const action = newStatus === 'active' ? 'activate' : 'deactivate'
    console.error(`Failed to ${action} user:`, error)
  }
}

async function resetPassword(member: any) {
  closeMenus()
  // TODO: Implement password reset API call
  alert(t('staff.confirmations.resetPassword', { email: member.email }))
}

function getStatusClass(status: string): string {
  const statusClasses: Record<string, string> = {
    active: 'bg-green-100 text-green-800',
    pending: 'bg-yellow-100 text-yellow-800',
    invited: 'bg-blue-100 text-blue-800',
    inactive: 'bg-gray-100 text-gray-800',
    suspended: 'bg-red-100 text-red-800'
  }
  return statusClasses[status] || 'bg-gray-100 text-gray-800'
}

function getStatusLabel(status: string): string {
  const key = `staff.statuses.${status}`
  const translated = t(key)
  // If t() returns the key itself (missing translation), fall back to the raw status value
  return translated !== key ? translated : status
}

// Invite modal functions (using TeamInvitationModal)
function closeInviteModal() {
  showInviteModal.value = false
}

async function handleInvitationSuccess() {
  // Refresh user list and invitations after successful invitation
  await Promise.all([fetchUsers(), fetchInvitations()])
  closeInviteModal()
}

// Edit user functions
function resetEditForm() {
  editForm.value = {
    id: '',
    email: '',
    firstName: '',
    lastName: '',
    phone: '',
    roleId: '',
    status: ''
  }
  editErrors.value = {}
  editSuccess.value = ''
}

function closeEditModal() {
  showEditModal.value = false
  setTimeout(() => {
    resetEditForm()
  }, 300) // Wait for modal close animation
}

async function handleEditSubmit() {
  // Reset previous errors and success
  editErrors.value = {}
  editSuccess.value = ''

  // Basic validation
  if (!editForm.value.firstName) {
    editErrors.value.firstName = t('staff.editModal.validation.firstNameRequired')
    return
  }
  if (!editForm.value.lastName) {
    editErrors.value.lastName = t('staff.editModal.validation.lastNameRequired')
    return
  }
  if (!editForm.value.roleId) {
    editErrors.value.roleId = t('staff.editModal.validation.roleRequired')
    return
  }
  if (!editForm.value.status) {
    editErrors.value.status = t('staff.editModal.validation.statusRequired')
    return
  }

  editLoading.value = true

  try {
    // Update user via API
    const updates = {
      firstName: editForm.value.firstName,
      lastName: editForm.value.lastName,
      phone: editForm.value.phone || undefined,
      roleIds: [editForm.value.roleId],
      status: editForm.value.status
    }

    await userManagementApi.updateUser(editForm.value.id, updates)

    // Show success message
    editSuccess.value = t('staff.toasts.userUpdatedSuccess', { email: editForm.value.email })

    // Refresh user list
    await fetchUsers()

    // Close modal after 2 seconds
    setTimeout(() => {
      closeEditModal()
    }, 2000)
  } catch (error: any) {
    console.error('Failed to update user:', error)
    editErrors.value.general = error.response?.data?.error || error.message || t('staff.toasts.updateFailedMessage')
  } finally {
    editLoading.value = false
  }
}

function formatDate(dateString?: string): string {
  if (!dateString) return t('staff.dates.never')

  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))

  if (diffDays === 0) return t('staff.dates.today')
  if (diffDays === 1) return t('staff.dates.yesterday')
  if (diffDays < 7) return t('staff.dates.daysAgo', { count: diffDays })
  if (diffDays < 30) return t('staff.dates.weeksAgo', { count: Math.floor(diffDays / 7) })

  return formatTimestamp(date)
}

// Close dropdown when clicking outside
function handleClickOutside(event: Event) {
  if (activeMenuId.value) {
    closeMenus()
  }
}

// Lifecycle
onMounted(async () => {
  document.addEventListener('click', handleClickOutside)

  // Deep-link a specific tab, e.g. /operations/staff?tab=owners
  const requestedTab = String(route.query.tab || '')
  if (tabs.some(tab => tab.key === requestedTab)) {
    activeTab.value = requestedTab as HubTab
  }

  // Check if we should open invite modal from query param
  if (route.query.action === 'invite') {
    showInviteModal.value = true
  }

  // Fetch initial data (users, roles, and pending invitations)
  await Promise.all([fetchUsers(), fetchRoles(), fetchInvitations()])
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>
