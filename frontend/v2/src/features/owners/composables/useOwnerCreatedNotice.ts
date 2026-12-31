import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { useToast } from '@/composables/useToast'
import { takeOwnerNotice } from '../created'
import { ownerDisplayName } from '../display'

/** Back on the owners list from "New owner" or "Edit owner": confirm it once, in a toast. */
export function useOwnerCreatedNotice() {
  const { t } = useI18n()
  const router = useRouter()

  // Back from "New owner" or "Edit owner": confirm it once.
  const notice = ref(takeOwnerNotice())
  const noticeText = computed(() => {
    if (!notice.value) return ''
    const { action, owner } = notice.value
    const name = ownerDisplayName(owner)
    if (action === 'updated') return t('owners.created.updated', { name })
    return owner.owner_code
      ? t('owners.created.withCode', { name, code: owner.owner_code })
      : t('owners.created.plain', { name })
  })

  const toast = useToast()
  toast.follow(
    notice,
    ({ invitation, owner }) => {
      const testId = 'owner-notice'
      if (invitation === 'sent') {
        return { message: `${noticeText.value} ${t('owners.created.invitationSent')}`, testId }
      }
      if (invitation === 'failed') {
        return {
          kind: 'warning',
          message: `${noticeText.value} ${t('owners.created.invitationFailed')}`,
          testId,
          action: {
            label: t('owners.created.inviteAgain'),
            onClick: () =>
              void router.push({ name: 'agency.owners.detail', params: { id: owner.id } }),
          },
        }
      }
      return { message: noticeText.value, testId }
    },
    () => (notice.value = null),
  )
}
