# gRPC Frontend Integration Guide

## How to Initiate gRPC Services from the RENTER Portal

This guide demonstrates how to call gRPC services from the MAAGI Vue.js frontend, specifically from the RENTER Portal. The MAAGI system provides a comprehensive gRPC layer alongside REST APIs for high-performance inter-service communication.

## Available gRPC Services

The MAAGI gRPC server (`localhost:9090`) provides these services:

```bash
# List all available services
grpcurl -plaintext localhost:9090 list

# Available services:
- auth.v1.AuthService
- auth.v1.AuthorizationService  
- financial.v1.PaymentService
- notification.v1.NotificationService
- rental.v1.RenterManagementService  ✅ Rental service for renters
- user.v1.UserManagementService
```

### Rental gRPC Service Methods

The `rental.v1.RenterManagementService` provides these methods for renter operations:

```bash
# List rental service methods
grpcurl -plaintext localhost:9090 list rental.v1.RenterManagementService

# Available methods:
- CreateRenterProfile
- GetRenterProfile  
- GetRenterProfileByUserID
- UpdateRenterProfile
- ActivateRenter
- StartVetting
- GetVettingStatus
- CompleteVettingStep
- GetProspectJourney
- CreateProspect
- ListProspects
- GetProspectStatistics
- GetConversionMetrics
- BulkActivateRenters
- BulkImportProspects
- BulkVettingProcess
- PerformManualReview
- UpdateProspectStatus
- GetBulkOperationStatus
- ListBulkOperations
- CancelBulkOperation
- GetVettingAnalytics
```

## Integration Approaches

### Option 1: REST-to-gRPC Bridge (Recommended)

The simplest approach uses existing REST endpoints that internally call gRPC services. This requires no frontend architecture changes.

#### Implementation in Renter Composable

Add gRPC-backed methods to `frontend/maagi-ui/src/features/renters/composables/useRenterContext.ts`:

```typescript
// In useRenterContext.ts - add gRPC-backed methods
const fetchRenterProfileViaGRPC = async (userId?: string): Promise<any> => {
  try {
    // Call REST endpoint that bridges to gRPC internally
    const endpoint = userId 
      ? `/rental/grpc/renter-profiles/by-user/${userId}`
      : '/rental/grpc/renter-profiles/current'
    
    const response = await apiClient.get(endpoint)
    return handleApiResponse(response)
  } catch (error) {
    console.error('Failed to fetch renter profile via gRPC:', error)
    throw error
  }
}

const updateRenterStatusViaGRPC = async (status: string): Promise<any> => {
  try {
    const response = await apiClient.post('/rental/grpc/renter-profiles/update-status', { 
      status 
    })
    return handleApiResponse(response)
  } catch (error) {
    console.error('Failed to update renter status via gRPC:', error)
    throw error
  }
}

const startVettingProcessViaGRPC = async (renterProfileId: string): Promise<any> => {
  try {
    const response = await apiClient.post('/rental/grpc/vetting/start', {
      renter_profile_id: renterProfileId
    })
    return handleApiResponse(response)
  } catch (error) {
    console.error('Failed to start vetting process via gRPC:', error)
    throw error
  }
}

const getVettingStatusViaGRPC = async (renterProfileId: string): Promise<any> => {
  try {
    const response = await apiClient.get(`/rental/grpc/vetting/status/${renterProfileId}`)
    return handleApiResponse(response)
  } catch (error) {
    console.error('Failed to get vetting status via gRPC:', error)
    throw error
  }
}
```

#### Backend REST-to-gRPC Bridge Endpoints

Add these endpoints to `internal/modules/rental/presentation/routes/rental_routes.go`:

```go
// gRPC bridge routes
grpcBridge := rental.Group("/grpc")
{
    grpcBridge.GET("/renter-profiles/current", rentalHandler.GetCurrentRenterProfileViaGRPC)
    grpcBridge.GET("/renter-profiles/by-user/:user_id", rentalHandler.GetRenterProfileByUserViaGRPC)
    grpcBridge.POST("/renter-profiles/update-status", rentalHandler.UpdateRenterStatusViaGRPC)
    grpcBridge.POST("/vetting/start", rentalHandler.StartVettingViaGRPC)
    grpcBridge.GET("/vetting/status/:renter_id", rentalHandler.GetVettingStatusViaGRPC)
}
```

