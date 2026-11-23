import { storeToRefs } from 'pinia'
import { useFeatureFlagsStore } from '@/stores/featureFlags'

export function useFeatureFlags() {
  const store = useFeatureFlagsStore()
  return storeToRefs(store)
}
