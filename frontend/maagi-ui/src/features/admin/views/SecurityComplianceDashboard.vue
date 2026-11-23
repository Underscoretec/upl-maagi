<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center py-6">
          <div>
            <h1 class="text-2xl font-bold text-gray-900">Security & Compliance Dashboard</h1>
            <p class="mt-1 text-sm text-gray-600">
              Real-time security monitoring, threat detection, and compliance tracking
            </p>
          </div>
          <div class="flex items-center space-x-4">
            <div v-if="lastUpdated" class="text-xs text-gray-500">
              Last updated: {{ formatTime(lastUpdated.toISOString()) }}
            </div>
            <button
              @click="refreshData"
              class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors duration-200"
              :disabled="loading"
            >
              <ArrowPathIcon class="h-4 w-4 mr-2" :class="{ 'animate-spin': loading }" />
              Refresh
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Top Row: Threat Level & Security Campaigns -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-8">
        <!-- Threat Level Indicator Widget -->
        <div class="bg-gradient-to-br from-blue-500 to-blue-600 rounded-lg shadow-lg overflow-hidden">
          <div class="p-6 text-white">
            <div class="flex items-center justify-between mb-4">
              <div>
                <p class="text-sm opacity-90 uppercase tracking-wide">Current Threat Level</p>
                <div class="flex items-center mt-2">
                  <div
                    class="w-4 h-4 rounded-full mr-2 animate-pulse"
                    :class="getThreatLevelColor(threatLevel.level)"
                  ></div>
                  <p class="text-4xl font-bold">{{ threatLevel.level }}</p>
                </div>
              </div>
              <ShieldCheckIcon class="h-16 w-16 opacity-80" />
            </div>
            <div class="mt-4 space-y-2">
              <div class="flex items-center justify-between text-sm">
                <span class="opacity-90">Risk Score:</span>
                <span class="font-semibold">{{ threatLevel.score }}/100</span>
              </div>
              <div class="flex items-center justify-between text-sm">
                <span class="opacity-90">Trend:</span>
                <span class="flex items-center font-semibold">
                  <component
                    :is="getTrendIcon(threatLevel.trend)"
                    class="h-4 w-4 mr-1"
                  />
                  {{ threatLevel.trend }}
                </span>
              </div>
              <div class="flex items-center justify-between text-sm">
                <span class="opacity-90">Last assessed:</span>
                <span class="font-semibold">{{ formatRelativeTime(threatLevel.lastAssessed) }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Active Security Campaigns Widget -->
        <div class="lg:col-span-2 bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-6 py-5 border-b border-gray-200">
            <h3 class="text-lg leading-6 font-medium text-gray-900">
              Active Security Campaigns
            </h3>
          </div>
          <div class="p-6">
            <div class="space-y-4">
              <div
                v-for="campaign in activeCampaigns.slice(0, 3)"
                :key="campaign.id"
                class="border-l-4 pl-4"
                :class="getCampaignBorderColor(campaign.status)"
              >
                <div class="flex items-center justify-between mb-2">
                  <div>
                    <p class="text-sm font-semibold text-gray-900">{{ campaign.name }}</p>
                    <p class="text-xs text-gray-500">{{ campaign.type.replace(/_/g, ' ') }}</p>
                  </div>
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="getCampaignStatusClass(campaign.status)"
                  >
                    {{ campaign.status.replace('_', ' ') }}
                  </span>
                </div>
                <div class="space-y-1">
                  <div class="flex items-center justify-between text-xs text-gray-600">
                    <span>Progress: {{ campaign.progress }}%</span>
                    <span>{{ campaign.affectedCount }} affected</span>
                  </div>
                  <div class="w-full bg-gray-200 rounded-full h-2">
                    <div
                      class="bg-blue-600 h-2 rounded-full transition-all duration-300"
                      :style="{ width: `${campaign.progress}%` }"
                    ></div>
                  </div>
                  <p class="text-xs text-gray-500">
                    Target: {{ formatDate(campaign.targetDate) }}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Compliance Scores & MFA Adoption -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-8">
        <!-- Compliance Scores Widget -->
        <div class="lg:col-span-2 bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-6 py-5 border-b border-gray-200">
            <h3 class="text-lg leading-6 font-medium text-gray-900">
              Compliance Framework Scores
            </h3>
          </div>
          <div class="p-6">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div
                v-for="framework in complianceFrameworks"
                :key="framework.code"
                class="bg-gray-50 rounded-lg p-4"
              >
                <div class="flex items-center justify-between mb-3">
                  <div>
                    <p class="text-sm font-semibold text-gray-900">{{ framework.name }}</p>
                    <p class="text-xs text-gray-500">{{ framework.code }}</p>
                  </div>
                  <div class="flex items-center">
                    <CheckCircleIcon
                      v-if="framework.certified"
                      class="h-5 w-5 text-green-500"
                      title="Certified"
                    />
                    <ClockIcon v-else class="h-5 w-5 text-yellow-500" title="In Progress" />
                  </div>
                </div>
                <div class="space-y-2">
                  <div class="flex items-center justify-between text-sm">
                    <span class="text-gray-600">Score:</span>
                    <span
                      class="font-bold"
                      :class="getComplianceScoreColor(framework.score)"
                    >
                      {{ framework.score }}%
                    </span>
                  </div>
                  <div class="w-full bg-gray-200 rounded-full h-2">
                    <div
                      class="h-2 rounded-full transition-all duration-300"
                      :class="getComplianceBarColor(framework.score)"
                      :style="{ width: `${framework.score}%` }"
                    ></div>
                  </div>
                  <p class="text-xs text-gray-500">
                    Last audit: {{ formatDate(framework.lastAudit) }}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- MFA Adoption & Key Metrics -->
        <div class="space-y-6">
          <!-- MFA Adoption -->
          <div class="bg-gradient-to-br from-green-500 to-green-600 rounded-lg shadow-lg overflow-hidden">
            <div class="p-6 text-white">
              <div class="flex items-center justify-between mb-2">
                <p class="text-sm opacity-90 uppercase tracking-wide">MFA Adoption</p>
                <ShieldCheckIcon class="h-8 w-8 opacity-80" />
              </div>
              <p class="text-4xl font-bold mb-2">{{ mfaAdoption.percentage }}%</p>
              <div class="w-full bg-white bg-opacity-20 rounded-full h-2 mb-3">
                <div
                  class="bg-white h-2 rounded-full transition-all duration-300"
                  :style="{ width: `${mfaAdoption.percentage}%` }"
                ></div>
              </div>
              <p class="text-xs opacity-90">
                {{ mfaAdoption.enrolled }} of {{ mfaAdoption.total }} users enrolled
              </p>
            </div>
          </div>

          <!-- Password Expiry Alerts -->
          <div class="bg-gradient-to-br from-orange-500 to-orange-600 rounded-lg shadow-lg overflow-hidden">
            <div class="p-6 text-white">
              <div class="flex items-center justify-between mb-2">
                <p class="text-sm opacity-90 uppercase tracking-wide">Password Expiry</p>
                <BellAlertIcon class="h-8 w-8 opacity-80" />
              </div>
              <p class="text-4xl font-bold mb-2">{{ passwordExpiryAlerts }}</p>
              <p class="text-xs opacity-90">Users with passwords expiring soon</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Real-time Security Events & Privileged Access -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
        <!-- Real-time Security Events Stream -->
        <div class="bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-6 py-5 border-b border-gray-200">
            <div class="flex items-center justify-between">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                Real-time Security Events
              </h3>
              <div class="flex items-center space-x-2">
                <div class="flex items-center space-x-1">
                  <div class="w-2 h-2 rounded-full bg-green-500 animate-pulse"></div>
                  <span class="text-xs text-gray-500">Live</span>
                </div>
                <select
                  v-model="eventFilter"
                  class="text-xs border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
                >
                  <option value="all">All Events</option>
                  <option value="critical">Critical Only</option>
                  <option value="warning">Warnings</option>
                  <option value="info">Info</option>
                </select>
              </div>
            </div>
          </div>
          <div class="max-h-96 overflow-y-auto">
            <div class="divide-y divide-gray-200">
              <div
                v-for="event in filteredSecurityEvents.slice(0, 10)"
                :key="event.id"
                class="px-6 py-3 hover:bg-gray-50 transition-colors"
              >
                <div class="flex items-start space-x-3">
                  <div
                    class="flex-shrink-0 w-2 h-2 mt-2 rounded-full"
                    :class="getEventSeverityDot(event.severity)"
                  ></div>
                  <div class="flex-1 min-w-0">
                    <div class="flex items-center justify-between">
                      <p class="text-sm font-medium text-gray-900 truncate">
                        {{ event.action }}
                      </p>
                      <span
                        class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                        :class="getEventSeverityBadge(event.severity)"
                      >
                        {{ event.severity }}
                      </span>
                    </div>
                    <p class="text-xs text-gray-600 mt-1">
                      {{ event.user }} - {{ event.resource }}
                    </p>
                    <div class="flex items-center justify-between mt-1">
                      <span class="text-xs text-gray-500">{{ event.type.replace(/_/g, ' ') }}</span>
                      <span class="text-xs text-gray-400">{{ formatRelativeTime(event.timestamp) }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Privileged Access Monitor -->
        <div class="bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-6 py-5 border-b border-gray-200">
            <h3 class="text-lg leading-6 font-medium text-gray-900">
              Privileged Access Monitor
            </h3>
          </div>
          <div class="max-h-96 overflow-y-auto">
            <div class="divide-y divide-gray-200">
              <div
                v-for="user in privilegedUsers.slice(0, 8)"
                :key="user.id"
                class="px-6 py-4 hover:bg-gray-50 transition-colors"
              >
                <div class="flex items-center justify-between">
                  <div class="flex-1 min-w-0">
                    <div class="flex items-center space-x-2">
                      <UserGroupIcon class="h-5 w-5 text-gray-400 flex-shrink-0" />
                      <div class="flex-1 min-w-0">
                        <p class="text-sm font-medium text-gray-900 truncate">{{ user.name }}</p>
                        <p class="text-xs text-gray-500">{{ user.email }}</p>
                      </div>
                    </div>
                    <div class="mt-2 flex items-center space-x-3">
                      <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-purple-100 text-purple-800">
                        {{ user.role }}
                      </span>
                      <span class="text-xs text-gray-500">
                        {{ user.activeSessions }} active session{{ user.activeSessions !== 1 ? 's' : '' }}
                      </span>
                    </div>
                    <p class="text-xs text-gray-400 mt-1">
                      Last login: {{ formatRelativeTime(user.lastLogin) }}
                    </p>
                    <div v-if="user.riskFactors.length > 0" class="mt-2 flex flex-wrap gap-1">
                      <span
                        v-for="(risk, idx) in user.riskFactors"
                        :key="idx"
                        class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-red-100 text-red-800"
                      >
                        {{ risk }}
                      </span>
                    </div>
                  </div>
                  <div class="ml-4 flex flex-col space-y-1">
                    <button
                      class="text-xs text-blue-600 hover:text-blue-800"
                      title="Review Access"
                    >
                      Review
                    </button>
                    <button
                      class="text-xs text-orange-600 hover:text-orange-800"
                      title="Audit Activity"
                    >
                      Audit
                    </button>
                    <button
                      class="text-xs text-red-600 hover:text-red-800"
                      title="Revoke Access"
                    >
                      Revoke
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Failed Login Attempts & Security Recommendations -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Failed Login Attempts Chart -->
        <div class="lg:col-span-2 bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-6 py-5 border-b border-gray-200">
            <h3 class="text-lg leading-6 font-medium text-gray-900">
              Failed Login Attempts (Last 24 Hours)
            </h3>
          </div>
          <div class="p-6">
            <div class="flex items-end space-x-2 h-48">
              <div
                v-for="(data, idx) in failedLoginChart"
                :key="idx"
                class="flex-1 flex flex-col items-center justify-end"
              >
                <div
                  class="w-full bg-red-500 rounded-t hover:bg-red-600 transition-colors cursor-pointer"
                  :style="{ height: `${(data.attempts / maxFailedLogins) * 100}%` }"
                  :title="`${data.hour}: ${data.attempts} attempts`"
                ></div>
                <span class="text-xs text-gray-500 mt-1">{{ data.hour }}</span>
              </div>
            </div>
            <div class="mt-4 flex items-center justify-between text-sm">
              <span class="text-gray-600">Total Failed Attempts:</span>
              <span class="font-bold text-red-600">{{ totalFailedLogins }}</span>
            </div>
          </div>
        </div>

        <!-- Security Recommendations -->
        <div class="bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-6 py-5 border-b border-gray-200">
            <h3 class="text-lg leading-6 font-medium text-gray-900">
              Security Recommendations
            </h3>
          </div>
          <div class="p-6">
            <div class="space-y-4">
              <div
                v-for="(recommendation, idx) in securityRecommendations"
                :key="idx"
                class="flex items-start space-x-3 p-3 bg-blue-50 rounded-lg"
              >
                <ExclamationTriangleIcon
                  class="h-5 w-5 flex-shrink-0"
                  :class="{
                    'text-red-600': recommendation.priority === 'high',
                    'text-yellow-600': recommendation.priority === 'medium',
                    'text-blue-600': recommendation.priority === 'low'
                  }"
                />
                <div class="flex-1 min-w-0">
                  <p class="text-sm font-medium text-gray-900">{{ recommendation.title }}</p>
                  <p class="text-xs text-gray-600 mt-1">{{ recommendation.description }}</p>
                  <button class="text-xs text-blue-600 hover:text-blue-800 mt-2 transition-colors duration-200 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1 rounded">
                    Take Action →
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { formatCalendarDate } from '@/utils/date'
import {
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  BellAlertIcon,
  UserGroupIcon,
  ChartBarIcon,
  ClockIcon,
  ArrowPathIcon,
  CheckCircleIcon,
  ArrowTrendingUpIcon,
  ArrowTrendingDownIcon,
  MinusIcon
} from '@heroicons/vue/24/outline'

// ==================== TypeScript Interfaces ====================

interface ThreatLevel {
  level: 'LOW' | 'MEDIUM' | 'HIGH' | 'CRITICAL'
  trend: 'increasing' | 'stable' | 'decreasing'
  lastAssessed: string
  score: number
}

interface SecurityCampaign {
  id: string
  name: string
  type: 'MFA_ROLLOUT' | 'PASSWORD_POLICY_UPDATE' | 'SECURITY_AUDIT' | 'PHISHING_TEST' | 'VULNERABILITY_SCAN'
  progress: number
  targetDate: string
  affectedCount: number
  status: 'in_progress' | 'completed' | 'scheduled'
}

interface ComplianceFramework {
  name: string
  code: 'GDPR' | 'SOC2' | 'ISO27001' | 'HIPAA'
  score: number
  lastAudit: string
  certified: boolean
}

interface SecurityEvent {
  id: string
  timestamp: string
  type: 'LOGIN_ATTEMPT' | 'PERMISSION_CHANGE' | 'DATA_ACCESS' | 'SUSPICIOUS_ACTIVITY' | 'POLICY_VIOLATION' | 'MFA_ENROLLMENT'
  severity: 'info' | 'warning' | 'critical'
  user: string
  action: string
  resource: string
  details: string
}

interface PrivilegedUser {
  id: string
  name: string
  email: string
  role: 'System Admin' | 'Security Admin' | 'Tenant Admin'
  lastLogin: string
  activeSessions: number
  riskFactors: string[]
}

interface MFAAdoption {
  percentage: number
  enrolled: number
  total: number
}

interface FailedLoginData {
  hour: string
  attempts: number
}

interface SecurityRecommendation {
  title: string
  description: string
  priority: 'high' | 'medium' | 'low'
}

// ==================== State Management ====================

const loading = ref(false)
const lastUpdated = ref<Date | null>(null)
const eventFilter = ref('all')

// Threat Level
const threatLevel = ref<ThreatLevel>({
  level: 'LOW',
  trend: 'stable',
  lastAssessed: new Date().toISOString(),
  score: 23
})

// Security Campaigns
const activeCampaigns = ref<SecurityCampaign[]>([])

// Compliance Frameworks
const complianceFrameworks = ref<ComplianceFramework[]>([])

// MFA Adoption
const mfaAdoption = ref<MFAAdoption>({
  percentage: 78,
  enrolled: 234,
  total: 300
})

// Password Expiry Alerts
const passwordExpiryAlerts = ref(8)

// Security Events
const securityEvents = ref<SecurityEvent[]>([])

// Privileged Users
const privilegedUsers = ref<PrivilegedUser[]>([])

// Failed Login Chart
const failedLoginChart = ref<FailedLoginData[]>([])

// Security Recommendations
const securityRecommendations = ref<SecurityRecommendation[]>([])

// Auto-refresh interval
let refreshInterval: number | null = null

// ==================== Computed Properties ====================

const filteredSecurityEvents = computed(() => {
  if (eventFilter.value === 'all') {
    return securityEvents.value
  }
  return securityEvents.value.filter(event => event.severity === eventFilter.value)
})

const totalFailedLogins = computed(() => {
  return failedLoginChart.value.reduce((sum, data) => sum + data.attempts, 0)
})

const maxFailedLogins = computed(() => {
  return Math.max(...failedLoginChart.value.map(d => d.attempts), 1)
})

// ==================== Mock Data Generation ====================

function generateMockCampaigns(): SecurityCampaign[] {
  return [
    {
      id: 'camp-1',
      name: 'Enterprise MFA Rollout 2025',
      type: 'MFA_ROLLOUT',
      progress: 78,
      targetDate: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
      affectedCount: 234,
      status: 'in_progress'
    },
    {
      id: 'camp-2',
      name: 'Password Complexity Enhancement',
      type: 'PASSWORD_POLICY_UPDATE',
      progress: 92,
      targetDate: new Date(Date.now() + 15 * 24 * 60 * 60 * 1000).toISOString(),
      affectedCount: 412,
      status: 'in_progress'
    },
    {
      id: 'camp-3',
      name: 'Q1 Security Compliance Audit',
      type: 'SECURITY_AUDIT',
      progress: 45,
      targetDate: new Date(Date.now() + 45 * 24 * 60 * 60 * 1000).toISOString(),
      affectedCount: 156,
      status: 'in_progress'
    },
    {
      id: 'camp-4',
      name: 'Quarterly Phishing Awareness Test',
      type: 'PHISHING_TEST',
      progress: 100,
      targetDate: new Date(Date.now() - 5 * 24 * 60 * 60 * 1000).toISOString(),
      affectedCount: 340,
      status: 'completed'
    },
    {
      id: 'camp-5',
      name: 'Infrastructure Vulnerability Scan',
      type: 'VULNERABILITY_SCAN',
      progress: 67,
      targetDate: new Date(Date.now() + 20 * 24 * 60 * 60 * 1000).toISOString(),
      affectedCount: 89,
      status: 'in_progress'
    },
    {
      id: 'camp-6',
      name: 'API Security Hardening',
      type: 'SECURITY_AUDIT',
      progress: 34,
      targetDate: new Date(Date.now() + 60 * 24 * 60 * 60 * 1000).toISOString(),
      affectedCount: 67,
      status: 'scheduled'
    }
  ]
}

function generateMockComplianceFrameworks(): ComplianceFramework[] {
  return [
    {
      name: 'General Data Protection Regulation',
      code: 'GDPR',
      score: 94,
      lastAudit: new Date(Date.now() - 45 * 24 * 60 * 60 * 1000).toISOString(),
      certified: true
    },
    {
      name: 'Service Organization Control 2',
      code: 'SOC2',
      score: 88,
      lastAudit: new Date(Date.now() - 30 * 24 * 60 * 60 * 1000).toISOString(),
      certified: true
    },
    {
      name: 'Information Security Management',
      code: 'ISO27001',
      score: 82,
      lastAudit: new Date(Date.now() - 60 * 24 * 60 * 60 * 1000).toISOString(),
      certified: false
    },
    {
      name: 'Health Insurance Portability',
      code: 'HIPAA',
      score: 91,
      lastAudit: new Date(Date.now() - 20 * 24 * 60 * 60 * 1000).toISOString(),
      certified: true
    }
  ]
}

function generateMockSecurityEvents(): SecurityEvent[] {
  const events: SecurityEvent[] = []
  const types: SecurityEvent['type'][] = [
    'LOGIN_ATTEMPT', 'PERMISSION_CHANGE', 'DATA_ACCESS', 'SUSPICIOUS_ACTIVITY', 'POLICY_VIOLATION', 'MFA_ENROLLMENT'
  ]
  const severities: SecurityEvent['severity'][] = ['info', 'warning', 'critical']
  const users = [
    'john.doe@tenant.com', 'alice.smith@agency.com', 'bob.johnson@property.com',
    'emma.wilson@finance.com', 'michael.brown@admin.com', 'sarah.davis@security.com'
  ]
  const actions = [
    'Successful login', 'Failed login attempt', 'Permission granted', 'Permission revoked',
    'Data export', 'Suspicious activity detected', 'MFA enabled', 'Password changed',
    'Role assignment modified', 'API key generated'
  ]
  const resources = [
    'User Management', 'Property Database', 'Financial Records', 'Tenant Portal',
    'Admin Dashboard', 'API Gateway', 'Audit Logs', 'Settings Panel'
  ]

  for (let i = 0; i < 20; i++) {
    const minutesAgo = Math.floor(Math.random() * 60)
    events.push({
      id: `event-${i}`,
      timestamp: new Date(Date.now() - minutesAgo * 60 * 1000).toISOString(),
      type: types[Math.floor(Math.random() * types.length)],
      severity: i < 3 ? 'critical' : i < 8 ? 'warning' : 'info',
      user: users[Math.floor(Math.random() * users.length)],
      action: actions[Math.floor(Math.random() * actions.length)],
      resource: resources[Math.floor(Math.random() * resources.length)],
      details: 'Event details and context'
    })
  }

  return events.sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime())
}

