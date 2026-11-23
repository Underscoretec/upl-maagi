<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-red-50 rounded-lg">
            <svg class="w-6 h-6 text-red-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.security.title') }}</h3>
        </div>
        <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
          ✅ {{ t('configuration.security.badgeSecure') }}
        </span>
      </div>

      <!-- Success/Error Notifications -->
      <div v-if="notification.show" class="mb-4">
        <div
          :class="[
            'p-3 rounded-lg border flex items-start gap-2',
            notification.type === 'success' ? 'bg-green-50 border-green-200' : 'bg-red-50 border-red-200'
          ]"
        >
          <svg
            v-if="notification.type === 'success'"
            class="w-5 h-5 text-green-600 flex-shrink-0 mt-0.5"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <svg
            v-else
            class="w-5 h-5 text-red-600 flex-shrink-0 mt-0.5"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <div class="flex-1">
            <p :class="notification.type === 'success' ? 'text-green-800' : 'text-red-800'" class="text-sm font-medium">
              {{ notification.message }}
            </p>
          </div>
          <button
            @click="dismissNotification"
            :class="notification.type === 'success' ? 'text-green-600 hover:text-green-800' : 'text-red-600 hover:text-red-800'"
            class="flex-shrink-0"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
      </div>

      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-600">✅ {{ t('configuration.security.twoFaAvailable') }}</span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-600">✅ {{ t('configuration.security.sessionTimeout') }}</span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-600">✅ {{ t('configuration.security.auditLogsEnabled') }}</span>
        </div>
        <div class="pt-3 border-t border-gray-200">
          <p class="text-xs text-gray-500">{{ t('configuration.security.lastAudit') }}</p>
        </div>
      </div>

      <!-- Passkey Management Section -->
      <div class="mt-5 pt-5 border-t border-gray-200">
        <div class="flex items-center justify-between mb-3">
          <div class="flex items-center gap-2">
            <svg class="w-5 h-5 text-gray-700" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z" />
            </svg>
            <h4 class="text-sm font-semibold text-gray-900">{{ t('configuration.security.passkeysTitle') }}</h4>
          </div>
          <span v-if="!passkeySupported" class="text-xs text-gray-500">{{ t('configuration.security.notSupported') }}</span>
          <span v-else-if="loadingCredentials" class="text-xs text-gray-500">{{ t('configuration.security.loading') }}</span>
          <span v-else class="text-xs text-gray-600">{{ t('configuration.security.registered', credentials.length) }}</span>
        </div>

        <!-- WebAuthn Not Supported -->
        <div v-if="!passkeySupported" class="mb-3 p-3 bg-yellow-50 border border-yellow-200 rounded-lg">
          <p class="text-xs text-yellow-800">
            {{ t('configuration.security.browserNoSupport') }}
          </p>
        </div>

        <!-- Platform Authenticator Available Info -->
        <div v-else-if="platformAuthenticatorAvailable" class="mb-3 p-3 bg-blue-50 border border-blue-200 rounded-lg">
          <p class="text-xs text-blue-800">
            ✅ {{ t('configuration.security.biometricAvailable') }}
          </p>
        </div>

        <!-- Registered Passkeys List -->
        <div v-if="passkeySupported && credentials.length > 0" class="space-y-2 mb-3">
          <div
            v-for="credential in credentials"
            :key="credential.id"
            class="flex items-center justify-between p-3 bg-gray-50 rounded-lg border border-gray-200"
          >
            <div class="flex-1">
              <div class="flex items-center gap-2">
                <svg class="w-4 h-4 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
                <p class="text-sm font-medium text-gray-900">{{ credential.name }}</p>
              </div>
              <p class="text-xs text-gray-500 mt-1">
                {{ t('configuration.security.addedLabel') }} {{ formatDate(credential.createdAt) }}
                <span v-if="credential.lastUsedAt">
                  • {{ t('configuration.security.lastUsedLabel') }} {{ formatDate(credential.lastUsedAt) }}
                </span>
              </p>
            </div>
            <div class="flex items-center gap-2">
              <button
                @click="handleRenameCredential(credential)"
                class="p-1 text-gray-400 hover:text-blue-600 transition-colors"
                :title="t('configuration.security.renameTooltip')"
              >
                <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                </svg>
              </button>
              <button
                @click="handleDeleteCredential(credential)"
                class="p-1 text-gray-400 hover:text-red-600 transition-colors"
                :title="t('configuration.security.deleteTooltip')"
                :disabled="deletingCredentialId === credential.id"
              >
                <svg v-if="deletingCredentialId === credential.id" class="w-4 h-4 animate-spin" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                </svg>
              </button>
            </div>
          </div>
        </div>

        <!-- No Passkeys Message -->
        <div v-else-if="passkeySupported && !loadingCredentials" class="mb-3 p-3 bg-gray-50 border border-gray-200 rounded-lg">
          <p class="text-xs text-gray-600">
            {{ t('configuration.security.noPasskeys') }}
          </p>
        </div>

        <!-- Add Passkey Button -->
        <button
          v-if="passkeySupported"
          @click="handleAddPasskey"
          :disabled="isRegistering"
          class="w-full px-4 py-2 text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 disabled:bg-blue-400 disabled:cursor-not-allowed rounded-lg flex items-center justify-center gap-2 transition-colors"
        >
          <svg v-if="isRegistering" class="w-4 h-4 animate-spin" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6" />
          </svg>
          {{ isRegistering ? t('configuration.security.registeringPasskey') : t('configuration.security.addPasskey') }}
        </button>

        <!-- View Full Security Settings -->
        <button
          class="w-full mt-3 text-sm font-medium text-blue-600 hover:text-blue-700 flex items-center justify-center gap-1"
          @click="handleViewSecurity"
        >
          {{ t('configuration.security.viewAllSettings') }}
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>
    </div>

    <!-- Add Passkey Modal -->
    <div
      v-if="showAddPasskeyModal"
      class="fixed inset-0 z-50 overflow-y-auto"
      aria-labelledby="add-passkey-modal-title"
      role="dialog"
      aria-modal="true"
    >
      <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
        <!-- Background overlay -->
        <div
          class="fixed inset-0 transition-opacity bg-gray-500 bg-opacity-75"
          aria-hidden="true"
          @click="cancelAddPasskey"
        ></div>

        <!-- Modal panel -->
        <div class="inline-block overflow-hidden text-left align-bottom transition-all transform bg-white rounded-lg shadow-xl sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
          <div class="px-4 pt-5 pb-4 bg-white sm:p-6 sm:pb-4">
            <div class="sm:flex sm:items-start">
              <div class="flex items-center justify-center flex-shrink-0 w-12 h-12 mx-auto bg-blue-100 rounded-full sm:mx-0 sm:h-10 sm:w-10">
                <svg class="w-6 h-6 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z" />
                </svg>
              </div>
              <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left flex-1">
                <h3 class="text-lg font-medium leading-6 text-gray-900" id="add-passkey-modal-title">
                  {{ t('configuration.security.addModal.title') }}
                </h3>
                <div class="mt-2">
                  <p class="text-sm text-gray-500">
                    {{ t('configuration.security.addModal.description') }}
                  </p>
                </div>
                <div class="mt-4">
                  <label for="new-passkey-name" class="block text-sm font-medium text-gray-700 mb-1">
                    {{ t('configuration.security.addModal.nameLabel') }}
                  </label>
                  <input
                    id="new-passkey-name"
                    v-model="newPasskeyName"
                    type="text"
                    class="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                    :placeholder="t('configuration.security.addModal.namePlaceholder')"
                    @keyup.enter="confirmAddPasskey"
                  />
                </div>
              </div>
            </div>
          </div>
          <div class="px-4 py-3 bg-gray-50 sm:px-6 sm:flex sm:flex-row-reverse gap-2">
            <button
              type="button"
              @click="confirmAddPasskey"
              :disabled="!newPasskeyName.trim() || isRegistering"
              class="inline-flex justify-center w-full px-4 py-2 text-base font-medium text-white bg-blue-600 border border-transparent rounded-md shadow-sm hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:ml-3 sm:w-auto sm:text-sm disabled:bg-blue-400 disabled:cursor-not-allowed"
            >
              {{ isRegistering ? t('configuration.security.addModal.registering') : t('configuration.security.addModal.continue') }}
            </button>
            <button
              type="button"
              @click="cancelAddPasskey"
              :disabled="isRegistering"
              class="inline-flex justify-center w-full px-4 py-2 mt-3 text-base font-medium text-gray-700 bg-white border border-gray-300 rounded-md shadow-sm hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:mt-0 sm:w-auto sm:text-sm disabled:cursor-not-allowed"
            >
              {{ t('configuration.security.addModal.cancel') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Delete Passkey Confirmation Modal -->
    <div
      v-if="showDeleteModal"
      class="fixed inset-0 z-50 overflow-y-auto"
      aria-labelledby="delete-modal-title"
      role="dialog"
      aria-modal="true"
    >
      <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
        <!-- Background overlay -->
        <div
          class="fixed inset-0 transition-opacity bg-gray-500 bg-opacity-75"
          aria-hidden="true"
          @click="cancelDelete"
        ></div>

        <!-- Modal panel -->
        <div class="inline-block overflow-hidden text-left align-bottom transition-all transform bg-white rounded-lg shadow-xl sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
          <div class="px-4 pt-5 pb-4 bg-white sm:p-6 sm:pb-4">
            <div class="sm:flex sm:items-start">
              <div class="flex items-center justify-center flex-shrink-0 w-12 h-12 mx-auto bg-red-100 rounded-full sm:mx-0 sm:h-10 sm:w-10">
                <svg class="w-6 h-6 text-red-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                </svg>
              </div>
              <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left flex-1">
                <h3 class="text-lg font-medium leading-6 text-gray-900" id="delete-modal-title">
                  {{ t('configuration.security.deleteModal.title') }}
                </h3>
                <div class="mt-2">
                  <p class="text-sm text-gray-500">
                    {{ t('configuration.security.deleteModal.message', { name: `"${credentialToDelete?.name}"` }) }}
                  </p>
                </div>
              </div>
            </div>
          </div>
          <div class="px-4 py-3 bg-gray-50 sm:px-6 sm:flex sm:flex-row-reverse gap-2">
            <button
              type="button"
              @click="confirmDelete"
              :disabled="deletingCredentialId !== null"
              class="inline-flex justify-center w-full px-4 py-2 text-base font-medium text-white bg-red-600 border border-transparent rounded-md shadow-sm hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 sm:ml-3 sm:w-auto sm:text-sm disabled:bg-red-400 disabled:cursor-not-allowed"
            >
              {{ deletingCredentialId !== null ? t('configuration.security.deleteModal.deleting') : t('configuration.security.deleteModal.confirm') }}
            </button>
            <button
              type="button"
              @click="cancelDelete"
              :disabled="deletingCredentialId !== null"
              class="inline-flex justify-center w-full px-4 py-2 mt-3 text-base font-medium text-gray-700 bg-white border border-gray-300 rounded-md shadow-sm hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:mt-0 sm:w-auto sm:text-sm disabled:cursor-not-allowed"
            >
              {{ t('configuration.security.deleteModal.cancel') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Rename Passkey Modal -->
    <div
      v-if="showRenameModal"
      class="fixed inset-0 z-50 overflow-y-auto"
      aria-labelledby="rename-modal-title"
      role="dialog"
      aria-modal="true"
    >
      <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
        <!-- Background overlay -->
        <div
          class="fixed inset-0 transition-opacity bg-gray-500 bg-opacity-75"
          aria-hidden="true"
          @click="cancelRename"
        ></div>

        <!-- Modal panel -->
        <div class="inline-block overflow-hidden text-left align-bottom transition-all transform bg-white rounded-lg shadow-xl sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
          <div class="px-4 pt-5 pb-4 bg-white sm:p-6 sm:pb-4">
            <div class="sm:flex sm:items-start">
              <div class="flex items-center justify-center flex-shrink-0 w-12 h-12 mx-auto bg-blue-100 rounded-full sm:mx-0 sm:h-10 sm:w-10">
                <svg class="w-6 h-6 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                </svg>
              </div>
              <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left flex-1">
                <h3 class="text-lg font-medium leading-6 text-gray-900" id="rename-modal-title">
                  {{ t('configuration.security.renameModal.title') }}
                </h3>
                <div class="mt-4">
                  <label for="credential-name" class="block text-sm font-medium text-gray-700 mb-1">
                    {{ t('configuration.security.renameModal.nameLabel') }}
                  </label>
                  <input
                    id="credential-name"
                    v-model="newCredentialName"
                    type="text"
                    class="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                    :placeholder="t('configuration.security.renameModal.namePlaceholder')"
                    @keyup.enter="handleConfirmRename"
                  />
                </div>
              </div>
            </div>
          </div>
          <div class="px-4 py-3 bg-gray-50 sm:px-6 sm:flex sm:flex-row-reverse gap-2">
            <button
              type="button"
              @click="handleConfirmRename"
              :disabled="!newCredentialName.trim() || isRenaming"
              class="inline-flex justify-center w-full px-4 py-2 text-base font-medium text-white bg-blue-600 border border-transparent rounded-md shadow-sm hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:ml-3 sm:w-auto sm:text-sm disabled:bg-blue-400 disabled:cursor-not-allowed"
            >
              {{ isRenaming ? t('configuration.security.renameModal.saving') : t('configuration.security.renameModal.save') }}
            </button>
            <button
              type="button"
              @click="cancelRename"
              :disabled="isRenaming"
              class="inline-flex justify-center w-full px-4 py-2 mt-3 text-base font-medium text-gray-700 bg-white border border-gray-300 rounded-md shadow-sm hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:mt-0 sm:w-auto sm:text-sm disabled:cursor-not-allowed"
            >
              {{ t('configuration.security.renameModal.cancel') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Security Settings Info Modal -->
    <div
      v-if="showSecurityInfoModal"
      class="fixed inset-0 z-50 overflow-y-auto"
      aria-labelledby="security-info-modal-title"
      role="dialog"
      aria-modal="true"
    >
      <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
        <!-- Background overlay -->
        <div
          class="fixed inset-0 transition-opacity bg-gray-500 bg-opacity-75"
          aria-hidden="true"
          @click="showSecurityInfoModal = false"
        ></div>

        <!-- Modal panel -->
        <div class="inline-block overflow-hidden text-left align-bottom transition-all transform bg-white rounded-lg shadow-xl sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
          <div class="px-4 pt-5 pb-4 bg-white sm:p-6 sm:pb-4">
            <div class="sm:flex sm:items-start">
              <div class="flex items-center justify-center flex-shrink-0 w-12 h-12 mx-auto bg-blue-100 rounded-full sm:mx-0 sm:h-10 sm:w-10">
                <svg class="w-6 h-6 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
              </div>
              <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left flex-1">
                <h3 class="text-lg font-medium leading-6 text-gray-900" id="security-info-modal-title">
                  {{ t('configuration.security.infoModal.title') }}
                </h3>
                <div class="mt-2">
                  <p class="text-sm text-gray-500">
                    {{ t('configuration.security.infoModal.description') }}
                  </p>
                  <p class="text-sm text-gray-500 mt-2">
                    {{ t('configuration.security.infoModal.managePasskeys') }}
                  </p>
                </div>
              </div>
            </div>
          </div>
          <div class="px-4 py-3 bg-gray-50 sm:px-6 sm:flex sm:flex-row-reverse">
            <button
              type="button"
              @click="showSecurityInfoModal = false"
              class="inline-flex justify-center w-full px-4 py-2 text-base font-medium text-white bg-blue-600 border border-transparent rounded-md shadow-sm hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:ml-3 sm:w-auto sm:text-sm"
            >
              {{ t('configuration.security.infoModal.gotIt') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { passkeyService, type PasskeyCredential } from '@/services/passkey.service'
import { useAuthStore } from '@/stores/auth'
import { formatCalendarDate } from '@/utils/date'

const { t } = useI18n()
const authStore = useAuthStore()

// State
const passkeySupported = ref(false)
const platformAuthenticatorAvailable = ref(false)
const credentials = ref<PasskeyCredential[]>([])
const loadingCredentials = ref(true)
const isRegistering = ref(false)
const deletingCredentialId = ref<string | null>(null)

// Modal states
const showRenameModal = ref(false)
const showDeleteModal = ref(false)
const showAddPasskeyModal = ref(false)
const showSecurityInfoModal = ref(false)

// Data for modals
const selectedCredential = ref<PasskeyCredential | null>(null)
const credentialToDelete = ref<PasskeyCredential | null>(null)
const newCredentialName = ref('')
const newPasskeyName = ref('')
const isRenaming = ref(false)

// Notification state
const notification = ref({
  show: false,
  type: 'success' as 'success' | 'error',
  message: ''
})

let notificationTimeout: number | null = null

// Check WebAuthn support on mount
onMounted(async () => {
  try {
    passkeySupported.value = passkeyService.isSupported()

    if (passkeySupported.value) {
      platformAuthenticatorAvailable.value = await passkeyService.isPlatformAuthenticatorAvailable()
      await loadCredentials()
    }
  } catch (error) {
    console.error('Failed to check passkey support:', error)
  }
})

// Notification helper functions
function showNotification(type: 'success' | 'error', message: string) {
  if (notificationTimeout) {
    clearTimeout(notificationTimeout)
  }

  notification.value = {
    show: true,
    type,
    message
  }

  // Auto-dismiss after 5 seconds
  notificationTimeout = window.setTimeout(() => {
    dismissNotification()
  }, 5000)
}

function dismissNotification() {
  notification.value.show = false
  if (notificationTimeout) {
    clearTimeout(notificationTimeout)
    notificationTimeout = null
  }
}

// Load user's registered passkeys
async function loadCredentials() {
  try {
    loadingCredentials.value = true
    credentials.value = await passkeyService.getCredentials()
  } catch (error: any) {
    console.error('Failed to load credentials:', error)
    // Don't show error for 401 (user not authenticated yet)
    if (error.response?.status !== 401) {
      showNotification('error', `Failed to load passkeys: ${error.message}`)
    }
  } finally {
    loadingCredentials.value = false
  }
}

// Handle adding a new passkey - show modal first
function handleAddPasskey() {
  const user = authStore.user
  if (!user) {
    showNotification('error', 'User not authenticated')
    return
  }

  // Reset and show the add passkey modal
  newPasskeyName.value = ''
  showAddPasskeyModal.value = true
}

// Cancel add passkey modal
function cancelAddPasskey() {
  if (!isRegistering.value) {
    showAddPasskeyModal.value = false
    newPasskeyName.value = ''
  }
}

// Confirm and proceed with passkey registration
async function confirmAddPasskey() {
  const user = authStore.user
  if (!user || !newPasskeyName.value.trim()) {
    return
  }

  try {
    isRegistering.value = true

    const deviceName = newPasskeyName.value.trim()

    // Step 1: Begin authenticated registration - user info is extracted from JWT on the server
    console.log('[Passkey] Step 1: Beginning authenticated registration...')
    const { options, sessionId } = await passkeyService.beginAuthenticatedRegistration()
    console.log('[Passkey] Step 1 complete. Session ID:', sessionId)

    // Step 2: Create credential using browser WebAuthn API
    console.log('[Passkey] Step 2: Creating credential with WebAuthn API...')
    const credential = await passkeyService.createCredential(options)
    console.log('[Passkey] Step 2 complete. Credential ID:', credential.id)

    // Step 3: Complete registration with server
    console.log('[Passkey] Step 3: Finishing registration on server...')
    const result = await passkeyService.finishAuthenticatedRegistration(
      sessionId,
      credential,
      deviceName
    )
    console.log('[Passkey] Step 3 complete. Result:', result)

    // Close modal and reload credentials list
    showAddPasskeyModal.value = false
    newPasskeyName.value = ''
    await loadCredentials()

    showNotification('success', 'Passkey registered successfully! You can now use it to sign in.')
  } catch (error: any) {
    console.error('[Passkey] Registration failed at some step:', error)
    console.error('[Passkey] Error details:', {
      name: error.name,
      message: error.message,
      response: error.response?.data,
      status: error.response?.status
    })
    showNotification('error', `Failed to register passkey: ${error.message}`)
  } finally {
    isRegistering.value = false
  }
}

// Handle deleting a passkey - show confirmation modal
function handleDeleteCredential(credential: PasskeyCredential) {
  credentialToDelete.value = credential
  showDeleteModal.value = true
}

// Cancel delete operation
function cancelDelete() {
  if (deletingCredentialId.value === null) {
    showDeleteModal.value = false
    credentialToDelete.value = null
  }
}

// Confirm delete operation
async function confirmDelete() {
  if (!credentialToDelete.value) {
    return
  }

  try {
    deletingCredentialId.value = credentialToDelete.value.id
    await passkeyService.deleteCredential(credentialToDelete.value.id)

    // Close modal and reload credentials
    showDeleteModal.value = false
    const deletedName = credentialToDelete.value.name
    credentialToDelete.value = null

    await loadCredentials()
    showNotification('success', `Passkey "${deletedName}" has been deleted successfully.`)
  } catch (error: any) {
    console.error('Failed to delete credential:', error)
    showNotification('error', `Failed to delete passkey: ${error.message}`)
  } finally {
    deletingCredentialId.value = null
  }
}

// Handle renaming a passkey
function handleRenameCredential(credential: PasskeyCredential) {
  selectedCredential.value = credential
  newCredentialName.value = credential.name
  showRenameModal.value = true
}

// Cancel rename operation
function cancelRename() {
  if (!isRenaming.value) {
    showRenameModal.value = false
    selectedCredential.value = null
    newCredentialName.value = ''
  }
}

// Confirm rename operation
async function handleConfirmRename() {
  if (!selectedCredential.value || !newCredentialName.value.trim()) {
    return
  }

  try {
    isRenaming.value = true
    const oldName = selectedCredential.value.name
    const newName = newCredentialName.value.trim()

    await passkeyService.renameCredential(
      selectedCredential.value.id,
      newName
    )

    // Close modal and reload credentials
    showRenameModal.value = false
    selectedCredential.value = null
    newCredentialName.value = ''

    await loadCredentials()
    showNotification('success', `Passkey renamed from "${oldName}" to "${newName}".`)
  } catch (error: any) {
    console.error('Failed to rename credential:', error)
    showNotification('error', `Failed to rename passkey: ${error.message}`)
  } finally {
    isRenaming.value = false
  }
}

// Navigate to security settings (placeholder for future implementation)
function handleViewSecurity() {
  // Show info modal instead of alert
  showSecurityInfoModal.value = true
}

// Format date for display
function formatDate(dateString: string): string {
  const result = formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
  return result === '-' ? dateString : result
}
</script>

<style scoped>
/* Additional styles if needed */
</style>
