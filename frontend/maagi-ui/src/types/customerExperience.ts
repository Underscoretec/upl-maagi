/**
 * MAAGI Customer Experience Platform Types
 * Phase 2: Customer Experience Platform
 * 
 * This file contains all TypeScript interfaces and types for the customer experience system,
 * including tenant onboarding, communication center, notifications, and portal management.
 */

import type { Money } from './api'

// ===== TENANT ONBOARDING SYSTEM =====

export interface TenantOnboardingWorkflow {
  id: string
  tenantId: string
  propertyId: string
  ownerId: string
  
  // Workflow configuration
  workflowTemplate: OnboardingTemplate
  currentStep: OnboardingStep
  totalSteps: number
  completedSteps: number
  
  // Status and progress
  status: OnboardingStatus
  startedAt: string
  completedAt?: string
  estimatedCompletionDate: string
  
  // Data collection
  collectedData: OnboardingData
  requiredDocuments: DocumentRequirement[]
  submittedDocuments: SubmittedDocument[]
  
  // Communication
  messages: OnboardingMessage[]
  reminders: OnboardingReminder[]
  
  // Metadata
  createdAt: string
  updatedAt: string
  createdBy: string
}

export type OnboardingStatus = 
  | 'NOT_STARTED'
  | 'IN_PROGRESS'
  | 'PENDING_REVIEW'
  | 'PENDING_APPROVAL'
  | 'COMPLETED'
  | 'CANCELLED'
  | 'EXPIRED'

export interface OnboardingTemplate {
  id: string
  name: string
  description: string
  version: string
  
  // Steps configuration
  steps: OnboardingStepDefinition[]
  estimatedDuration: number // in days
  
  // Requirements
  documentRequirements: DocumentType[]
  dataRequirements: DataRequirement[]
  
  // Notifications
  automaticReminders: ReminderConfiguration[]
  
  // Settings
  isActive: boolean
  isDefault: boolean
  
  // Metadata
  createdAt: string
  updatedAt: string
  createdBy: string
}

export interface OnboardingStep {
  id: string
  stepDefinitionId: string
  workflowId: string
  
  // Step information
  title: string
  description: string
  type: StepType
  order: number
  
  // Status and timing
  status: StepStatus
  startedAt?: string
  completedAt?: string
  dueDate?: string
  
  // Data and requirements
  requiredData: string[]
  requiredDocuments: string[]
  submittedData: Record<string, any>
  
  // Validation
  validationRules: ValidationRule[]
  isValid: boolean
  validationErrors: string[]
  
  // Metadata
  createdAt: string
  updatedAt: string
}

export type StepType = 
  | 'DATA_COLLECTION'
  | 'DOCUMENT_UPLOAD'
  | 'VERIFICATION'
  | 'APPROVAL'
  | 'NOTIFICATION'
  | 'EXTERNAL_ACTION'

export type StepStatus = 
  | 'PENDING'
  | 'IN_PROGRESS'
  | 'COMPLETED'
  | 'SKIPPED'
  | 'FAILED'

export interface OnboardingStepDefinition {
  id: string
  title: string
  description: string
  type: StepType
  order: number
  
  // Requirements
  requiredData: DataRequirement[]
  requiredDocuments: DocumentType[]
  
  // Configuration
  isRequired: boolean
  canSkip: boolean
  autoAdvance: boolean
  
  // Validation
  validationRules: ValidationRule[]
  
  // Instructions
  instructions: string
  helpText?: string
  exampleData?: Record<string, any>
}

export interface OnboardingData {
  personalInfo: {
    firstName: string
    lastName: string
    email: string
    phone: string
    dateOfBirth?: string
    nationality?: string
  }
  
  emergencyContact: {
    name: string
    relationship: string
    phone: string
    email?: string
  }
  
  employmentInfo: {
    employer?: string
    position?: string
    monthlyIncome?: Money
    employmentType?: 'FULL_TIME' | 'PART_TIME' | 'SELF_EMPLOYED' | 'UNEMPLOYED' | 'STUDENT' | 'RETIRED'
  }
  
  bankingInfo: {
    bankName?: string
    accountHolder?: string
    iban?: string
    bic?: string
  }
  
