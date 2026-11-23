<template>
  <div class="min-h-screen bg-gray-50 flex flex-col justify-center py-12 sm:px-6 lg:px-8">
    <div class="sm:mx-auto sm:w-full sm:max-w-md">
      <!-- MAAGI Logo -->
      <div class="flex justify-center">
        <div class="text-4xl font-bold text-primary-600">MAAGI</div>
      </div>
    </div>

    <div class="mt-8 sm:mx-auto sm:w-full sm:max-w-md">
      <div class="bg-white py-8 px-4 shadow sm:rounded-lg sm:px-10">
        <!-- Loading State -->
        <div v-if="isValidating" class="text-center">
          <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mb-4"></div>
          <p class="text-gray-600">{{ t('team.invitations.accept.loading') }}</p>
        </div>

        <!-- Error State -->
        <div v-else-if="error" class="space-y-6">
          <div class="text-center">
            <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-red-100 mb-4">
              <svg
                class="h-6 w-6 text-red-600"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
                />
              </svg>
            </div>
            <h2 class="text-2xl font-bold text-gray-900 mb-2">
              {{ t('team.invitations.accept.errors.invalidToken') }}
            </h2>
            <p class="text-gray-600 mb-6">
              {{ error }}
            </p>
          </div>

          <div class="bg-blue-50 border border-blue-200 rounded-md p-4">
            <div class="flex">
              <div class="flex-shrink-0">
                <svg
                  class="h-5 w-5 text-blue-400"
                  fill="currentColor"
                  viewBox="0 0 20 20"
                >
                  <path
                    fill-rule="evenodd"
                    d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z"
                    clip-rule="evenodd"
                  />
                </svg>
              </div>
              <div class="ml-3">
                <p class="text-sm text-blue-700">
                  Please contact your administrator at
                  <a
                    v-if="invitation?.inviterName"
                    href="mailto:admin@example.com"
                    class="font-medium underline"
                  >
                    {{ invitation.inviterName }}
                  </a>
                  <span v-else class="font-medium">your organization</span>
                  for a new invitation.
                </p>
              </div>
            </div>
          </div>

          <div class="text-center">
            <a
              href="/login"
              class="text-primary-600 hover:text-primary-500 font-medium"
            >
              Back to Sign In
            </a>
          </div>
        </div>

        <!-- Valid State - Show Invitation Details and Form -->
        <div v-else-if="invitation" class="space-y-6">
          <!-- Invitation Details Card -->
          <div class="text-center">
            <h2 class="text-2xl font-bold text-gray-900 mb-2">
              {{ t('team.invitations.accept.title') }}
            </h2>
            <p class="text-lg text-gray-600">
              {{ t('team.invitations.accept.subtitle', { agencyName: invitation.organizationName }) }}
            </p>
          </div>

          <!-- Link Account panel — existing user, no extra auth needed -->
          <div v-if="invitation.existingUser && !invitation.requiresAuth" class="text-center space-y-4">
            <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-green-100">
              <svg class="h-6 w-6 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
            <h3 class="text-lg font-semibold text-gray-900">
              {{ t('team.invitations.accept.linkAccount.title') }}
            </h3>
            <p class="text-sm text-gray-600">
              {{ t('team.invitations.accept.linkAccount.description', { organization: invitation.organizationName }) }}
            </p>
            <!-- Accept error display -->
            <div v-if="acceptError" class="rounded-md bg-red-50 p-4 text-left">
              <div class="flex">
                <div class="flex-shrink-0">
                  <svg class="h-5 w-5 text-red-400" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                  </svg>
                </div>
                <div class="ml-3">
                  <p class="text-sm text-red-800">{{ acceptError }}</p>
                </div>
              </div>
            </div>
            <button
              type="button"
              :disabled="isAccepting"
              @click="handleLinkAccount"
              class="w-full flex justify-center items-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <svg v-if="isAccepting" class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ isAccepting ? t('team.invitations.accept.form.accepting') : t('team.invitations.accept.linkAccount.button') }}
            </button>
          </div>

          <!-- Auth required panel — existing passwordless user must sign in first -->
          <div v-else-if="invitation.existingUser && invitation.requiresAuth" class="text-center space-y-4">
            <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-blue-100">
              <svg class="h-6 w-6 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z" />
              </svg>
            </div>
            <h3 class="text-lg font-semibold text-gray-900">
              {{ t('team.invitations.accept.linkAccount.authRequired.title') }}
            </h3>
            <p class="text-sm text-gray-600">
              {{ t('team.invitations.accept.linkAccount.authRequired.description', { organization: invitation.organizationName }) }}
            </p>
            <router-link
              :to="{ name: 'login', query: { redirect: $route.fullPath } }"
              class="w-full flex justify-center items-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors"
            >
              {{ t('team.invitations.accept.linkAccount.authRequired.button') }}
            </router-link>
          </div>

          <!-- Standard registration flow — new user -->
          <template v-else>

          <!-- Role and Inviter Info -->
          <div class="bg-primary-50 border border-primary-200 rounded-lg p-4 space-y-2">
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-gray-700">Role:</span>
              <span class="text-sm font-semibold text-primary-700">{{ invitation.roleName }}</span>
            </div>
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-gray-700">Invited by:</span>
              <span class="text-sm text-gray-900">{{ invitation.inviterName }}</span>
            </div>
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-gray-700">Email:</span>
              <span class="text-sm text-gray-900">{{ invitation.email }}</span>
            </div>
          </div>

          <!-- User Information Form (always visible) -->
          <div class="space-y-4">
            <!-- Name fields info banner (shown when pre-populated from owner data) -->
            <div v-if="isNamePrePopulated" class="bg-blue-50 border border-blue-200 rounded-md p-3">
              <div class="flex items-start">
                <div class="flex-shrink-0">
                  <svg class="h-5 w-5 text-blue-400" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd" />
                  </svg>
                </div>
                <div class="ml-3">
                  <p class="text-sm text-blue-700">
                    {{ invitation.entityType && invitation.entityType !== 'individual'
                      ? t('team.invitations.accept.namePrePopulatedManager')
                      : t('team.invitations.accept.namePrePopulated')
                    }}
                  </p>
                </div>
              </div>
            </div>

            <div>
              <label for="firstName" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('team.invitations.accept.form.firstName') }}
              </label>
              <input
                id="firstName"
                v-model="formData.firstName"
                type="text"
                required
                :disabled="isAccepting || isRequestingMagicLink || isNamePrePopulated"
                :readonly="isNamePrePopulated"
                class="appearance-none block w-full px-3 py-2 border rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-primary-500 focus:border-primary-500 disabled:bg-gray-50 disabled:cursor-not-allowed"
                :class="[
                  validationErrors.firstName ? 'border-red-300' : 'border-gray-300',
                  isNamePrePopulated ? 'bg-gray-50 text-gray-600' : ''
                ]"
                :placeholder="t('team.invitations.accept.form.firstNamePlaceholder')"
              />
              <p v-if="validationErrors.firstName" class="mt-1 text-sm text-red-600">
                {{ validationErrors.firstName }}
              </p>
            </div>

            <div>
              <label for="lastName" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('team.invitations.accept.form.lastName') }}
              </label>
              <input
                id="lastName"
                v-model="formData.lastName"
                type="text"
                required
                :disabled="isAccepting || isRequestingMagicLink || isNamePrePopulated"
                :readonly="isNamePrePopulated"
                class="appearance-none block w-full px-3 py-2 border rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-primary-500 focus:border-primary-500 disabled:bg-gray-50 disabled:cursor-not-allowed"
                :class="[
                  validationErrors.lastName ? 'border-red-300' : 'border-gray-300',
                  isNamePrePopulated ? 'bg-gray-50 text-gray-600' : ''
                ]"
                :placeholder="t('team.invitations.accept.form.lastNamePlaceholder')"
              />
              <p v-if="validationErrors.lastName" class="mt-1 text-sm text-red-600">
                {{ validationErrors.lastName }}
              </p>
            </div>

            <!-- Email (Read-only) -->
            <div>
              <label for="email" class="block text-sm font-medium text-gray-700 mb-1">
                Email Address
              </label>
              <input
                id="email"
                :value="invitation.email"
                type="email"
                disabled
                class="appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm bg-gray-50 text-gray-500 cursor-not-allowed"
              />
            </div>
          </div>

          <!-- Authentication Method Tabs -->
          <div class="border-b border-gray-200">
            <nav class="-mb-px flex" aria-label="Authentication methods">
              <button
                type="button"
                @click="authMethod = 'password'"
                class="flex-1 whitespace-nowrap py-3 px-1 border-b-2 font-medium text-sm text-center transition-colors"
                :class="authMethod === 'password'
                  ? 'border-primary-500 text-primary-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'"
              >
                {{ t('team.invitations.accept.passwordTab') }}
              </button>
              <button
                type="button"
                @click="authMethod = 'passkey'"
                :disabled="!passkeySupported"
                class="flex-1 whitespace-nowrap py-3 px-1 border-b-2 font-medium text-sm text-center transition-colors"
                :class="[
                  authMethod === 'passkey'
                    ? 'border-primary-500 text-primary-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
                  !passkeySupported ? 'opacity-50 cursor-not-allowed' : ''
                ]"
                :title="!passkeySupported ? t('team.invitations.accept.passkey.notSupported') : ''"
              >
                {{ t('team.invitations.accept.passkeyTab') }}
              </button>
              <button
                type="button"
                @click="authMethod = 'magicLink'"
                class="flex-1 whitespace-nowrap py-3 px-1 border-b-2 font-medium text-sm text-center transition-colors"
                :class="authMethod === 'magicLink'
                  ? 'border-primary-500 text-primary-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'"
              >
                {{ t('team.invitations.accept.magicLinkTab') }}
              </button>
            </nav>
          </div>

          <!-- Password Authentication -->
          <form v-if="authMethod === 'password'" @submit.prevent="handlePasswordSubmit" class="space-y-4">
            <!-- Error Display -->
            <div v-if="acceptError" class="rounded-md bg-red-50 p-4">
              <div class="flex">
                <div class="flex-shrink-0">
                  <svg class="h-5 w-5 text-red-400" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                  </svg>
                </div>
                <div class="ml-3">
                  <p class="text-sm text-red-800">{{ acceptError }}</p>
                </div>
              </div>
            </div>

            <!-- Password Field -->
            <div>
              <label for="password" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('team.invitations.accept.form.password') }}
              </label>
              <div class="relative">
                <input
                  id="password"
                  v-model="formData.password"
                  :type="showPassword ? 'text' : 'password'"
                  required
                  :disabled="isAccepting"
                  class="appearance-none block w-full px-3 py-2 pr-10 border rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-primary-500 focus:border-primary-500 disabled:bg-gray-50 disabled:cursor-not-allowed"
                  :class="validationErrors.password ? 'border-red-300' : 'border-gray-300'"
                  :placeholder="t('team.invitations.accept.form.passwordPlaceholder')"
                />
                <button
                  type="button"
                  @click="showPassword = !showPassword"
                  class="absolute inset-y-0 right-0 pr-3 flex items-center"
                  :disabled="isAccepting"
                >
                  <svg v-if="!showPassword" class="h-5 w-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                  </svg>
                  <svg v-else class="h-5 w-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" />
                  </svg>
                </button>
              </div>
              <p v-if="validationErrors.password" class="mt-1 text-sm text-red-600">
                {{ validationErrors.password }}
              </p>
              <!-- Password Strength Indicator -->
              <div v-if="formData.password" class="mt-2">
                <div class="flex items-center justify-between text-sm">
                  <span class="text-gray-600">Password Strength:</span>
                  <span :class="passwordStrength.color" class="font-medium">
                    {{ passwordStrength.label }}
                  </span>
                </div>
                <div class="mt-1 flex space-x-1">
                  <div
                    v-for="i in 3"
                    :key="i"
                    class="h-1 flex-1 rounded-full"
                    :class="i <= passwordStrength.level ? (passwordStrength.level === 1 ? 'bg-red-500' : passwordStrength.level === 2 ? 'bg-yellow-500' : 'bg-green-500') : 'bg-gray-200'"
                  ></div>
                </div>
              </div>
            </div>

            <!-- Confirm Password Field -->
            <div>
              <label for="confirmPassword" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('team.invitations.accept.form.confirmPassword') }}
              </label>
              <div class="relative">
                <input
                  id="confirmPassword"
                  v-model="formData.confirmPassword"
                  :type="showConfirmPassword ? 'text' : 'password'"
                  required
                  :disabled="isAccepting"
                  class="appearance-none block w-full px-3 py-2 pr-10 border rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-primary-500 focus:border-primary-500 disabled:bg-gray-50 disabled:cursor-not-allowed"
                  :class="validationErrors.confirmPassword ? 'border-red-300' : 'border-gray-300'"
                  :placeholder="t('team.invitations.accept.form.confirmPasswordPlaceholder')"
                />
                <button
                  type="button"
                  @click="showConfirmPassword = !showConfirmPassword"
                  class="absolute inset-y-0 right-0 pr-3 flex items-center"
                  :disabled="isAccepting"
                >
                  <svg v-if="!showConfirmPassword" class="h-5 w-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                  </svg>
                  <svg v-else class="h-5 w-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" />
                  </svg>
                </button>
              </div>
              <p v-if="validationErrors.confirmPassword" class="mt-1 text-sm text-red-600">
                {{ validationErrors.confirmPassword }}
              </p>
            </div>

            <!-- Submit Button -->
            <div class="pt-4">
              <button
                type="submit"
                :disabled="!isPasswordFormValid || isAccepting"
                class="w-full flex justify-center items-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <svg v-if="isAccepting" class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ isAccepting ? t('team.invitations.accept.form.accepting') : t('team.invitations.accept.form.acceptButton') }}
              </button>
            </div>
          </form>

          <!-- Passkey Authentication -->
          <div v-else-if="authMethod === 'passkey'" class="space-y-4">
            <!-- Info Box about Passkeys -->
            <div class="bg-primary-50 border border-primary-200 rounded-md p-4">
              <div class="flex">
                <div class="flex-shrink-0">
                  <!-- Fingerprint/Key icon for passkey -->
                  <svg class="h-5 w-5 text-primary-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 11c0 3.517-1.009 6.799-2.753 9.571m-3.44-2.04l.054-.09A13.916 13.916 0 008 11a4 4 0 118 0c0 1.017-.07 2.019-.203 3m-2.118 6.844A21.88 21.88 0 0015.171 17m3.839 1.132c.645-2.266.99-4.659.99-7.132A8 8 0 008 4.07M3 15.364c.64-1.319 1-2.8 1-4.364 0-1.457.39-2.823 1.07-4" />
                  </svg>
                </div>
                <div class="ml-3">
                  <h4 class="text-sm font-medium text-primary-800">
                    {{ t('team.invitations.accept.passkey.title') }}
                  </h4>
                  <p class="text-sm text-primary-700 mt-1">
                    {{ t('team.invitations.accept.passkey.description') }}
                  </p>
                </div>
              </div>
            </div>

            <!-- Platform Authenticator Indicator -->
            <div v-if="platformAuthenticatorAvailable" class="flex items-center text-sm text-green-600">
              <svg class="h-4 w-4 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
              </svg>
              {{ t('team.invitations.accept.passkey.platformAvailable') }}
            </div>

            <!-- Error Display -->
            <div v-if="passkeyError" class="rounded-md bg-red-50 p-4">
              <div class="flex">
                <div class="flex-shrink-0">
                  <svg class="h-5 w-5 text-red-400" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                  </svg>
                </div>
                <div class="ml-3">
                  <p class="text-sm text-red-800">{{ passkeyError }}</p>
                </div>
              </div>
            </div>

            <!-- Passkey Registration Button -->
            <button
              type="button"
              @click="handlePasskeyRegistration"
              :disabled="!isPasskeyFormValid || isRegisteringPasskey"
              class="w-full flex justify-center items-center py-3 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <svg v-if="isRegisteringPasskey" class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              <svg v-else class="h-5 w-5 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 11c0 3.517-1.009 6.799-2.753 9.571m-3.44-2.04l.054-.09A13.916 13.916 0 008 11a4 4 0 118 0c0 1.017-.07 2.019-.203 3m-2.118 6.844A21.88 21.88 0 0015.171 17m3.839 1.132c.645-2.266.99-4.659.99-7.132A8 8 0 008 4.07M3 15.364c.64-1.319 1-2.8 1-4.364 0-1.457.39-2.823 1.07-4" />
              </svg>
              {{ isRegisteringPasskey ? t('team.invitations.accept.form.registeringPasskey') : t('team.invitations.accept.form.registerWithPasskey') }}
            </button>

            <!-- Security Note -->
            <p class="text-xs text-gray-500 text-center">
              {{ t('team.invitations.accept.passkey.securityNote') }}
            </p>
          </div>

          <!-- Magic Link Authentication -->
          <div v-else-if="authMethod === 'magicLink'" class="space-y-4">
            <!-- Magic Link Sent State -->
            <div v-if="magicLinkSent" class="text-center space-y-4">
              <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-green-100 mb-4">
                <svg class="h-6 w-6 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                </svg>
              </div>
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('team.invitations.accept.magicLink.sent') }}
              </h3>
              <p class="text-sm text-gray-600">
                {{ t('team.invitations.accept.magicLink.sentDescription', { email: invitation.email }) }}
              </p>
              <p class="text-xs text-gray-500">
                {{ t('team.invitations.accept.magicLink.checkSpam') }}
              </p>
              <button
                type="button"
                @click="handleMagicLinkRequest"
                :disabled="isRequestingMagicLink"
                class="text-sm text-primary-600 hover:text-primary-500 font-medium"
              >
                {{ t('team.invitations.accept.magicLink.resend') }}
              </button>
            </div>

            <!-- Magic Link Request Form -->
            <div v-else class="space-y-4">
              <div class="bg-blue-50 border border-blue-200 rounded-md p-4">
                <div class="flex">
                  <div class="flex-shrink-0">
                    <svg class="h-5 w-5 text-blue-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                  </div>
                  <div class="ml-3">
                    <p class="text-sm text-blue-700">
                      {{ t('team.invitations.accept.magicLink.description') }}
                    </p>
                  </div>
                </div>
              </div>

              <!-- Error Display -->
              <div v-if="magicLinkError" class="rounded-md bg-red-50 p-4">
                <div class="flex">
                  <div class="flex-shrink-0">
                    <svg class="h-5 w-5 text-red-400" fill="currentColor" viewBox="0 0 20 20">
                      <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                    </svg>
                  </div>
                  <div class="ml-3">
                    <p class="text-sm text-red-800">{{ magicLinkError }}</p>
                  </div>
                </div>
              </div>

              <button
                type="button"
                @click="handleMagicLinkRequest"
                :disabled="!isMagicLinkFormValid || isRequestingMagicLink"
                class="w-full flex justify-center items-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <svg v-if="isRequestingMagicLink" class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ isRequestingMagicLink ? t('team.invitations.accept.form.sendingMagicLink') : t('team.invitations.accept.form.sendMagicLink') }}
              </button>
            </div>
          </div>

          </template><!-- end v-else standard registration -->
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useInvitationAcceptance } from '@/composables/useInvitationAcceptance'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const { t, locale } = useI18n()
const authStore = useAuthStore()

