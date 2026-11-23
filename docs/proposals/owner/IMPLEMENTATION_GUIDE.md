# Owner Portal - Implementation Guide

**Technical Implementation Guide for Developers**

---

## Overview

This guide provides technical specifications for implementing the Owner Portal redesign following the **Hybrid Approach** (Alternative 2 as primary, Alternative 1 as optional advanced view).

---

## Architecture Overview

### Frontend Structure

```
frontend/maagi-ui/src/features/owners/
├── views/
│   ├── portal/                        # Owner Portal Views (NEW)
│   │   ├── OwnerHomeView.vue         # Alt 2: Smart home dashboard
│   │   ├── OwnerDashboardView.vue    # Alt 1: Traditional dashboard
│   │   ├── OwnerFinancesView.vue     # Financial section
│   │   ├── OwnerPropertiesView.vue   # Properties section
│   │   ├── DocumentCenterView.vue    # Document management
│   │   └── CommunicationView.vue     # Messaging center
│   ├── OwnerListView.vue             # Existing: Admin view
│   ├── OwnerCreateView.vue           # Existing: Admin view
│   ├── OwnerEditView.vue             # Existing: Admin view
│   ├── OwnerDetailView.vue           # Existing: Admin view
│   ├── OwnerStatementsView.vue       # Existing: Statements list
│   └── OwnerStatementDetailView.vue  # Existing: Statement detail
├── components/
│   ├── portal/                        # Portal-specific components (NEW)
│   │   ├── SmartQuickActions.vue
│   │   ├── FinancialSnapshotCard.vue
│   │   ├── ActivityTimeline.vue
│   │   ├── PropertyCard.vue
│   │   ├── PropertyDetailModal.vue
│   │   ├── TenantPaymentCard.vue
│   │   ├── DocumentCard.vue
│   │   ├── MessageComposer.vue
│   │   └── NotificationBadge.vue
│   ├── OwnerListTable.vue            # Existing
│   ├── OwnerFinancialSummary.vue     # Existing: Enhance this
│   ├── OwnerBulkActions.vue          # Existing
│   └── statements/                   # Existing
│       └── StatementGenerator.vue
├── composables/
│   ├── useOwnerPortal.ts             # NEW: Portal state management
│   ├── useOwnerFinances.ts           # NEW: Financial data
│   ├── useOwnerProperties.ts         # NEW: Property data
│   ├── useOwnerDocuments.ts          # NEW: Document management
│   └── useOwnerCommunication.ts      # NEW: Messaging
└── types/
    └── ownerPortal.ts                # NEW: Portal type definitions
```

### Backend API Structure

```
internal/modules/owner/
├── application/
│   ├── services/
│   │   ├── owner_portal_service.go       # NEW: Portal orchestration
│   │   ├── tenant_payment_service.go     # NEW: Payment tracking
│   │   ├── legal_document_service.go     # NEW: Document management
│   │   └── owner_communication_service.go # NEW: Messaging
│   ├── queries/
│   │   ├── get_owner_home_data.go        # NEW: Home dashboard
│   │   ├── get_tenant_payments.go        # NEW: Payment status
│   │   ├─ search_documents.go           # NEW: Document search
│   │   └── get_activity_timeline.go      # NEW: Activity feed
│   └── commands/
│       ├── upload_document.go            # NEW: Document upload
│       └── send_message.go               # NEW: Send message
└── interfaces/
    └── http/
        └── owner_portal_handler.go       # NEW: Portal endpoints
```

---

## Implementation Phases

### Phase 1: Foundation (Weeks 1-2)

#### Backend Tasks

**1.1 Create New Database Tables**

