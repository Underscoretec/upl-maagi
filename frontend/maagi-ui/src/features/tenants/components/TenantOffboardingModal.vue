<template>
  <TransitionRoot appear :show="isOpen" as="template">
    <Dialog as="div" @close="handleClose" class="relative z-50">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-50 backdrop-blur-sm" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-4xl transform overflow-hidden rounded-2xl bg-white text-left align-middle shadow-xl transition-all">
              <!-- Header -->
              <div class="flex items-start justify-between px-6 pt-6 pb-4 border-b border-gray-200">
                <div class="flex items-center">
                  <div class="flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-orange-100">
                    <ExclamationTriangleIcon class="h-6 w-6 text-orange-600" />
                  </div>
                  <div class="ml-4">
                    <DialogTitle as="h3" class="text-xl leading-6 font-semibold text-gray-900">
                      Offboard Tenant: {{ tenant?.name || 'N/A' }}
                    </DialogTitle>
                    <p class="mt-1 text-sm text-gray-500">
                      Gracefully deactivate tenant account and manage data retention
                    </p>
                  </div>
                </div>
                <button
                  @click="handleClose"
                  :disabled="isProcessing"
                  class="text-gray-400 hover:text-gray-600 focus:outline-none disabled:opacity-50"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <!-- Step Indicator -->
              <div class="px-6 py-4 bg-gray-50 border-b border-gray-200">
                <div class="flex items-center justify-between">
                  <div
                    v-for="(step, index) in steps"
                    :key="step.id"
                    class="flex items-center"
                    :class="{ 'flex-1': index < steps.length - 1 }"
                  >
                    <div class="flex flex-col items-center">
                      <div
                        class="flex items-center justify-center w-10 h-10 rounded-full text-sm font-semibold transition-all"
                        :class="getStepIndicatorClass(index)"
                      >
                        <CheckIcon v-if="index < currentStep" class="h-5 w-5" />
                        <span v-else>{{ index + 1 }}</span>
                      </div>
                      <span
                        class="mt-2 text-xs font-medium whitespace-nowrap"
                        :class="index <= currentStep ? 'text-primary-600' : 'text-gray-400'"
                      >
                        {{ step.title }}
                      </span>
                    </div>
                    <div
                      v-if="index < steps.length - 1"
                      class="flex-1 h-0.5 mx-4 mt-0"
                      :class="index < currentStep ? 'bg-primary-600' : 'bg-gray-200'"
                    ></div>
                  </div>
                </div>
              </div>

              <!-- Content Area -->
              <div class="px-6 py-6 min-h-[400px]">
                <!-- Step 1: Pre-Offboarding Checklist -->
                <div v-if="currentStep === 0" class="space-y-4">
                  <div class="flex items-center justify-between mb-4">
                    <h4 class="text-base font-medium text-gray-900">Pre-Offboarding Checklist</h4>
                    <span class="text-sm text-gray-600">
                      {{ completedChecklistItems }}/{{ checklistItems.length }} completed
                    </span>
                  </div>

                  <div class="space-y-3">
                    <div
                      v-for="(item, index) in checklistItems"
                      :key="index"
                      class="flex items-start p-4 rounded-lg border transition-all"
                      :class="formData.checklistCompleted[index]
                        ? 'border-green-200 bg-green-50'
                        : 'border-gray-200 bg-white hover:bg-gray-50'"
                    >
                      <div class="flex items-center h-5">
                        <input
                          :id="`checklist-${index}`"
                          v-model="formData.checklistCompleted[index]"
                          type="checkbox"
                          class="h-5 w-5 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
                        />
                      </div>
                      <div class="ml-3 flex-1">
                        <label
                          :for="`checklist-${index}`"
                          class="text-sm font-medium cursor-pointer"
                          :class="formData.checklistCompleted[index] ? 'text-green-900' : 'text-gray-900'"
                        >
                          {{ item.label }}
                        </label>
                        <p class="mt-1 text-xs" :class="formData.checklistCompleted[index] ? 'text-green-600' : 'text-gray-500'">
                          {{ item.description }}
                        </p>
                      </div>
                      <CheckIcon v-if="formData.checklistCompleted[index]" class="ml-2 h-5 w-5 text-green-600" />
                    </div>
                  </div>

                  <div class="mt-4 p-4 bg-blue-50 border border-blue-200 rounded-lg">
                    <div class="flex">
                      <div class="flex-shrink-0">
                        <svg class="h-5 w-5 text-blue-400" viewBox="0 0 20 20" fill="currentColor">
                          <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd" />
                        </svg>
                      </div>
                      <div class="ml-3">
                        <p class="text-sm text-blue-800">
                          Please ensure all checklist items are completed before proceeding. This helps ensure a smooth offboarding process.
                        </p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 2: Deactivation Type Selection -->
                <div v-if="currentStep === 1" class="space-y-4">
                  <h4 class="text-base font-medium text-gray-900 mb-4">Select Deactivation Type</h4>

                  <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <!-- Soft Deactivation -->
                    <label
                      class="relative flex flex-col p-5 border-2 rounded-xl cursor-pointer transition-all hover:shadow-md"
                      :class="formData.deactivationType === 'soft'
                        ? 'border-orange-500 bg-orange-50'
                        : 'border-gray-200 bg-white'"
                    >
                      <input
                        v-model="formData.deactivationType"
                        type="radio"
                        value="soft"
                        class="sr-only"
                      />
                      <div class="flex items-start justify-between">
                        <div class="flex items-center">
                          <div class="flex-shrink-0 h-10 w-10 rounded-lg bg-orange-100 flex items-center justify-center">
                            <PauseIcon class="h-6 w-6 text-orange-600" />
                          </div>
                          <div class="ml-3">
                            <h5 class="text-sm font-semibold text-gray-900">Soft Deactivation</h5>
                            <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800 mt-1">
                              Recommended
                            </span>
                          </div>
                        </div>
                        <div v-if="formData.deactivationType === 'soft'" class="flex-shrink-0">
                          <div class="h-6 w-6 rounded-full bg-orange-500 flex items-center justify-center">
                            <CheckIcon class="h-4 w-4 text-white" />
                          </div>
                        </div>
                      </div>
                      <ul class="mt-4 space-y-2 text-sm text-gray-600">
                        <li class="flex items-center">
                          <CheckIcon class="h-4 w-4 text-orange-500 mr-2" />
                          Account suspended but data retained
                        </li>
                        <li class="flex items-center">
                          <CheckIcon class="h-4 w-4 text-orange-500 mr-2" />
                          Users cannot log in
                        </li>
                        <li class="flex items-center">
                          <CheckIcon class="h-4 w-4 text-orange-500 mr-2" />
                          Data accessible for grace period
                        </li>
                        <li class="flex items-center">
                          <CheckIcon class="h-4 w-4 text-orange-500 mr-2" />
                          Can be reactivated
                        </li>
                      </ul>
                    </label>

                    <!-- Hard Deactivation -->
                    <label
                      class="relative flex flex-col p-5 border-2 rounded-xl cursor-pointer transition-all hover:shadow-md"
                      :class="formData.deactivationType === 'hard'
                        ? 'border-red-500 bg-red-50'
                        : 'border-gray-200 bg-white'"
                    >
                      <input
                        v-model="formData.deactivationType"
                        type="radio"
                        value="hard"
                        class="sr-only"
                      />
                      <div class="flex items-start justify-between">
                        <div class="flex items-center">
                          <div class="flex-shrink-0 h-10 w-10 rounded-lg bg-red-100 flex items-center justify-center">
                            <TrashIcon class="h-6 w-6 text-red-600" />
                          </div>
                          <div class="ml-3">
                            <h5 class="text-sm font-semibold text-gray-900">Hard Deactivation</h5>
                            <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-red-100 text-red-800 mt-1">
                              Permanent
                            </span>
                          </div>
                        </div>
                        <div v-if="formData.deactivationType === 'hard'" class="flex-shrink-0">
                          <div class="h-6 w-6 rounded-full bg-red-500 flex items-center justify-center">
                            <CheckIcon class="h-4 w-4 text-white" />
                          </div>
                        </div>
                      </div>
                      <ul class="mt-4 space-y-2 text-sm text-gray-600">
                        <li class="flex items-center">
                          <XMarkIcon class="h-4 w-4 text-red-500 mr-2" />
                          Account permanently deleted
                        </li>
                        <li class="flex items-center">
                          <XMarkIcon class="h-4 w-4 text-red-500 mr-2" />
                          All data removed after grace period
                        </li>
                        <li class="flex items-center">
                          <XMarkIcon class="h-4 w-4 text-red-500 mr-2" />
                          Cannot be undone
                        </li>
                        <li class="flex items-center">
                          <XMarkIcon class="h-4 w-4 text-red-500 mr-2" />
                          Requires admin confirmation
                        </li>
                      </ul>
                    </label>
                  </div>

                  <div v-if="formData.deactivationType === 'hard'" class="mt-4 p-4 bg-red-50 border border-red-200 rounded-lg">
                    <div class="flex">
                      <div class="flex-shrink-0">
                        <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
                      </div>
                      <div class="ml-3">
                        <h3 class="text-sm font-medium text-red-800">Warning: Permanent Action</h3>
                        <div class="mt-2 text-sm text-red-700">
                          <p>This action cannot be undone. All tenant data will be permanently deleted after the grace period. Make sure you have exported all necessary data before proceeding.</p>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 3: Scheduling & Notifications -->
                <div v-if="currentStep === 2" class="space-y-6">
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-3">
                      Schedule Offboarding
                    </label>
                    <div class="space-y-3">
                      <label class="flex items-start p-4 border-2 rounded-lg cursor-pointer hover:bg-gray-50 transition-all"
                        :class="formData.scheduledDate === 'immediate' ? 'border-primary-500 bg-primary-50' : 'border-gray-200'">
                        <input
                          v-model="formData.scheduledDate"
                          type="radio"
                          value="immediate"
                          class="mt-1 h-4 w-4 text-primary-600 border-gray-300 focus:ring-primary-500"
                        />
                        <div class="ml-3 flex-1">
                          <span class="text-sm font-medium text-gray-900">Immediate</span>
                          <p class="mt-1 text-xs text-gray-500">Begin offboarding process right away</p>
                        </div>
                      </label>

                      <label class="flex items-start p-4 border-2 rounded-lg cursor-pointer hover:bg-gray-50 transition-all"
                        :class="formData.scheduledDate !== 'immediate' && formData.scheduledDate ? 'border-primary-500 bg-primary-50' : 'border-gray-200'">
                        <input
                          v-model="formData.scheduledDate"
                          type="radio"
                          value="scheduled"
                          class="mt-1 h-4 w-4 text-primary-600 border-gray-300 focus:ring-primary-500"
                        />
                        <div class="ml-3 flex-1">
                          <span class="text-sm font-medium text-gray-900">Scheduled</span>
                          <p class="mt-1 text-xs text-gray-500 mb-3">Choose a specific date and time</p>
                          <div v-if="formData.scheduledDate === 'scheduled'" class="mt-2">
                            <input
                              v-model="formData.scheduledDateTime"
                              type="datetime-local"
                              :min="minScheduledDate"
                              class="block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                            />
                          </div>
                        </div>
                      </label>
                    </div>
                  </div>

                  <div>
                    <label for="grace-period" class="block text-sm font-medium text-gray-700 mb-2">
                      Data Retention Grace Period
                    </label>
                    <select
                      id="grace-period"
                      v-model="formData.gracePeriod"
                      class="block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    >
                      <option :value="7">7 days</option>
                      <option :value="30">30 days (Recommended)</option>
                      <option :value="60">60 days</option>
                      <option :value="90">90 days</option>
                    </select>
                    <p class="mt-1 text-xs text-gray-500">
                      Data will be permanently deleted after this period expires
                    </p>
                  </div>

                  <div class="border-t border-gray-200 pt-6">
                    <div class="flex items-center justify-between">
                      <div class="flex-1">
                        <label for="notify-users" class="text-sm font-medium text-gray-900">
                          Notify Users
                        </label>
                        <p class="text-xs text-gray-500 mt-1">
                          Send email notification to all tenant users about the offboarding
                        </p>
                      </div>
                      <button
                        type="button"
                        @click="formData.notifyUsers = !formData.notifyUsers"
                        :class="formData.notifyUsers ? 'bg-primary-600' : 'bg-gray-200'"
                        class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
                      >
                        <span
                          :class="formData.notifyUsers ? 'translate-x-5' : 'translate-x-0'"
                          class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                        />
                      </button>
                    </div>

                    <!-- Notification Template Preview -->
                    <div v-if="formData.notifyUsers" class="mt-4">
                      <button
                        type="button"
                        @click="showNotificationPreview = !showNotificationPreview"
                        class="flex items-center text-sm font-medium text-primary-600 hover:text-primary-700"
                      >
                        <span>{{ showNotificationPreview ? 'Hide' : 'Show' }} Email Preview</span>
                        <ChevronDownIcon
                          class="ml-1 h-4 w-4 transition-transform"
                          :class="showNotificationPreview ? 'rotate-180' : ''"
                        />
                      </button>

                      <div v-if="showNotificationPreview" class="mt-3 p-4 bg-gray-50 border border-gray-200 rounded-lg text-sm">
                        <div class="font-medium text-gray-900 mb-2">Subject: Important Notice - Account Offboarding</div>
                        <div class="text-gray-600 space-y-2">
                          <p>Dear {{ tenant?.name }} Team,</p>
                          <p>This is to inform you that your tenant account is scheduled for {{ formData.deactivationType === 'soft' ? 'suspension' : 'permanent deactivation' }}.</p>
                          <p><strong>Scheduled Date:</strong> {{ formData.scheduledDate === 'immediate' ? 'Immediate' : formData.scheduledDateTime || 'TBD' }}</p>
                          <p><strong>Grace Period:</strong> {{ formData.gracePeriod }} days</p>
                          <p>Please ensure you have exported any important data before the grace period expires.</p>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 4: Data Export -->
                <div v-if="currentStep === 3" class="space-y-6">
                  <div class="flex items-center justify-between">
                    <div class="flex-1">
                      <label for="auto-export" class="text-sm font-medium text-gray-900">
                        Auto-generate Data Export
                      </label>
                      <p class="text-xs text-gray-500 mt-1">
                        Automatically create a comprehensive backup of all tenant data
                      </p>
                    </div>
                    <button
                      type="button"
                      @click="formData.dataExport.enabled = !formData.dataExport.enabled"
                      :class="formData.dataExport.enabled ? 'bg-primary-600' : 'bg-gray-200'"
                      class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
                    >
                      <span
                        :class="formData.dataExport.enabled ? 'translate-x-5' : 'translate-x-0'"
                        class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                      />
                    </button>
                  </div>

                  <div v-if="formData.dataExport.enabled" class="space-y-4">
                    <div>
                      <label for="export-format" class="block text-sm font-medium text-gray-700 mb-2">
                        Export Format
                      </label>
                      <select
                        id="export-format"
                        v-model="formData.dataExport.format"
                        class="block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                      >
                        <option value="json">JSON (Complete data structure)</option>
                        <option value="csv">CSV (Spreadsheet-friendly)</option>
                        <option value="pdf">PDF Report (Human-readable)</option>
                      </select>
                    </div>

                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-3">
                        Data to Include
                      </label>
                      <div class="space-y-3">
                        <label class="flex items-start p-3 border rounded-lg cursor-pointer hover:bg-gray-50 transition-all"
                          :class="formData.dataExport.includeUsers ? 'border-primary-200 bg-primary-50' : 'border-gray-200'">
                          <input
                            v-model="formData.dataExport.includeUsers"
                            type="checkbox"
                            class="mt-1 h-4 w-4 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
                          />
                          <div class="ml-3 flex-1">
                            <span class="text-sm font-medium text-gray-900">User Data</span>
                            <p class="text-xs text-gray-500">All user accounts, profiles, and permissions</p>
                          </div>
                        </label>

                        <label class="flex items-start p-3 border rounded-lg cursor-pointer hover:bg-gray-50 transition-all"
                          :class="formData.dataExport.includeProperties ? 'border-primary-200 bg-primary-50' : 'border-gray-200'">
                          <input
                            v-model="formData.dataExport.includeProperties"
                            type="checkbox"
                            class="mt-1 h-4 w-4 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
                          />
                          <div class="ml-3 flex-1">
                            <span class="text-sm font-medium text-gray-900">Property Listings</span>
                            <p class="text-xs text-gray-500">Properties, units, leases, and rental agreements</p>
                          </div>
                        </label>

                        <label class="flex items-start p-3 border rounded-lg cursor-pointer hover:bg-gray-50 transition-all"
                          :class="formData.dataExport.includeFinancials ? 'border-primary-200 bg-primary-50' : 'border-gray-200'">
                          <input
                            v-model="formData.dataExport.includeFinancials"
                            type="checkbox"
                            class="mt-1 h-4 w-4 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
                          />
                          <div class="ml-3 flex-1">
                            <span class="text-sm font-medium text-gray-900">Financial Records</span>
                            <p class="text-xs text-gray-500">Payments, invoices, transactions, and reports</p>
                          </div>
                        </label>

                        <label class="flex items-start p-3 border rounded-lg cursor-pointer hover:bg-gray-50 transition-all"
                          :class="formData.dataExport.includeDocuments ? 'border-primary-200 bg-primary-50' : 'border-gray-200'">
                          <input
                            v-model="formData.dataExport.includeDocuments"
                            type="checkbox"
                            class="mt-1 h-4 w-4 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
                          />
                          <div class="ml-3 flex-1">
                            <span class="text-sm font-medium text-gray-900">Documents and Files</span>
                            <p class="text-xs text-gray-500">Uploaded documents, contracts, and attachments</p>
                          </div>
                        </label>

                        <label class="flex items-start p-3 border rounded-lg cursor-pointer hover:bg-gray-50 transition-all"
                          :class="formData.dataExport.includeAuditLogs ? 'border-primary-200 bg-primary-50' : 'border-gray-200'">
                          <input
                            v-model="formData.dataExport.includeAuditLogs"
                            type="checkbox"
                            class="mt-1 h-4 w-4 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
                          />
                          <div class="ml-3 flex-1">
                            <span class="text-sm font-medium text-gray-900">Audit Logs</span>
                            <p class="text-xs text-gray-500">System activity logs and change history</p>
                          </div>
                        </label>
                      </div>
                    </div>

                    <div class="p-4 bg-gray-50 border border-gray-200 rounded-lg">
                      <div class="flex items-center justify-between">
                        <div>
                          <span class="text-sm font-medium text-gray-900">Estimated Export Size</span>
                          <p class="text-xs text-gray-500 mt-1">Based on selected data</p>
                        </div>
                        <div class="text-right">
                          <div class="text-lg font-semibold text-gray-900">
                            {{ calculatingSize ? 'Calculating...' : estimatedSize }}
                          </div>
                          <div v-if="!calculatingSize" class="text-xs text-gray-500">
                            {{ estimatedFileCount }} files
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 5: Final Confirmation -->
                <div v-if="currentStep === 4" class="space-y-6">
                  <div class="p-6 bg-gradient-to-br from-gray-50 to-gray-100 border border-gray-200 rounded-xl">
                    <h4 class="text-sm font-semibold text-gray-900 mb-4">Offboarding Summary</h4>
                    <dl class="space-y-3">
                      <div class="flex justify-between items-center pb-3 border-b border-gray-200">
                        <dt class="text-sm text-gray-600">Tenant Name</dt>
                        <dd class="text-sm font-medium text-gray-900">{{ tenant?.name }}</dd>
                      </div>
                      <div class="flex justify-between items-center pb-3 border-b border-gray-200">
                        <dt class="text-sm text-gray-600">Tenant ID</dt>
                        <dd class="text-sm font-mono font-medium text-gray-900">{{ tenant?.id }}</dd>
                      </div>
                      <div class="flex justify-between items-center pb-3 border-b border-gray-200">
                        <dt class="text-sm text-gray-600">Deactivation Type</dt>
                        <dd>
                          <span
                            class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                            :class="formData.deactivationType === 'soft'
                              ? 'bg-orange-100 text-orange-800'
                              : 'bg-red-100 text-red-800'"
                          >
                            {{ formData.deactivationType === 'soft' ? 'Soft Deactivation' : 'Hard Deactivation' }}
                          </span>
                        </dd>
                      </div>
                      <div class="flex justify-between items-center pb-3 border-b border-gray-200">
                        <dt class="text-sm text-gray-600">Scheduled Date</dt>
                        <dd class="text-sm font-medium text-gray-900">
                          {{ formData.scheduledDate === 'immediate' ? 'Immediate' : formData.scheduledDateTime || 'Not set' }}
                        </dd>
                      </div>
                      <div class="flex justify-between items-center pb-3 border-b border-gray-200">
                        <dt class="text-sm text-gray-600">Grace Period</dt>
                        <dd class="text-sm font-medium text-gray-900">{{ formData.gracePeriod }} days</dd>
                      </div>
                      <div class="flex justify-between items-center pb-3 border-b border-gray-200">
                        <dt class="text-sm text-gray-600">User Notification</dt>
                        <dd class="text-sm font-medium text-gray-900">{{ formData.notifyUsers ? 'Enabled' : 'Disabled' }}</dd>
                      </div>
                      <div class="flex justify-between items-center">
                        <dt class="text-sm text-gray-600">Data Export</dt>
                        <dd class="text-sm font-medium text-gray-900">
                          {{ formData.dataExport.enabled ? `Enabled (${formData.dataExport.format.toUpperCase()})` : 'Disabled' }}
                        </dd>
                      </div>
                    </dl>
                  </div>

                  <div>
                    <label for="confirmation-text" class="block text-sm font-medium text-gray-700 mb-2">
                      Type tenant name to confirm
                      <span class="text-red-500">*</span>
                    </label>
                    <input
                      id="confirmation-text"
                      v-model="formData.confirmationText"
                      type="text"
                      :placeholder="`Type '${tenant?.name}' to confirm`"
                      class="block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                      :class="{ 'border-red-300': confirmationTextError }"
                    />
                    <p v-if="confirmationTextError" class="mt-1 text-sm text-red-600">
                      Tenant name does not match
                    </p>
                  </div>

                  <div>
                    <label for="reason" class="block text-sm font-medium text-gray-700 mb-2">
                      Reason for Offboarding
                      <span class="text-red-500">*</span>
                    </label>
                    <textarea
                      id="reason"
                      v-model="formData.reason"
                      rows="4"
                      placeholder="Please provide a detailed reason for offboarding this tenant (minimum 20 characters)"
                      class="block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                      :class="{ 'border-red-300': reasonError }"
                    ></textarea>
                    <div class="mt-1 flex justify-between items-center">
                      <p v-if="reasonError" class="text-sm text-red-600">
                        Reason must be at least 20 characters
                      </p>
                      <p v-else class="text-sm text-gray-500">
                        {{ formData.reason.length }}/20 characters minimum
                      </p>
                    </div>
                  </div>

                  <div v-if="formData.deactivationType === 'hard'" class="p-4 bg-red-50 border-2 border-red-200 rounded-lg">
                    <div class="flex">
                      <div class="flex-shrink-0">
                        <ExclamationTriangleIcon class="h-6 w-6 text-red-400" />
                      </div>
                      <div class="ml-3">
                        <h3 class="text-sm font-medium text-red-800">Final Warning</h3>
                        <div class="mt-2 text-sm text-red-700">
                          <p class="font-semibold">This action is irreversible.</p>
                          <p class="mt-1">All data for {{ tenant?.name }} will be permanently deleted after the {{ formData.gracePeriod }}-day grace period. This includes:</p>
                          <ul class="list-disc list-inside mt-2 space-y-1">
                            <li>All user accounts and profiles</li>
                            <li>Property listings and lease agreements</li>
                            <li>Financial records and transactions</li>
                            <li>Documents and uploaded files</li>
                            <li>System configuration and settings</li>
                          </ul>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Success State -->
                <div v-if="showSuccess" class="flex flex-col items-center justify-center py-12">
                  <div class="flex items-center justify-center w-16 h-16 rounded-full bg-green-100 mb-4">
                    <CheckIcon class="h-10 w-10 text-green-600" />
                  </div>
                  <h3 class="text-lg font-semibold text-gray-900 mb-2">Offboarding Initiated Successfully</h3>
                  <p class="text-sm text-gray-600 text-center max-w-md mb-6">
                    The offboarding process for {{ tenant?.name }} has been initiated.
                    {{ formData.scheduledDate === 'immediate' ? 'The process will begin immediately.' : 'The scheduled offboarding will proceed as configured.' }}
                  </p>
                  <div class="w-full max-w-md p-4 bg-blue-50 border border-blue-200 rounded-lg">
                    <h4 class="text-sm font-medium text-blue-900 mb-2">Next Steps:</h4>
                    <ul class="text-sm text-blue-800 space-y-1">
                      <li v-if="formData.notifyUsers">• Email notifications will be sent to all users</li>
                      <li v-if="formData.dataExport.enabled">• Data export will be generated and made available for download</li>
                      <li>• Grace period of {{ formData.gracePeriod }} days begins now</li>
                      <li>• You can monitor the offboarding status in the Operations Center</li>
                    </ul>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div v-if="!showSuccess" class="px-6 py-4 bg-gray-50 border-t border-gray-200 flex items-center justify-between">
                <button
                  v-if="currentStep > 0"
                  type="button"
                  @click="previousStep"
                  :disabled="isProcessing"
                  class="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed transition-all"
                >
                  <ChevronLeftIcon class="h-4 w-4 mr-1" />
                  Previous
                </button>
                <div v-else></div>

                <div class="flex items-center space-x-3">
                  <button
                    type="button"
                    @click="handleClose"
                    :disabled="isProcessing"
                    class="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed transition-all"
                  >
                    Cancel
                  </button>

                  <button
                    v-if="currentStep < steps.length - 1"
                    type="button"
                    @click="nextStep"
                    :disabled="!canProceed || isProcessing"
                    class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed transition-all"
                  >
                    Next
                    <ChevronRightIcon class="h-4 w-4 ml-1" />
                  </button>

                  <button
                    v-else
                    type="button"
                    @click="submitOffboarding"
                    :disabled="!canSubmit || isProcessing"
                    class="inline-flex items-center px-5 py-2.5 border border-transparent text-sm font-medium rounded-md shadow-sm text-white focus:outline-none focus:ring-2 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-all"
                    :class="formData.deactivationType === 'hard'
                      ? 'bg-red-600 hover:bg-red-700 focus:ring-red-500'
                      : 'bg-orange-600 hover:bg-orange-700 focus:ring-orange-500'"
                  >
                    <component
                      v-if="isProcessing"
                      :is="ClockIcon"
                      class="animate-spin h-4 w-4 mr-2"
                    />
                    <DocumentArrowDownIcon v-else class="h-4 w-4 mr-2" />
                    {{ isProcessing ? 'Processing...' : 'Confirm Offboarding' }}
                  </button>
                </div>
              </div>

              <div v-else class="px-6 py-4 bg-gray-50 border-t border-gray-200 flex justify-end">
                <button
                  type="button"
                  @click="emit('close')"
                  class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-all"
                >
                  Close
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import {
  TransitionRoot,
  TransitionChild,
  Dialog,
  DialogPanel,
  DialogTitle
} from '@headlessui/vue'
import {
  XMarkIcon,
  ExclamationTriangleIcon,
  PauseIcon,
  TrashIcon,
  CheckIcon,
  DocumentArrowDownIcon,
  CalendarIcon,
  ClockIcon,
  ChevronDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'

// TypeScript Interfaces
interface OffboardingData {
  tenantId: string
  tenantName: string
  checklistCompleted: boolean[]
  deactivationType: 'soft' | 'hard' | null
  scheduledDate: string
  scheduledDateTime: string
  gracePeriod: number
  notifyUsers: boolean
  dataExport: {
    enabled: boolean
    format: 'json' | 'csv' | 'pdf'
    includeUsers: boolean
    includeProperties: boolean
    includeFinancials: boolean
    includeDocuments: boolean
    includeAuditLogs: boolean
  }
  confirmationText: string
  reason: string
}

interface Props {
  isOpen: boolean
  tenant: {
    id: string
    name: string
    userCount: number
    propertyCount: number
  } | null
}

const props = defineProps<Props>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'confirm', data: OffboardingData): void
}>()

