/**
 * Owner Portal API Service
 * Handles all owner-facing portal API operations using /me pattern
 * These endpoints are privacy-compliant and designed for property owners
 */

import type { AxiosResponse } from 'axios'
import { apiClient, handleApiResponse } from './apiClient'
import type {
  TenantPaymentStatus,
  PaymentStatusFilters,
  PaymentStatusListResponse,
  LegalDocument,
  LegalDocumentFilters,
  LegalDocumentListResponse,
  OwnerMessage,
  SendMessageRequest,
  MessageFilters,
  MessageListResponse,
  MessageThread,
  UnreadMessageCount,
  OwnerActivity,
  ActivityFilters,
  ActivityListResponse,
  HomeDashboard,
  OwnerProperty,
  PropertyFilters,
  PropertyListResponse,
  ManagementAgreement,
  AgreementFilters,
  AgreementListResponse,
  MaintenanceRequest,
  MaintenanceFilters,
  MaintenanceListResponse,
  AnnualOwnerStatement,
  OwnerPortalStatementFilters,
  OwnerPortalStatementsResponse,
  OwnerStatementPreview
} from '@/types/ownerPortal'
import type { ApiResponse } from '@/types/api'
import { formatMoney as currencyFormatMoney, getDefaultCurrency } from '@/utils/currency'

export class OwnerPortalService {
  private readonly baseUrl = '/owners/me'

  // ========== Payment Status Endpoints ==========

  /**
   * Get payment statuses for authenticated owner's properties
   * Tenant names are sanitized to "First L." format for privacy
   */
  async getMyPayments(filters?: PaymentStatusFilters): Promise<PaymentStatusListResponse> {
    const response: AxiosResponse<ApiResponse<PaymentStatusListResponse>> = await apiClient.get(
      `${this.baseUrl}/payments`,
      { params: filters }
    )
    return handleApiResponse(response)
  }

  /**
   * Get overdue payment statuses only
   */
  async getMyOverduePayments(filters?: PaymentStatusFilters): Promise<PaymentStatusListResponse> {
    const response: AxiosResponse<ApiResponse<PaymentStatusListResponse>> = await apiClient.get(
      `${this.baseUrl}/payments/overdue`,
      { params: filters }
    )
    return handleApiResponse(response)
  }

  // ========== Legal Document Endpoints ==========

  /**
   * Get legal documents accessible to authenticated owner
   * Includes: agreements, leases, inspections, court rulings, tax docs
   */
  async getMyDocuments(filters?: LegalDocumentFilters): Promise<LegalDocumentListResponse> {
    const response: AxiosResponse<ApiResponse<LegalDocumentListResponse>> = await apiClient.get(
      `${this.baseUrl}/documents`,
      { params: filters }
    )
    return handleApiResponse(response)
  }

  /**
   * Search legal documents by query string
   */
  async searchMyDocuments(query: string, filters?: LegalDocumentFilters): Promise<LegalDocumentListResponse> {
    const response: AxiosResponse<ApiResponse<LegalDocumentListResponse>> = await apiClient.get(
      `${this.baseUrl}/documents/search`,
      { params: { ...filters, q: query } }
    )
    return handleApiResponse(response)
  }

  // ========== Message Endpoints ==========
  // Communication with agency only - NO direct tenant contact

  /**
   * Get messages for authenticated owner
   * Messages are between owner and agency only
   */
  async getMyMessages(filters?: MessageFilters): Promise<MessageListResponse> {
    const response: AxiosResponse<ApiResponse<MessageListResponse>> = await apiClient.get(
      `${this.baseUrl}/messages`,
      { params: filters }
    )
    return handleApiResponse(response)
  }

  /**
   * Send a message to agency
   * Enforces privacy boundary: owners can only message agency managers
   */
  async sendMessage(data: SendMessageRequest): Promise<OwnerMessage> {
    // Map frontend field names to backend API field names
    const apiRequest = {
      topic: data.topic,
      message_text: data.message_text,
      property_id: data.related_property_id,
      parent_id: data.parent_message_id
    }
    const response: AxiosResponse<ApiResponse<OwnerMessage>> = await apiClient.post(
      `${this.baseUrl}/messages`,
      apiRequest
    )
    return handleApiResponse(response)
  }

