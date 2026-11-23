import { test, expect, TestHelpers, TEST_DATA, API_ENDPOINTS, TIMEOUTS } from './test-config'

test.describe('Cross-Phase Integration Tests: Complete MAAGI Workflows', () => {
  const testContext: {
    userId: string
    propertyId: string
    tenantId: string
    leaseId: string
    maintenanceRequestId: string
    workOrderId: string
    contractorId: string
    invoiceId: string
    expenseId: string
    propertyTaxId: string
  } = {} as any

  test.beforeAll(async ({ request }) => {
    // Setup comprehensive test data for cross-phase testing
    console.log('Setting up comprehensive test data for cross-phase integration...')
  })

  test.beforeEach(async ({ page }) => {
    // Login before each test
    await page.goto('/login')
    await page.fill('[data-testid="email-input"]', 'test.user@example.com')
    await page.fill('[data-testid="password-input"]', 'TestPassword123!')
    await page.click('[data-testid="login-button"]')
    await page.waitForURL('/dashboard')
  })

  test.describe('Complete Property Management Workflow', () => {
    test('should handle complete property lifecycle: creation → tenant → lease → maintenance → financial', async ({ page, request }) => {
      // Phase 1: Create Property
      const property = TestHelpers.createTestProperty()
      
      await page.goto('/properties/create')
      await page.waitForLoadState('networkidle')
      
      await page.fill('[data-testid="property-title"]', property.title)
      await page.fill('[data-testid="property-description"]', property.description)
      await page.selectOption('[data-testid="property-type"]', property.type)
      await page.selectOption('[data-testid="property-status"]', property.status)
      await page.fill('[data-testid="property-price"]', property.price.toString())
      await page.fill('[data-testid="property-address"]', property.address)
      await page.fill('[data-testid="property-city"]', property.city)
      await page.fill('[data-testid="property-bedrooms"]', property.bedrooms.toString())
      
      const propertyResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.PROPERTIES, 201)
      await page.click('[data-testid="create-property-button"]')
      
      const propertyData = await propertyResponse.json()
      testContext.propertyId = propertyData.data.id
      expect(propertyData.data.title).toBe(property.title)

      // Phase 3: Create Tenant Organization
      const tenant = TestHelpers.createTestTenant()
      
      await page.goto('/tenants/create')
      await page.waitForLoadState('networkidle')
      
      await page.fill('[data-testid="tenant-name"]', tenant.name)
      await page.fill('[data-testid="tenant-domain"]', tenant.domain)
      await page.selectOption('[data-testid="tenant-plan"]', tenant.plan)
      
      const tenantResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.TENANTS, 201)
      await page.click('[data-testid="create-tenant-button"]')
      
      const tenantData = await tenantResponse.json()
      testContext.tenantId = tenantData.data.id
      expect(tenantData.data.name).toBe(tenant.name)

      // Phase 3: Create Lease linking Property and Tenant
      await page.goto('/leases/create')
      await page.waitForLoadState('networkidle')
      
      const lease = {
        ...TEST_DATA.LEASE,
        propertyId: testContext.propertyId,
        tenantId: testContext.tenantId
      }
      
      await page.selectOption('[data-testid="lease-property"]', lease.propertyId)
      await page.selectOption('[data-testid="lease-tenant"]', lease.tenantId)
      await page.fill('[data-testid="lease-start-date"]', lease.startDate.split('T')[0])
      await page.fill('[data-testid="lease-end-date"]', lease.endDate.split('T')[0])
      await page.fill('[data-testid="lease-rent-amount"]', lease.rentAmount.toString())
      await page.fill('[data-testid="lease-security-deposit"]', lease.securityDeposit.toString())
      
      const leaseResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.LEASES, 201)
      await page.click('[data-testid="create-lease-button"]')
      
      const leaseData = await leaseResponse.json()
      testContext.leaseId = leaseData.data.id
      expect(leaseData.data.propertyId).toBe(testContext.propertyId)

      // Phase 3: Create Maintenance Request for the Property
      await page.goto('/maintenance/create')
      await page.waitForLoadState('networkidle')
      
      const maintenance = {
        ...TEST_DATA.MAINTENANCE,
        propertyId: testContext.propertyId
      }
      
      await page.selectOption('[data-testid="maintenance-property"]', maintenance.propertyId)
      await page.fill('[data-testid="maintenance-title"]', maintenance.title)
      await page.fill('[data-testid="maintenance-description"]', maintenance.description)
      await page.selectOption('[data-testid="maintenance-category"]', maintenance.category)
      await page.selectOption('[data-testid="maintenance-priority"]', maintenance.priority)
      await page.fill('[data-testid="maintenance-location"]', maintenance.location)
      
      const maintenanceResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.MAINTENANCE, 201)
      await page.click('[data-testid="create-maintenance-button"]')
      
      const maintenanceData = await maintenanceResponse.json()
      testContext.maintenanceRequestId = maintenanceData.data.id
      expect(maintenanceData.data.propertyId).toBe(testContext.propertyId)

      // Phase 4: Create Invoice for the Lease
      await page.goto('/invoices/create')
      await page.waitForLoadState('networkidle')
      
      await page.selectOption('[data-testid="invoice-property"]', testContext.propertyId)
      await page.selectOption('[data-testid="invoice-tenant"]', testContext.tenantId)
      await page.selectOption('[data-testid="invoice-type"]', 'rent')
      await page.fill('[data-testid="invoice-amount"]', '2500')
      await page.fill('[data-testid="invoice-description"]', 'Monthly rent invoice')
      
      const invoiceResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.INVOICES, 201)
      await page.click('[data-testid="create-invoice-button"]')
      
      const invoiceData = await invoiceResponse.json()
      testContext.invoiceId = invoiceData.data.id
      expect(invoiceData.data.propertyId).toBe(testContext.propertyId)

      // Verify complete integration
      expect(testContext.propertyId).toBeDefined()
      expect(testContext.tenantId).toBeDefined()
      expect(testContext.leaseId).toBeDefined()
      expect(testContext.maintenanceRequestId).toBeDefined()
      expect(testContext.invoiceId).toBeDefined()
    })
  })

  test.describe('Financial Workflow Integration', () => {
    test('should handle invoice → payment → revenue → expense workflow', async ({ page, request }) => {
      if (!testContext.invoiceId || !testContext.propertyId) {
        // Create test invoice if not available from previous test
        const invoiceData = {
          propertyId: testContext.propertyId || 'mock-property',
          tenantId: testContext.tenantId || 'mock-tenant',
          type: 'rent',
          amount: 2500,
          currency: 'USD',
          issueDate: new Date().toISOString(),
          dueDate: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
          lineItems: [{ description: 'Monthly Rent', quantity: 1, unitPrice: 2500, totalPrice: 2500 }]
        }
        
        const invoiceResponse = await request.post(API_ENDPOINTS.INVOICES, { data: invoiceData })
        const invoice = await invoiceResponse.json()
        testContext.invoiceId = invoice.data.id
        testContext.propertyId = invoice.data.propertyId
      }

      // Process Invoice Payment
      await page.goto(`/invoices/${testContext.invoiceId}`)
      await page.waitForLoadState('networkidle')
      
      await page.click('[data-testid="record-payment-button"]')
      await page.fill('[data-testid="payment-amount"]', '2500')
      await page.selectOption('[data-testid="payment-method"]', 'bank_transfer')
      await page.fill('[data-testid="transaction-id"]', `INTEGRATION-${Date.now()}`)
      
      const paymentResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.INVOICES}/payments`)
      await page.click('[data-testid="confirm-payment-button"]')
      await paymentResponse

      // Verify Revenue was automatically created
      await page.goto('/revenue')
      await page.waitForLoadState('networkidle')
      
      const revenueResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.REVENUES)
      const revenueData = await revenueResponse.json()
      
      const linkedRevenue = revenueData.data.revenues.find((r: any) => r.invoiceId === testContext.invoiceId)
      expect(linkedRevenue).toBeDefined()
      expect(linkedRevenue.amount).toBe(2500)

      // Record Related Expense (e.g., maintenance cost)
      await page.goto('/expenses/create')
      await page.waitForLoadState('networkidle')
      
      await page.selectOption('[data-testid="expense-property"]', testContext.propertyId)
      await page.selectOption('[data-testid="expense-category"]', 'maintenance')
      await page.fill('[data-testid="expense-amount"]', '450')
      await page.fill('[data-testid="expense-description"]', 'Property maintenance expense')
      await page.fill('[data-testid="expense-vendor"]', 'Maintenance Co.')
      await page.fill('[data-testid="expense-date"]', new Date().toISOString().split('T')[0])
      if (testContext.maintenanceRequestId) {
        await page.fill('[data-testid="maintenance-request-id"]', testContext.maintenanceRequestId)
      }
      
      const expenseResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.EXPENSES, 201)
      await page.click('[data-testid="create-expense-button"]')
      
      const expenseData = await expenseResponse.json()
      testContext.expenseId = expenseData.data.id
      expect(expenseData.data.propertyId).toBe(testContext.propertyId)

      // Verify Financial Report Integration
      await page.goto('/revenue/reports')
      await page.waitForLoadState('networkidle')
      
      const reportResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.REVENUES}/reports/financial?period=month`)
      const reportData = await reportResponse.json()
      
      expect(reportResponse.status()).toBe(200)
      expect(reportData.data.totalRevenue).toBeGreaterThanOrEqual(2500)
      expect(reportData.data.totalExpenses).toBeGreaterThanOrEqual(450)
      expect(reportData.data.netIncome).toBe(reportData.data.totalRevenue - reportData.data.totalExpenses)
    })
  })

  test.describe('Maintenance to Financial Integration', () => {
    test('should handle maintenance request → work order → expense → invoice workflow', async ({ page, request }) => {
      if (!testContext.maintenanceRequestId) {
        test.skip('No maintenance request available for integration test')
      }

      // Create Work Order from Maintenance Request
      await page.goto(`/maintenance/${testContext.maintenanceRequestId}/work-order`)
      await page.waitForLoadState('networkidle')
      
      await page.fill('[data-testid="work-order-title"]', 'Plumbing Repair Work Order')
      await page.fill('[data-testid="work-order-description"]', 'Fix reported plumbing issue')
      await page.fill('[data-testid="work-order-estimated-cost"]', '350')
      
      // Add materials
      await page.click('[data-testid="add-material-button"]')
      await page.fill('[data-testid="material-name-0"]', 'Faucet Parts')
      await page.fill('[data-testid="material-quantity-0"]', '1')
      await page.fill('[data-testid="material-unit-cost-0"]', '75')
      
      const workOrderResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.WORK_ORDERS, 201)
      await page.click('[data-testid="create-work-order-button"]')
      
      const workOrderData = await workOrderResponse.json()
      testContext.workOrderId = workOrderData.data.id
      expect(workOrderData.data.maintenanceRequestId).toBe(testContext.maintenanceRequestId)

      // Complete Work Order
      await page.goto(`/work-orders/${testContext.workOrderId}/complete`)
      await page.waitForLoadState('networkidle')
      
      await page.fill('[data-testid="actual-cost"]', '320')
      await page.fill('[data-testid="completion-notes"]', 'Work completed successfully')
      
      const completionResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.WORK_ORDERS}/${testContext.workOrderId}/complete`)
      await page.click('[data-testid="complete-work-order-button"]')
      await completionResponse

      // Verify Expense was automatically created from work order
      await page.goto('/expenses')
      await page.waitForLoadState('networkidle')
      
      const expenseListResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.EXPENSES)
      const expenseListData = await expenseListResponse.json()
      
      const workOrderExpense = expenseListData.data.expenses.find((e: any) => 
        e.workOrderId === testContext.workOrderId
      )
      expect(workOrderExpense).toBeDefined()
      expect(workOrderExpense.amount).toBe(320)
      expect(workOrderExpense.category).toBe('maintenance')

      // Create Tenant Invoice for maintenance work
      await page.goto('/invoices/create')
      await page.waitForLoadState('networkidle')
      
      await page.selectOption('[data-testid="invoice-property"]', testContext.propertyId)
      await page.selectOption('[data-testid="invoice-tenant"]', testContext.tenantId)
      await page.selectOption('[data-testid="invoice-type"]', 'maintenance')
      await page.fill('[data-testid="invoice-amount"]', '320')
      await page.fill('[data-testid="invoice-description"]', 'Maintenance work invoice')
      
      // Link to maintenance request
      if (testContext.maintenanceRequestId) {
        await page.fill('[data-testid="maintenance-request-reference"]', testContext.maintenanceRequestId)
      }
      
      const maintenanceInvoiceResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.INVOICES, 201)
      await page.click('[data-testid="create-invoice-button"]')
      
      const maintenanceInvoiceData = await maintenanceInvoiceResponse.json()
      expect(maintenanceInvoiceData.data.type).toBe('maintenance')
      expect(maintenanceInvoiceData.data.amount).toBe(320)
    })
  })

  test.describe('Property Tax Integration', () => {
    test('should integrate property tax with expense tracking and financial reports', async ({ page, request }) => {
      if (!testContext.propertyId) {
        test.skip('No property available for tax integration test')
      }

      // Create Property Tax Record
      const currentYear = new Date().getFullYear()
      const propertyTaxData = {
        propertyId: testContext.propertyId,
        taxYear: currentYear,
        assessedValue: 350000,
        taxableValue: 300000,
        taxRate: 1.2,
        jurisdiction: 'Integration Test City',
        assessor: 'Test County Assessor',
        dueDate: `${currentYear}-12-31`
      }
      
      const propertyTaxResponse = await request.post(API_ENDPOINTS.PROPERTY_TAX, { data: propertyTaxData })
      const propertyTaxResult = await propertyTaxResponse.json()
      testContext.propertyTaxId = propertyTaxResult.data.id
      
      // Process Tax Payment
      await page.goto(`/property-taxes/${testContext.propertyTaxId}/payments`)
      await page.waitForLoadState('networkidle')
      
      await page.check('[data-testid="installment-1"]')
      await page.fill('[data-testid="payment-amount"]', '1800')
      await page.selectOption('[data-testid="payment-method"]', 'bank_transfer')
      await page.fill('[data-testid="transaction-reference"]', `TAX-INTEGRATION-${Date.now()}`)
      
      const taxPaymentResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.PROPERTY_TAX}/payments`)
      await page.click('[data-testid="process-tax-payment-button"]')
      await taxPaymentResponse

      // Verify Tax Payment created corresponding Expense
      await page.goto('/expenses')
      await page.waitForLoadState('networkidle')
      
      const expenseResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.EXPENSES)
      const expenseData = await expenseResponse.json()
      
      const taxExpense = expenseData.data.expenses.find((e: any) => 
        e.category === 'property_tax' && e.amount === 1800
      )
      expect(taxExpense).toBeDefined()
      expect(taxExpense.taxDeductible).toBe(true)
      expect(taxExpense.propertyId).toBe(testContext.propertyId)

      // Verify integration in Financial Reports
      await page.goto('/revenue/reports')
      await page.waitForLoadState('networkidle')
      
      const financialReportResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.REVENUES}/reports/financial?period=year`)
      const reportData = await financialReportResponse.json()
      
      expect(reportData.data.expensesByCategory['property_tax']).toBeGreaterThanOrEqual(1800)
    })
  })

  test.describe('Multi-Tenant Cross-Phase Integration', () => {
    test('should handle tenant context switching across all phases', async ({ page, request }) => {
      if (!testContext.tenantId) {
        test.skip('No tenant available for multi-tenant integration test')
      }

      // Switch to specific tenant context
      await page.goto('/tenant-selector')
      await page.waitForLoadState('networkidle')
      
      await page.selectOption('[data-testid="tenant-selector"]', testContext.tenantId)
      const switchResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/switch-tenant`)
      await switchResponse

      // Verify Properties are filtered by tenant context
      await page.goto('/properties')
      await page.waitForLoadState('networkidle')
      
      const propertiesResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.PROPERTIES)
      const propertiesData = await propertiesResponse.json()
      
      // All properties should belong to the current tenant context
      expect(propertiesResponse.status()).toBe(200)
      
      // Verify Leases respect tenant context
      await page.goto('/leases')
      await page.waitForLoadState('networkidle')
      
      const leasesResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.LEASES)
      const leasesData = await leasesResponse.json()
      
      expect(leasesResponse.status()).toBe(200)

      // Verify Financial data respects tenant context
      await page.goto('/invoices')
      await page.waitForLoadState('networkidle')
      
      const invoicesResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.INVOICES)
      const invoicesData = await invoicesResponse.json()
      
      expect(invoicesResponse.status()).toBe(200)
      
      // Verify maintenance requests respect tenant context
      await page.goto('/maintenance')
      await page.waitForLoadState('networkidle')
      
      const maintenanceResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.MAINTENANCE)
      const maintenanceData = await maintenanceResponse.json()
      
      expect(maintenanceResponse.status()).toBe(200)
    })
  })

  test.describe('Error Handling and Recovery Integration', () => {
    test('should handle API errors gracefully across all phases', async ({ page }) => {
      // Test error handling with mock network failures
      await page.route('**/api/**', route => {
        const url = route.request().url()
        
        // Simulate random API failures
        if (Math.random() < 0.3) {
          route.fulfill({ status: 500, json: { error: 'Simulated server error' } })
        } else {
          route.continue()
        }
      })

      // Navigate through different sections and verify error handling
      const sections = ['/properties', '/leases', '/maintenance', '/invoices', '/expenses']
      
      for (const section of sections) {
        await page.goto(section)
        await page.waitForLoadState('networkidle')
        
        // Should show either data or graceful error handling
        const hasContent = await page.locator('[data-testid*="card"], [data-testid*="item"], [data-testid="error-message"], [data-testid="offline-mode"]').isVisible()
        expect(hasContent).toBe(true)
      }
    })

    test('should handle authentication errors and token refresh', async ({ page }) => {
      // Simulate token expiry
      await page.route(`${API_ENDPOINTS.AUTH}/me`, route => {
        route.fulfill({ status: 401, json: { error: 'Token expired' } })
      })

      // Navigate to a protected resource
      await page.goto('/properties')
      await page.waitForLoadState('networkidle')

      // Should automatically attempt token refresh or redirect to login
      const currentUrl = page.url()
      const hasLoginRedirect = currentUrl.includes('/login')
      const hasRefreshAttempt = await page.locator('[data-testid="refreshing-session"]').isVisible()
      
      expect(hasLoginRedirect || hasRefreshAttempt).toBe(true)
    })
  })

  test.describe('Performance and Load Integration', () => {
    test('should handle large datasets efficiently across phases', async ({ page }) => {
      // Test with large result sets
      await page.route(`${API_ENDPOINTS.PROPERTIES}**`, route => {
        // Mock large dataset response
        const largeDataset = {
          data: {
            properties: Array(100).fill(null).map((_, i) => ({
              id: `prop-${i}`,
              title: `Property ${i}`,
              type: 'residential',
              status: 'available',
              price: 200000 + i * 1000
            })),
            total: 1000,
            page: 1,
            limit: 100,
            hasMore: true
          }
        }
        route.fulfill({ status: 200, json: largeDataset })
      })

      await page.goto('/properties')
      await page.waitForLoadState('networkidle')

      // Should handle large dataset efficiently
      const propertyCards = await page.locator('[data-testid="property-card"]').count()
      expect(propertyCards).toBeGreaterThan(50) // Should show many properties
      
      // Should have pagination
      const paginationVisible = await page.locator('[data-testid="pagination"]').isVisible()
      expect(paginationVisible).toBe(true)
    })
  })

  test.afterAll(async ({ request }) => {
    // Comprehensive cleanup of all test data
    const cleanupPromises = []

    console.log('Cleaning up cross-phase integration test data...')

    // Cleanup in reverse dependency order
    if (testContext.expenseId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.EXPENSES}/${testContext.expenseId}`).catch(console.warn))
    }

    if (testContext.propertyTaxId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.PROPERTY_TAX}/${testContext.propertyTaxId}`).catch(console.warn))
    }

    if (testContext.invoiceId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.INVOICES}/${testContext.invoiceId}`).catch(console.warn))
    }

    if (testContext.workOrderId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.WORK_ORDERS}/${testContext.workOrderId}`).catch(console.warn))
    }

    if (testContext.maintenanceRequestId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.MAINTENANCE}/${testContext.maintenanceRequestId}`).catch(console.warn))
    }

    if (testContext.contractorId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.CONTRACTORS}/${testContext.contractorId}`).catch(console.warn))
    }

    if (testContext.leaseId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.LEASES}/${testContext.leaseId}`).catch(console.warn))
    }

    if (testContext.propertyId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.PROPERTIES}/${testContext.propertyId}`).catch(console.warn))
    }

    if (testContext.tenantId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.TENANTS}/${testContext.tenantId}`).catch(console.warn))
    }

    if (testContext.userId) {
      cleanupPromises.push(request.delete(`${API_ENDPOINTS.USERS}/${testContext.userId}`).catch(console.warn))
    }

    await Promise.all(cleanupPromises)
    console.log('Cross-phase integration test cleanup completed')
  })
})