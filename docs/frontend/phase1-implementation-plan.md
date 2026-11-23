# 🎯 **Phase 1: Core Management Interfaces - Implementation Plan**

## 📋 **Overview**
Implementation of Phase 1 from the Vue.js UI Development Plan, focusing on core management interfaces with TailAdmin inspiration, I18N support, and comprehensive testing.

## 🏗️ **Project Foundation Setup**

### **Task 1: Project Initialization**
**Duration:** 2-3 days  
**Priority:** HIGH

#### **Deliverables:**
- [ ] Vue.js 3 + TypeScript project with Vite
- [ ] Quasar Framework integration
- [ ] Project structure following feature-based architecture
- [ ] Development environment configuration

#### **Technical Implementation:**
```bash
# Create Vue 3 project
npm create vue@latest maagi-ui
cd maagi-ui

# Configure with:
# ✅ TypeScript
# ✅ Router
# ✅ Pinia
# ✅ Vitest
# ✅ ESLint
# ✅ Prettier

# Install Quasar Framework
npm install quasar @quasar/extras
npm install --save-dev @quasar/vite-plugin

# Additional dependencies
npm install @tanstack/vue-query @vueuse/core axios socket.io-client
npm install vue-i18n@9 @intlify/unplugin-vue-i18n
npm install @playwright/test --save-dev
```

#### **Project Structure:**
```
maagi-ui/
├── src/
│   ├── features/
│   │   ├── auth/
│   │   ├── properties/
│   │   ├── users/
│   │   └── dashboard/
│   ├── shared/
│   │   ├── components/
│   │   ├── composables/
│   │   ├── services/
│   │   ├── types/
│   │   └── utils/
│   ├── locales/
│   │   ├── en.json
│   │   └── fr.json
│   ├── stores/
│   ├── router/
│   └── tests/
│       ├── unit/
│       ├── integration/
│       └── e2e/
├── public/
├── docs/
└── tests/
    └── playwright/
```

---

## 🌐 **Task 2: I18N Configuration**
**Duration:** 1-2 days  
**Priority:** HIGH

### **Implementation Details:**

#### **Vue I18N Setup:**
```typescript
// src/plugins/i18n.ts
import { createI18n } from 'vue-i18n'
import en from '@/locales/en.json'
import fr from '@/locales/fr.json'

export const i18n = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'en',
  messages: {
    en,
    fr
  }
})
```

#### **Locale Files Structure:**
```json
// src/locales/en.json
{
  "auth": {
    "login": "Login",
    "logout": "Logout",
    "email": "Email",
    "password": "Password",
    "forgotPassword": "Forgot Password?"
  },
  "property": {
    "title": "Properties",
    "create": "Create Property",
    "edit": "Edit Property",
    "delete": "Delete Property",
    "status": {
      "available": "Available",
      "sold": "Sold",
      "rented": "Rented"
    }
  },
  "navigation": {
    "dashboard": "Dashboard",
    "properties": "Properties",
    "users": "Users",
    "reports": "Reports"
  }
}
```

```json
// src/locales/fr.json
{
  "auth": {
    "login": "Connexion",
    "logout": "Déconnexion",
    "email": "Email",
    "password": "Mot de passe",
    "forgotPassword": "Mot de passe oublié?"
  },
  "property": {
    "title": "Propriétés",
    "create": "Créer une propriété",
    "edit": "Modifier la propriété",
    "delete": "Supprimer la propriété",
    "status": {
      "available": "Disponible",
      "sold": "Vendu",
      "rented": "Loué"
    }
  },
  "navigation": {
    "dashboard": "Tableau de bord",
    "properties": "Propriétés",
    "users": "Utilisateurs",
    "reports": "Rapports"
  }
}
```

#### **Language Switching Component:**
```vue
<!-- src/shared/components/LanguageSwitcher.vue -->
<template>
  <q-select
    v-model="currentLocale"
    :options="localeOptions"
    :label="$t('language')"
    dense
    outlined
    @update:model-value="changeLocale"
  >
    <template v-slot:option="scope">
      <q-item v-bind="scope.itemProps">
        <q-item-section avatar>
          <q-icon :name="scope.opt.icon" />
        </q-item-section>
        <q-item-section>
          <q-item-label>{{ scope.opt.label }}</q-item-label>
        </q-item-section>
      </q-item>
    </template>
  </q-select>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'

const { locale } = useI18n()

const localeOptions = [
  { label: 'English', value: 'en', icon: 'flag' },
  { label: 'Français', value: 'fr', icon: 'flag' }
]

const currentLocale = computed({
  get: () => locale.value,
  set: (value: string) => {
    locale.value = value
    localStorage.setItem('locale', value)
  }
})

const changeLocale = (newLocale: string) => {
  currentLocale.value = newLocale
}
</script>
```

