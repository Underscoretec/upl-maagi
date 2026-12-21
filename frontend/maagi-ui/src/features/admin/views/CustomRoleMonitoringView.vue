<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { formatCalendarDate, formatDateTime as _formatDateTime } from '@/utils/date'
import {
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  BellAlertIcon,
  ClipboardDocumentCheckIcon,
  EyeIcon,
  FlagIcon,
  NoSymbolIcon,
  ArrowPathIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  MagnifyingGlassIcon,
  DocumentArrowDownIcon,
  CheckCircleIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'

// ==================== TypeScript Interfaces ====================

interface Permission {
  id: string
  name: string
  category: string
  riskLevel: 'low' | 'medium' | 'high'
  description: string
}

interface CustomRole {
  id: string
  name: string
  tenantId: string
  tenantName: string
  category: 'SYSTEM' | 'AGENCY' | 'EXTERNAL' | 'SERVICE'
  riskScore: number
  riskLevel: 'low' | 'medium' | 'high' | 'critical'
  permissionsCount: number
  permissions: Permission[]
  userCount: number
  createdDate: string
  status: 'active' | 'flagged' | 'suspended'
  riskFactors: string[]
  auditTrail: AuditEntry[]
}

interface AuditEntry {
  id: string
  action: string
  user: string
  timestamp: string
  details: string
}

interface SecurityAlert {
  id: string
  type: 'permission_escalation' | 'suspicious_creation' | 'compliance_violation'
  severity: 'critical' | 'high' | 'medium' | 'low'
  tenantId: string
  tenantName: string
  roleId: string
  roleName: string
  timestamp: string
  status: 'new' | 'acknowledged' | 'resolved'
  description: string
}

interface RiskMetrics {
  totalRoles: number
  highRiskRoles: number
  activeAlerts: number
  complianceScore: number
  trend: number
}

// ==================== State Management ====================

const loading = ref(true)
const refreshing = ref(false)
const lastUpdated = ref<Date>(new Date())
const expandedRoleId = ref<string | null>(null)
const selectedRoles = ref<Set<string>>(new Set())

// Filters
const searchQuery = ref('')
const selectedTenant = ref('all')
const selectedRiskLevel = ref('all')
const selectedCategory = ref('all')
const sortBy = ref('riskScore')

// Data
const customRoles = ref<CustomRole[]>([])
const securityAlerts = ref<SecurityAlert[]>([])
const riskMetrics = ref<RiskMetrics>({
  totalRoles: 0,
  highRiskRoles: 0,
  activeAlerts: 0,
  complianceScore: 0,
  trend: 0
})

// Pagination
const currentPage = ref(1)
const itemsPerPage = 20

// Modals
const showSuspendDialog = ref(false)
const roleToSuspend = ref<CustomRole | null>(null)
const showAlertDetails = ref(false)
const selectedAlert = ref<SecurityAlert | null>(null)

// Auto-refresh
let autoRefreshInterval: number | null = null

// ==================== Mock Data Generation ====================

const mockPermissions: Permission[] = [
  { id: 'p1', name: 'users:read', category: 'USER_MANAGEMENT', riskLevel: 'low', description: 'View user information' },
  { id: 'p2', name: 'users:write', category: 'USER_MANAGEMENT', riskLevel: 'medium', description: 'Create and modify users' },
  { id: 'p3', name: 'users:delete', category: 'USER_MANAGEMENT', riskLevel: 'high', description: 'Delete users' },
  { id: 'p4', name: 'roles:manage', category: 'USER_MANAGEMENT', riskLevel: 'high', description: 'Manage user roles' },
  { id: 'p5', name: 'properties:read', category: 'PROPERTY_MANAGEMENT', riskLevel: 'low', description: 'View properties' },
  { id: 'p6', name: 'properties:write', category: 'PROPERTY_MANAGEMENT', riskLevel: 'medium', description: 'Create and modify properties' },
  { id: 'p7', name: 'properties:delete', category: 'PROPERTY_MANAGEMENT', riskLevel: 'medium', description: 'Delete properties' },
  { id: 'p8', name: 'financial:read', category: 'FINANCIAL_MANAGEMENT', riskLevel: 'medium', description: 'View financial data' },
  { id: 'p9', name: 'financial:write', category: 'FINANCIAL_MANAGEMENT', riskLevel: 'high', description: 'Manage financial transactions' },
  { id: 'p10', name: 'system:admin', category: 'SYSTEM_ADMIN', riskLevel: 'high', description: 'System administration access' },
  { id: 'p11', name: 'reports:generate', category: 'REPORTING', riskLevel: 'low', description: 'Generate reports' },
  { id: 'p12', name: 'maintenance:manage', category: 'MAINTENANCE', riskLevel: 'medium', description: 'Manage maintenance requests' },
  { id: 'p13', name: 'tenants:cross_tenant_access', category: 'SYSTEM_ADMIN', riskLevel: 'high', description: 'Access multiple tenants' },
  { id: 'p14', name: 'audit:view', category: 'SYSTEM_ADMIN', riskLevel: 'medium', description: 'View audit logs' },
  { id: 'p15', name: 'settings:modify', category: 'SYSTEM_ADMIN', riskLevel: 'high', description: 'Modify system settings' }
]

const tenantNames = [
  'Acme Real Estate', 'Global Properties Inc', 'City Housing Corp', 'Premium Rentals LLC',
  'Skyline Management', 'Coastal Properties', 'Metro Realty Group', 'Heritage Estates',
  'Urban Living Solutions', 'Parkview Management', 'Riverside Properties', 'Summit Realty'
]

function generateMockRoles(): CustomRole[] {
  const roles: CustomRole[] = []
  const categories: Array<'SYSTEM' | 'AGENCY' | 'EXTERNAL' | 'SERVICE'> = ['SYSTEM', 'AGENCY', 'EXTERNAL', 'SERVICE']
  const roleNamePrefixes = ['Custom', 'Extended', 'Enhanced', 'Special', 'Limited', 'Advanced']
  const roleNameSuffixes = ['Manager', 'Coordinator', 'Supervisor', 'Agent', 'Officer', 'Specialist']

  for (let i = 1; i <= 85; i++) {
    const category = categories[Math.floor(Math.random() * categories.length)]
    const prefix = roleNamePrefixes[Math.floor(Math.random() * roleNamePrefixes.length)]
    const suffix = roleNameSuffixes[Math.floor(Math.random() * roleNameSuffixes.length)]
    const tenantName = tenantNames[Math.floor(Math.random() * tenantNames.length)]

    // Generate permission set
    const numPermissions = Math.floor(Math.random() * 8) + 3 // 3-10 permissions
    const permissions = [...mockPermissions]
      .sort(() => Math.random() - 0.5)
      .slice(0, numPermissions)

    // Calculate risk score
    const permissionWeight = (numPermissions / 15) * 30
    const sensitivityWeight = permissions.reduce((acc, p) => {
      if (p.riskLevel === 'high') return acc + 13.33
      if (p.riskLevel === 'medium') return acc + 6.67
      return acc + 2.67
    }, 0)
    const crossTenantWeight = permissions.some(p => p.id === 'p13') ? 15 : 0
    const userCountWeight = Math.min((Math.random() * 50) / 50 * 10, 10)
    const recentChangesWeight = Math.random() * 5

    const riskScore = Math.min(
      Math.round(permissionWeight + sensitivityWeight + crossTenantWeight + userCountWeight + recentChangesWeight),
      100
    )

    let riskLevel: 'low' | 'medium' | 'high' | 'critical'
    if (riskScore <= 30) riskLevel = 'low'
    else if (riskScore <= 60) riskLevel = 'medium'
    else if (riskScore <= 80) riskLevel = 'high'
    else riskLevel = 'critical'

    // Generate risk factors
    const riskFactors: string[] = []
    if (numPermissions > 8) riskFactors.push('Overly permissive - excessive permissions assigned')
    if (permissions.some(p => p.category === 'SYSTEM_ADMIN')) riskFactors.push('Sensitive permissions - system admin access')
    if (permissions.some(p => p.category === 'FINANCIAL_MANAGEMENT' && p.riskLevel === 'high')) {
      riskFactors.push('Sensitive permissions - financial write access')
    }
    if (permissions.some(p => p.id === 'p13')) riskFactors.push('Cross-tenant access detected')
    if (permissions.filter(p => p.riskLevel === 'high').length > 3) {
      riskFactors.push('Unusual permission combination - multiple high-risk permissions')
    }

    // Generate status
    let status: 'active' | 'flagged' | 'suspended' = 'active'
    if (riskScore >= 85) status = Math.random() > 0.5 ? 'flagged' : 'suspended'
    else if (riskScore >= 70) status = Math.random() > 0.7 ? 'active' : 'flagged'

    // Generate audit trail
    const auditTrail: AuditEntry[] = [
      {
        id: `audit-${i}-1`,
        action: 'Role Created',
        user: 'admin@tenant.com',
        timestamp: new Date(Date.now() - Math.random() * 90 * 24 * 60 * 60 * 1000).toISOString(),
        details: 'Initial role creation'
      },
      {
        id: `audit-${i}-2`,
        action: 'Permissions Modified',
        user: 'manager@tenant.com',
        timestamp: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString(),
        details: `Added ${Math.floor(Math.random() * 3) + 1} permissions`
      }
    ]

    if (status !== 'active') {
      auditTrail.push({
        id: `audit-${i}-3`,
        action: status === 'flagged' ? 'Role Flagged' : 'Role Suspended',
        user: 'system-admin@maagi.com',
        timestamp: new Date(Date.now() - Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString(),
        details: `Automatic ${status} due to high risk score`
      })
    }

    roles.push({
      id: `role-${i}`,
      name: `${prefix} ${suffix}`,
      tenantId: `tenant-${Math.floor(i / 7) + 1}`,
      tenantName,
      category,
      riskScore,
      riskLevel,
      permissionsCount: numPermissions,
      permissions,
      userCount: Math.floor(Math.random() * 50) + 1,
      createdDate: new Date(Date.now() - Math.random() * 180 * 24 * 60 * 60 * 1000).toISOString(),
      status,
      riskFactors,
      auditTrail
    })
  }

  return roles.sort((a, b) => b.riskScore - a.riskScore)
}

function generateMockAlerts(): SecurityAlert[] {
  const alerts: SecurityAlert[] = []
  const alertTypes: Array<'permission_escalation' | 'suspicious_creation' | 'compliance_violation'> = [
    'permission_escalation',
    'suspicious_creation',
    'compliance_violation'
  ]
  const severities: Array<'critical' | 'high' | 'medium' | 'low'> = ['critical', 'high', 'medium', 'low']

  for (let i = 1; i <= 12; i++) {
    const type = alertTypes[Math.floor(Math.random() * alertTypes.length)]
    const severity = severities[Math.floor(Math.random() * severities.length)]
    const tenantName = tenantNames[Math.floor(Math.random() * tenantNames.length)]
    const status: 'new' | 'acknowledged' | 'resolved' =
      Math.random() > 0.7 ? 'new' : (Math.random() > 0.5 ? 'acknowledged' : 'resolved')

    let description = ''
    switch (type) {
      case 'permission_escalation':
        description = 'User attempted to assign higher privileges than allowed'
        break
      case 'suspicious_creation':
        description = 'Role created with unusual permission combination during off-hours'
        break
      case 'compliance_violation':
        description = 'Role configuration violates organizational compliance policies'
        break
    }

    alerts.push({
      id: `alert-${i}`,
      type,
      severity,
      tenantId: `tenant-${i}`,
      tenantName,
      roleId: `role-${i}`,
      roleName: `Custom Role ${i}`,
      timestamp: new Date(Date.now() - Math.random() * 14 * 24 * 60 * 60 * 1000).toISOString(),
      status,
      description
    })
  }

  return alerts.sort((a, b) => {
    const severityOrder = { critical: 0, high: 1, medium: 2, low: 3 }
    return severityOrder[a.severity] - severityOrder[b.severity]
  })
}

// ==================== Computed Properties ====================

const filteredRoles = computed(() => {
  let filtered = customRoles.value

  // Search filter
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(
      role =>
        matchesSearch(role.name, query) ||
        matchesSearch(role.tenantName, query)
    )
  }

  // Tenant filter
  if (selectedTenant.value !== 'all') {
    filtered = filtered.filter(role => role.tenantId === selectedTenant.value)
  }

  // Risk level filter
  if (selectedRiskLevel.value !== 'all') {
    filtered = filtered.filter(role => role.riskLevel === selectedRiskLevel.value)
  }

  // Category filter
  if (selectedCategory.value !== 'all') {
    filtered = filtered.filter(role => role.category === selectedCategory.value)
  }

  // Sorting
  filtered = [...filtered].sort((a, b) => {
    switch (sortBy.value) {
      case 'riskScore':
        return b.riskScore - a.riskScore
      case 'createdDate':
        return new Date(b.createdDate).getTime() - new Date(a.createdDate).getTime()
      case 'tenant':
        return a.tenantName.localeCompare(b.tenantName)
      case 'roleName':
        return a.name.localeCompare(b.name)
      default:
        return 0
    }
  })

  return filtered
})

const paginatedRoles = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return filteredRoles.value.slice(start, end)
})

