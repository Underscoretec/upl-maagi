# MAAGI Backend API Inventory

**Date:** January 2025  
**Status:** Backend APIs Exist - Many Frontend Services Not Connected

---

## 🎯 Executive Summary

**GOOD NEWS**: Many backend APIs **DO EXIST** and are registered in the router.

**BAD NEWS**: Frontend services fall back to mock data even when APIs exist, due to:

- Response structure mismatches
- Silent error handling (try-catch with fallback to mock)
- Untested endpoints
- Missing error handling in frontend

---

## ✅ Fully Implemented Backend APIs

### 1. Property Management (`/api/v1/properties/*`)

✅ **Status**: Fully Connected - No Mock Data

**Available Endpoints:**

- `POST /properties` - Create property
- `GET /properties` - List properties
- `GET /properties/:id` - Get property details
- `PUT /properties/:id` - Update property
- `DELETE /properties/:id` - Delete property
- `POST /properties/:id/documents` - Add documents
- `POST /properties/:id/images` - Upload images
- `POST /properties/:id/codes/generate` - Generate property code
- `GET /properties/owner/:owner_id` - List by owner
- `POST /properties/search` - Advanced search

**Frontend Status**: ✅ Fully connected, no mock data

---

### 2. Financial Management (`/api/v1/invoices/*`, `/api/v1/payments/*`, `/api/v1/revenue/*`)

✅ **Status**: APIs EXIST but Frontend Uses Mock Fallback

**Available Invoice Endpoints:**

```go
POST /api/v1/invoices              # Create invoice
GET  /api/v1/invoices              # List invoices
GET  /api/v1/invoices/:id          # Get invoice
PUT  /api/v1/invoices/:id/status   # Update status
POST /api/v1/invoices/:id/send     # Send invoice
POST /api/v1/invoices/:id/mark-paid # Mark as paid
POST /api/v1/invoices/:id/cancel   # Cancel invoice
GET  /api/v1/invoices/stats        # Get statistics
POST /api/v1/invoices/process-overdue # Process overdue
```

**Available Payment Endpoints:**

```go
POST /api/v1/payments              # Initiate payment
GET  /api/v1/payments              # List payments
GET  /api/v1/payments/:id          # Get payment
POST /api/v1/payments/:id/refund    # Refund payment
GET  /api/v1/payments/stats        # Payment statistics
GET  /api/v1/payments/method-analytics # Analytics
```

**Available Revenue Endpoints:**

```go
POST /api/v1/revenue               # Create revenue
GET  /api/v1/revenue/stats         # Revenue stats
GET  /api/v1/revenue/growth-analysis # Growth analysis
GET  /api/v1/revenue/category-report # Category report
GET  /api/v1/revenue/projections   # Revenue projections
GET  /api/v1/revenue/report        # Generate report
GET  /api/v1/revenue/time-series   # Time series data
```

**Available Recurring Schedule Endpoints:**

```go
POST /api/v1/recurring-schedules              # Create schedule
GET  /api/v1/recurring-schedules              # List schedules
GET  /api/v1/recurring-schedules/:id          # Get schedule
PUT  /api/v1/recurring-schedules/:id           # Update schedule
POST /api/v1/recurring-schedules/:id/pause    # Pause schedule
POST /api/v1/recurring-schedules/:id/resume   # Resume schedule
POST /api/v1/recurring-schedules/:id/cancel   # Cancel schedule
GET  /api/v1/recurring-schedules/:id/preview  # Preview invoice
GET  /api/v1/recurring-schedules/stats         # Statistics
```

**Frontend Status**: ⚠️ APIs attempt connections but fall back to mock on error

---

### 3. Rental Management (`/api/v1/rental/*`)

✅ **Status**: APIs EXIST but Frontend Uses Mock Fallback

**Available Lease Endpoints:**

