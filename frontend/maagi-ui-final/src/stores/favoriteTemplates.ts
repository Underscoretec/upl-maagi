/**
 * Favorite Document Templates
 * Persists to localStorage so favorited templates appear at top in the Document Wizard (Step 2).
 */

import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

const STORAGE_KEY = 'maagi_favorite_template_ids'

function loadFromStorage(): string[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw) as unknown
    return Array.isArray(parsed) ? parsed.filter((id): id is string => typeof id === 'string') : []
  } catch {
    return []
  }
}

function saveToStorage(ids: string[]) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(ids))
  } catch {
    // ignore
  }
}

export const useFavoriteTemplatesStore = defineStore('favoriteTemplates', () => {
  const ids = ref<string[]>(loadFromStorage())

  const favoriteIdsSet = computed(() => new Set(ids.value))

  function isFavorite(templateId: string): boolean {
    return favoriteIdsSet.value.has(templateId)
  }

  function toggleFavorite(templateId: string): void {
    const set = new Set(ids.value)
    if (set.has(templateId)) {
      set.delete(templateId)
    } else {
      set.add(templateId)
    }
    ids.value = Array.from(set)
    saveToStorage(ids.value)
  }

  function sortWithFavoritesFirst<T extends { id?: string; template_id?: string }>(list: T[]): T[] {
    const fav = favoriteIdsSet.value
    return [...list].sort((a, b) => {
      const idA = a.id || a.template_id || ''
      const idB = b.id || b.template_id || ''
      const aFav = fav.has(idA)
      const bFav = fav.has(idB)
      if (aFav && !bFav) return -1
      if (!aFav && bFav) return 1
      return 0
    })
  }

  return {
    favoriteIds: ids,
    isFavorite,
    toggleFavorite,
    sortWithFavoritesFirst,
  }
})
