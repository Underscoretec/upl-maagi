<template>
  <div class="p-6">
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>
    
    <div v-else-if="!tenant" class="text-center py-12">
      <h2 class="text-lg font-medium text-gray-900">{{ $t('tenants.common.notFound.title') }}</h2>
      <p class="mt-1 text-sm text-gray-500">{{ $t('tenants.common.notFound.message') }}</p>
      <div class="mt-6">
        <router-link
          :to="{ name: 'tenants-list' }"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
        >
          {{ $t('tenants.common.notFound.backToList') }}
        </router-link>
      </div>
    </div>

    <div v-else>
      <!-- Header -->
      <div class="flex items-center justify-between mb-8">
        <div class="flex items-center space-x-4">
          <router-link
            :to="{ name: 'tenant-detail', params: { id: tenant.id } }"
            class="text-gray-400 hover:text-gray-600"
          >
            <ArrowLeftIcon class="h-6 w-6" />
          </router-link>
          <div>
            <h1 class="text-2xl font-bold text-gray-900">{{ $t('tenants.edit.editTitle', { name: tenant.name }) }}</h1>
            <p class="text-sm text-gray-500">{{ $t('tenants.edit.subtitle') }}</p>
          </div>
        </div>
        <div class="flex items-center space-x-3">
          <button
            @click="resetForm"
            type="button"
            class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50"
          >
            {{ $t('tenants.edit.reset') }}
          </button>
          <button
            @click="saveTenant"
            :disabled="saving"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-md text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50"
          >
            <div v-if="saving" class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
            {{ saving ? $t('common.saving') : $t('tenants.edit.saveChanges') }}
          </button>
        </div>
      </div>

      <form @submit.prevent="saveTenant" class="space-y-8">
        <!-- General Settings -->
        <div class="bg-white rounded-lg shadow p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-6">{{ $t('tenants.edit.generalSettings') }}</h3>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.edit.orgName') }}</label>
              <input
                v-model="form.name"
                type="text"
                required
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.edit.domain') }}</label>
              <input
                v-model="form.domain"
                type="text"
                required
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('common.status') }}</label>
              <select
                v-model="form.status"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              >
                <option value="active">{{ $t('tenants.status.active') }}</option>
                <option value="inactive">{{ $t('tenants.status.inactive') }}</option>
                <option value="suspended">{{ $t('tenants.status.suspended') }}</option>
                <option value="pending">{{ $t('tenants.status.pending') }}</option>
              </select>
            </div>
          </div>
        </div>

        <!-- Feature Limits -->
        <div class="bg-white rounded-lg shadow p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-6">{{ $t('tenants.edit.featureLimits') }}</h3>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.edit.maxUsers') }}</label>
              <input
                v-model.number="form.settings.features.maxUsers"
                type="number"
                min="1"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.edit.maxProperties') }}</label>
              <input
                v-model.number="form.settings.features.maxProperties"
                type="number"
                min="1"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>
          </div>

          <div class="mt-6">
            <h4 class="text-sm font-medium text-gray-700 mb-4">{{ $t('tenants.edit.enabledModules') }}</h4>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div class="flex items-center">
                <input
                  v-model="form.settings.features.analyticsEnabled"
                  type="checkbox"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
                <label class="ml-2 block text-sm text-gray-900">{{ $t('tenants.edit.modules.analytics') }}</label>
              </div>
              <div class="flex items-center">
                <input
                  v-model="form.settings.features.maintenanceModule"
                  type="checkbox"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
                <label class="ml-2 block text-sm text-gray-900">{{ $t('tenants.edit.modules.maintenance') }}</label>
              </div>
              <div class="flex items-center">
                <input
                  v-model="form.settings.features.financialModule"
                  type="checkbox"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
                <label class="ml-2 block text-sm text-gray-900">{{ $t('tenants.edit.modules.financial') }}</label>
              </div>
              <div class="flex items-center">
                <input
                  v-model="form.settings.features.reportsModule"
                  type="checkbox"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
                <label class="ml-2 block text-sm text-gray-900">{{ $t('tenants.edit.modules.reports') }}</label>
              </div>
            </div>
          </div>
        </div>

        <!-- Security Settings -->
        <div class="bg-white rounded-lg shadow p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-6">{{ $t('tenants.edit.securitySettings') }}</h3>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.edit.sessionTimeoutSeconds') }}</label>
              <input
                v-model.number="form.settings.security.sessionTimeout"
                type="number"
                min="300"
                max="86400"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>
            <div class="flex items-center pt-6">
              <input
                v-model="form.settings.security.twoFactorRequired"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <label class="ml-2 block text-sm text-gray-900">{{ $t('tenants.edit.requireTwoFactor') }}</label>
            </div>
          </div>

          <div class="mt-6">
            <h4 class="text-sm font-medium text-gray-700 mb-4">{{ $t('tenants.edit.passwordPolicy') }}</h4>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.edit.minLength') }}</label>
                <input
                  v-model.number="form.settings.security.passwordPolicy.minLength"
                  type="number"
                  min="4"
                  max="128"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
                />
              </div>
              <div class="space-y-4">
                <div class="flex items-center">
                  <input
                    v-model="form.settings.security.passwordPolicy.requireUppercase"
                    type="checkbox"
                    class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                  />
                  <label class="ml-2 block text-sm text-gray-900">{{ $t('tenants.edit.requireUppercase') }}</label>
                </div>
                <div class="flex items-center">
                  <input
                    v-model="form.settings.security.passwordPolicy.requireLowercase"
                    type="checkbox"
                    class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                  />
                  <label class="ml-2 block text-sm text-gray-900">{{ $t('tenants.edit.requireLowercase') }}</label>
                </div>
                <div class="flex items-center">
                  <input
                    v-model="form.settings.security.passwordPolicy.requireNumbers"
                    type="checkbox"
                    class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                  />
                  <label class="ml-2 block text-sm text-gray-900">{{ $t('tenants.edit.requireNumbers') }}</label>
                </div>
                <div class="flex items-center">
                  <input
                    v-model="form.settings.security.passwordPolicy.requireSpecialChars"
                    type="checkbox"
                    class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                  />
                  <label class="ml-2 block text-sm text-gray-900">{{ $t('tenants.edit.requireSpecialChars') }}</label>
                </div>
              </div>
            </div>
          </div>

          <div class="mt-6">
            <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.edit.ipWhitelist') }}</label>
            <p class="text-xs text-gray-500 mb-2">{{ $t('tenants.edit.ipWhitelistHint') }}</p>
            <textarea
              v-model="ipWhitelistText"
              rows="3"
              :placeholder="$t('tenants.edit.ipWhitelistPlaceholder')"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            ></textarea>
          </div>
        </div>

        <!-- Branding Settings -->
        <div class="bg-white rounded-lg shadow p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-6">{{ $t('tenants.edit.branding') }}</h3>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.edit.primaryColor') }}</label>
              <div class="mt-1 flex items-center space-x-3">
                <input
                  v-model="form.settings.branding.primaryColor"
                  type="color"
                  class="h-10 w-20 rounded border border-gray-300"
                />
                <input
                  v-model="form.settings.branding.primaryColor"
                  type="text"
                  pattern="^#([A-Fa-f0-9]{6}|[A-Fa-f0-9]{3})$"
                  class="flex-1 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
                />
              </div>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.edit.secondaryColor') }}</label>
              <div class="mt-1 flex items-center space-x-3">
                <input
                  v-model="form.settings.branding.secondaryColor"
                  type="color"
                  class="h-10 w-20 rounded border border-gray-300"
                />
                <input
                  v-model="form.settings.branding.secondaryColor"
                  type="text"
                  pattern="^#([A-Fa-f0-9]{6}|[A-Fa-f0-9]{3})$"
                  class="flex-1 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
                />
              </div>
            </div>
          </div>

          <div class="mt-6">
            <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.edit.logoUrl') }}</label>
            <input
              v-model="form.settings.branding.logo"
              type="url"
              :placeholder="$t('tenants.edit.logoUrlPlaceholder')"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>

          <div class="mt-6">
            <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.edit.customCss') }}</label>
            <textarea
              v-model="form.settings.branding.customCss"
              rows="4"
              :placeholder="$t('tenants.edit.customCssPlaceholder')"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono text-sm"
            ></textarea>
          </div>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import { TenantService } from '@/features/tenants/services/tenantService'
