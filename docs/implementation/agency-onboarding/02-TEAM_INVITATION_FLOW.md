# Team Invitation Flow Implementation Plan

## Overview
Implement comprehensive team invitation system allowing agency admins to invite multiple team members with role assignments, track invitation status, and manage team onboarding through email-based invitations.

## Related Proposal
Reference: `docs/proposals/agency-onboarding/13-AGENCY_ONBOARDING_FINAL_V2.md`
- Feature 1: Team Invitation Flow
- Role-Based Workflow After Setup

---

## Feature Requirements

### 1. Bulk Team Invitation Modal

**Trigger Points**:
- Primary CTA on dashboard (team-first workflow)
- "Invite Team" button in top navigation
- Team management page

**Modal Flow**:
```
Step 1: Enter Email Addresses
↓
Step 2: Assign Roles & Permissions
↓
Step 3: Customize Invitation Message (Optional)
↓
Step 4: Review & Send
↓
Success Confirmation
```

**Supported Roles**:
- **Property Manager**: Can add owners, properties, leases
- **Finance Manager**: Can manage invoices, payments, reports
- **Leasing Agent**: Can create leases, communicate with prospects
- **Maintenance Coordinator**: Can manage work orders, vendors
- **Agency Admin**: Full access (restricted - requires approval)

### 2. Invitation Data Model

```typescript
interface TeamInvitation {
  id: string
  tenantId: string
  invitedBy: string // User ID of inviter
  email: string
  role: string
  roleDisplayName: string
  permissions: string[]

  firstName?: string // Optional - pre-fill if known
  lastName?: string
  customMessage?: string

  status: 'pending' | 'accepted' | 'expired' | 'revoked'
  token: string // Secure invitation token
  expiresAt: Date
  acceptedAt?: Date
  revokedAt?: Date

  createdAt: Date
  updatedAt: Date
}

interface BulkInvitationRequest {
  invitations: {
    email: string
    role: string
    firstName?: string
    lastName?: string
  }[]
  sendEmail: boolean
  customMessage?: string
}

interface BulkInvitationResponse {
  invitationsSent: number
  pendingInvitations: TeamInvitation[]
  errors?: {
    email: string
    error: string
  }[]
}
```

### 3. Invitation Acceptance Flow

**Email Content**:
```
Subject: Join [Agency Name] on MAAGI

Hi there!

[Admin Name] has invited you to join [Agency Name] on MAAGI as a [Role].

[Custom Message from Admin - if provided]

You'll be able to:
• [List of key permissions based on role]

Click below to accept your invitation:

[Accept Invitation Button] → /invite/accept?token=abc123

This invitation expires in 7 days.

---
Have questions? Reply to this email to reach the team.
```

**Acceptance Landing Page** (`/invite/accept?token=abc123`):
1. Validate token (not expired, not already used)
2. Show invitation details (agency name, role, inviter)
3. Offer authentication options:
   - Magic link (email)
   - Passkey (if supported)
   - Google/Microsoft OAuth
   - Password
4. Create user account linked to tenant
5. Redirect to dashboard with onboarding (role-specific)

---

## Implementation Details

### Frontend Components

#### 1. Team Invitation Modal
**File**: `frontend/maagi-ui/src/components/team/TeamInvitationModal.vue`