  preferences: {
    preferredLanguage: string
    communicationMethod: 'EMAIL' | 'SMS' | 'PHONE' | 'APP'
    newsletterOptIn: boolean
    marketingOptIn: boolean
  }
  
  additionalData: Record<string, any>
}

// ===== COMMUNICATION SYSTEM =====

export interface CommunicationCenter {
  id: string
  tenantId: string
  
  // Communication channels
  channels: CommunicationChannel[]
  activeChannel: CommunicationChannel | null
  
  // Messages and threads
  conversations: Conversation[]
  unreadCount: number
  
  // Preferences
  preferences: CommunicationPreferences
  
  // Status
  isOnline: boolean
  lastSeenAt: string
  
  // Metadata
  createdAt: string
  updatedAt: string
}

export interface CommunicationChannel {
  id: string
  type: ChannelType
  name: string
  description: string
  
  // Participants
  participants: Participant[]
  
  // Channel settings
  isActive: boolean
  isPrivate: boolean
  allowFileSharing: boolean
  allowNotifications: boolean
  
  // Statistics
  messageCount: number
  lastMessageAt?: string
  
  // Metadata
  createdAt: string
  updatedAt: string
  createdBy: string
}

export type ChannelType = 
  | 'DIRECT_MESSAGE'
  | 'GROUP_CHAT'
  | 'SUPPORT_TICKET'
  | 'ANNOUNCEMENT'
  | 'MAINTENANCE_ALERT'

export interface Conversation {
  id: string
  channelId: string
  subject: string
  
  // Messages
  messages: Message[]
  messageCount: number
  
  // Participants
  participants: Participant[]
  
  // Status
  status: ConversationStatus
  priority: MessagePriority
  
  // Threading
  parentConversationId?: string
  isThread: boolean
  
  // Timing
  lastMessageAt: string
  createdAt: string
  updatedAt: string
}

export type ConversationStatus = 
  | 'OPEN'
  | 'RESOLVED'
  | 'CLOSED'
  | 'PENDING'
  | 'ESCALATED'

export interface Message {
  id: string
  conversationId: string
  senderId: string
  senderType: 'TENANT' | 'OWNER' | 'MANAGER' | 'SYSTEM'
  
  // Content
  content: string
  messageType: MessageType
  priority: MessagePriority
  
  // Attachments
  attachments: MessageAttachment[]
  
  // Status
  status: MessageStatus
  deliveredAt?: string
  readAt?: string
  
  // Threading
  replyToMessageId?: string
  
  // Metadata
  createdAt: string
  updatedAt: string
  editedAt?: string
  deletedAt?: string
}

export type MessageType = 
  | 'TEXT'
  | 'HTML'
  | 'DOCUMENT'
  | 'IMAGE'
  | 'VIDEO'
  | 'AUDIO'
  | 'SYSTEM_NOTIFICATION'
  | 'AUTOMATED_REMINDER'

export type MessagePriority = 'LOW' | 'NORMAL' | 'HIGH' | 'URGENT'

export type MessageStatus = 
  | 'SENDING'
  | 'SENT'
  | 'DELIVERED'
  | 'READ'
  | 'FAILED'
  | 'DELETED'

export interface MessageAttachment {
  id: string
  fileName: string
  fileType: string
  fileSize: number
  filePath: string
  thumbnailPath?: string
  
  // Metadata
  uploadedAt: string
  uploadedBy: string
}

export interface Participant {
  id: string
  userId: string
  userType: 'TENANT' | 'OWNER' | 'MANAGER' | 'ADMIN'
  
  // Profile information
  firstName: string
  lastName: string
  email: string
  avatar?: string
  
  // Participation
  role: ParticipantRole
  joinedAt: string
  lastSeenAt: string
  
  // Permissions
  canSendMessages: boolean
  canUploadFiles: boolean
  canInviteOthers: boolean
  isOnline: boolean
}

export type ParticipantRole = 
  | 'MEMBER'
  | 'MODERATOR'
  | 'ADMIN'
  | 'OBSERVER'

// ===== NOTIFICATION SYSTEM =====

export interface NotificationCenter {
  id: string
  userId: string
  userType: 'TENANT' | 'OWNER' | 'MANAGER'
  
  // Notifications
  notifications: Notification[]
  unreadCount: number
  
