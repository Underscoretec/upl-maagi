# Comprehensive Backend API Integration Plan

**Project**: MAAGI Property Management System  
**Date**: August 2025  
**Status**: Planning Phase  
**Scope**: Replace all mock data with real backend API integration

## **Executive Summary**

This document outlines a systematic approach to integrate the MAAGI frontend with backend APIs, replacing all mock data with real backend calls. The plan covers all modules in the system and provides a phased implementation strategy over 10 weeks.

## **Current System Analysis**

### **Backend API Endpoints Available:**
- **Authentication**: `/auth/login`, `/auth/logout`, `/auth/refresh`, `/auth/permissions`
- **Properties**: `/properties` (CRUD + filtering, images, documents)
- **Users**: User management endpoints (implied from frontend)
- **Roles**: Role and permission management
- **Tenants**: Tenant CRUD operations
- **Leases**: Lease agreement management
- **Maintenance**: Maintenance request workflows
- **Payments**: Payment processing and tracking
- **Taxes**: Tax notices and payments (basic endpoints)
- **Reports**: Dashboard metrics, financial reports
- **Onboarding**: Profile setup and document uploads
- **Owners**: Property owner management

### **Frontend Services with Mock Data:**
1. **`propertyApi.ts`** - ✅ Has real API calls with mock fallbacks
2. **`userService.ts`** - ❌ Uses extensive mock data
3. **`roleService.ts`** - ❌ Uses extensive mock data  
4. **`documentService.ts`** - ❌ Uses mock data
5. **`searchService.ts`** - ❌ Uses mock data
6. **Missing Services**: Tenants, Leases, Maintenance, Payments, Taxes, Reports

### **Mock Data Usage Analysis**
Based on code analysis, the following services have extensive mock data implementations:
- `propertyApi.ts`: 200+ lines of mock data with fallback mechanisms
- `userService.ts`: 150+ lines of mock user, role, and permission data
- `roleService.ts`: 100+ lines of mock roles and permissions
- `documentService.ts`: Mock document management
- `searchService.ts`: Mock search results and location data

## **Phase 1: Foundation & Authentication (Week 1)**

### **1.1 API Configuration Standardization**
- **Goal**: Create consistent API client configuration
- **Tasks**:
  - Create `src/services/apiClient.ts` with shared Axios configuration
  - Standardize authentication token management
  - Implement global error handling and retry logic
  - Add request/response interceptors for logging and debugging

**Deliverables**:
```typescript
// src/services/apiClient.ts
export const createApiClient = (config?: AxiosRequestConfig) => {
  const client = axios.create({
    baseURL: import.meta.env.VITE_API_URL || '/api/v1',
    timeout: 10000,
    headers: { 'Content-Type': 'application/json' },
    ...config
  })
  
  // Add interceptors for auth, logging, and error handling
  return client
}
```

### **1.2 Authentication Service Enhancement**
- **Current**: `authApi.ts` exists and works
- **Tasks**:
  - Verify all authentication endpoints are properly integrated
  - Add role-based permission checking
  - Implement token refresh automation
  - Add user session management

## **Phase 2: Core Data Services (Week 2-3)**

### **2.1 Properties API Integration** ⭐ **Priority: HIGH**
- **Current Status**: Has real API calls with mock fallbacks
- **Tasks**:
  - Remove mock fallbacks from `propertyApi.ts`
  - Verify all property CRUD operations work with backend
  - Test property filtering, search, and pagination
  - Integrate property image and document management
  - **Backend Endpoint**: `GET/POST/PUT/DELETE /properties`

**Target Mock Data Removal**:
- Remove `getMockPropertyListResponse()` (40 lines)
- Remove `getMockProperty()` (5 lines)
- Remove `getMockProperties()` (150 lines)

### **2.2 Users API Integration** ⭐ **Priority: HIGH**
- **Current Status**: 100% mock data in `userService.ts`
- **Tasks**:
  - Create real API calls to replace all `getMockUsers()` methods
  - Implement user CRUD operations
  - Add user role assignment functionality
  - Integrate user session and login history
  - **Backend Endpoint**: `GET/POST/PUT/DELETE /users`

**Target Mock Data Removal**:
- Replace `getMockUsers()` method (100+ lines)
- Replace `getMockUser()`, `getMockCreatedUser()`
- Replace `getMockRoles()`, `getMockPermissions()`
- Replace `getMockLoginHistory()`, `getMockSessions()`

