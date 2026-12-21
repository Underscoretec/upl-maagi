export interface PropertyTaxOwner {
  id: string
  propertyId: string
  ownerId: string
  ownerName: string
  managementType: 'self_managed' | 'maagi_managed'
  startDate: string
  endDate?: string
  isActive: boolean
}

export interface TaxCenter {
  id: string
  name: string
  code: string
  address: string
  city: string
  postalCode: string
  contactEmail?: string
  contactPhone?: string
}

export interface TaxNotice {
  id: string
  propertyId: string
  taxCenterId: string
  taxYear: number
  noticeDate: string
  dueDate: string
  totalAmount: number
  currency: string
  noticeNumber: string
  description?: string
  status: 'pending' | 'paid' | 'overdue' | 'disputed'
  attachments?: TaxDocument[]
  createdAt: string
  updatedAt: string
}

export interface TaxInstallment {
  id: string
  taxNoticeId: string
  installmentNumber: 1 | 2 | 3 | 4
  dueDate: string
  amount: number
  paidAmount: number
  paidDate?: string
  status: 'pending' | 'paid' | 'overdue' | 'partial'
  paymentMethod?: string
  transactionReference?: string
  penalties?: TaxPenalty[]
}

export interface TaxPayment {
  id: string
  taxNoticeId: string
  installmentId?: string
  amount: number
  paymentDate: string
  paymentMethod: 'bank_transfer' | 'check' | 'cash' | 'online' | 'other'
  transactionReference?: string
  receiptNumber?: string
  notes?: string
  attachments?: TaxDocument[]
  createdBy: string
  createdAt: string
}

export interface TaxPenalty {
  id: string
  taxNoticeId: string
  installmentId?: string
  penaltyType: 'late_payment' | 'interest' | 'administrative' | 'other'
  amount: number
  assessedDate: string
  reason: string
  status: 'pending' | 'paid' | 'disputed' | 'waived'
  paidDate?: string
  paidAmount?: number
}

export interface AmendingDeclaration {
  id: string
  propertyId: string
  taxYear: number
  quarter: 1 | 2 | 3 | 4
  declarationType: 'rent_change' | 'status_change' | 'other'
  previousValue?: string
  newValue: string
  reason: string
  submissionDate: string
  status: 'draft' | 'submitted' | 'approved' | 'rejected'
  notes?: string
  attachments?: TaxDocument[]
}

export interface LegalProceeding {
  id: string
  propertyId: string
  taxNoticeId?: string
  proceedingType: 'free_summons' | 'summons' | 'rent_opposition' | 'closure' | 'seizure' | 'other'
  issueDate: string
  description: string
  amount?: number
  status: 'active' | 'resolved' | 'cancelled' | 'appealed'
  resolvedDate?: string
  resolution?: string
  legalReference?: string
  attachments?: TaxDocument[]
  createdAt: string
  updatedAt: string
}

export interface TaxDocument {
  id: string
  filename: string
  originalName: string
  fileType: string
  fileSize: number
  url: string
  uploadedBy: string
  uploadedAt: string
  documentType: 'notice' | 'receipt' | 'penalty' | 'legal' | 'amending' | 'other'
}

export interface TaxSummaryReport {
  taxYear: number
  totalBilled: number
  totalPaid: number
  totalPending: number
  totalOverdue: number
  totalPenalties: number
  installmentStatus: {
    march: InstallmentSummary
    june: InstallmentSummary
    september: InstallmentSummary
    december: InstallmentSummary
  }
  byProperty: PropertyTaxSummary[]
  byOwner: OwnerTaxSummary[]
  byTaxCenter: TaxCenterSummary[]
}

export interface InstallmentSummary {
  dueDate: string
  totalAmount: number
  paidAmount: number
  pendingAmount: number
  overdueAmount: number
  penaltiesAmount: number
  status: 'pending' | 'paid' | 'overdue' | 'partial'
}

export interface PropertyTaxSummary {
  propertyId: string
  propertyName: string
  propertyAddress: string
  totalBilled: number
  totalPaid: number
  totalPending: number
  totalOverdue: number
  totalPenalties: number
  managementType: 'self_managed' | 'maagi_managed'
}

export interface OwnerTaxSummary {
  ownerId: string
  ownerName: string
  ownerSalutation?: string | null
  propertiesCount: number
  totalBilled: number
  totalPaid: number
  totalPending: number
  totalOverdue: number
  totalPenalties: number
  managementType: 'self_managed' | 'maagi_managed'
}

export interface TaxCenterSummary {
  taxCenterId: string
  taxCenterName: string
  propertiesCount: number
  totalBilled: number
  totalPaid: number
  totalPending: number
  totalOverdue: number
  totalPenalties: number
}

export interface TaxFilters {
  taxYear?: number
  propertyId?: string
  ownerId?: string
  taxCenterId?: string
  status?: string
  managementType?: 'self_managed' | 'maagi_managed'
  startDate?: string
  endDate?: string
  search?: string
}

export interface PropertyTaxListResponse {
  notices: TaxNotice[]
  total: number
  page: number
  limit: number
}

export interface CreateTaxNoticeRequest {
  propertyId: string
  taxCenterId: string
  taxYear: number
  noticeDate: string
  dueDate: string
  totalAmount: number
  currency: string
  noticeNumber: string
  description?: string
}

export interface UpdateTaxNoticeRequest extends Partial<CreateTaxNoticeRequest> {
  id: string
  status?: 'pending' | 'paid' | 'overdue' | 'disputed'
}

export interface CreateTaxPaymentRequest {
  taxNoticeId: string
  installmentId?: string
  amount: number
  paymentDate: string
  paymentMethod: 'bank_transfer' | 'check' | 'cash' | 'online' | 'other'
  transactionReference?: string
  receiptNumber?: string
  notes?: string
}

export interface CreateLegalProceedingRequest {
  propertyId: string
  taxNoticeId?: string
  proceedingType: 'free_summons' | 'summons' | 'rent_opposition' | 'closure' | 'seizure' | 'other'
  issueDate: string
  description: string
  amount?: number
  legalReference?: string
}

export interface CreateAmendingDeclarationRequest {
  propertyId: string
  taxYear: number
  quarter: 1 | 2 | 3 | 4
  declarationType: 'rent_change' | 'status_change' | 'other'
  previousValue?: string
  newValue: string
  reason: string
  submissionDate: string
  notes?: string
}

// Constants for installment due dates
export const TAX_INSTALLMENT_DATES = {
  MARCH: '03-15',
  JUNE: '06-15',
  SEPTEMBER: '09-15',
  DECEMBER: '12-15'
} as const

export const TAX_INSTALLMENT_LABELS = {
  1: 'March 15th',
  2: 'June 15th', 
  3: 'September 15th',
  4: 'December 15th'
} as const