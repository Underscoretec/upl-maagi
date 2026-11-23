/**
 * Operations and Staff Management Types
 *
 * Types for managing staff members, commissions, and performance metrics
 */

export type StaffRole =
  | 'agent'
  | 'leasing_agent'
  | 'property_manager'
  | 'finance_manager'
  | 'maintenance_coordinator'
  | 'admin'

export type StaffStatus =
  | 'active'
  | 'inactive'
  | 'on_leave'
  | 'suspended'

export type CommissionStatus =
  | 'pending'
  | 'approved'
  | 'paid'
  | 'disputed'
  | 'cancelled'

export type CommissionType =
  | 'lease_signing'
  | 'renewal'
  | 'sale'
  | 'referral'
  | 'other'

export interface StaffAgent {
  id: string
  name: string
  role: string
  email?: string
  phone?: string
  avatar?: string
}

export interface CommissionTransaction {
  id: string
  type: CommissionType
  property: string
  propertyId?: string
  date: string
  amount: number
  description?: string
}

export interface Commission {
  id: string
  agent: StaffAgent
  transaction: CommissionTransaction
  amount: number
  status: CommissionStatus
  percentage?: number
  dueDate?: string
  paidDate?: string
  notes?: string
  createdAt: string
  updatedAt: string
}

export interface Staff {
  id: string
  name: string
  email: string
  phone?: string
  role: StaffRole
  status: StaffStatus

  // Performance metrics
  performance?: number
  totalRevenue?: number
  activeDeals?: number
  completedDeals?: number
  avgDealValue?: number

  // Commission data
  commissionsPending?: number
  commissionsApproved?: number
  commissionsPaid?: number
  totalCommissions?: number

  // Assignment
  assignedProperties?: string[]
  assignedClients?: string[]
  department?: string
  manager?: string

  // Metadata
  hireDate?: string
  avatar?: string
  bio?: string
  certifications?: string[]
  createdAt: string
  updatedAt: string
  lastActive?: string
}

export interface PerformanceKPI {
  id: string
  name: string
  value: number
  target?: number
  unit: string
  trend?: 'up' | 'down' | 'stable'
  change?: number
  period: string
}

export interface StaffPerformanceMetrics {
  totalRevenue: number
  avgPerformance: number
  activeDeals: number
  commissionsDue: number
  completedThisMonth: number
  satisfactionScore?: number
}

export interface OperationsFilters {
  role?: StaffRole
  status?: StaffStatus
  department?: string
  search?: string
}

export interface CommissionFilters {
  status?: CommissionStatus
  type?: CommissionType
  agent_id?: string
  date_from?: string
  date_to?: string
}

export interface OperationsStats {
  totalStaff: number
  activeStaff: number
  pendingCommissions: number
  totalCommissionsValue: number
  avgPerformance: number
}
