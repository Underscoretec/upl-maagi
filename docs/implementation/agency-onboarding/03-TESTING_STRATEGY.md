# Agency Onboarding Testing Strategy

## Overview

Comprehensive testing strategy for the agency onboarding feature, covering all layers from unit tests to end-to-end validation. This strategy ensures quality, reliability, and performance of the onboarding system.

**Test Coverage Target**: >85% overall, >95% for critical paths
**Test Execution**: Automated CI/CD pipeline
**Test Environment**: Dedicated staging environment with test data

---

## Table of Contents

1. [Testing Pyramid](#testing-pyramid)
2. [Unit Testing](#unit-testing)
3. [Integration Testing](#integration-testing)
4. [End-to-End Testing](#end-to-end-testing)
5. [Performance Testing](#performance-testing)
6. [Security Testing](#security-testing)
7. [Accessibility Testing](#accessibility-testing)
8. [Test Data Management](#test-data-management)
9. [CI/CD Integration](#cicd-integration)

---

## Testing Pyramid

```
                    E2E Tests (5%)
                   /              \
              Integration Tests (15%)
             /                        \
        Unit Tests (80%)
```

### Test Distribution
- **Unit Tests**: 80% of total tests - Fast, isolated, comprehensive coverage
- **Integration Tests**: 15% of total tests - Component interaction validation
- **E2E Tests**: 5% of total tests - Critical user journeys

---

## Unit Testing

### Backend Unit Tests (Go)

#### Domain Layer Tests

**Test File Structure**:
```
internal/modules/onboarding/domain/
├── setup_preferences_test.go
├── onboarding_state_test.go
├── magic_link_test.go
└── passkey_test.go
```

**Example Test Cases - Setup Preferences** (`setup_preferences_test.go`):

```go
package domain_test

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "maagi/internal/modules/onboarding/domain"
    "maagi/internal/shared/domain"
)

func TestSetupPreferences_DetermineOnboardingPath(t *testing.T) {
    tests := []struct {
        name           string
        teamSize       string
        hasMigration   bool
        expectedPath   string
    }{
        {
            name:         "Team with migration data",
            teamSize:     "2-10",
            hasMigration: true,
            expectedPath: "team_first_with_import",
        },
        {
            name:         "Solo without migration",
            teamSize:     "solo",
            hasMigration: false,
            expectedPath: "solo_first",
        },
        {
            name:         "Large team with migration",
            teamSize:     "10+",
            hasMigration: true,
            expectedPath: "team_first_with_import",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            prefs := domain.NewSetupPreferences(
                domain.NewID(),
                domain.NewID(),
                tt.teamSize,
                tt.hasMigration,
            )

            path := prefs.DetermineOnboardingPath()
            assert.Equal(t, tt.expectedPath, path)
        })
    }
}

func TestSetupPreferences_Validation(t *testing.T) {
    t.Run("should reject invalid team size", func(t *testing.T) {
        prefs := domain.NewSetupPreferences(
            domain.NewID(),
            domain.NewID(),
            "invalid",
            false,
        )

        err := prefs.Validate()
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "invalid team size")
    })
}
```

**Example Test Cases - Magic Link** (`magic_link_test.go`):

```go
func TestMagicLink_Generation(t *testing.T) {
    t.Run("should generate valid magic link", func(t *testing.T) {
        email := domain.Email("john@acme.com")
        link := domain.NewMagicLink(email, domain.NewID())

        assert.NotEmpty(t, link.Token)
        assert.Equal(t, email, link.Email)
        assert.False(t, link.IsExpired())
        assert.False(t, link.IsUsed())
    })

    t.Run("should expire after 15 minutes", func(t *testing.T) {
        email := domain.Email("john@acme.com")
        link := domain.NewMagicLink(email, domain.NewID())

        // Fast-forward time
        link.ExpiresAt = time.Now().Add(-1 * time.Minute)

        assert.True(t, link.IsExpired())
    })
}

func TestMagicLink_Validation(t *testing.T) {
    t.Run("should mark as used on validation", func(t *testing.T) {
        link := domain.NewMagicLink(domain.Email("john@acme.com"), domain.NewID())

        err := link.Validate()
        assert.NoError(t, err)
        assert.True(t, link.IsUsed())

        // Second validation should fail
        err = link.Validate()
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "already used")
    })
}
```

**Test Coverage Requirements**:
- Domain entities: >95% coverage
- Business logic: >95% coverage
- Edge cases: All boundary conditions tested
- Error handling: All error paths tested

---

#### Application Layer Tests

**Test File Structure**:
```
internal/modules/onboarding/application/services/
├── onboarding_service_test.go
├── magic_link_service_test.go
└── passkey_service_test.go
```

**Example Test Cases - Onboarding Service**:

```go
package services_test

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

func TestOnboardingService_SaveSetupPreferences(t *testing.T) {
    t.Run("should save preferences and publish event", func(t *testing.T) {
        // Arrange
        mockRepo := new(mocks.SetupPreferencesRepository)
        mockEventBus := new(mocks.EventBus)
        service := NewOnboardingService(mockRepo, mockEventBus)

        userID := domain.NewID()
        req := SaveSetupPreferencesRequest{
            TeamSize:         "2-10",
            HasMigrationData: true,
            PreviousSystem:   "Yardi",
        }

        mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)
        mockEventBus.On("Publish", mock.Anything, mock.Anything).Return(nil)

        // Act
        result, err := service.SaveSetupPreferences(context.Background(), userID, req)

        // Assert
        assert.NoError(t, err)
        assert.NotNil(t, result)
        assert.Equal(t, "team_first_with_import", result.RecommendedPath)
        mockRepo.AssertExpectations(t)
        mockEventBus.AssertExpectations(t)
    })
}
```

---

#### CSV Import Tests

**Test File Structure**:
```
internal/modules/import/domain/validators/
├── owner_validator_test.go
├── property_validator_test.go
└── lease_validator_test.go
```

**Example Test Cases - Owner Validator**:

```go
func TestOwnerValidator_ValidateRow(t *testing.T) {
    tests := []struct {
        name      string
        row       map[string]string
        wantErr   bool
        errCode   string
    }{
        {
            name: "valid owner",
            row: map[string]string{
                "first_name": "John",
                "last_name":  "Doe",
                "email":      "john@example.com",
                "phone":      "+1-555-0100",
            },
            wantErr: false,
        },
        {
            name: "missing email",
            row: map[string]string{
                "first_name": "John",
                "last_name":  "Doe",
                "phone":      "+1-555-0100",
            },
            wantErr: true,
            errCode: "EMAIL_REQUIRED",
        },
        {
            name: "invalid email format",
            row: map[string]string{
                "first_name": "John",
                "last_name":  "Doe",
                "email":      "invalid-email",
            },
            wantErr: true,
            errCode: "INVALID_EMAIL_FORMAT",
        },
    }

    validator := NewOwnerValidator()

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := validator.ValidateRow(tt.row, 1)

            if tt.wantErr {
                assert.True(t, result.HasErrors())
                assert.Contains(t, result.Errors[0].Code, tt.errCode)
            } else {
                assert.False(t, result.HasErrors())
            }
        })
    }
}
```

---

### Frontend Unit Tests (Vitest)

#### Component Tests

**Test File Structure**:
```
frontend/maagi-ui/src/components/
├── auth/__tests__/
│   ├── MagicLinkAuth.spec.ts
│   └── PasskeyAuth.spec.ts
├── team/__tests__/
│   └── TeamInvitationModal.spec.ts
└── import/__tests__/
    ├── BulkImportModal.spec.ts
    └── ValidationResultsView.spec.ts
```

**Example Test - Magic Link Auth Component**:

```typescript
// MagicLinkAuth.spec.ts
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import MagicLinkAuth from '../MagicLinkAuth.vue'

describe('MagicLinkAuth', () => {
  it('should render email input', () => {
    const wrapper = mount(MagicLinkAuth)
    expect(wrapper.find('input[type="email"]').exists()).toBe(true)
  })

  it('should validate email before submission', async () => {
    const wrapper = mount(MagicLinkAuth)
    const input = wrapper.find('input[type="email"]')
    const button = wrapper.find('button[type="submit"]')

    // Invalid email
    await input.setValue('invalid-email')
    await button.trigger('click')

    expect(wrapper.text()).toContain('Please enter a valid email')
  })

  it('should call requestMagicLink on valid submission', async () => {
    const mockRequest = vi.fn()
    const wrapper = mount(MagicLinkAuth, {
      global: {
        mocks: {
          requestMagicLink: mockRequest
        }
      }
    })

    const input = wrapper.find('input[type="email"]')
    await input.setValue('john@acme.com')
    await wrapper.find('button[type="submit"]').trigger('click')

    expect(mockRequest).toHaveBeenCalledWith('john@acme.com')
  })

  it('should show success message after link sent', async () => {
    const wrapper = mount(MagicLinkAuth)

    // Simulate success state
    await wrapper.vm.handleSuccess()

    expect(wrapper.text()).toContain('Magic link sent to your email')
  })
})
```

---

#### Composable Tests

**Example Test - useOnboarding Composable**:

```typescript
// useOnboarding.spec.ts
import { describe, it, expect, beforeEach } from 'vitest'
import { useOnboarding } from '../useOnboarding'
import { createPinia, setActivePinia } from 'pinia'

describe('useOnboarding', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('should initialize with default state', () => {
    const { currentStep, preferences, completionProgress } = useOnboarding()

    expect(currentStep.value).toBe('welcome')
    expect(preferences.value).toEqual({})
    expect(completionProgress.value).toBe(0)
  })

  it('should save preferences and update state', async () => {
    const { savePreferences, preferences } = useOnboarding()

    const prefs = {
      teamSize: '2-10',
      hasMigrationData: true,
      previousSystem: 'Yardi'
    }

    await savePreferences(prefs)

    expect(preferences.value).toEqual(prefs)
  })

  it('should calculate completion progress', () => {
    const { currentStep, completionProgress, nextStep } = useOnboarding()

    expect(completionProgress.value).toBe(0)

    nextStep() // welcome -> auth
    expect(completionProgress.value).toBe(20)

    nextStep() // auth -> basics
    expect(completionProgress.value).toBe(40)
  })
})
```

---

## Integration Testing

### Backend Integration Tests

#### Database Integration Tests

**Test File Structure**:
```
internal/modules/onboarding/infrastructure/repositories/
├── setup_preferences_repository_integration_test.go
└── magic_link_repository_integration_test.go
```

**Example Test - Setup Preferences Repository**:

```go
package repositories_test

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "maagi/internal/infrastructure/database"
)

func TestSetupPreferencesRepository_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }

    // Setup test database
    db := database.NewTestDatabase(t)
    defer db.Cleanup()

    repo := NewSetupPreferencesRepository(db.GetDB())

    t.Run("should save and retrieve preferences", func(t *testing.T) {
        ctx := context.Background()
        userID := domain.NewID()
        tenantID := domain.NewID()

        prefs := domain.NewSetupPreferences(userID, tenantID, "2-10", true)
        prefs.SetPreviousSystem("Yardi")

        // Save
        err := repo.Save(ctx, prefs)
        assert.NoError(t, err)

        // Retrieve
        retrieved, err := repo.FindByUserID(ctx, userID)
        assert.NoError(t, err)
        assert.Equal(t, prefs.TeamSize, retrieved.TeamSize)
        assert.Equal(t, prefs.PreviousSystem, retrieved.PreviousSystem)
    })
}
```

---

#### API Integration Tests

**Test File Structure**:
```
test/api/
├── auth_magic_link_test.go
├── onboarding_preferences_test.go
└── team_invitation_test.go
```

**Example Test - Team Invitation API**:

```go
package api_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestTeamInvitationAPI(t *testing.T) {
    server := setupTestServer(t)
    defer server.Cleanup()

    t.Run("POST /api/v1/teams/invitations/bulk", func(t *testing.T) {
        payload := map[string]interface{}{
            "invitations": []map[string]interface{}{
                {
                    "email":      "jane@acme.com",
                    "role_slug":  "property_manager",
                    "first_name": "Jane",
                },
            },
            "send_email": false, // Don't send emails in tests
        }

        body, _ := json.Marshal(payload)
        req := server.NewAuthenticatedRequest("POST", "/api/v1/teams/invitations/bulk", bytes.NewBuffer(body))

        resp := server.DoRequest(req)
        assert.Equal(t, http.StatusOK, resp.StatusCode)

        var result map[string]interface{}
        json.NewDecoder(resp.Body).Decode(&result)

        assert.True(t, result["success"].(bool))
        assert.Equal(t, float64(1), result["invitations_sent"])
    })
}
```

---

### Frontend Integration Tests

#### API Integration Tests (MSW)

**Example Test - Import Service Integration**:

```typescript
// import.service.spec.ts
import { describe, it, expect, beforeAll, afterAll } from 'vitest'
import { setupServer } from 'msw/node'
import { http, HttpResponse } from 'msw'
import { importService } from '../import.service'

const handlers = [
  http.post('/api/v1/import/validate', async ({ request }) => {
    const formData = await request.formData()
    const ownersFile = formData.get('owners')

    return HttpResponse.json({
      success: true,
      validation_id: 'val_123',
      summary: {
        owners: { total: 25, valid: 25, warnings: 0, errors: 0 }
      },
      issues: [],
      can_import: true
    })
  })
]

const server = setupServer(...handlers)

describe('Import Service Integration', () => {
  beforeAll(() => server.listen())
  afterAll(() => server.close())

  it('should validate CSV files', async () => {
    const files = {
      owners: new File(['csv content'], 'owners.csv', { type: 'text/csv' })
    }

    const result = await importService.validateCSV(files)

    expect(result.success).toBe(true)
    expect(result.validation_id).toBe('val_123')
    expect(result.can_import).toBe(true)
  })
})
```

---

## End-to-End Testing

### Playwright E2E Test Suite

#### Test File Structure
```
tests/e2e/onboarding/
├── magic-link-flow.spec.ts
├── passkey-flow.spec.ts
├── setup-wizard.spec.ts
├── team-invitation.spec.ts
└── bulk-import.spec.ts
```

---

### Critical User Journeys

#### Journey 1: Complete Team-First Onboarding

**Test File**: `team-first-onboarding.spec.ts`

```typescript
import { test, expect } from '@playwright/test'

test.describe('Team-First Onboarding Flow', () => {
  test('should complete full team-first onboarding journey', async ({ page }) => {
    // Step 1: Welcome screen
    await page.goto('/signup')
    await expect(page.locator('h1')).toContainText('Welcome to MAAGI')
    await page.click('button:has-text("I run a property agency")')

    // Step 2: Magic link auth
    await expect(page).toHaveURL('/signup/agency')
    await page.fill('input[type="email"]', 'test@acme.com')
    await page.click('button:has-text("Continue with Email")')
    await expect(page.locator('.success-message')).toBeVisible()

    // Simulate magic link verification (bypass email)
    await page.goto('/auth/verify?token=test-token')
    await expect(page).toHaveURL('/welcome')

    // Step 3: Agency basics
    await page.fill('input[name="agency_name"]', 'Acme Property Management')
    await page.fill('input[name="first_name"]', 'John')
    await page.fill('input[name="last_name"]', 'Smith')
    await page.click('button:has-text("Next")')

    // Step 4: Plan selection
    await page.click('label:has-text("Professional")')
    await page.click('button:has-text("Next")')

    // Step 5: Team size
    await page.click('label:has-text("I have a team (2-10 people)")')
    await page.click('button:has-text("Complete Setup")')

    // Step 6: Dashboard with team-first card
    await expect(page).toHaveURL('/dashboard')
    await expect(page.locator('.onboarding-card')).toContainText('Build your team first')

    // Step 7: Invite team members
    await page.click('button:has-text("Invite Team Members")')
    await page.fill('textarea[name="emails"]', 'jane@acme.com, mike@acme.com')

    // Select roles
    await page.selectOption('select[name="role-jane@acme.com"]', 'property_manager')
    await page.selectOption('select[name="role-mike@acme.com"]', 'finance_manager')

    await page.click('button:has-text("Send Invitations")')

    // Step 8: Verify success
    await expect(page.locator('.success-modal')).toContainText('2 team members invited')
    await expect(page.locator('.next-steps')).toContainText('Import your data')
  })
})
```

---

#### Journey 2: Bulk Import Flow

**Test File**: `bulk-import-flow.spec.ts`

```typescript
import { test, expect } from '@playwright/test'
import path from 'path'

test.describe('Bulk Import Flow', () => {
  test.use({ storageState: 'tests/.auth/admin.json' })

  test('should complete bulk CSV import', async ({ page }) => {
    await page.goto('/dashboard')

    // Step 1: Open import modal
    await page.click('button:has-text("Import Data")')
    await expect(page.locator('.import-modal')).toBeVisible()

    // Step 2: Download templates
    const downloadPromise = page.waitForEvent('download')
    await page.click('button:has-text("Download Templates")')
    const download = await downloadPromise
    expect(download.suggestedFilename()).toBe('maagi-import-templates.zip')

    // Step 3: Upload CSV files
    const ownersPath = path.join(__dirname, 'fixtures', 'owners.csv')
    const propertiesPath = path.join(__dirname, 'fixtures', 'properties.csv')

    await page.setInputFiles('input[name="owners"]', ownersPath)
    await page.setInputFiles('input[name="properties"]', propertiesPath)

    await expect(page.locator('.file-uploaded:has-text("owners.csv")')).toBeVisible()
    await expect(page.locator('.file-uploaded:has-text("properties.csv")')).toBeVisible()

    // Step 4: Validate
    await page.click('button:has-text("Preview & Import")')

    // Wait for validation
    await expect(page.locator('.validation-results')).toBeVisible({ timeout: 10000 })
    await expect(page.locator('.validation-summary')).toContainText('25 owners')
    await expect(page.locator('.validation-summary')).toContainText('48 properties')

    // Step 5: Execute import
    await page.click('button:has-text("Import All Data")')

    // Step 6: Monitor progress
    await expect(page.locator('.import-progress')).toBeVisible()

    // Wait for completion (with timeout)
    await expect(page.locator('.import-complete')).toBeVisible({ timeout: 60000 })
    await expect(page.locator('.import-summary')).toContainText('Successfully imported')

    // Step 7: Verify data in dashboard
    await page.click('button:has-text("View My Properties")')
    await expect(page).toHaveURL('/properties')
    await expect(page.locator('.properties-count')).toContainText('48')
  })

  test('should handle validation errors', async ({ page }) => {
    await page.goto('/dashboard')
    await page.click('button:has-text("Import Data")')

    // Upload file with errors
    const invalidPath = path.join(__dirname, 'fixtures', 'owners-invalid.csv')
    await page.setInputFiles('input[name="owners"]', invalidPath)

    await page.click('button:has-text("Preview & Import")')

    // Should show validation errors
    await expect(page.locator('.validation-errors')).toBeVisible()
    await expect(page.locator('.error-item')).toContainText('Invalid email format')

    // Import button should be disabled
    await expect(page.locator('button:has-text("Import All Data")')).toBeDisabled()
  })
})
```

---

### Cross-Browser Testing

```typescript
// playwright.config.ts
import { defineConfig, devices } from '@playwright/test'

export default defineConfig({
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
      name: 'mobile-chrome',
      use: { ...devices['Pixel 5'] },
    },
    {
      name: 'mobile-safari',
      use: { ...devices['iPhone 13'] },
    },
  ],
})
```

---

## Performance Testing

### Load Testing with k6

**Test File**: `test/load/onboarding_load_test.js`

```javascript
import http from 'k6/http'
import { check, sleep } from 'k6'
import { Rate } from 'k6/metrics'

const errorRate = new Rate('errors')

export const options = {
  stages: [
    { duration: '2m', target: 50 },  // Ramp up to 50 users
    { duration: '5m', target: 50 },  // Stay at 50 users
    { duration: '2m', target: 100 }, // Ramp to 100 users
    { duration: '5m', target: 100 }, // Stay at 100 users
    { duration: '2m', target: 0 },   // Ramp down
  ],
  thresholds: {
    'http_req_duration': ['p(95)<500'], // 95% of requests < 500ms
    'errors': ['rate<0.01'],            // Error rate < 1%
  },
}

export default function () {
  // Test 1: Request magic link
  let res = http.post('http://localhost:8080/api/v1/auth/magic-link/request', JSON.stringify({
    email: `user-${__VU}-${__ITER}@test.com`
  }), {
    headers: { 'Content-Type': 'application/json' },
  })

  check(res, {
    'magic link status 200': (r) => r.status === 200,
    'magic link response time < 500ms': (r) => r.timings.duration < 500,
  }) || errorRate.add(1)

  sleep(1)

  // Test 2: Save setup preferences (authenticated)
  const token = 'test-jwt-token' // In real test, obtain from auth
  res = http.post('http://localhost:8080/api/v1/onboarding/preferences', JSON.stringify({
    team_size: '2-10',
    has_migration_data: true,
  }), {
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${token}`,
    },
  })

  check(res, {
    'preferences status 200': (r) => r.status === 200,
  }) || errorRate.add(1)

  sleep(2)
}
```

---

### Import Performance Test

```javascript
// test/load/bulk_import_load_test.js
import http from 'k6/http'
import { check } from 'k6'

export const options = {
  scenarios: {
    import_small: {
      executor: 'constant-vus',
      vus: 10,
      duration: '5m',
      exec: 'importSmallFile',
    },
    import_large: {
      executor: 'constant-vus',
      vus: 5,
      duration: '5m',
      exec: 'importLargeFile',
    },
  },
  thresholds: {
    'http_req_duration{scenario:import_small}': ['p(95)<5000'],  // 5s for small files
    'http_req_duration{scenario:import_large}': ['p(95)<30000'], // 30s for large files
  },
}

export function importSmallFile() {
  const csvContent = generateCSV(100) // 100 rows

  const res = http.post('http://localhost:8080/api/v1/import/validate', {
    file: http.file(csvContent, 'owners.csv', 'text/csv')
  }, {
    headers: { 'Authorization': 'Bearer test-token' },
  })

  check(res, {
    'validation completed': (r) => r.json('can_import') === true,
  })
}

export function importLargeFile() {
  const csvContent = generateCSV(10000) // 10,000 rows

  const res = http.post('http://localhost:8080/api/v1/import/validate', {
    file: http.file(csvContent, 'owners-large.csv', 'text/csv')
  }, {
    headers: { 'Authorization': 'Bearer test-token' },
  })

  check(res, {
    'large file validation': (r) => r.status === 200,
  })
}

function generateCSV(rows) {
  let csv = 'first_name,last_name,email,phone\n'
  for (let i = 0; i < rows; i++) {
    csv += `User${i},Test${i},user${i}@test.com,+1-555-${String(i).padStart(4, '0')}\n`
  }
  return csv
}
```

---

## Security Testing

### Authentication Security Tests

```go
// test/security/auth_security_test.go
package security_test

import (
    "testing"
    "time"
)

func TestMagicLinkSecurity(t *testing.T) {
    t.Run("should reject expired magic links", func(t *testing.T) {
        // Create expired link
        link := createMagicLink("test@example.com")
        link.ExpiresAt = time.Now().Add(-1 * time.Hour)

        err := validateMagicLink(link.Token)
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "expired")
    })

    t.Run("should reject reused magic links", func(t *testing.T) {
        link := createMagicLink("test@example.com")

        // First use - should succeed
        err := validateMagicLink(link.Token)
        assert.NoError(t, err)

        // Second use - should fail
        err = validateMagicLink(link.Token)
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "already used")
    })

    t.Run("should rate limit magic link requests", func(t *testing.T) {
        email := "test@example.com"

        // Should allow 3 requests
        for i := 0; i < 3; i++ {
            err := requestMagicLink(email)
            assert.NoError(t, err)
        }

        // 4th request should be rate limited
        err := requestMagicLink(email)
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "rate limit")
    })
}
```

---

### CSV Injection Prevention Tests

```go
func TestCSVInjectionPrevention(t *testing.T) {
    t.Run("should sanitize formula injection", func(t *testing.T) {
        maliciousCSV := `first_name,last_name,email
=1+1,Smith,test@example.com
@SUM(A1:A10),Doe,test2@example.com
+cmd|'/c calc',Hacker,test3@example.com`

        validator := NewOwnerValidator()
        results := validator.ValidateCSV([]byte(maliciousCSV))

        // Should detect and reject formula injection
        assert.True(t, results.HasErrors())
        assert.Contains(t, results.Errors[0].Message, "potential formula injection")
    })

    t.Run("should reject files exceeding size limit", func(t *testing.T) {
        largeFile := make([]byte, 11*1024*1024) // 11MB (exceeds 10MB limit)

        err := uploadCSVFile(largeFile)
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "file too large")
    })
}
```

---

## Accessibility Testing

### Automated Accessibility Tests

```typescript
// tests/a11y/onboarding-a11y.spec.ts
import { test, expect } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

test.describe('Onboarding Accessibility', () => {
  test('welcome page should be accessible', async ({ page }) => {
    await page.goto('/signup')

    const accessibilityScanResults = await new AxeBuilder({ page })
      .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'])
      .analyze()

    expect(accessibilityScanResults.violations).toEqual([])
  })

  test('setup wizard should be keyboard navigable', async ({ page }) => {
    await page.goto('/welcome')

    // Tab through form
    await page.keyboard.press('Tab')
    await expect(page.locator('input[name="agency_name"]')).toBeFocused()

    await page.keyboard.press('Tab')
    await expect(page.locator('input[name="first_name"]')).toBeFocused()

    // Submit with Enter key
    await page.fill('input[name="agency_name"]', 'Test Agency')
    await page.fill('input[name="first_name"]', 'John')
    await page.fill('input[name="last_name"]', 'Smith')
    await page.keyboard.press('Enter')

    await expect(page).toHaveURL(/\/welcome\?step=plan/)
  })

  test('should have proper ARIA labels', async ({ page }) => {
    await page.goto('/teams/invite')

    // Check for proper labeling
    const emailInput = page.locator('input[type="email"]')
    await expect(emailInput).toHaveAttribute('aria-label', 'Email addresses')

    const roleSelect = page.locator('select[name^="role-"]').first()
    await expect(roleSelect).toHaveAttribute('aria-label', /Select role for/)
  })
})
```

---

## Test Data Management

### Test Data Factory

```go
// test/factories/onboarding_factory.go
package factories

type SetupPreferencesFactory struct {
    userID           domain.ID
    tenantID         domain.ID
    teamSize         string
    hasMigrationData bool
    previousSystem   string
}

func NewSetupPreferencesFactory() *SetupPreferencesFactory {
    return &SetupPreferencesFactory{
        userID:           domain.NewID(),
        tenantID:         domain.NewID(),
        teamSize:         "2-10",
        hasMigrationData: false,
    }
}

func (f *SetupPreferencesFactory) WithTeamSize(size string) *SetupPreferencesFactory {
    f.teamSize = size
    return f
}

func (f *SetupPreferencesFactory) WithMigration(system string) *SetupPreferencesFactory {
    f.hasMigrationData = true
    f.previousSystem = system
    return f
}

func (f *SetupPreferencesFactory) Build() *domain.SetupPreferences {
    prefs := domain.NewSetupPreferences(f.userID, f.tenantID, f.teamSize, f.hasMigrationData)
    if f.previousSystem != "" {
        prefs.SetPreviousSystem(f.previousSystem)
    }
    return prefs
}
```

---

### CSV Test Fixtures

```
tests/fixtures/
├── owners.csv                  # Valid 25 owners
├── owners-invalid.csv          # Contains validation errors
├── owners-large.csv            # 10,000 rows for load testing
├── properties.csv              # Valid 48 properties
├── properties-missing-refs.csv # Properties with missing owner refs
└── leases.csv                  # Valid 42 leases
```

---

## CI/CD Integration

### GitHub Actions Workflow

```yaml
# .github/workflows/onboarding-tests.yml
name: Onboarding Feature Tests

on:
  pull_request:
    paths:
      - 'internal/modules/onboarding/**'
      - 'internal/modules/import/**'
      - 'frontend/maagi-ui/src/views/onboarding/**'
      - 'frontend/maagi-ui/src/components/team/**'
      - 'frontend/maagi-ui/src/components/import/**'

jobs:
  backend-unit-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'

      - name: Run unit tests
        run: |
          go test -v -race -coverprofile=coverage.out ./internal/modules/onboarding/...
          go test -v -race -coverprofile=coverage-import.out ./internal/modules/import/...

      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./coverage.out,./coverage-import.out

  backend-integration-tests:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:17
        env:
          POSTGRES_PASSWORD: test
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5

    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'

      - name: Run migrations
        run: make migrate-test

      - name: Run integration tests
        run: go test -v -tags=integration ./internal/modules/onboarding/infrastructure/...

  frontend-unit-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Set up Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '20'

      - name: Install dependencies
        run: |
          cd frontend/maagi-ui
          npm ci

      - name: Run unit tests
        run: |
          cd frontend/maagi-ui
          npm run test:unit -- --coverage

  e2e-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Set up services
        run: |
          make dev-services
          make run-local &
          sleep 10

      - name: Set up Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '20'

      - name: Install dependencies
        run: |
          cd frontend/maagi-ui
          npm ci
          npx playwright install --with-deps

      - name: Run E2E tests
        run: |
          cd frontend/maagi-ui
          npm run test:e2e

      - name: Upload test results
        if: always()
        uses: actions/upload-artifact@v3
        with:
          name: playwright-report
          path: frontend/maagi-ui/playwright-report/

  performance-tests:
    runs-on: ubuntu-latest
    if: github.event_name == 'pull_request' && contains(github.event.pull_request.labels.*.name, 'performance')

    steps:
      - uses: actions/checkout@v3

      - name: Set up k6
        run: |
          sudo gpg -k
          sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69
          echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | sudo tee /etc/apt/sources.list.d/k6.list
          sudo apt-get update
          sudo apt-get install k6

      - name: Run load tests
        run: k6 run test/load/onboarding_load_test.js
```

---

## Test Execution Summary

### Local Development
```bash
# Backend tests
make test              # Run all unit tests
make test-integration  # Run integration tests
make test-api          # Run API tests

# Frontend tests
cd frontend/maagi-ui
npm run test:unit              # Run unit tests
npm run test:e2e              # Run E2E tests
npm run test:e2e:ui           # Run E2E in UI mode

# Performance tests
k6 run test/load/onboarding_load_test.js
```

### CI/CD Pipeline
- Automated on every PR
- Full test suite on main branch
- Nightly performance tests
- Weekly security scans

---

**Document Version**: 1.0
**Last Updated**: 2025-10-04
**Author**: QA Team