### Option 2: Feature Flag Integration (Production Ready)

Integrate with MAAGI's existing feature flag system to conditionally use gRPC:

```typescript
// In useRenterContext.ts
const fetchRenterData = async (propertyId?: string): Promise<void> => {
  // Check if gRPC is enabled via feature flags
  const useGrpc = localStorage.getItem('use_grpc_rental') === 'true' || 
                  import.meta.env.VITE_USE_GRPC_RENTAL === 'true'
  
  if (useGrpc) {
    await fetchRenterDataViaGRPC(propertyId)
  } else {
    await fetchRenterDataViaREST(propertyId)  // Current implementation
  }
}

const fetchRenterDataViaGRPC = async (propertyId?: string): Promise<void> => {
  try {
    // Call REST endpoint that internally uses gRPC
    const response = await apiClient.get('/rental/grpc/renter-context', {
      params: { property_id: propertyId }
    })
    const grpcData = handleApiResponse(response)
    
    // Map gRPC response to existing data structure
    data.user_properties = grpcData.properties || []
    data.maintenance_stats = grpcData.maintenance_stats || {}
    data.payment_status = grpcData.payment_status || {}
    data.communication_stats = grpcData.communication_stats || {}
    data.lease_context = grpcData.lease_context || {}
    
    data.last_updated = new Date()
    
  } catch (error) {
    console.error('gRPC fetch failed, falling back to REST:', error)
    await fetchRenterDataViaREST(propertyId)
  }
}

const fetchRenterDataViaREST = async (propertyId?: string): Promise<void> => {
  // Existing implementation - current REST-based data fetching
  // ... existing code
}
```

### Option 3: Add gRPC Methods to Specific Renter Views

Add gRPC functionality directly to renter views for specific use cases:

#### Example: RenterDashboardView.vue

```vue
<!-- In frontend/maagi-ui/src/features/renters/views/RenterDashboardView.vue -->
<template>
  <div class="renter-dashboard">
    <!-- Existing dashboard content -->
    <div class="bg-white p-6 rounded-lg shadow-md">
      <h3 class="text-lg font-semibold mb-4">gRPC Integration Test</h3>
      
      <div class="space-y-4">
        <button 
          @click="testGetRenterProfile" 
          :disabled="loading"
          class="bg-blue-500 hover:bg-blue-600 text-white px-4 py-2 rounded disabled:opacity-50">
          {{ loading ? 'Loading...' : 'Get Renter Profile (gRPC)' }}
        </button>
        
        <button 
          @click="testStartVetting" 
          :disabled="loading"
          class="bg-green-500 hover:bg-green-600 text-white px-4 py-2 rounded disabled:opacity-50">
          {{ loading ? 'Loading...' : 'Start Vetting Process (gRPC)' }}
        </button>
        
        <button 
          @click="testGetVettingStatus" 
          :disabled="loading"
          class="bg-purple-500 hover:bg-purple-600 text-white px-4 py-2 rounded disabled:opacity-50">
          {{ loading ? 'Loading...' : 'Get Vetting Status (gRPC)' }}
        </button>
      </div>
      
      <!-- Results Display -->
      <div v-if="result" class="mt-4 p-4 bg-gray-100 rounded">
        <h4 class="font-semibold">gRPC Response:</h4>
        <pre class="text-sm mt-2 overflow-auto">{{ JSON.stringify(result, null, 2) }}</pre>
      </div>
      
      <div v-if="error" class="mt-4 p-4 bg-red-100 text-red-700 rounded">
        <h4 class="font-semibold">Error:</h4>
        <p class="text-sm mt-1">{{ error }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { apiClient, handleApiResponse } from '@/services/apiClient'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const loading = ref(false)
const result = ref<any>(null)
const error = ref<string | null>(null)

const testGetRenterProfile = async () => {
  loading.value = true
  error.value = null
  result.value = null
  
  try {
    // Call backend endpoint that uses gRPC internally
    const response = await apiClient.get('/rental/grpc/renter-profiles/current')
    result.value = handleApiResponse(response)
    console.log('Get renter profile gRPC call successful:', result.value)
  } catch (err: any) {
    error.value = err.message || 'gRPC call failed'
    console.error('Get renter profile gRPC call failed:', err)
  } finally {
    loading.value = false
  }
}

const testStartVetting = async () => {
  loading.value = true
  error.value = null
  result.value = null
  
  try {
    const response = await apiClient.post('/rental/grpc/vetting/start', {
      renter_profile_id: 'current-user-renter-profile' // Or get from context
    })
    result.value = handleApiResponse(response)
    console.log('Start vetting gRPC call successful:', result.value)
  } catch (err: any) {
    error.value = err.message || 'gRPC call failed'
    console.error('Start vetting gRPC call failed:', err)
  } finally {
    loading.value = false
  }
}

const testGetVettingStatus = async () => {
  loading.value = true
  error.value = null
  result.value = null
  
  try {
    const response = await apiClient.get('/rental/grpc/vetting/status/current')
    result.value = handleApiResponse(response)
    console.log('Get vetting status gRPC call successful:', result.value)
  } catch (err: any) {
    error.value = err.message || 'gRPC call failed'
    console.error('Get vetting status gRPC call failed:', err)
  } finally {
    loading.value = false
  }
}
</script>
```