import type { Tenant, UpdateTenantRequest } from '@/features/tenants/types/tenant'

const route = useRoute()
const router = useRouter()

// Data
const tenant = ref<Tenant | null>(null)
const loading = ref(true)
const saving = ref(false)

const form = ref<UpdateTenantRequest & { settings: any }>({
  name: '',
  domain: '',
  status: 'active',
  settings: {
    branding: {
      primaryColor: '#3B82F6',
      secondaryColor: '#1E40AF',
      logo: '',
      customCss: ''
    },
    features: {
      maxUsers: 50,
      maxProperties: 1000,
      analyticsEnabled: true,
      maintenanceModule: true,
      financialModule: true,
      reportsModule: true
    },
    security: {
      sessionTimeout: 3600,
      passwordPolicy: {
        minLength: 8,
        requireUppercase: true,
        requireLowercase: true,
        requireNumbers: true,
        requireSpecialChars: false
      },
      twoFactorRequired: false,
      ipWhitelist: []
    }
  }
})

// Computed
const ipWhitelistText = computed({
  get: () => form.value.settings.security.ipWhitelist?.join('\n') || '',
  set: (value: string) => {
    form.value.settings.security.ipWhitelist = value
      .split('\n')
      .map(line => line.trim())
      .filter(line => line.length > 0)
  }
})

// Methods
const loadTenant = async () => {
  loading.value = true
  try {
    const tenantId = route.params.id as string
    tenant.value = await TenantService.getTenant(tenantId)
    
    if (tenant.value) {
      // Populate form with tenant data
      form.value = {
        name: tenant.value.name,
        domain: tenant.value.domain,
        status: tenant.value.status,
        settings: {
          branding: { ...tenant.value.settings.branding },
          features: { ...tenant.value.settings.features },
          security: {
            ...tenant.value.settings.security,
            passwordPolicy: { ...tenant.value.settings.security.passwordPolicy }
          }
        }
      }
    }
  } catch (error) {
    console.error('Failed to load tenant:', error)
  } finally {
    loading.value = false
  }
}

const saveTenant = async () => {
  if (!tenant.value) return
  
  saving.value = true
  try {
    await TenantService.updateTenant(tenant.value.id, form.value)
    router.push({ name: 'tenant-detail', params: { id: tenant.value.id } })
  } catch (error) {
    console.error('Failed to save tenant:', error)
  } finally {
    saving.value = false
  }
}

const resetForm = () => {
  if (tenant.value) {
    form.value = {
      name: tenant.value.name,
      domain: tenant.value.domain,
      status: tenant.value.status,
      settings: {
        branding: { ...tenant.value.settings.branding },
        features: { ...tenant.value.settings.features },
        security: {
          ...tenant.value.settings.security,
          passwordPolicy: { ...tenant.value.settings.security.passwordPolicy }
        }
      }
    }
  }
}

// Lifecycle
onMounted(() => {
  loadTenant()
})
</script>