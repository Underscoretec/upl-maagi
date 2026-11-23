# Platform Admin Dashboard - Self-Registration Implementation Plan

**Date:** September 30, 2025
**Version:** 2.0
**Estimated Duration:** 12 weeks
**Priority:** CRITICAL
**Context:** Complete implementation of self-registration workflows and lifecycle management

---

## Executive Summary

This plan builds upon the existing tenant operations infrastructure (Phases 1-2) and adds:
1. **Self-Registration Approval Workflow** (4 weeks)
2. **Lifecycle Management** (3 weeks)
3. **Security & Compliance** (3 weeks)
4. **Optimization & Production Launch** (2 weeks)

**Current State:** Express tenant creation working, health monitoring functional
**Target State:** Complete lifecycle management with self-registration approval workflow

---

## Prerequisites & Dependencies

### **Completed (Phases 1-2)**
✅ TenantOperationsCenterView.vue with real-time metrics
✅ ExpressTenantCreationModal.vue with 3-step wizard
✅ TenantHealthDashboard.vue with alerts
✅ Basic bulk operations
✅ Template system

### **Required Before Starting**
- [ ] Backend team availability for API development
- [ ] Database migration strategy approved
- [ ] Background job system selected (NATS JetStream recommended)
- [ ] Email notification service configured
- [ ] Document storage solution (S3/MinIO) provisioned
- [ ] Auto-verification service API keys (business registry, tax validation)

---

## Phase 3A: Self-Registration Foundation (4 weeks)

### **Week 1-2: Backend Infrastructure**

#### **Database Migrations**
```sql
-- Migration 1: Registration Requests
CREATE TABLE tenant_registration_requests (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  organization_name VARCHAR(255) NOT NULL,
  contact_email VARCHAR(255) NOT NULL,
  contact_phone VARCHAR(50),
  business_type VARCHAR(50), -- 'agency', 'owner', 'property-manager'
  requested_plan VARCHAR(50) DEFAULT 'starter',
  requested_users INTEGER DEFAULT 10,

  -- Address
  address_line1 VARCHAR(255),
  address_line2 VARCHAR(255),
  city VARCHAR(100),
  state VARCHAR(50),
  postal_code VARCHAR(20),
  country VARCHAR(2) DEFAULT 'US',

  -- Verification
  verification_status VARCHAR(50) DEFAULT 'pending', -- 'pending', 'verified', 'rejected', 'info_requested'
  auto_verification_score INTEGER, -- 0-100
  verification_details JSONB,

  -- Documents
  documents JSONB DEFAULT '[]'::jsonb,

  -- Review
  reviewed_by UUID REFERENCES users(id),
  review_date TIMESTAMP,
  review_notes TEXT,
  rejection_reason TEXT,

  -- Provisioning
  provisioning_status VARCHAR(50), -- 'queued', 'provisioning', 'completed', 'failed'
  tenant_id UUID REFERENCES tenants(id),
  provisioning_started_at TIMESTAMP,
  provisioning_completed_at TIMESTAMP,
  provisioning_error TEXT,

  -- Metadata
  ip_address INET,
  user_agent TEXT,
  referral_source VARCHAR(255),

  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_registration_status ON tenant_registration_requests(verification_status);
CREATE INDEX idx_registration_email ON tenant_registration_requests(contact_email);
CREATE INDEX idx_registration_created ON tenant_registration_requests(created_at DESC);

-- Migration 2: Auto-Approval Configuration
CREATE TABLE registration_auto_approval_config (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  enabled BOOLEAN DEFAULT true,
  min_score_threshold INTEGER DEFAULT 90,

  -- Weights
  email_verification_weight INTEGER DEFAULT 20,
  business_registration_weight INTEGER DEFAULT 30,
  tax_id_weight INTEGER DEFAULT 25,
  address_verification_weight INTEGER DEFAULT 15,
  fraud_check_weight INTEGER DEFAULT 10,

  -- Required checks
  require_email_verification BOOLEAN DEFAULT true,
  require_business_registration BOOLEAN DEFAULT true,
  require_tax_id BOOLEAN DEFAULT false,
  require_no_fraud_indicators BOOLEAN DEFAULT true,
  min_domain_age_months INTEGER DEFAULT 12,

  -- Plan-specific thresholds
  starter_min_score INTEGER DEFAULT 85,
  pro_min_score INTEGER DEFAULT 90,
  enterprise_requires_manual BOOLEAN DEFAULT true,

  -- Safety limits
  max_auto_approvals_per_day INTEGER DEFAULT 10,

  updated_at TIMESTAMP DEFAULT NOW(),
  updated_by UUID REFERENCES users(id)
);

-- Insert default configuration
INSERT INTO registration_auto_approval_config (id)
VALUES ('00000000-0000-0000-0000-000000000001');

-- Migration 3: Provisioning Jobs
CREATE TABLE tenant_provisioning_jobs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  registration_request_id UUID REFERENCES tenant_registration_requests(id),
  tenant_id UUID REFERENCES tenants(id),

  status VARCHAR(50) DEFAULT 'queued', -- 'queued', 'running', 'completed', 'failed', 'cancelled'
  current_step VARCHAR(100),
  total_steps INTEGER DEFAULT 7,
  completed_steps INTEGER DEFAULT 0,

  steps JSONB DEFAULT '[]'::jsonb,
  logs JSONB DEFAULT '[]'::jsonb,
  error_details TEXT,

  started_at TIMESTAMP,
  completed_at TIMESTAMP,
  failed_at TIMESTAMP,

  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_provisioning_status ON tenant_provisioning_jobs(status);
CREATE INDEX idx_provisioning_created ON tenant_provisioning_jobs(created_at DESC);
```