// State
const currentStep = ref(0)
const isProcessing = ref(false)
const showSuccess = ref(false)
const showNotificationPreview = ref(false)
const calculatingSize = ref(false)
const estimatedSize = ref('2.5 GB')
const estimatedFileCount = ref(1247)

const steps = [
  { id: 'checklist', title: 'Checklist' },
  { id: 'type', title: 'Type' },
  { id: 'schedule', title: 'Schedule' },
  { id: 'export', title: 'Export' },
  { id: 'confirm', title: 'Confirm' }
]

const checklistItems = [
  {
    label: 'Notify all tenant users about deactivation',
    description: 'Ensure all users are informed about the upcoming account deactivation'
  },
  {
    label: 'Export tenant data (automatic backup)',
    description: 'Create comprehensive backup of all tenant data before proceeding'
  },
  {
    label: 'Archive active leases and contracts',
    description: 'Save copies of all active agreements and legal documents'
  },
  {
    label: 'Process final billing and payments',
    description: 'Settle all outstanding invoices and financial obligations'
  },
  {
    label: 'Disconnect third-party integrations',
    description: 'Remove connections to external services and APIs'
  },
  {
    label: 'Review compliance requirements',
    description: 'Ensure all data retention policies and legal requirements are met'
  }
]

const formData = ref<OffboardingData>({
  tenantId: '',
  tenantName: '',
  checklistCompleted: Array(checklistItems.length).fill(false),
  deactivationType: null,
  scheduledDate: 'immediate',
  scheduledDateTime: '',
  gracePeriod: 30,
  notifyUsers: true,
  dataExport: {
    enabled: true,
    format: 'json',
    includeUsers: true,
    includeProperties: true,
    includeFinancials: true,
    includeDocuments: true,
    includeAuditLogs: false
  },
  confirmationText: '',
  reason: ''
})