```vue
<template>
  <Modal :open="isOpen" @close="handleClose" size="large">
    <template #header>
      <h2 class="text-xl font-semibold">Invite Your Team</h2>
      <p class="text-sm text-gray-600">Build your team to delegate work</p>
    </template>

    <template #body>
      <!-- Step 1: Email Input -->
      <div v-if="currentStep === 1" class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700">
            Email addresses
          </label>
          <textarea
            v-model="emailInput"
            rows="4"
            class="mt-1 block w-full rounded-md border-gray-300"
            placeholder="jane@acme.com, mike@acme.com, sarah@acme.com"
          />
          <p class="mt-1 text-sm text-gray-500">
            Separate multiple emails with commas or line breaks
          </p>
        </div>

        <div v-if="parsedEmails.length > 0" class="bg-blue-50 p-3 rounded-md">
          <p class="text-sm font-medium text-blue-900">
            {{ parsedEmails.length }} team member(s) to invite
          </p>
          <ul class="mt-2 space-y-1">
            <li v-for="email in parsedEmails" :key="email" class="text-sm text-blue-700">
              ✓ {{ email }}
            </li>
          </ul>
        </div>
      </div>

      <!-- Step 2: Role Assignment -->
      <div v-else-if="currentStep === 2" class="space-y-4">
        <p class="text-sm text-gray-600">Assign roles to your team members</p>

        <div v-for="(member, index) in invitations" :key="index" class="border rounded-lg p-4">
          <div class="flex items-center justify-between">
            <span class="font-medium">{{ member.email }}</span>
            <button
              @click="removeInvitation(index)"
              class="text-red-600 hover:text-red-800 text-sm"
            >
              Remove
            </button>
          </div>

          <div class="mt-3 grid grid-cols-2 gap-3">
            <div>
              <label class="block text-sm text-gray-700">First Name (optional)</label>
              <input
                v-model="member.firstName"
                type="text"
                class="mt-1 block w-full rounded-md border-gray-300"
              />
            </div>
            <div>
              <label class="block text-sm text-gray-700">Last Name (optional)</label>
              <input
                v-model="member.lastName"
                type="text"
                class="mt-1 block w-full rounded-md border-gray-300"
              />
            </div>
          </div>

          <div class="mt-3">
            <label class="block text-sm font-medium text-gray-700">Role</label>
            <select
              v-model="member.role"
              class="mt-1 block w-full rounded-md border-gray-300"
            >
              <option value="property_manager">Property Manager</option>
              <option value="finance_manager">Finance Manager</option>
              <option value="leasing_agent">Leasing Agent</option>
              <option value="maintenance_coordinator">Maintenance Coordinator</option>
            </select>

            <div class="mt-2 text-sm text-gray-600">
              <p class="font-medium">Permissions:</p>
              <ul class="mt-1 space-y-1">
                <li v-for="perm in getRolePermissions(member.role)" :key="perm">
                  • {{ perm }}
                </li>
              </ul>
            </div>
          </div>
        </div>
      </div>

      <!-- Step 3: Custom Message (Optional) -->
      <div v-else-if="currentStep === 3" class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700">
            Custom Message (Optional)
          </label>
          <textarea
            v-model="customMessage"
            rows="4"
            class="mt-1 block w-full rounded-md border-gray-300"
            placeholder="Add a personal message to your invitation email..."
          />
          <p class="mt-1 text-sm text-gray-500">
            This will be included in the invitation email
          </p>
        </div>
      </div>

      <!-- Step 4: Review -->
      <div v-else-if="currentStep === 4" class="space-y-4">
        <div class="bg-green-50 p-4 rounded-md">
          <h3 class="font-medium text-green-900">Ready to Send Invitations</h3>
          <p class="mt-1 text-sm text-green-700">
            {{ invitations.length }} team member(s) will receive invitation emails
          </p>
        </div>

        <div class="space-y-3">
          <div v-for="(member, index) in invitations" :key="index" class="flex justify-between items-center p-3 bg-gray-50 rounded-md">
            <div>
              <p class="font-medium">{{ member.email }}</p>
              <p class="text-sm text-gray-600">{{ getRoleDisplayName(member.role) }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="isLoading" class="text-center py-8">
        <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
        <p class="mt-2 text-sm text-gray-600">Sending invitations...</p>
      </div>

      <!-- Success State -->
      <div v-if="showSuccess" class="text-center py-8">
        <div class="text-green-600 text-6xl mb-4">✅</div>
        <h3 class="text-lg font-semibold text-gray-900">Invitations Sent!</h3>
        <p class="mt-2 text-gray-600">
          {{ invitationsSent }} team member(s) will receive their invitation emails shortly.
        </p>

        <div class="mt-6 space-y-2">
          <button @click="handleNextSteps('import')" class="btn-primary w-full">
            📊 Import Your Data →
          </button>
          <button @click="handleNextSteps('dashboard')" class="btn-secondary w-full">
            Go to Dashboard
          </button>
        </div>
      </div>
    </template>

    <template #footer v-if="!showSuccess && !isLoading">
      <div class="flex justify-between">
        <button
          v-if="currentStep > 1"
          @click="previousStep"
          class="btn-secondary"
        >
          ← Back
        </button>
        <div class="flex-1"></div>
        <button
          v-if="currentStep < 4"
          @click="nextStep"
          :disabled="!canProceed"
          class="btn-primary"
        >
          Next →
        </button>
        <button
          v-else
          @click="sendInvitations"
          class="btn-primary"
        >
          Send Invitations
        </button>
      </div>
    </template>
  </Modal>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { teamService } from '@/services/team.service'

const props = defineProps<{
  isOpen: boolean
}>()

const emit = defineEmits<{
  close: []
  success: [invitations: TeamInvitation[]]
}>()

const router = useRouter()
const currentStep = ref(1)
const emailInput = ref('')
const invitations = ref<Array<{ email: string; firstName?: string; lastName?: string; role: string }>>([])
const customMessage = ref('')
const isLoading = ref(false)
const showSuccess = ref(false)
const invitationsSent = ref(0)

const parsedEmails = computed(() => {
  return emailInput.value
    .split(/[,\n]/)
    .map(e => e.trim())
    .filter(e => e && isValidEmail(e))
})

const canProceed = computed(() => {
  if (currentStep.value === 1) return parsedEmails.value.length > 0
  if (currentStep.value === 2) return invitations.value.every(i => i.role)
  return true
})

function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)
}

function nextStep() {
  if (currentStep.value === 1) {
    // Parse emails and create invitation objects
    invitations.value = parsedEmails.value.map(email => ({
      email,
      firstName: '',
      lastName: '',
      role: 'property_manager' // Default role
    }))
  }
  currentStep.value++
}

function previousStep() {
  currentStep.value--
}

function removeInvitation(index: number) {
  invitations.value.splice(index, 1)
}

function getRolePermissions(role: string): string[] {
  const permissions: Record<string, string[]> = {
    property_manager: [
      'Add and edit owners',
      'Add and edit properties',
      'Create and manage leases',
      'Communicate with owners/tenants'
    ],
    finance_manager: [
      'Manage invoices and payments',
      'Generate financial reports',
      'Track expenses',
      'View all properties'
    ],
    leasing_agent: [
      'Create lease agreements',
      'Communicate with prospects',
      'Schedule viewings',
      'Process applications'
    ],
    maintenance_coordinator: [
      'Manage work orders',
      'Coordinate with vendors',
      'Track maintenance requests',
      'Schedule repairs'
    ]
  }
  return permissions[role] || []
}

function getRoleDisplayName(role: string): string {
  const names: Record<string, string> = {
    property_manager: 'Property Manager',
    finance_manager: 'Finance Manager',
    leasing_agent: 'Leasing Agent',
    maintenance_coordinator: 'Maintenance Coordinator'
  }
  return names[role] || role
}

async function sendInvitations() {
  isLoading.value = true

  try {
    const response = await teamService.sendBulkInvitations({
      invitations: invitations.value,
      sendEmail: true,
      customMessage: customMessage.value || undefined
    })

    invitationsSent.value = response.invitationsSent
    showSuccess.value = true

    // Update onboarding milestone
    await onboardingService.updateMilestone('teamInvited', true)

    emit('success', response.pendingInvitations)
  } catch (error) {
    console.error('Failed to send invitations:', error)
    // Show error message
  } finally {
    isLoading.value = false
  }
}

function handleNextSteps(action: 'import' | 'dashboard') {
  emit('close')
  if (action === 'import') {
    // Open bulk import modal (to be implemented in 03-BULK_IMPORT_SYSTEM.md)
    emit('openBulkImport')
  } else {
    router.push('/dashboard')
  }
}

function handleClose() {
  if (!showSuccess.value) {
    emit('close')
  }
}
</script>
```