### Option 4: gRPC-Web Client (Advanced)

For direct gRPC calls from the browser (requires additional setup):

#### Installation

```bash
cd frontend/maagi-ui
npm install grpc-web
npm install -D @grpc/protobuf-loader
```

#### gRPC Client Service

```typescript
// Create: frontend/maagi-ui/src/services/grpcClient.ts
import { RenterManagementServiceClient } from '@/generated/rental/v1/rental_grpc_web_pb'
import { 
  CreateRenterProfileRequest,
  GetRenterProfileRequest,
  StartVettingRequest
} from '@/generated/rental/v1/rental_pb'

class GrpcRenterService {
  private client: RenterManagementServiceClient

  constructor() {
    // Note: Requires gRPC-Web proxy/envoy setup on port 8080
    this.client = new RenterManagementServiceClient('http://localhost:8080', null, null)
  }

  async getRenterProfile(userId: string): Promise<any> {
    const request = new GetRenterProfileRequest()
    request.setUserId(userId)
    
    return new Promise((resolve, reject) => {
      this.client.getRenterProfile(request, {}, (err, response) => {
        if (err) reject(err)
        else resolve(response?.toObject())
      })
    })
  }

  async startVetting(renterProfileId: string): Promise<any> {
    const request = new StartVettingRequest()
    request.setRenterProfileId(renterProfileId)
    
    return new Promise((resolve, reject) => {
      this.client.startVetting(request, {}, (err, response) => {
        if (err) reject(err)
        else resolve(response?.toObject())
      })
    })
  }
}

export const grpcRenterService = new GrpcRenterService()
```

**Note:** Option 4 requires setting up gRPC-Web proxy (Envoy) to bridge gRPC and HTTP/1.1, which is complex for initial testing.

## Environment Configuration

### Feature Flag Configuration

Add to `frontend/maagi-ui/.env.local`:

```bash
# Enable gRPC for rental services
VITE_USE_GRPC_RENTAL=true
VITE_GRPC_ENDPOINT=http://localhost:9090
```

### Backend gRPC Configuration

The backend already supports gRPC feature flags in `configs/feature_flags.json`:

```json
{
  "grpc_server_enabled": true,
  "use_grpc_auth": false,
  "use_grpc_notify": false,
  "grpc_traffic_percent": 100,
  "grpc_server_port": 9090,
  "grpc_server_address": "localhost:9090",
  "enable_fallback": true,
  "fallback_timeout": "5s",
  "circuit_breaker_threshold": 5
}
```