### **2.3 Roles API Integration** ⭐ **Priority: HIGH**
- **Current Status**: 100% mock data in `roleService.ts`
- **Tasks**:
  - Replace all `getMockRoles()` and `getMockPermissions()` methods
  - Implement role and permission management
  - Add role assignment workflows
  - **Backend Endpoint**: `GET/POST/PUT/DELETE /roles`

**Target Mock Data Removal**:
- Replace `getMockRoles()` (75 lines)
- Replace `getMockPermissions()` (45 lines)
- Replace `getMockRole()`, `getMockCreatedRole()`

## **Phase 3: Business Logic Services (Week 4-5)**

### **3.1 Tenants API Service** ⭐ **Priority: HIGH**
- **Current Status**: Missing - needs to be created
- **Tasks**:
  - Create `src/services/tenantsApi.ts`
  - Implement tenant CRUD operations
  - Add tenant lease history
  - Integrate tenant communication features
  - **Backend Endpoint**: `GET/POST/PUT/DELETE /tenants`

**Required Endpoints**:
- `GET /tenants` - List tenants with filtering
- `GET /tenants/:id` - Get tenant details
- `GET /tenants/:id/leases` - Get tenant's leases
- `POST /tenants` - Register new tenant
- `PUT /tenants/:id` - Update tenant
- `DELETE /tenants/:id` - Delete tenant

### **3.2 Leases/Rental API Service** ⭐ **Priority: HIGH** 
- **Current Status**: Missing - needs to be created
- **Tasks**:
  - Create `src/services/leaseApi.ts`
  - Implement lease agreement CRUD
  - Add lease termination workflows
  - Integrate rental payment tracking
  - **Backend Endpoint**: `GET/POST/PUT/DELETE /leases`

**Required Endpoints**:
- `GET /leases` - List lease agreements
- `GET /leases/:id` - Get lease details
- `POST /leases` - Create lease agreement
- `PUT /leases/:id` - Update lease agreement
- `POST /leases/:id/terminate` - Terminate lease agreement

### **3.3 Maintenance API Service** ⭐ **Priority: MEDIUM**
- **Current Status**: Missing - needs to be created
- **Tasks**:
  - Create `src/services/maintenanceApi.ts`
  - Implement maintenance request workflows
  - Add contractor management
  - Integrate work order tracking
  - **Backend Endpoint**: `GET/POST/PUT/DELETE /maintenance`

**Required Endpoints**:
- `GET /maintenance` - List maintenance requests
- `GET /maintenance/:id` - Get maintenance request details
- `POST /maintenance` - Create maintenance request
- `PUT /maintenance/:id` - Update maintenance request

## **Phase 4: Financial & Compliance Services (Week 6-7)**

### **4.1 Financial/Payments API Service** ⭐ **Priority: HIGH**
- **Current Status**: Missing - needs to be created
- **Tasks**:
  - Create `src/services/financialApi.ts`
  - Implement payment processing
  - Add invoice management
  - Integrate financial reporting
  - **Backend Endpoint**: `GET/POST /payments`, `/invoices`

**Required Endpoints**:
- `GET /payments` - List payments
- `GET /payments/:id` - Get payment details
- `GET /payments/:id/receipt` - Get payment receipt
- `POST /payments` - Record payment

### **4.2 Property Tax API Service** ⭐ **Priority: MEDIUM**
- **Current Status**: Missing - frontend views exist with mock data
- **Tasks**:
  - Create `src/services/propertyTaxApi.ts`
  - Integrate tax notices CRUD operations
  - Add tax payment processing
  - Connect to existing Property Tax frontend views
  - **Backend Endpoint**: `GET/POST /taxes/notices`, `/taxes/payments`

**Target Integration with Existing Views**:
- `PropertyTaxDashboardView.vue` - Dashboard metrics
- `TaxNoticesView.vue` - Tax notices list and management
- `CreateTaxNoticeView.vue` - Create tax notices
- `TaxNoticeDetailView.vue` - Tax notice details
- `EditTaxNoticeView.vue` - Edit tax notices
- `TaxPaymentsView.vue` - Payment processing