  /**
   * Mark a message as read
   */
  async markMessageAsRead(messageId: string): Promise<void> {
    const response: AxiosResponse<ApiResponse<void>> = await apiClient.put(
      `${this.baseUrl}/messages/${messageId}/read`
    )
    return handleApiResponse(response)
  }

  /**
   * Get count of unread messages
   */
  async getUnreadMessageCount(): Promise<number> {
    const response: AxiosResponse<ApiResponse<UnreadMessageCount>> = await apiClient.get(
      `${this.baseUrl}/messages/unread-count`
    )
    const result = handleApiResponse(response)
    return result.count
  }

  /**
   * Get message thread (parent message and all replies)
   */
  async getMessageThread(parentMessageId: string): Promise<MessageThread> {
    const response: AxiosResponse<ApiResponse<MessageThread>> = await apiClient.get(
      `${this.baseUrl}/messages/threads/${parentMessageId}`
    )
    return handleApiResponse(response)
  }

  // ========== Activity Timeline Endpoints ==========

  /**
   * Get activity timeline for authenticated owner
   * Includes: payments, maintenance, documents, communications, etc.
   */
  async getMyActivities(filters?: ActivityFilters): Promise<ActivityListResponse> {
    const response: AxiosResponse<ApiResponse<ActivityListResponse>> = await apiClient.get(
      `${this.baseUrl}/activities`,
      { params: filters }
    )
    return handleApiResponse(response)
  }

  /**
   * Get recent activities (last 10 activities)
   */
  async getMyRecentActivities(): Promise<OwnerActivity[]> {
    const response: AxiosResponse<ApiResponse<OwnerActivity[]>> = await apiClient.get(
      `${this.baseUrl}/activities/recent`
    )
    return handleApiResponse(response)
  }

  /**
   * Get urgent activities (warnings and errors only)
   */
  async getMyUrgentActivities(): Promise<OwnerActivity[]> {
    const response: AxiosResponse<ApiResponse<OwnerActivity[]>> = await apiClient.get(
      `${this.baseUrl}/activities/urgent`
    )
    return handleApiResponse(response)
  }

  // ========== Home Dashboard Endpoint ==========

  /**
   * Get home dashboard summary for authenticated owner
   * Returns aggregated data: profile, financial summary, recent activities, and alerts
   */
  async getMyHome(): Promise<HomeDashboard> {
    const response: AxiosResponse<ApiResponse<HomeDashboard>> = await apiClient.get(
      `${this.baseUrl}/home`
    )
    return handleApiResponse(response)
  }

  // ========== Property Endpoints ==========

  /**
   * Get properties owned by authenticated owner
   * Returns list of properties with ownership details, current leases, and agreements
   */
  async getMyProperties(filters?: PropertyFilters): Promise<PropertyListResponse> {
    const response: AxiosResponse<ApiResponse<PropertyListResponse>> = await apiClient.get(
      `${this.baseUrl}/properties`,
      { params: filters }
    )
    return handleApiResponse(response)
  }

  // ========== Maintenance Endpoints ==========

  /**
   * Get maintenance requests across all properties owned by the authenticated owner
   */
  async getMyMaintenance(filters?: MaintenanceFilters): Promise<MaintenanceListResponse> {
    const response: AxiosResponse<ApiResponse<MaintenanceListResponse>> = await apiClient.get(
      `${this.baseUrl}/maintenance`,
      { params: filters }
    )
    return handleApiResponse(response)
  }

  // ========== Agreement Endpoints ==========

  /**
   * Get management agreements for authenticated owner
   * Returns list of management agreements with property details and terms
   */
  async getMyAgreements(filters?: AgreementFilters): Promise<AgreementListResponse> {
    const response: AxiosResponse<ApiResponse<AgreementListResponse>> = await apiClient.get(
      `${this.baseUrl}/agreements`,
      { params: filters }
    )
    return handleApiResponse(response)
  }

  async getMyEngagements(): Promise<any[]> {
    const response = await apiClient.get('/owners/me/agreements')
    return response.data?.data || response.data || []
  }

  /**
   * Get specific agreement by ID
   */
  async getMyAgreementById(agreementId: string): Promise<ManagementAgreement> {
    const response: AxiosResponse<ApiResponse<ManagementAgreement>> = await apiClient.get(
      `${this.baseUrl}/agreements/${agreementId}`
    )
    return handleApiResponse(response)
  }