#### **Backend API Endpoints**
File: `internal/modules/admin/interfaces/http/registration_handler.go`

```go
// Registration Request Management
GET    /api/v1/admin/registration-requests
GET    /api/v1/admin/registration-requests/:id
POST   /api/v1/admin/registration-requests/:id/approve
POST   /api/v1/admin/registration-requests/:id/reject
POST   /api/v1/admin/registration-requests/:id/request-info
PUT    /api/v1/admin/registration-requests/:id/update-score

// Auto-Approval Configuration
GET    /api/v1/admin/registration/auto-approval-config
PUT    /api/v1/admin/registration/auto-approval-config

// Provisioning Status
GET    /api/v1/admin/provisioning-jobs
GET    /api/v1/admin/provisioning-jobs/:id
POST   /api/v1/admin/provisioning-jobs/:id/retry

// Document Management
POST   /api/v1/admin/registration-requests/:id/documents
GET    /api/v1/admin/registration-requests/:id/documents/:doc_id
DELETE /api/v1/admin/registration-requests/:id/documents/:doc_id
```

#### **Verification Service**
File: `internal/modules/admin/application/services/verification_service.go`

```go
type VerificationService struct {
    emailVerifier        EmailVerificationAPI
    businessRegistry     BusinessRegistryAPI
    taxValidator         TaxValidationAPI
    addressVerifier      AddressVerificationAPI
    fraudChecker         FraudCheckAPI
    config               *VerificationConfig
}

func (s *VerificationService) VerifyRegistration(
    ctx context.Context,
    request *RegistrationRequest,
) (*VerificationResult, error) {
    // Run all verification checks in parallel
    // Calculate weighted score
    // Return detailed results
}
```

**Deliverables:**
- [ ] **3A.1** Database migrations applied and tested
- [ ] **3A.2** Registration request CRUD API endpoints
- [ ] **3A.3** Verification service implementation
- [ ] **3A.4** Auto-approval configuration management
- [ ] **3A.5** Background job queue for provisioning

---

### **Week 3-4: Frontend Components**

#### **Registration Center View**
File: `src/features/admin/views/RegistrationCenterView.vue`

