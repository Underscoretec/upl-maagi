export interface SecurityMetrics {
  activeUsers: number
  activeSessions: number
  failedLogins: number
  securityAlerts: number
}

export interface UserSession {
  id: string
  user: {
    name: string
    email: string
    initials: string
  }
  ipAddress: string
  device: {
    type: 'desktop' | 'mobile' | 'tablet'
    browser: string
    os: string
  }
  startedAt: string
  lastActivity: string
  isCurrent: boolean
}

export interface SecurityEvent {
  id: string
  type: 'login' | 'failed_login' | 'permission_change' | 'password_change' | 'logout'
  action: string
  description: string
  user: string
  ipAddress: string
  timestamp: string
  status: 'success' | 'failed' | 'warning'
  metadata?: Record<string, any>
}

export interface SessionTerminationRequest {
  sessionId: string
  reason?: string
}

export interface SecurityLogExport {
  events: SecurityEvent[]
  generatedAt: string
  filter: string
}