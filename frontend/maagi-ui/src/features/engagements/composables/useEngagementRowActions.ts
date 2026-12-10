import { useI18n } from 'vue-i18n'
import {
  BuildingOfficeIcon,
  ClockIcon,
  EyeIcon,
  PauseIcon,
  PencilSquareIcon,
  PlayIcon,
  UserIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import type { RowAction } from '../components/RowActionsMenu.vue'
import type { Engagement } from '@/types/engagement'

/** The menu entries valid for an engagement's status (activate also covers "schedule"). */
export function useEngagementRowActions(opts: { withNavigation?: boolean } = {}) {
  const { t } = useI18n()

  function actionsFor(e: Pick<Engagement, 'status'>): RowAction[] {
    const items: RowAction[] = [
      { key: 'view', label: t('engagements.actions.view'), icon: EyeIcon }
    ]
    if (e.status !== 'closed') items.push({ key: 'edit', label: t('engagements.actions.edit'), icon: PencilSquareIcon })
    if (e.status === 'draft' || e.status === 'paused') {
      items.push({ key: 'activate', label: t('engagements.actions.activateOrSchedule'), icon: PlayIcon, tone: 'primary', separatorBefore: true })
    }
    if (e.status === 'scheduled') {
      items.push({ key: 'unschedule', label: t('engagements.actions.unschedule'), icon: ClockIcon, separatorBefore: true })
    }
    if (e.status === 'active') items.push({ key: 'pause', label: t('engagements.actions.pause'), icon: PauseIcon, tone: 'warning', separatorBefore: true })
    if (e.status !== 'closed') items.push({ key: 'close', label: t('engagements.actions.close'), icon: XCircleIcon, tone: 'danger' })
    if (opts.withNavigation) {
      items.push({ key: 'viewProperty', label: t('engagements.actions.viewProperty'), icon: BuildingOfficeIcon, separatorBefore: true })
      items.push({ key: 'viewOwner', label: t('engagements.actions.viewOwner'), icon: UserIcon })
    }
    return items
  }

  const menuLabel = (e: Pick<Engagement, 'reference' | 'id'>) =>
    t('engagements.actions.actionsFor', { reference: e.reference || e.id })

  return { actionsFor, menuLabel }
}