---

## 🧪 **Task 3: Playwright E2E Testing Setup**
**Duration:** 2-3 days  
**Priority:** MEDIUM

### **Playwright Configuration:**
```typescript
// playwright.config.ts
import { defineConfig, devices } from '@playwright/test'

export default defineConfig({
  testDir: './tests/e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: 'html',
  
  use: {
    baseURL: 'http://localhost:5173',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
  },

  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
    {
      name: 'firefox',
      use: { ...devices['Desktop Firefox'] },
    },
    {
      name: 'webkit',
      use: { ...devices['Desktop Safari'] },
    },
    {
      name: 'Mobile Chrome',
      use: { ...devices['Pixel 5'] },
    },
  ],

  webServer: {
    command: 'npm run dev',
    url: 'http://localhost:5173',
    reuseExistingServer: !process.env.CI,
  },
})
```

### **E2E Test Examples:**
```typescript
// tests/e2e/auth.spec.ts
import { test, expect } from '@playwright/test'

test.describe('Authentication Flow', () => {
  test('should login successfully with valid credentials', async ({ page }) => {
    await page.goto('/login')
    
    // Test English version
    await expect(page.locator('h1')).toContainText('Login')
    
    await page.fill('[data-testid="email"]', 'admin@maagi-demo.com')
    await page.fill('[data-testid="password"]', 'admin123')
    await page.click('[data-testid="login-button"]')
    
    await expect(page).toHaveURL('/dashboard')
    await expect(page.locator('[data-testid="welcome-message"]')).toBeVisible()
  })

  test('should switch to French language', async ({ page }) => {
    await page.goto('/login')
    
    // Switch to French
    await page.click('[data-testid="language-switcher"]')
    await page.click('[data-testid="language-fr"]')
    
    // Verify French content
    await expect(page.locator('h1')).toContainText('Connexion')
    await expect(page.locator('[data-testid="email-label"]')).toContainText('Email')
    await expect(page.locator('[data-testid="password-label"]')).toContainText('Mot de passe')
  })
})
```

```typescript
// tests/e2e/properties.spec.ts
import { test, expect } from '@playwright/test'

test.describe('Property Management', () => {
  test.beforeEach(async ({ page }) => {
    // Login before each test
    await page.goto('/login')
    await page.fill('[data-testid="email"]', 'admin@maagi-demo.com')
    await page.fill('[data-testid="password"]', 'admin123')
    await page.click('[data-testid="login-button"]')
    await expect(page).toHaveURL('/dashboard')
  })

  test('should display properties list', async ({ page }) => {
    await page.goto('/properties')
    
    await expect(page.locator('[data-testid="properties-title"]')).toBeVisible()
    await expect(page.locator('[data-testid="properties-table"]')).toBeVisible()
    await expect(page.locator('[data-testid="create-property-button"]')).toBeVisible()
  })

  test('should create new property', async ({ page }) => {
    await page.goto('/properties')
    await page.click('[data-testid="create-property-button"]')
    
    await expect(page.locator('[data-testid="property-form"]')).toBeVisible()
    
    await page.fill('[data-testid="property-title"]', 'Test Property')
    await page.fill('[data-testid="property-price"]', '100000')
    await page.selectOption('[data-testid="property-type"]', 'apartment')
    await page.fill('[data-testid="property-address"]', '123 Test Street, Dakar')
    
    await page.click('[data-testid="save-property-button"]')
    
    await expect(page.locator('[data-testid="success-message"]')).toBeVisible()
    await expect(page).toHaveURL('/properties')
  })
})
```

---

## 🔐 **Sprint 1: Authentication & Layout Foundation (2 weeks)**

### **Task 4: TailAdmin-Inspired Layout System**
**Duration:** 3-4 days  
**Priority:** HIGH

