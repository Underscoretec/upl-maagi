# Owner Portal Proposal - Clarifications

**Document Version:** 1.1
**Date:** October 22, 2025
**Status:** Clarification Addendum

---

## Clarification 1: Owner-Tenant Communication Boundaries

### Issue Raised

> "The owner will receive his payments from the agency. As such, there shouldn't be any direct communication between the owner and the tenant. Only limited tenant information should be visible to the owner."

### ✅ Clarification & Correction

**You are absolutely correct!** The property management agency acts as the **intermediary** between owners and tenants. There should be **NO direct communication** between owners and tenants.

### Updated Communication Model

```
┌─────────────┐                    ┌─────────────┐
│   Owner     │◄──────────────────►│   Agency    │
│   Portal    │   Communication    │  (Manager)  │
└─────────────┘                    └─────────────┘
                                           │
                                           │ Communication
                                           │ & Management
                                           ▼
                                    ┌─────────────┐
                                    │   Tenant    │
                                    │  (Renter)   │
                                    └─────────────┘
```

**Owner CAN:**
- ✅ Send messages to agency manager
- ✅ Email agency about property issues
- ✅ WhatsApp agency for urgent matters
- ✅ View communication history with agency

**Owner CANNOT:**
- ❌ Contact tenants directly
- ❌ Access tenant phone numbers
- ❌ Access tenant email addresses
- ❌ Send messages to tenants
- ❌ View tenant personal information

---

## Updated Tenant Information Visibility

### What Owners CAN See About Tenants

**Limited, Non-Sensitive Information Only:**

```typescript
interface TenantPaymentInfo {
  // ✅ VISIBLE to Owner
  tenant_display_name: string        // "Tenant A" or "John D." (first name + initial)
  property_address: string           // Property where tenant lives
  unit_number?: string               // Apartment/unit number
  lease_start_date: string           // When lease began
  lease_end_date: string             // When lease expires
  monthly_rent: number               // Agreed rent amount

  // Payment Status Information
  payment_status: 'paid' | 'pending' | 'overdue'
  payment_date?: string              // When payment was received (if paid)
  days_overdue: number               // How many days overdue (if applicable)

  // ❌ NOT VISIBLE to Owner
  // tenant_phone: string            // HIDDEN
  // tenant_email: string            // HIDDEN
  // tenant_national_id: string      // HIDDEN
  // tenant_bank_details: any        // HIDDEN
  // tenant_employer: string         // HIDDEN
}
```

### Tenant Payment Dashboard (Updated)

**Before (Incorrect):**
```vue
<!-- DON'T DO THIS -->
<div class="tenant-card">
  <h3>{{ tenant.full_name }}</h3>
  <p>Email: {{ tenant.email }}</p>  ❌
  <p>Phone: {{ tenant.phone }}</p>  ❌
  <button @click="contactTenant">Contact Tenant</button>  ❌
</div>
```

**After (Correct):**
```vue
<!-- CORRECT APPROACH -->
<div class="tenant-card">
  <h3>{{ tenant.display_name }}</h3>  <!-- "Tenant A" or "John D." -->
  <p>Property: {{ tenant.property_address }}</p>
  <p>Lease: {{ formatDate(tenant.lease_start_date) }} - {{ formatDate(tenant.lease_end_date) }}</p>

  <!-- Payment Status -->
  <div class="payment-status" :class="getStatusClass(tenant.payment_status)">
    {{ $t(`owner.tenant.status.${tenant.payment_status}`) }}
  </div>

  <!-- Action: Contact AGENCY about this tenant -->
  <button @click="contactAgencyAboutTenant(tenant)">
    {{ $t('owner.tenant.contactAgencyAbout') }}
  </button>
</div>
```

### Communication Flow (Corrected)

**Scenario: Owner Concerned About Overdue Tenant**

**WRONG Approach (Direct Contact):**
```
Owner → Tenant  ❌ NOT ALLOWED
```

**CORRECT Approach (Via Agency):**
```
1. Owner sees "Tenant A - 15 days overdue" in payment dashboard
2. Owner clicks "Contact Agency About This Tenant"
3. Pre-filled message form opens:
   - To: Agency Manager
   - Subject: "Payment Issue - Tenant A at [Property Address]"
   - Property Reference: Auto-filled
   - Tenant Reference: Auto-filled (internal ID, not personal info)
4. Owner writes message: "I noticed Tenant A is 15 days overdue. Can you provide an update?"
5. Message sent to agency, NOT to tenant
6. Agency manager responds with update
7. Agency handles tenant communication separately
```

---

## Updated Backend Data Model

### Tenant Payment Status (Privacy-Focused)