### **4.3 Reports/Analytics API Service** ⭐ **Priority: MEDIUM**
- **Current Status**: Missing - needs to be created
- **Tasks**:
  - Create `src/services/reportsApi.ts`
  - Implement dashboard metrics
  - Add financial reporting
  - Integrate analytics dashboards
  - **Backend Endpoint**: `GET /reports/dashboard`, `/reports/financial`

**Required Endpoints**:
- `GET /reports/dashboard` - Get dashboard metrics
- `GET /reports/financial` - Get financial report

## **Phase 5: Supporting Services (Week 8)**

### **5.1 Document Management API**
- **Current Status**: Mock data in `documentService.ts`
- **Tasks**:
  - Replace mock document management with real API calls
  - Integrate file upload and storage
  - Add document categorization and search
  - **Backend Endpoint**: `GET/POST/DELETE /documents`

**Target Mock Data Removal**:
- Replace `getMockDocuments()` method in `documentService.ts`
- Integrate with property document endpoints
- Add file upload and storage capabilities

### **5.2 Search Service Enhancement**
- **Current Status**: Mock data in `searchService.ts`
- **Tasks**:
  - Replace mock search results with real API
  - Implement advanced filtering and sorting
  - Add geolocation and amenity search
  - **Backend Endpoint**: `GET /search`

**Target Mock Data Removal**:
- Replace `getMockSearchResults()` method (120+ lines)
- Replace `getMockLocations()`, `getMockAmenities()`

### **5.3 Onboarding API Service**
- **Current Status**: Missing - needs to be created
- **Tasks**:
  - Create `src/services/onboardingApi.ts`
  - Implement profile setup workflows
  - Add banking information management
  - Integrate document uploads
  - **Backend Endpoint**: `POST /onboarding/*`

**Required Endpoints**:
- `POST /onboarding/profile` - Complete profile setup
- `POST /onboarding/banking` - Add banking information
- `POST /onboarding/documents` - Upload required documents

## **Phase 6: State Management & Integration (Week 9)**

### **6.1 Pinia Store Updates**
- **Current Status**: Stores exist but may use mock data
- **Tasks**:
  - Update `src/stores/property.ts` to use real API
  - Update `src/stores/auth.ts` for proper session management
  - Create missing stores: `tenant.ts`, `lease.ts`, `maintenance.ts`, `financial.ts`
  - Implement proper state synchronization and caching

**New Stores Required**:
```typescript
// src/stores/tenant.ts - Tenant management state
// src/stores/lease.ts - Lease agreements state  
// src/stores/maintenance.ts - Maintenance requests state
// src/stores/financial.ts - Financial transactions state
// src/stores/propertyTax.ts - Property tax management state
```

### **6.2 Error Handling & UX Enhancement**
- **Tasks**:
  - Add comprehensive error handling across all services
  - Implement loading states and spinners
  - Add proper validation and feedback
  - Create error boundary components
  - Add offline capability and retry logic

## **Phase 7: Testing & Optimization (Week 10)**

### **7.1 Integration Testing**
- **Tasks**:
  - End-to-end testing of all API integrations
  - Cross-module integration testing
  - Performance testing and optimization
  - Security testing for authentication and authorization

### **7.2 Production Readiness**
- **Tasks**:
  - Environment configuration for staging/production
  - API rate limiting and caching strategies
  - Monitoring and logging setup
  - Documentation updates

## **Implementation Strategy**

### **API Service Template Structure**
Each API service should follow this consistent pattern:

```typescript
import { createApiClient } from './apiClient'
import type { ApiResponse, PaginatedResponse } from '@/types/api'

class ModuleApiService {
  private client: AxiosInstance
  
  constructor() {
    this.client = createApiClient()
  }
  
  // CRUD operations
  async getItems(filters?: FilterType): Promise<PaginatedResponse<ItemType>> {
    try {
      const params = new URLSearchParams()
      if (filters) {
        Object.entries(filters).forEach(([key, value]) => {
          if (value !== undefined && value !== null && value !== '') {
            params.append(key, value.toString())
          }
        })
      }
      
      const response = await this.client.get<PaginatedResponse<ItemType>>(`/items?${params}`)
      return response.data
    } catch (error) {
      throw this.handleApiError(error, 'Failed to fetch items')
    }
  }
  
  async getItem(id: string): Promise<ItemType> {
    try {
      const response = await this.client.get<ItemType>(`/items/${id}`)
      return response.data
    } catch (error) {
      throw this.handleApiError(error, 'Failed to fetch item')
    }
  }
  
  async createItem(data: CreateItemRequest): Promise<ItemType> {
    try {
      const response = await this.client.post<ItemType>('/items', data)
      return response.data
    } catch (error) {
      throw this.handleApiError(error, 'Failed to create item')
    }
  }
  
  async updateItem(id: string, data: UpdateItemRequest): Promise<ItemType> {
    try {
      const response = await this.client.put<ItemType>(`/items/${id}`, data)
      return response.data
    } catch (error) {
      throw this.handleApiError(error, 'Failed to update item')
    }
  }
  
  async deleteItem(id: string): Promise<void> {
    try {
      await this.client.delete(`/items/${id}`)
    } catch (error) {
      throw this.handleApiError(error, 'Failed to delete item')
    }
  }
  
  // Business logic operations
  async specificOperation(params: OperationParams): Promise<OperationResult> {
    try {
      const response = await this.client.post<OperationResult>('/items/operation', params)
      return response.data
    } catch (error) {
      throw this.handleApiError(error, 'Operation failed')
    }
  }
  
  // Error handling
  private handleApiError(error: any, defaultMessage: string): Error {
    const message = error.response?.data?.message || defaultMessage
    const status = error.response?.status || 500
    return new ApiError(message, status, error.response?.data)
  }
}

export const moduleApi = new ModuleApiService()
```

### **Priority Matrix**
| Phase | Component | Priority | Timeline | Dependencies |
|-------|-----------|----------|----------|-------------|
| 1 | Foundation & Auth | **Critical** | Week 1 | None |
| 2 | Core Data (Properties, Users, Roles) | **High** | Week 2-3 | Phase 1 |
| 3 | Business Logic (Tenants, Leases, Maintenance) | **High** | Week 4-5 | Phase 1-2 |
| 4 | Financial & Compliance | **Medium** | Week 6-7 | Phase 1-3 |
| 5 | Supporting Services | **Low** | Week 8 | Phase 1-4 |
| 6 | Integration & State | **Critical** | Week 9 | All previous |
| 7 | Testing & Production | **Critical** | Week 10 | All previous |

### **Success Metrics**
- ✅ All mock data replaced with real API calls (0 mock functions remaining)
- ✅ All frontend features working with backend (100% functional)
- ✅ Error handling and loading states implemented (comprehensive UX)
- ✅ Performance acceptable (< 2s for most operations, < 5s for complex queries)
- ✅ 90%+ test coverage for API integrations
- ✅ Production deployment successful

### **Risk Mitigation**
| Risk | Impact | Mitigation Strategy |
|------|--------|-------------------|
| Backend API not ready | High | Implement gradual rollout with fallback to mock data |
| Authentication issues | High | Thorough testing in Phase 1 before proceeding |
| Performance degradation | Medium | Load testing and optimization in parallel |
| Data inconsistency | Medium | Implement proper validation and type checking |
| Breaking changes | Low | Version API endpoints and maintain backwards compatibility |

### **Quality Gates**
Each phase must meet these criteria before proceeding:
1. **Functionality**: All features work as expected
2. **Performance**: No regression in loading times
3. **Error Handling**: Proper error states and user feedback
4. **Testing**: Automated tests pass with >85% coverage
5. **Code Review**: All code reviewed and approved
6. **Documentation**: API integration documented

## **Monitoring & Maintenance**

### **Post-Implementation Monitoring**
- API response times and error rates
- User experience metrics (page load times, error rates)
- Backend API health and availability
- Database performance impact

### **Ongoing Maintenance**
- Regular API endpoint health checks
- Performance monitoring and optimization
- Security vulnerability assessments
- Documentation updates as APIs evolve

## **Conclusion**

This comprehensive plan provides a systematic approach to replacing all mock data with real backend integration while maintaining application stability and user experience. The phased approach allows for incremental progress, risk mitigation, and quality assurance at each stage.

The successful completion of this plan will result in a fully integrated MAAGI system with robust backend connectivity, improved performance, and production-ready capabilities.

---

**Next Steps**: Begin with Phase 1 - Foundation & Authentication to establish the groundwork for all subsequent API integrations.