const totalPages = computed(() => Math.ceil(filteredRoles.value.length / itemsPerPage))

const uniqueTenants = computed(() => {
  const tenants = new Map<string, string>()
  customRoles.value.forEach(role => {
    tenants.set(role.tenantId, role.tenantName)
  })
  return Array.from(tenants.entries()).map(([id, name]) => ({ id, name }))
})

const newAlertsCount = computed(() => {
  return securityAlerts.value.filter(alert => alert.status === 'new').length
})

// ==================== API Functions ====================

async function fetchCustomRoles(): Promise<void> {
  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 2000))

    if (Math.random() > 0.05) {
      customRoles.value = generateMockRoles()

      // Calculate metrics
      riskMetrics.value = {
        totalRoles: customRoles.value.length,
        highRiskRoles: customRoles.value.filter(r => r.riskScore >= 70).length,
        activeAlerts: securityAlerts.value.filter(a => a.status === 'new').length,
        complianceScore: Math.round(
          ((customRoles.value.length - customRoles.value.filter(r => r.riskScore >= 70).length) /
          customRoles.value.length) * 100
        ),
        trend: Math.floor(Math.random() * 20) - 10 // -10 to +10
      }
    } else {
      throw new Error('Failed to fetch custom roles')
    }
  } catch (error) {
    console.error('Error fetching custom roles:', error)
  }
}

