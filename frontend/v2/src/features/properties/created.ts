import { shallowRef } from 'vue'

import type { ApiProperty } from './types'

/** What the properties list confirms once after "New property" or "Edit property". */
export interface PropertyNotice {
  action: 'created' | 'drafted' | 'updated' | 'published'
  property: ApiProperty
  /** Photos that could not be uploaded (the property itself was saved). */
  failedPhotos: number
}

/** Set by the property form, taken by the list. */
export const propertyNotice = shallowRef<PropertyNotice | null>(null)

/** Read and clear it, so the confirmation shows only once. */
export function takePropertyNotice(): PropertyNotice | null {
  const notice = propertyNotice.value
  propertyNotice.value = null
  return notice
}
