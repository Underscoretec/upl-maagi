<template>
  <div class="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-4xl mx-auto">
      <!-- Header -->
      <div class="text-center mb-8">
        <h1 class="text-4xl font-bold text-gray-900 mb-2">Welcome to MAAGI</h1>
        <p class="text-lg text-gray-600">Create your organization account in just a few steps</p>
      </div>

      <!-- Progress Stepper -->
      <div class="mb-8">
        <div class="flex items-center justify-between">
          <div
            v-for="step in steps"
            :key="step.number"
            class="flex-1 flex items-center"
            :class="{ 'flex-1': step.number < steps.length }"
          >
            <!-- Step Circle -->
            <div class="flex flex-col items-center flex-shrink-0">
              <div
                class="w-10 h-10 rounded-full flex items-center justify-center font-semibold text-sm transition-all duration-300"
                :class="getStepClass(step.number)"
              >
                <CheckIcon v-if="step.number < currentStep" class="w-6 h-6 text-white" />
                <span v-else>{{ step.number }}</span>
              </div>
              <span
                class="mt-2 text-xs font-medium text-center hidden sm:block"
                :class="step.number === currentStep ? 'text-blue-600' : 'text-gray-500'"
              >
                {{ step.name }}
              </span>
            </div>
            <!-- Connecting Line -->
            <div
              v-if="step.number < steps.length"
              class="flex-1 h-1 mx-2 transition-all duration-300"
              :class="step.number < currentStep ? 'bg-blue-600' : 'bg-gray-300'"
            ></div>
          </div>
        </div>
        <div class="text-center mt-4 sm:hidden">
          <span class="text-sm font-medium text-gray-600">
            Step {{ currentStep }} of {{ steps.length }}: {{ steps[currentStep - 1].name }}
          </span>
        </div>
      </div>

      <!-- Form Card -->
      <div class="bg-white rounded-lg shadow-xl p-6 sm:p-8">
        <!-- Step 1: Organization Information -->
        <div v-show="currentStep === 1" class="space-y-6">
          <h2 class="text-2xl font-bold text-gray-900 mb-6">Organization Information</h2>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Organization Name <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.organizationName"
              type="text"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.organizationName ? 'border-red-500' : 'border-gray-300'"
              placeholder="Enter your organization name"
              @blur="validateField('organizationName')"
            />
            <p v-if="errors.organizationName" class="mt-1 text-sm text-red-600">
              {{ errors.organizationName }}
            </p>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Business Domain <span class="text-red-500">*</span>
            </label>
            <div class="flex items-center">
              <input
                v-model="formData.businessDomain"
                type="text"
                class="flex-1 px-4 py-2 border rounded-l-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                :class="errors.businessDomain ? 'border-red-500' : 'border-gray-300'"
                placeholder="yourcompany"
                @blur="validateField('businessDomain')"
              />
              <span class="px-4 py-2 bg-gray-100 border border-l-0 border-gray-300 rounded-r-lg text-gray-600">
                .maagi.io
              </span>
            </div>
            <p v-if="errors.businessDomain" class="mt-1 text-sm text-red-600">
              {{ errors.businessDomain }}
            </p>
            <p v-else class="mt-1 text-sm text-gray-500">
              Your unique MAAGI subdomain
            </p>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Industry <span class="text-red-500">*</span>
            </label>
            <select
              v-model="formData.industry"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.industry ? 'border-red-500' : 'border-gray-300'"
              @blur="validateField('industry')"
            >
              <option value="">Select an industry</option>
              <option value="real_estate">Real Estate</option>
              <option value="property_management">Property Management</option>
              <option value="sales">Sales</option>
              <option value="other">Other</option>
            </select>
            <p v-if="errors.industry" class="mt-1 text-sm text-red-600">
              {{ errors.industry }}
            </p>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Company Size <span class="text-red-500">*</span>
            </label>
            <select
              v-model="formData.companySize"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.companySize ? 'border-red-500' : 'border-gray-300'"
              @blur="validateField('companySize')"
            >
              <option value="">Select company size</option>
              <option value="1-10">1-10 employees</option>
              <option value="11-50">11-50 employees</option>
              <option value="51-200">51-200 employees</option>
              <option value="201-1000">201-1000 employees</option>
              <option value="1000+">1000+ employees</option>
            </select>
            <p v-if="errors.companySize" class="mt-1 text-sm text-red-600">
              {{ errors.companySize }}
            </p>
          </div>
        </div>

        <!-- Step 2: Contact Details -->
        <div v-show="currentStep === 2" class="space-y-6">
          <h2 class="text-2xl font-bold text-gray-900 mb-6">Contact Details</h2>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Primary Contact Name <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.contactName"
              type="text"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.contactName ? 'border-red-500' : 'border-gray-300'"
              placeholder="Full name"
              @blur="validateField('contactName')"
            />
            <p v-if="errors.contactName" class="mt-1 text-sm text-red-600">
              {{ errors.contactName }}
            </p>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Email Address <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.email"
              type="email"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.email ? 'border-red-500' : 'border-gray-300'"
              placeholder="contact@example.com"
              @blur="validateField('email')"
            />
            <p v-if="errors.email" class="mt-1 text-sm text-red-600">
              {{ errors.email }}
            </p>
          </div>

          <div>
            <label for="registration-phone" class="block text-sm font-medium text-gray-700 mb-2">
              Phone Number <span class="text-red-500">*</span>
            </label>
            <PhoneInput
              id="registration-phone"
              v-model="formData.phone"
              defaults-scope="platform"
              required
              @update:valid="phoneValid = $event"
            />
            <p v-if="errors.phone && phoneValid" class="mt-1 text-sm text-red-600">
              {{ errors.phone }}
            </p>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Country <span class="text-red-500">*</span>
            </label>
            <select
              v-model="formData.country"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.country ? 'border-red-500' : 'border-gray-300'"
              @blur="validateField('country')"
            >
              <option value="">Select a country</option>
              <option value="US">United States</option>
              <option value="CA">Canada</option>
              <option value="GB">United Kingdom</option>
              <option value="AU">Australia</option>
              <option value="FR">France</option>
              <option value="DE">Germany</option>
              <option value="JP">Japan</option>
              <option value="other">Other</option>
            </select>
            <p v-if="errors.country" class="mt-1 text-sm text-red-600">
              {{ errors.country }}
            </p>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Address Line 1 <span class="text-red-500">*</span>
              </label>
              <input
                v-model="formData.addressLine1"
                type="text"
                class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                :class="errors.addressLine1 ? 'border-red-500' : 'border-gray-300'"
                placeholder="Street address"
                @blur="validateField('addressLine1')"
              />
              <p v-if="errors.addressLine1" class="mt-1 text-sm text-red-600">
                {{ errors.addressLine1 }}
              </p>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Address Line 2
              </label>
              <input
                v-model="formData.addressLine2"
                type="text"
                class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                placeholder="Apartment, suite, etc."
              />
            </div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                City <span class="text-red-500">*</span>
              </label>
              <input
                v-model="formData.city"
                type="text"
                class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                :class="errors.city ? 'border-red-500' : 'border-gray-300'"
                placeholder="City"
                @blur="validateField('city')"
              />
              <p v-if="errors.city" class="mt-1 text-sm text-red-600">
                {{ errors.city }}
              </p>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                State/Province <span class="text-red-500">*</span>
              </label>
              <input
                v-model="formData.state"
                type="text"
                class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                :class="errors.state ? 'border-red-500' : 'border-gray-300'"
                placeholder="State"
                @blur="validateField('state')"
              />
              <p v-if="errors.state" class="mt-1 text-sm text-red-600">
                {{ errors.state }}
              </p>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Postal Code <span class="text-red-500">*</span>
              </label>
              <input
                v-model="formData.postalCode"
                type="text"
                class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                :class="errors.postalCode ? 'border-red-500' : 'border-gray-300'"
                placeholder="Postal code"
                @blur="validateField('postalCode')"
              />
              <p v-if="errors.postalCode" class="mt-1 text-sm text-red-600">
                {{ errors.postalCode }}
              </p>
            </div>
          </div>
        </div>

        <!-- Step 3: Plan Selection -->
        <div v-show="currentStep === 3" class="space-y-6">
          <h2 class="text-2xl font-bold text-gray-900 mb-6">Choose Your Plan</h2>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <!-- Starter Plan -->
            <div
              class="relative border-2 rounded-lg p-6 cursor-pointer transition-all duration-300 hover:shadow-lg"
              :class="formData.selectedPlan === 'starter' ? 'border-blue-600 bg-blue-50' : 'border-gray-300'"
              @click="selectPlan('starter')"
            >
              <div v-if="formData.selectedPlan === 'starter'" class="absolute top-4 right-4">
                <CheckCircleIcon class="w-6 h-6 text-blue-600" />
              </div>
              <h3 class="text-xl font-bold text-gray-900 mb-2">Starter</h3>
              <div class="mb-4">
                <span class="text-3xl font-bold text-gray-900">$29</span>
                <span class="text-gray-600">/month</span>
              </div>
              <ul class="space-y-2 text-sm text-gray-600">
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>Up to 10 users</span>
                </li>
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>50 properties</span>
                </li>
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>Basic support</span>
                </li>
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>Core features</span>
                </li>
              </ul>
              <input
                type="radio"
                name="plan"
                value="starter"
                :checked="formData.selectedPlan === 'starter'"
                class="sr-only"
              />
            </div>

            <!-- Professional Plan -->
            <div
              class="relative border-2 rounded-lg p-6 cursor-pointer transition-all duration-300 hover:shadow-lg"
              :class="formData.selectedPlan === 'professional' ? 'border-blue-600 bg-blue-50' : 'border-gray-300'"
              @click="selectPlan('professional')"
            >
              <div class="absolute top-0 left-1/2 transform -translate-x-1/2 -translate-y-1/2">
                <span class="bg-blue-600 text-white text-xs font-semibold px-3 py-1 rounded-full">
                  POPULAR
                </span>
              </div>
              <div v-if="formData.selectedPlan === 'professional'" class="absolute top-4 right-4">
                <CheckCircleIcon class="w-6 h-6 text-blue-600" />
              </div>
              <h3 class="text-xl font-bold text-gray-900 mb-2">Professional</h3>
              <div class="mb-4">
                <span class="text-3xl font-bold text-gray-900">$99</span>
                <span class="text-gray-600">/month</span>
              </div>
              <ul class="space-y-2 text-sm text-gray-600">
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>Up to 50 users</span>
                </li>
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>500 properties</span>
                </li>
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>Priority support</span>
                </li>
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>API access</span>
                </li>
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>Advanced analytics</span>
                </li>
              </ul>
              <input
                type="radio"
                name="plan"
                value="professional"
                :checked="formData.selectedPlan === 'professional'"
                class="sr-only"
              />
            </div>

            <!-- Enterprise Plan -->
            <div
              class="relative border-2 rounded-lg p-6 cursor-pointer transition-all duration-300 hover:shadow-lg"
              :class="formData.selectedPlan === 'enterprise' ? 'border-blue-600 bg-blue-50' : 'border-gray-300'"
              @click="selectPlan('enterprise')"
            >
              <div v-if="formData.selectedPlan === 'enterprise'" class="absolute top-4 right-4">
                <CheckCircleIcon class="w-6 h-6 text-blue-600" />
              </div>
              <h3 class="text-xl font-bold text-gray-900 mb-2">Enterprise</h3>
              <div class="mb-4">
                <span class="text-3xl font-bold text-gray-900">Custom</span>
              </div>
              <ul class="space-y-2 text-sm text-gray-600">
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>Unlimited users</span>
                </li>
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>Unlimited properties</span>
                </li>
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>Dedicated support</span>
                </li>
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>White-label option</span>
                </li>
                <li class="flex items-start">
                  <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" />
                  <span>Custom integrations</span>
                </li>
              </ul>
              <input
                type="radio"
                name="plan"
                value="enterprise"
                :checked="formData.selectedPlan === 'enterprise'"
                class="sr-only"
              />
            </div>
          </div>

          <p v-if="errors.selectedPlan" class="text-sm text-red-600 text-center">
            {{ errors.selectedPlan }}
          </p>
        </div>

        <!-- Step 4: Admin Account Setup -->
        <div v-show="currentStep === 4" class="space-y-6">
          <h2 class="text-2xl font-bold text-gray-900 mb-6">Admin Account Setup</h2>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                First Name <span class="text-red-500">*</span>
              </label>
              <input
                v-model="formData.adminFirstName"
                type="text"
                class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                :class="errors.adminFirstName ? 'border-red-500' : 'border-gray-300'"
                placeholder="First name"
                @blur="validateField('adminFirstName')"
              />
              <p v-if="errors.adminFirstName" class="mt-1 text-sm text-red-600">
                {{ errors.adminFirstName }}
              </p>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Last Name <span class="text-red-500">*</span>
              </label>
              <input
                v-model="formData.adminLastName"
                type="text"
                class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                :class="errors.adminLastName ? 'border-red-500' : 'border-gray-300'"
                placeholder="Last name"
                @blur="validateField('adminLastName')"
              />
              <p v-if="errors.adminLastName" class="mt-1 text-sm text-red-600">
                {{ errors.adminLastName }}
              </p>
            </div>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Admin Email <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.adminEmail"
              type="email"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.adminEmail ? 'border-red-500' : 'border-gray-300'"
              placeholder="admin@example.com"
              @blur="validateField('adminEmail')"
            />
            <p v-if="errors.adminEmail" class="mt-1 text-sm text-red-600">
              {{ errors.adminEmail }}
            </p>
            <p v-else class="mt-1 text-sm text-gray-500">
              Must match the contact email address
            </p>
          </div>

          <div class="bg-blue-50 border border-blue-200 rounded-lg p-4">
            <div class="flex items-start">
              <svg class="w-5 h-5 text-blue-600 mt-0.5 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd"/>
              </svg>
              <div class="flex-1">
                <h4 class="text-sm font-semibold text-blue-900 mb-1">Password Setup After Activation</h4>
                <p class="text-sm text-blue-700">
                  After submitting this registration, you'll receive an activation email with a verification code.
                  You'll set up your password after confirming your account with the activation code.
                </p>
              </div>
            </div>
          </div>

          <div class="flex items-start">
            <input
              id="terms"
              v-model="formData.termsAccepted"
              type="checkbox"
              class="mt-1 h-4 w-4 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
              @change="validateField('termsAccepted')"
            />
            <label for="terms" class="ml-2 block text-sm text-gray-700">
              I accept the <a href="#" class="text-blue-600 hover:underline">Terms and Conditions</a> and
              <a href="#" class="text-blue-600 hover:underline">Privacy Policy</a>
              <span class="text-red-500">*</span>
            </label>
          </div>
          <p v-if="errors.termsAccepted" class="text-sm text-red-600">
            {{ errors.termsAccepted }}
          </p>
        </div>

        <!-- Step 5: Review & Submit -->
        <div v-show="currentStep === 5" class="space-y-6">
          <h2 class="text-2xl font-bold text-gray-900 mb-6">Review Your Information</h2>

          <!-- Organization Information -->
          <div class="bg-gray-50 rounded-lg p-4">
            <div class="flex justify-between items-center mb-3">
              <h3 class="text-lg font-semibold text-gray-900">Organization Information</h3>
              <button
                type="button"
                class="text-blue-600 hover:text-blue-700 text-sm font-medium"
                @click="goToStep(1)"
              >
                Edit
              </button>
            </div>
            <dl class="grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
              <div>
                <dt class="text-gray-600">Organization Name</dt>
                <dd class="font-medium text-gray-900">{{ formData.organizationName }}</dd>
              </div>
              <div>
                <dt class="text-gray-600">Business Domain</dt>
                <dd class="font-medium text-gray-900">{{ formData.businessDomain }}.maagi.io</dd>
              </div>
              <div>
                <dt class="text-gray-600">Industry</dt>
                <dd class="font-medium text-gray-900">{{ formatIndustry(formData.industry) }}</dd>
              </div>
              <div>
                <dt class="text-gray-600">Company Size</dt>
                <dd class="font-medium text-gray-900">{{ formData.companySize }} employees</dd>
              </div>
            </dl>
          </div>

          <!-- Contact Details -->
          <div class="bg-gray-50 rounded-lg p-4">
            <div class="flex justify-between items-center mb-3">
              <h3 class="text-lg font-semibold text-gray-900">Contact Details</h3>
              <button
                type="button"
                class="text-blue-600 hover:text-blue-700 text-sm font-medium"
                @click="goToStep(2)"
              >
                Edit
              </button>
            </div>
            <dl class="grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
              <div>
                <dt class="text-gray-600">Contact Name</dt>
                <dd class="font-medium text-gray-900">{{ formData.contactName }}</dd>
              </div>
              <div>
                <dt class="text-gray-600">Email</dt>
                <dd class="font-medium text-gray-900">{{ formData.email }}</dd>
              </div>
              <div>
                <dt class="text-gray-600">Phone</dt>
                <dd class="font-medium text-gray-900">{{ formData.phone }}</dd>
              </div>
              <div>
                <dt class="text-gray-600">Country</dt>
                <dd class="font-medium text-gray-900">{{ getCountryName(formData.country) }}</dd>
              </div>
              <div class="md:col-span-2">
                <dt class="text-gray-600">Address</dt>
                <dd class="font-medium text-gray-900">
                  {{ formData.addressLine1 }}{{ formData.addressLine2 ? ', ' + formData.addressLine2 : '' }}<br />
                  {{ formData.city }}, {{ formData.state }} {{ formData.postalCode }}
                </dd>
              </div>
            </dl>
          </div>

          <!-- Plan Selection -->
          <div class="bg-gray-50 rounded-lg p-4">
            <div class="flex justify-between items-center mb-3">
              <h3 class="text-lg font-semibold text-gray-900">Selected Plan</h3>
              <button
                type="button"
                class="text-blue-600 hover:text-blue-700 text-sm font-medium"
                @click="goToStep(3)"
              >
                Edit
              </button>
            </div>
            <div class="flex items-center gap-3">
              <CheckCircleIcon class="w-6 h-6 text-blue-600" />
              <span class="text-lg font-semibold text-gray-900 capitalize">{{ formData.selectedPlan }}</span>
              <span v-if="formData.selectedPlan !== 'enterprise'" class="text-gray-600">
                - {{ getPlanPrice(formData.selectedPlan) }}/month
              </span>
            </div>
          </div>

          <!-- Admin Account -->
          <div class="bg-gray-50 rounded-lg p-4">
            <div class="flex justify-between items-center mb-3">
              <h3 class="text-lg font-semibold text-gray-900">Admin Account</h3>
              <button
                type="button"
                class="text-blue-600 hover:text-blue-700 text-sm font-medium"
                @click="goToStep(4)"
              >
                Edit
              </button>
            </div>
            <dl class="grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
              <div>
                <dt class="text-gray-600">Admin Name</dt>
                <dd class="font-medium text-gray-900">{{ formData.adminFirstName }} {{ formData.adminLastName }}</dd>
              </div>
              <div>
                <dt class="text-gray-600">Admin Email</dt>
                <dd class="font-medium text-gray-900">{{ formData.adminEmail }}</dd>
              </div>
            </dl>
          </div>

          <!-- Success Message -->
          <div v-if="submissionSuccess" class="bg-green-50 border border-green-200 rounded-lg p-6 text-center">
            <CheckCircleIcon class="w-16 h-16 text-green-600 mx-auto mb-4" />
            <h3 class="text-2xl font-bold text-green-900 mb-2">Registration Submitted!</h3>
            <p class="text-green-700 mb-4">
              Thank you for registering with MAAGI. We've sent an activation code to your email address.
            </p>
            <div class="bg-white rounded-lg p-4 text-left mb-4">
              <h4 class="font-semibold text-gray-900 mb-2">Next Steps:</h4>
              <ol class="list-decimal list-inside space-y-1 text-sm text-gray-700">
                <li>Check your email at <strong>{{ formData.adminEmail }}</strong></li>
                <li>You'll receive an activation code (format: XXXX-XXXX)</li>
                <li>Enter the code on the activation page to verify your account</li>
                <li>Set up your password after verification</li>
                <li>Access your account at {{ formData.businessDomain }}.maagi.io</li>
              </ol>
            </div>
            <button
              type="button"
              class="px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium"
              @click="goToActivation"
            >
              Continue to Activation
            </button>
          </div>

          <!-- Error Message -->
          <div v-if="submissionError" class="bg-red-50 border border-red-200 rounded-lg p-6 text-center">
            <ExclamationCircleIcon class="w-16 h-16 text-red-600 mx-auto mb-4" />
            <h3 class="text-2xl font-bold text-red-900 mb-2">Submission Failed</h3>
            <p class="text-red-700">
              {{ submissionError }}
            </p>
            <button
              type="button"
              class="mt-4 px-6 py-2 bg-red-600 text-white rounded-lg hover:bg-red-700 transition-colors"
              @click="resetSubmission"
            >
              Try Again
            </button>
          </div>
        </div>

        <!-- Navigation Buttons -->
        <div class="flex justify-between mt-8 pt-6 border-t border-gray-200">
          <button
            v-if="currentStep > 1 && !submissionSuccess"
            type="button"
            class="px-6 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 transition-colors font-medium"
            @click="previousStep"
          >
            Previous
          </button>
          <div v-else></div>

          <button
            v-if="currentStep < 5"
            type="button"
            class="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium disabled:bg-gray-400 disabled:cursor-not-allowed"
            :disabled="!canProceedToNextStep"
            @click="nextStep"
          >
            Next
          </button>

          <button
            v-else-if="!submissionSuccess"
            type="button"
            class="px-6 py-2 bg-green-600 text-white rounded-lg hover:bg-green-700 transition-colors font-medium disabled:bg-gray-400 disabled:cursor-not-allowed flex items-center gap-2"
            :disabled="isSubmitting"
            @click="submitRegistration"
          >
            <span v-if="isSubmitting" class="inline-block w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
            <span>{{ isSubmitting ? 'Submitting...' : 'Submit Registration' }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import { useRouter } from 'vue-router'
import { CheckIcon, CheckCircleIcon, ExclamationCircleIcon } from '@heroicons/vue/24/solid'

const router = useRouter()

// TypeScript Interface
interface RegistrationData {
  // Step 1
  organizationName: string
  businessDomain: string
  industry: string
  companySize: string
  // Step 2
  contactName: string
  email: string
  phone: string
  country: string
  addressLine1: string
  addressLine2?: string
  city: string
  state: string
  postalCode: string
  // Step 3
  selectedPlan: 'starter' | 'professional' | 'enterprise' | ''
  // Step 4 - Admin account info (password setup happens after activation)
  adminFirstName: string
  adminLastName: string
  adminEmail: string
  termsAccepted: boolean
}

// Form Data
const formData = ref<RegistrationData>({
  organizationName: '',
  businessDomain: '',
  industry: '',
  companySize: '',
  contactName: '',
  email: '',
  phone: '',
  country: '',
  addressLine1: '',
  addressLine2: '',
  city: '',
  state: '',
  postalCode: '',
  selectedPlan: '',
  adminFirstName: '',
  adminLastName: '',
  adminEmail: '',
  termsAccepted: false
})

// Error State
const errors = ref<Partial<Record<keyof RegistrationData, string>>>({})

// Current Step
const currentStep = ref(1)

// Steps Configuration
const steps = [
  { number: 1, name: 'Organization' },
  { number: 2, name: 'Contact' },
  { number: 3, name: 'Plan' },
  { number: 4, name: 'Admin' },
  { number: 5, name: 'Review' }
]

// Submission State
const isSubmitting = ref(false)
const submissionSuccess = ref(false)
const submissionError = ref('')

// Step Class Styling
const getStepClass = (stepNumber: number) => {
  if (stepNumber < currentStep.value) {
    return 'bg-blue-600 text-white'
  } else if (stepNumber === currentStep.value) {
    return 'bg-blue-600 text-white ring-4 ring-blue-200'
  } else {
    return 'bg-gray-300 text-gray-600'
  }
}

// Validation Functions
const validateField = (field: keyof RegistrationData) => {
  errors.value[field] = ''

  switch (field) {
    case 'organizationName':
      if (!formData.value.organizationName.trim()) {
        errors.value[field] = 'Organization name is required'
      }
      break
    case 'businessDomain':
      if (!formData.value.businessDomain.trim()) {
        errors.value[field] = 'Business domain is required'
      } else if (!/^[a-z0-9-]+$/.test(formData.value.businessDomain)) {
        errors.value[field] = 'Domain can only contain lowercase letters, numbers, and hyphens'
      }
      break
    case 'industry':
      if (!formData.value.industry) {
        errors.value[field] = 'Please select an industry'
      }
      break
    case 'companySize':
      if (!formData.value.companySize) {
        errors.value[field] = 'Please select company size'
      }
      break
    case 'contactName':
      if (!formData.value.contactName.trim()) {
        errors.value[field] = 'Contact name is required'
      }
      break
    case 'email':
      if (!formData.value.email.trim()) {
        errors.value[field] = 'Email is required'
      } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(formData.value.email)) {
        errors.value[field] = 'Please enter a valid email address'
      }
      break
    case 'phone':
      if (!formData.value.phone.trim()) {
        errors.value[field] = 'Phone number is required'
      } else if (!phoneValid.value) {
        // PhoneInput shows the specific message under the field.
        errors.value[field] = 'Please enter a valid phone number'
      }
      break
    case 'country':
      if (!formData.value.country) {
        errors.value[field] = 'Please select a country'
      }
      break
    case 'addressLine1':
      if (!formData.value.addressLine1.trim()) {
        errors.value[field] = 'Address is required'
      }
      break
    case 'city':
      if (!formData.value.city.trim()) {
        errors.value[field] = 'City is required'
      }
      break
    case 'state':
      if (!formData.value.state.trim()) {
        errors.value[field] = 'State/Province is required'
      }
      break
    case 'postalCode':
      if (!formData.value.postalCode.trim()) {
        errors.value[field] = 'Postal code is required'
      }
      break
    case 'selectedPlan':
      if (!formData.value.selectedPlan) {
        errors.value[field] = 'Please select a plan'
      }
      break
    case 'adminFirstName':
      if (!formData.value.adminFirstName.trim()) {
        errors.value[field] = 'First name is required'
      }
      break
    case 'adminLastName':
      if (!formData.value.adminLastName.trim()) {
        errors.value[field] = 'Last name is required'
      }
      break
    case 'adminEmail':
      if (!formData.value.adminEmail.trim()) {
        errors.value[field] = 'Admin email is required'
      } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(formData.value.adminEmail)) {
        errors.value[field] = 'Please enter a valid email address'
      } else if (formData.value.adminEmail !== formData.value.email) {
        errors.value[field] = 'Admin email must match contact email'
      }
      break
    case 'termsAccepted':
      if (!formData.value.termsAccepted) {
        errors.value[field] = 'You must accept the terms and conditions'
      }
      break
  }
}