function generateMockPrivilegedUsers(): PrivilegedUser[] {
  const users: PrivilegedUser[] = []
  const roles: PrivilegedUser['role'][] = ['System Admin', 'Security Admin', 'Tenant Admin']
  const firstNames = ['John', 'Alice', 'Bob', 'Emma', 'Michael', 'Sarah', 'David', 'Lisa', 'James', 'Maria']
  const lastNames = ['Smith', 'Johnson', 'Williams', 'Brown', 'Jones', 'Garcia', 'Miller', 'Davis', 'Rodriguez', 'Martinez']

  for (let i = 0; i < 18; i++) {
    const firstName = firstNames[Math.floor(Math.random() * firstNames.length)]
    const lastName = lastNames[Math.floor(Math.random() * lastNames.length)]
    const email = `${firstName.toLowerCase()}.${lastName.toLowerCase()}@maagi.com`
    const hoursAgo = Math.floor(Math.random() * 72)
    const sessions = Math.floor(Math.random() * 3) + 1

    const riskFactors: string[] = []
    if (hoursAgo < 2 && sessions > 1) riskFactors.push('Multiple concurrent sessions')
    if (hoursAgo > 48) riskFactors.push('Long session duration')
    if (Math.random() > 0.8) riskFactors.push('Unusual login time')

    users.push({
      id: `user-${i}`,
      name: `${firstName} ${lastName}`,
      email,
      role: roles[Math.floor(Math.random() * roles.length)],
      lastLogin: new Date(Date.now() - hoursAgo * 60 * 60 * 1000).toISOString(),
      activeSessions: sessions,
      riskFactors
    })
  }

  return users
}