```sql
-- Updated: Tenant Payment Tracking (Owner View)
CREATE TABLE owner.owner_tenant_payment_view (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id),
    property_id UUID NOT NULL REFERENCES property.properties(id),
    tenant_id UUID NOT NULL REFERENCES rental.tenants(id),

    -- Limited Tenant Information (Display Only)
    tenant_display_name VARCHAR(100) NOT NULL,  -- "Tenant A" or "John D."
    unit_number VARCHAR(20),

    -- Lease Information
    lease_start_date DATE NOT NULL,
    lease_end_date DATE NOT NULL,
    monthly_rent NUMERIC(15,2) NOT NULL,

    -- Payment Status
    month_year DATE NOT NULL,
    payment_status VARCHAR(20) NOT NULL,
    payment_date TIMESTAMP,
    days_overdue INT DEFAULT 0,

    -- NO SENSITIVE TENANT DATA
    -- tenant_phone, tenant_email, tenant_national_id NOT INCLUDED

    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    UNIQUE(owner_id, tenant_id, month_year)
);

-- Index for efficient owner queries
CREATE INDEX idx_owner_tenant_payment_owner ON owner.owner_tenant_payment_view(owner_id);
CREATE INDEX idx_owner_tenant_payment_property ON owner.owner_tenant_payment_view(property_id);
```

### Backend Service Layer (Privacy Enforcement)

```go
// internal/modules/owner/application/services/tenant_payment_service.go
package services

type TenantPaymentInfo struct {
    ID                 domain.ID      `json:"id"`
    PropertyAddress    string         `json:"property_address"`
    UnitNumber         string         `json:"unit_number,omitempty"`

    // LIMITED tenant information
    TenantDisplayName  string         `json:"tenant_display_name"`  // "Tenant A" or "John D."

    // Lease information
    LeaseStartDate     time.Time      `json:"lease_start_date"`
    LeaseEndDate       time.Time      `json:"lease_end_date"`
    MonthlyRent        domain.Money   `json:"monthly_rent"`

    // Payment status
    MonthYear          string         `json:"month_year"`
    PaymentStatus      string         `json:"payment_status"`
    PaymentDate        *time.Time     `json:"payment_date,omitempty"`
    DaysOverdue        int            `json:"days_overdue"`

    // IMPORTANT: NO sensitive tenant data
    // TenantPhone, TenantEmail, TenantNationalID are NOT exposed
}

func (s *TenantPaymentService) GetPaymentStatusForOwner(ctx context.Context, ownerID domain.ID, params *PaymentParams) ([]TenantPaymentInfo, error) {
    // 1. Verify owner owns these properties
    // 2. Fetch payment data with ONLY limited tenant info
    // 3. Sanitize tenant names (e.g., "John Doe" → "John D.")
    // 4. Return sanitized data

    payments, err := s.repo.GetOwnerTenantPayments(ctx, ownerID, params)
    if err != nil {
        return nil, err
    }

    // Sanitize tenant information
    for i := range payments {
        payments[i].TenantDisplayName = sanitizeTenantName(payments[i].TenantDisplayName)
    }

    return payments, nil
}

// Helper: Sanitize tenant names for privacy
func sanitizeTenantName(fullName string) string {
    parts := strings.Fields(fullName)
    if len(parts) == 0 {
        return "Tenant"
    }
    if len(parts) == 1 {
        return parts[0]
    }
    // "John Doe" → "John D."
    return parts[0] + " " + string(parts[1][0]) + "."
}
```

---

## Clarification 2: API Path Pattern with `/me`

### Issue Raised

> "The new APIs listed seems to have redundant information in the path 'me'. Why is this required?"
>
> ```
> GET  /api/v1/owners/me/home
> GET  /api/v1/owners/me/quick-actions
> ```

### ✅ Explanation: Why `/me` is Used

The `/me` pattern is a **standard RESTful API convention** that represents **"the currently authenticated user"**. Here's why it's valuable:

#### 1. **Security & Authentication**

**Without `/me` (Problematic):**
```http
GET /api/v1/owners/550e8400-e29b-41d4-a716-446655440302/home
```
- Client must know the owner ID
- Risk: Owner could try to access another owner's data by changing the ID
- Requires additional authorization checks

**With `/me` (Secure):**
```http
GET /api/v1/owners/me/home
Authorization: Bearer <JWT_TOKEN>
```
- Backend automatically extracts owner ID from JWT token
- **Impossible** for owners to access other owners' data
- Simpler authorization logic

#### 2. **Frontend Simplicity**

**Without `/me`:**
```typescript
// Frontend needs to track and pass owner ID
const ownerId = authStore.user.ownerId  // Get from store
const response = await axios.get(`/api/v1/owners/${ownerId}/home`)
```

**With `/me`:**
```typescript
// Frontend doesn't need to know or pass owner ID
const response = await axios.get('/api/v1/owners/me/home')
// JWT token automatically identifies the owner
```

#### 3. **Industry Standard Pattern**

