# Dashboard Personalization Implementation Plan

## Overview
Implement personalized first-time dashboard experience based on user's onboarding choices (team size, migration status). The dashboard should intelligently guide users through their next steps based on their specific scenario.

## Related Proposal
Reference: `docs/proposals/agency-onboarding/13-AGENCY_ONBOARDING_FINAL_V2.md`
- Step 4: Dashboard with Personalized Onboarding
- Scenario A: Has Team (Most Common)
- Scenario B: Solo + Starting Fresh

---

## Feature Requirements

### 1. Dashboard Personalization States

#### State A: Team-First Workflow (Most Common)
**Trigger**: User indicated team size "2-10" or "10+" during setup

**Display Elements**:
- Welcome banner with user's first name
- Primary CTA: "Invite Team Members"
- Recommended workflow section (numbered steps)
- Dashboard stats showing empty state
- Secondary options for data import/manual entry

**User Journey**:
```
1. Complete wizard setup
2. Land on dashboard → See team-first guidance
3. Click "Invite Team Members" → Opens team invitation modal
4. After inviting → Dashboard updates to show "Import Data" as next step
5. Complete setup → Dashboard shows success state
```

#### State B: Solo Workflow
**Trigger**: User indicated team size "just me"

**Display Elements**:
- Welcome banner
- Quick start guide (3 steps: Add Owner → Add Property → Create Lease)
- Each step as clickable card with icon
- "Growing? Invite team members anytime" secondary action
- Dashboard stats showing empty state

**User Journey**:
```
1. Complete wizard setup
2. Land on dashboard → See solo quick-start guide
3. Click "Add Your First Owner" → Navigate to owner creation
4. Return to dashboard → Progress indicator shows step 1 complete
5. Continue with properties and leases
```

#### State C: Migration-Focus
**Trigger**: User indicated "has migration data" during setup

**Display Elements**:
- Welcome banner
- Primary CTA: "Import Your Data" (prominent)
- Bulk import explainer
- Secondary: "Or add data manually"
- Team invitation as tertiary option

**User Journey**:
```
1. Complete wizard setup
2. Land on dashboard → See bulk import highlighted
3. Click "Import Your Data" → Opens bulk import modal
4. Complete import → Dashboard shows success state
5. Dashboard displays imported data summary
```

### 2. Onboarding Progress Tracking

**Data Model**:
```typescript
interface OnboardingProgress {
  userId: string
  tenantId: string
  completed: boolean
  currentStep: 'team_building' | 'data_import' | 'manual_entry' | 'complete'
  teamSize: 'solo' | '2-10' | '10+'
  hasMigrationData: boolean

  milestones: {
    teamInvited: boolean
    firstOwnerAdded: boolean
    firstPropertyAdded: boolean
    firstLeaseCreated: boolean
    dataImported: boolean
  }

  dismissedAt?: Date
  completedAt?: Date
  createdAt: Date
  updatedAt: Date
}
```

**API Endpoints**:
```typescript
// Get user's onboarding state
GET /api/v1/users/me/onboarding-progress
Response: OnboardingProgress

// Update onboarding milestone
PATCH /api/v1/users/me/onboarding-progress
Body: {
  milestone: 'teamInvited' | 'firstOwnerAdded' | 'dataImported',
  completed: true
}

// Dismiss onboarding guide (user wants to explore freely)
POST /api/v1/users/me/onboarding-progress/dismiss

// Mark onboarding as complete
POST /api/v1/users/me/onboarding-progress/complete
```

### 3. Dynamic Welcome Banner Component

**Component**: `OnboardingWelcomeBanner.vue`

**Props**:
```typescript
interface WelcomeBannerProps {
  userName: string
  workflow: 'team-first' | 'solo' | 'migration'
  progress: OnboardingProgress
}
```

**Variants**:

**Team-First**:
```vue
<div class="onboarding-banner">
  <h2>👋 Welcome, {{ userName }}! Here's your setup path:</h2>

  <div class="recommended-workflow">
    <h3>Recommended workflow for teams:</h3>

    <div class="step" :class="{ completed: progress.milestones.teamInvited }">
      <span class="step-number">1️⃣</span>
      <h4>Build Your Team First</h4>
      <button @click="openTeamInvitation" class="primary-cta">
        👥 Invite Team Members →
      </button>
      <p>Invite property managers, finance, and other staff to collaborate</p>
    </div>

    <div class="step" v-if="progress.milestones.teamInvited">
      <span class="step-number">2️⃣</span>
      <h4>Then Choose Your Approach</h4>
      <p>Your team can:</p>
      <ul>
        <li>Import existing data (CSV upload)</li>
        <li>Add owners & properties manually</li>
        <li>Delegate work by role</li>
      </ul>
      <button @click="openDataImport">Import Data</button>
      <button @click="navigateTo('owners')">Add Manually</button>
    </div>
  </div>

  <button @click="dismissBanner" class="dismiss-link">
    Dismiss guide (I'll explore on my own)
  </button>
</div>
```

**Solo**:
```vue
<div class="onboarding-banner">
  <h2>👋 Welcome, {{ userName }}! Let's add your first data</h2>

  <div class="quick-start">
    <h3>Quick Start:</h3>

    <div class="quick-start-grid">
      <div class="step-card" @click="navigateTo('owners/new')">
        <span class="icon">👤</span>
        <h4>Add Your First Owner</h4>
        <p>Property owners are your clients</p>
        <span class="status" v-if="progress.milestones.firstOwnerAdded">✅</span>
      </div>

      <div class="step-card" @click="navigateTo('properties/new')">
        <span class="icon">🏠</span>
        <h4>Add a Property</h4>
        <p>Link it to the owner</p>
        <span class="status" v-if="progress.milestones.firstPropertyAdded">✅</span>
      </div>

      <div class="step-card" @click="navigateTo('leases/new')">
        <span class="icon">📝</span>
        <h4>Create a Lease</h4>
        <p>Start managing rentals</p>
        <span class="status" v-if="progress.milestones.firstLeaseCreated">✅</span>
      </div>
    </div>

    <div class="secondary-action">
      <p>Growing? Invite team members anytime</p>
      <button @click="openTeamInvitation">Invite Team</button>
    </div>
  </div>
</div>
```

**Migration**:
```vue
<div class="onboarding-banner migration-focus">
  <h2>👋 Welcome, {{ userName }}! Let's import your data</h2>

  <div class="import-highlight">
    <div class="icon-large">📊</div>
    <h3>Migrating from another system?</h3>
    <p>Import all your data at once using our CSV templates</p>

    <button @click="openBulkImport" class="primary-cta-large">
      📥 Import Your Data →
    </button>

    <div class="benefits">
      <span>✓ Import owners, properties, leases at once</span>
      <span>✓ Automatic validation</span>
      <span>✓ Takes less than 5 minutes</span>
    </div>
  </div>

  <div class="alternative">
    <p>Prefer to start fresh?</p>
    <button @click="switchWorkflow('solo')">Add data manually</button>
  </div>
</div>
```

---

## Implementation Details

### Frontend Components

#### 1. `OnboardingWelcomeBanner.vue`
**Location**: `frontend/maagi-ui/src/components/onboarding/OnboardingWelcomeBanner.vue`

**Dependencies**:
- `useAuthStore()` - Get current user info
- `useOnboardingStore()` - Manage onboarding state
- `useRouter()` - Navigate to different pages

**Composables**:
```typescript
// frontend/maagi-ui/src/composables/useOnboarding.ts
export function useOnboarding() {
  const progress = ref<OnboardingProgress | null>(null)
  const loading = ref(false)

  const fetchProgress = async () => {
    loading.value = true
    try {
      const response = await onboardingService.getProgress()
      progress.value = response
    } finally {
      loading.value = false
    }
  }

  const updateMilestone = async (milestone: string) => {
    await onboardingService.updateMilestone(milestone, true)
    await fetchProgress()
  }

  const dismissBanner = async () => {
    await onboardingService.dismissOnboarding()
    progress.value = null
  }

  const completeOnboarding = async () => {
    await onboardingService.completeOnboarding()
    progress.value = { ...progress.value, completed: true }
  }

  return {
    progress,
    loading,
    fetchProgress,
    updateMilestone,
    dismissBanner,
    completeOnboarding
  }
}
```

