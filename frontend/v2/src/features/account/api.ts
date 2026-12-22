import { api } from '@/lib/api'
import type { AccountProfileUpdate, ApiAccountProfile } from './types'

/** The signed-in person's own record. Any signed-in user; no permission needed. */
export const getProfile = (signal?: AbortSignal) =>
  api.get<ApiAccountProfile>('/users/profile', { signal })

/** Update one's own name, phone or language. Returns the updated record. */
export const updateProfile = (input: AccountProfileUpdate) =>
  api.put<ApiAccountProfile>('/users/profile', input)

export const accountKeys = {
  profile: ['account', 'profile'] as const,
}
