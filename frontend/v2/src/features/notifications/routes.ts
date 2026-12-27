import { HOME_ROUTE, type UIProfile } from '@/features/auth/workspace'

/** The notifications page of a user's own workspace: agency.home → agency.notifications. */
export const notificationsRouteName = (profile: UIProfile) =>
  HOME_ROUTE[profile].replace(/\.home$/, '.notifications')
