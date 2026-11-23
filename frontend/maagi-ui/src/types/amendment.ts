export type AmendmentStatus = 'draft' | 'pending_approval' | 'approved' | 'rejected' | 'superseded'

export type AmendmentType = 'rent_change' | 'term_extension' | 'term_modification' | 'party_change' | 'other'

export interface MoneyAmount {
  amount: number
  currency: string
}

export interface LeaseAmendment {
  id: string
  leaseId: string
  tenantId: string
  amendmentNumber: string
  effectiveDate: string
  description: string
  amendmentType: AmendmentType
  previousRent?: MoneyAmount
  newRent?: MoneyAmount
  previousEndDate?: string
  newEndDate?: string
  termChanges?: Record<string, any>
  status: AmendmentStatus
  approvedBy?: string
  approvedAt?: string
  rejectedBy?: string
  rejectedAt?: string
  rejectionReason?: string
  signedContractUrl?: string
  createdBy: string
  updatedBy: string
  createdAt: string
  updatedAt: string
  version: number
}

export interface CreateAmendmentRequest {
  amendmentType: AmendmentType
  effectiveDate: string
  description: string
  newRent?: MoneyAmount
  newEndDate?: string
  termChanges?: Record<string, any>
}

export interface UpdateAmendmentRequest {
  description?: string
  effectiveDate?: string
  newRent?: MoneyAmount
  newEndDate?: string
  termChanges?: Record<string, any>
  signedContractUrl?: string
}

export interface ApproveAmendmentRequest {
  signedContractUrl?: string
}

export interface RejectAmendmentRequest {
  reason: string
}
