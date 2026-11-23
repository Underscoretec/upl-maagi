<template>
  <div class="min-h-screen bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-4xl mx-auto">
      <!-- Header -->
      <div class="text-center mb-12">
        <div class="mx-auto h-12 w-auto flex items-center justify-center mb-6">
          <span class="text-3xl font-bold text-indigo-600">MAAGI</span>
        </div>
        <h1 class="text-4xl font-extrabold text-gray-900 sm:text-5xl">
          {{ t('signup.landing.title') }}
        </h1>
        <p class="mt-4 text-xl text-gray-600 max-w-2xl mx-auto">
          {{ t('signup.landing.subtitle') }}
        </p>
      </div>

      <!-- User Type Selection Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-8 mb-12">
        <!-- Property Management Agency -->
        <div class="bg-white rounded-xl shadow-lg hover:shadow-xl transition-shadow duration-300 p-8 border border-gray-200 cursor-pointer group" 
             @click="selectUserType('agency')">
          <div class="text-center">
            <div class="mx-auto h-16 w-16 bg-blue-100 rounded-full flex items-center justify-center mb-6 group-hover:bg-blue-200 transition-colors">
              <svg class="h-8 w-8 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
              </svg>
            </div>
            <h3 class="text-2xl font-bold text-gray-900 mb-4">{{ t('signup.userTypes.agency.title') }}</h3>
            <p class="text-gray-600 mb-6">
              {{ t('signup.userTypes.agency.description') }}
            </p>
            
            <!-- Features -->
            <div class="text-left space-y-3">
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.agency.features.createOrganization') }}
              </div>
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.agency.features.inviteMembers') }}
              </div>
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.agency.features.manageProperties') }}
              </div>
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.agency.features.fullReporting') }}
              </div>
            </div>

            <button class="mt-6 w-full bg-blue-600 text-white py-3 px-4 rounded-lg font-semibold hover:bg-blue-700 transition-colors">
              {{ t('signup.userTypes.agency.button') }}
            </button>
          </div>
        </div>

        <!-- Property Owner -->
        <div class="bg-white rounded-xl shadow-lg hover:shadow-xl transition-shadow duration-300 p-8 border border-gray-200 cursor-pointer group" 
             @click="selectUserType('owner')">
          <div class="text-center">
            <div class="mx-auto h-16 w-16 bg-green-100 rounded-full flex items-center justify-center mb-6 group-hover:bg-green-200 transition-colors">
              <svg class="h-8 w-8 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6" />
              </svg>
            </div>
            <h3 class="text-2xl font-bold text-gray-900 mb-4">{{ t('signup.userTypes.owner.title') }}</h3>
            <p class="text-gray-600 mb-6">
              {{ t('signup.userTypes.owner.description') }}
            </p>
            
            <!-- Features -->
            <div class="text-left space-y-3">
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.owner.features.joinAgency') }}
              </div>
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.owner.features.addProperties') }}
              </div>
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.owner.features.manageTenants') }}
              </div>
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.owner.features.trackFinances') }}
              </div>
            </div>

            <button class="mt-6 w-full bg-green-600 text-white py-3 px-4 rounded-lg font-semibold hover:bg-green-700 transition-colors">
              {{ t('signup.userTypes.owner.button') }}
            </button>
          </div>
        </div>

        <!-- Renter/Tenant -->
        <div class="bg-white rounded-xl shadow-lg hover:shadow-xl transition-shadow duration-300 p-8 border border-gray-200 cursor-pointer group" 
             @click="selectUserType('renter')">
          <div class="text-center">
            <div class="mx-auto h-16 w-16 bg-purple-100 rounded-full flex items-center justify-center mb-6 group-hover:bg-purple-200 transition-colors">
              <svg class="h-8 w-8 text-purple-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
              </svg>
            </div>
            <h3 class="text-2xl font-bold text-gray-900 mb-4">{{ t('signup.userTypes.renter.title') }}</h3>
            <p class="text-gray-600 mb-6">
              {{ t('signup.userTypes.renter.description') }}
            </p>
            
            <!-- Features -->
            <div class="text-left space-y-3">
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.renter.features.findAgency') }}
              </div>
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.renter.features.onlinePayments') }}
              </div>
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.renter.features.maintenanceRequests') }}
              </div>
              <div class="flex items-center text-sm text-gray-700">
                <svg class="h-4 w-4 text-green-500 mr-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
                {{ t('signup.userTypes.renter.features.leaseInfo') }}
              </div>
            </div>

            <button class="mt-6 w-full bg-purple-600 text-white py-3 px-4 rounded-lg font-semibold hover:bg-purple-700 transition-colors">
              {{ t('signup.userTypes.renter.button') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Features Section -->
      <div class="bg-white rounded-xl shadow-lg p-8 mb-12">
        <div class="text-center mb-8">
          <h2 class="text-3xl font-bold text-gray-900 mb-4">{{ t('signup.landing.whyChoose.title') }}</h2>
          <p class="text-gray-600 text-lg">{{ t('signup.landing.whyChoose.subtitle') }}</p>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-3 gap-8">
          <div class="text-center">
            <div class="mx-auto h-12 w-12 bg-indigo-100 rounded-full flex items-center justify-center mb-4">
              <svg class="h-6 w-6 text-indigo-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
            <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ t('signup.landing.features.easySetup.title') }}</h3>
            <p class="text-gray-600">{{ t('signup.landing.features.easySetup.description') }}</p>
          </div>

          <div class="text-center">
            <div class="mx-auto h-12 w-12 bg-indigo-100 rounded-full flex items-center justify-center mb-4">
              <svg class="h-6 w-6 text-indigo-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
              </svg>
            </div>
            <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ t('signup.landing.features.secure.title') }}</h3>
            <p class="text-gray-600">{{ t('signup.landing.features.secure.description') }}</p>
          </div>

          <div class="text-center">
            <div class="mx-auto h-12 w-12 bg-indigo-100 rounded-full flex items-center justify-center mb-4">
              <svg class="h-6 w-6 text-indigo-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M18.364 5.636l-3.536 3.536m0 5.656l3.536 3.536M9.172 9.172L5.636 5.636m3.536 9.192L5.636 18.364M12 12h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
            <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ t('signup.landing.features.support.title') }}</h3>
            <p class="text-gray-600">{{ t('signup.landing.features.support.description') }}</p>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div class="text-center">
        <p class="text-gray-600 mb-4">
          {{ t('signup.landing.footer.haveAccount') }}
          <router-link
            :to="{ name: 'login' }"
            class="font-medium text-indigo-600 hover:text-indigo-500 ml-1"
          >
            {{ t('auth.signIn') }}
          </router-link>
        </p>
        <p class="text-sm text-gray-500">
          {{ t('signup.landing.footer.agreement') }}
          <a href="#" class="text-indigo-600 hover:text-indigo-500">{{ t('signup.landing.footer.terms') }}</a> {{ t('common.and') }} 
          <a href="#" class="text-indigo-600 hover:text-indigo-500">{{ t('signup.landing.footer.privacy') }}</a>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'

const router = useRouter()
const { t } = useI18n()

type UserType = 'agency' | 'owner' | 'renter'

function selectUserType(userType: UserType) {
  // Navigate to the appropriate signup flow
  switch (userType) {
    case 'agency':
      router.push({ name: 'signup-agency' })
      break
    case 'owner':
      router.push({ name: 'signup-owner' })
      break
    case 'renter':
      router.push({ name: 'signup-renter' })
      break
  }
}
</script>