#### 2. Updated Dashboard Views

**Agency Dashboard** (`src/views/dashboards/AgencyDashboard.vue`):
```vue
<template>
  <div class="agency-dashboard">
    <!-- Show onboarding banner if not completed -->
    <OnboardingWelcomeBanner
      v-if="showOnboarding && onboardingProgress && !onboardingProgress.completed"
      :user-name="authStore.user.firstName"
      :workflow="determineWorkflow(onboardingProgress)"
      :progress="onboardingProgress"
      @dismiss="handleDismiss"
      @complete="handleComplete"
    />

    <!-- Dashboard Stats (Empty State) -->
    <div class="dashboard-stats">
      <StatCard title="Team Members" :value="stats.teamMembers" icon="users" />
      <StatCard title="Owners" :value="stats.owners" icon="user-group" />
      <StatCard title="Properties" :value="stats.properties" icon="building" />
      <StatCard title="Active Leases" :value="stats.leases" icon="document" />
    </div>

    <!-- Main dashboard content -->
    <!-- ... existing dashboard components ... -->
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useOnboarding } from '@/composables/useOnboarding'
import OnboardingWelcomeBanner from '@/components/onboarding/OnboardingWelcomeBanner.vue'

const authStore = useAuthStore()
const { progress: onboardingProgress, fetchProgress, dismissBanner, completeOnboarding } = useOnboarding()

const showOnboarding = computed(() => {
  // Show onboarding for new users (created within last 7 days)
  const userCreatedDate = new Date(authStore.user.createdAt)
  const daysSinceCreation = (Date.now() - userCreatedDate.getTime()) / (1000 * 60 * 60 * 24)
  return daysSinceCreation <= 7
})

const determineWorkflow = (progress: OnboardingProgress) => {
  if (progress.hasMigrationData) return 'migration'
  if (progress.teamSize === 'solo') return 'solo'
  return 'team-first'
}

const handleDismiss = async () => {
  await dismissBanner()
}

const handleComplete = async () => {
  await completeOnboarding()
}

onMounted(async () => {
  if (showOnboarding.value) {
    await fetchProgress()
  }
})
</script>
```

### Backend Implementation

#### 1. Onboarding Progress Model
**File**: `internal/modules/auth/domain/onboarding_progress.go`

```go
package domain

import (
    "time"
    "github.com/google/uuid"
)

type OnboardingProgress struct {
    ID               uuid.UUID          `json:"id"`
    UserID           uuid.UUID          `json:"user_id"`
    TenantID         uuid.UUID          `json:"tenant_id"`
    Completed        bool               `json:"completed"`
    CurrentStep      string             `json:"current_step"` // team_building, data_import, manual_entry, complete
    TeamSize         string             `json:"team_size"`    // solo, 2-10, 10+
    HasMigrationData bool               `json:"has_migration_data"`
    Milestones       OnboardingMilestones `json:"milestones"`
    DismissedAt      *time.Time         `json:"dismissed_at,omitempty"`
    CompletedAt      *time.Time         `json:"completed_at,omitempty"`
    CreatedAt        time.Time          `json:"created_at"`
    UpdatedAt        time.Time          `json:"updated_at"`
}

type OnboardingMilestones struct {
    TeamInvited         bool `json:"team_invited"`
    FirstOwnerAdded     bool `json:"first_owner_added"`
    FirstPropertyAdded  bool `json:"first_property_added"`
    FirstLeaseCreated   bool `json:"first_lease_created"`
    DataImported        bool `json:"data_imported"`
}

// Business logic methods
func (op *OnboardingProgress) UpdateMilestone(milestone string, completed bool) error {
    switch milestone {
    case "teamInvited":
        op.Milestones.TeamInvited = completed
        if completed {
            op.CurrentStep = "data_import"
        }
    case "firstOwnerAdded":
        op.Milestones.FirstOwnerAdded = completed
    case "firstPropertyAdded":
        op.Milestones.FirstPropertyAdded = completed
    case "firstLeaseCreated":
        op.Milestones.FirstLeaseCreated = completed
        // Check if solo workflow is complete
        if op.TeamSize == "solo" && op.Milestones.FirstOwnerAdded && op.Milestones.FirstPropertyAdded && op.Milestones.FirstLeaseCreated {
            op.CurrentStep = "complete"
            op.MarkAsComplete()
        }
    case "dataImported":
        op.Milestones.DataImported = completed
        if completed {
            op.CurrentStep = "complete"
            op.MarkAsComplete()
        }
    default:
        return ErrInvalidMilestone
    }

    op.UpdatedAt = time.Now()
    return nil
}

func (op *OnboardingProgress) Dismiss() {
    now := time.Now()
    op.DismissedAt = &now
    op.UpdatedAt = now
}

func (op *OnboardingProgress) MarkAsComplete() {
    now := time.Now()
    op.Completed = true
    op.CompletedAt = &now
    op.CurrentStep = "complete"
    op.UpdatedAt = now
}
```