```go
POST /api/v1/rental/leases                    # Create lease
GET  /api/v1/rental/leases                    # List leases
GET  /api/v1/rental/leases/:id                # Get lease
PUT  /api/v1/rental/leases/:id                # Update lease
POST /api/v1/rental/leases/:id/sign           # Sign lease
POST /api/v1/rental/leases/:id/activate       # Activate lease
POST /api/v1/rental/leases/:id/terminate      # Terminate lease
POST /api/v1/rental/leases/:id/renew          # Renew lease
GET  /api/v1/rental/leases/active             # Get active leases
GET  /api/v1/rental/leases/expiring           # Get expiring leases
GET  /api/v1/rental/leases/:id/payments       # Get lease payments
POST /api/v1/rental/leases/search             # Search leases
```

**Available Payment Endpoints:**

```go
POST /api/v1/rental/payments                  # Create payment
GET  /api/v1/rental/payments                  # List payments
GET  /api/v1/rental/payments/:id              # Get payment
POST /api/v1/rental/payments/:id/process      # Process payment
POST /api/v1/rental/payments/:id/late-fee     # Apply late fee
POST /api/v1/rental/payments/:id/refund       # Refund payment
GET  /api/v1/rental/payments/overdue          # Get overdue
GET  /api/v1/rental/payments/pending          # Get pending
GET  /api/v1/rental/payments/due-in-range     # Get due in range
POST /api/v1/rental/payments/search          # Search payments
GET  /api/v1/rental/payments/financial-summary # Summary
POST /api/v1/rental/payments/process-overdue # Process overdue
```

**Available Tenant Profile Endpoints:**

```go
POST /api/v1/rental/tenant-profiles                    # Create profile
GET  /api/v1/rental/tenant-profiles                    # List profiles
GET  /api/v1/rental/tenant-profiles/:id                # Get profile
PUT  /api/v1/rental/tenant-profiles/:id                # Update profile
DELETE /api/v1/rental/tenant-profiles/:id              # Delete profile
GET  /api/v1/rental/tenant-profiles/by-user/:user_id   # Get by user ID
PUT  /api/v1/rental/tenant-profiles/:id/employment      # Set employment
PUT  /api/v1/rental/tenant-profiles/:id/financial      # Set financial
PUT  /api/v1/rental/tenant-profiles/:id/preferences    # Set preferences
POST /api/v1/rental/tenant-profiles/:id/verify         # Verify tenant
POST /api/v1/rental/tenant-profiles/:id/reject         # Reject tenant
GET  /api/v1/rental/tenant-profiles/pending-verification # Pending
GET  /api/v1/rental/tenant-profiles/verified           # Verified
GET  /api/v1/rental/tenant-profiles/:id/verify-for-lease # Verify for lease
```

**Frontend Status**: ⚠️ List endpoint works with transformation, mutations use mock fallback

---

### 4. Maintenance Management (`/api/v1/maintenance/*`)

✅ **Status**: APIs EXIST but Frontend Uses Mock Fallback

**Available Maintenance Request Endpoints:**

```go
POST /api/v1/maintenance/requests                 # Create request
GET  /api/v1/maintenance/requests                  # List requests
GET  /api/v1/maintenance/requests/:id              # Get request
PUT  /api/v1/maintenance/requests/:id              # Update request
POST /api/v1/maintenance/requests/:id/approve      # Approve request
POST /api/v1/maintenance/requests/:id/reject       # Reject request
POST /api/v1/maintenance/requests/:id/assign      # Assign request
POST /api/v1/maintenance/requests/:id/complete     # Complete request
POST /api/v1/maintenance/requests/:id/cancel       # Cancel request
POST /api/v1/maintenance/requests/:id/rating        # Set rating
GET  /api/v1/maintenance/requests/overdue          # Get overdue
GET  /api/v1/maintenance/requests/emergency        # Get emergency
POST /api/v1/maintenance/requests/search           # Search requests
```

