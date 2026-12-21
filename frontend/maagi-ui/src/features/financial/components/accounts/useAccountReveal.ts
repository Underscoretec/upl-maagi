/**
 * Shows an account's full numbers on demand. Lists and details come masked
 * ("••••0008"); "Show" fetches the full details, which the server records in
 * the account's history. What was shown lives only in this component's state:
 * it is masked again on "Hide" and gone when the screen is left.
 */
import { reactive, ref } from 'vue'
import { paymentDestinationApi } from '@/services/paymentDestinationApi'

export function useAccountReveal() {
  /** Full details by account id, for the accounts currently shown in full. */
  const revealed = reactive<Record<string, Record<string, unknown>>>({})
  const revealing = ref<string | null>(null)
  /** The account whose numbers could not be shown. */
  const failedId = ref<string | null>(null)

  function isRevealed(id: string): boolean {
    return id in revealed
  }

  function hide(id: string): void {
    delete revealed[id]
  }

  function hideAll(): void {
    for (const id of Object.keys(revealed)) delete revealed[id]
  }

  /** Fetches (and so records) the full details; true when they are shown. */
  async function show(id: string): Promise<boolean> {
    failedId.value = null
    revealing.value = id
    try {
      revealed[id] = await paymentDestinationApi.getDetails(id)
      return true
    } catch {
      failedId.value = id
      return false
    } finally {
      revealing.value = null
    }
  }

  async function toggle(id: string): Promise<void> {
    if (isRevealed(id)) {
      hide(id)
      return
    }
    await show(id)
  }

  return { revealed, revealing, failedId, isRevealed, show, hide, hideAll, toggle }
}