#### 2. Team Service
**File**: `frontend/maagi-ui/src/services/team.service.ts`

```typescript
import type { AxiosInstance } from 'axios'
import { createApiClient, handleApiResponse } from './apiClient'

class TeamService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient()
  }

  /**
   * Send bulk team invitations
   */
  async sendBulkInvitations(request: BulkInvitationRequest): Promise<BulkInvitationResponse> {
    try {
      const response = await this.client.post('/users/invitations/bulk', request)
      return handleApiResponse(response)
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to send invitations')
    }
  }

  /**
   * Get pending invitations for current tenant
   */
  async getPendingInvitations(): Promise<TeamInvitation[]> {
    try {
      const response = await this.client.get('/users/invitations/pending')
      return handleApiResponse(response)
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch invitations')
    }
  }

  /**
   * Revoke a pending invitation
   */
  async revokeInvitation(invitationId: string): Promise<void> {
    try {
      await this.client.delete(`/users/invitations/${invitationId}`)
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to revoke invitation')
    }
  }

  /**
   * Resend invitation email
   */
  async resendInvitation(invitationId: string): Promise<void> {
    try {
      await this.client.post(`/users/invitations/${invitationId}/resend`)
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to resend invitation')
    }
  }

  /**
   * Validate invitation token
   */
  async validateInvitation(token: string): Promise<{
    valid: boolean
    invitation?: TeamInvitation
  }> {
    try {
      const response = await this.client.get(`/invitations/validate?token=${token}`, {
        skipAuth: true
      } as any)
      return handleApiResponse(response)
    } catch (error: any) {
      return { valid: false }
    }
  }

  /**
   * Accept invitation and create user account
   */
  async acceptInvitation(token: string, userData: {
    email: string
    firstName: string
    lastName: string
    authMethod: 'magic_link' | 'passkey' | 'oauth' | 'password'
  }): Promise<{ user: User; accessToken: string }> {
    try {
      const response = await this.client.post('/invitations/accept', {
        token,
        ...userData
      }, {
        skipAuth: true
      } as any)
      return handleApiResponse(response)
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to accept invitation')
    }
  }
}

export const teamService = new TeamService()
```