async function fetchSecurityAlerts(): Promise<void> {
  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1500))

    if (Math.random() > 0.05) {
      securityAlerts.value = generateMockAlerts()
    } else {
      throw new Error('Failed to fetch security alerts')
    }
  } catch (error) {
    console.error('Error fetching security alerts:', error)
  }
}

async function suspendRole(roleId: string): Promise<void> {
  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1500))

    if (Math.random() > 0.05) {
      const role = customRoles.value.find(r => r.id === roleId)
      if (role) {
        role.status = 'suspended'
        role.auditTrail.unshift({
          id: `audit-suspend-${Date.now()}`,
          action: 'Role Suspended',
          user: 'system-admin@maagi.com',
          timestamp: new Date().toISOString(),
          details: 'Manually suspended by system administrator'
        })
      }
    } else {
      throw new Error('Failed to suspend role')
    }
  } catch (error) {
    console.error('Error suspending role:', error)
  }
}

async function acknowledgeAlert(alertId: string): Promise<void> {
  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1000))

    if (Math.random() > 0.05) {
      const alert = securityAlerts.value.find(a => a.id === alertId)
      if (alert) {
        alert.status = 'acknowledged'
      }
    } else {
      throw new Error('Failed to acknowledge alert')
    }
  } catch (error) {
    console.error('Error acknowledging alert:', error)
  }
}

async function resolveAlert(alertId: string): Promise<void> {
  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1000))

    if (Math.random() > 0.05) {
      const alert = securityAlerts.value.find(a => a.id === alertId)
      if (alert) {
        alert.status = 'resolved'
      }
    } else {
      throw new Error('Failed to resolve alert')
    }
  } catch (error) {
    console.error('Error resolving alert:', error)
  }
}

