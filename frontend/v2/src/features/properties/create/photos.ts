/** What the photo picker accepts (the design's limits). */
export const MAX_PHOTOS = 5
export const MAX_PHOTO_BYTES = 10 * 1024 * 1024
export const PHOTO_TYPES = ['image/jpeg', 'image/png', 'image/gif', 'image/webp'] as const

/** A photo in the picker: a new file to upload, or one the property already has. */
export interface PickedPhoto {
  id: string
  /** The preview: an object URL (revoke it when the photo goes), or '' while it loads. */
  url: string
  /** A new photo: the file to upload. */
  file?: File
  /** A photo the property has: its image id (for delete and set-cover). */
  imageId?: string
  /** A new photo already sent (the form stays open when some units fail): not sent twice. */
  uploaded?: boolean
}

/** Revoke a preview URL if it is one of ours. */
export function releasePreview(photo: PickedPhoto) {
  if (photo.url.startsWith('blob:')) URL.revokeObjectURL(photo.url)
}

export type PhotoRejection = { name: string; reason: 'type' | 'size' | 'count' }

/**
 * Split dropped or browsed files into the ones to keep and the ones refused
 * (wrong type, too big, or over the limit given how many are already picked).
 */
export function screenPhotos(files: readonly File[], alreadyPicked: number) {
  const accepted: File[] = []
  const rejected: PhotoRejection[] = []
  for (const file of files) {
    if (!(PHOTO_TYPES as readonly string[]).includes(file.type)) {
      rejected.push({ name: file.name, reason: 'type' })
    } else if (file.size > MAX_PHOTO_BYTES) {
      rejected.push({ name: file.name, reason: 'size' })
    } else if (alreadyPicked + accepted.length >= MAX_PHOTOS) {
      rejected.push({ name: file.name, reason: 'count' })
    } else {
      accepted.push(file)
    }
  }
  return { accepted, rejected }
}