#### 3. Invitation Acceptance Page
**File**: `frontend/maagi-ui/src/views/invitations/AcceptInvitationView.vue`

```vue
<template>
  <div class="min-h-screen bg-gray-50 flex flex-col justify-center py-12 sm:px-6 lg:px-8">
    <!-- Loading State -->
    <div v-if="isValidating" class="sm:mx-auto sm:w-full sm:max-w-md text-center">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">Validating your invitation...</p>
    </div>

    <!-- Invalid/Expired Token -->
    <div v-else-if="!invitationValid" class="sm:mx-auto sm:w-full sm:max-w-md">
      <div class="bg-white py-8 px-4 shadow sm:rounded-lg sm:px-10 text-center">
        <div class="text-red-600 text-6xl mb-4">⚠️</div>
        <h2 class="text-2xl font-bold text-gray-900">Invalid Invitation</h2>
        <p class="mt-2 text-gray-600">
          This invitation link is invalid or has expired.
        </p>
        <p class="mt-4 text-sm text-gray-500">
          Please contact your team administrator for a new invitation.
        </p>
      </div>
    </div>

    <!-- Valid Invitation - Accept Flow -->
    <div v-else class="sm:mx-auto sm:w-full sm:max-w-md">
      <div class="text-center mb-8">
        <h2 class="text-3xl font-bold text-gray-900">Join {{ invitation.tenantName }}</h2>
        <p class="mt-2 text-gray-600">
          {{ invitation.invitedByName }} has invited you to join as a
          <span class="font-semibold">{{ invitation.roleDisplayName }}</span>
        </p>
      </div>

      <div class="bg-white py-8 px-4 shadow sm:rounded-lg sm:px-10">
        <!-- Show role permissions -->
        <div class="mb-6 bg-blue-50 p-4 rounded-md">
          <h3 class="font-medium text-blue-900">Your Permissions:</h3>
          <ul class="mt-2 space-y-1 text-sm text-blue-700">
            <li v-for="perm in invitation.permissions" :key="perm">• {{ perm }}</li>
          </ul>
        </div>

        <!-- User Details Form -->
        <form @submit.prevent="handleAccept" class="space-y-6">
          <div>
            <label class="block text-sm font-medium text-gray-700">Email</label>
            <input
              type="email"
              :value="invitation.email"
              disabled
              class="mt-1 block w-full rounded-md border-gray-300 bg-gray-50"
            />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-sm font-medium text-gray-700">First Name</label>
              <input
                v-model="userData.firstName"
                type="text"
                required
                class="mt-1 block w-full rounded-md border-gray-300"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">Last Name</label>
              <input
                v-model="userData.lastName"
                type="text"
                required
                class="mt-1 block w-full rounded-md border-gray-300"
              />
            </div>
          </div>

          <!-- Authentication Method Selection -->
          <div class="space-y-3">
            <label class="block text-sm font-medium text-gray-700">
              Choose how you want to sign in:
            </label>

            <button
              type="button"
              @click="selectAuthMethod('magic_link')"
              class="w-full flex items-center justify-center px-4 py-3 border rounded-md hover:bg-gray-50"
              :class="{ 'border-primary-600 bg-primary-50': userData.authMethod === 'magic_link' }"
            >
              <span class="mr-2">📧</span>
              Magic Link (No Password)
            </button>

            <button
              type="button"
              @click="selectAuthMethod('passkey')"
              class="w-full flex items-center justify-center px-4 py-3 border rounded-md hover:bg-gray-50"
              :class="{ 'border-primary-600 bg-primary-50': userData.authMethod === 'passkey' }"
            >
              <span class="mr-2">🔐</span>
              Passkey (Face ID / Touch ID)
            </button>
          </div>

          <button
            type="submit"
            :disabled="isAccepting"
            class="w-full btn-primary"
          >
            {{ isAccepting ? 'Creating Account...' : 'Accept Invitation & Join' }}
          </button>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { teamService } from '@/services/team.service'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const isValidating = ref(true)
const invitationValid = ref(false)
const invitation = ref<any>(null)
const isAccepting = ref(false)

const userData = ref({
  firstName: '',
  lastName: '',
  authMethod: 'magic_link' as 'magic_link' | 'passkey'
})

onMounted(async () => {
  const token = route.query.token as string
  if (!token) {
    invitationValid.value = false
    isValidating.value = false
    return
  }

  try {
    const result = await teamService.validateInvitation(token)
    invitationValid.value = result.valid
    invitation.value = result.invitation

    // Pre-fill names if provided
    if (invitation.value?.firstName) {
      userData.value.firstName = invitation.value.firstName
    }
    if (invitation.value?.lastName) {
      userData.value.lastName = invitation.value.lastName
    }
  } catch (error) {
    invitationValid.value = false
  } finally {
    isValidating.value = false
  }
})

function selectAuthMethod(method: 'magic_link' | 'passkey') {
  userData.value.authMethod = method
}

async function handleAccept() {
  isAccepting.value = true

  try {
    const token = route.query.token as string
    const response = await teamService.acceptInvitation(token, {
      email: invitation.value.email,
      ...userData.value
    })

    // Store auth tokens
    authStore.setToken(response.accessToken)
    authStore.setUser(response.user)

    // Redirect to dashboard
    router.push('/dashboard')
  } catch (error: any) {
    console.error('Failed to accept invitation:', error)
    // Show error message
  } finally {
    isAccepting.value = false
  }
}
</script>
```