**Available Work Order Endpoints:**

```go
POST /api/v1/maintenance/work-orders               # Create work order
GET  /api/v1/maintenance/work-orders               # List work orders
GET  /api/v1/maintenance/work-orders/:id           # Get work order
PUT  /api/v1/maintenance/work-orders/:id           # Update work order
POST /api/v1/maintenance/work-orders/:id/assign    # Assign work order
POST /api/v1/maintenance/work-orders/:id/schedule  # Schedule work order
POST /api/v1/maintenance/work-orders/:id/start     # Start work order
POST /api/v1/maintenance/work-orders/:id/complete # Complete work order
POST /api/v1/maintenance/work-orders/:id/cancel    # Cancel work order
POST /api/v1/maintenance/work-orders/:id/rating    # Set rating
GET  /api/v1/maintenance/work-orders/overdue        # Get overdue
POST /api/v1/maintenance/work-orders/search        # Search work orders
GET  /api/v1/maintenance/work-orders/:id/timeline  # Get timeline
POST /api/v1/maintenance/work-orders/:id/progress  # Update progress
POST /api/v1/maintenance/work-orders/auto-schedule  # Auto-schedule
POST /api/v1/maintenance/work-orders/batch        # Create batch
```

**Available Contractor Endpoints:**

```go
POST /api/v1/maintenance/contractors               # Create contractor
GET  /api/v1/maintenance/contractors               # List contractors
GET  /api/v1/maintenance/contractors/:id           # Get contractor
PUT  /api/v1/maintenance/contractors/:id            # Update contractor
POST /api/v1/maintenance/contractors/:id/activate  # Activate
POST /api/v1/maintenance/contractors/:id/deactivate # Deactivate
POST /api/v1/maintenance/contractors/:id/rating     # Update rating
POST /api/v1/maintenance/contractors/search         # Search
GET  /api/v1/maintenance/contractors/available      # Find available
GET  /api/v1/maintenance/contractors/emergency      # Find for emergency
POST /api/v1/maintenance/contractors/find-best      # Find best
POST /api/v1/maintenance/contractors/performance/report # Performance report
```

**Frontend Status**: ⚠️ APIs attempt connections but fall back to mock on error

---

### 5. Owner Management (`/api/v1/owners/*`)

✅ **Status**: APIs EXIST - Basic CRUD works, analytics partially implemented

**Available Owner Endpoints:**

```go
POST /api/v1/owners                    # Create owner
GET  /api/v1/owners                    # List owners
GET  /api/v1/owners/:id                # Get owner
PUT  /api/v1/owners/:id                # Update owner
DELETE /api/v1/owners/:id             # Delete owner
```

**Available Owner Financial Endpoints:**

```go
POST /api/v1/owners/:owner_id/statements                         # Generate statement
GET  /api/v1/owners/:owner_id/statements                         # List statements
GET  /api/v1/owners/:owner_id/statements/:statement_id           # Get statement
POST /api/v1/owners/:owner_id/statements/:statement_id/send     # Send statement
POST /api/v1/owners/:owner_id/statements/:statement_id/rental-income # Record rental income
POST /api/v1/owners/:owner_id/statements/:statement_id/expenses # Record expense
POST /api/v1/owners/:owner_id/statements/:statement_id/adjustments # Record adjustment
PUT  /api/v1/owners/expenses/:expense_id/approve                 # Approve expense
PUT  /api/v1/owners/adjustments/:adjustment_id/approve          # Approve adjustment
POST /api/v1/owners/payment-waves/process                        # Process payment wave
GET  /api/v1/owners/payment-waves/schedule                      # Get payment schedule
POST /api/v1/owners/transfer-orders                             # Create transfer orders
```

**Frontend Status**: ⚠️ Basic CRUD works, analytics use random data (TODO comments in code)

---

### 6. User Management (`/api/v1/users/*`, `/api/v1/auth/*`)