```vue
<template>
  <div class="registration-center">
    <!-- Quick Stats -->
    <RegistrationStatsCards
      :pending="stats.pending"
      :approved="stats.approved"
      :rejected="stats.rejected"
    />

    <!-- Filters & Search -->
    <RegistrationFilters
      v-model:status="filters.status"
      v-model:score="filters.minScore"
      v-model:search="filters.search"
      @filter="applyFilters"
    />

    <!-- Auto-Verified Queue (High Priority) -->
    <RegistrationQueue
      title="Auto-Verified (Ready for Approval)"
      :requests="autoVerifiedRequests"
      priority="high"
      @approve="handleApprove"
      @review="openReviewModal"
    />

    <!-- Manual Review Queue -->
    <RegistrationQueue
      title="Manual Review Required"
      :requests="manualReviewRequests"
      priority="medium"
      @review="openReviewModal"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRegistrationService } from '../composables/useRegistrationService'
import { useRegistrationFilters } from '../composables/useRegistrationFilters'

const {
  requests,
  stats,
  fetchRequests,
  approveRequest,
  rejectRequest,
  startRealTimeUpdates
} = useRegistrationService()

const {
  filters,
  autoVerifiedRequests,
  manualReviewRequests,
  applyFilters
} = useRegistrationFilters(requests)

onMounted(() => {
  fetchRequests()
  startRealTimeUpdates()
})
</script>
```

#### **Registration Review Modal**
File: `src/features/admin/components/RegistrationReviewModal.vue`

```vue
<template>
  <Modal :show="show" @close="$emit('close')" size="xl">
    <template #header>
      <div class="flex items-center justify-between">
        <h2>Registration Review: {{ request.organizationName }}</h2>
        <VerificationScoreBadge :score="request.verificationScore" />
      </div>
    </template>

    <!-- Tabs: Details, Verification, Documents -->
    <TabGroup>
      <TabList>
        <Tab>Applicant Details</Tab>
        <Tab>Verification Analysis</Tab>
        <Tab>Documents ({{ request.documents.length }})</Tab>
        <Tab>Notes</Tab>
      </TabList>

      <TabPanels>
        <TabPanel><ApplicantDetailsView :request="request" /></TabPanel>
        <TabPanel><VerificationAnalysis :verification="request.verification" /></TabPanel>
        <TabPanel><DocumentViewer :documents="request.documents" /></TabPanel>
        <TabPanel><ReviewNotesEditor v-model="notes" /></TabPanel>
      </TabPanels>
    </TabGroup>

    <template #footer>
      <div class="flex justify-between">
        <button @click="$emit('close')" class="btn-secondary">
          Back to Queue
        </button>
        <div class="space-x-3">
          <button @click="requestMoreInfo" class="btn-warning">
            Request More Info
          </button>
          <button @click="reject" class="btn-danger">
            Reject
          </button>
          <button @click="approve" class="btn-success">
            Approve & Provision
          </button>
        </div>
      </div>
    </template>
  </Modal>
</template>
```

#### **Provisioning Status Tracker**
File: `src/features/admin/components/ProvisioningStatusTracker.vue`

```vue
<template>
  <div class="provisioning-tracker">
    <div v-for="job in activeJobs" :key="job.id" class="job-card">
      <div class="job-header">
        <h3>{{ job.tenantName }}</h3>
        <ProgressBar :percentage="job.progress" />
      </div>

      <div class="job-steps">
        <ProvisioningStep
          v-for="(step, index) in job.steps"
          :key="index"
          :step="step"
          :status="getStepStatus(job, index)"
        />
      </div>

      <div v-if="job.status === 'failed'" class="error-banner">
        <ExclamationTriangleIcon />
        <span>{{ job.error }}</span>
        <button @click="retryProvisioning(job.id)">Retry</button>
      </div>
    </div>
  </div>
</template>
```

**Deliverables:**
- [ ] **3A.6** RegistrationCenterView.vue with queue interface
- [ ] **3A.7** RegistrationReviewModal.vue with tabs
- [ ] **3A.8** Verification analysis display components
- [ ] **3A.9** Document viewer with download/preview
- [ ] **3A.10** Provisioning status tracker
- [ ] **3A.11** Auto-approval configuration UI

#### **Composables & Services**
File: `src/features/admin/composables/useRegistrationService.ts`

