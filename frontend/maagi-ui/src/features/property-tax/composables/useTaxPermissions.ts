import { computed } from 'vue'
import { useRolePermissions } from '@/composables/useRolePermissions'

/**
 * Tax permission gates. Both fail CLOSED: false until the permission catalog has
 * resolved AND the permission is granted. Wildcards (`*:*`, `tax:*`) are handled
 * by hasPermission.
 *
 * - canViewTax:   tax:view   (all tax reads)
 * - canManageTax: tax:manage (every tax write: accounts, declarations, payments,
 *                 legal proceedings, assessments). PDF statement generation stays on tax:view.
 */
export function useTaxPermissions() {
  const { hasPermission, getAllPermissions } = useRolePermissions()
  const resolved = () => Object.keys(getAllPermissions()).length > 0
  const canViewTax = computed(() => resolved() && hasPermission('tax', 'view'))
  const canManageTax = computed(() => resolved() && hasPermission('tax', 'manage'))
  return { canViewTax, canManageTax }
}
