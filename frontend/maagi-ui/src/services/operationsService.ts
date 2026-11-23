/**
 * Operations Service
 *
 * API service for managing staff, commissions, and performance metrics
 */

import type { Staff, Commission, PerformanceKPI, OperationsFilters, CommissionFilters } from '@/types/operations'
import { apiClient } from './apiClient'

export const operationsService = {
  /**
   * Get all staff members with optional filters
   */
  async getStaff(filters?: OperationsFilters): Promise<Staff[]> {
    const params = new URLSearchParams()
    if (filters) {
      Object.entries(filters).forEach(([key, value]) => {
        if (value) params.append(key, value)
      })
    }

    const response = await apiClient.get(`/staff?${params.toString()}`)
    return response.data
  },

  /**
   * Get a single staff member by ID
   */
  async getStaffMember(id: string): Promise<Staff> {
    const response = await apiClient.get(`/staff/${id}`)
    return response.data
  },

  /**
   * Create a new staff member
   */
  async createStaff(data: Partial<Staff>): Promise<Staff> {
    const response = await apiClient.post('/staff', data)
    return response.data
  },

  /**
   * Update staff information
   */
  async updateStaff(id: string, data: Partial<Staff>): Promise<Staff> {
    const response = await apiClient.put(`/staff/${id}`, data)
    return response.data
  },

  /**
   * Delete a staff member
   */
  async deleteStaff(id: string): Promise<void> {
    await apiClient.delete(`/staff/${id}`)
  },

  /**
   * Get all commissions with optional filters
   */
  async getCommissions(filters?: CommissionFilters): Promise<Commission[]> {
    const params = new URLSearchParams()
    if (filters) {
      Object.entries(filters).forEach(([key, value]) => {
        if (value) params.append(key, value)
      })
    }

    const response = await apiClient.get(`/commissions?${params.toString()}`)
    return response.data
  },

  /**
   * Get a single commission by ID
   */
  async getCommission(id: string): Promise<Commission> {
    const response = await apiClient.get(`/commissions/${id}`)
    return response.data
  },

  /**
   * Create a new commission
   */
  async createCommission(data: Partial<Commission>): Promise<Commission> {
    const response = await apiClient.post('/commissions', data)
    return response.data
  },

  /**
   * Update commission status
   */
  async updateCommissionStatus(id: string, status: string): Promise<Commission> {
    const response = await apiClient.patch(`/commissions/${id}`, { status })
    return response.data
  },

  /**
   * Approve a commission
   */
  async approveCommission(id: string): Promise<Commission> {
    const response = await apiClient.post(`/commissions/${id}/approve`)
    return response.data
  },

  /**
   * Get performance KPIs
   */
  async getPerformanceKPIs(): Promise<PerformanceKPI[]> {
    const response = await apiClient.get('/operations/kpis')
    return response.data
  },

  /**
   * Get staff performance metrics
   */
  async getStaffPerformance(staffId: string): Promise<PerformanceKPI[]> {
    const response = await apiClient.get(`/staff/${staffId}/performance`)
    return response.data
  }
}