#### **Main Layout Component:**
```vue
<!-- src/layouts/MainLayout.vue -->
<template>
  <q-layout view="lHh Lpr lFf">
    <!-- Header -->
    <q-header elevated class="bg-primary text-white">
      <q-toolbar>
        <q-btn
          flat
          dense
          round
          icon="menu"
          aria-label="Menu"
          @click="toggleLeftDrawer"
        />
        
        <q-toolbar-title>
          <div class="flex items-center gap-2">
            <img src="/logo.svg" alt="MAAGI" class="h-8 w-8" />
            <span class="text-lg font-semibold">MAAGI</span>
          </div>
        </q-toolbar-title>

        <q-space />

        <!-- Language Switcher -->
        <LanguageSwitcher class="mr-4" />

        <!-- User Menu -->
        <q-btn-dropdown
          flat
          round
          dense
          :icon="userAvatar"
        >
          <q-list>
            <q-item clickable v-close-popup @click="goToProfile">
              <q-item-section avatar>
                <q-icon name="person" />
              </q-item-section>
              <q-item-section>{{ $t('user.profile') }}</q-item-section>
            </q-item>
            
            <q-item clickable v-close-popup @click="logout">
              <q-item-section avatar>
                <q-icon name="logout" />
              </q-item-section>
              <q-item-section>{{ $t('auth.logout') }}</q-item-section>
            </q-item>
          </q-list>
        </q-btn-dropdown>
      </q-toolbar>
    </q-header>

    <!-- Sidebar Navigation -->
    <q-drawer
      v-model="leftDrawerOpen"
      show-if-above
      bordered
      class="bg-white"
      :width="280"
    >
      <SidebarNavigation />
    </q-drawer>

    <!-- Main Content -->
    <q-page-container>
      <router-view />
    </q-page-container>
  </q-layout>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import LanguageSwitcher from '@/shared/components/LanguageSwitcher.vue'
import SidebarNavigation from '@/shared/components/SidebarNavigation.vue'

const router = useRouter()
const authStore = useAuthStore()

const leftDrawerOpen = ref(false)

const userAvatar = 'account_circle'

const toggleLeftDrawer = () => {
  leftDrawerOpen.value = !leftDrawerOpen.value
}

const goToProfile = () => {
  router.push('/profile')
}

const logout = async () => {
  await authStore.logout()
  router.push('/login')
}
</script>
```

#### **Sidebar Navigation Component:**
```vue
<!-- src/shared/components/SidebarNavigation.vue -->
<template>
  <q-list>
    <!-- Dashboard -->
    <q-item
      clickable
      v-ripple
      :to="{ name: 'dashboard' }"
      active-class="bg-primary text-white"
    >
      <q-item-section avatar>
        <q-icon name="dashboard" />
      </q-item-section>
      <q-item-section>{{ $t('navigation.dashboard') }}</q-item-section>
    </q-item>

    <!-- Properties -->
    <q-expansion-item
      :label="$t('navigation.properties')"
      icon="home"
      :default-opened="isPropertiesSection"
    >
      <q-item
        clickable
        v-ripple
        :to="{ name: 'properties-list' }"
        active-class="bg-primary text-white"
        inset-level="1"
      >
        <q-item-section avatar>
          <q-icon name="list" />
        </q-item-section>
        <q-item-section>{{ $t('property.list') }}</q-item-section>
      </q-item>
      
      <q-item
        clickable
        v-ripple
        :to="{ name: 'properties-create' }"
        active-class="bg-primary text-white"
        inset-level="1"
      >
        <q-item-section avatar>
          <q-icon name="add" />
        </q-item-section>
        <q-item-section>{{ $t('property.create') }}</q-item-section>
      </q-item>
    </q-expansion-item>

    <!-- Users (Admin only) -->
    <q-expansion-item
      v-if="canAccessUsers"
      :label="$t('navigation.users')"
      icon="people"
      :default-opened="isUsersSection"
    >
      <q-item
        clickable
        v-ripple
        :to="{ name: 'users-list' }"
        active-class="bg-primary text-white"
        inset-level="1"
      >
        <q-item-section avatar>
          <q-icon name="list" />
        </q-item-section>
        <q-item-section>{{ $t('user.list') }}</q-item-section>
      </q-item>
    </q-expansion-item>

    <!-- Reports -->
    <q-item
      clickable
      v-ripple
      :to="{ name: 'reports' }"
      active-class="bg-primary text-white"
    >
      <q-item-section avatar>
        <q-icon name="assessment" />
      </q-item-section>
      <q-item-section>{{ $t('navigation.reports') }}</q-item-section>
    </q-item>
  </q-list>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const authStore = useAuthStore()

const isPropertiesSection = computed(() => 
  route.name?.toString().startsWith('properties') || false
)

const isUsersSection = computed(() => 
  route.name?.toString().startsWith('users') || false
)

const canAccessUsers = computed(() => 
  authStore.hasPermission('users', 'read')
)
</script>
```