  // Preferences
  preferences: NotificationPreferences
  
  // Channels
  enabledChannels: NotificationChannel[]
  
  // Metadata
  createdAt: string
  updatedAt: string
}

export interface Notification {
  id: string
  userId: string
  
  // Content
  title: string
  message: string
  type: NotificationType
  category: NotificationCategory
  priority: MessagePriority
  
  // Context
  entityType?: string // 'payment', 'property', 'maintenance', etc.
  entityId?: string
  actionUrl?: string
  
  // Status
  status: NotificationStatus
  sentAt: string
  readAt?: string
  clickedAt?: string
  
  // Delivery
  channels: NotificationDelivery[]
  
  // Metadata
  createdAt: string
  updatedAt: string
  expiresAt?: string
}

export type NotificationType = 
  | 'PAYMENT_DUE'
  | 'PAYMENT_RECEIVED'
  | 'MAINTENANCE_REQUEST'
  | 'MAINTENANCE_UPDATE'
  | 'PROPERTY_UPDATE'
  | 'DOCUMENT_REQUIRED'
  | 'MESSAGE_RECEIVED'
  | 'SYSTEM_ALERT'
  | 'REMINDER'
  | 'ANNOUNCEMENT'

export type NotificationCategory = 
  | 'FINANCIAL'
  | 'MAINTENANCE'
  | 'COMMUNICATION'
  | 'SYSTEM'
  | 'MARKETING'

export type NotificationStatus = 
  | 'PENDING'
  | 'SENT'
  | 'DELIVERED'
  | 'READ'
  | 'CLICKED'
  | 'EXPIRED'
  | 'FAILED'

export interface NotificationDelivery {
  channel: NotificationChannel
  status: 'PENDING' | 'SENT' | 'DELIVERED' | 'FAILED'
  sentAt?: string
  deliveredAt?: string
  error?: string
}

export type NotificationChannel = 
  | 'IN_APP'
  | 'EMAIL'
  | 'SMS'
  | 'PUSH'
  | 'WEBHOOK'

export interface NotificationPreferences {
  globalEnabled: boolean
  
  // Channel preferences
  channels: {
    [key in NotificationChannel]: {
      enabled: boolean
      quietHours: QuietHours | null
    }
  }
  
  // Type preferences
  types: {
    [key in NotificationType]: {
      enabled: boolean
      channels: NotificationChannel[]
      frequency: NotificationFrequency
    }
  }
  
  // General settings
  frequency: NotificationFrequency
  language: string
  timezone: string
}

export type NotificationFrequency = 
  | 'IMMEDIATE'
  | 'HOURLY'
  | 'DAILY'
  | 'WEEKLY'
  | 'NEVER'

export interface QuietHours {
  enabled: boolean
  startTime: string // HH:mm format
  endTime: string   // HH:mm format
  timezone: string
}

// ===== PORTAL INTERFACES =====

export interface PortalConfiguration {
  id: string
  tenantId: string
  type: PortalType
  
  // Branding
  branding: PortalBranding
  
  // Features
  enabledFeatures: PortalFeature[]
  customizations: PortalCustomization[]
  
  // Access
  isActive: boolean
  accessUrl: string
  allowRegistration: boolean
  requireApproval: boolean
  
  // Settings
  language: string
  timezone: string
  currency: string
  
  // Metadata
  createdAt: string
  updatedAt: string
  createdBy: string
}

export type PortalType = 'OWNER_PORTAL' | 'TENANT_PORTAL'

export interface PortalBranding {
  companyName: string
  logoUrl?: string
  primaryColor: string
  secondaryColor: string
  backgroundColor: string
  textColor: string
  
  // Custom CSS
  customCss?: string
  
  // Contact information
  contactEmail: string
  contactPhone: string
  supportUrl?: string
}

export type PortalFeature = 
  | 'FINANCIAL_OVERVIEW'
  | 'PAYMENT_HISTORY'
  | 'PROPERTY_DETAILS'
  | 'MAINTENANCE_REQUESTS'
  | 'DOCUMENT_LIBRARY'
  | 'COMMUNICATION_CENTER'
  | 'NOTIFICATIONS'
  | 'PROFILE_MANAGEMENT'
  | 'RENT_PAYMENTS'
  | 'EXPENSE_TRACKING'