#### 2. Onboarding Progress Repository
**File**: `internal/modules/auth/infrastructure/repositories/onboarding_progress_repository.go`

```go
package repositories

import (
    "context"
    "github.com/google/uuid"
    "database/sql"
)

type OnboardingProgressRepository struct {
    db *sql.DB
}

func NewOnboardingProgressRepository(db *sql.DB) *OnboardingProgressRepository {
    return &OnboardingProgressRepository{db: db}
}

func (r *OnboardingProgressRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.OnboardingProgress, error) {
    query := `
        SELECT id, user_id, tenant_id, completed, current_step, team_size,
               has_migration_data, milestones, dismissed_at, completed_at,
               created_at, updated_at
        FROM user_management.onboarding_progress
        WHERE user_id = $1
    `

    var progress domain.OnboardingProgress
    err := r.db.QueryRowContext(ctx, query, userID).Scan(
        &progress.ID, &progress.UserID, &progress.TenantID, &progress.Completed,
        &progress.CurrentStep, &progress.TeamSize, &progress.HasMigrationData,
        &progress.Milestones, &progress.DismissedAt, &progress.CompletedAt,
        &progress.CreatedAt, &progress.UpdatedAt,
    )

    if err == sql.ErrNoRows {
        return nil, domain.ErrOnboardingProgressNotFound
    }

    return &progress, err
}

func (r *OnboardingProgressRepository) Create(ctx context.Context, progress *domain.OnboardingProgress) error {
    query := `
        INSERT INTO user_management.onboarding_progress
        (id, user_id, tenant_id, completed, current_step, team_size,
         has_migration_data, milestones, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
    `

    _, err := r.db.ExecContext(ctx, query,
        progress.ID, progress.UserID, progress.TenantID, progress.Completed,
        progress.CurrentStep, progress.TeamSize, progress.HasMigrationData,
        progress.Milestones, progress.CreatedAt, progress.UpdatedAt,
    )

    return err
}

func (r *OnboardingProgressRepository) Update(ctx context.Context, progress *domain.OnboardingProgress) error {
    query := `
        UPDATE user_management.onboarding_progress
        SET completed = $1, current_step = $2, milestones = $3,
            dismissed_at = $4, completed_at = $5, updated_at = $6
        WHERE id = $7
    `

    _, err := r.db.ExecContext(ctx, query,
        progress.Completed, progress.CurrentStep, progress.Milestones,
        progress.DismissedAt, progress.CompletedAt, progress.UpdatedAt,
        progress.ID,
    )

    return err
}
```

#### 3. HTTP Handlers
**File**: `internal/modules/auth/interfaces/http/handlers/onboarding_handler.go`

```go
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

type OnboardingHandler struct {
    onboardingService *application.OnboardingService
}

func NewOnboardingHandler(service *application.OnboardingService) *OnboardingHandler {
    return &OnboardingHandler{onboardingService: service}
}

// GET /api/v1/users/me/onboarding-progress
func (h *OnboardingHandler) GetProgress(c *gin.Context) {
    userID := getUserIDFromContext(c)

    progress, err := h.onboardingService.GetProgress(c.Request.Context(), userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"data": progress})
}

// PATCH /api/v1/users/me/onboarding-progress
func (h *OnboardingHandler) UpdateMilestone(c *gin.Context) {
    userID := getUserIDFromContext(c)

    var req struct {
        Milestone string `json:"milestone" binding:"required"`
        Completed bool   `json:"completed"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    err := h.onboardingService.UpdateMilestone(c.Request.Context(), userID, req.Milestone, req.Completed)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Milestone updated"})
}