const validateStep = (step: number): boolean => {
  let isValid = true

  switch (step) {
    case 1:
      ;['organizationName', 'businessDomain', 'industry', 'companySize'].forEach((field) => {
        validateField(field as keyof RegistrationData)
        if (errors.value[field as keyof RegistrationData]) isValid = false
      })
      break
    case 2:
      ;['contactName', 'email', 'phone', 'country', 'addressLine1', 'city', 'state', 'postalCode'].forEach((field) => {
        validateField(field as keyof RegistrationData)
        if (errors.value[field as keyof RegistrationData]) isValid = false
      })
      break
    case 3:
      validateField('selectedPlan')
      if (errors.value.selectedPlan) isValid = false
      break
    case 4:
      ;['adminFirstName', 'adminLastName', 'adminEmail', 'termsAccepted'].forEach(
        (field) => {
          validateField(field as keyof RegistrationData)
          if (errors.value[field as keyof RegistrationData]) isValid = false
        }
      )
      break
  }

  return isValid
}

// Can Proceed to Next Step
// Reported by PhoneInput (libphonenumber check against the chosen country).
const phoneValid = ref(true)

const canProceedToNextStep = computed(() => {
  switch (currentStep.value) {
    case 1:
      return (
        formData.value.organizationName &&
        formData.value.businessDomain &&
        formData.value.industry &&
        formData.value.companySize
      )
    case 2:
      return (
        formData.value.contactName &&
        formData.value.email &&
        formData.value.phone &&
        phoneValid.value &&
        formData.value.country &&
        formData.value.addressLine1 &&
        formData.value.city &&
        formData.value.state &&
        formData.value.postalCode
      )
    case 3:
      return !!formData.value.selectedPlan
    case 4:
      return (
        formData.value.adminFirstName &&
        formData.value.adminLastName &&
        formData.value.adminEmail &&
        formData.value.termsAccepted
      )
    default:
      return true
  }
})