export interface PortalCustomization {
  feature: PortalFeature
  configuration: Record<string, any>
  isEnabled: boolean
}

export interface PortalSession {
  id: string
  userId: string
  userType: 'OWNER' | 'TENANT'
  
  // Session information
  sessionToken: string
  refreshToken: string
  expiresAt: string
  
  // Context
  portalId: string
  propertyIds: string[]
  permissions: PortalPermission[]
  
  // Activity
  lastActivityAt: string
  ipAddress: string
  userAgent: string
  
  // Status
  isActive: boolean
  
  // Metadata
  createdAt: string
  updatedAt: string
}

export type PortalPermission = 
  | 'VIEW_FINANCIAL_DATA'
  | 'MAKE_PAYMENTS'
  | 'REQUEST_MAINTENANCE'
  | 'UPLOAD_DOCUMENTS'
  | 'SEND_MESSAGES'
  | 'MANAGE_PROFILE'
  | 'VIEW_PROPERTY_DETAILS'

// ===== DOCUMENT MANAGEMENT =====

export interface DocumentLibrary {
  id: string
  entityId: string // tenant, owner, or property ID
  entityType: 'TENANT' | 'OWNER' | 'PROPERTY'
  
  // Documents
  documents: Document[]
  folders: DocumentFolder[]
  
  // Organization
  categories: DocumentCategory[]
  tags: DocumentTag[]
  
  // Settings
  maxStorageSize: number // in bytes
  currentStorageUsed: number
  allowedFileTypes: string[]
  
  // Permissions
  permissions: DocumentPermission[]
  
  // Metadata
  createdAt: string
  updatedAt: string
}

export interface Document {
  id: string
  libraryId: string
  folderId?: string
  
  // File information
  fileName: string
  originalFileName: string
  fileType: string
  fileSize: number
  filePath: string
  
  // Classification
  category: DocumentCategory
  tags: DocumentTag[]
  
  // Content
  title: string
  description?: string
  
  // Version control
  version: number
  isLatest: boolean
  parentDocumentId?: string
  
  // Access control
  visibility: DocumentVisibility
  permissions: DocumentPermission[]
  
  // Status
  status: DocumentStatus
  
  // Processing
  isProcessed: boolean
  ocrText?: string
  thumbnailPath?: string
  
  // Metadata
  uploadedBy: string
  uploadedAt: string
  lastModifiedBy: string
  lastModifiedAt: string
  
  // Retention
  retentionPolicy?: DocumentRetentionPolicy
  expiresAt?: string
}

export interface DocumentFolder {
  id: string
  libraryId: string
  parentFolderId?: string
  
  // Information
  name: string
  description?: string
  
  // Contents
  documentCount: number
  subfolderCount: number
  
  // Access control
  permissions: DocumentPermission[]
  
  // Metadata
  createdAt: string
  updatedAt: string
  createdBy: string
}

export interface DocumentCategory {
  id: string
  name: string
  description?: string
  color: string
  icon?: string
  
  // Classification
  isRequired: boolean
  isSystemGenerated: boolean
  
  // Metadata
  createdAt: string
  updatedAt: string
}

export interface DocumentTag {
  id: string
  name: string
  color: string
  
  // Usage
  documentCount: number
  
  // Metadata
  createdAt: string
  updatedAt: string
}

export type DocumentVisibility = 'PRIVATE' | 'SHARED' | 'PUBLIC'

export type DocumentStatus = 
  | 'UPLOADING'
  | 'PROCESSING'
  | 'ACTIVE'
  | 'ARCHIVED'
  | 'DELETED'
  | 'QUARANTINED'

export interface DocumentPermission {
  userId: string
  userType: 'TENANT' | 'OWNER' | 'MANAGER' | 'ADMIN'
  permissions: DocumentAction[]
  
  // Constraints
  expiresAt?: string
  ipRestrictions?: string[]
  
  // Metadata
  grantedAt: string
  grantedBy: string
}

export type DocumentAction = 
  | 'VIEW'
  | 'DOWNLOAD'
  | 'UPLOAD'
  | 'EDIT'
  | 'DELETE'
  | 'SHARE'
  | 'COMMENT'

