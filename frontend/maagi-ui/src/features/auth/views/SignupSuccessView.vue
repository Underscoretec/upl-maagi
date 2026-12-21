<template>
  <div class="min-h-screen bg-gray-50 flex items-center justify-center py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <div class="text-center">
        <!-- Success Icon -->
        <div class="mx-auto h-20 w-20 bg-green-100 rounded-full flex items-center justify-center mb-6">
          <svg class="h-10 w-10 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
        </div>

        <!-- Success Message -->
        <h1 class="text-3xl font-bold text-gray-900 mb-4">
          {{ getSuccessTitle() }}
        </h1>
        <p class="text-lg text-gray-600 mb-8">
          {{ getSuccessMessage() }}
        </p>

        <!-- Next Steps -->
        <div class="bg-white rounded-lg shadow-md p-6 mb-8 text-left">
          <h2 class="text-lg font-semibold text-gray-900 mb-4">What's Next?</h2>
          <div class="space-y-3">
            <div v-for="step in getNextSteps()" :key="step.id" class="flex items-start">
              <div class="flex-shrink-0 w-6 h-6 bg-indigo-100 rounded-full flex items-center justify-center mr-3 mt-0.5">
                <span class="text-xs font-medium text-indigo-600">{{ step.id }}</span>
              </div>
              <div>
                <p class="text-sm font-medium text-gray-900">{{ step.title }}</p>
                <p class="text-sm text-gray-600">{{ step.description }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Email Verification Notice -->
        <div v-if="showEmailVerification" class="bg-blue-50 border border-blue-200 rounded-lg p-4 mb-6">
          <div class="flex items-center">
            <svg class="h-5 w-5 text-blue-600 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 4.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
            </svg>
            <div class="text-left">
              <p class="text-sm font-medium text-blue-900">Check Your Email</p>
              <p class="text-sm text-blue-700">We've sent a verification link to your email address. Please verify your email to activate your account.</p>
            </div>
          </div>
        </div>

        <!-- Action Buttons -->
        <div class="space-y-4">
          <button
            v-if="userType === 'agency'"
            @click="goToDashboard"
            class="w-full bg-indigo-600 text-white py-3 px-4 rounded-lg font-semibold hover:bg-indigo-700 transition-colors"
          >
            Go to Dashboard
          </button>
          
          <button
            v-else
            @click="goToDashboard"
            class="w-full bg-indigo-600 text-white py-3 px-4 rounded-lg font-semibold hover:bg-indigo-700 transition-colors"
          >
            Access Your Account
          </button>

          <div class="text-center">
            <button
              @click="resendVerification"
              :disabled="resendLoading"
              class="text-sm text-indigo-600 hover:text-indigo-500 disabled:opacity-50"
            >
              {{ resendLoading ? 'Sending...' : 'Resend verification email' }}
            </button>
          </div>
        </div>

        <!-- Support Information -->
        <div class="mt-8 pt-6 border-t border-gray-200">
          <p class="text-sm text-gray-600 mb-4">
            Need help getting started?
          </p>
          <div class="flex justify-center space-x-6 text-sm">
            <a href="#" class="text-indigo-600 hover:text-indigo-500">Contact Support</a>
            <a href="#" class="text-indigo-600 hover:text-indigo-500">View Documentation</a>
            <a href="#" class="text-indigo-600 hover:text-indigo-500">Watch Tutorials</a>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const { t } = useI18n()
const notify = useToast()

const route = useRoute()
const router = useRouter()

const resendLoading = ref(false)
const userType = ref(route.query.type as string || 'agency')

const showEmailVerification = computed(() => {
  return ['agency', 'owner', 'renter'].includes(userType.value)
})

function getSuccessTitle() {
  switch (userType.value) {
    case 'agency':
      return 'Agency Created Successfully!'
    case 'owner':
      return 'Welcome Property Owner!'
    case 'renter':
      return 'Welcome to MAAGI!'
    default:
      return 'Account Created Successfully!'
  }
}

function getSuccessMessage() {
  switch (userType.value) {
    case 'agency':
      return 'Your property management agency has been created. You can now start adding properties and managing clients.'
    case 'owner':
      return 'Your property owner account is ready. You can now add your properties and start managing them.'
    case 'renter':
      return 'Your account has been created. You can now make payments and submit maintenance requests.'
    default:
      return 'Your account has been created successfully. Welcome to MAAGI!'
  }
}

function getNextSteps() {
  switch (userType.value) {
    case 'agency':
      return [
        {
          id: 1,
          title: 'Verify your email address',
          description: 'Check your inbox and click the verification link'
        },
        {
          id: 2,
          title: 'Set up your agency profile',
          description: 'Add your logo, business information, and team members'
        },
        {
          id: 3,
          title: 'Add your first property',
          description: 'Start by adding properties you manage'
        },
        {
          id: 4,
          title: 'Invite property owners',
          description: 'Add property owners to your agency'
        }
      ]
    case 'owner':
      return [
        {
          id: 1,
          title: 'Verify your email address',
          description: 'Check your inbox and click the verification link'
        },
        {
          id: 2,
          title: 'Complete your profile',
          description: 'Add your contact information and preferences'
        },
        {
          id: 3,
          title: 'Add your properties',
          description: 'List all properties you own'
        },
        {
          id: 4,
          title: 'Set up rent collection',
          description: 'Configure payment methods for tenants'
        }
      ]
    case 'renter':
      return [
        {
          id: 1,
          title: 'Verify your email address',
          description: 'Check your inbox and click the verification link'
        },
        {
          id: 2,
          title: 'Property verification complete',
          description: 'Your property code has been verified and linked to your account'
        },
        {
          id: 3,
          title: 'Set up payment method',
          description: 'Add your preferred payment method for rent'
        },
        {
          id: 4,
          title: 'Explore the tenant portal',
          description: 'Learn how to pay rent and submit requests'
        }
      ]
    default:
      return []
  }
}

async function resendVerification() {
  resendLoading.value = true
  
  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1000))
    
    // In real implementation, call the resend verification API
    console.log('Resending verification email...')
    
    notify.success(t('common.notice.verificationEmailSent'))
  } catch (error) {
    console.error('Failed to resend verification email:', error)
    notify.error(t('common.notice.verificationEmailFailed'))
  } finally {
    resendLoading.value = false
  }
}

function goToDashboard() {
  // For demo purposes, redirect to login
  // In real implementation, this might auto-login the user
  router.push({ name: 'login' })
}

onMounted(() => {
  // Track signup completion for analytics
  console.log(`Signup completed for user type: ${userType.value}`)
})
</script>