### Backend Implementation

#### 1. Team Invitation Domain Model
**File**: `internal/modules/auth/domain/team_invitation.go`

```go
package domain

import (
    "time"
    "crypto/rand"
    "encoding/base64"
    "github.com/google/uuid"
)

type InvitationStatus string

const (
    InvitationStatusPending  InvitationStatus = "pending"
    InvitationStatusAccepted InvitationStatus = "accepted"
    InvitationStatusExpired  InvitationStatus = "expired"
    InvitationStatusRevoked  InvitationStatus = "revoked"
)

type TeamInvitation struct {
    ID              uuid.UUID        `json:"id"`
    TenantID        uuid.UUID        `json:"tenant_id"`
    InvitedBy       uuid.UUID        `json:"invited_by"`
    Email           string           `json:"email"`
    Role            string           `json:"role"`
    RoleDisplayName string           `json:"role_display_name"`
    Permissions     []string         `json:"permissions"`
    FirstName       *string          `json:"first_name,omitempty"`
    LastName        *string          `json:"last_name,omitempty"`
    CustomMessage   *string          `json:"custom_message,omitempty"`
    Status          InvitationStatus `json:"status"`
    Token           string           `json:"token"`
    ExpiresAt       time.Time        `json:"expires_at"`
    AcceptedAt      *time.Time       `json:"accepted_at,omitempty"`
    RevokedAt       *time.Time       `json:"revoked_at,omitempty"`
    CreatedAt       time.Time        `json:"created_at"`
    UpdatedAt       time.Time        `json:"updated_at"`
}

// Business logic methods
func NewTeamInvitation(tenantID, invitedBy uuid.UUID, email, role string, permissions []string) (*TeamInvitation, error) {
    token, err := generateSecureToken(32)
    if err != nil {
        return nil, err
    }

    return &TeamInvitation{
        ID:              uuid.New(),
        TenantID:        tenantID,
        InvitedBy:       invitedBy,
        Email:           email,
        Role:            role,
        RoleDisplayName: getRoleDisplayName(role),
        Permissions:     permissions,
        Status:          InvitationStatusPending,
        Token:           token,
        ExpiresAt:       time.Now().Add(7 * 24 * time.Hour), // 7 days
        CreatedAt:       time.Now(),
        UpdatedAt:       time.Now(),
    }, nil
}

func (i *TeamInvitation) IsValid() bool {
    return i.Status == InvitationStatusPending && time.Now().Before(i.ExpiresAt)
}

func (i *TeamInvitation) IsExpired() bool {
    return time.Now().After(i.ExpiresAt)
}

func (i *TeamInvitation) MarkAsAccepted() {
    now := time.Now()
    i.Status = InvitationStatusAccepted
    i.AcceptedAt = &now
    i.UpdatedAt = now
}

func (i *TeamInvitation) Revoke() error {
    if i.Status != InvitationStatusPending {
        return ErrInvitationAlreadyProcessed
    }

    now := time.Now()
    i.Status = InvitationStatusRevoked
    i.RevokedAt = &now
    i.UpdatedAt = now
    return nil
}

func (i *TeamInvitation) UpdateExpiry() {
    // Check and update status if expired
    if i.IsExpired() && i.Status == InvitationStatusPending {
        i.Status = InvitationStatusExpired
        i.UpdatedAt = time.Now()
    }
}

func generateSecureToken(length int) (string, error) {
    bytes := make([]byte, length)
    if _, err := rand.Read(bytes); err != nil {
        return "", err
    }
    return base64.URLEncoding.EncodeToString(bytes), nil
}

func getRoleDisplayName(role string) string {
    displayNames := map[string]string{
        "property_manager":        "Property Manager",
        "finance_manager":         "Finance Manager",
        "leasing_agent":           "Leasing Agent",
        "maintenance_coordinator": "Maintenance Coordinator",
        "agency_admin":            "Agency Administrator",
    }
    if name, ok := displayNames[role]; ok {
        return name
    }
    return role
}
```