// ==================== Helper Functions ====================

function getRiskColor(riskLevel: string): string {
  switch (riskLevel) {
    case 'low':
      return 'bg-green-500'
    case 'medium':
      return 'bg-yellow-500'
    case 'high':
      return 'bg-orange-500'
    case 'critical':
      return 'bg-red-500'
    default:
      return 'bg-gray-500'
  }
}

function getRiskTextColor(riskLevel: string): string {
  switch (riskLevel) {
    case 'low':
      return 'text-green-700'
    case 'medium':
      return 'text-yellow-700'
    case 'high':
      return 'text-orange-700'
    case 'critical':
      return 'text-red-700'
    default:
      return 'text-gray-700'
  }
}

function getSeverityColor(severity: string): string {
  switch (severity) {
    case 'critical':
      return 'bg-red-100 text-red-800'
    case 'high':
      return 'bg-orange-100 text-orange-800'
    case 'medium':
      return 'bg-yellow-100 text-yellow-800'
    case 'low':
      return 'bg-blue-100 text-blue-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
}

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

const formatDateTime = (dateString: string) => _formatDateTime(dateString)

function toggleRoleExpansion(roleId: string): void {
  expandedRoleId.value = expandedRoleId.value === roleId ? null : roleId
}

function toggleRoleSelection(roleId: string): void {
  if (selectedRoles.value.has(roleId)) {
    selectedRoles.value.delete(roleId)
  } else {
    selectedRoles.value.add(roleId)
  }
}

function confirmSuspend(role: CustomRole): void {
  roleToSuspend.value = role
  showSuspendDialog.value = true
}

async function executeSuspend(): Promise<void> {
  if (roleToSuspend.value) {
    await suspendRole(roleToSuspend.value.id)
    showSuspendDialog.value = false
    roleToSuspend.value = null
  }
}

function viewAlertDetails(alert: SecurityAlert): void {
  selectedAlert.value = alert
  showAlertDetails.value = true
}

async function handleAcknowledgeAlert(alertId: string): Promise<void> {
  await acknowledgeAlert(alertId)
  if (selectedAlert.value?.id === alertId) {
    showAlertDetails.value = false
    selectedAlert.value = null
  }
}

async function handleResolveAlert(alertId: string): Promise<void> {
  await resolveAlert(alertId)
  if (selectedAlert.value?.id === alertId) {
    showAlertDetails.value = false
    selectedAlert.value = null
  }
}

async function refreshData(): Promise<void> {
  refreshing.value = true
  await Promise.all([fetchCustomRoles(), fetchSecurityAlerts()])
  lastUpdated.value = new Date()
  refreshing.value = false
}

function exportToCSV(): void {
  const headers = ['Role Name', 'Tenant', 'Category', 'Risk Score', 'Risk Level', 'Permissions', 'Users', 'Status', 'Created Date']
  const rows = filteredRoles.value.map(role => [
    role.name,
    role.tenantName,
    role.category,
    role.riskScore,
    role.riskLevel,
    role.permissionsCount,
    role.userCount,
    role.status,
    formatDate(role.createdDate)
  ])

  const csvContent = [
    headers.join(','),
    ...rows.map(row => row.join(','))
  ].join('\n')

  const blob = new Blob([csvContent], { type: 'text/csv' })
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `custom-roles-${new Date().toISOString().split('T')[0]}.csv`
  link.click()
  window.URL.revokeObjectURL(url)
}

// ==================== Lifecycle Hooks ====================

onMounted(async () => {
  loading.value = true
  await Promise.all([fetchCustomRoles(), fetchSecurityAlerts()])
  loading.value = false

  // Setup auto-refresh every 30 seconds
  autoRefreshInterval = window.setInterval(() => {
    refreshData()
  }, 30000)
})

onUnmounted(() => {
  if (autoRefreshInterval) {
    clearInterval(autoRefreshInterval)
  }
})
</script>

<template>
  <div class="min-h-screen bg-gray-50 p-6">
    <!-- Header Section -->
    <div class="mb-8">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-3xl font-bold text-gray-900">Custom Role Monitoring</h1>
          <p class="mt-2 text-sm text-gray-600">
            System-wide oversight of tenant custom roles and permissions
          </p>
          <p class="mt-1 text-xs text-gray-500">
            Last updated: {{ formatDateTime(lastUpdated.toISOString()) }}
          </p>
        </div>
        <button
          @click="refreshData"
          :disabled="refreshing"
          class="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-white hover:bg-blue-700 disabled:opacity-50"
        >
          <ArrowPathIcon :class="['h-5 w-5', { 'animate-spin': refreshing }]" />
          Refresh
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="text-center">
        <ArrowPathIcon class="mx-auto h-12 w-12 animate-spin text-blue-600" />
        <p class="mt-4 text-gray-600">Loading custom role data...</p>
      </div>
    </div>

    <template v-else>
      <!-- Summary Cards -->
      <div class="mb-8 grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-4">
        <!-- Total Custom Roles -->
        <div class="rounded-lg bg-white p-6 shadow">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-600">Total Custom Roles</p>
              <p class="mt-2 text-3xl font-bold text-gray-900">{{ riskMetrics.totalRoles }}</p>
              <p class="mt-2 flex items-center text-sm">
                <span
                  :class="[
                    'font-medium',
                    riskMetrics.trend >= 0 ? 'text-green-600' : 'text-red-600'
                  ]"
                >
                  {{ riskMetrics.trend >= 0 ? '↑' : '↓' }} {{ Math.abs(riskMetrics.trend) }}%
                </span>
                <span class="ml-2 text-gray-500">from last month</span>
              </p>
            </div>
            <ShieldCheckIcon class="h-12 w-12 text-blue-600" />
          </div>
        </div>

        <!-- High-Risk Roles -->
        <div class="rounded-lg bg-white p-6 shadow">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-600">High-Risk Roles</p>
              <p class="mt-2 text-3xl font-bold text-red-600">{{ riskMetrics.highRiskRoles }}</p>
              <p class="mt-2 text-sm text-gray-500">
                {{ Math.round((riskMetrics.highRiskRoles / riskMetrics.totalRoles) * 100) }}% of total
              </p>
            </div>
            <ExclamationTriangleIcon class="h-12 w-12 text-red-600" />
          </div>
        </div>

        <!-- Active Alerts -->
        <div class="rounded-lg bg-white p-6 shadow">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-600">Active Alerts</p>
              <p class="mt-2 text-3xl font-bold text-orange-600">{{ riskMetrics.activeAlerts }}</p>
              <p class="mt-2 text-sm text-blue-600 hover:text-blue-800 cursor-pointer">
                View all alerts →
              </p>
            </div>
            <div class="relative">
              <BellAlertIcon class="h-12 w-12 text-orange-600" />
              <span
                v-if="newAlertsCount > 0"
                class="absolute -top-1 -right-1 flex h-6 w-6 items-center justify-center rounded-full bg-red-600 text-xs font-bold text-white"
              >
                {{ newAlertsCount }}
              </span>
            </div>
          </div>
        </div>

        <!-- Compliance Score -->
        <div class="rounded-lg bg-white p-6 shadow">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-600">Compliance Score</p>
              <p
                :class="[
                  'mt-2 text-3xl font-bold',
                  riskMetrics.complianceScore >= 90
                    ? 'text-green-600'
                    : riskMetrics.complianceScore >= 75
                    ? 'text-yellow-600'
                    : 'text-red-600'
                ]"
              >
                {{ riskMetrics.complianceScore }}%
              </p>
              <p class="mt-2 text-sm text-gray-500">
                {{ riskMetrics.complianceScore >= 90 ? 'Excellent' : riskMetrics.complianceScore >= 75 ? 'Good' : 'Needs Improvement' }}
              </p>
            </div>
            <ClipboardDocumentCheckIcon
              :class="[
                'h-12 w-12',
                riskMetrics.complianceScore >= 90
                  ? 'text-green-600'
                  : riskMetrics.complianceScore >= 75
                  ? 'text-yellow-600'
                  : 'text-red-600'
              ]"
            />
          </div>
        </div>
      </div>

      <!-- Filters Section -->
      <div class="mb-6 rounded-lg bg-white p-6 shadow">
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-6">
          <!-- Search -->
          <div class="lg:col-span-2">
            <label class="block text-sm font-medium text-gray-700">Search</label>
            <div class="relative mt-1">
              <MagnifyingGlassIcon class="absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-gray-400" />
              <input
                v-model="searchQuery"
                type="text"
                placeholder="Search by role name or tenant..."
                class="w-full rounded-lg border border-gray-300 pl-10 pr-4 py-2 focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
              />
            </div>
          </div>

          <!-- Tenant Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700">Tenant</label>
            <select
              v-model="selectedTenant"
              class="mt-1 w-full rounded-lg border border-gray-300 px-4 py-2 focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
            >
              <option value="all">All Tenants</option>
              <option v-for="tenant in uniqueTenants" :key="tenant.id" :value="tenant.id">
                {{ tenant.name }}
              </option>
            </select>
          </div>

          <!-- Risk Level Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700">Risk Level</label>
            <select
              v-model="selectedRiskLevel"
              class="mt-1 w-full rounded-lg border border-gray-300 px-4 py-2 focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
            >
              <option value="all">All Levels</option>
              <option value="low">Low</option>
              <option value="medium">Medium</option>
              <option value="high">High</option>
              <option value="critical">Critical</option>
            </select>
          </div>

          <!-- Category Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700">Category</label>
            <select
              v-model="selectedCategory"
              class="mt-1 w-full rounded-lg border border-gray-300 px-4 py-2 focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
            >
              <option value="all">All Categories</option>
              <option value="SYSTEM">SYSTEM</option>
              <option value="AGENCY">AGENCY</option>
              <option value="EXTERNAL">EXTERNAL</option>
              <option value="SERVICE">SERVICE</option>
            </select>
          </div>

          <!-- Sort By -->
          <div>
            <label class="block text-sm font-medium text-gray-700">Sort By</label>
            <select
              v-model="sortBy"
              class="mt-1 w-full rounded-lg border border-gray-300 px-4 py-2 focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
            >
              <option value="riskScore">Risk Score</option>
              <option value="createdDate">Created Date</option>
              <option value="tenant">Tenant</option>
              <option value="roleName">Role Name</option>
            </select>
          </div>
        </div>

        <!-- Export Button -->
        <div class="mt-4 flex justify-end">
          <button
            @click="exportToCSV"
            class="flex items-center gap-2 rounded-lg bg-green-600 px-4 py-2 text-white hover:bg-green-700"
          >
            <DocumentArrowDownIcon class="h-5 w-5" />
            Export to CSV
          </button>
        </div>
      </div>

      <!-- Main Data Table -->
      <div class="rounded-lg bg-white shadow overflow-hidden">
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                  <input
                    type="checkbox"
                    class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                  />
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                  Role Name
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                  Tenant
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                  Category
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                  Risk Score
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                  Permissions
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                  Users
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                  Created Date
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                  Status
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-200 bg-white">
              <template v-for="role in paginatedRoles" :key="role.id">
                <!-- Main Row -->
                <tr :class="{ 'bg-gray-50': expandedRoleId === role.id }">
                  <td class="px-6 py-4">
                    <input
                      type="checkbox"
                      :checked="selectedRoles.has(role.id)"
                      @change="toggleRoleSelection(role.id)"
                      class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                    />
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center">
                      <button
                        @click="toggleRoleExpansion(role.id)"
                        class="mr-2 text-gray-400 hover:text-gray-600"
                      >
                        <ChevronDownIcon
                          v-if="expandedRoleId !== role.id"
                          class="h-5 w-5"
                        />
                        <ChevronUpIcon v-else class="h-5 w-5" />
                      </button>
                      <div>
                        <div class="text-sm font-medium text-gray-900">{{ role.name }}</div>
                        <div class="text-xs text-gray-500">Custom Role</div>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <a href="#" class="text-sm text-blue-600 hover:text-blue-800">
                      {{ role.tenantName }}
                    </a>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span class="inline-flex rounded-full bg-gray-100 px-2 py-1 text-xs font-semibold text-gray-800">
                      {{ role.category }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center gap-2">
                      <div class="w-32 bg-gray-200 rounded-full h-2">
                        <div
                          :class="['h-2 rounded-full', getRiskColor(role.riskLevel)]"
                          :style="{ width: `${role.riskScore}%` }"
                        ></div>
                      </div>
                      <span :class="['text-sm font-medium', getRiskTextColor(role.riskLevel)]">
                        {{ role.riskScore }}
                      </span>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                    {{ role.permissionsCount }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                    {{ role.userCount }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {{ formatDate(role.createdDate) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span
                      :class="[
                        'inline-flex rounded-full px-2 py-1 text-xs font-semibold',
                        role.status === 'active'
                          ? 'bg-green-100 text-green-800'
                          : role.status === 'flagged'
                          ? 'bg-yellow-100 text-yellow-800'
                          : 'bg-red-100 text-red-800'
                      ]"
                    >
                      {{ role.status.charAt(0).toUpperCase() + role.status.slice(1) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm">
                    <div class="flex gap-2">
                      <button
                        @click="toggleRoleExpansion(role.id)"
                        class="text-blue-600 hover:text-blue-800"
                        title="View Details"
                      >
                        <EyeIcon class="h-5 w-5" />
                      </button>
                      <button
                        class="text-yellow-600 hover:text-yellow-800"
                        title="Audit"
                      >
                        <FlagIcon class="h-5 w-5" />
                      </button>
                      <button
                        v-if="role.status !== 'suspended'"
                        @click="confirmSuspend(role)"
                        class="text-red-600 hover:text-red-800"
                        title="Suspend"
                      >
                        <NoSymbolIcon class="h-5 w-5" />
                      </button>
                    </div>
                  </td>
                </tr>

                <!-- Expanded Risk Analysis Row -->
                <tr v-if="expandedRoleId === role.id" class="bg-gray-50">
                  <td colspan="10" class="px-6 py-4">
                    <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
                      <!-- Permission Breakdown -->
                      <div>
                        <h4 class="mb-3 text-sm font-semibold text-gray-900">
                          Permission Breakdown
                        </h4>
                        <div class="space-y-2">
                          <div
                            v-for="permission in role.permissions"
                            :key="permission.id"
                            class="flex items-center justify-between rounded-lg bg-white p-3"
                          >
                            <div class="flex-1">
                              <div class="text-sm font-medium text-gray-900">
                                {{ permission.name }}
                              </div>
                              <div class="text-xs text-gray-500">
                                {{ permission.description }}
                              </div>
                            </div>
                            <span
                              :class="[
                                'ml-4 inline-flex rounded-full px-2 py-1 text-xs font-semibold',
                                permission.riskLevel === 'high'
                                  ? 'bg-red-100 text-red-800'
                                  : permission.riskLevel === 'medium'
                                  ? 'bg-yellow-100 text-yellow-800'
                                  : 'bg-green-100 text-green-800'
                              ]"
                            >
                              {{ permission.riskLevel }}
                            </span>
                          </div>
                        </div>
                      </div>

                      <!-- Risk Factors & Audit Trail -->
                      <div class="space-y-6">
                        <!-- Risk Factors -->
                        <div>
                          <h4 class="mb-3 text-sm font-semibold text-gray-900">Risk Factors</h4>
                          <div class="space-y-2">
                            <div
                              v-for="(factor, index) in role.riskFactors"
                              :key="index"
                              class="flex items-start gap-2 rounded-lg bg-red-50 p-3"
                            >
                              <ExclamationTriangleIcon class="h-5 w-5 flex-shrink-0 text-red-600" />
                              <p class="text-sm text-red-800">{{ factor }}</p>
                            </div>
                          </div>
                        </div>

                        <!-- Affected Users -->
                        <div>
                          <h4 class="mb-3 text-sm font-semibold text-gray-900">
                            Affected Users
                          </h4>
                          <div class="rounded-lg bg-white p-3">
                            <p class="text-sm text-gray-900">
                              <span class="font-semibold">{{ role.userCount }}</span> users have this role assigned
                            </p>
                          </div>
                        </div>

                        <!-- Audit Trail -->
                        <div>
                          <h4 class="mb-3 text-sm font-semibold text-gray-900">Audit Trail</h4>
                          <div class="space-y-2">
                            <div
                              v-for="entry in role.auditTrail.slice(0, 3)"
                              :key="entry.id"
                              class="rounded-lg bg-white p-3"
                            >
                              <div class="flex items-center justify-between">
                                <span class="text-sm font-medium text-gray-900">
                                  {{ entry.action }}
                                </span>
                                <span class="text-xs text-gray-500">
                                  {{ formatDateTime(entry.timestamp) }}
                                </span>
                              </div>
                              <p class="mt-1 text-xs text-gray-600">
                                {{ entry.details }} - by {{ entry.user }}
                              </p>
                            </div>
                          </div>
                        </div>

                        <!-- Recommendations -->
                        <div>
                          <h4 class="mb-3 text-sm font-semibold text-gray-900">
                            Recommendations
                          </h4>
                          <div class="rounded-lg bg-blue-50 p-3">
                            <ul class="list-disc list-inside space-y-1 text-sm text-blue-800">
                              <li v-if="role.riskScore >= 70">
                                Consider reviewing and reducing assigned permissions
                              </li>
                              <li v-if="role.permissions.some(p => p.riskLevel === 'high')">
                                Remove high-risk permissions if not essential
                              </li>
                              <li v-if="role.userCount > 20">
                                High number of users - consider splitting into more specific roles
                              </li>
                              <li>Regular periodic review recommended</li>
                            </ul>
                          </div>
                        </div>
                      </div>
                    </div>
                  </td>
                </tr>
              </template>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div class="flex items-center justify-between border-t border-gray-200 bg-white px-6 py-3">
          <div class="text-sm text-gray-700">
            Showing
            <span class="font-medium">{{ (currentPage - 1) * itemsPerPage + 1 }}</span>
            to
            <span class="font-medium">{{ Math.min(currentPage * itemsPerPage, filteredRoles.length) }}</span>
            of
            <span class="font-medium">{{ filteredRoles.length }}</span>
            results
          </div>
          <div class="flex gap-2">
            <button
              @click="currentPage--"
              :disabled="currentPage === 1"
              class="rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
            >
              Previous
            </button>
            <button
              @click="currentPage++"
              :disabled="currentPage === totalPages"
              class="rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
            >
              Next
            </button>
          </div>
        </div>
      </div>

      <!-- Active Alerts Widget -->
      <div class="mt-6 rounded-lg bg-white shadow">
        <div class="border-b border-gray-200 px-6 py-4">
          <div class="flex items-center justify-between">
            <h3 class="text-lg font-semibold text-gray-900">Active Security Alerts</h3>
            <span
              v-if="newAlertsCount > 0"
              class="inline-flex items-center rounded-full bg-red-100 px-3 py-1 text-xs font-semibold text-red-800"
            >
              {{ newAlertsCount }} New
            </span>
          </div>
        </div>
        <div class="divide-y divide-gray-200">
          <div
            v-for="alert in securityAlerts.filter(a => a.status !== 'resolved').slice(0, 5)"
            :key="alert.id"
            class="px-6 py-4 hover:bg-gray-50 cursor-pointer"
            @click="viewAlertDetails(alert)"
          >
            <div class="flex items-start justify-between">
              <div class="flex-1">
                <div class="flex items-center gap-3">
                  <span :class="['inline-flex rounded-full px-2 py-1 text-xs font-semibold', getSeverityColor(alert.severity)]">
                    {{ alert.severity.toUpperCase() }}
                  </span>
                  <span class="text-sm font-medium text-gray-900">
                    {{ alert.type.replace(/_/g, ' ').replace(/\b\w/g, l => l.toUpperCase()) }}
                  </span>
                  <span
                    v-if="alert.status === 'new'"
                    class="inline-flex rounded-full bg-blue-100 px-2 py-1 text-xs font-semibold text-blue-800"
                  >
                    NEW
                  </span>
                </div>
                <p class="mt-1 text-sm text-gray-600">{{ alert.description }}</p>
                <div class="mt-2 flex items-center gap-4 text-xs text-gray-500">
                  <span>Tenant: {{ alert.tenantName }}</span>
                  <span>Role: {{ alert.roleName }}</span>
                  <span>{{ formatDateTime(alert.timestamp) }}</span>
                </div>
              </div>
              <ChevronDownIcon class="h-5 w-5 text-gray-400 transform -rotate-90" />
            </div>
          </div>
        </div>
      </div>

      <!-- Risk Scoring Algorithm Info -->
      <div class="mt-6 rounded-lg bg-blue-50 p-6">
        <h3 class="mb-4 text-lg font-semibold text-gray-900">Risk Scoring Algorithm</h3>
        <p class="mb-4 text-sm text-gray-700">
          Risk scores are calculated using a weighted algorithm that considers multiple factors:
        </p>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-5">
          <div class="rounded-lg bg-white p-4">
            <div class="text-2xl font-bold text-blue-600">30%</div>
            <div class="mt-1 text-sm text-gray-900">Number of Permissions</div>
            <div class="mt-1 text-xs text-gray-600">Total count of assigned permissions</div>
          </div>
          <div class="rounded-lg bg-white p-4">
            <div class="text-2xl font-bold text-blue-600">40%</div>
            <div class="mt-1 text-sm text-gray-900">Sensitivity Level</div>
            <div class="mt-1 text-xs text-gray-600">Risk level of individual permissions</div>
          </div>
          <div class="rounded-lg bg-white p-4">
            <div class="text-2xl font-bold text-blue-600">15%</div>
            <div class="mt-1 text-sm text-gray-900">Cross-Tenant Access</div>
            <div class="mt-1 text-xs text-gray-600">Multi-tenant permission grants</div>
          </div>
          <div class="rounded-lg bg-white p-4">
            <div class="text-2xl font-bold text-blue-600">10%</div>
            <div class="mt-1 text-sm text-gray-900">User Count</div>
            <div class="mt-1 text-xs text-gray-600">Number of affected users</div>
          </div>
          <div class="rounded-lg bg-white p-4">
            <div class="text-2xl font-bold text-blue-600">5%</div>
            <div class="mt-1 text-sm text-gray-900">Recent Changes</div>
            <div class="mt-1 text-xs text-gray-600">Frequency of modifications</div>
          </div>
        </div>
      </div>
    </template>

    <!-- Suspend Role Dialog -->
    <div
      v-if="showSuspendDialog"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-50"
    >
      <div class="w-full max-w-md rounded-lg bg-white p-6 shadow-xl">
        <h3 class="text-lg font-semibold text-gray-900">Suspend Custom Role</h3>
        <p class="mt-2 text-sm text-gray-600">
          Are you sure you want to suspend the role
          <span class="font-semibold">{{ roleToSuspend?.name }}</span>? This will prevent all
          users with this role from accessing its associated permissions.
        </p>
        <div class="mt-6 flex gap-3">
          <button
            @click="executeSuspend"
            class="flex-1 rounded-lg bg-red-600 px-4 py-2 text-white hover:bg-red-700"
          >
            Suspend Role
          </button>
          <button
            @click="showSuspendDialog = false"
            class="flex-1 rounded-lg border border-gray-300 bg-white px-4 py-2 text-gray-700 hover:bg-gray-50"
          >
            Cancel
          </button>
        </div>
      </div>
    </div>

    <!-- Alert Details Dialog -->
    <div
      v-if="showAlertDetails && selectedAlert"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-50"
    >
      <div class="w-full max-w-2xl rounded-lg bg-white p-6 shadow-xl">
        <div class="flex items-start justify-between">
          <div>
            <h3 class="text-lg font-semibold text-gray-900">Security Alert Details</h3>
            <span :class="['mt-2 inline-flex rounded-full px-2 py-1 text-xs font-semibold', getSeverityColor(selectedAlert.severity)]">
              {{ selectedAlert.severity.toUpperCase() }}
            </span>
          </div>
          <button
            @click="showAlertDetails = false"
            class="text-gray-400 hover:text-gray-600"
          >
            <XCircleIcon class="h-6 w-6" />
          </button>
        </div>

        <div class="mt-4 space-y-4">
          <div>
            <label class="text-sm font-medium text-gray-700">Type</label>
            <p class="mt-1 text-sm text-gray-900">
              {{ selectedAlert.type.replace(/_/g, ' ').replace(/\b\w/g, l => l.toUpperCase()) }}
            </p>
          </div>
          <div>
            <label class="text-sm font-medium text-gray-700">Description</label>
            <p class="mt-1 text-sm text-gray-900">{{ selectedAlert.description }}</p>
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="text-sm font-medium text-gray-700">Tenant</label>
              <p class="mt-1 text-sm text-gray-900">{{ selectedAlert.tenantName }}</p>
            </div>
            <div>
              <label class="text-sm font-medium text-gray-700">Role</label>
              <p class="mt-1 text-sm text-gray-900">{{ selectedAlert.roleName }}</p>
            </div>
          </div>
          <div>
            <label class="text-sm font-medium text-gray-700">Timestamp</label>
            <p class="mt-1 text-sm text-gray-900">{{ formatDateTime(selectedAlert.timestamp) }}</p>
          </div>
          <div>
            <label class="text-sm font-medium text-gray-700">Status</label>
            <p class="mt-1">
              <span
                :class="[
                  'inline-flex rounded-full px-2 py-1 text-xs font-semibold',
                  selectedAlert.status === 'new'
                    ? 'bg-blue-100 text-blue-800'
                    : selectedAlert.status === 'acknowledged'
                    ? 'bg-yellow-100 text-yellow-800'
                    : 'bg-green-100 text-green-800'
                ]"
              >
                {{ selectedAlert.status.toUpperCase() }}
              </span>
            </p>
          </div>
        </div>

        <div class="mt-6 flex gap-3">
          <button
            v-if="selectedAlert.status === 'new'"
            @click="handleAcknowledgeAlert(selectedAlert.id)"
            class="flex items-center gap-2 rounded-lg bg-yellow-600 px-4 py-2 text-white hover:bg-yellow-700"
          >
            <FlagIcon class="h-5 w-5" />
            Acknowledge
          </button>
          <button
            v-if="selectedAlert.status !== 'resolved'"
            @click="handleResolveAlert(selectedAlert.id)"
            class="flex items-center gap-2 rounded-lg bg-green-600 px-4 py-2 text-white hover:bg-green-700"
          >
            <CheckCircleIcon class="h-5 w-5" />
            Resolve
          </button>
          <button
            @click="showAlertDetails = false"
            class="flex-1 rounded-lg border border-gray-300 bg-white px-4 py-2 text-gray-700 hover:bg-gray-50"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