### **Task 5: Authentication System**
**Duration:** 4-5 days  
**Priority:** HIGH

#### **Auth Store (Pinia):**
```typescript
// src/stores/auth.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { User, LoginCredentials } from '@/types/auth'
import { authApi } from '@/services/authApi'

export const useAuthStore = defineStore('auth', () => {
  // State
  const user = ref<User | null>(null)
  const token = ref<string | null>(localStorage.getItem('token'))
  const isLoading = ref(false)

  // Getters
  const isAuthenticated = computed(() => !!token.value && !!user.value)
  const userRole = computed(() => user.value?.userType)
  const tenantId = computed(() => user.value?.tenantId)

  // Actions
  async function login(credentials: LoginCredentials) {
    isLoading.value = true
    try {
      const response = await authApi.login(credentials)
      token.value = response.token
      user.value = response.user
      localStorage.setItem('token', response.token)
      return response
    } finally {
      isLoading.value = false
    }
  }

  async function logout() {
    try {
      if (token.value) {
        await authApi.logout()
      }
    } finally {
      user.value = null
      token.value = null
      localStorage.removeItem('token')
    }
  }

  async function fetchCurrentUser() {
    if (!token.value) return

    try {
      const userData = await authApi.getCurrentUser()
      user.value = userData
    } catch (error) {
      // Token might be invalid, logout
      await logout()
      throw error
    }
  }

  function hasPermission(resource: string, action: string): boolean {
    if (!user.value) return false
    return user.value.permissions?.[resource]?.includes(action) || false
  }

  return {
    // State
    user: readonly(user),
    token: readonly(token),
    isLoading: readonly(isLoading),
    // Getters
    isAuthenticated,
    userRole,
    tenantId,
    // Actions
    login,
    logout,
    fetchCurrentUser,
    hasPermission
  }
})
```

#### **Login Component:**
```vue
<!-- src/features/auth/components/LoginForm.vue -->
<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50">
    <div class="max-w-md w-full space-y-8">
      <div>
        <img class="mx-auto h-12 w-auto" src="/logo.svg" alt="MAAGI" />
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">
          {{ $t('auth.login') }}
        </h2>
      </div>
      
      <q-form @submit="onSubmit" class="mt-8 space-y-6">
        <div class="space-y-4">
          <q-input
            v-model="form.email"
            :label="$t('auth.email')"
            type="email"
            required
            outlined
            :error="!!errors.email"
            :error-message="errors.email"
            data-testid="email"
          />
          
          <q-input
            v-model="form.password"
            :label="$t('auth.password')"
            :type="showPassword ? 'text' : 'password'"
            required
            outlined
            :error="!!errors.password"
            :error-message="errors.password"
            data-testid="password"
          >
            <template v-slot:append>
              <q-icon
                :name="showPassword ? 'visibility_off' : 'visibility'"
                class="cursor-pointer"
                @click="showPassword = !showPassword"
              />
            </template>
          </q-input>
        </div>

        <div class="flex items-center justify-between">
          <q-checkbox
            v-model="form.rememberMe"
            :label="$t('auth.rememberMe')"
          />
          
          <router-link
            to="/forgot-password"
            class="text-sm text-primary hover:underline"
          >
            {{ $t('auth.forgotPassword') }}
          </router-link>
        </div>

        <q-btn
          type="submit"
          :loading="isLoading"
          :label="$t('auth.login')"
          color="primary"
          class="w-full"
          size="lg"
          data-testid="login-button"
        />
      </q-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'
import { useNotifications } from '@/composables/useNotifications'

const router = useRouter()
const authStore = useAuthStore()
const { t } = useI18n()
const { notifyError } = useNotifications()

const showPassword = ref(false)
const isLoading = ref(false)

const form = reactive({
  email: '',
  password: '',
  rememberMe: false
})

const errors = reactive({
  email: '',
  password: ''
})

const clearErrors = () => {
  errors.email = ''
  errors.password = ''
}

const validateForm = () => {
  clearErrors()
  let isValid = true

  if (!form.email) {
    errors.email = t('validation.required', { field: t('auth.email') })
    isValid = false
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) {
    errors.email = t('validation.email')
    isValid = false
  }

  if (!form.password) {
    errors.password = t('validation.required', { field: t('auth.password') })
    isValid = false
  }

  return isValid
}

const onSubmit = async () => {
  if (!validateForm()) return

  isLoading.value = true
  try {
    await authStore.login({
      email: form.email,
      password: form.password
    })
    
    router.push('/dashboard')
  } catch (error: any) {
    notifyError(error.message || t('auth.loginFailed'))
  } finally {
    isLoading.value = false
  }
}
</script>
```