#### 2. Team Invitation Service
**File**: `internal/modules/auth/application/services/team_invitation_service.go`

```go
package services

import (
    "context"
    "fmt"
    "github.com/google/uuid"
)

type TeamInvitationService struct {
    invitationRepo domain.TeamInvitationRepository
    userRepo       domain.UserRepository
    emailService   *EmailService
    roleService    *RoleService
}

func NewTeamInvitationService(
    invitationRepo domain.TeamInvitationRepository,
    userRepo domain.UserRepository,
    emailService *EmailService,
    roleService *RoleService,
) *TeamInvitationService {
    return &TeamInvitationService{
        invitationRepo: invitationRepo,
        userRepo:       userRepo,
        emailService:   emailService,
        roleService:    roleService,
    }
}

type BulkInvitationRequest struct {
    Invitations []struct {
        Email     string  `json:"email" binding:"required,email"`
        Role      string  `json:"role" binding:"required"`
        FirstName *string `json:"first_name"`
        LastName  *string `json:"last_name"`
    } `json:"invitations" binding:"required,min=1,max=20"`
    SendEmail     bool    `json:"send_email"`
    CustomMessage *string `json:"custom_message"`
}

type BulkInvitationResponse struct {
    InvitationsSent     int                          `json:"invitations_sent"`
    PendingInvitations  []*domain.TeamInvitation     `json:"pending_invitations"`
    Errors              []map[string]string          `json:"errors,omitempty"`
}

func (s *TeamInvitationService) SendBulkInvitations(
    ctx context.Context,
    tenantID, invitedBy uuid.UUID,
    req *BulkInvitationRequest,
) (*BulkInvitationResponse, error) {
    response := &BulkInvitationResponse{
        PendingInvitations: make([]*domain.TeamInvitation, 0),
        Errors:             make([]map[string]string, 0),
    }

    for _, invReq := range req.Invitations {
        // Check if user already exists
        existingUser, _ := s.userRepo.FindByEmail(ctx, invReq.Email)
        if existingUser != nil {
            response.Errors = append(response.Errors, map[string]string{
                "email": invReq.Email,
                "error": "User already exists in this tenant",
            })
            continue
        }

        // Check if invitation already exists
        existing, _ := s.invitationRepo.FindByEmailAndTenant(ctx, invReq.Email, tenantID)
        if existing != nil && existing.IsValid() {
            response.Errors = append(response.Errors, map[string]string{
                "email": invReq.Email,
                "error": "Pending invitation already exists",
            })
            continue
        }

        // Get role permissions
        permissions, err := s.roleService.GetRolePermissions(ctx, invReq.Role)
        if err != nil {
            response.Errors = append(response.Errors, map[string]string{
                "email": invReq.Email,
                "error": fmt.Sprintf("Invalid role: %s", invReq.Role),
            })
            continue
        }

        // Create invitation
        invitation, err := domain.NewTeamInvitation(
            tenantID,
            invitedBy,
            invReq.Email,
            invReq.Role,
            permissions,
        )
        if err != nil {
            response.Errors = append(response.Errors, map[string]string{
                "email": invReq.Email,
                "error": "Failed to create invitation",
            })
            continue
        }

        invitation.FirstName = invReq.FirstName
        invitation.LastName = invReq.LastName
        invitation.CustomMessage = req.CustomMessage

        // Save invitation
        if err := s.invitationRepo.Create(ctx, invitation); err != nil {
            response.Errors = append(response.Errors, map[string]string{
                "email": invReq.Email,
                "error": "Failed to save invitation",
            })
            continue
        }

        // Send email if requested
        if req.SendEmail {
            if err := s.sendInvitationEmail(ctx, invitation, invitedBy); err != nil {
                // Log error but don't fail the invitation
                fmt.Printf("Failed to send invitation email to %s: %v\n", invReq.Email, err)
            }
        }

        response.PendingInvitations = append(response.PendingInvitations, invitation)
        response.InvitationsSent++
    }

    return response, nil
}

func (s *TeamInvitationService) sendInvitationEmail(
    ctx context.Context,
    invitation *domain.TeamInvitation,
    invitedBy uuid.UUID,
) error {
    // Get inviter details
    inviter, err := s.userRepo.FindByID(ctx, invitedBy)
    if err != nil {
        return err
    }

    // Get tenant details
    // ... (fetch tenant name)

    // Build invitation URL
    invitationURL := fmt.Sprintf("%s/invite/accept?token=%s",
        os.Getenv("APP_URL"),
        invitation.Token,
    )

    // Send email
    return s.emailService.SendInvitationEmail(
        invitation.Email,
        inviter.FullName(),
        "Acme Property", // Replace with actual tenant name
        invitation.RoleDisplayName,
        invitation.CustomMessage,
        invitationURL,
        invitation.ExpiresAt,
    )
}

func (s *TeamInvitationService) ValidateInvitation(
    ctx context.Context,
    token string,
) (*domain.TeamInvitation, error) {
    invitation, err := s.invitationRepo.FindByToken(ctx, token)
    if err != nil {
        return nil, ErrInvitationNotFound
    }

    // Update expiry status if needed
    invitation.UpdateExpiry()
    if invitation.Status == InvitationStatusExpired {
        s.invitationRepo.Update(ctx, invitation)
    }

    if !invitation.IsValid() {
        return nil, ErrInvitationInvalid
    }

    return invitation, nil
}

func (s *TeamInvitationService) AcceptInvitation(
    ctx context.Context,
    token string,
    userData *domain.User,
) (*domain.User, error) {
    // Validate invitation
    invitation, err := s.ValidateInvitation(ctx, token)
    if err != nil {
        return nil, err
    }

    // Create user account
    user, err := s.userRepo.Create(ctx, userData)
    if err != nil {
        return nil, err
    }

    // Assign role to user
    if err := s.roleService.AssignRole(ctx, user.ID, invitation.Role); err != nil {
        return nil, err
    }

    // Mark invitation as accepted
    invitation.MarkAsAccepted()
    if err := s.invitationRepo.Update(ctx, invitation); err != nil {
        return nil, err
    }

    return user, nil
}
```

