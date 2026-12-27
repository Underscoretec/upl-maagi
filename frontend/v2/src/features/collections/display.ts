import type { BadgeVariants } from '@/components/ui/badge'
import { titledName } from '@/features/payouts/display'
import type { CollectionItem } from './types'

type Translate = (key: string, named?: Record<string, unknown>) => string

/** A state's badge (old app's colours: red, blue, grey, purple, green). */
export function clearanceVariant(state: string): BadgeVariants['variant'] {
  switch (state) {
    case 'flagged':
    case 'failed':
    case 'disputed':
      return 'destructive'
    case 'in_transit':
      return 'info'
    case 'allocated':
      return 'violet'
    case 'matched':
      return 'success'
    default:
      return 'muted'
  }
}

/** A state's name; an unknown raw status shows as the API sends it. */
export function clearanceLabel(t: Translate, te: (key: string) => boolean, state: string): string {
  const key = `collections.state.${state}`
  return te(key) ? t(key) : state
}

/** What to do next with a payment in this state. */
export function nextStep(t: Translate, te: (key: string) => boolean, state: string): string {
  const key = `collections.nextStep.${state}`
  return te(key) ? t(key) : t('collections.nextStep.default')
}

/** A channel's name; an unknown one shows as the API sends it, none as a dash. */
export function channelLabel(t: Translate, te: (key: string) => boolean, channel: string): string {
  if (!channel) return '—'
  const key = `collections.channels.${channel}`
  return te(key) ? t(key) : channel
}

/** "Mrs Aminata Koné", or a placeholder when no payer was found. */
export function payerName(
  t: Translate,
  item: Pick<CollectionItem, 'payer_name' | 'payer_salutation'>,
) {
  return titledName(t, item.payer_name, item.payer_salutation) || t('collections.unknownPayer')
}