---

## 🏘️ **Sprint 2: Property Management Interface (2 weeks)**

### **Task 6: Property Dashboard & List**
**Duration:** 4-5 days  
**Priority:** HIGH

#### **Property List Component:**
```vue
<!-- src/features/properties/components/PropertyList.vue -->
<template>
  <q-page class="q-pa-md">
    <div class="row items-center justify-between q-mb-md">
      <div class="col">
        <h1 class="text-h4 q-my-none">{{ $t('property.title') }}</h1>
        <p class="text-grey-6 q-mt-sm">{{ $t('property.subtitle') }}</p>
      </div>
      
      <div class="col-auto">
        <q-btn
          color="primary"
          icon="add"
          :label="$t('property.create')"
          @click="createProperty"
          data-testid="create-property-button"
        />
      </div>
    </div>

    <!-- Filters -->
    <q-card class="q-mb-md">
      <q-card-section>
        <div class="row q-gutter-md">
          <q-input
            v-model="filters.search"
            :label="$t('common.search')"
            outlined
            dense
            debounce="300"
            clearable
          >
            <template v-slot:prepend>
              <q-icon name="search" />
            </template>
          </q-input>
          
          <q-select
            v-model="filters.status"
            :options="statusOptions"
            :label="$t('property.status.title')"
            outlined
            dense
            clearable
            map-options
            emit-value
          />
          
          <q-select
            v-model="filters.type"
            :options="typeOptions"
            :label="$t('property.type.title')"
            outlined
            dense
            clearable
            map-options
            emit-value
          />
        </div>
      </q-card-section>
    </q-card>

    <!-- Properties Table -->
    <q-table
      :rows="properties"
      :columns="columns"
      :loading="isLoading"
      :pagination="pagination"
      @request="onRequest"
      data-testid="properties-table"
      row-key="id"
      binary-state-sort
    >
      <template v-slot:body-cell-image="props">
        <q-td :props="props">
          <q-avatar size="50px" rounded>
            <img
              :src="props.row.images?.[0]?.url || '/placeholder-property.jpg'"
              :alt="props.row.title"
            />
          </q-avatar>
        </q-td>
      </template>

      <template v-slot:body-cell-status="props">
        <q-td :props="props">
          <q-chip
            :color="getStatusColor(props.row.status)"
            text-color="white"
            :label="$t(`property.status.${props.row.status}`)"
          />
        </q-td>
      </template>

      <template v-slot:body-cell-price="props">
        <q-td :props="props">
          <span class="text-weight-bold">
            {{ formatCurrency(props.row.price) }}
          </span>
        </q-td>
      </template>

      <template v-slot:body-cell-actions="props">
        <q-td :props="props">
          <q-btn
            flat
            round
            dense
            icon="visibility"
            @click="viewProperty(props.row.id)"
            :title="$t('common.view')"
          />
          <q-btn
            flat
            round
            dense
            icon="edit"
            @click="editProperty(props.row.id)"
            :title="$t('common.edit')"
          />
          <q-btn
            flat
            round
            dense
            icon="delete"
            @click="deleteProperty(props.row.id)"
            :title="$t('common.delete')"
          />
        </q-td>
      </template>
    </q-table>
  </q-page>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useProperties } from '@/composables/useProperties'
import { useNotifications } from '@/composables/useNotifications'
import type { Property, PropertyFilters } from '@/types/property'

const router = useRouter()
const { t } = useI18n()
const { notifySuccess, notifyError, confirmDelete } = useNotifications()

const filters = ref<PropertyFilters>({
  search: '',
  status: null,
  type: null
})

const pagination = ref({
  page: 1,
  rowsPerPage: 25,
  rowsNumber: 0
})

const {
  properties,
  isLoading,
  error,
  refetch,
  deleteProperty: removeProperty
} = useProperties(filters, pagination)

const columns = computed(() => [
  {
    name: 'image',
    label: '',
    field: 'image',
    align: 'left' as const
  },
  {
    name: 'title',
    required: true,
    label: t('property.title'),
    align: 'left' as const,
    field: 'title',
    sortable: true
  },
  {
    name: 'status',
    label: t('property.status.title'),
    field: 'status',
    sortable: true
  },
  {
    name: 'type',
    label: t('property.type.title'),
    field: 'type',
    sortable: true
  },
  {
    name: 'price',
    label: t('property.price'),
    field: 'price',
    sortable: true
  },
  {
    name: 'location',
    label: t('property.location'),
    field: 'address',
    sortable: true
  },
  {
    name: 'actions',
    label: t('common.actions'),
    field: 'actions',
    align: 'center' as const
  }
])

const statusOptions = computed(() => [
  { label: t('property.status.available'), value: 'available' },
  { label: t('property.status.sold'), value: 'sold' },
  { label: t('property.status.rented'), value: 'rented' },
  { label: t('property.status.maintenance'), value: 'maintenance' }
])

const typeOptions = computed(() => [
  { label: t('property.type.apartment'), value: 'apartment' },
  { label: t('property.type.house'), value: 'house' },
  { label: t('property.type.commercial'), value: 'commercial' },
  { label: t('property.type.land'), value: 'land' }
])

const getStatusColor = (status: string) => {
  const colors = {
    available: 'green',
    sold: 'blue',
    rented: 'orange',
    maintenance: 'red'
  }
  return colors[status as keyof typeof colors] || 'grey'
}

const formatCurrency = (amount: number) => {
  return new Intl.NumberFormat('fr-SN', {
    style: 'currency',
    currency: 'XOF'
  }).format(amount)
}

const createProperty = () => {
  router.push('/properties/create')
}

const viewProperty = (id: string) => {
  router.push(`/properties/${id}`)
}

const editProperty = (id: string) => {
  router.push(`/properties/${id}/edit`)
}

const deleteProperty = async (id: string) => {
  const confirmed = await confirmDelete(t('property.deleteConfirm'))
  if (confirmed) {
    try {
      await removeProperty(id)
      notifySuccess(t('property.deleteSuccess'))
      refetch()
    } catch (error) {
      notifyError(t('property.deleteError'))
    }
  }
}

const onRequest = (props: any) => {
  pagination.value = props.pagination
  refetch()
}

// Watch filters and refetch data
watch(filters, () => {
  pagination.value.page = 1
  refetch()
}, { deep: true })

onMounted(() => {
  refetch()
})
</script>
```

