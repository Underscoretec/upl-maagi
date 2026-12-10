import { useRouter, useRoute } from 'vue-router'
import type { Engagement } from '@/types/engagement'

interface BreadcrumbItem {
  label: string
  to?: { name: string; params?: Record<string, string>; query?: Record<string, string> }
  current?: boolean
}

export function useEngagementNavigation() {
  const router = useRouter()
  const route = useRoute()

  function navigateToEngagementList() {
    router.push({ name: 'engagements' })
  }

  function navigateToEngagement(id: string) {
    router.push({
      name: 'engagements-detail',
      params: { id }
    })
  }

  function navigateToEngagementCreate(propertyId?: string) {
    const query: Record<string, string> = {}
    if (propertyId) query.property_id = propertyId
    router.push({
      name: 'engagements-create',
      query
    })
  }

  function navigateToEngagementEdit(id: string) {
    router.push({
      name: 'engagements-edit',
      params: { id }
    })
  }

  function navigateToProperty(propertyId: string) {
    router.push({
      name: 'properties-detail',
      params: { id: propertyId }
    })
  }

  function navigateBack() {
    const source = route.query.source as string
    if (source === 'property' && route.query.propertyId) {
      navigateToProperty(route.query.propertyId as string)
    } else {
      navigateToEngagementList()
    }
  }

  function goBack() {
    router.back()
  }

  function generateBreadcrumbs(engagement?: Engagement | null): BreadcrumbItem[] {
    const breadcrumbs: BreadcrumbItem[] = [
      {
        label: 'Engagements',
        to: { name: 'engagements' }
      }
    ]

    if (engagement) {
      breadcrumbs.push({
        label: engagement.reference || `#${engagement.id?.slice(-8).toUpperCase() || ''}`,
        current: true
      })
    }

    return breadcrumbs
  }

  return {
    navigateToEngagementList,
    navigateToEngagement,
    navigateToEngagementCreate,
    navigateToEngagementEdit,
    navigateToProperty,
    navigateBack,
    goBack,
    generateBreadcrumbs
  }
}