const {
  isValidating,
  isAccepting,
  isRequestingMagicLink,
  isRegisteringPasskey,
  error,
  acceptError,
  magicLinkError,
  passkeyError,
  magicLinkSent,
  passkeySupported,
  platformAuthenticatorAvailable,
  invitation,
  validateToken,
  acceptWithPassword,
  acceptWithPasskey,
  linkAccount,
  requestMagicLink,
  checkPasskeySupport,
  clearAcceptError,
  clearMagicLinkError,
  clearPasskeyError
} = useInvitationAcceptance()

const authMethod = ref<'password' | 'passkey' | 'magicLink'>('password')

const formData = ref({
  firstName: '',
  lastName: '',
  password: '',
  confirmPassword: ''
})

const showPassword = ref(false)
const showConfirmPassword = ref(false)
const validationErrors = ref<Record<string, string>>({})

// Password strength calculation
const passwordStrength = computed(() => {
  const pwd = formData.value.password
  if (!pwd) return { level: 0, label: '', color: '' }

  let strength = 0
  if (pwd.length >= 8) strength++
  if (pwd.length >= 12) strength++
  if (/[a-z]/.test(pwd) && /[A-Z]/.test(pwd)) strength++
  if (/\d/.test(pwd)) strength++
  if (/[^a-zA-Z0-9]/.test(pwd)) strength++

  if (strength <= 2) return { level: 1, label: 'Weak', color: 'text-red-600' }
  if (strength <= 3) return { level: 2, label: 'Medium', color: 'text-yellow-600' }
  return { level: 3, label: 'Strong', color: 'text-green-600' }
})

