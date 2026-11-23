/**
 * Onboarding Types for Agency Onboarding Flow
 * Phase 1 (Week 1) - Magic Link Authentication & Setup Wizard
 */

export interface SetupPreferences {
  teamSize: 'solo' | '2-10' | '10+'
  hasMigrationData: boolean
  previousSystem?: string
  estimatedOwners?: number
  estimatedProperties?: number
}

export interface AgencyBasics {
  agencyName: string
  firstName: string
  lastName: string
}

export interface OnboardingState {
  stage: string
  completedSteps: string[]
  pendingSteps: string[]
  progressPercentage: number
}

export interface MagicLinkRequestPayload {
  email: string
  tenantId: string
}

export interface MagicLinkVerifyPayload {
  token: string
}

export interface MagicLinkRequestResponse {
  message: string
}

export interface MagicLinkVerifyResponse {
  accessToken: string
  refreshToken?: string
  user: any
  expiresIn?: number
  tenantName?: string
}

export type OnboardingStep =
  | 'welcome'
  | 'auth_method'
  | 'agency_basics'
  | 'plan_selection'
  | 'team_size'
  | 'setup_preferences'
  | 'complete'

export type AuthMethod =
  | 'magic_link'
  | 'passkey'
  | 'oauth'
  | 'password'

export type SubscriptionPlan =
  | 'starter'
  | 'professional'
  | 'enterprise'

export interface SetupWizardState {
  currentStep: OnboardingStep
  completedSteps: OnboardingStep[]
  agencyBasics?: AgencyBasics
  selectedPlan?: SubscriptionPlan
  setupPreferences?: SetupPreferences
}

/**
 * Async Wizard Signup Response Types (SSE-based provisioning)
 */

export interface WizardSignupInitiatedResponse {
  correlationId: string
  tenantId: string
  statusUrl: string
  streamUrl: string
  message: string
}

export interface WizardStatusResponse {
  status: 'provisioning' | 'completed' | 'failed'
  tenantId: string
  message: string
  progress: number
  user?: any
  accessToken?: string
  refreshToken?: string
  expiresIn?: number
  tokenType?: string
}

export interface WizardProgressEvent extends CustomEvent {
  detail: {
    status: 'provisioning' | 'completed' | 'failed'
    progress: number
    message: string
    data?: WizardStatusResponse
  }
}

/**
 * User Onboarding Progress Types (Post-Signup Dashboard Onboarding)
 * Tracks individual user progress through onboarding milestones
 */

export type UserOnboardingStep =
  | 'welcome'
  | 'team_invitation'
  | 'first_owner'
  | 'first_property'
  | 'first_lease'
  | 'complete'

export type TeamSize = 'solo' | '2-10' | '10+'

export interface OnboardingMilestones {
  teamInvited?: boolean
  firstOwnerAdded?: boolean
  firstPropertyAdded?: boolean
  firstLeaseCreated?: boolean
  subscriptionSetup?: boolean
}

export interface UserOnboardingProgress {
  userId: string
  tenantId: string
  completed: boolean
  dismissed: boolean
  currentStep: UserOnboardingStep
  teamSize: TeamSize
  hasMigrationData: boolean
  milestones: OnboardingMilestones
  completionPercentage: number
  nextRecommendedStep?: UserOnboardingStep
  createdAt: string
  updatedAt: string
  completedAt?: string
  dismissedAt?: string
}

export interface InitializeOnboardingRequest {
  teamSize: TeamSize
  hasMigrationData: boolean
}

export interface UpdateCurrentStepRequest {
  currentStep: UserOnboardingStep
}

export interface UpdateMilestonesRequest {
  milestones: OnboardingMilestones
}

export interface OnboardingCompletionStats {
  total: number
  completed: number
  inProgress: number
  dismissed: number
  completionRate: number
  byStep: Record<string, number>
  byTeamSize: Record<string, number>
}