✅ **Status**: Fully Implemented - No Mock Data

**Available Auth Endpoints:**

```go
POST /api/v1/auth/login               # Login
POST /api/v1/auth/register            # Register
POST /api/v1/auth/refresh             # Refresh token
POST /api/v1/auth/logout              # Logout
POST /api/v1/auth/activate            # Activate user
POST /api/v1/auth/resend-activation   # Resend activation
POST /api/v1/auth/magic-link/request  # Request magic link
POST /api/v1/auth/magic-link/verify   # Verify magic link
POST /api/v1/auth/switch-tenant       # Switch tenant
GET  /api/v1/auth/available-tenants   # Get available tenants
```

**Available User Endpoints:**

```go
GET  /api/v1/users                    # List users
GET  /api/v1/users/:id                # Get user
GET  /api/v1/users/me                 # Get current user
PUT  /api/v1/users/:id/preferences/ui # Update UI preferences
```

**Frontend Status**: ✅ Fully connected, no mock data

---

## ❌ Missing Backend APIs

### 1. Expense Management

**Status**: NO backend implementation
**Affected Frontend**: `expenseApi.ts` - 100% mock data

**Missing Endpoints:**

- POST /api/v1/expenses
- GET /api/v1/expenses
- PUT /api/v1/expenses/:id
- DELETE /api/v1/expenses/:id
- GET /api/v1/expenses/stats
- GET /api/v1/expenses/by-category
- GET /api/v1/expenses/receipts/:id
- POST /api/v1/expenses/:id/approve
- POST /api/v1/expenses/:id/reject

---

### 2. Revenue Tracking

