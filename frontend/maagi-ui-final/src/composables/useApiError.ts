/**
 * useApiError — reactive holder for an API error that re-translates whenever
 * the active i18next language changes.
 *
 * Why not just `ref<string>(friendlyApiError(err))`? Because a string ref
 * snapshots the translation at capture time. If the user flips locale after
 * an error is already displayed, the banner stays in the old language.
 *
 * With `useApiError`, the view keeps the raw error and the computed message
 * refreshes the moment `i18next.language` changes.
 *
 * Usage:
 *   const { message, capture, clear, hasError } = useApiError()
 *   try { ... } catch (err) { capture(err) }
 *   // template: {{ message }}
 */
import { ref, computed, onScopeDispose } from 'vue'
import i18next from 'i18next'
import { friendlyApiError } from '@/utils/apiErrors'

export function useApiError() {
  const raw = ref<unknown>(null)
  const langVersion = ref(0)

  const onLanguageChanged = () => {
    langVersion.value++
  }
  i18next.on('languageChanged', onLanguageChanged)
  onScopeDispose(() => {
    i18next.off('languageChanged', onLanguageChanged)
  })

  const message = computed<string | null>(() => {
    void langVersion.value
    return raw.value ? friendlyApiError(raw.value) : null
  })

  const hasError = computed(() => raw.value !== null)

  function capture(err: unknown) {
    raw.value = err
  }

  function clear() {
    raw.value = null
  }

  return { raw, message, hasError, capture, clear }
}
