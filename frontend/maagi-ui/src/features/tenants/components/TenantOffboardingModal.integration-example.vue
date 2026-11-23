<template>
  <div>
    <!-- Example: Integration in Tenant Management Table -->
    <div class="px-4 sm:px-6 lg:px-8">
      <div class="sm:flex sm:items-center">
        <div class="sm:flex-auto">
          <h1 class="text-xl font-semibold text-gray-900">Tenant Management</h1>
          <p class="mt-2 text-sm text-gray-700">
            Manage tenant accounts, subscriptions, and lifecycle operations
          </p>
        </div>
      </div>

      <!-- Tenant Table -->
      <div class="mt-8 flex flex-col">
        <div class="-my-2 -mx-4 overflow-x-auto sm:-mx-6 lg:-mx-8">
          <div class="inline-block min-w-full py-2 align-middle md:px-6 lg:px-8">
            <div class="overflow-hidden shadow ring-1 ring-black ring-opacity-5 md:rounded-lg">
              <table class="min-w-full divide-y divide-gray-300">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="py-3.5 pl-4 pr-3 text-left text-sm font-semibold text-gray-900 sm:pl-6">
                      Tenant
                    </th>
                    <th class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900">
                      Status
                    </th>
                    <th class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900">
                      Users
                    </th>
                    <th class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900">
                      Properties
                    </th>
                    <th class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900">
                      Plan
                    </th>
                    <th class="relative py-3.5 pl-3 pr-4 sm:pr-6">
                      <span class="sr-only">Actions</span>
                    </th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-200 bg-white">
                  <tr v-for="tenant in tenants" :key="tenant.id">
                    <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm sm:pl-6">
                      <div class="flex items-center">
                        <div class="h-10 w-10 flex-shrink-0">
                          <div class="h-10 w-10 rounded-full bg-primary-100 flex items-center justify-center">
                            <span class="text-sm font-medium text-primary-700">
                              {{ tenant.name.charAt(0).toUpperCase() }}
                            </span>
                          </div>
                        </div>
                        <div class="ml-4">
                          <div class="font-medium text-gray-900">{{ tenant.name }}</div>
                          <div class="text-gray-500">{{ tenant.domain }}.maagi.com</div>
                        </div>
                      </div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500">
                      <span
                        class="inline-flex rounded-full px-2 text-xs font-semibold leading-5"
                        :class="getStatusClass(tenant.status)"
                      >
                        {{ tenant.status }}
                      </span>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500">
                      {{ tenant.userCount }}
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500">
                      {{ tenant.propertyCount }}
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500">
                      {{ tenant.plan }}
                    </td>
                    <td class="relative whitespace-nowrap py-4 pl-3 pr-4 text-right text-sm font-medium sm:pr-6">
                      <Menu as="div" class="relative inline-block text-left">
                        <div>
                          <MenuButton class="inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50">
                            Actions
                            <ChevronDownIcon class="-mr-1 ml-2 h-5 w-5 text-gray-400" aria-hidden="true" />
                          </MenuButton>
                        </div>

                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-white shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                            <div class="py-1">
                              <MenuItem v-slot="{ active }">
                                <button
                                  @click="viewTenantDetails(tenant)"
                                  :class="[active ? 'bg-gray-100 text-gray-900' : 'text-gray-700', 'group flex items-center px-4 py-2 text-sm w-full']"
                                >
                                  <EyeIcon class="mr-3 h-5 w-5 text-gray-400 group-hover:text-gray-500" aria-hidden="true" />
                                  View Details
                                </button>
                              </MenuItem>
                              <MenuItem v-slot="{ active }">
                                <button
                                  @click="editTenant(tenant)"
                                  :class="[active ? 'bg-gray-100 text-gray-900' : 'text-gray-700', 'group flex items-center px-4 py-2 text-sm w-full']"
                                >
                                  <PencilIcon class="mr-3 h-5 w-5 text-gray-400 group-hover:text-gray-500" aria-hidden="true" />
                                  Edit Settings
                                </button>
                              </MenuItem>
                              <MenuItem v-if="tenant.status === 'suspended'" v-slot="{ active }">
                                <button
                                  @click="reactivateTenant(tenant)"
                                  :class="[active ? 'bg-gray-100 text-gray-900' : 'text-gray-700', 'group flex items-center px-4 py-2 text-sm w-full']"
                                >
                                  <PlayIcon class="mr-3 h-5 w-5 text-green-400 group-hover:text-green-500" aria-hidden="true" />
                                  Reactivate
                                </button>
                              </MenuItem>
                              <div class="border-t border-gray-100"></div>
                              <MenuItem v-slot="{ active }">
                                <button
                                  @click="openOffboardingModal(tenant)"
                                  :class="[active ? 'bg-red-50 text-red-900' : 'text-red-700', 'group flex items-center px-4 py-2 text-sm w-full']"
                                >
                                  <ExclamationTriangleIcon class="mr-3 h-5 w-5 text-red-400 group-hover:text-red-500" aria-hidden="true" />
                                  Offboard Tenant
                                </button>
                              </MenuItem>
                            </div>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Offboarding Modal -->
    <TenantOffboardingModal
      :is-open="showOffboardingModal"
      :tenant="selectedTenant"
      @close="handleCloseModal"
      @confirm="handleOffboardingConfirm"
    />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  ChevronDownIcon,
  ExclamationTriangleIcon,
  EyeIcon,
  PencilIcon,
  PlayIcon
} from '@heroicons/vue/24/outline'
import TenantOffboardingModal from './TenantOffboardingModal.vue'
import { useRouter } from 'vue-router'
import { useNotificationStore } from '@/stores/notification'

