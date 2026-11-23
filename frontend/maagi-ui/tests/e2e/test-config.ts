import { test as base, expect } from '@playwright/test'

// Test configuration for MAAGI API integration tests
export const test = base.extend({
  // Custom fixtures can be added here if needed
})

export { expect }

// Test data constants
export const TEST_DATA = {
  // Property data
  PROPERTY: {
    title: 'E2E Test Property',
    description: 'Property created for end-to-end testing',
    type: 'residential' as const,
    status: 'available' as const,
    price: 250000,
    currency: 'USD',
    address: '123 Test Street',
    city: 'Test City',
    region: 'Test State',
    postalCode: '12345',
    country: 'United States',
    bedrooms: 3,
    bathrooms: 2,
    area: 1500,
    features: {
      hasParking: true,
      hasGarden: false,
      hasBalcony: true,
      hasPool: false,
      hasElevator: false,
      hasAirConditioning: true,
      hasHeating: true,
      hasFireplace: false,
      hasBasement: false,
      hasGarage: true,
      hasLaundry: true,
      furnished: false,
      petsAllowed: true
    }
  },

  // User data
  USER: {
    email: 'e2e.test@example.com',
    firstName: 'E2E',
    lastName: 'Test User',
    phone: '+1234567890',
    role: 'property_manager' as const
  },

  // Tenant data
  TENANT: {
    name: 'E2E Test Organization',
    domain: 'e2e-test',
    plan: 'professional' as const
  },

  // Lease data
  LEASE: {
    startDate: new Date().toISOString(),
    endDate: new Date(Date.now() + 365 * 24 * 60 * 60 * 1000).toISOString(), // 1 year from now
    rentAmount: 2500,
    securityDeposit: 5000,
    paymentDay: 1,
    type: 'residential' as const
  },

  // Maintenance data
  MAINTENANCE: {
    title: 'E2E Test Maintenance Request',
    description: 'Test maintenance request for E2E testing',
    category: 'plumbing' as const,
    priority: 'medium' as const,
    urgency: 'routine' as const,
    location: 'Kitchen'
  },

  // Invoice data
  INVOICE: {
    type: 'rent' as const,
    amount: 2500,
    currency: 'USD',
    description: 'E2E Test Invoice'
  },

  // Expense data
  EXPENSE: {
    category: 'maintenance' as const,
    amount: 450,
    currency: 'USD',
    description: 'E2E Test Expense',
    vendor: 'Test Vendor Inc.'
  }
}

// Helper functions for tests
export const TestHelpers = {
  /**
   * Generate unique test data to avoid conflicts
   */
  generateUniqueId: () => `e2e-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`,

  /**
   * Wait for API response and validate
   */
  waitForApiResponse: async (page: any, urlPattern: string, expectedStatus = 200) => {
    const response = await page.waitForResponse(
      (resp: any) => resp.url().includes(urlPattern) && resp.status() === expectedStatus,
      { timeout: 10000 }
    )
    return response
  },

  /**
   * Create test property data with unique identifier
   */
  createTestProperty: () => ({
    ...TEST_DATA.PROPERTY,
    title: `${TEST_DATA.PROPERTY.title} ${TestHelpers.generateUniqueId()}`,
    address: `${Math.floor(Math.random() * 9999)} Test Street`
  }),

  /**
   * Create test user data with unique identifier
   */
  createTestUser: () => ({
    ...TEST_DATA.USER,
    email: `e2e.test.${TestHelpers.generateUniqueId()}@example.com`,
    firstName: `E2E-${TestHelpers.generateUniqueId().substr(0, 8)}`
  }),

  /**
   * Create test tenant data with unique identifier
   */
  createTestTenant: () => ({
    ...TEST_DATA.TENANT,
    name: `${TEST_DATA.TENANT.name} ${TestHelpers.generateUniqueId()}`,
    domain: `e2e-test-${TestHelpers.generateUniqueId()}`
  }),

  /**
   * Format currency for display
   */
  formatCurrency: (amount: number, currency = 'USD') => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: currency
    }).format(amount)
  },

  /**
   * Generate random test data
   */
  randomChoice: <T>(array: T[]): T => {
    return array[Math.floor(Math.random() * array.length)]
  }
}