// Computed
const completedChecklistItems = computed(() => {
  return formData.value.checklistCompleted.filter(item => item).length
})

const allChecklistItemsCompleted = computed(() => {
  return completedChecklistItems.value === checklistItems.length
})

const minScheduledDate = computed(() => {
  const now = new Date()
  now.setHours(now.getHours() + 1)
  return now.toISOString().slice(0, 16)
})

const confirmationTextError = computed(() => {
  return formData.value.confirmationText.length > 0 &&
         formData.value.confirmationText !== props.tenant?.name
})

const reasonError = computed(() => {
  return formData.value.reason.length > 0 && formData.value.reason.length < 20
})

const canProceed = computed(() => {
  switch (currentStep.value) {
    case 0:
      return allChecklistItemsCompleted.value
    case 1:
      return formData.value.deactivationType !== null
    case 2:
      if (formData.value.scheduledDate === 'scheduled') {
        return formData.value.scheduledDateTime !== ''
      }
      return true
    case 3:
      return true
    case 4:
      return false // Handled by canSubmit
    default:
      return false
  }
})

const canSubmit = computed(() => {
  return formData.value.confirmationText === props.tenant?.name &&
         formData.value.reason.length >= 20
})

// Methods
const getStepIndicatorClass = (index: number) => {
  if (index < currentStep.value) {
    return 'bg-primary-600 text-white'
  } else if (index === currentStep.value) {
    return 'bg-primary-100 text-primary-600 border-2 border-primary-600'
  } else {
    return 'bg-gray-200 text-gray-500'
  }
}