### **Task 7: Property Forms & Details**
**Duration:** 3-4 days  
**Priority:** HIGH

#### **Property Form Component:**
```vue
<!-- src/features/properties/components/PropertyForm.vue -->
<template>
  <q-page class="q-pa-md">
    <q-card class="property-form-card">
      <q-card-section>
        <h1 class="text-h5">
          {{ isEdit ? $t('property.edit') : $t('property.create') }}
        </h1>
      </q-card-section>

      <q-form @submit="onSubmit" data-testid="property-form">
        <q-card-section>
          <div class="row q-gutter-md">
            <!-- Basic Information -->
            <div class="col-12">
              <h6 class="text-h6 q-my-md">{{ $t('property.basicInfo') }}</h6>
            </div>

            <q-input
              v-model="form.title"
              :label="$t('property.title')"
              outlined
              class="col-12"
              :rules="[val => !!val || $t('validation.required')]"
              data-testid="property-title"
            />

            <q-input
              v-model="form.description"
              :label="$t('property.description')"
              type="textarea"
              outlined
              rows="4"
              class="col-12"
            />

            <q-select
              v-model="form.type"
              :options="propertyTypes"
              :label="$t('property.type.title')"
              outlined
              class="col-md-6 col-12"
              map-options
              emit-value
              :rules="[val => !!val || $t('validation.required')]"
              data-testid="property-type"
            />

            <q-select
              v-model="form.status"
              :options="propertyStatuses"
              :label="$t('property.status.title')"
              outlined
              class="col-md-6 col-12"
              map-options
              emit-value
              :rules="[val => !!val || $t('validation.required')]"
            />

            <!-- Financial Information -->
            <div class="col-12">
              <h6 class="text-h6 q-my-md">{{ $t('property.financialInfo') }}</h6>
            </div>

            <q-input
              v-model.number="form.price"
              :label="$t('property.price')"
              type="number"
              outlined
              class="col-md-6 col-12"
              :rules="[val => val > 0 || $t('validation.positiveNumber')]"
              data-testid="property-price"
            />

            <q-select
              v-model="form.currency"
              :options="currencies"
              :label="$t('property.currency')"
              outlined
              class="col-md-6 col-12"
              map-options
              emit-value
            />

            <!-- Location -->
            <div class="col-12">
              <h6 class="text-h6 q-my-md">{{ $t('property.location') }}</h6>
            </div>

            <q-input
              v-model="form.address"
              :label="$t('property.address')"
              outlined
              class="col-12"
              :rules="[val => !!val || $t('validation.required')]"
              data-testid="property-address"
            />

            <q-input
              v-model="form.city"
              :label="$t('property.city')"
              outlined
              class="col-md-4 col-12"
            />

            <q-input
              v-model="form.region"
              :label="$t('property.region')"
              outlined
              class="col-md-4 col-12"
            />

            <q-input
              v-model="form.postalCode"
              :label="$t('property.postalCode')"
              outlined
              class="col-md-4 col-12"
            />

            <!-- Property Details -->
            <div class="col-12">
              <h6 class="text-h6 q-my-md">{{ $t('property.details') }}</h6>
            </div>

            <q-input
              v-model.number="form.bedrooms"
              :label="$t('property.bedrooms')"
              type="number"
              outlined
              class="col-md-3 col-6"
              min="0"
            />

            <q-input
              v-model.number="form.bathrooms"
              :label="$t('property.bathrooms')"
              type="number"
              outlined
              class="col-md-3 col-6"
              min="0"
            />

            <q-input
              v-model.number="form.area"
              :label="$t('property.area')"
              type="number"
              outlined
              class="col-md-3 col-6"
              min="0"
              suffix="m²"
            />

            <q-input
              v-model.number="form.yearBuilt"
              :label="$t('property.yearBuilt')"
              type="number"
              outlined
              class="col-md-3 col-6"
              min="1900"
              :max="new Date().getFullYear()"
            />

            <!-- Images Upload -->
            <div class="col-12">
              <h6 class="text-h6 q-my-md">{{ $t('property.images') }}</h6>
              <PropertyImageUpload v-model="form.images" />
            </div>
          </div>
        </q-card-section>

        <q-card-actions align="right" class="q-pa-md">
          <q-btn
            flat
            :label="$t('common.cancel')"
            @click="$router.back()"
          />
          <q-btn
            type="submit"
            color="primary"
            :loading="isSubmitting"
            :label="isEdit ? $t('common.update') : $t('common.create')"
            data-testid="save-property-button"
          />
        </q-card-actions>
      </q-form>
    </q-card>
  </q-page>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useProperty, useCreateProperty, useUpdateProperty } from '@/composables/useProperties'
import { useNotifications } from '@/composables/useNotifications'
import PropertyImageUpload from './PropertyImageUpload.vue'
import type { CreatePropertyRequest, PropertyImage } from '@/types/property'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const { notifySuccess, notifyError } = useNotifications()

const propertyId = computed(() => route.params.id as string)
const isEdit = computed(() => !!propertyId.value)

const isSubmitting = ref(false)

const form = reactive<CreatePropertyRequest>({
  title: '',
  description: '',
  type: '',
  status: 'available',
  price: 0,
  currency: 'XOF',
  address: '',
  city: '',
  region: '',
  postalCode: '',
  bedrooms: 0,
  bathrooms: 0,
  area: 0,
  yearBuilt: new Date().getFullYear(),
  images: []
})

const propertyTypes = computed(() => [
  { label: t('property.type.apartment'), value: 'apartment' },
  { label: t('property.type.house'), value: 'house' },
  { label: t('property.type.commercial'), value: 'commercial' },
  { label: t('property.type.land'), value: 'land' }
])

const propertyStatuses = computed(() => [
  { label: t('property.status.available'), value: 'available' },
  { label: t('property.status.sold'), value: 'sold' },
  { label: t('property.status.rented'), value: 'rented' },
  { label: t('property.status.maintenance'), value: 'maintenance' }
])

const currencies = [
  { label: 'XOF - West African CFA Franc', value: 'XOF' },
  { label: 'EUR - Euro', value: 'EUR' },
  { label: 'USD - US Dollar', value: 'USD' }
]

// Load existing property data if editing
const { data: property } = useProperty(propertyId)
const { mutateAsync: createProperty } = useCreateProperty()
const { mutateAsync: updateProperty } = useUpdateProperty()

const onSubmit = async () => {
  isSubmitting.value = true
  try {
    if (isEdit.value) {
      await updateProperty({
        id: propertyId.value,
        ...form
      })
      notifySuccess(t('property.updateSuccess'))
    } else {
      await createProperty(form)
      notifySuccess(t('property.createSuccess'))
    }
    
    router.push('/properties')
  } catch (error: any) {
    notifyError(error.message || t('property.saveError'))
  } finally {
    isSubmitting.value = false
  }
}

// Load property data when editing
onMounted(() => {
  if (isEdit.value && property.value) {
    Object.assign(form, property.value)
  }
})
</script>
```

