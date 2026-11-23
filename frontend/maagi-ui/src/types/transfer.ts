export type TransferType = 'full_transfer' | 'sublease' | 'assignment'

export type TransferStatus = 'draft' | 'pending_approval' | 'approved' | 'rejected' | 'completed' | 'cancelled'

export type DepositAction = 'transfer' | 'refund_and_collect' | 'retain'

export interface MoneyAmount {
  amount: number
  currency: string
}

export interface LeaseTransfer {
  id: string
  leaseId: string
  tenantId: string
  fromRenterId: string
  toRenterId: string
  transferNumber: number
  transferType: TransferType
  status: TransferStatus
  effectiveDate: string
  description: string
  depositAction: DepositAction
  newMonthlyRent?: MoneyAmount
  transferFee?: MoneyAmount
  approvedBy?: string
  approvedAt?: string
  rejectedBy?: string
  rejectedAt?: string
  rejectionReason?: string
  completedAt?: string
  signedContractUrl?: string
  createdBy: string
  updatedBy: string
  createdAt: string
  updatedAt: string
  version: number
}

export interface CreateTransferRequest {
  toRenterId: string
  transferType: TransferType
  effectiveDate: string
  description: string
  depositAction?: DepositAction
  newMonthlyRent?: MoneyAmount
  transferFee?: MoneyAmount
}

export interface UpdateTransferRequest {
  description?: string
  effectiveDate?: string
  depositAction?: DepositAction
  newMonthlyRent?: MoneyAmount
  transferFee?: MoneyAmount
  signedContractUrl?: string
}

export interface RejectTransferRequest {
  reason: string
}

export interface OptOutRenewalRequest {
  reason: string
}