export interface DocumentRetentionPolicy {
  id: string
  name: string
  description: string
  
  // Retention rules
  retentionPeriod: number // in days
  action: 'DELETE' | 'ARCHIVE' | 'NOTIFY'
  
  // Conditions
  documentTypes: string[]
  categories: string[]
  
  // Metadata
  isActive: boolean
  createdAt: string
  updatedAt: string
}

// ===== SHARED TYPES =====

export interface DataRequirement {
  field: string
  type: 'string' | 'number' | 'date' | 'boolean' | 'file' | 'array'
  isRequired: boolean
  validation: ValidationRule[]
  description: string
  example?: any
}

export interface DocumentRequirement {
  type: DocumentType
  isRequired: boolean
  description: string
  acceptedFormats: string[]
  maxFileSize: number
  exampleUrl?: string
}

export type DocumentType = 
  | 'ID_CARD'
  | 'PASSPORT'
  | 'DRIVER_LICENSE'
  | 'PROOF_OF_INCOME'
  | 'BANK_STATEMENT'
  | 'EMPLOYMENT_LETTER'
  | 'RENTAL_APPLICATION'
  | 'INSURANCE_CERTIFICATE'
  | 'LEASE_AGREEMENT'
  | 'INVENTORY_REPORT'
  | 'OTHER'

export interface SubmittedDocument {
  id: string
  requirementId: string
  fileName: string
  filePath: string
  fileSize: number
  fileType: string
  
  // Status
  status: 'PENDING' | 'APPROVED' | 'REJECTED' | 'REQUIRES_REVISION'
  reviewedBy?: string
  reviewedAt?: string
  reviewNotes?: string
  
  // Metadata
  uploadedAt: string
  uploadedBy: string
}

export interface ValidationRule {
  type: 'required' | 'minLength' | 'maxLength' | 'pattern' | 'min' | 'max' | 'custom'
  value?: any
  message: string
  customValidator?: string
}

export interface OnboardingMessage {
  id: string
  workflowId: string
  type: 'WELCOME' | 'INSTRUCTION' | 'REMINDER' | 'WARNING' | 'SUCCESS' | 'ERROR'
  title: string
  content: string
  isRead: boolean
  createdAt: string
}

export interface OnboardingReminder {
  id: string
  workflowId: string
  type: 'EMAIL' | 'SMS' | 'IN_APP' | 'PUSH'
  scheduledFor: string
  sentAt?: string
  status: 'PENDING' | 'SENT' | 'FAILED'
  content: string
}

export interface ReminderConfiguration {
  triggerEvent: 'WORKFLOW_START' | 'STEP_OVERDUE' | 'DOCUMENT_MISSING' | 'CUSTOM'
  delay: number // hours after trigger
  channels: NotificationChannel[]
  template: string
  isActive: boolean
}

export interface CommunicationPreferences {
  preferredChannel: NotificationChannel
  language: string
  timezone: string
  
  // Availability
  businessHours: {
    enabled: boolean
    start: string
    end: string
    days: number[] // 0 = Sunday, 1 = Monday, etc.
  }
  
  // Auto-responses
  autoReply: {
    enabled: boolean
    message: string
    activeHours?: string[]
  }
}

// ===== API REQUEST/RESPONSE TYPES =====

export interface CreateOnboardingWorkflowRequest {
  tenantId: string
  propertyId: string
  templateId: string
  customData?: Record<string, any>
}

export interface UpdateOnboardingDataRequest {
  workflowId: string
  stepId: string
  data: Record<string, any>
}

export interface SendMessageRequest {
  conversationId: string
  content: string
  messageType: MessageType
  priority: MessagePriority
  attachments?: File[]
}

export interface CreateNotificationRequest {
  userId: string
  title: string
  message: string
  type: NotificationType
  category: NotificationCategory
  priority: MessagePriority
  channels: NotificationChannel[]
  entityType?: string
  entityId?: string
  actionUrl?: string
  expiresAt?: string
}

export interface UploadDocumentRequest {
  libraryId: string
  folderId?: string
  file: File
  category: string
  tags?: string[]
  title?: string
  description?: string
}

// ===== EXPORT ALL TYPES =====
// Note: All types are already exported individually above