// POST /api/v1/users/me/onboarding-progress/dismiss
func (h *OnboardingHandler) DismissOnboarding(c *gin.Context) {
    userID := getUserIDFromContext(c)

    err := h.onboardingService.DismissOnboarding(c.Request.Context(), userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Onboarding dismissed"})
}

// POST /api/v1/users/me/onboarding-progress/complete
func (h *OnboardingHandler) CompleteOnboarding(c *gin.Context) {
    userID := getUserIDFromContext(c)

    err := h.onboardingService.CompleteOnboarding(c.Request.Context(), userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Onboarding completed"})
}
```

#### 4. Database Migration
**File**: `internal/infrastructure/database/migrations/20251011000001_add_onboarding_progress.sql`

```sql
-- Migration: Add onboarding progress tracking
-- Purpose: Track user onboarding state and milestones for personalized dashboard
-- Date: 2025-10-11

CREATE TABLE IF NOT EXISTS user_management.onboarding_progress (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id) ON DELETE CASCADE,

    -- Progress state
    completed BOOLEAN DEFAULT FALSE,
    current_step VARCHAR(50) NOT NULL DEFAULT 'team_building', -- team_building, data_import, manual_entry, complete

    -- Setup choices
    team_size VARCHAR(20) NOT NULL DEFAULT 'solo', -- solo, 2-10, 10+
    has_migration_data BOOLEAN DEFAULT FALSE,

    -- Milestones (JSONB for flexibility)
    milestones JSONB DEFAULT '{
        "team_invited": false,
        "first_owner_added": false,
        "first_property_added": false,
        "first_lease_created": false,
        "data_imported": false
    }'::jsonb,

    -- Timestamps
    dismissed_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    CONSTRAINT unique_user_onboarding UNIQUE (user_id),
    CONSTRAINT valid_team_size CHECK (team_size IN ('solo', '2-10', '10+')),
    CONSTRAINT valid_current_step CHECK (current_step IN ('team_building', 'data_import', 'manual_entry', 'complete'))
);

-- Indexes
CREATE INDEX idx_onboarding_progress_user_id ON user_management.onboarding_progress(user_id);
CREATE INDEX idx_onboarding_progress_tenant_id ON user_management.onboarding_progress(tenant_id);
CREATE INDEX idx_onboarding_progress_completed ON user_management.onboarding_progress(completed);

