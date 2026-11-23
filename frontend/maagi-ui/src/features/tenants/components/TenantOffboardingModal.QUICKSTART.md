# TenantOffboardingModal - Quick Start Guide

## 5-Minute Integration Guide

### Step 1: Import the Component (30 seconds)

```vue
<script setup lang="ts">
import TenantOffboardingModal from '@/features/tenants/components/TenantOffboardingModal.vue'
import { ref } from 'vue'
</script>
```

### Step 2: Add State Variables (30 seconds)

```vue
<script setup lang="ts">
const isOffboardingModalOpen = ref(false)
const selectedTenant = ref(null)
</script>
```

### Step 3: Add Modal to Template (1 minute)

```vue
<template>
  <!-- Your existing view content -->

  <!-- Add modal at the end -->
  <TenantOffboardingModal
    :is-open="isOffboardingModalOpen"
    :tenant="selectedTenant"
    @close="isOffboardingModalOpen = false"
    @confirm="handleOffboardingConfirm"
  />
</template>
```

### Step 4: Create Handler Function (2 minutes)

```vue
<script setup lang="ts">
const handleOffboardingConfirm = (data) => {
  console.log('Offboarding data:', data)

  // TODO: Call your backend API
  // await tenantApi.offboard(data)

  // Show success notification
  // notifications.success('Tenant offboarding initiated')

  // Close modal
  isOffboardingModalOpen.value = false

  // Optional: Refresh tenant list or navigate
  // refreshTenantList()
}
</script>
```

### Step 5: Trigger Modal (1 minute)

```vue
<template>
  <!-- In your tenant table or list -->
  <button @click="openOffboardingModal(tenant)">
    Offboard Tenant
  </button>
</template>

<script setup lang="ts">
const openOffboardingModal = (tenant) => {
  selectedTenant.value = {
    id: tenant.id,
    name: tenant.name,
    userCount: tenant.userCount,
    propertyCount: tenant.propertyCount
  }
  isOffboardingModalOpen.value = true
}
</script>
```

## Complete Minimal Example

```vue
<template>
  <div>
    <!-- Trigger Button -->
    <button
      @click="openOffboardingModal"
      class="px-4 py-2 bg-red-600 text-white rounded-md hover:bg-red-700"
    >
      Offboard Tenant
    </button>

    <!-- Modal -->
    <TenantOffboardingModal
      :is-open="isModalOpen"
      :tenant="currentTenant"
      @close="isModalOpen = false"
      @confirm="handleOffboarding"
    />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import TenantOffboardingModal from '@/features/tenants/components/TenantOffboardingModal.vue'

const isModalOpen = ref(false)
const currentTenant = ref({
  id: 'tenant-123',
  name: 'Acme Real Estate',
  userCount: 45,
  propertyCount: 120
})

const openOffboardingModal = () => {
  isModalOpen.value = true
}

const handleOffboarding = (data) => {
  console.log('Offboarding:', data)
  // Add your API call here
  isModalOpen.value = false
}
</script>
```

## Testing the Component

### Run the Demo (Recommended)

1. Copy the demo component to your views:
   ```bash
   cp src/features/tenants/components/__tests__/TenantOffboardingModal.demo.vue \
      src/features/tenants/views/TenantOffboardingDemo.vue
   ```

2. Add a route (optional):
   ```typescript
   {
     path: '/tenants/offboarding-demo',
     name: 'TenantOffboardingDemo',
     component: () => import('@/features/tenants/views/TenantOffboardingDemo.vue')
   }
   ```

3. Navigate to the demo route and test all features

### Run Unit Tests

```bash
npm run test:unit TenantOffboardingModal.test.ts
```

## Common Integration Patterns

### Pattern 1: Tenant Management Table

```vue
<template>
  <table>
    <tr v-for="tenant in tenants" :key="tenant.id">
      <td>{{ tenant.name }}</td>
      <td>
        <button @click="offboardTenant(tenant)">Offboard</button>
      </td>
    </tr>
  </table>

  <TenantOffboardingModal
    :is-open="showModal"
    :tenant="selectedTenant"
    @close="showModal = false"
    @confirm="processOffboarding"
  />
</template>
```

### Pattern 2: Tenant Detail View

```vue
<template>
  <div class="tenant-detail">
    <h1>{{ tenant.name }}</h1>

    <div class="actions">
      <button @click="showOffboardingModal = true">
        Offboard Tenant
      </button>
    </div>

    <TenantOffboardingModal
      :is-open="showOffboardingModal"
      :tenant="tenant"
      @close="showOffboardingModal = false"
      @confirm="handleOffboarding"
    />
  </div>
</template>
```

### Pattern 3: With Permission Guards

```vue
<template>
  <PermissionGuard requires-permission="tenants:offboard">
    <button @click="openModal">Offboard</button>

    <TenantOffboardingModal
      :is-open="isOpen"
      :tenant="tenant"
      @close="isOpen = false"
      @confirm="handleOffboarding"
    />
  </PermissionGuard>
</template>
```

## API Integration Example

```typescript
// In your handler function
const handleOffboardingConfirm = async (data: OffboardingData) => {
  try {
    // Call your backend API
    const response = await fetch('/api/v1/tenants/offboard', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })

    if (!response.ok) throw new Error('Offboarding failed')

    const result = await response.json()

    // Show success notification
    console.log('Offboarding initiated:', result)

    // Close modal
    isOffboardingModalOpen.value = false

    // Refresh data or navigate
    await refreshTenantList()

  } catch (error) {
    console.error('Offboarding error:', error)
    // Show error notification
  }
}
```

## Troubleshooting

### Modal Not Appearing
```vue
<!-- Check that isOpen is true -->
<TenantOffboardingModal
  :is-open="true"  <!-- Force open for testing -->
  :tenant="tenant"
/>
```

### Tenant Data Not Showing
```vue
<!-- Verify tenant object structure -->
const tenant = ref({
  id: 'required',
  name: 'required',
  userCount: 0,      // required for export size
  propertyCount: 0   // required for export size
})
```

### Events Not Firing
```vue
<!-- Add console logs -->
<TenantOffboardingModal
  @close="console.log('close') || handleClose()"
  @confirm="console.log('confirm', $event) || handleConfirm($event)"
/>
```

## Next Steps

1. ✅ **Integrate component** using examples above
2. 📚 **Read full documentation**: `TenantOffboardingModal.README.md`
3. 🧪 **Review tests**: `__tests__/TenantOffboardingModal.test.ts`
4. 🎨 **Check demo**: `__tests__/TenantOffboardingModal.demo.vue`
5. 🔗 **See integration**: `TenantOffboardingModal.integration-example.vue`

## Key Features to Test

- ✅ Complete all 6 checklist items
- ✅ Select Soft vs Hard deactivation
- ✅ Try immediate and scheduled offboarding
- ✅ Toggle user notifications and view preview
- ✅ Configure data export options
- ✅ Watch export size calculation
- ✅ Test confirmation validation (name + reason)
- ✅ Submit and see success state

## Support

- **Documentation**: See `TenantOffboardingModal.README.md`
- **Tests**: See `__tests__/TenantOffboardingModal.test.ts`
- **Examples**: See integration and demo files

---

**Ready in 5 minutes!** 🚀
