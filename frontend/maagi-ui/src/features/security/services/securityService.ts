import type { 
  SecurityMetrics, 
  UserSession, 
  SecurityEvent, 
  SessionTerminationRequest 
} from '../types/security'

export class SecurityService {
  private static readonly BASE_URL = '/api/security'

  /**
   * Get security metrics overview
   */
  static async getSecurityMetrics(): Promise<SecurityMetrics> {
    try {
      const response = await fetch(`${this.BASE_URL}/metrics`)
      if (!response.ok) throw new Error('Failed to fetch security metrics')
      return await response.json()
    } catch (error) {
      console.error('Error fetching security metrics:', error)
      return this.getMockSecurityMetrics()
    }
  }

  /**
   * Get all active user sessions
   */
  static async getActiveSessions(): Promise<UserSession[]> {
    try {
      const response = await fetch(`${this.BASE_URL}/sessions`)
      if (!response.ok) throw new Error('Failed to fetch active sessions')
      return await response.json()
    } catch (error) {
      console.error('Error fetching active sessions:', error)
      return this.getMockActiveSessions()
    }
  }

  /**
   * Get security events/audit log
   */
  static async getSecurityEvents(limit: number = 50): Promise<SecurityEvent[]> {
    try {
      const response = await fetch(`${this.BASE_URL}/events?limit=${limit}`)
      if (!response.ok) throw new Error('Failed to fetch security events')
      return await response.json()
    } catch (error) {
      console.error('Error fetching security events:', error)
      return this.getMockSecurityEvents()
    }
  }

  /**
   * Terminate a user session
   */
  static async terminateSession(sessionId: string): Promise<void> {
    try {
      const response = await fetch(`${this.BASE_URL}/sessions/${sessionId}`, {
        method: 'DELETE'
      })
      if (!response.ok) throw new Error('Failed to terminate session')
    } catch (error) {
      console.error('Error terminating session:', error)
      // For demo purposes, we'll just log the error
    }
  }

  /**
   * Export security log
   */
  static async exportSecurityLog(filter: string = 'all'): Promise<string> {
    try {
      const response = await fetch(`${this.BASE_URL}/export?filter=${filter}`)
      if (!response.ok) throw new Error('Failed to export security log')
      return await response.text()
    } catch (error) {
      console.error('Error exporting security log:', error)
      return this.getMockSecurityLogExport(filter)
    }
  }

  // Mock data methods for demo purposes
  private static getMockSecurityMetrics(): SecurityMetrics {
    return {
      activeUsers: 12,
      activeSessions: 18,
      failedLogins: 3,
      securityAlerts: 1
    }
  }

  private static getMockActiveSessions(): UserSession[] {
    return [
      {
        id: 'session-1',
        user: {
          name: 'John Doe',
          email: 'john@maagi.com',
          initials: 'JD'
        },
        ipAddress: '192.168.1.100',
        device: {
          type: 'desktop',
          browser: 'Chrome 120',
          os: 'macOS 14.0'
        },
        startedAt: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
        lastActivity: new Date(Date.now() - 5 * 60 * 1000).toISOString(),
        isCurrent: true
      },
      {
        id: 'session-2',
        user: {
          name: 'Jane Smith',
          email: 'jane@maagi.com',
          initials: 'JS'
        },
        ipAddress: '192.168.1.101',
        device: {
          type: 'mobile',
          browser: 'Safari Mobile',
          os: 'iOS 17.0'
        },
        startedAt: new Date(Date.now() - 4 * 60 * 60 * 1000).toISOString(),
        lastActivity: new Date(Date.now() - 15 * 60 * 1000).toISOString(),
        isCurrent: false
      },
      {
        id: 'session-3',
        user: {
          name: 'Mike Johnson',
          email: 'mike@maagi.com',
          initials: 'MJ'
        },
        ipAddress: '192.168.1.102',
        device: {
          type: 'tablet',
          browser: 'Chrome Mobile',
          os: 'Android 14'
        },
        startedAt: new Date(Date.now() - 1 * 60 * 60 * 1000).toISOString(),
        lastActivity: new Date(Date.now() - 2 * 60 * 1000).toISOString(),
        isCurrent: false
      }
    ]
  }

  private static getMockSecurityEvents(): SecurityEvent[] {
    return [
      {
        id: 'event-1',
        type: 'login',
        action: 'User Login',
        description: 'Successful user authentication',
        user: 'john@maagi.com',
        ipAddress: '192.168.1.100',
        timestamp: new Date(Date.now() - 10 * 60 * 1000).toISOString(),
        status: 'success'
      },
      {
        id: 'event-2',
        type: 'failed_login',
        action: 'Failed Login Attempt',
        description: 'Invalid password provided',
        user: 'unknown@example.com',
        ipAddress: '203.0.113.1',
        timestamp: new Date(Date.now() - 30 * 60 * 1000).toISOString(),
        status: 'failed'
      },
      {
        id: 'event-3',
        type: 'permission_change',
        action: 'Role Assignment',
        description: 'User role changed from Tenant to Property Manager',
        user: 'jane@maagi.com',
        ipAddress: '192.168.1.101',
        timestamp: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
        status: 'success'
      },
      {
        id: 'event-4',
        type: 'password_change',
        action: 'Password Reset',
        description: 'User password was reset',
        user: 'mike@maagi.com',
        ipAddress: '192.168.1.102',
        timestamp: new Date(Date.now() - 3 * 60 * 60 * 1000).toISOString(),
        status: 'success'
      },
      {
        id: 'event-5',
        type: 'failed_login',
        action: 'Multiple Failed Attempts',
        description: 'Account temporarily locked due to multiple failed login attempts',
        user: 'test@example.com',
        ipAddress: '203.0.113.2',
        timestamp: new Date(Date.now() - 4 * 60 * 60 * 1000).toISOString(),
        status: 'warning'
      },
      {
        id: 'event-6',
        type: 'login',
        action: 'Admin Login',
        description: 'Administrator authentication via 2FA',
        user: 'admin@maagi.com',
        ipAddress: '192.168.1.1',
        timestamp: new Date(Date.now() - 5 * 60 * 60 * 1000).toISOString(),
        status: 'success'
      }
    ]
  }

  private static getMockSecurityLogExport(filter: string): string {
    const events = this.getMockSecurityEvents()
    const filteredEvents = filter === 'all' ? events : events.filter(e => e.type === filter)
    
    const headers = 'Timestamp,Event Type,Action,User,IP Address,Status,Description\n'
    const rows = filteredEvents.map(event => 
      `"${event.timestamp}","${event.type}","${event.action}","${event.user}","${event.ipAddress}","${event.status}","${event.description}"`
    ).join('\n')
    
    return headers + rows
  }
}