// Form validation for password
const validatePasswordForm = (): boolean => {
  validationErrors.value = {}

  if (!formData.value.firstName.trim()) {
    validationErrors.value.firstName = t('team.invitations.accept.errors.firstNameRequired')
  }

  if (!formData.value.lastName.trim()) {
    validationErrors.value.lastName = t('team.invitations.accept.errors.lastNameRequired')
  }

  if (!formData.value.password) {
    validationErrors.value.password = t('team.invitations.accept.errors.passwordRequired')
  } else if (formData.value.password.length < 8) {
    validationErrors.value.password = t('team.invitations.accept.errors.passwordTooShort')
  }

  if (!formData.value.confirmPassword) {
    validationErrors.value.confirmPassword = t('team.invitations.accept.errors.confirmPasswordRequired')
  } else if (formData.value.password !== formData.value.confirmPassword) {
    validationErrors.value.confirmPassword = t('team.invitations.accept.errors.passwordMismatch')
  }

  return Object.keys(validationErrors.value).length === 0
}

// Form validation for magic link (just needs name)
const validateMagicLinkForm = (): boolean => {
  validationErrors.value = {}

  if (!formData.value.firstName.trim()) {
    validationErrors.value.firstName = t('team.invitations.accept.errors.firstNameRequired')
  }

  if (!formData.value.lastName.trim()) {
    validationErrors.value.lastName = t('team.invitations.accept.errors.lastNameRequired')
  }

  return Object.keys(validationErrors.value).length === 0
}