**Status**: NO backend implementation (revenue exists in financial module but frontend service doesn't use it)
**Affected Frontend**: `revenueApi.ts` - 100% mock data

---

### 3. Property Tax Management

**Status**: NO backend implementation
**Affected Frontend**: `propertyTaxApi.ts` - 100% mock data

**Missing Endpoints:**

- POST /api/v1/property-taxes
- GET /api/v1/property-taxes
- GET /api/v1/property-taxes/property/:property_id
- POST /api/v1/property-taxes/:id/payments
- GET /api/v1/property-taxes/overdue
- POST /api/v1/property-taxes/:id/appeals
- PUT /api/v1/property-taxes/:id/exemptions

---

### 4. Document Management

**Status**: PARTIAL - File service exists but document endpoints incomplete
**Affected Frontend**: `documentService.ts` - Falls back to mock on error

**Available Endpoints (Partial):**

```go
GET  /api/v1/files                    # List files (basic)
POST /api/v1/files/:id/upload         # Upload file
GET  /api/v1/files/:id                # Get file
```

**Missing Endpoints:**

- GET /api/v1/properties/:id/documents (document list)
- POST /api/v1/properties/:id/documents (document upload)
- GET /api/v1/documents/search
- GET /api/v1/documents/:id/preview
- GET /api/v1/documents/:id/download

---

### 5. Analytics & Reporting

**Status**: PARTIAL - Some endpoints exist but return limited data
**Affected Frontend**: Multiple analytics services - Various mock data

---

### 6. System Stats

**Status**: NO backend implementation
**Affected Frontend**: `systemStatsService.ts` - 100% mock data

---

### 7. Real-time Metrics

**Status**: WebSocket/SSE infrastructure exists but not connected
**Affected Frontend**: `realTimeMetricsService.ts` - Simulates real-time with delays

---

## 🐛 Common Frontend Pattern Causing Mock Fallback

Almost all frontend services follow this pattern:

```typescript
try {
  const response = await this.client.get(`/endpoint`);
  return handleApiResponse(response);
} catch (error: any) {
  console.warn("API call failed, returning mock data for demo:", error.message);
  return this.getMockData(); // ⚠️ Always falls back to mock
}
```

**Issues:**

1. Silent failures - user doesn't know API failed
2. Falls back to fake data instead of showing error
3. Difficult to debug - real errors hidden
4. Some APIs work but response structure differs from what frontend expects

---

## 📊 Summary Statistics

| Module                   | Backend APIs Exist | Frontend Connected         | Mock Data Used |
| ------------------------ | ------------------ | -------------------------- | -------------- |
| **Property Management**  | ✅ 100%            | ✅ Fully connected         | ❌ None        |
| **User Management**      | ✅ 100%            | ✅ Fully connected         | ❌ None        |
| **Auth**                 | ✅ 100%            | ✅ Fully connected         | ❌ None        |
| **Financial (Invoices)** | ✅ 100%            | ⚠️ Partial (mock fallback) | ⚠️ Fallback    |
| **Financial (Payments)** | ✅ 100%            | ⚠️ Partial (mock fallback) | ⚠️ Fallback    |
| **Financial (Revenue)**  | ⚠️ Partial         | ❌ Not connected           | ✅ 100%        |
| **Lease Management**     | ✅ 100%            | ⚠️ Partial (mock fallback) | ⚠️ Fallback    |
| **Maintenance Requests** | ✅ 100%            | ⚠️ Partial (mock fallback) | ⚠️ Fallback    |
| **Work Orders**          | ✅ 100%            | ⚠️ Partial (mock fallback) | ⚠️ Fallback    |
| **Contractors**          | ✅ 100%            | ⚠️ Partial (mock fallback) | ⚠️ Fallback    |
| **Owner Statements**     | ✅ 100%            | ⚠️ Partial                 | ⚠️ Fallback    |
| **Expense Management**   | ❌ None            | ❌ Not connected           | ✅ 100%        |
| **Property Tax**         | ❌ None            | ❌ Not connected           | ✅ 100%        |
| **Document Management**  | ⚠️ Partial         | ⚠️ Partial (mock fallback) | ⚠️ Fallback    |

---

## 🎯 Action Plan

### Phase 1: Fix Existing APIs (2-3 weeks)

1. **Test and Fix Invoice APIs**

   - Verify response structures
   - Match frontend expectations
   - Remove mock fallbacks

2. **Test and Fix Lease APIs**

   - Verify create/update/delete operations
   - Fix response transformations
   - Test full lease lifecycle

3. **Test and Fix Maintenance APIs**
   - Verify image upload works
   - Test workflow operations
   - Fix response structures

### Phase 2: Implement Missing APIs (4-8 weeks)

4. **Expense Management Module** (2-3 weeks)

   - Complete backend module
   - Create all CRUD endpoints
   - Connect to frontend

5. **Revenue Tracking Enhancement** (1-2 weeks)

   - Enhance existing revenue module
   - Connect to frontend service
   - Add analytics endpoints

6. **Property Tax Module** (2-3 weeks)
   - Complete backend module
   - Create all endpoints
   - Connect to frontend

### Phase 3: Remove Mock Infrastructure (1-2 weeks)

7. **Remove Mock Data Code**
   - Delete all mock data generators
   - Replace with proper error handling
   - Add user-facing error messages

---

## ✅ Conclusion

**Backend APIs: ~75% Complete**

- Many APIs exist and are registered
- Most core functionality (property, users, leases, maintenance, financial) has backend support

**Frontend Connection: ~40% Complete**

- Property and User management fully connected
- Most other modules have mock fallback pattern
- Response structure mismatches cause frontend to fall back to mock

**Blockers to Production:**

1. Frontend services silently fall back to mock data
2. Some APIs exist but are untested/unstable
3. Missing APIs: Expenses, Property Tax
4. Error handling is poor (silent failures)

**Estimated Effort to Fix:**

- Fix existing APIs: 2-3 weeks
- Implement missing APIs: 4-8 weeks
- Remove mock data: 1-2 weeks
- **Total: 7-13 weeks with 1 developer**