```sql
-- Tenant Payment Tracking
CREATE TABLE owner.tenant_payment_status (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES rental.tenants(id),
    property_id UUID NOT NULL REFERENCES property.properties(id),
    owner_id UUID NOT NULL REFERENCES owner.owners(id),
    month_year DATE NOT NULL,
    rent_amount NUMERIC(15,2) NOT NULL,
    payment_status VARCHAR(20) NOT NULL, -- 'paid', 'pending', 'overdue'
    payment_date TIMESTAMP,
    days_overdue INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(tenant_id, month_year)
);

-- Legal Documents
CREATE TABLE owner.legal_documents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id),
    property_id UUID REFERENCES property.properties(id),
    document_type VARCHAR(50) NOT NULL, -- 'agreement', 'lease', 'court_deed', 'ruling'
    document_title VARCHAR(255) NOT NULL,
    file_url TEXT NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    uploaded_at TIMESTAMP DEFAULT NOW(),
    uploaded_by UUID REFERENCES user_management.users(id),
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Owner Communication
CREATE TABLE owner.owner_messages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id),
    sender_type VARCHAR(20) NOT NULL, -- 'owner', 'agency'
    sender_id UUID NOT NULL,
    message_text TEXT NOT NULL,
    topic VARCHAR(100),
    delivery_method VARCHAR(20), -- 'email', 'whatsapp', 'sms'
    delivery_status VARCHAR(20), -- 'sent', 'delivered', 'read'
    attachments JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    read_at TIMESTAMP
);

-- Activity Timeline
CREATE TABLE owner.owner_activities (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id),
    activity_type VARCHAR(50) NOT NULL,
    activity_description TEXT NOT NULL,
    related_entity_type VARCHAR(50), -- 'property', 'tenant', 'statement', 'tax'
    related_entity_id UUID,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_tenant_payment_owner ON owner.tenant_payment_status(owner_id);
CREATE INDEX idx_legal_docs_owner ON owner.legal_documents(owner_id);
CREATE INDEX idx_messages_owner ON owner.owner_messages(owner_id);
CREATE INDEX idx_activities_owner ON owner.owner_activities(owner_id);
```

**1.2 Implement Core Backend Services**

```go
// internal/modules/owner/application/services/owner_portal_service.go
package services

type OwnerPortalService struct {
    ownerRepo                  domain.OwnerRepository
    tenantPaymentService       *TenantPaymentService
    legalDocumentService       *LegalDocumentService
    activityTimelineService    *ActivityTimelineService
    communicationService       *OwnerCommunicationService
}

type HomeData struct {
    QuickActions        []QuickAction        `json:"quick_actions"`
    FinancialSnapshot   FinancialSnapshot    `json:"financial_snapshot"`
    ActivityTimeline    []ActivityItem       `json:"activity_timeline"`
    Notifications       []Notification       `json:"notifications"`
}

func (s *OwnerPortalService) GetHomeData(ctx context.Context, ownerID domain.ID) (*HomeData, error) {
    // Aggregate data from multiple services
    // - Check for new statements
    // - Check tenant payment status
    // - Get recent activity
    // - Generate context-aware quick actions
    // - Return unified home data
}
```

**1.3 Create API Endpoints**

```go
// internal/modules/owner/interfaces/http/owner_portal_handler.go
package http

// GET /api/v1/owners/me/home
func (h *OwnerPortalHandler) GetHomeData(c *gin.Context) {
    ownerID := h.getOwnerIDFromContext(c)
    homeData, err := h.portalService.GetHomeData(c.Request.Context(), ownerID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse(err))
        return
    }
    c.JSON(http.StatusOK, SuccessResponse(homeData))
}

// GET /api/v1/owners/me/tenants/payments
func (h *OwnerPortalHandler) GetTenantPayments(c *gin.Context) {
    ownerID := h.getOwnerIDFromContext(c)
    params := &TenantPaymentParams{
        OwnerID:       ownerID,
        Status:        c.Query("status"),       // 'all', 'paid', 'pending', 'overdue'
        PropertyID:    c.Query("property_id"),
        MonthYear:     c.Query("month_year"),
        Search:        c.Query("search"),
        Page:          ParseInt(c.Query("page"), 1),
        Limit:         ParseInt(c.Query("limit"), 20),
    }

    payments, total, err := h.tenantPaymentService.GetPaymentStatus(c.Request.Context(), params)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse(err))
        return
    }

    c.JSON(http.StatusOK, PaginatedResponse(payments, total, params.Page, params.Limit))
}

// GET /api/v1/owners/me/documents/search
func (h *OwnerPortalHandler) SearchDocuments(c *gin.Context) {
    ownerID := h.getOwnerIDFromContext(c)
    params := &DocumentSearchParams{
        OwnerID:      ownerID,
        Query:        c.Query("q"),
        DocumentType: c.Query("type"),
        PropertyID:   c.Query("property_id"),
        DateFrom:     c.Query("date_from"),
        DateTo:       c.Query("date_to"),
        Page:         ParseInt(c.Query("page"), 1),
        Limit:        ParseInt(c.Query("limit"), 20),
    }

    documents, total, err := h.legalDocumentService.SearchDocuments(c.Request.Context(), params)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse(err))
        return
    }

    c.JSON(http.StatusOK, PaginatedResponse(documents, total, params.Page, params.Limit))
}

// POST /api/v1/owners/me/documents/upload
func (h *OwnerPortalHandler) UploadDocument(c *gin.Context) {
    ownerID := h.getOwnerIDFromContext(c)

    file, header, err := c.Request.FormFile("file")
    if err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse(err))
        return
    }
    defer file.Close()

    uploadParams := &DocumentUploadParams{
        OwnerID:      ownerID,
        PropertyID:   c.PostForm("property_id"),
        DocumentType: c.PostForm("document_type"),
        Title:        c.PostForm("title"),
        File:         file,
        FileName:     header.Filename,
        FileSize:     header.Size,
    }

    document, err := h.legalDocumentService.UploadDocument(c.Request.Context(), uploadParams)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse(err))
        return
    }

    c.JSON(http.StatusCreated, SuccessResponse(document))
}

// POST /api/v1/owners/me/messages/send
func (h *OwnerPortalHandler) SendMessage(c *gin.Context) {
    ownerID := h.getOwnerIDFromContext(c)

    var req SendMessageRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse(err))
        return
    }

    messageParams := &SendMessageParams{
        OwnerID:        ownerID,
        Topic:          req.Topic,
        MessageText:    req.Message,
        DeliveryMethod: req.Method, // 'email', 'whatsapp'
        Attachments:    req.Attachments,
    }

    message, err := h.communicationService.SendMessage(c.Request.Context(), messageParams)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse(err))
        return
    }

    c.JSON(http.StatusCreated, SuccessResponse(message))
}
```