const isPasswordFormValid = computed(() => {
  return (
    formData.value.firstName.trim() &&
    formData.value.lastName.trim() &&
    formData.value.password.length >= 8 &&
    formData.value.password === formData.value.confirmPassword
  )
})

// Check if name fields are pre-populated from invitation data (e.g., owner record)
const isNamePrePopulated = computed(() => {
  return !!(invitation.value?.firstName && invitation.value?.lastName)
})

const isMagicLinkFormValid = computed(() => {
  return formData.value.firstName.trim() && formData.value.lastName.trim()
})

// Passkey validation - same as magic link (just needs name)
const isPasskeyFormValid = computed(() => {
  return formData.value.firstName.trim() && formData.value.lastName.trim()
})

onMounted(async () => {
  // Check passkey support
  await checkPasskeySupport()
  const token = route.query.token as string

  if (!token) {
    error.value = 'No invitation token provided'
    return
  }

  const isValid = await validateToken(token)

  if (isValid && invitation.value) {
    // Pre-fill form with invitation data
    formData.value.firstName = invitation.value.firstName || ''
    formData.value.lastName = invitation.value.lastName || ''
  }
})

const handlePasswordSubmit = async () => {
  if (!validatePasswordForm()) {
    return
  }

  const token = route.query.token as string
  if (!token) {
    error.value = 'No invitation token provided'
    return
  }

  const response = await acceptWithPassword(
    token,
    formData.value.firstName,
    formData.value.lastName,
    formData.value.password
  )

  if (response) {
    // Update auth store with user data
    authStore.initializeFromWizardSignup(
      response.user,
      response.accessToken,
      response.refreshToken,
      response.expiresIn
    )

    // Persist locale so the dashboard loads in the same language
    localStorage.setItem('locale', locale.value)

    // Redirect based on UI profile
    redirectToDashboard()
  }
}

