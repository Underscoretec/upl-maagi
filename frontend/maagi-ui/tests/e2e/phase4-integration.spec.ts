import { test, expect, TestHelpers, TEST_DATA, API_ENDPOINTS, TIMEOUTS } from './test-config'

test.describe('Phase 4: Financial Management API Integration', () => {
  let createdPropertyId: string
  let createdTenantId: string
  let createdLeaseId: string
  let createdInvoiceId: string
  let createdExpenseId: string
  let createdPropertyTaxId: string
  let createdRevenueId: string

  test.beforeEach(async ({ page }) => {
    // Login before each test
    await page.goto('/login')
    await page.fill('[data-testid="email-input"]', 'test.user@example.com')
    await page.fill('[data-testid="password-input"]', 'TestPassword123!')
    await page.click('[data-testid="login-button"]')
    await page.waitForURL('/dashboard')
  })

  test.beforeAll(async ({ request }) => {
    // Setup test data dependencies
    const property = TestHelpers.createTestProperty()
    const propertyResponse = await request.post(API_ENDPOINTS.PROPERTIES, { data: property })
    const propertyData = await propertyResponse.json()
    createdPropertyId = propertyData.data.id

    const tenant = TestHelpers.createTestTenant()
    const tenantResponse = await request.post(API_ENDPOINTS.TENANTS, { data: tenant })
    const tenantData = await tenantResponse.json()
    createdTenantId = tenantData.data.id
  })

  test.describe('Invoice Management API', () => {
    test('should create invoice with line items', async ({ page }) => {
      if (!createdPropertyId || !createdTenantId) {
        test.skip('Missing required property or tenant for invoice creation')
      }

      const testInvoice = {
        ...TEST_DATA.INVOICE,
        propertyId: createdPropertyId,
        tenantId: createdTenantId,
        issueDate: new Date().toISOString().split('T')[0],
        dueDate: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0]
      }

      await page.goto('/invoices/create')
      await page.waitForLoadState('networkidle')

      // Fill invoice form
      await page.selectOption('[data-testid="invoice-property"]', testInvoice.propertyId)
      await page.selectOption('[data-testid="invoice-tenant"]', testInvoice.tenantId)
      await page.selectOption('[data-testid="invoice-type"]', testInvoice.type)
      await page.fill('[data-testid="invoice-issue-date"]', testInvoice.issueDate)
      await page.fill('[data-testid="invoice-due-date"]', testInvoice.dueDate)
      await page.fill('[data-testid="invoice-description"]', testInvoice.description)

      // Add line items
      await page.click('[data-testid="add-line-item-button"]')
      await page.fill('[data-testid="line-item-description-0"]', 'Monthly Rent')
      await page.fill('[data-testid="line-item-quantity-0"]', '1')
      await page.fill('[data-testid="line-item-unit-price-0"]', testInvoice.amount.toString())

      await page.click('[data-testid="add-line-item-button"]')
      await page.fill('[data-testid="line-item-description-1"]', 'Parking Fee')
      await page.fill('[data-testid="line-item-quantity-1"]', '1')
      await page.fill('[data-testid="line-item-unit-price-1"]', '100')

      // Set recurring schedule
      await page.check('[data-testid="invoice-recurring"]')
      await page.selectOption('[data-testid="recurring-frequency"]', 'monthly')

      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.INVOICES, 201)
      await page.click('[data-testid="create-invoice-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(201)
      expect(responseData.data.type).toBe(testInvoice.type)
      expect(responseData.data.propertyId).toBe(testInvoice.propertyId)
      expect(responseData.data.lineItems.length).toBe(2)
      expect(responseData.data.recurringSchedule).toBeDefined()

      createdInvoiceId = responseData.data.id
    })

    test('should send invoice and process payment', async ({ page }) => {
      if (!createdInvoiceId) {
        test.skip('No invoice created in previous test')
      }

      // Send invoice
      await page.goto(`/invoices/${createdInvoiceId}`)
      await page.waitForLoadState('networkidle')

      const sendResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.INVOICES}/${createdInvoiceId}/send`)
      await page.click('[data-testid="send-invoice-button"]')
      
      const sendResult = await sendResponse
      expect(sendResult.status()).toBe(200)

      // Process payment
      await page.click('[data-testid="record-payment-button"]')
      await page.fill('[data-testid="payment-amount"]', '2600')
      await page.selectOption('[data-testid="payment-method"]', 'bank_transfer')
      await page.fill('[data-testid="transaction-id"]', `TXN-${Date.now()}`)

      const paymentResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.INVOICES}/payments`)
      await page.click('[data-testid="confirm-payment-button"]')

      const paymentResult = await paymentResponse
      expect(paymentResult.status()).toBe(200)
    })

    test('should generate invoice PDF and manage attachments', async ({ page }) => {
      if (!createdInvoiceId) {
        test.skip('No invoice created in previous test')
      }

      await page.goto(`/invoices/${createdInvoiceId}`)
      await page.waitForLoadState('networkidle')

      // Generate PDF
      const downloadPromise = page.waitForEvent('download')
      await page.click('[data-testid="generate-pdf-button"]')
      
      const download = await downloadPromise
      expect(download.suggestedFilename()).toContain('.pdf')

      // Upload attachment
      const mockAttachment = Buffer.from('Mock invoice attachment')
      await page.setInputFiles('[data-testid="attachment-upload"]', {
        name: 'invoice-attachment.pdf',
        mimeType: 'application/pdf',
        buffer: mockAttachment
      })

      const uploadResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.INVOICES}/${createdInvoiceId}/attachments`)
      await page.click('[data-testid="upload-attachment-button"]')

      const uploadResult = await uploadResponse
      expect(uploadResult.status()).toBe(200)
    })

    test('should retrieve invoice statistics and manage overdue invoices', async ({ page }) => {
      await page.goto('/invoices/dashboard')
      await page.waitForLoadState('networkidle')

      // Get invoice statistics
      const statsResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.INVOICES}/statistics`)
      const statsData = await statsResponse.json()

      expect(statsResponse.status()).toBe(200)
      expect(statsData.data.total).toBeDefined()
      expect(statsData.data.totalAmount).toBeDefined()
      expect(statsData.data.paidAmount).toBeDefined()
      expect(statsData.data.outstandingAmount).toBeDefined()
      expect(statsData.data.collectionRate).toBeDefined()

      // Get overdue invoices
      const overdueResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.INVOICES}/overdue`)
      const overdueData = await overdueResponse.json()

      expect(overdueResponse.status()).toBe(200)
      expect(Array.isArray(overdueData.data)).toBe(true)

      // Send bulk reminders if there are overdue invoices
      if (overdueData.data.length > 0) {
        await page.click('[data-testid="select-all-overdue"]')
        
        const bulkResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.INVOICES}/bulk-action`)
        await page.click('[data-testid="send-bulk-reminders"]')

        const bulkResult = await bulkResponse
        expect(bulkResult.status()).toBe(200)
      }
    })
  })

  test.describe('Property Tax Management API', () => {
    test('should create property tax record with exemptions', async ({ page }) => {
      if (!createdPropertyId) {
        test.skip('No property available for tax record creation')
      }

      await page.goto('/property-taxes/create')
      await page.waitForLoadState('networkidle')

      const currentYear = new Date().getFullYear()
      const taxData = {
        propertyId: createdPropertyId,
        taxYear: currentYear,
        assessedValue: 350000,
        taxRate: 1.2,
        jurisdiction: 'City of Springfield',
        assessor: 'Springfield County Assessor'
      }

      // Fill property tax form
      await page.selectOption('[data-testid="tax-property"]', taxData.propertyId)
      await page.fill('[data-testid="tax-year"]', taxData.taxYear.toString())
      await page.fill('[data-testid="assessed-value"]', taxData.assessedValue.toString())
      await page.fill('[data-testid="tax-rate"]', taxData.taxRate.toString())
      await page.fill('[data-testid="jurisdiction"]', taxData.jurisdiction)
      await page.fill('[data-testid="assessor"]', taxData.assessor)

      // Add exemption
      await page.click('[data-testid="add-exemption-button"]')
      await page.selectOption('[data-testid="exemption-type-0"]', 'homestead')
      await page.fill('[data-testid="exemption-amount-0"]', '50000')
      await page.fill('[data-testid="exemption-description-0"]', 'Homestead exemption')

      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.PROPERTY_TAX, 201)
      await page.click('[data-testid="create-property-tax-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(201)
      expect(responseData.data.propertyId).toBe(taxData.propertyId)
      expect(responseData.data.taxYear).toBe(taxData.taxYear)
      expect(responseData.data.exemptions.length).toBe(1)

      createdPropertyTaxId = responseData.data.id
    })

    test('should process tax payments and track installments', async ({ page }) => {
      if (!createdPropertyTaxId) {
        test.skip('No property tax record created in previous test')
      }

      await page.goto(`/property-taxes/${createdPropertyTaxId}/payments`)
      await page.waitForLoadState('networkidle')

      // Make payment for first installment
      await page.check('[data-testid="installment-1"]')
      await page.fill('[data-testid="payment-amount"]', '1800')
      await page.selectOption('[data-testid="payment-method"]', 'bank_transfer')
      await page.fill('[data-testid="transaction-reference"]', `TAX-${Date.now()}`)

      const paymentResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.PROPERTY_TAX}/payments`)
      await page.click('[data-testid="process-tax-payment-button"]')

      const paymentResult = await paymentResponse
      expect(paymentResult.status()).toBe(200)

      // Get payment history
      const historyResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.PROPERTY_TAX}/${createdPropertyTaxId}/payments`)
      const historyData = await historyResponse.json()

      expect(historyResponse.status()).toBe(200)
      expect(Array.isArray(historyData.data)).toBe(true)
    })

    test('should submit tax assessment appeal', async ({ page }) => {
      if (!createdPropertyTaxId) {
        test.skip('No property tax record created in previous test')
      }

      await page.goto(`/property-taxes/${createdPropertyTaxId}/appeal`)
      await page.waitForLoadState('networkidle')

      await page.fill('[data-testid="appeal-reason"]', 'Assessment appears high compared to similar properties in the area')
      await page.fill('[data-testid="requested-value"]', '320000')

      // Upload supporting documents
      const mockDocument = Buffer.from('Mock property appraisal document')
      await page.setInputFiles('[data-testid="appeal-documents"]', {
        name: 'property-appraisal.pdf',
        mimeType: 'application/pdf',
        buffer: mockDocument
      })

      const appealResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.PROPERTY_TAX}/${createdPropertyTaxId}/appeals`)
      await page.click('[data-testid="submit-appeal-button"]')

      const appealResult = await appealResponse
      expect(appealResult.status()).toBe(200)
    })

    test('should calculate and display property tax statistics', async ({ page }) => {
      await page.goto('/property-taxes/dashboard')
      await page.waitForLoadState('networkidle')

      const statsResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.PROPERTY_TAX}/statistics`)
      const statsData = await statsResponse.json()

      expect(statsResponse.status()).toBe(200)
      expect(statsData.data.totalProperties).toBeDefined()
      expect(statsData.data.totalAssessedValue).toBeDefined()
      expect(statsData.data.totalTaxAmount).toBeDefined()
      expect(statsData.data.byStatus).toBeDefined()
      expect(statsData.data.averageTaxRate).toBeDefined()
    })
  })

  test.describe('Revenue Tracking API', () => {
    test('should record revenue with categorization', async ({ page }) => {
      if (!createdPropertyId || !createdTenantId) {
        test.skip('Missing required property or tenant for revenue recording')
      }

      await page.goto('/revenue/record')
      await page.waitForLoadState('networkidle')

      const revenueData = {
        propertyId: createdPropertyId,
        tenantId: createdTenantId,
        source: 'rent',
        category: 'rental_income',
        amount: 2500,
        currency: 'USD',
        description: 'Monthly rent payment'
      }

      // Fill revenue form
      await page.selectOption('[data-testid="revenue-property"]', revenueData.propertyId)
      await page.selectOption('[data-testid="revenue-tenant"]', revenueData.tenantId)
      await page.selectOption('[data-testid="revenue-source"]', revenueData.source)
      await page.selectOption('[data-testid="revenue-category"]', revenueData.category)
      await page.fill('[data-testid="revenue-amount"]', revenueData.amount.toString())
      await page.selectOption('[data-testid="revenue-currency"]', revenueData.currency)
      await page.fill('[data-testid="revenue-description"]', revenueData.description)
      await page.fill('[data-testid="revenue-date"]', new Date().toISOString().split('T')[0])

      // Mark as taxable
      await page.check('[data-testid="revenue-taxable"]')
      await page.fill('[data-testid="tax-amount"]', '125')

      // Set payment method
      await page.selectOption('[data-testid="payment-method"]', 'bank_transfer')
      await page.fill('[data-testid="transaction-id"]', `REV-${Date.now()}`)

      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.REVENUES, 201)
      await page.click('[data-testid="record-revenue-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(201)
      expect(responseData.data.propertyId).toBe(revenueData.propertyId)
      expect(responseData.data.source).toBe(revenueData.source)
      expect(responseData.data.amount).toBe(revenueData.amount)

      createdRevenueId = responseData.data.id
    })

    test('should generate financial reports and projections', async ({ page }) => {
      await page.goto('/revenue/reports')
      await page.waitForLoadState('networkidle')

      // Generate quarterly report
      await page.selectOption('[data-testid="report-period"]', 'quarter')
      await page.fill('[data-testid="report-start-date"]', '2024-01-01')
      await page.fill('[data-testid="report-end-date"]', '2024-03-31')

      const reportResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.REVENUES}/reports/financial`)
      await page.click('[data-testid="generate-report-button"]')

      const reportResult = await reportResponse
      const reportData = await reportResult.json()

      expect(reportResult.status()).toBe(200)
      expect(reportData.data.totalRevenue).toBeDefined()
      expect(reportData.data.totalExpenses).toBeDefined()
      expect(reportData.data.netIncome).toBeDefined()
      expect(reportData.data.profitMargin).toBeDefined()
      expect(reportData.data.monthlyTrends).toBeDefined()

      // Get revenue projections
      const projectionResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.REVENUES}/projections`)
      const projectionData = await projectionResponse.json()

      expect(projectionResponse.status()).toBe(200)
      expect(projectionData.data.currentMonthProjection).toBeDefined()
      expect(projectionData.data.quarterProjection).toBeDefined()
      expect(projectionData.data.yearProjection).toBeDefined()
      expect(projectionData.data.confidence).toBeDefined()
    })

    test('should analyze cash flow and property performance', async ({ page }) => {
      await page.goto('/revenue/analytics')
      await page.waitForLoadState('networkidle')

      // Get cash flow analysis
      const cashFlowResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.REVENUES}/reports/cash-flow`)
      const cashFlowData = await cashFlowResponse.json()

      expect(cashFlowResponse.status()).toBe(200)
      expect(cashFlowData.data.currentCashPosition).toBeDefined()
      expect(cashFlowData.data.projectedCashFlow).toBeDefined()
      expect(cashFlowData.data.cashFlowHealthScore).toBeDefined()

      if (createdPropertyId) {
        // Get property performance report
        const performanceResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.REVENUES}/reports/property-performance/${createdPropertyId}`)
        const performanceData = await performanceResponse.json()

        expect(performanceResponse.status()).toBe(200)
        expect(performanceData.data.totalRevenue).toBeDefined()
        expect(performanceData.data.occupancyRate).toBeDefined()
        expect(performanceData.data.averageRent).toBeDefined()
      }
    })
  })

  test.describe('Expense Management API', () => {
    test('should create expense with receipt upload', async ({ page }) => {
      if (!createdPropertyId) {
        test.skip('No property available for expense creation')
      }

      const testExpense = {
        ...TEST_DATA.EXPENSE,
        propertyId: createdPropertyId,
        date: new Date().toISOString().split('T')[0]
      }

      await page.goto('/expenses/create')
      await page.waitForLoadState('networkidle')

      // Fill expense form
      await page.selectOption('[data-testid="expense-property"]', testExpense.propertyId)
      await page.selectOption('[data-testid="expense-category"]', testExpense.category)
      await page.fill('[data-testid="expense-amount"]', testExpense.amount.toString())
      await page.selectOption('[data-testid="expense-currency"]', testExpense.currency)
      await page.fill('[data-testid="expense-date"]', testExpense.date)
      await page.fill('[data-testid="expense-description"]', testExpense.description)
      await page.fill('[data-testid="expense-vendor"]', testExpense.vendor)

      // Mark as tax deductible
      await page.check('[data-testid="expense-tax-deductible"]')

      // Upload receipt
      const mockReceipt = Buffer.from('Mock expense receipt')
      await page.setInputFiles('[data-testid="expense-receipts"]', {
        name: 'expense-receipt.pdf',
        mimeType: 'application/pdf',
        buffer: mockReceipt
      })

      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.EXPENSES, 201)
      await page.click('[data-testid="create-expense-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(201)
      expect(responseData.data.propertyId).toBe(testExpense.propertyId)
      expect(responseData.data.category).toBe(testExpense.category)
      expect(responseData.data.amount).toBe(testExpense.amount)

      createdExpenseId = responseData.data.id
    })

    test('should manage expense budgets and alerts', async ({ page }) => {
      if (!createdPropertyId) {
        test.skip('No property available for budget management')
      }

      await page.goto('/expenses/budgets')
      await page.waitForLoadState('networkidle')

      // Create budget
      await page.click('[data-testid="create-budget-button"]')
      await page.selectOption('[data-testid="budget-property"]', createdPropertyId)
      await page.selectOption('[data-testid="budget-category"]', 'maintenance')
      await page.fill('[data-testid="budget-yearly-amount"]', '15000')
      await page.fill('[data-testid="budget-warning-percentage"]', '80')
      await page.fill('[data-testid="budget-critical-percentage"]', '95')

      const budgetResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.EXPENSES}/budgets`, 201)
      await page.click('[data-testid="save-budget-button"]')

      const budgetResult = await budgetResponse
      expect(budgetResult.status()).toBe(201)

      // Get budget status
      const statusResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.EXPENSES}/budgets`)
      const statusData = await statusResponse.json()

      expect(statusResponse.status()).toBe(200)
      expect(Array.isArray(statusData.data)).toBe(true)
    })

    test('should analyze vendor performance and expenses', async ({ page }) => {
      await page.goto('/expenses/analytics')
      await page.waitForLoadState('networkidle')

      // Get expense statistics
      const statsResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.EXPENSES}/statistics`)
      const statsData = await statsResponse.json()

      expect(statsResponse.status()).toBe(200)
      expect(statsData.data.totalExpenses).toBeDefined()
      expect(statsData.data.byCategory).toBeDefined()
      expect(statsData.data.topVendors).toBeDefined()
      expect(statsData.data.taxDeductibleAmount).toBeDefined()

      // Get vendor analysis
      const vendorResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.EXPENSES}/vendor-analysis`)
      const vendorData = await vendorResponse.json()

      expect(vendorResponse.status()).toBe(200)
      expect(vendorData.data.totalVendors).toBeDefined()
      expect(vendorData.data.topVendorsByAmount).toBeDefined()
      expect(vendorData.data.vendorPerformance).toBeDefined()

      // Get tax deductible expenses
      const currentYear = new Date().getFullYear()
      const taxResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.EXPENSES}/tax-deductible?year=${currentYear}`)
      const taxData = await taxResponse.json()

      expect(taxResponse.status()).toBe(200)
      expect(Array.isArray(taxData.data)).toBe(true)
    })

    test('should export expense data for accounting', async ({ page }) => {
      await page.goto('/expenses')
      await page.waitForLoadState('networkidle')

      // Export expenses as CSV
      await page.click('[data-testid="export-expenses-button"]')
      await page.selectOption('[data-testid="export-format"]', 'csv')
      await page.fill('[data-testid="export-date-from"]', '2024-01-01')
      await page.fill('[data-testid="export-date-to"]', '2024-12-31')

      const downloadPromise = page.waitForEvent('download')
      await page.click('[data-testid="confirm-export-button"]')

      const download = await downloadPromise
      expect(download.suggestedFilename()).toContain('expenses')
      expect(download.suggestedFilename()).toContain('.csv')
    })
  })

  test.describe('Financial Integration Workflows', () => {
    test('should handle complete financial workflow: invoice to payment to revenue', async ({ page, request }) => {
      if (!createdPropertyId || !createdTenantId) {
        test.skip('Missing required test data for complete workflow')
      }

      // 1. Create invoice
      const invoiceData = {
        propertyId: createdPropertyId,
        tenantId: createdTenantId,
        type: 'rent',
        amount: 2500,
        currency: 'USD',
        issueDate: new Date().toISOString(),
        dueDate: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
        lineItems: [{ description: 'Monthly Rent', quantity: 1, unitPrice: 2500, totalPrice: 2500 }]
      }

      const invoiceResponse = await request.post(API_ENDPOINTS.INVOICES, { data: invoiceData })
      const invoice = await invoiceResponse.json()
      const invoiceId = invoice.data.id

      // 2. Process payment for invoice
      const paymentData = {
        invoiceId: invoiceId,
        amount: 2500,
        paymentMethod: 'bank_transfer',
        transactionId: `WORKFLOW-${Date.now()}`
      }

      const paymentResponse = await request.post(`${API_ENDPOINTS.INVOICES}/payments`, { data: paymentData })
      expect(paymentResponse.status()).toBe(200)

      // 3. Verify revenue was automatically recorded
      await page.goto('/revenue')
      await page.waitForLoadState('networkidle')

      const revenueListResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.REVENUES)
      const revenueData = await revenueListResponse.json()

      expect(revenueListResponse.status()).toBe(200)
      
      // Should find revenue record linked to the invoice
      const linkedRevenue = revenueData.data.revenues.find((r: any) => r.invoiceId === invoiceId)
      expect(linkedRevenue).toBeDefined()
      expect(linkedRevenue.amount).toBe(2500)
      expect(linkedRevenue.source).toBe('rent')

      // 4. Verify financial reports include this transaction
      const reportResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.REVENUES}/reports/financial?period=month`)
      const reportData = await reportResponse.json()

      expect(reportResponse.status()).toBe(200)
      expect(reportData.data.totalRevenue).toBeGreaterThanOrEqual(2500)
    })

    test('should synchronize property tax with expense tracking', async ({ page }) => {
      if (!createdPropertyTaxId) {
        test.skip('No property tax record available for synchronization test')
      }

      // Make a property tax payment
      await page.goto(`/property-taxes/${createdPropertyTaxId}/payments`)
      await page.waitForLoadState('networkidle')

      await page.check('[data-testid="installment-1"]')
      await page.fill('[data-testid="payment-amount"]', '1800')
      
      const paymentResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.PROPERTY_TAX}/payments`)
      await page.click('[data-testid="process-tax-payment-button"]')
      await paymentResponse

      // Verify expense was automatically created
      await page.goto('/expenses')
      await page.waitForLoadState('networkidle')

      const expenseListResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.EXPENSES)
      const expenseData = await expenseListResponse.json()

      expect(expenseListResponse.status()).toBe(200)
      
      // Should find expense record for property tax payment
      const taxExpense = expenseData.data.expenses.find((e: any) => 
        e.category === 'property_tax' && e.amount === 1800
      )
      expect(taxExpense).toBeDefined()
      expect(taxExpense.taxDeductible).toBe(true)
    })
  })

  test.afterAll(async ({ request }) => {
    // Cleanup created test data
    const cleanupPromises = []

    if (createdRevenueId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.REVENUES}/${createdRevenueId}`).catch(console.warn))
    }

    if (createdExpenseId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.EXPENSES}/${createdExpenseId}`).catch(console.warn))
    }

    if (createdPropertyTaxId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.PROPERTY_TAX}/${createdPropertyTaxId}`).catch(console.warn))
    }

    if (createdInvoiceId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.INVOICES}/${createdInvoiceId}`).catch(console.warn))
    }

    if (createdLeaseId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.LEASES}/${createdLeaseId}`).catch(console.warn))
    }

    if (createdPropertyId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.PROPERTIES}/${createdPropertyId}`).catch(console.warn))
    }

    if (createdTenantId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.TENANTS}/${createdTenantId}`).catch(console.warn))
    }

    await Promise.all(cleanupPromises)
  })
})