#### Frontend Tasks

**1.1 Create Portal Composables**

```typescript
// src/features/owners/composables/useOwnerPortal.ts
import { ref, computed, onMounted } from 'vue'
import { ownerPortalService } from '@/services/ownerPortalService'
import type { HomeData, QuickAction } from '@/types/ownerPortal'

export function useOwnerPortal() {
  const homeData = ref<HomeData | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  const quickActions = computed(() => homeData.value?.quick_actions || [])
  const financialSnapshot = computed(() => homeData.value?.financial_snapshot)
  const activityTimeline = computed(() => homeData.value?.activity_timeline || [])
  const notifications = computed(() => homeData.value?.notifications || [])

  const loadHomeData = async () => {
    loading.value = true
    error.value = null
    try {
      homeData.value = await ownerPortalService.getHomeData()
    } catch (err: any) {
      error.value = err.message || 'Failed to load home data'
    } finally {
      loading.value = false
    }
  }

  onMounted(() => {
    loadHomeData()
  })

  return {
    homeData,
    loading,
    error,
    quickActions,
    financialSnapshot,
    activityTimeline,
    notifications,
    refreshData: loadHomeData
  }
}
```

**1.2 Create Portal Service**

```typescript
// src/services/ownerPortalService.ts
import { apiClient } from '@/services/apiClient'
import type { HomeData, TenantPayment, Document, Message } from '@/types/ownerPortal'

class OwnerPortalService {
  async getHomeData(): Promise<HomeData> {
    const response = await apiClient.get('/owners/me/home')
    return response.data.data
  }

  async getTenantPayments(params?: {
    status?: string
    property_id?: string
    search?: string
    page?: number
    limit?: number
  }): Promise<{ payments: TenantPayment[]; total: number }> {
    const response = await apiClient.get('/owners/me/tenants/payments', { params })
    return {
      payments: response.data.data,
      total: response.data.meta.total
    }
  }

  async searchDocuments(params: {
    q?: string
    type?: string
    property_id?: string
    page?: number
    limit?: number
  }): Promise<{ documents: Document[]; total: number }> {
    const response = await apiClient.get('/owners/me/documents/search', { params })
    return {
      documents: response.data.data,
      total: response.data.meta.total
    }
  }

  async uploadDocument(formData: FormData): Promise<Document> {
    const response = await apiClient.post('/owners/me/documents/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
    return response.data.data
  }

  async sendMessage(params: {
    topic: string
    message: string
    method: 'email' | 'whatsapp'
    attachments?: string[]
  }): Promise<Message> {
    const response = await apiClient.post('/owners/me/messages/send', params)
    return response.data.data
  }
}

export const ownerPortalService = new OwnerPortalService()
```

**1.3 Define TypeScript Types**

