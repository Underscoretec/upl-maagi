/**
 * Unit tests for Owner types and interfaces
 */

import { describe, it, expect } from 'vitest'
import type {
  Owner,
  OwnerType,
  OwnerStatus,
  VerificationStatus,
  CreateOwnerData,
  UpdateOwnerData,
  OwnerFilters,
  OwnerSelectorItem,
  OwnerListResponse
} from '../owner'

describe('Owner Types and Interfaces', () => {
  describe('OwnerType enum values', () => {
    it('should have correct owner type values', () => {
      const ownerTypes: OwnerType[] = ['individual', 'company', 'trust', 'partnership', 'joint_tenancy']

      expect(ownerTypes).toContain('individual')
      expect(ownerTypes).toContain('company')
      expect(ownerTypes).toContain('trust')
      expect(ownerTypes).toContain('partnership')
      expect(ownerTypes).toContain('joint_tenancy')
      expect(ownerTypes).toHaveLength(5)
    })
  })

  describe('OwnerStatus enum values', () => {
    it('should have correct owner status values', () => {
      const ownerStatuses: OwnerStatus[] = ['active', 'inactive', 'suspended']

      expect(ownerStatuses).toContain('active')
      expect(ownerStatuses).toContain('inactive')
      expect(ownerStatuses).toContain('suspended')
      expect(ownerStatuses).toHaveLength(3)
    })
  })

  describe('VerificationStatus enum values', () => {
    it('should have correct verification status values', () => {
      const verificationStatuses: VerificationStatus[] = ['verified', 'pending', 'rejected']

      expect(verificationStatuses).toContain('verified')
      expect(verificationStatuses).toContain('pending')
      expect(verificationStatuses).toContain('rejected')
      expect(verificationStatuses).toHaveLength(3)
    })
  })

  describe('Owner interface', () => {
    it('should create valid individual owner object', () => {
      const owner: Owner = {
        id: '11111111-2222-3333-4444-555555555555',
        tenant_id: '550e8400-e29b-41d4-a716-446655440001',
        email: 'john.doe@example.com',
        first_name: 'John',
        last_name: 'Doe',
        phone: '+1234567890',
        owner_type: 'individual',
        status: 'active',
        verification_status: 'verified',
        created_at: '2023-01-01T00:00:00Z',
        updated_at: '2023-01-01T00:00:00Z',
        created_by: 'user-1',
        updated_by: 'user-1',
        version: 1
      }

      expect(owner.id).toBe('11111111-2222-3333-4444-555555555555')
      expect(owner.owner_type).toBe('individual')
      expect(owner.first_name).toBe('John')
      expect(owner.last_name).toBe('Doe')
      expect(owner.status).toBe('active')
    })

    it('should create valid company owner object', () => {
      const owner: Owner = {
        id: '22222222-3333-4444-5555-666666666666',
        tenant_id: '550e8400-e29b-41d4-a716-446655440001',
        email: 'contact@testcorp.com',
        company_name: 'Test Corporation',
        manager_name: 'Corporate Manager',
        phone: '+1234567890',
        owner_type: 'company',
        status: 'active',
        verification_status: 'pending',
        created_at: '2023-01-01T00:00:00Z',
        updated_at: '2023-01-01T00:00:00Z',
        created_by: 'user-1',
        updated_by: 'user-1',
        version: 1
      }

      expect(owner.id).toBe('22222222-3333-4444-5555-666666666666')
      expect(owner.owner_type).toBe('company')
      expect(owner.company_name).toBe('Test Corporation')
      expect(owner.manager_name).toBe('Corporate Manager')
      expect(owner.status).toBe('active')
    })

    it('should handle optional fields correctly', () => {
      const minimalOwner: Owner = {
        id: '33333333-4444-5555-6666-777777777777',
        tenant_id: '550e8400-e29b-41d4-a716-446655440001',
        email: 'minimal@example.com',
        owner_type: 'individual',
        status: 'active',
        verification_status: 'pending',
        created_at: '2023-01-01T00:00:00Z',
        updated_at: '2023-01-01T00:00:00Z',
        created_by: 'user-1',
        updated_by: 'user-1',
        version: 1
      }

      expect(minimalOwner.first_name).toBeUndefined()
      expect(minimalOwner.last_name).toBeUndefined()
      expect(minimalOwner.phone).toBeUndefined()
    })
  })

  describe('CreateOwnerData interface', () => {
    it('should create valid individual owner creation data', () => {
      const createData: CreateOwnerData = {
        email: 'new@example.com',
        first_name: 'New',
        last_name: 'Owner',
        phone: '+1234567890',
        owner_type: 'individual'
      }

      expect(createData.email).toBe('new@example.com')
      expect(createData.first_name).toBe('New')
      expect(createData.last_name).toBe('Owner')
      expect(createData.owner_type).toBe('individual')
    })

    it('should create valid company owner creation data', () => {
      const createData: CreateOwnerData = {
        email: 'corp@example.com',
        company_name: 'New Corp',
        manager_name: 'New Manager',
        owner_type: 'company'
      }

      expect(createData.email).toBe('corp@example.com')
      expect(createData.company_name).toBe('New Corp')
      expect(createData.manager_name).toBe('New Manager')
      expect(createData.owner_type).toBe('company')
    })
  })

  describe('UpdateOwnerData interface', () => {
    it('should create valid update data with partial fields', () => {
      const updateData: UpdateOwnerData = {
        email: 'updated@example.com',
        status: 'inactive'
      }

      expect(updateData.email).toBe('updated@example.com')
      expect(updateData.status).toBe('inactive')
      expect(updateData.first_name).toBeUndefined()
    })
  })

  describe('OwnerFilters interface', () => {
    it('should create valid filter object with all fields', () => {
      const filters: OwnerFilters = {
        status: 'active',
        owner_type: 'individual',
        search: 'john doe',
        verification_status: 'verified',
        page: 1,
        limit: 20,
        sortBy: 'created_at',
        sortOrder: 'desc'
      }

      expect(filters.status).toBe('active')
      expect(filters.owner_type).toBe('individual')
      expect(filters.search).toBe('john doe')
      expect(filters.page).toBe(1)
      expect(filters.sortOrder).toBe('desc')
    })

    it('should create valid filter object with partial fields', () => {
      const filters: OwnerFilters = {
        search: 'test'
      }

      expect(filters.search).toBe('test')
      expect(filters.status).toBeUndefined()
      expect(filters.page).toBeUndefined()
    })
  })

  describe('OwnerSelectorItem interface', () => {
    it('should create valid selector item', () => {
      const item: OwnerSelectorItem = {
        id: '11111111-2222-3333-4444-555555555555',
        tenant_id: 'tenant-1',
        email: 'john@example.com',
        owner_type: 'individual',
        status: 'active',
        verification_status: 'verified',
        created_at: '2023-01-01T00:00:00Z',
        updated_at: '2023-01-01T00:00:00Z',
        created_by: 'user-1',
        updated_by: 'user-1',
        version: 1,
        name: 'John Doe',
        propertyCount: 5,
        monthlyRevenue: 10000,
        alertCount: 2,
        issueCount: 1,
        rentedCount: 4,
        vacantCount: 1,
        lastActivity: new Date(),
        isFavorite: true,
        isRecent: false,
        needsAttention: false,
        isHighActivity: true,
        isNew: false
      }

      expect(item.id).toBe('11111111-2222-3333-4444-555555555555')
      expect(item.name).toBe('John Doe')
      expect(item.email).toBe('john@example.com')
      expect(item.owner_type).toBe('individual')
      expect(item.isFavorite).toBe(true)
    })
  })

  describe('OwnerListResponse interface', () => {
    it('should create valid list response', () => {
      const response: OwnerListResponse = {
        owners: [
          {
            id: '1',
            tenant_id: '1',
            email: 'owner1@example.com',
            first_name: 'Owner',
            last_name: 'One',
            owner_type: 'individual',
            status: 'active',
            verification_status: 'verified',
            created_at: '2023-01-01T00:00:00Z',
            updated_at: '2023-01-01T00:00:00Z',
            created_by: 'user-1',
            updated_by: 'user-1',
            version: 1
          }
        ],
        total: 1,
        page: 1,
        page_size: 10
      }

      expect(response.owners).toHaveLength(1)
      expect(response.total).toBe(1)
      expect(response.page).toBe(1)
      expect(response.page_size).toBe(10)
    })
  })

  describe('Type validation edge cases', () => {
    it('should enforce required fields in Owner interface', () => {
      const completeOwner: Owner = {
        id: '1',
        tenant_id: '1',
        email: 'test@example.com',
        owner_type: 'individual',
        status: 'active',
        verification_status: 'verified',
        created_at: '2023-01-01T00:00:00Z',
        updated_at: '2023-01-01T00:00:00Z',
        created_by: 'user-1',
        updated_by: 'user-1',
        version: 1
      }

      expect(completeOwner.id).toBeDefined()
      expect(completeOwner.tenant_id).toBeDefined()
      expect(completeOwner.email).toBeDefined()
      expect(completeOwner.owner_type).toBeDefined()
      expect(completeOwner.status).toBeDefined()
      expect(completeOwner.verification_status).toBeDefined()
    })

    it('should handle date string formats', () => {
      const owner: Owner = {
        id: '1',
        tenant_id: '1',
        email: 'test@example.com',
        owner_type: 'individual',
        status: 'active',
        verification_status: 'verified',
        created_at: '2023-01-01T00:00:00.000Z',
        updated_at: '2023-01-15T12:30:45.123Z',
        created_by: 'user-1',
        updated_by: 'user-1',
        version: 1
      }

      expect(typeof owner.created_at).toBe('string')
      expect(typeof owner.updated_at).toBe('string')
    })
  })
})