-- Comments
COMMENT ON TABLE user_management.onboarding_progress IS 'Tracks user onboarding progress and milestones for personalized dashboard experience';
COMMENT ON COLUMN user_management.onboarding_progress.current_step IS 'Current onboarding step: team_building, data_import, manual_entry, complete';
COMMENT ON COLUMN user_management.onboarding_progress.team_size IS 'Team size selected during setup: solo, 2-10, 10+';
COMMENT ON COLUMN user_management.onboarding_progress.milestones IS 'JSON object tracking completion of key onboarding milestones';
```

---

## Testing Plan

### Unit Tests

**Frontend**:
```typescript
// tests/unit/components/onboarding/OnboardingWelcomeBanner.spec.ts
describe('OnboardingWelcomeBanner', () => {
  it('renders team-first workflow when teamSize is 2-10', () => {
    const progress = {
      teamSize: '2-10',
      hasMigrationData: false,
      milestones: { teamInvited: false }
    }
    const wrapper = mount(OnboardingWelcomeBanner, {
      props: { userName: 'John', workflow: 'team-first', progress }
    })

    expect(wrapper.text()).toContain('Build Your Team First')
    expect(wrapper.find('[data-testid="invite-team-button"]').exists()).toBe(true)
  })

  it('renders solo workflow when teamSize is solo', () => {
    const progress = {
      teamSize: 'solo',
      hasMigrationData: false,
      milestones: { firstOwnerAdded: false }
    }
    const wrapper = mount(OnboardingWelcomeBanner, {
      props: { userName: 'Jane', workflow: 'solo', progress }
    })

    expect(wrapper.text()).toContain('Add Your First Owner')
    expect(wrapper.findAll('.step-card')).toHaveLength(3)
  })

  it('marks milestones as complete when achieved', async () => {
    const progress = {
      teamSize: 'solo',
      milestones: {
        firstOwnerAdded: true,
        firstPropertyAdded: false
      }
    }
    const wrapper = mount(OnboardingWelcomeBanner, {
      props: { userName: 'John', workflow: 'solo', progress }
    })

    const ownerCard = wrapper.find('[data-testid="owner-step-card"]')
    expect(ownerCard.find('.status').text()).toBe('✅')
  })
})
```

**Backend**:
```go
// internal/modules/auth/domain/onboarding_progress_test.go
func TestOnboardingProgress_UpdateMilestone(t *testing.T) {
    progress := &domain.OnboardingProgress{
        TeamSize: "solo",
        Milestones: domain.OnboardingMilestones{},
    }

    err := progress.UpdateMilestone("firstOwnerAdded", true)
    assert.NoError(t, err)
    assert.True(t, progress.Milestones.FirstOwnerAdded)

    // Test solo workflow completion
    progress.UpdateMilestone("firstPropertyAdded", true)
    progress.UpdateMilestone("firstLeaseCreated", true)

    assert.Equal(t, "complete", progress.CurrentStep)
    assert.True(t, progress.Completed)
    assert.NotNil(t, progress.CompletedAt)
}

func TestOnboardingProgress_TeamFirstWorkflow(t *testing.T) {
    progress := &domain.OnboardingProgress{
        TeamSize: "2-10",
        CurrentStep: "team_building",
    }

    err := progress.UpdateMilestone("teamInvited", true)
    assert.NoError(t, err)
    assert.Equal(t, "data_import", progress.CurrentStep)
}
```

### Integration Tests

```go
// internal/modules/auth/interfaces/http/handlers/onboarding_handler_integration_test.go
func TestOnboardingHandler_GetProgress(t *testing.T) {
    // Setup test server and database
    router, cleanup := setupTestServer(t)
    defer cleanup()

    // Create test user with onboarding progress
    user := createTestUser(t, "test@example.com")
    token := generateTestToken(t, user.ID)

    // Make request
    req, _ := http.NewRequest("GET", "/api/v1/users/me/onboarding-progress", nil)
    req.Header.Set("Authorization", "Bearer "+token)

    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    assert.Equal(t, http.StatusOK, w.Code)

    var response map[string]interface{}
    json.Unmarshal(w.Body.Bytes(), &response)

    data := response["data"].(map[string]interface{})
    assert.Equal(t, "team_building", data["current_step"])
    assert.False(t, data["completed"].(bool))
}
```

### E2E Tests

```typescript
// tests/e2e/onboarding/dashboard-personalization.spec.ts
import { test, expect } from '@playwright/test'