```typescript
// src/types/ownerPortal.ts
export interface HomeData {
  quick_actions: QuickAction[]
  financial_snapshot: FinancialSnapshot
  activity_timeline: ActivityItem[]
  notifications: Notification[]
}

export interface QuickAction {
  id: string
  title: string
  description: string
  icon: string
  route: string
  priority: 'high' | 'medium' | 'low'
  badge?: number
}

export interface FinancialSnapshot {
  total_properties: number
  rent_collected_this_month: number
  expenses_this_month: number
  commission_this_month: number
  net_payment: number
  outstanding_balance: number
  payment_wave: 1 | 2
  next_payment_date: string
}

export interface ActivityItem {
  id: string
  type: 'payment' | 'maintenance' | 'document' | 'tax' | 'communication'
  description: string
  timestamp: string
  related_entity?: {
    type: string
    id: string
    name: string
  }
}

export interface TenantPayment {
  id: string
  tenant_name: string
  property_address: string
  month_year: string
  rent_amount: number
  payment_status: 'paid' | 'pending' | 'overdue'
  payment_date?: string
  days_overdue: number
  payment_method?: string
}

export interface Document {
  id: string
  title: string
  document_type: 'agreement' | 'lease' | 'court_deed' | 'ruling' | 'tax' | 'inspection'
  property_name?: string
  file_url: string
  file_size: number
  uploaded_at: string
  thumbnail_url?: string
}

export interface Message {
  id: string
  sender_type: 'owner' | 'agency'
  sender_name: string
  message_text: string
  topic?: string
  delivery_method?: 'email' | 'whatsapp'
  created_at: string
  read_at?: string
  attachments?: string[]
}
```

---

### Phase 2: Core Views (Weeks 3-5)

#### Week 3: Home & Financial Views

**2.1 Create Owner Home View (Alternative 2)**

```vue
<!-- src/features/owners/views/portal/OwnerHomeView.vue -->
<template>
  <div class="owner-home min-h-screen bg-gray-50 pb-24">
    <!-- Welcome Banner -->
    <div class="bg-gradient-to-r from-primary-600 to-primary-700 text-white p-6">
      <h1 class="text-2xl font-bold">{{ $t('owner.portal.welcome', { name: ownerName }) }}</h1>
      <p class="text-primary-100 mt-1">{{ currentDate }}</p>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="p-6 flex justify-center">
      <LoadingSpinner />
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="p-6">
      <ErrorAlert :message="error" @retry="refreshData" />
    </div>

    <!-- Content -->
    <div v-else class="p-4 space-y-4">
      <!-- Smart Quick Actions -->
      <QuickActionsGrid :actions="quickActions" />

      <!-- Financial Snapshot Card -->
      <FinancialSnapshotCard :snapshot="financialSnapshot" />

      <!-- Activity Timeline -->
      <ActivityTimeline :activities="activityTimeline" :limit="5" />

      <!-- Notifications -->
      <NotificationList :notifications="notifications" />
    </div>

    <!-- Bottom Navigation (Mobile) -->
    <BottomNavigation />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useOwnerPortal } from '@/features/owners/composables/useOwnerPortal'
import QuickActionsGrid from '@/features/owners/components/portal/QuickActionsGrid.vue'
import FinancialSnapshotCard from '@/features/owners/components/portal/FinancialSnapshotCard.vue'
import ActivityTimeline from '@/features/owners/components/portal/ActivityTimeline.vue'
import NotificationList from '@/features/owners/components/portal/NotificationList.vue'
import BottomNavigation from '@/features/owners/components/portal/BottomNavigation.vue'

const { t } = useI18n()
const authStore = useAuthStore()
const {
  loading,
  error,
  quickActions,
  financialSnapshot,
  activityTimeline,
  notifications,
  refreshData
} = useOwnerPortal()

const ownerName = computed(() => authStore.user?.firstName || 'Owner')
const currentDate = computed(() => new Date().toLocaleDateString('en-US', {
  weekday: 'long',
  month: 'long',
  day: 'numeric',
  year: 'numeric'
}))
</script>
```

**2.2 Create Financial Snapshot Component**

