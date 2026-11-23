import { useAuthStore } from '@/stores/auth'

/**
 * Check if the current user is a renter
 */
export function isRenter(): boolean {
  const authStore = useAuthStore()
  const user = authStore.user

  if (!user || !user.roles) {
    return false
  }

  return user.roles.some(
    (role: any) =>
      role.name?.toLowerCase().includes('renter') ||
      role.slug?.toLowerCase().includes('renter') ||
      role.name?.toLowerCase().includes('tenant') ||
      role.slug?.toLowerCase().includes('tenant'),
  )
}

/**
 * Check if the current user is a manager/owner/admin
 */
export function isManager(): boolean {
  return !isRenter()
}
