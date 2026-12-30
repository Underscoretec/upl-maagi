import { useRouter } from 'vue-router'

/** A request's page, from its row in a table. */
export function useOpenRequest() {
  const router = useRouter()
  const detail = (id: string) => ({ name: 'agency.maintenanceRequests.view', params: { id } })

  /** A click anywhere on the row; the title is the link for keyboard users. */
  function open(id: string, event: MouseEvent) {
    if ((event.target as HTMLElement).closest('a, button')) return
    if (window.getSelection()?.toString()) return
    void router.push(detail(id))
  }
  return { detail, open }
}