```typescript
export function useRegistrationService() {
  const requests = ref<RegistrationRequest[]>([])
  const stats = ref<RegistrationStats>({
    pending: 0,
    approved: 0,
    rejected: 0,
    avgReviewTime: 0,
    autoApprovalRate: 0
  })

  const fetchRequests = async (filters?: RegistrationFilters) => {
    const response = await registrationApi.getRequests(filters)
    requests.value = response.data
    stats.value = response.stats
  }

  const approveRequest = async (requestId: string, notes?: string) => {
    await registrationApi.approve(requestId, { notes })
    await fetchRequests() // Refresh

    // Show success notification
    notify.success('Registration approved. Provisioning started.')
  }

  const startRealTimeUpdates = () => {
    // WebSocket or polling for live updates
    const interval = setInterval(() => {
      fetchRequests()
    }, 10000) // 10 seconds

    onUnmounted(() => clearInterval(interval))
  }

  return {
    requests,
    stats,
    fetchRequests,
    approveRequest,
    rejectRequest,
    startRealTimeUpdates
  }
}
```

**Deliverables:**
- [ ] **3A.12** useRegistrationService composable
- [ ] **3A.13** useVerificationAnalysis composable
- [ ] **3A.14** useProvisioningStatus composable
- [ ] **3A.15** Registration API service

---

### **Testing (Week 4)**

#### **Unit Tests**
```typescript
// src/features/admin/composables/__tests__/useRegistrationService.spec.ts
describe('useRegistrationService', () => {
  it('should fetch registration requests with filters', async () => {
    const { fetchRequests, requests } = useRegistrationService()
    await fetchRequests({ status: 'pending' })

    expect(requests.value.length).toBeGreaterThan(0)
    expect(requests.value.every(r => r.status === 'pending')).toBe(true)
  })

  it('should approve registration and start provisioning', async () => {
    const { approveRequest } = useRegistrationService()
    const result = await approveRequest('test-id', 'Looks good')

    expect(result.status).toBe('approved')
    expect(result.provisioningJobId).toBeDefined()
  })
})
```

#### **Integration Tests**
```typescript
// tests/integration/registration-approval.spec.ts
describe('Registration Approval Workflow', () => {
  it('should complete end-to-end approval process', async () => {
    // 1. Submit registration (simulate user flow)
    const registration = await submitRegistration({
      organizationName: 'Test Agency',
      contactEmail: 'test@example.com',
      requestedPlan: 'pro'
    })

    // 2. Verify auto-verification scoring
    const request = await getRegistrationRequest(registration.id)
    expect(request.verificationScore).toBeGreaterThan(0)

    // 3. Admin approves
    await approveRegistration(request.id)

    // 4. Wait for provisioning
    const tenant = await waitForProvisioning(request.tenantId)
    expect(tenant.status).toBe('active')

    // 5. Verify welcome email sent
    expect(mockEmailService).toHaveBeenCalledWith(
      expect.objectContaining({
        to: 'test@example.com',
        template: 'tenant-welcome'
      })
    )
  })
})
```

#### **E2E Tests (Playwright)**
File: `tests/e2e/admin/registration-workflow.spec.ts`

```typescript
test('Platform Admin approves high-confidence registration', async ({ page }) => {
  // Login as Platform Admin
  await loginAs(page, 'admin@maagi-demo.com')

  // Navigate to Registration Center
  await page.goto('/admin/registrations')

  // Verify pending count
  const pendingBadge = page.locator('[data-testid="pending-count"]')
  await expect(pendingBadge).toContainText(/\d+/)

  // Click first auto-verified request
  const firstRequest = page.locator('[data-testid="auto-verified-request"]').first()
  await firstRequest.locator('button:has-text("Review Details")').click()

  // Review modal should open
  await expect(page.locator('[data-testid="review-modal"]')).toBeVisible()

  // Verify verification score
  const score = page.locator('[data-testid="verification-score"]')
  await expect(score).toContainText(/\d+%/)

  // Approve registration
  await page.locator('button:has-text("Approve & Provision")').click()

  // Confirm approval
  await page.locator('button:has-text("Confirm")').click()

  // Wait for success notification
  await expect(page.locator('.notification-success')).toBeVisible()
  await expect(page.locator('.notification-success')).toContainText('approved')

  // Verify provisioning started
  const provisioningTracker = page.locator('[data-testid="provisioning-tracker"]')
  await expect(provisioningTracker).toBeVisible()
})
```