test.describe('Dashboard Personalization', () => {
  test('shows team-first workflow for team users', async ({ page }) => {
    // Complete wizard with team setup
    await completeWizardWithTeam(page, { teamSize: '2-10', hasMigrationData: false })

    // Should land on dashboard with team-first guidance
    await expect(page).toHaveURL('/dashboard')
    await expect(page.locator('text=Build Your Team First')).toBeVisible()
    await expect(page.locator('[data-testid="invite-team-button"]')).toBeVisible()
  })

  test('shows solo workflow for individual users', async ({ page }) => {
    await completeWizardWithTeam(page, { teamSize: 'solo', hasMigrationData: false })

    await expect(page).toHaveURL('/dashboard')
    await expect(page.locator('text=Add Your First Owner')).toBeVisible()
    await expect(page.locator('.step-card')).toHaveCount(3)
  })

  test('tracks milestone completion correctly', async ({ page }) => {
    await completeWizardWithTeam(page, { teamSize: 'solo' })

    // Click "Add Your First Owner"
    await page.click('[data-testid="add-owner-card"]')

    // Fill owner form and submit
    await page.fill('[name="firstName"]', 'John')
    await page.fill('[name="lastName"]', 'Doe')
    await page.fill('[name="email"]', 'john@example.com')
    await page.click('button[type="submit"]')

    // Return to dashboard
    await page.goto('/dashboard')

    // Owner card should show as complete
    const ownerCard = page.locator('[data-testid="owner-step-card"]')
    await expect(ownerCard.locator('.status')).toContainText('✅')
  })

  test('allows user to dismiss onboarding guide', async ({ page }) => {
    await completeWizardWithTeam(page, { teamSize: '2-10' })

    // Click dismiss button
    await page.click('text=Dismiss guide')

    // Onboarding banner should disappear
    await expect(page.locator('.onboarding-banner')).not.toBeVisible()

    // Refresh page - banner should stay dismissed
    await page.reload()
    await expect(page.locator('.onboarding-banner')).not.toBeVisible()
  })
})
```

---

## Success Metrics

### User Experience Metrics
- **Onboarding completion rate**: Target >75% for team-first path, >65% for solo path
- **Time to first milestone**: Target <5 minutes (team invitation or first owner added)
- **Banner dismissal rate**: Target <20% (most users find it helpful)
- **Workflow switching rate**: Track how often users switch from solo to team workflow

### Technical Metrics
- **API response time**: GET /onboarding-progress should respond in <100ms
- **Database queries**: Efficient queries with proper indexes
- **Frontend bundle size**: Onboarding components should add <20KB to bundle

### Business Metrics
- **7-day retention**: Target >80% for users who complete onboarding
- **Team invitation rate**: Target >70% of team-size users invite at least one person
- **Data import adoption**: Target >40% of migration users attempt import

---

## Rollout Plan

### Phase 1: Backend Foundation (Week 1, Days 1-2)
- Database migration for onboarding_progress table
- Repository implementation
- Application service implementation
- API endpoints with tests

### Phase 2: Frontend Components (Week 1, Days 3-5)
- OnboardingWelcomeBanner component (all 3 variants)
- useOnboarding composable
- Dashboard integration
- Styling and responsive design

### Phase 3: Integration & Testing (Week 2, Days 1-2)
- End-to-end integration
- E2E test suite
- Bug fixes and refinements

### Phase 4: Polish & Deploy (Week 2, Day 3)
- Final QA
- Documentation
- Feature flag rollout (10% → 50% → 100%)

---

## Dependencies

### Prerequisite Features
1. ✅ Magic link authentication (completed)
2. ✅ 3-step wizard setup (completed)
3. ⏳ Team invitation system (see `02-TEAM_INVITATION_FLOW.md`)
4. ⏳ Bulk import system (see `03-BULK_IMPORT_SYSTEM.md`)

### Technical Dependencies
- PostgreSQL 17 with JSONB support
- Vue 3 with Composition API
- Pinia state management
- Existing auth infrastructure

---

## Future Enhancements

### v2 Features (Post-Launch)
1. **Smart Recommendations**: ML-based suggestions based on agency size/type
2. **Progress Analytics**: Track how long each step takes, identify blockers
3. **Video Tutorials**: Embedded walkthrough videos for each workflow
4. **Checklist Export**: Allow users to export onboarding checklist for team
5. **Custom Workflows**: Allow admins to customize onboarding steps
6. **Gamification**: Badges/rewards for completing milestones

### Performance Optimizations
1. **Caching**: Cache onboarding progress in Redis for faster loads
2. **Prefetching**: Preload next step's data in background
3. **Lazy Loading**: Load onboarding banner asynchronously

---

## Related Documents
- Next: `02-TEAM_INVITATION_FLOW.md` - Team invitation implementation
- Next: `03-BULK_IMPORT_SYSTEM.md` - Bulk import implementation
- Reference: `04-IMPLEMENTATION_ROADMAP.md` - Overall timeline and coordination