#### 3. Database Migration
**File**: `internal/infrastructure/database/migrations/20251011000002_add_team_invitations.sql`

```sql
-- Migration: Add team invitations table
-- Purpose: Support bulk team invitation system with role-based access
-- Date: 2025-10-11

CREATE TABLE IF NOT EXISTS user_management.team_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id) ON DELETE CASCADE,
    invited_by UUID NOT NULL REFERENCES user_management.users(id),

    -- Invitation details
    email VARCHAR(255) NOT NULL,
    role VARCHAR(100) NOT NULL,
    role_display_name VARCHAR(255) NOT NULL,
    permissions JSONB DEFAULT '[]'::jsonb,

    -- Optional pre-fill data
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    custom_message TEXT,

    -- Status tracking
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    token VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    accepted_at TIMESTAMP WITH TIME ZONE,
    revoked_at TIMESTAMP WITH TIME ZONE,

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    CONSTRAINT valid_status CHECK (status IN ('pending', 'accepted', 'expired', 'revoked')),
    CONSTRAINT unique_pending_invitation UNIQUE (tenant_id, email, status)
);

-- Indexes
CREATE INDEX idx_team_invitations_tenant_id ON user_management.team_invitations(tenant_id);
CREATE INDEX idx_team_invitations_email ON user_management.team_invitations(email);
CREATE INDEX idx_team_invitations_token ON user_management.team_invitations(token);
CREATE INDEX idx_team_invitations_status ON user_management.team_invitations(status);
CREATE INDEX idx_team_invitations_expires_at ON user_management.team_invitations(expires_at);

-- Comments
COMMENT ON TABLE user_management.team_invitations IS 'Stores team member invitations with role assignments';
COMMENT ON COLUMN user_management.team_invitations.token IS 'Secure token for invitation acceptance URL';
COMMENT ON COLUMN user_management.team_invitations.expires_at IS 'Invitation expiry timestamp (typically 7 days)';
```