// API endpoint constants - matching the actual API base URL from .env
export const API_ENDPOINTS = {
  PROPERTIES: '/api/v1/properties',
  USERS: '/api/v1/users',
  ROLES: '/api/v1/roles',
  AUTH: '/api/v1/auth',
  TENANTS: '/api/v1/tenants',
  LEASES: '/api/v1/leases',
  MAINTENANCE: '/api/v1/maintenance/requests',
  WORK_ORDERS: '/api/v1/work-orders',
  CONTRACTORS: '/api/v1/contractors',
  INVOICES: '/api/v1/invoices',
  PROPERTY_TAX: '/api/v1/property-taxes',
  REVENUES: '/api/v1/revenues',
  EXPENSES: '/api/v1/expenses',
  WORKFLOWS: '/api/v1/workflows',
  PROSPECT_TRANSITIONS: '/api/v1/prospects',
  LEASE_TRANSITIONS: '/api/v1/leases'
}

// Mock data factories for workflow tests
export const WorkflowMocks = {
  workflowDefinitions() {
    return {
      success: true,
      message: 'Workflow definitions retrieved successfully',
      data: [
        {
          workflow_type: 'prospect',
          name: 'Prospect Pipeline',
          module: 'rental',
          version: 1,
          stages: [
            { id: 'inquiry', required: true, label: 'Inquiry' },
            { id: 'viewing', required: false, label: 'Viewing' },
            { id: 'application', required: true, label: 'Application' },
            { id: 'vetting', required: false, label: 'Vetting' },
            { id: 'converted', required: true, label: 'Converted' }
          ],
          is_active: true
        },
        {
          workflow_type: 'lease',
          name: 'Lease Lifecycle',
          module: 'rental',
          version: 1,
          stages: [
            { id: 'draft', required: true, label: 'Draft' },
            { id: 'pending_approval', required: true, label: 'Pending Approval' },
            { id: 'approved', required: false, label: 'Approved' },
            { id: 'active', required: true, label: 'Active' },
            { id: 'renewal', required: false, label: 'Renewal' },
            { id: 'terminated', required: true, label: 'Terminated' }
          ],
          is_active: true
        },
        {
          workflow_type: 'maintenance_request',
          name: 'Maintenance Request',
          module: 'maintenance',
          version: 1,
          stages: [
            { id: 'submitted', required: true, label: 'Submitted' },
            { id: 'triage', required: false, label: 'Triage' },
            { id: 'approved', required: true, label: 'Approved' },
            { id: 'in_progress', required: true, label: 'In Progress' },
            { id: 'completed', required: true, label: 'Completed' }
          ],
          is_active: true
        }
      ]
    }
  },

  effectiveWorkflow(workflowType: string) {
    const definitions = WorkflowMocks.workflowDefinitions().data
    const def = definitions.find(d => d.workflow_type === workflowType) || definitions[0]
    return {
      success: true,
      message: 'Effective workflow retrieved successfully',
      data: {
        workflow_type: def.workflow_type,
        name: def.name,
        module: def.module,
        all_stages: def.stages,
        active_stages: def.stages,
        universal_transitions: ['cancelled', 'rejected'],
        terminal_states: ['converted', 'rejected', 'terminated', 'completed', 'cancelled']
      }
    }
  },

  prospectTransitions(status: string) {
    const transitionMap: Record<string, string[]> = {
      inquiry: ['viewing', 'application', 'rejected'],
      viewing: ['application', 'rejected'],
      application: ['vetting', 'converted', 'rejected'],
      vetting: ['converted', 'rejected'],
      converted: [],
      rejected: []
    }
    return {
      success: true,
      message: 'Transitions retrieved',
      data: { available_transitions: transitionMap[status] || [] }
    }
  },

  leaseTransitions(status: string) {
    const transitionMap: Record<string, string[]> = {
      draft: ['pending_approval', 'cancelled'],
      pending_approval: ['approved', 'cancelled'],
      approved: ['active', 'cancelled'],
      active: ['renewal', 'terminated'],
      renewal: ['active', 'terminated'],
      terminated: [],
      cancelled: []
    }
    return {
      success: true,
      message: 'Transitions retrieved',
      data: { available_transitions: transitionMap[status] || [] }
    }
  }
}

// Test timeouts
export const TIMEOUTS = {
  API_RESPONSE: 10000,
  PAGE_LOAD: 30000,
  ELEMENT_VISIBLE: 5000,
  FILE_UPLOAD: 15000
}