---

## 🧪 **Testing Strategy Implementation**

### **Unit Testing Setup:**
```typescript
// tests/unit/components/PropertyList.test.ts
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { Quasar } from 'quasar'
import PropertyList from '@/features/properties/components/PropertyList.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      property: {
        title: 'Properties',
        create: 'Create Property'
      }
    }
  }
})

describe('PropertyList', () => {
  it('renders property list correctly', () => {
    const wrapper = mount(PropertyList, {
      global: {
        plugins: [Quasar, i18n],
        stubs: {
          'router-link': true,
          'router-view': true
        }
      }
    })

    expect(wrapper.find('[data-testid="properties-table"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="create-property-button"]').exists()).toBe(true)
  })

  it('displays correct number of properties', async () => {
    const mockProperties = [
      { id: '1', title: 'Property 1', price: 100000 },
      { id: '2', title: 'Property 2', price: 200000 }
    ]

    // Mock the composable
    vi.mock('@/composables/useProperties', () => ({
      useProperties: () => ({
        properties: ref(mockProperties),
        isLoading: ref(false),
        error: ref(null)
      })
    }))

    const wrapper = mount(PropertyList, {
      global: {
        plugins: [Quasar, i18n]
      }
    })

    await wrapper.vm.$nextTick()
    expect(wrapper.findAll('.q-table tbody tr')).toHaveLength(2)
  })
})
```