**Test Deliverables:**
- [ ] **T3A.1** Unit tests for all composables (>95% coverage)
- [ ] **T3A.2** Integration tests for approval workflow
- [ ] **T3A.3** E2E tests for registration center
- [ ] **T3A.4** Performance tests for bulk approvals
- [ ] **T3A.5** Security tests for verification bypass attempts

---

### **Phase 3A Success Criteria**
```
✅ Platform Admin can view registration queue
✅ Registrations auto-scored with >90% accuracy
✅ Manual approval completes in <2 minutes
✅ Auto-approval processes <30 seconds
✅ Provisioning completes in <5 minutes
✅ All stakeholders receive email notifications
✅ Test coverage >95% for new code
✅ No breaking changes to existing functionality
```

---

## Phase 3B: Lifecycle Management (3 weeks)

### **Week 5: Onboarding Status Tracking**

#### **Database Schema**
```sql
CREATE TABLE tenant_onboarding_status (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID REFERENCES tenants(id) UNIQUE,

  stage VARCHAR(50) DEFAULT 'setup', -- 'setup', 'configuration', 'training', 'active'
  completion_percentage INTEGER DEFAULT 0,

  -- Checklist
  admin_logged_in BOOLEAN DEFAULT false,
  admin_logged_in_at TIMESTAMP,

  dashboard_tour_started BOOLEAN DEFAULT false,
  dashboard_tour_completed BOOLEAN DEFAULT false,

  first_property_added BOOLEAN DEFAULT false,
  first_property_added_at TIMESTAMP,

  team_members_invited BOOLEAN DEFAULT false,
  team_members_invited_at TIMESTAMP,
  team_members_count INTEGER DEFAULT 0,

  payment_method_added BOOLEAN DEFAULT false,
  payment_method_added_at TIMESTAMP,

  subscription_activated BOOLEAN DEFAULT false,
  subscription_activated_at TIMESTAMP,

  -- Blockers
  blockers JSONB DEFAULT '[]'::jsonb,

  -- Reminders
  last_reminder_sent_at TIMESTAMP,
  reminder_count INTEGER DEFAULT 0,

  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_onboarding_tenant ON tenant_onboarding_status(tenant_id);
CREATE INDEX idx_onboarding_stage ON tenant_onboarding_status(stage);
```

#### **Onboarding Progress Component**
File: `src/features/admin/components/OnboardingProgressTracker.vue`

```vue
<template>
  <div class="onboarding-progress">
    <div class="progress-header">
      <h3>{{ tenant.name }}</h3>
      <ProgressCircle :percentage="onboarding.completionPercentage" />
    </div>

    <div class="checklist">
      <ChecklistItem
        :completed="onboarding.adminLoggedIn"
        :timestamp="onboarding.adminLoggedInAt"
        label="Admin first login"
      />
      <ChecklistItem
        :completed="onboarding.dashboardTourCompleted"
        label="Dashboard tour completed"
      />
      <ChecklistItem
        :completed="onboarding.firstPropertyAdded"
        :timestamp="onboarding.firstPropertyAddedAt"
        label="First property added"
      />
      <!-- More checklist items -->
    </div>

    <div v-if="!onboarding.isComplete" class="actions">
      <button @click="sendReminder" class="btn-secondary">
        📧 Send Reminder Email
      </button>
      <button @click="scheduleCall" class="btn-primary">
        📞 Schedule Onboarding Call
      </button>
    </div>
  </div>
</template>
```

**Deliverables:**
- [ ] **3B.1** Onboarding status tracking schema
- [ ] **3B.2** Onboarding progress API endpoints
- [ ] **3B.3** OnboardingProgressTracker component
- [ ] **3B.4** Automated reminder system
- [ ] **3B.5** Onboarding completion analytics

---

### **Week 6-7: Offboarding Workflow**