// Mock data - replace with actual API call
const tenants = ref([
  {
    id: 'tenant-001',
    name: 'Acme Real Estate',
    domain: 'acme-realty',
    status: 'active',
    userCount: 45,
    propertyCount: 120,
    plan: 'Enterprise'
  },
  {
    id: 'tenant-002',
    name: 'Prime Properties Inc',
    domain: 'prime-properties',
    status: 'active',
    userCount: 12,
    propertyCount: 35,
    plan: 'Professional'
  },
  {
    id: 'tenant-003',
    name: 'Urban Living Management',
    domain: 'urban-living',
    status: 'suspended',
    userCount: 78,
    propertyCount: 250,
    plan: 'Enterprise'
  },
  {
    id: 'tenant-004',
    name: 'Sunset Realty Group',
    domain: 'sunset-realty',
    status: 'active',
    userCount: 8,
    propertyCount: 15,
    plan: 'Starter'
  }
])

const router = useRouter()
const notifications = useNotificationStore()

const showOffboardingModal = ref(false)
const selectedTenant = ref(null)

// Helper function
const getStatusClass = (status: string) => {
  const classes = {
    active: 'bg-green-100 text-green-800',
    suspended: 'bg-red-100 text-red-800',
    pending: 'bg-yellow-100 text-yellow-800',
    inactive: 'bg-gray-100 text-gray-800'
  }
  return classes[status as keyof typeof classes] || classes.inactive
}

// Action handlers
const viewTenantDetails = (tenant: any) => {
  router.push(`/tenants/${tenant.id}`)
}

const editTenant = (tenant: any) => {
  router.push(`/tenants/${tenant.id}/edit`)
}

const reactivateTenant = async (tenant: any) => {
  try {
    // API call to reactivate tenant
    // await tenantService.reactivate(tenant.id)

    notifications.success({
      title: 'Tenant Reactivated',
      message: `${tenant.name} has been successfully reactivated.`
    })

    // Update local state
    tenant.status = 'active'
  } catch (error) {
    notifications.error({
      title: 'Reactivation Failed',
      message: error.message || 'Failed to reactivate tenant.'
    })
  }
}

const openOffboardingModal = (tenant: any) => {
  selectedTenant.value = {
    id: tenant.id,
    name: tenant.name,
    userCount: tenant.userCount,
    propertyCount: tenant.propertyCount
  }
  showOffboardingModal.value = true
}

const handleCloseModal = () => {
  showOffboardingModal.value = false
  selectedTenant.value = null
}

const handleOffboardingConfirm = async (data: any) => {
  try {
    // API call to initiate offboarding
    // const result = await tenantService.offboard(data)

    console.log('Offboarding data:', data)

    notifications.success({
      title: 'Offboarding Initiated',
      message: `${data.tenantName} has been scheduled for ${data.deactivationType} deactivation.`,
      duration: 5000
    })

    // Update tenant status in local state
    const tenant = tenants.value.find(t => t.id === data.tenantId)
    if (tenant) {
      tenant.status = data.deactivationType === 'soft' ? 'suspended' : 'pending'
    }

    // Close modal
    handleCloseModal()

    // Optionally navigate to operations center
    // router.push('/tenants/operations')

  } catch (error) {
    notifications.error({
      title: 'Offboarding Failed',
      message: error.message || 'Failed to initiate offboarding process.'
    })
  }
}
</script>