---

## Testing Plan

### Unit Tests
```typescript
// Frontend
describe('TeamInvitationModal', () => {
  it('parses comma-separated emails correctly', () => {
    const emails = 'jane@test.com, mike@test.com, sarah@test.com'
    const parsed = parseEmails(emails)
    expect(parsed).toEqual(['jane@test.com', 'mike@test.com', 'sarah@test.com'])
  })

  it('validates email format', () => {
    expect(isValidEmail('test@example.com')).toBe(true)
    expect(isValidEmail('invalid-email')).toBe(false)
  })
})
```

```go
// Backend
func TestTeamInvitation_IsValid(t *testing.T) {
    invitation := &domain.TeamInvitation{
        Status:    domain.InvitationStatusPending,
        ExpiresAt: time.Now().Add(24 * time.Hour),
    }
    assert.True(t, invitation.IsValid())

    expiredInvitation := &domain.TeamInvitation{
        Status:    domain.InvitationStatusPending,
        ExpiresAt: time.Now().Add(-1 * time.Hour),
    }
    assert.False(t, expiredInvitation.IsValid())
}
```

### Integration Tests
```go
func TestTeamInvitationService_SendBulkInvitations(t *testing.T) {
    // Setup
    service := setupTestService(t)
    tenantID := uuid.New()
    invitedBy := uuid.New()

    req := &BulkInvitationRequest{
        Invitations: []struct {
            Email string
            Role  string
        }{
            {Email: "test1@example.com", Role: "property_manager"},
            {Email: "test2@example.com", Role: "finance_manager"},
        },
        SendEmail: false, // Don't actually send emails in test
    }

    // Execute
    response, err := service.SendBulkInvitations(context.Background(), tenantID, invitedBy, req)

    // Assert
    assert.NoError(t, err)
    assert.Equal(t, 2, response.InvitationsSent)
    assert.Len(t, response.PendingInvitations, 2)
}
```

### E2E Tests
```typescript
test('complete team invitation flow', async ({ page }) => {
  // Admin sends invitation
  await page.goto('/dashboard')
  await page.click('[data-testid="invite-team-button"]')

  await page.fill('[data-testid="email-input"]', 'newmember@test.com')
  await page.click('button:has-text("Next")')

  await page.selectOption('[data-testid="role-select"]', 'property_manager')
  await page.click('button:has-text("Send Invitations")')

  await expect(page.locator('text=Invitations Sent!')).toBeVisible()

  // Get invitation token from database (test helper)
  const token = await getInvitationToken('newmember@test.com')

  // Navigate to invitation acceptance page
  await page.goto(`/invite/accept?token=${token}`)

  await expect(page.locator('text=Join')).toBeVisible()

  // Fill user details
  await page.fill('[name="firstName"]', 'New')
  await page.fill('[name="lastName"]', 'Member')
  await page.click('button:has-text("Magic Link")')
  await page.click('button:has-text("Accept Invitation")')

  // Should redirect to dashboard
  await expect(page).toHaveURL('/dashboard')
})
```

---

## Success Metrics
- **Invitation send success rate**: >99%
- **Email delivery rate**: >95%
- **Invitation acceptance rate**: >70% within 7 days
- **Average acceptance time**: <24 hours
- **Token validation errors**: <1%

---

## Rollout Plan
### Week 1: Backend (Days 1-3)
- Database migration
- Domain models and repositories
- Invitation service with bulk support
- API endpoints

### Week 1: Frontend (Days 4-5)
- Team invitation modal
- Team service
- Dashboard integration

### Week 2: Invitation Acceptance (Days 1-2)
- Validation flow
- Acceptance page
- Auth integration

### Week 2: Email & Testing (Days 3-4)
- Email templates
- Integration tests
- E2E tests

### Week 2: Deploy (Day 5)
- QA and bug fixes
- Feature flag rollout

---

## Related Documents
- Previous: `01-DASHBOARD_PERSONALIZATION.md`
- Next: `03-BULK_IMPORT_SYSTEM.md`
- Reference: `04-IMPLEMENTATION_ROADMAP.md`
