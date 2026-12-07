/**
 * Permission matching, as the backend does it (unified_authorization.go):
 * a permission is "resource:action"; "*" stands for any resource or action,
 * so "*:*" grants everything and "payment_gateways:*" every action on one
 * resource.
 *
 * For hiding what a user cannot use only. The backend checks every request.
 */
export function hasPermission(granted: readonly string[], required: string): boolean {
  const [resource, action] = required.split(':')
  if (!resource || !action) return false
  return granted.some((permission) => {
    const [r, a] = permission.split(':')
    return (r === '*' || r === resource) && (a === '*' || a === action)
  })
}