#### **Database Schema**
```sql
CREATE TABLE tenant_offboarding_workflows (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID REFERENCES tenants(id),

  offboarding_type VARCHAR(50) NOT NULL, -- 'soft', 'hard', 'migration'

  scheduled_date TIMESTAMP NOT NULL,
  scheduled_time TIME,
  timezone VARCHAR(50) DEFAULT 'UTC',

  -- Checklist
  checklist JSONB DEFAULT '{
    "user_notifications_sent": false,
    "data_export_completed": false,
    "final_invoice_generated": false,
    "access_suspended": false,
    "data_archived": false,
    "compliance_report_generated": false
  }'::jsonb,

  -- Data Export
  data_export_status VARCHAR(50), -- 'pending', 'in-progress', 'completed', 'failed'
  data_export_size_bytes BIGINT,
  data_export_url TEXT,
  data_export_expires_at TIMESTAMP,

  -- Notifications
  user_notifications_sent BOOLEAN DEFAULT false,
  users_notified_count INTEGER DEFAULT 0,

  -- Financial
  final_invoice_amount DECIMAL(10, 2),
  final_invoice_paid BOOLEAN DEFAULT false,

  -- Status
  status VARCHAR(50) DEFAULT 'scheduled', -- 'scheduled', 'in-progress', 'completed', 'cancelled'

  -- Audit
  initiated_by UUID REFERENCES users(id),
  reason TEXT,
  notes TEXT,

  started_at TIMESTAMP,
  completed_at TIMESTAMP,
  cancelled_at TIMESTAMP,

  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_offboarding_tenant ON tenant_offboarding_workflows(tenant_id);
CREATE INDEX idx_offboarding_status ON tenant_offboarding_workflows(status);
CREATE INDEX idx_offboarding_scheduled ON tenant_offboarding_workflows(scheduled_date);
```

#### **Offboarding Wizard Component**
File: `src/features/admin/components/OffboardingWizard.vue`

```vue
<template>
  <Modal :show="show" @close="$emit('close')" size="2xl">
    <template #header>
      <h2>🚪 Tenant Offboarding: {{ tenant.name }}</h2>
    </template>

    <Steps :current="currentStep" :steps="steps" />

    <!-- Step 1: Pre-Offboarding Checklist -->
    <div v-if="currentStep === 0">
      <PreOffboardingChecklist
        :tenant="tenant"
        v-model:checklist="checklist"
      />
    </div>

    <!-- Step 2: Offboarding Type Selection -->
    <div v-if="currentStep === 1">
      <OffboardingTypeSelector
        v-model="offboardingType"
        :tenant="tenant"
      />
    </div>

    <!-- Step 3: Schedule & Notifications -->
    <div v-if="currentStep === 2">
      <OffboardingSchedule
        v-model:date="scheduledDate"
        v-model:notifications="notifications"
      />
    </div>

    <!-- Step 4: Review & Confirm -->
    <div v-if="currentStep === 3">
      <OffboardingReview
        :tenant="tenant"
        :type="offboardingType"
        :scheduled-date="scheduledDate"
        :checklist="checklist"
      />
    </div>

    <template #footer>
      <div class="flex justify-between">
        <button @click="previousStep" v-if="currentStep > 0">
          Back
        </button>
        <button @click="nextStep" v-if="currentStep < steps.length - 1">
          Next
        </button>
        <button @click="initiateOffboarding" v-if="currentStep === steps.length - 1">
          Initiate Offboarding
        </button>
      </div>
    </template>
  </Modal>
</template>
```

**Deliverables:**
- [ ] **3B.6** Offboarding workflow schema
- [ ] **3B.7** OffboardingWizard.vue with 4-step process
- [ ] **3B.8** Data export automation service
- [ ] **3B.9** User notification templates
- [ ] **3B.10** Offboarding Center view
- [ ] **3B.11** Scheduled offboarding execution system

---

## Phase 3C: Security & Compliance (3 weeks)

### **Week 8-9: Custom Role Monitoring**

#### **Custom Role Security Dashboard**
File: `src/features/admin/views/CustomRoleSecurityView.vue`

```vue
<template>
  <div class="security-dashboard">
    <SecurityOverviewCards
      :total-custom-roles="stats.totalCustomRoles"
      :high-risk-roles="stats.highRiskRoles"
      :tenants-with-custom-roles="stats.tenantsWithCustomRoles"
    />

    <div class="risk-alerts">
      <AlertBanner
        v-for="alert in highRiskAlerts"
        :key="alert.id"
        :severity="alert.severity"
        :message="alert.message"
        @acknowledge="acknowledgeAlert(alert.id)"
      />
    </div>

    <CustomRolesList
      :roles="customRoles"
      @view-details="viewRoleDetails"
      @flag-role="flagRole"
    />
  </div>
</template>
```