// Navigation Functions
const nextStep = () => {
  if (validateStep(currentStep.value)) {
    currentStep.value++
  }
}

const previousStep = () => {
  currentStep.value--
}

const goToStep = (step: number) => {
  currentStep.value = step
}

// Plan Selection
const selectPlan = (plan: 'starter' | 'professional' | 'enterprise') => {
  formData.value.selectedPlan = plan
  errors.value.selectedPlan = ''
}

// Helper Functions
const formatIndustry = (industry: string): string => {
  const industryMap: Record<string, string> = {
    real_estate: 'Real Estate',
    property_management: 'Property Management',
    sales: 'Sales',
    other: 'Other'
  }
  return industryMap[industry] || industry
}

const getCountryName = (code: string): string => {
  const countryMap: Record<string, string> = {
    US: 'United States',
    CA: 'Canada',
    GB: 'United Kingdom',
    AU: 'Australia',
    FR: 'France',
    DE: 'Germany',
    JP: 'Japan',
    other: 'Other'
  }
  return countryMap[code] || code
}

const getPlanPrice = (plan: string): string => {
  const priceMap: Record<string, string> = {
    starter: '$29',
    professional: '$99',
    enterprise: 'Custom'
  }
  return priceMap[plan] || ''
}

// Submit Registration
const submitRegistration = async () => {
  if (!validateStep(4)) {
    return
  }

  isSubmitting.value = true
  submissionError.value = ''

  try {
    // Mock API call with 2-second delay
    await new Promise((resolve, reject) => {
      setTimeout(() => {
        // Simulate 90% success rate
        if (Math.random() > 0.1) {
          resolve(true)
        } else {
          reject(new Error('Network error. Please try again.'))
        }
      }, 2000)
    })

    submissionSuccess.value = true
  } catch (error) {
    submissionError.value = error instanceof Error ? error.message : 'An unexpected error occurred. Please try again.'
  } finally {
    isSubmitting.value = false
  }
}

const resetSubmission = () => {
  submissionError.value = ''
  isSubmitting.value = false
}

// Navigate to Activation Page
const goToActivation = () => {
  router.push({ name: 'tenant-activation' })
}
</script>

<style scoped>
/* Additional custom styles if needed */
.animate-spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
</style>