const handleMagicLinkRequest = async () => {
  if (!validateMagicLinkForm()) {
    return
  }

  const token = route.query.token as string
  if (!token || !invitation.value) {
    error.value = 'No invitation token provided'
    return
  }

  await requestMagicLink(
    token,
    invitation.value.email,
    formData.value.firstName,
    formData.value.lastName
  )
}

const handlePasskeyRegistration = async () => {
  // Validate first and last name
  validationErrors.value = {}

  if (!formData.value.firstName.trim()) {
    validationErrors.value.firstName = t('team.invitations.accept.errors.firstNameRequired')
  }

  if (!formData.value.lastName.trim()) {
    validationErrors.value.lastName = t('team.invitations.accept.errors.lastNameRequired')
  }

  if (Object.keys(validationErrors.value).length > 0) {
    return
  }

  const token = route.query.token as string
  if (!token || !invitation.value) {
    error.value = 'No invitation token provided'
    return
  }

  const response = await acceptWithPasskey(
    token,
    formData.value.firstName,
    formData.value.lastName,
    invitation.value.email
  )

  if (response) {
    // Update auth store with user data
    authStore.initializeFromWizardSignup(
      response.user,
      response.accessToken,
      response.refreshToken,
      response.expiresIn
    )

    // Persist locale so the dashboard loads in the same language
    localStorage.setItem('locale', locale.value)

    // Redirect based on UI profile
    redirectToDashboard()
  }
}