function generateFailedLoginChart(): FailedLoginData[] {
  const chart: FailedLoginData[] = []
  const now = new Date()

  for (let i = 23; i >= 0; i--) {
    const hour = new Date(now.getTime() - i * 60 * 60 * 1000).getHours()
    const hourStr = `${hour.toString().padStart(2, '0')}:00`
    const attempts = Math.floor(Math.random() * 15)

    chart.push({
      hour: hourStr,
      attempts
    })
  }

  return chart
}

function generateSecurityRecommendations(): SecurityRecommendation[] {
  return [
    {
      title: 'Enable MFA for all privileged accounts',
      description: 'Force multi-factor authentication for all users with admin privileges to enhance security.',
      priority: 'high'
    },
    {
      title: 'Review failed login patterns',
      description: 'Investigate spike in failed login attempts between 02:00-04:00.',
      priority: 'high'
    },
    {
      title: 'Update password policies',
      description: '8 users have passwords expiring within 7 days. Send reminder notifications.',
      priority: 'medium'
    },
    {
      title: 'Audit privileged user access',
      description: '3 users have multiple concurrent sessions. Review for unusual activity.',
      priority: 'medium'
    },
    {
      title: 'Schedule compliance audit',
      description: 'ISO27001 audit is due in 30 days. Begin preparation and documentation review.',
      priority: 'low'
    }
  ]
}