This pattern is used by major APIs:

**GitHub API:**
```http
GET /user          # Current user's profile
GET /user/repos    # Current user's repositories
```

**Stripe API:**
```http
GET /v1/customers/me
```

**Google APIs:**
```http
GET /oauth2/v2/userinfo
```

**Spotify API:**
```http
GET /v1/me
GET /v1/me/playlists
```

### Alternative: If You Prefer to Remove `/me`

If you prefer a different pattern, here are alternatives:

#### Option A: Use `/owners/current` instead

```http
GET  /api/v1/owners/current/home
GET  /api/v1/owners/current/properties
GET  /api/v1/owners/current/documents
```

**Pros:** More explicit ("current" is clearer than "me")
**Cons:** Longer path, less common convention

#### Option B: Remove `/owners` entirely for owner portal

```http
GET  /api/v1/portal/home
GET  /api/v1/portal/properties
GET  /api/v1/portal/documents
GET  /api/v1/portal/tenants/payments
```

**Pros:**
- Shorter paths
- Clear separation between portal (owner-facing) and admin (agency-facing) APIs

**Cons:**
- Breaks RESTful resource naming convention
- Harder to understand resource hierarchy

#### Option C: Keep `/me` but explain it better

```http
GET  /api/v1/owners/me/home                    # "me" = authenticated owner
GET  /api/v1/owners/me/properties              # Properties belonging to authenticated owner
GET  /api/v1/owners/me/tenants/payments        # Tenant payments for authenticated owner
```

**Pros:**
- Industry standard
- Most secure
- Simplest frontend code

**Cons:**
- Requires documentation/explanation

### Recommended Approach

**Keep `/me` for the following reasons:**

1. **Security First**: Prevents owners from guessing IDs to access other owners' data
2. **Industry Standard**: Developers are familiar with this pattern
3. **Token-Based Auth**: Aligns perfectly with JWT authentication
4. **Frontend Simplicity**: No need to track/pass owner ID in every request
5. **Scalability**: Easy to add multi-owner support later (if needed)

### Backend Implementation of `/me`

```go
// internal/modules/owner/interfaces/http/middleware.go
package http

// Middleware to extract owner ID from JWT token
func (h *OwnerPortalHandler) ExtractOwnerFromToken() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Extract JWT token from Authorization header
        token := c.GetHeader("Authorization")
        claims, err := h.authService.ValidateToken(token)
        if err != nil {
            c.JSON(http.StatusUnauthorized, ErrorResponse("Invalid token"))
            c.Abort()
            return
        }

        // Extract owner ID from token claims
        ownerID := claims.OwnerID

        // Verify this user has owner role
        if !claims.HasRole("Property Owner") {
            c.JSON(http.StatusForbidden, ErrorResponse("Not authorized as owner"))
            c.Abort()
            return
        }

        // Store owner ID in context for handlers to use
        c.Set("owner_id", ownerID)
        c.Next()
    }
}

// Handler uses the owner ID from context
func (h *OwnerPortalHandler) GetHomeData(c *gin.Context) {
    ownerID := c.GetString("owner_id")  // Extracted by middleware

    homeData, err := h.portalService.GetHomeData(c.Request.Context(), ownerID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse(err))
        return
    }

    c.JSON(http.StatusOK, SuccessResponse(homeData))
}
```

---

## Updated API Documentation

### Owner Portal API Endpoints (Revised)

**Authentication Required:** All endpoints require JWT Bearer token with "Property Owner" role.

**Pattern:** `/api/v1/owners/me/*` where `me` represents the authenticated owner from JWT token.

#### Home & Dashboard

```http
GET  /api/v1/owners/me/home
```
**Description:** Get smart home dashboard data for authenticated owner
**Auth:** Owner JWT required
**Response:** Context-aware quick actions, financial snapshot, activity timeline

```http
GET  /api/v1/owners/me/quick-actions
```
**Description:** Get context-aware action suggestions
**Auth:** Owner JWT required
**Response:** Array of suggested actions based on owner's current state

#### Financial Management

```http
GET  /api/v1/owners/me/finances/snapshot
```
**Description:** Get current month financial snapshot
**Auth:** Owner JWT required
**Response:** Rent collected, expenses, net payment, outstanding balance

```http
GET  /api/v1/owners/me/tenants/payments
```
**Description:** Get tenant payment status for all properties
**Auth:** Owner JWT required
**Query Params:**
- `status`: 'all', 'paid', 'pending', 'overdue'
- `property_id`: Filter by property
- `month_year`: Filter by month (YYYY-MM)
- `search`: Search by property name
- `page`, `limit`: Pagination

