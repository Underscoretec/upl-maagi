import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import type { Lease, LeaseNavigationContext, LeaseListFilters } from '@/types/lease'

/**
 * Composable for navigating between lease-related entities
 * Supports bidirectional navigation: Renter ↔ Lease ↔ Unit ↔ Property
 */
export function useLeaseNavigation() {
  const router = useRouter()
  const route = useRoute()
  const { t } = useI18n()

  // ==========================================================================
  // Navigation Context
  // ==========================================================================

  /**
   * Build navigation context from a lease
   */
  function buildNavigationContext(lease: Lease, source?: LeaseNavigationContext['source']): LeaseNavigationContext {
    return {
      leaseId: lease.id,
      leaseNumber: undefined, // Not in current type, could be added
      propertyId: lease.propertyId,
      propertyName: lease.propertyName,
      propertyAddress: lease.propertyAddress,
      unitId: lease.unitId,
      unitNumber: lease.unitNumber,
      renterId: lease.renterId || lease.tenantId,
      renterName: lease.renterName || lease.tenantName,
      renterEmail: lease.renterEmail || lease.tenantEmail,
      source: source || (route.name as LeaseNavigationContext['source']) || 'lease-list'
    }
  }

  /**
   * Get navigation context from route query parameters
   */
  function getNavigationContextFromRoute(): Partial<LeaseNavigationContext> {
    const query = route.query
    return {
      leaseId: query.leaseId as string,
      propertyId: query.propertyId as string,
      unitId: query.unitId as string,
      renterId: query.renterId as string,
      source: query.source as LeaseNavigationContext['source']
    }
  }

  // ==========================================================================
  // Navigation to Lease
  // ==========================================================================

  /**
   * Navigate to lease list
   */
  function navigateToLeaseList(filters?: Partial<LeaseListFilters>) {
    const query: Record<string, string> = {}

    if (filters?.status) {
      query.status = Array.isArray(filters.status) ? filters.status.join(',') : filters.status
    }
    if (filters?.propertyId) {
      query.propertyId = filters.propertyId
    }
    if (filters?.renterId) {
      query.renterId = filters.renterId
    }
    if (filters?.preset) {
      query.preset = filters.preset
    }

    router.push({
      name: 'leases',
      query
    })
  }

  /**
   * Navigate to lease detail
   */
  function navigateToLease(leaseId: string, context?: Partial<LeaseNavigationContext>) {
    const query: Record<string, string> = {}

    if (context?.source) {
      query.source = context.source
    }
    if (context?.propertyId) {
      query.propertyId = context.propertyId
    }
    if (context?.unitId) {
      query.unitId = context.unitId
    }
    if (context?.renterId) {
      query.renterId = context.renterId
    }

    router.push({
      name: 'leases-detail',
      params: { id: leaseId },
      query
    })
  }

  /**
   * Navigate to lease detail from a lease object
   */
  function navigateToLeaseFromObject(lease: Lease, source?: LeaseNavigationContext['source']) {
    navigateToLease(lease.id, buildNavigationContext(lease, source))
  }

  // ==========================================================================
  // Navigation to Property
  // ==========================================================================

  /**
   * Navigate to property detail
   */
  function navigateToProperty(propertyId: string, context?: { fromLease?: string }) {
    const query: Record<string, string> = {}

    if (context?.fromLease) {
      query.fromLease = context.fromLease
    }

    router.push({
      name: 'properties-detail',
      params: { id: propertyId },
      query
    })
  }

  /**
   * Navigate to property from a lease
   */
  function navigateToPropertyFromLease(lease: Lease) {
    if (!lease.propertyId) {
      console.warn('Cannot navigate to property: propertyId is missing')
      return
    }
    navigateToProperty(lease.propertyId, { fromLease: lease.id })
  }

  // ==========================================================================
  // Navigation to Unit
  // ==========================================================================

  /**
   * Navigate to unit detail (within property context)
   */
  function navigateToUnit(propertyId: string, unitId: string, context?: { fromLease?: string }) {
    const query: Record<string, string> = {
      tab: 'units',
      unitId
    }

    if (context?.fromLease) {
      query.fromLease = context.fromLease
    }

    router.push({
      name: 'properties-detail',
      params: { id: propertyId },
      query
    })
  }

  /**
   * Navigate to unit from a lease
   */
  function navigateToUnitFromLease(lease: Lease) {
    if (!lease.propertyId) {
      console.warn('Cannot navigate to unit: propertyId is missing')
      return
    }
    if (!lease.unitId) {
      // No unit, navigate to property units tab
      router.push({
        name: 'properties-detail',
        params: { id: lease.propertyId },
        query: { tab: 'units' }
      })
      return
    }
    navigateToUnit(lease.propertyId, lease.unitId, { fromLease: lease.id })
  }

  // ==========================================================================
  // Navigation to Renter
  // ==========================================================================

  /**
   * Navigate to renter detail
   */
  function navigateToRenter(renterId: string, context?: { fromLease?: string }) {
    const query: Record<string, string> = {}

    if (context?.fromLease) {
      query.fromLease = context.fromLease
    }

    router.push({
      name: 'renters-detail',
      params: { id: renterId },
      query
    })
  }

  /**
   * Navigate to renter from a lease
   */
  function navigateToRenterFromLease(lease: Lease) {
    const renterId = lease.renterId || lease.tenantId
    if (!renterId) {
      console.warn('Cannot navigate to renter: renterId is missing')
      return
    }
    navigateToRenter(renterId, { fromLease: lease.id })
  }

  // ==========================================================================
  // Back Navigation
  // ==========================================================================

  /**
   * Navigate back based on context
   */
  function navigateBack(context?: LeaseNavigationContext) {
    const source = context?.source || getNavigationContextFromRoute().source

    switch (source) {
      case 'property':
        if (context?.propertyId) {
          navigateToProperty(context.propertyId)
        } else {
          router.push({ name: 'properties' })
        }
        break
      case 'unit':
        if (context?.propertyId && context?.unitId) {
          navigateToUnit(context.propertyId, context.unitId)
        } else if (context?.propertyId) {
          router.push({ name: 'properties-detail', params: { id: context.propertyId }, query: { tab: 'units' } })
        } else {
          router.push({ name: 'properties' })
        }
        break
      case 'renter':
        if (context?.renterId) {
          navigateToRenter(context.renterId)
        } else {
          router.push({ name: 'renters' })
        }
        break
      case 'dashboard':
        router.push({ name: 'agency-dashboard' })
        break
      case 'lease-list':
      default:
        router.push({ name: 'leases' })
        break
    }
  }

  /**
   * Go back in browser history
   */
  function goBack() {
    router.back()
  }

  // ==========================================================================
  // Breadcrumb Generation
  // ==========================================================================

  interface BreadcrumbItem {
    label: string
    to?: { name: string; params?: Record<string, string>; query?: Record<string, string> }
    current?: boolean
  }

  /**
   * Generate breadcrumbs for lease detail view
   */
  function generateLeaseBreadcrumbs(lease: Lease, context?: LeaseNavigationContext): BreadcrumbItem[] {
    const breadcrumbs: BreadcrumbItem[] = []

    // Always start with leases
    breadcrumbs.push({
      label: t('navigation.leases'),
      to: { name: 'leases' }
    })

    // Add property if available
    if (lease.propertyName) {
      breadcrumbs.push({
        label: lease.propertyName,
        to: { name: 'properties-detail', params: { id: lease.propertyId } }
      })
    }

    // Add unit if available
    if (lease.unitNumber) {
      const unitQuery: Record<string, string> = { tab: 'units' }
      if (lease.unitId) {
        unitQuery.unitId = lease.unitId
      }
      breadcrumbs.push({
        label: `Unit ${lease.unitNumber}`,
        to: lease.propertyId ? {
          name: 'properties-detail',
          params: { id: lease.propertyId },
          query: unitQuery
        } : undefined
      })
    }

    // Current lease - use lease number if available, fallback to ID fragment
    breadcrumbs.push({
      label: lease.leaseNumber || `Lease #${lease.id?.slice(-8) || ''}`,
      current: true
    })

    return breadcrumbs
  }

  /**
   * Generate breadcrumbs for property context
   */
  function generatePropertyBreadcrumbs(propertyName: string, propertyId: string, unitNumber?: string, unitId?: string): BreadcrumbItem[] {
    const breadcrumbs: BreadcrumbItem[] = [
      {
        label: t('navigation.properties'),
        to: { name: 'properties' }
      },
      {
        label: propertyName,
        to: { name: 'properties-detail', params: { id: propertyId } }
      }
    ]

    if (unitNumber && unitId) {
      breadcrumbs.push({
        label: `Unit ${unitNumber}`,
        to: {
          name: 'properties-detail',
          params: { id: propertyId },
          query: { tab: 'units', unitId }
        }
      })
    }

    return breadcrumbs
  }

  // ==========================================================================
  // URL Helpers
  // ==========================================================================

  /**
   * Build lease detail URL
   */
  function getLeaseUrl(leaseId: string): string {
    const resolved = router.resolve({
      name: 'leases-detail',
      params: { id: leaseId }
    })
    return resolved.href
  }

  /**
   * Build property detail URL
   */
  function getPropertyUrl(propertyId: string): string {
    const resolved = router.resolve({
      name: 'properties-detail',
      params: { id: propertyId }
    })
    return resolved.href
  }

  /**
   * Build renter detail URL
   */
  function getRenterUrl(renterId: string): string {
    const resolved = router.resolve({
      name: 'renters-detail',
      params: { id: renterId }
    })
    return resolved.href
  }

  // ==========================================================================
  // Return
  // ==========================================================================

  return {
    // Context
    buildNavigationContext,
    getNavigationContextFromRoute,

    // Navigation to Lease
    navigateToLeaseList,
    navigateToLease,
    navigateToLeaseFromObject,

    // Navigation to Property
    navigateToProperty,
    navigateToPropertyFromLease,

    // Navigation to Unit
    navigateToUnit,
    navigateToUnitFromLease,

    // Navigation to Renter
    navigateToRenter,
    navigateToRenterFromLease,

    // Back Navigation
    navigateBack,
    goBack,

    // Breadcrumbs
    generateLeaseBreadcrumbs,
    generatePropertyBreadcrumbs,

    // URL Helpers
    getLeaseUrl,
    getPropertyUrl,
    getRenterUrl
  }
}