const handleLinkAccount = async () => {
  const token = route.query.token as string
  if (!token) {
    error.value = 'No invitation token provided'
    return
  }

  const response = await linkAccount(token)

  if (response) {
    localStorage.setItem('locale', locale.value)
    authStore.initializeFromWizardSignup(
      response.user,
      response.accessToken,
      response.refreshToken,
      response.expiresIn
    )
    redirectToDashboard()
  }
}

const redirectToDashboard = () => {
  const userUIProfile = authStore.uiProfile

  let redirectRoute = { name: 'dashboard' }

  switch (userUIProfile) {
    case 'OWNER_PORTAL':
      redirectRoute = { name: 'owner-portal-home' }
      break
    case 'ADMIN_DASHBOARD':
      redirectRoute = { name: 'system-overview' }
      break
    case 'AGENCY_DASHBOARD':
      redirectRoute = { name: 'agency-overview' }
      break
    case 'PROPERTY_DASHBOARD':
      redirectRoute = { name: 'property-overview' }
      break
    case 'FINANCIAL_DASHBOARD':
      redirectRoute = { name: 'financial-dashboard' }
      break
    case 'VENDOR_PORTAL':
      redirectRoute = { name: 'dashboard' }
      break
    case 'RENTER_PORTAL':
      redirectRoute = { name: 'renter-dashboard' }
      break
  }

  router.push(redirectRoute)
}

// Clear validation errors when user types
watch(() => formData.value.firstName, () => {
  delete validationErrors.value.firstName
})

watch(() => formData.value.lastName, () => {
  delete validationErrors.value.lastName
})

watch(() => formData.value.password, () => {
  delete validationErrors.value.password
  if (formData.value.confirmPassword) {
    delete validationErrors.value.confirmPassword
  }
})

watch(() => formData.value.confirmPassword, () => {
  delete validationErrors.value.confirmPassword
})

watch(acceptError, () => {
  if (acceptError.value) {
    setTimeout(clearAcceptError, 5000)
  }
})

watch(magicLinkError, () => {
  if (magicLinkError.value) {
    setTimeout(clearMagicLinkError, 5000)
  }
})

watch(passkeyError, () => {
  if (passkeyError.value) {
    setTimeout(clearPasskeyError, 5000)
  }
})
</script>