**Response:**
```json
{
  "data": [
    {
      "id": "uuid",
      "property_address": "123 Main St, Dakar",
      "unit_number": "Apt 2B",
      "tenant_display_name": "John D.",  // Privacy: Only first name + initial
      "lease_start_date": "2024-01-15",
      "lease_end_date": "2025-01-14",
      "monthly_rent": {
        "amount": 350000,
        "currency": "XOF"
      },
      "month_year": "2025-10",
      "payment_status": "paid",
      "payment_date": "2025-10-05T10:30:00Z",
      "days_overdue": 0
    }
  ],
  "meta": {
    "total": 15,
    "page": 1,
    "limit": 20
  }
}
```

**IMPORTANT:** Tenant contact information (phone, email) is **NOT included** for privacy.

#### Communication (Owner ↔ Agency Only)

```http
GET  /api/v1/owners/me/messages
```
**Description:** Get conversation thread between owner and agency
**Auth:** Owner JWT required
**Response:** Messages exchanged with agency manager

```http
POST /api/v1/owners/me/messages/send
```
**Description:** Send message to agency manager
**Auth:** Owner JWT required
**Body:**
```json
{
  "topic": "Payment Issue - Tenant A",
  "message": "I noticed Tenant A is 15 days overdue. Can you provide an update?",
  "method": "email",  // 'email' or 'whatsapp'
  "property_id": "uuid",  // Optional: Link to specific property
  "tenant_reference": "uuid",  // Optional: Reference tenant (internal ID only)
  "attachments": ["document_url"]  // Optional
}
```

**Note:** Messages are sent to agency manager, NOT directly to tenants.

---

## Summary of Changes

### 1. Owner-Tenant Boundaries (CORRECTED)

| Aspect | Previous (Incorrect) | Updated (Correct) |
|--------|---------------------|-------------------|
| **Communication** | Owner could contact tenant | Owner contacts AGENCY only |
| **Tenant Info** | Full name, email, phone | Display name only (e.g., "John D.") |
| **Payment Issues** | Direct tenant contact | Contact agency about tenant |
| **Contact Details** | Visible | Hidden for privacy |

### 2. API Path Pattern (EXPLAINED)

| Pattern | Example | Security | Simplicity |
|---------|---------|----------|------------|
| **With `/me`** (Recommended) | `/api/v1/owners/me/home` | ✅ Best | ✅ Simplest |
| **Without `/me`** | `/api/v1/owners/{id}/home` | ⚠️ Needs extra checks | ❌ Complex |
| **Alternative: `/current`** | `/api/v1/owners/current/home` | ✅ Good | ✅ Simple |
| **Alternative: `/portal`** | `/api/v1/portal/home` | ✅ Good | ✅ Simple |

**Decision:** Keep `/me` pattern for security, industry standard compliance, and frontend simplicity.

---

## Updated Proposal Sections to Modify

### In OWNER_PORTAL_PROPOSAL.md

**Section: "Property Owner Actions Matrix"**
- ❌ Remove "Access tenant contact info"
- ✅ Add "View limited tenant payment status (privacy-protected)"
- ✅ Update "Send message to agency" (clarify: not to tenants)

**Section: "Alternative 2 - Communication Center"**
- Update messaging UI to show "Agency Manager" as recipient
- Remove any tenant contact features
- Clarify tenant references are internal only

### In IMPLEMENTATION_GUIDE.md

**Section: "Backend API Requirements"**
- Add privacy notes to all tenant-related endpoints
- Document tenant data sanitization
- Add examples of sanitized responses

**Section: "Frontend Components"**
- Update TenantPaymentCard.vue to remove contact info
- Add "Contact Agency About Tenant" button
- Remove any direct tenant communication features

---

## Questions & Answers

**Q1: Can owners see tenant names at all?**
**A:** Yes, but only sanitized display names (e.g., "John D." or "Tenant A"), not full names or contact details.

**Q2: What if an owner wants to know which tenant paid late?**
**A:** The payment dashboard shows "Tenant A - 15 days overdue at Property B". Owner can contact agency for more details.

**Q3: Can owners see which tenants are about to move out?**
**A:** Yes, lease expiration dates are visible, but this doesn't include tenant contact information.

**Q4: Why use `/me` instead of just `/owners`?**
**A:** Security and convention. `/me` automatically uses the authenticated owner from JWT, preventing unauthorized access to other owners' data.

**Q5: Can we change `/me` to `/current` or `/portal`?**
**A:** Yes, if you prefer. The functionality is the same. `/me` is just more common in industry.

---

**Approved Changes:**
- [ ] Update OWNER_PORTAL_PROPOSAL.md with privacy boundaries
- [ ] Update IMPLEMENTATION_GUIDE.md with sanitized API responses
- [ ] Add CLARIFICATIONS.md to proposal folder
- [ ] Update Property Owner Actions Matrix
- [ ] Document tenant privacy enforcement in backend

---

**For approval by Product Owner / Stakeholders**