const nextStep = () => {
  if (canProceed.value && currentStep.value < steps.length - 1) {
    currentStep.value++
  }
}

const previousStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const handleClose = () => {
  if (!isProcessing.value) {
    emit('close')
  }
}

const submitOffboarding = async () => {
  if (!canSubmit.value || isProcessing.value) return

  isProcessing.value = true

  try {
    // Simulate API call with 95% success rate
    await new Promise(resolve => setTimeout(resolve, 2000))

    if (Math.random() > 0.05) {
      // Success
      showSuccess.value = true

      // Emit the offboarding data
      setTimeout(() => {
        emit('confirm', formData.value)
      }, 2500)
    } else {
      // Error (5% failure rate for demo)
      alert('Offboarding request failed. Please try again.')
    }
  } catch (error) {
    console.error('Offboarding error:', error)
    alert('An error occurred during offboarding. Please try again.')
  } finally {
    isProcessing.value = false
  }
}

const calculateEstimatedSize = () => {
  calculatingSize.value = true

  // Simulate size calculation
  setTimeout(() => {
    let sizeInMB = 0
    let fileCount = 0

    if (formData.value.dataExport.includeUsers) {
      sizeInMB += (props.tenant?.userCount || 0) * 0.5
      fileCount += (props.tenant?.userCount || 0) * 2
    }
    if (formData.value.dataExport.includeProperties) {
      sizeInMB += (props.tenant?.propertyCount || 0) * 15
      fileCount += (props.tenant?.propertyCount || 0) * 8
    }
    if (formData.value.dataExport.includeFinancials) {
      sizeInMB += 450
      fileCount += 320
    }
    if (formData.value.dataExport.includeDocuments) {
      sizeInMB += 1800
      fileCount += 850
    }
    if (formData.value.dataExport.includeAuditLogs) {
      sizeInMB += 120
      fileCount += 45
    }

    // Format size
    if (sizeInMB > 1024) {
      estimatedSize.value = `~${(sizeInMB / 1024).toFixed(1)} GB`
    } else {
      estimatedSize.value = `~${Math.round(sizeInMB)} MB`
    }

    estimatedFileCount.value = fileCount
    calculatingSize.value = false
  }, 2000)
}

// Watchers
watch(() => formData.value.dataExport, () => {
  if (formData.value.dataExport.enabled) {
    calculateEstimatedSize()
  }
}, { deep: true })

watch(() => props.tenant, (newTenant) => {
  if (newTenant) {
    formData.value.tenantId = newTenant.id
    formData.value.tenantName = newTenant.name
  }
}, { immediate: true })

// Lifecycle
onMounted(() => {
  const now = new Date()
  now.setHours(now.getHours() + 24)
  formData.value.scheduledDateTime = now.toISOString().slice(0, 16)
})
</script>
