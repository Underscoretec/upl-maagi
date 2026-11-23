import { test, expect, TestHelpers, TEST_DATA, API_ENDPOINTS, TIMEOUTS } from './test-config'

test.describe('Phase 3: Tenants, Leases & Maintenance API Integration', () => {
  let createdTenantId: string
  let createdPropertyId: string
  let createdLeaseId: string
  let createdMaintenanceRequestId: string
  let createdWorkOrderId: string
  let createdContractorId: string

  test.beforeEach(async ({ page }) => {
    // Login before each test
    await page.goto('/login')
    await page.fill('[data-testid="email-input"]', 'test.user@example.com')
    await page.fill('[data-testid="password-input"]', 'TestPassword123!')
    await page.click('[data-testid="login-button"]')
    await page.waitForURL('/dashboard')
  })

  test.describe('Tenant Management API', () => {
    test('should create a new tenant successfully', async ({ page }) => {
      const testTenant = TestHelpers.createTestTenant()

      await page.goto('/tenants/create')
      await page.waitForLoadState('networkidle')

      // Fill tenant form
      await page.fill('[data-testid="tenant-name"]', testTenant.name)
      await page.fill('[data-testid="tenant-domain"]', testTenant.domain)
      await page.selectOption('[data-testid="tenant-plan"]', testTenant.plan)

      // Set tenant settings
      await page.fill('[data-testid="tenant-max-users"]', '50')
      await page.fill('[data-testid="tenant-max-properties"]', '100')
      await page.check('[data-testid="feature-analytics"]')
      await page.check('[data-testid="feature-reporting"]')

      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.TENANTS, 201)
      await page.click('[data-testid="create-tenant-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(201)
      expect(responseData.data.name).toBe(testTenant.name)
      expect(responseData.data.domain).toBe(testTenant.domain)
      expect(responseData.data.plan).toBe(testTenant.plan)

      createdTenantId = responseData.data.id
    })

    test('should retrieve tenant list and statistics', async ({ page }) => {
      await page.goto('/tenants')
      await page.waitForLoadState('networkidle')

      const response = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.TENANTS)
      const responseData = await response.json()

      expect(response.status()).toBe(200)
      expect(Array.isArray(responseData.data.tenants)).toBe(true)
      expect(responseData.data.total).toBeGreaterThanOrEqual(0)

      // Test tenant statistics
      const statsResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.TENANTS}/statistics`)
      const statsData = await statsResponse.json()

      expect(statsResponse.status()).toBe(200)
      expect(statsData.data.total).toBeDefined()
      expect(statsData.data.activeCount).toBeDefined()
      expect(statsData.data.byPlan).toBeDefined()
    })

    test('should manage tenant invitations', async ({ page }) => {
      if (!createdTenantId) {
        test.skip('No tenant created in previous test')
      }

      await page.goto(`/tenants/${createdTenantId}/invitations`)
      await page.waitForLoadState('networkidle')

      // Send invitation
      const inviteEmail = `invite.${TestHelpers.generateUniqueId()}@example.com`
      await page.fill('[data-testid="invite-email"]', inviteEmail)
      await page.selectOption('[data-testid="invite-role"]', 'property_manager')

      const inviteResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.TENANTS}/${createdTenantId}/invite`)
      await page.click('[data-testid="send-invitation-button"]')

      const inviteResult = await inviteResponse
      expect(inviteResult.status()).toBe(200)

      // List invitations
      const listResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.TENANTS}/${createdTenantId}/invitations`)
      const listData = await listResponse.json()

      expect(listResponse.status()).toBe(200)
      expect(Array.isArray(listData.data)).toBe(true)
    })
  })

  test.describe('Lease Management API', () => {
    test.beforeAll(async ({ request }) => {
      // Create a test property first for lease creation
      const property = TestHelpers.createTestProperty()
      const propertyResponse = await request.post(API_ENDPOINTS.PROPERTIES, {
        data: property
      })
      const propertyData = await propertyResponse.json()
      createdPropertyId = propertyData.data.id
    })

    test('should create a new lease successfully', async ({ page }) => {
      if (!createdPropertyId) {
        test.skip('No property available for lease creation')
      }

      const testLease = {
        ...TEST_DATA.LEASE,
        propertyId: createdPropertyId,
        tenantId: createdTenantId || 'mock-tenant-id'
      }

      await page.goto('/leases/create')
      await page.waitForLoadState('networkidle')

      // Fill lease form
      await page.selectOption('[data-testid="lease-property"]', testLease.propertyId)
      if (testLease.tenantId !== 'mock-tenant-id') {
        await page.selectOption('[data-testid="lease-tenant"]', testLease.tenantId)
      }
      await page.fill('[data-testid="lease-start-date"]', testLease.startDate.split('T')[0])
      await page.fill('[data-testid="lease-end-date"]', testLease.endDate.split('T')[0])
      await page.fill('[data-testid="lease-rent-amount"]', testLease.rentAmount.toString())
      await page.fill('[data-testid="lease-security-deposit"]', testLease.securityDeposit.toString())
      await page.fill('[data-testid="lease-payment-day"]', testLease.paymentDay.toString())
      await page.selectOption('[data-testid="lease-type"]', testLease.type)

      // Set lease terms
      await page.fill('[data-testid="lease-duration"]', '12')
      await page.check('[data-testid="lease-auto-renewal"]')
      await page.fill('[data-testid="lease-notice-period"]', '30')
      await page.check('[data-testid="lease-pets-allowed"]')

      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.LEASES, 201)
      await page.click('[data-testid="create-lease-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(201)
      expect(responseData.data.propertyId).toBe(testLease.propertyId)
      expect(responseData.data.rentAmount).toBe(testLease.rentAmount)

      createdLeaseId = responseData.data.id
    })

    test('should manage lease documents', async ({ page }) => {
      if (!createdLeaseId) {
        test.skip('No lease created in previous test')
      }

      await page.goto(`/leases/${createdLeaseId}/documents`)
      await page.waitForLoadState('networkidle')

      // Mock file upload
      const mockFile = Buffer.from('Mock lease document content')
      await page.setInputFiles('[data-testid="document-upload"]', {
        name: 'lease-agreement.pdf',
        mimeType: 'application/pdf',
        buffer: mockFile
      })

      const uploadResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.LEASES}/${createdLeaseId}/documents`)
      await page.click('[data-testid="upload-document-button"]')

      const uploadResult = await uploadResponse
      expect(uploadResult.status()).toBe(200)
    })

    test('should process lease payments', async ({ page }) => {
      if (!createdLeaseId) {
        test.skip('No lease created in previous test')
      }

      await page.goto(`/leases/${createdLeaseId}/payments`)
      await page.waitForLoadState('networkidle')

      // Record a payment
      await page.fill('[data-testid="payment-amount"]', '2500')
      await page.selectOption('[data-testid="payment-method"]', 'bank_transfer')
      await page.fill('[data-testid="transaction-id"]', `TXN-${Date.now()}`)

      const paymentResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.LEASES}/${createdLeaseId}/payments`)
      await page.click('[data-testid="record-payment-button"]')

      const paymentResult = await paymentResponse
      expect(paymentResult.status()).toBe(200)

      // Get payment history
      const historyResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.LEASES}/${createdLeaseId}/payments`)
      const historyData = await historyResponse.json()

      expect(historyResponse.status()).toBe(200)
      expect(Array.isArray(historyData.data)).toBe(true)
    })

    test('should handle lease renewals', async ({ page }) => {
      if (!createdLeaseId) {
        test.skip('No lease created in previous test')
      }

      await page.goto(`/leases/${createdLeaseId}/renew`)
      await page.waitForLoadState('networkidle')

      const newEndDate = new Date()
      newEndDate.setFullYear(newEndDate.getFullYear() + 1)

      await page.fill('[data-testid="renewal-end-date"]', newEndDate.toISOString().split('T')[0])
      await page.fill('[data-testid="renewal-rent-amount"]', '2600')
      await page.fill('[data-testid="renewal-reason"]', 'Standard lease renewal')

      const renewalResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.LEASES}/${createdLeaseId}/renew`)
      await page.click('[data-testid="renew-lease-button"]')

      const renewalResult = await renewalResponse
      expect(renewalResult.status()).toBe(200)
    })
  })

  test.describe('Maintenance Management API', () => {
    test('should create maintenance request with images', async ({ page }) => {
      if (!createdPropertyId) {
        test.skip('No property available for maintenance request')
      }

      const testMaintenance = {
        ...TEST_DATA.MAINTENANCE,
        propertyId: createdPropertyId
      }

      await page.goto('/maintenance/create')
      await page.waitForLoadState('networkidle')

      // Fill maintenance request form
      await page.selectOption('[data-testid="maintenance-property"]', testMaintenance.propertyId)
      await page.fill('[data-testid="maintenance-title"]', testMaintenance.title)
      await page.fill('[data-testid="maintenance-description"]', testMaintenance.description)
      await page.selectOption('[data-testid="maintenance-category"]', testMaintenance.category)
      await page.selectOption('[data-testid="maintenance-priority"]', testMaintenance.priority)
      await page.selectOption('[data-testid="maintenance-urgency"]', testMaintenance.urgency)
      await page.fill('[data-testid="maintenance-location"]', testMaintenance.location)

      // Upload images
      const mockImage = Buffer.from('Mock image content')
      await page.setInputFiles('[data-testid="maintenance-images"]', [
        {
          name: 'issue-photo1.jpg',
          mimeType: 'image/jpeg',
          buffer: mockImage
        },
        {
          name: 'issue-photo2.jpg',
          mimeType: 'image/jpeg',
          buffer: mockImage
        }
      ])

      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.MAINTENANCE, 201)
      await page.click('[data-testid="create-maintenance-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(201)
      expect(responseData.data.title).toBe(testMaintenance.title)
      expect(responseData.data.category).toBe(testMaintenance.category)

      createdMaintenanceRequestId = responseData.data.id
    })

    test('should assign maintenance request to contractor', async ({ page }) => {
      if (!createdMaintenanceRequestId) {
        test.skip('No maintenance request created in previous test')
      }

      await page.goto(`/maintenance/${createdMaintenanceRequestId}/assign`)
      await page.waitForLoadState('networkidle')

      // Get available contractors
      const contractorsResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.CONTRACTORS}/available`)
      const contractorsData = await contractorsResponse.json()

      if (contractorsData.data.length > 0) {
        const contractor = contractorsData.data[0]
        
        await page.selectOption('[data-testid="contractor-select"]', contractor.id)
        await page.fill('[data-testid="assignment-notes"]', 'Assigned for immediate attention')

        const assignResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.MAINTENANCE}/${createdMaintenanceRequestId}/assign`)
        await page.click('[data-testid="assign-contractor-button"]')

        const assignResult = await assignResponse
        expect(assignResult.status()).toBe(200)
      }
    })

    test('should create work order from maintenance request', async ({ page }) => {
      if (!createdMaintenanceRequestId) {
        test.skip('No maintenance request created in previous test')
      }

      await page.goto(`/maintenance/${createdMaintenanceRequestId}/work-order`)
      await page.waitForLoadState('networkidle')

      const workOrderData = {
        title: 'Plumbing Repair Work Order',
        description: 'Fix kitchen sink leak as reported',
        estimatedHours: 3,
        estimatedCost: 350
      }

      await page.fill('[data-testid="work-order-title"]', workOrderData.title)
      await page.fill('[data-testid="work-order-description"]', workOrderData.description)
      await page.fill('[data-testid="work-order-estimated-hours"]', workOrderData.estimatedHours.toString())
      await page.fill('[data-testid="work-order-estimated-cost"]', workOrderData.estimatedCost.toString())

      // Add materials
      await page.click('[data-testid="add-material-button"]')
      await page.fill('[data-testid="material-name-0"]', 'Faucet Cartridge')
      await page.fill('[data-testid="material-quantity-0"]', '1')
      await page.fill('[data-testid="material-unit-cost-0"]', '25.00')

      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.WORK_ORDERS, 201)
      await page.click('[data-testid="create-work-order-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(201)
      expect(responseData.data.maintenanceRequestId).toBe(createdMaintenanceRequestId)
      expect(responseData.data.title).toBe(workOrderData.title)

      createdWorkOrderId = responseData.data.id
    })

    test('should complete work order with actual costs', async ({ page }) => {
      if (!createdWorkOrderId) {
        test.skip('No work order created in previous test')
      }

      await page.goto(`/work-orders/${createdWorkOrderId}/complete`)
      await page.waitForLoadState('networkidle')

      // Complete work order
      await page.fill('[data-testid="actual-hours"]', '2.5')
      await page.fill('[data-testid="actual-cost"]', '320')
      await page.fill('[data-testid="completion-notes"]', 'Work completed successfully. No issues found.')

      // Upload completion photos
      const mockPhoto = Buffer.from('Mock completion photo')
      await page.setInputFiles('[data-testid="completion-photos"]', {
        name: 'completed-work.jpg',
        mimeType: 'image/jpeg',
        buffer: mockPhoto
      })

      const responsePromise = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.WORK_ORDERS}/${createdWorkOrderId}/complete`)
      await page.click('[data-testid="complete-work-order-button"]')

      const response = await responsePromise
      expect(response.status()).toBe(200)
    })

    test('should track maintenance statistics and reporting', async ({ page }) => {
      await page.goto('/maintenance/dashboard')
      await page.waitForLoadState('networkidle')

      // Get maintenance statistics
      const statsResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.MAINTENANCE}/statistics`)
      const statsData = await statsResponse.json()

      expect(statsResponse.status()).toBe(200)
      expect(statsData.data.total).toBeDefined()
      expect(statsData.data.byStatus).toBeDefined()
      expect(statsData.data.byCategory).toBeDefined()
      expect(statsData.data.averageResolutionTime).toBeDefined()

      // Generate maintenance report
      await page.selectOption('[data-testid="report-period"]', 'month')
      
      const reportResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.MAINTENANCE}/reports`)
      await page.click('[data-testid="generate-report-button"]')

      const reportResult = await reportResponse
      expect(reportResult.status()).toBe(200)
    })
  })

  test.describe('Contractor Management API', () => {
    test('should create and manage contractors', async ({ page }) => {
      await page.goto('/contractors/create')
      await page.waitForLoadState('networkidle')

      const contractorData = {
        name: 'Test Contractor',
        company: 'Test Plumbing Co.',
        email: `contractor.${TestHelpers.generateUniqueId()}@example.com`,
        phone: '+1555123456',
        specialties: ['plumbing', 'appliances']
      }

      // Fill contractor form
      await page.fill('[data-testid="contractor-name"]', contractorData.name)
      await page.fill('[data-testid="contractor-company"]', contractorData.company)
      await page.fill('[data-testid="contractor-email"]', contractorData.email)
      await page.fill('[data-testid="contractor-phone"]', contractorData.phone)

      // Select specialties
      await page.check('[data-testid="specialty-plumbing"]')
      await page.check('[data-testid="specialty-appliances"]')

      // Set rates
      await page.fill('[data-testid="hourly-rate"]', '75')
      await page.fill('[data-testid="emergency-rate"]', '120')

      // Set availability
      await page.check('[data-testid="available-monday"]')
      await page.check('[data-testid="available-tuesday"]')
      await page.check('[data-testid="available-wednesday"]')
      await page.check('[data-testid="available-thursday"]')
      await page.check('[data-testid="available-friday"]')

      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.CONTRACTORS, 201)
      await page.click('[data-testid="create-contractor-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(201)
      expect(responseData.data.name).toBe(contractorData.name)
      expect(responseData.data.email).toBe(contractorData.email)

      createdContractorId = responseData.data.id
    })

    test('should upload contractor documents', async ({ page }) => {
      if (!createdContractorId) {
        test.skip('No contractor created in previous test')
      }

      await page.goto(`/contractors/${createdContractorId}/documents`)
      await page.waitForLoadState('networkidle')

      // Upload license document
      const mockLicense = Buffer.from('Mock business license content')
      await page.setInputFiles('[data-testid="document-upload"]', {
        name: 'business-license.pdf',
        mimeType: 'application/pdf',
        buffer: mockLicense
      })

      await page.selectOption('[data-testid="document-type"]', 'license')

      const uploadResponse = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.CONTRACTORS}/${createdContractorId}/documents`)
      await page.click('[data-testid="upload-document-button"]')

      const uploadResult = await uploadResponse
      expect(uploadResult.status()).toBe(200)
    })

    test('should get contractor performance metrics', async ({ page }) => {
      if (!createdContractorId) {
        test.skip('No contractor created in previous test')
      }

      await page.goto(`/contractors/${createdContractorId}/performance`)
      await page.waitForLoadState('networkidle')

      const performanceResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.CONTRACTORS}/${createdContractorId}/performance`)
      const performanceData = await performanceResponse.json()

      expect(performanceResponse.status()).toBe(200)
      expect(performanceData.data.jobsCompleted).toBeDefined()
      expect(performanceData.data.averageRating).toBeDefined()
      expect(performanceData.data.onTimeDeliveryRate).toBeDefined()
    })
  })

  test.afterAll(async ({ request }) => {
    // Cleanup created test data
    const cleanupPromises = []

    if (createdMaintenanceRequestId) {
      cleanupPromises.push(
        request.delete(`${API_ENDPOINTS.MAINTENANCE}/${createdMaintenanceRequestId}`).catch(console.warn)
      )
    }

    if (createdWorkOrderId) {
      cleanupPromises.push(
        request.delete(`${API_ENDPOINTS.WORK_ORDERS}/${createdWorkOrderId}`).catch(console.warn)
      )
    }

    if (createdContractorId) {
      cleanupPromises.push(
        request.delete(`${API_ENDPOINTS.CONTRACTORS}/${createdContractorId}`).catch(console.warn)
      )
    }

    if (createdLeaseId) {
      cleanupPromises.push(
        request.delete(`${API_ENDPOINTS.LEASES}/${createdLeaseId}`).catch(console.warn)
      )
    }

    if (createdPropertyId) {
      cleanupPromises.push(
        request.delete(`${API_ENDPOINTS.PROPERTIES}/${createdPropertyId}`).catch(console.warn)
      )
    }

    if (createdTenantId) {
      cleanupPromises.push(
        request.delete(`${API_ENDPOINTS.TENANTS}/${createdTenantId}`).catch(console.warn)
      )
    }

    await Promise.all(cleanupPromises)
  })
})