### **Integration Testing:**
```typescript
// tests/integration/property-management.test.ts
import { describe, it, expect, beforeEach } from 'vitest'
import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { Quasar } from 'quasar'

describe('Property Management Integration', () => {
  let app: any
  let router: any

  beforeEach(() => {
    const pinia = createPinia()
    const i18n = createI18n({
      legacy: false,
      locale: 'en',
      messages: { en: {} }
    })

    router = createRouter({
      history: createWebHistory(),
      routes: [
        { path: '/properties', component: () => import('@/features/properties/views/PropertiesView.vue') },
        { path: '/properties/create', component: () => import('@/features/properties/views/CreatePropertyView.vue') }
      ]
    })

    app = createApp({})
    app.use(pinia)
    app.use(router)
    app.use(i18n)
    app.use(Quasar)
  })

  it('should navigate between property views', async () => {
    await router.push('/properties')
    expect(router.currentRoute.value.path).toBe('/properties')

    await router.push('/properties/create')
    expect(router.currentRoute.value.path).toBe('/properties/create')
  })
})
```

---

## 📋 **Next Steps & Deliverables**

### **Week 1-2 Deliverables:**
- [ ] Complete project setup with Vue.js 3 + TypeScript + Quasar
- [ ] I18N configuration with English/French support
- [ ] Playwright E2E testing framework setup
- [ ] TailAdmin-inspired layout system
- [ ] Authentication system with login/logout

### **Week 3-4 Deliverables:**
- [ ] Property list interface with search/filtering
- [ ] Property create/edit forms with validation
- [ ] Property details view with image gallery
- [ ] File upload functionality
- [ ] Property status management

### **Week 5-6 Deliverables:**
- [ ] User management dashboard (admin only)
- [ ] User profile management
- [ ] Role-based navigation and permissions
- [ ] Multi-tenant switching interface

### **Week 7-8 Deliverables:**
- [ ] Complete API integration with backend
- [ ] Comprehensive E2E test suite
- [ ] Performance optimization
- [ ] Mobile responsive design
- [ ] Production build and deployment setup

---

## 🎯 **Success Criteria**

### **Technical Requirements:**
- [ ] All components fully typed with TypeScript
- [ ] 90%+ test coverage with unit and E2E tests
- [ ] Sub-2 second page load times
- [ ] Mobile-responsive design
- [ ] Accessibility compliance (WCAG 2.1 AA)
- [ ] Multi-language support (EN/FR)

### **Functional Requirements:**
- [ ] Complete property CRUD operations
- [ ] Advanced search and filtering
- [ ] File upload and management
- [ ] Role-based access control
- [ ] Real-time updates
- [ ] Offline capabilities (basic)

### **Business Requirements:**
- [ ] Intuitive user experience
- [ ] Professional design aesthetic
- [ ] Fast and responsive interactions
- [ ] Scalable architecture
- [ ] Production-ready code quality

This implementation plan provides a comprehensive roadmap for Phase 1 development, ensuring we deliver a high-quality Vue.js application with proper testing, internationalization, and modern development practices.