## Testing gRPC Integration

### Command Line Testing

```bash
# Test rental service availability
grpcurl -plaintext localhost:9090 list rental.v1.RenterManagementService

# Test specific method (example with proper request structure)
grpcurl -plaintext -d '{"user_id": "test-user"}' \
  localhost:9090 rental.v1.RenterManagementService/GetRenterProfileByUserID
```

### Browser Testing

1. **Login as a renter user:** `renter@maagi-demo.com` (password: `password123`)
2. **Navigate to Renter Dashboard**
3. **Use gRPC test buttons** to verify connectivity
4. **Check browser console** for request/response logs
5. **Monitor backend logs** for gRPC service calls

## Integration Best Practices

### 1. Error Handling

```typescript
const callGrpcService = async (method: string, data: any) => {
  try {
    const response = await apiClient.post(`/rental/grpc/${method}`, data)
    return handleApiResponse(response)
  } catch (error: any) {
    // Log gRPC-specific errors
    console.error(`gRPC ${method} failed:`, error)
    
    // Provide fallback or user-friendly error
    if (error.status === 503) {
      throw new Error('Rental service temporarily unavailable')
    }
    
    throw error
  }
}
```

### 2. Loading States

```typescript
const { data, loading, error, refresh } = useAsyncState(
  () => fetchRenterProfileViaGRPC(),
  null,
  { immediate: true, resetOnExecute: false }
)
```

### 3. Caching and Performance

```typescript
// Cache gRPC responses for better performance
const renterProfileCache = new Map()

const getCachedRenterProfile = async (userId: string) => {
  const cacheKey = `renter_profile_${userId}`
  
  if (renterProfileCache.has(cacheKey)) {
    return renterProfileCache.get(cacheKey)
  }
  
  const profile = await fetchRenterProfileViaGRPC(userId)
  renterProfileCache.set(cacheKey, profile)
  
  // Clear cache after 5 minutes
  setTimeout(() => renterProfileCache.delete(cacheKey), 5 * 60 * 1000)
  
  return profile
}
```

## Current System Context

### Renter Portal Location
- **Main Composable:** `frontend/maagi-ui/src/features/renters/composables/useRenterContext.ts`
- **Dashboard View:** `frontend/maagi-ui/src/features/renters/views/RenterDashboardView.vue`
- **API Client:** `frontend/maagi-ui/src/services/apiClient.ts`

### gRPC Service Location  
- **Service Implementation:** `internal/grpc/services/rental/renter_service.go`
- **Server Registration:** `internal/grpc/server/server.go`
- **Proto Definitions:** `proto/rental/v1/rental.proto`

## Recommended Implementation Steps

1. **Start with Option 1** (REST-to-gRPC bridge) - requires minimal frontend changes
2. **Add feature flag support** to enable/disable gRPC calls conditionally  
3. **Test gRPC methods** from RenterDashboardView first
4. **Integrate into useRenterContext** composable for production use
5. **Add proper error handling and fallbacks**
6. **Consider Option 4** (gRPC-Web) only for streaming/real-time features

This approach allows gradual migration to gRPC while maintaining compatibility with existing REST endpoints.

## Support and Troubleshooting

### Common Issues

1. **gRPC service not available:** Ensure backend is running with `GRPC_SERVER_ENABLED=true`
2. **CORS errors:** Check gRPC proxy configuration for browser clients
3. **Authentication errors:** Verify JWT token is properly forwarded to gRPC calls
4. **Timeout errors:** Adjust timeout settings in feature flags

### Debugging

```bash
# Check gRPC server status
grpcurl -plaintext localhost:9090 grpc.health.v1.Health/Check

# Monitor gRPC calls in backend logs
tail -f logs/api.log | grep "gRPC"

# Test specific gRPC methods
grpcurl -plaintext localhost:9090 list rental.v1.RenterManagementService
```

This guide provides a comprehensive approach to integrating gRPC services into the MAAGI RENTER Portal while maintaining the existing Vue.js architecture and user experience.