  // ========== Analytics Endpoints ==========

  /**
   * Get analytics data for the authenticated owner's properties.
   * Returns revenue/occupancy trends, property performance, and collection metrics.
   */
  async getMyAnalytics(): Promise<any> {
    const response: AxiosResponse<ApiResponse<any>> = await apiClient.get(
      `${this.baseUrl}/analytics`
    )
    return handleApiResponse(response)
  }

  // ========== Annual Statement Endpoints ==========

  /**
   * Get the annual owner account statement for a given year.
   * Returns a complete month-by-month breakdown of collections, expenses, and balance.
   */
  async getAnnualStatement(year: number): Promise<AnnualOwnerStatement> {
    const response: AxiosResponse<ApiResponse<AnnualOwnerStatement>> = await apiClient.get(
      `${this.baseUrl}/reports/annual-statement`,
      { params: { year } }
    )
    return handleApiResponse(response)
  }

  /**
   * Export the annual statement as a PDF and return a Blob for browser download.
   */
  async exportAnnualStatement(year: number): Promise<Blob> {
    const response = await apiClient.get(
      `${this.baseUrl}/reports/annual-statement/export`,
      {
        params: { year, format: 'pdf' },
        responseType: 'blob'
      }
    )
    return response.data as Blob
  }

  // ========== Portal Statements Endpoints ==========

  /**
   * List persisted monthly statements for the authenticated owner.
   * Backend derives owner_id from JWT — no owner_id in the URL.
   * Drafts are omitted by default unless payment_status=draft is sent explicitly.
   */
  async listMyStatements(filters?: OwnerPortalStatementFilters): Promise<OwnerPortalStatementsResponse> {
    const response: AxiosResponse<ApiResponse<OwnerPortalStatementsResponse>> = await apiClient.get(
      `${this.baseUrl}/statements`,
      { params: filters }
    )
    return handleApiResponse(response)
  }

  /**
   * Fetch the live preview for the current (or specified) month.
   * Always returns 200 even when there is no data for the period.
   * @param period Optional YYYY-MM string; defaults to current month UTC on the backend.
   */
  async getMyStatementPreview(period?: string): Promise<OwnerStatementPreview> {
    const response: AxiosResponse<ApiResponse<OwnerStatementPreview>> = await apiClient.get(
      `${this.baseUrl}/statements/preview`,
      { params: period ? { period } : {} }
    )
    return handleApiResponse(response)
  }

  // ========== Utility Methods ==========

  /**
   * Check if a payment status is overdue
   */
  isPaymentOverdue(payment: TenantPaymentStatus): boolean {
    return payment.payment_status === 'overdue'
  }

  /**
   * Get severity color class for activity
   */
  getActivitySeverityClass(activity: OwnerActivity): string {
    const severityMap: Record<string, string> = {
      info: 'text-blue-600',
      warning: 'text-yellow-600',
      error: 'text-red-600',
      success: 'text-green-600'
    }
    return severityMap[activity.severity] || 'text-gray-600'
  }

  /**
   * Format money amount with currency
   */
  /**
   * @deprecated Use `formatMoney` from `@/utils/currency` instead.
   */
  formatMoney(amount: number, currency: string = getDefaultCurrency()): string {
    return currencyFormatMoney(amount, currency)
  }

  /**
   * Get human-readable payment status label
   */
  getPaymentStatusLabel(status: string): string {
    const statusLabels: Record<string, string> = {
      paid: 'Paid',
      pending: 'Pending',
      overdue: 'Overdue',
      partial: 'Partially Paid'
    }
    return statusLabels[status] || status
  }

  /**
   * Get human-readable document type label
   */
  getDocumentTypeLabel(type: string): string {
    const typeLabels: Record<string, string> = {
      agreement: 'Management Agreement',
      lease: 'Lease Contract',
      inspection: 'Inspection Report',
      court_ruling: 'Court Ruling',
      tax_document: 'Tax Document',
      other: 'Other Document'
    }
    return typeLabels[type] || type
  }
}

// Export singleton instance
export const ownerPortalService = new OwnerPortalService()
