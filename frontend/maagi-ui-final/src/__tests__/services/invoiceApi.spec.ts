import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { invoiceApi } from '@/services/invoiceApi'
import { apiClient } from '@/services/apiClient'
import { eventBus } from '@/utils/event-bus'

vi.mock('@/services/apiClient')
vi.mock('@/utils/event-bus')

describe('InvoiceApiService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  describe('getInvoices', () => {
    it('should fetch invoices successfully', async () => {
      const mockInvoices = [
        {
          id: '1',
          invoice_number: 'INV-001',
          total_amount: 50000,
          status: 'pending',
        },
      ]

      const mockResponse = {
        data: {
          success: true,
          data: {
            invoices: mockInvoices,
            total: 1,
            page: 1,
            page_size: 10,
          },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await invoiceApi.getInvoices()

      expect(result.data.invoices).toHaveLength(1)
      expect(result.data.total).toBe(1)
      expect(apiClient.get).toHaveBeenCalledWith('/invoices', { params: {} })
    })

    it('should apply filters correctly', async () => {
      const mockResponse = {
        data: {
          success: true,
          data: {
            invoices: [],
            total: 0,
            page: 1,
            page_size: 20,
          },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      await invoiceApi.getInvoices({
        status: 'paid',
        page: 1,
        page_size: 20,
      })

      expect(apiClient.get).toHaveBeenCalledWith('/invoices', {
        params: {
          status: 'paid',
          page: 1,
          page_size: 20,
        },
      })
    })
  })

  describe('getInvoiceById', () => {
    it('should fetch a single invoice', async () => {
      const mockInvoice = {
        id: '123',
        invoice_number: 'INV-123',
        total_amount: 75000,
        status: 'paid',
      }

      const mockResponse = {
        data: {
          data: mockInvoice,
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await invoiceApi.getInvoiceById('123')

      expect(result.id).toBe('123')
      expect(result.invoice_number).toBe('INV-123')
      expect(apiClient.get).toHaveBeenCalledWith('/invoices/123')
    })
  })

  describe('createInvoice', () => {
    it('should create invoice and emit events', async () => {
      const mockInput = {
        property_id: 'property-123',
        renter_id: 'renter-123',
        owner_id: 'owner-123',
        invoice_date: '2024-01-01T00:00:00Z',
        due_date: '2024-01-31T23:59:59Z',
        invoice_type: 'rent' as const,
        is_first_payment: false,
        line_items: [
          {
            description: 'Monthly Rent',
            quantity: 1,
            unit_price: 50000,
            total: 50000,
            line_type: 'rent' as const,
          },
        ],
        subtotal: 50000,
        tax_amount: 0,
        total_amount: 50000,
        amount_due: 50000,
        amount_paid: 0,
        payment_terms: {
          country_code: 'CI',
          country_name: "Côte d'Ivoire",
          advance_months: 2,
          security_deposit_months: 1,
          payment_schedule: 'monthly' as const,
        },
      }

      const mockCreatedInvoice = {
        id: 'new-invoice-123',
        invoice_number: 'INV-NEW',
        ...mockInput,
      }

      const mockResponse = {
        data: {
          data: mockCreatedInvoice,
        },
      }

      vi.mocked(apiClient.post).mockResolvedValue(mockResponse)

      const result = await invoiceApi.createInvoice(mockInput)

      expect(result.id).toBe('new-invoice-123')
      expect(eventBus.emit).toHaveBeenCalledWith('invoice:created', {
        invoiceId: 'new-invoice-123',
        invoice: expect.any(Object),
      })
      expect(eventBus.emit).toHaveBeenCalledWith('data:refresh:invoices', {})
    })

    it('should emit error event on failure', async () => {
      const mockInput = {
        invoice_type: 'rent',
        line_items: [], // Add empty line_items to avoid map error
        owner_id: 'owner-123',
      } as any

      vi.mocked(apiClient.post).mockRejectedValue(new Error('Validation failed'))

      await expect(invoiceApi.createInvoice(mockInput)).rejects.toThrow()
      expect(eventBus.emit).toHaveBeenCalledWith('error:api', {
        error: expect.any(Error),
        context: 'invoiceApi.createInvoice',
      })
    })
  })

  describe('updateInvoice', () => {
    it('should update invoice and emit events', async () => {
      const mockUpdate = {
        id: 'invoice-123',
        status: 'paid' as const,
      }

      const mockUpdatedInvoice = {
        id: 'invoice-123',
        status: 'paid',
      }

      const mockResponse = {
        data: {
          data: mockUpdatedInvoice,
        },
      }

      vi.mocked(apiClient.put).mockResolvedValue(mockResponse)

      const result = await invoiceApi.updateInvoice(mockUpdate)

      expect(result.status).toBe('paid')
      expect(eventBus.emit).toHaveBeenCalledWith('invoice:updated', {
        invoiceId: 'invoice-123',
        invoice: mockUpdatedInvoice,
      })
    })
  })

  describe('markInvoicePaid', () => {
    it('should mark invoice as paid and emit events', async () => {
      const mockPaidInvoice = {
        id: 'invoice-123',
        status: 'paid',
        total_amount: 50000,
        currency: 'XOF',
      }

      const mockResponse = {
        data: {
          data: mockPaidInvoice,
        },
      }

      vi.mocked(apiClient.post).mockResolvedValue(mockResponse)

      const result = await invoiceApi.markInvoicePaid('invoice-123')

      expect(result.status).toBe('paid')
      expect(eventBus.emit).toHaveBeenCalledWith('invoice:paid', {
        invoiceId: 'invoice-123',
        amount: 50000,
      })
      expect(eventBus.emit).toHaveBeenCalledWith('payment:received', {
        paymentId: 'invoice-invoice-123',
        amount: 50000,
        currency: 'XOF',
      })
    })
  })

  describe('sendInvoice', () => {
    it('should send invoice and emit events', async () => {
      const mockInvoice = {
        id: 'invoice-123',
        status: 'sent',
      }

      const mockResponse = {
        data: {
          data: mockInvoice,
        },
      }

      vi.mocked(apiClient.post).mockResolvedValue(mockResponse)

      const result = await invoiceApi.sendInvoice('invoice-123')

      expect(result.status).toBe('sent')
      expect(eventBus.emit).toHaveBeenCalledWith('invoice:sent', {
        invoiceId: 'invoice-123',
      })
    })
  })

  describe('deleteInvoice', () => {
    it('should delete invoice and emit events', async () => {
      vi.mocked(apiClient.delete).mockResolvedValue({})

      await invoiceApi.deleteInvoice('invoice-123')

      expect(apiClient.delete).toHaveBeenCalledWith('/invoices/invoice-123')
      expect(eventBus.emit).toHaveBeenCalledWith('data:refresh:invoices', {})
    })
  })

  describe('initiatePayment', () => {
    it('should initiate payment and emit events', async () => {
      const mockPaymentInput = {
        invoice_id: 'invoice-123',
        amount: 50000,
        currency: 'XOF',
        payment_method: 'mobile_money' as const,
      }

      const mockPaymentResponse = {
        data: {
          id: 'payment-123',
          status: 'pending',
        },
      }

      vi.mocked(apiClient.post).mockResolvedValue(mockPaymentResponse)

      const result = await invoiceApi.initiatePayment(mockPaymentInput)

      expect(result.id).toBe('payment-123')
      expect(eventBus.emit).toHaveBeenCalledWith('payment:received', {
        paymentId: 'payment-123',
        amount: 50000,
        currency: 'XOF',
      })
    })

    it('should emit payment failed event on error', async () => {
      const mockPaymentInput = {
        invoice_id: 'invoice-123',
        amount: 50000,
        currency: 'XOF',
        payment_method: 'mobile_money' as const,
      }

      vi.mocked(apiClient.post).mockRejectedValue(new Error('Payment failed'))

      await expect(invoiceApi.initiatePayment(mockPaymentInput)).rejects.toThrow()
      expect(eventBus.emit).toHaveBeenCalledWith('payment:failed', {
        paymentId: 'unknown',
        reason: expect.any(String),
      })
    })
  })
})