```vue
<!-- src/features/owners/components/portal/FinancialSnapshotCard.vue -->
<template>
  <div class="card bg-white rounded-lg shadow-md p-6">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-lg font-semibold text-gray-900">{{ $t('owner.portal.financialSnapshot') }}</h2>
      <router-link :to="{ name: 'owner-finances' }" class="text-primary-600 text-sm">
        {{ $t('common.viewAll') }} →
      </router-link>
    </div>

    <!-- Key Metrics Grid -->
    <div class="grid grid-cols-2 gap-4 mb-4">
      <MetricCard
        :label="$t('owner.financial.rentCollected')"
        :value="formatCurrency(snapshot.rent_collected_this_month)"
        :trend="calculateTrend('rent')"
        icon="💰"
      />
      <MetricCard
        :label="$t('owner.financial.netPayment')"
        :value="formatCurrency(snapshot.net_payment)"
        icon="💵"
        :highlight="true"
      />
      <MetricCard
        :label="$t('owner.financial.expenses')"
        :value="formatCurrency(snapshot.expenses_this_month)"
        icon="📊"
      />
      <MetricCard
        :label="$t('owner.financial.outstanding')"
        :value="formatCurrency(snapshot.outstanding_balance)"
        :status="snapshot.outstanding_balance > 0 ? 'warning' : 'success'"
        icon="⚠️"
      />
    </div>

    <!-- Payment Wave Badge -->
    <div class="flex items-center justify-between pt-4 border-t border-gray-200">
      <div>
        <span class="text-sm text-gray-600">{{ $t('owner.financial.paymentWave') }}</span>
        <span class="ml-2 px-3 py-1 text-sm font-medium rounded-full"
              :class="snapshot.payment_wave === 1 ? 'bg-blue-100 text-blue-800' : 'bg-purple-100 text-purple-800'">
          {{ $t(snapshot.payment_wave === 1 ? 'owner.financial.wave1' : 'owner.financial.wave2') }}
        </span>
      </div>
      <div class="text-right">
        <p class="text-sm text-gray-600">{{ $t('owner.financial.nextPayment') }}</p>
        <p class="text-sm font-semibold text-gray-900">{{ formatDate(snapshot.next_payment_date) }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { FinancialSnapshot } from '@/types/ownerPortal'
import MetricCard from './MetricCard.vue'

const props = defineProps<{
  snapshot: FinancialSnapshot
}>()

const formatCurrency = (amount: number): string => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: 'XOF',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

const formatDate = (dateString: string): string => {
  return new Date(dateString).toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric'
  })
}

const calculateTrend = (metric: string): number => {
  // TODO: Implement trend calculation based on historical data
  return 5.2 // Example: 5.2% increase
}
</script>
```

---

### Phase 3: Secondary Features (Weeks 6-7)

#### Week 6: Document Management & Communication

**3.1 Document Center View**

**3.2 Communication View**

#### Week 7: Property Views & Maintenance

**3.3 Property Cards & Detail Modal**

**3.4 Maintenance Overview**

---

### Phase 4: Polish & Testing (Week 8)

#### Performance Optimization
- Code splitting
- Lazy loading
- Image optimization
- API response caching

#### Testing
- Unit tests for composables
- Component tests with Vitest
- E2E tests with Playwright
- Accessibility testing

#### Documentation
- API documentation
- Component storybook
- User guide
- Developer docs

---

## Deployment Checklist

### Backend
- [ ] Database migrations applied
- [ ] API endpoints tested
- [ ] Performance benchmarked
- [ ] Error logging configured
- [ ] Rate limiting implemented
- [ ] Security audit passed

### Frontend
- [ ] Production build tested
- [ ] Bundle size optimized (<500KB gzipped)
- [ ] Browser compatibility verified (Chrome, Firefox, Safari, Edge)
- [ ] Mobile responsiveness tested (iOS, Android)
- [ ] Accessibility audit passed (WCAG 2.1 AA)
- [ ] i18n translations complete (EN/FR)

### Infrastructure
- [ ] CDN configured for static assets
- [ ] SSL certificates valid
- [ ] Monitoring dashboards created
- [ ] Backup procedures tested
- [ ] Rollback plan documented

---

## Support & Troubleshooting

### Common Issues

**Issue 1: Tenant payment data not showing**
- Check backend service is populating `tenant_payment_status` table
- Verify owner has properties with active tenants
- Check API response in browser dev tools

**Issue 2: Documents not uploading**
- Verify file size limits (max 10MB)
- Check file type allowed (PDF, images)
- Verify S3/storage permissions
- Check backend error logs

**Issue 3: Real-time updates not working**
- Verify WebSocket connection
- Check NATS JetStream configuration
- Verify frontend event listener registered

---

**For detailed code examples, refer to existing components in:**
- `src/features/renters/` - Similar portal structure
- `src/features/financial/` - Financial components
- `src/features/properties/` - Property components

**Questions?** Contact the Development Team.