**Deliverables:**
- [ ] **3C.1** Custom role monitoring API endpoints
- [ ] **3C.2** Risk scoring algorithm
- [ ] **3C.3** CustomRoleSecurityView.vue
- [ ] **3C.4** Permission analysis dashboard
- [ ] **3C.5** Automated security alerts

---

### **Week 10: Compliance Dashboard**

**Deliverables:**
- [ ] **3C.6** Compliance tracking schema
- [ ] **3C.7** Compliance report generation
- [ ] **3C.8** GDPR/data protection workflows
- [ ] **3C.9** Audit trail viewer
- [ ] **3C.10** Compliance export functionality

---

## Phase 4: Optimization & Launch (2 weeks)

### **Week 11: Performance & Accessibility**

**Deliverables:**
- [ ] **4.1** Frontend bundle optimization (<500KB gzipped)
- [ ] **4.2** API response time optimization (<200ms)
- [ ] **4.3** WCAG 2.1 AA compliance validation
- [ ] **4.4** Mobile responsiveness testing
- [ ] **4.5** Cross-browser compatibility

### **Week 12: Documentation & Launch**

**Deliverables:**
- [ ] **4.6** Platform Admin user guide
- [ ] **4.7** API documentation (Swagger/OpenAPI)
- [ ] **4.8** Video training materials
- [ ] **4.9** Production deployment checklist
- [ ] **4.10** Monitoring and alerting setup

---

## Testing Summary

### **Test Coverage Requirements**
- Unit Tests: >95% coverage for all new code
- Integration Tests: All critical workflows
- E2E Tests: Complete user journeys for each role
- Performance Tests: Load testing with 1000+ concurrent requests
- Security Tests: Penetration testing, OWASP compliance

### **Test Automation**
- CI/CD pipeline with automated test execution
- Playwright E2E tests on every PR
- Performance regression testing
- Accessibility audits in CI

---

## Risk Mitigation

### **High-Risk Items**
1. **Asynchronous Provisioning Complexity**
   - Mitigation: Thorough testing, retry mechanisms, detailed logging

2. **Auto-Verification Accuracy**
   - Mitigation: Manual override always available, confidence thresholds

3. **Data Export Security**
   - Mitigation: Encrypted exports, time-limited download URLs

4. **Performance Under Load**
   - Mitigation: Load testing, caching strategy, database optimization

---

## Success Metrics

### **Functional Requirements**
- ✅ 100% of registration requests processable within 24 hours
- ✅ Auto-approval accuracy >95%
- ✅ Provisioning completion rate >99%
- ✅ Zero data loss in offboarding

### **Performance Requirements**
- ✅ Dashboard load time <2 seconds
- ✅ Approval action response <500ms
- ✅ Provisioning completion <5 minutes
- ✅ Support 1000+ concurrent admin users

### **Quality Requirements**
- ✅ Test coverage >95%
- ✅ WCAG 2.1 AA compliance
- ✅ Zero critical security vulnerabilities
- ✅ User satisfaction >4.5/5

---

## Deployment Strategy

### **Staged Rollout**
1. **Week 12:** Deploy to staging environment
2. **Week 12:** User acceptance testing with 3-5 Platform Admins
3. **Week 13:** Soft launch to 10% of traffic
4. **Week 13:** Monitor metrics, fix issues
5. **Week 14:** Full production rollout

### **Rollback Plan**
- Feature flags for all new functionality
- Database migrations reversible
- Previous version available for instant rollback

---

## Conclusion

This 12-week implementation plan delivers a complete self-registration and lifecycle management system for Platform Administrators. By following this structured approach with clear deliverables and success criteria at each phase, the MAAGI platform will have production-ready tenant management capabilities.

**Next Steps:**
1. Obtain stakeholder approval
2. Allocate development resources
3. Set up project tracking (Jira/Linear)
4. Schedule kickoff meeting
5. Begin Phase 3A Week 1 (Backend Infrastructure)