// ==================== Helper Functions ====================

function getThreatLevelColor(level: string): string {
  switch (level) {
    case 'LOW':
      return 'bg-green-400'
    case 'MEDIUM':
      return 'bg-yellow-400'
    case 'HIGH':
      return 'bg-orange-400'
    case 'CRITICAL':
      return 'bg-red-400'
    default:
      return 'bg-gray-400'
  }
}

function getTrendIcon(trend: string) {
  switch (trend) {
    case 'increasing':
      return ArrowTrendingUpIcon
    case 'decreasing':
      return ArrowTrendingDownIcon
    default:
      return MinusIcon
  }
}

function getCampaignBorderColor(status: string): string {
  switch (status) {
    case 'completed':
      return 'border-green-500'
    case 'in_progress':
      return 'border-blue-500'
    case 'scheduled':
      return 'border-gray-400'
    default:
      return 'border-gray-300'
  }
}

function getCampaignStatusClass(status: string): string {
  switch (status) {
    case 'completed':
      return 'bg-green-100 text-green-800'
    case 'in_progress':
      return 'bg-blue-100 text-blue-800'
    case 'scheduled':
      return 'bg-gray-100 text-gray-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
}

function getComplianceScoreColor(score: number): string {
  if (score >= 90) return 'text-green-600'
  if (score >= 75) return 'text-yellow-600'
  return 'text-red-600'
}

function getComplianceBarColor(score: number): string {
  if (score >= 90) return 'bg-green-500'
  if (score >= 75) return 'bg-yellow-500'
  return 'bg-red-500'
}

function getEventSeverityDot(severity: string): string {
  switch (severity) {
    case 'critical':
      return 'bg-red-500'
    case 'warning':
      return 'bg-yellow-500'
    case 'info':
      return 'bg-blue-500'
    default:
      return 'bg-gray-500'
  }
}

function getEventSeverityBadge(severity: string): string {
  switch (severity) {
    case 'critical':
      return 'bg-red-100 text-red-800'
    case 'warning':
      return 'bg-yellow-100 text-yellow-800'
    case 'info':
      return 'bg-blue-100 text-blue-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
}

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

function formatTime(dateString: string): string {
  return new Date(dateString).toLocaleString()
}

function formatRelativeTime(dateString: string): string {
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  if (diffDays < 7) return `${diffDays}d ago`
  return formatDate(dateString)
}

// ==================== Data Management ====================

async function loadSecurityData(): Promise<void> {
  loading.value = true

  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1500))

    // Load mock data
    activeCampaigns.value = generateMockCampaigns()
    complianceFrameworks.value = generateMockComplianceFrameworks()
    securityEvents.value = generateMockSecurityEvents()
    privilegedUsers.value = generateMockPrivilegedUsers()
    failedLoginChart.value = generateFailedLoginChart()
    securityRecommendations.value = generateSecurityRecommendations()

    lastUpdated.value = new Date()
    console.log('✅ Security & Compliance data loaded successfully')
  } catch (error) {
    console.error('❌ Failed to load security data:', error)
  } finally {
    loading.value = false
  }
}

async function refreshData(): Promise<void> {
  await loadSecurityData()
}

function startAutoRefresh(): void {
  // Refresh security events every 10 seconds
  refreshInterval = window.setInterval(() => {
    // Only update security events to simulate real-time stream
    const newEvent = generateMockSecurityEvents()[0]
    securityEvents.value.unshift(newEvent)
    if (securityEvents.value.length > 20) {
      securityEvents.value.pop()
    }
    lastUpdated.value = new Date()
  }, 10000)
}

function stopAutoRefresh(): void {
  if (refreshInterval) {
    clearInterval(refreshInterval)
    refreshInterval = null
  }
}

// ==================== Lifecycle Hooks ====================

onMounted(async () => {
  await loadSecurityData()
  startAutoRefresh()
})

onUnmounted(() => {
  stopAutoRefresh()
})
</script>
