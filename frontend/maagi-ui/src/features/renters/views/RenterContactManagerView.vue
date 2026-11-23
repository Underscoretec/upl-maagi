<template>
  <div class="renter-contacts-view p-6">
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">
        {{ $t('renter.communication.contactManager') }}
      </h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('renter.communication.contactManagerDescription') }}
      </p>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      
      <!-- Property Management -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex items-center">
            <BuildingOfficeIcon class="h-6 w-6 text-blue-600 mr-3" />
            <h2 class="text-lg font-medium text-gray-900">
              {{ $t('renter.communication.propertyManagement') }}
            </h2>
          </div>
        </div>
        <div class="p-6">
          <div class="space-y-4">
            <div class="flex items-start space-x-3">
              <UserIcon class="h-10 w-10 rounded-full bg-blue-100 p-2 text-blue-600" />
              <div class="flex-1">
                <h3 class="text-sm font-medium text-gray-900">Sarah Johnson</h3>
                <p class="text-sm text-gray-500">Property Manager</p>
                <div class="mt-2 flex flex-col space-y-1">
                  <a href="mailto:sarah.johnson@property.com" class="text-sm text-blue-600 hover:text-blue-500">sarah.johnson@property.com</a>
                  <a href="tel:+1234567890" class="text-sm text-blue-600 hover:text-blue-500">+1 (234) 567-8900</a>
                </div>
                <div class="mt-3">
                  <button class="text-xs bg-blue-50 text-blue-700 px-2 py-1 rounded">
                    {{ $t('renter.communication.sendMessage') }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Maintenance Team -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex items-center">
            <WrenchScrewdriverIcon class="h-6 w-6 text-orange-600 mr-3" />
            <h2 class="text-lg font-medium text-gray-900">
              {{ $t('renter.communication.maintenanceTeam') }}
            </h2>
          </div>
        </div>
        <div class="p-6">
          <div class="space-y-4">
            <div class="flex items-start space-x-3">
              <UserIcon class="h-10 w-10 rounded-full bg-orange-100 p-2 text-orange-600" />
              <div class="flex-1">
                <h3 class="text-sm font-medium text-gray-900">Mike Rodriguez</h3>
                <p class="text-sm text-gray-500">Maintenance Supervisor</p>
                <div class="mt-2 flex flex-col space-y-1">
                  <a href="mailto:maintenance@property.com" class="text-sm text-blue-600 hover:text-blue-500">maintenance@property.com</a>
                  <a href="tel:+1234567891" class="text-sm text-blue-600 hover:text-blue-500">+1 (234) 567-8901</a>
                </div>
                <div class="mt-3 space-x-2">
                  <button class="text-xs bg-orange-50 text-orange-700 px-2 py-1 rounded">
                    {{ $t('renter.communication.sendMessage') }}
                  </button>
                  <button class="text-xs bg-red-50 text-red-700 px-2 py-1 rounded">
                    {{ $t('renter.communication.emergency') }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Emergency Contacts -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex items-center">
            <ExclamationTriangleIcon class="h-6 w-6 text-red-600 mr-3" />
            <h2 class="text-lg font-medium text-gray-900">
              {{ $t('renter.communication.emergencyContacts') }}
            </h2>
          </div>
        </div>
        <div class="p-6">
          <div class="space-y-4">
            <div class="bg-red-50 border border-red-200 rounded-md p-4">
              <div class="flex items-center">
                <PhoneIcon class="h-5 w-5 text-red-600 mr-2" />
                <div>
                  <h4 class="text-sm font-medium text-red-900">24/7 Emergency Line</h4>
                  <a href="tel:+1234567999" class="text-lg font-bold text-red-700">+1 (234) 567-9999</a>
                  <p class="text-xs text-red-600 mt-1">For urgent maintenance issues</p>
                </div>
              </div>
            </div>
            
            <div class="space-y-3">
              <div>
                <h4 class="text-sm font-medium text-gray-900">Fire Department</h4>
                <a href="tel:911" class="text-blue-600 hover:text-blue-500">911</a>
              </div>
              <div>
                <h4 class="text-sm font-medium text-gray-900">Police</h4>
                <a href="tel:911" class="text-blue-600 hover:text-blue-500">911</a>
              </div>
              <div>
                <h4 class="text-sm font-medium text-gray-900">Gas Company</h4>
                <a href="tel:+1234567988" class="text-blue-600 hover:text-blue-500">+1 (234) 567-9988</a>
              </div>
              <div>
                <h4 class="text-sm font-medium text-gray-900">Electric Company</h4>
                <a href="tel:+1234567987" class="text-blue-600 hover:text-blue-500">+1 (234) 567-9987</a>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Office Hours & Support -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex items-center">
            <ClockIcon class="h-6 w-6 text-green-600 mr-3" />
            <h2 class="text-lg font-medium text-gray-900">
              {{ $t('renter.communication.officeHours') }}
            </h2>
          </div>
        </div>
        <div class="p-6">
          <div class="space-y-3">
            <div class="flex justify-between">
              <span class="text-sm text-gray-900">Monday - Friday</span>
              <span class="text-sm text-gray-600">8:00 AM - 6:00 PM</span>
            </div>
            <div class="flex justify-between">
              <span class="text-sm text-gray-900">Saturday</span>
              <span class="text-sm text-gray-600">9:00 AM - 4:00 PM</span>
            </div>
            <div class="flex justify-between">
              <span class="text-sm text-gray-900">Sunday</span>
              <span class="text-sm text-gray-600">Closed</span>
            </div>
            <div class="border-t pt-3 mt-4">
              <h4 class="text-sm font-medium text-gray-900 mb-2">Online Support</h4>
              <p class="text-sm text-gray-600 mb-3">Available 24/7 through the tenant portal</p>
              <button class="text-xs bg-green-50 text-green-700 px-3 py-2 rounded">
                {{ $t('renter.communication.accessPortal') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Vendor Services -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex items-center">
            <CogIcon class="h-6 w-6 text-purple-600 mr-3" />
            <h2 class="text-lg font-medium text-gray-900">
              {{ $t('renter.communication.vendorServices') }}
            </h2>
          </div>
        </div>
        <div class="p-6">
          <div class="space-y-4">
            <div>
              <h4 class="text-sm font-medium text-gray-900">HVAC Service</h4>
              <p class="text-sm text-gray-600">CoolAir Systems</p>
              <a href="tel:+1234567976" class="text-sm text-blue-600 hover:text-blue-500">+1 (234) 567-9976</a>
            </div>
            <div>
              <h4 class="text-sm font-medium text-gray-900">Plumbing</h4>
              <p class="text-sm text-gray-600">QuickFix Plumbing</p>
              <a href="tel:+1234567975" class="text-sm text-blue-600 hover:text-blue-500">+1 (234) 567-9975</a>
            </div>
            <div>
              <h4 class="text-sm font-medium text-gray-900">Electrical</h4>
              <p class="text-sm text-gray-600">Bright Electric</p>
              <a href="tel:+1234567974" class="text-sm text-blue-600 hover:text-blue-500">+1 (234) 567-9974</a>
            </div>
          </div>
        </div>
      </div>

      <!-- Building Information -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex items-center">
            <InformationCircleIcon class="h-6 w-6 text-gray-600 mr-3" />
            <h2 class="text-lg font-medium text-gray-900">
              {{ $t('renter.communication.buildingInfo') }}
            </h2>
          </div>
        </div>
        <div class="p-6">
          <div class="space-y-3">
            <div>
              <h4 class="text-sm font-medium text-gray-900">Building Address</h4>
              <p class="text-sm text-gray-600">123 Main Street<br>Anytown, ST 12345</p>
            </div>
            <div>
              <h4 class="text-sm font-medium text-gray-900">Property Code</h4>
              <p class="text-sm text-gray-600">#MAIN123</p>
            </div>
            <div>
              <h4 class="text-sm font-medium text-gray-900">WiFi Network</h4>
              <p class="text-sm text-gray-600">Tenant_WiFi_Main</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { 
  UserGroupIcon, 
  UserIcon, 
  BuildingOfficeIcon, 
  WrenchScrewdriverIcon, 
  ExclamationTriangleIcon, 
  PhoneIcon, 
  ClockIcon, 
  CogIcon, 
  InformationCircleIcon 
} from '@heroicons/vue/24/outline'
</script>