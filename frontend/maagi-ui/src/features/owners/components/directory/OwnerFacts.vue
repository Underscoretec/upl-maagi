<template>
  <dl class="divide-y divide-gray-100 text-sm" data-testid="quick-view-details">
    <div v-for="row in rows" :key="row.key" class="grid grid-cols-[8rem_minmax(0,1fr)] gap-3 py-2.5">
      <dt class="text-gray-500">{{ row.label }}</dt>
      <dd class="break-words font-medium text-gray-900" :data-testid="`quick-${row.key}`">
        <template v-if="row.lines.length">
          <span v-for="(line, i) in row.lines" :key="i" class="flex items-center gap-1.5">
            <PhoneIcon v-if="row.phoneAt === i" class="h-3.5 w-3.5 flex-none text-gray-500" aria-hidden="true" />
            <span :class="row.phoneAt === i && !row.phone ? 'font-normal text-gray-400' : ''">{{ line }}</span>
          </span>
        </template>
        <span v-else class="font-normal text-gray-500">{{ t('ownerDirectory.quick.notProvided') }}</span>
      </dd>
    </div>
    <div v-for="p in profileRows" :key="p.kind" class="grid grid-cols-[8rem_minmax(0,1fr)] items-center gap-3 py-2.5">
      <dt class="text-gray-500">{{ p.label }}</dt>
      <dd :data-testid="`quick-${p.kind}`"><OwnerProfilePills :owner="owner" :kind="p.kind" /></dd>
    </div>
  </dl>
</template>

<script setup lang="ts">
/** The facts of an owner, the same on the quick view and on the owner page. */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PhoneIcon } from '@heroicons/vue/24/outline'
import { useLegalForms } from '@/composables/useLegalForms'
import { postalAddressFromWire, postalLinesOf } from '@/utils/postalAddress'
import { legalNameOf } from '@/shared/utils/ownerIdentity'
import { withSalutation } from '@/utils/salutation'
import OwnerProfilePills from './OwnerProfilePills.vue'
import { displayPhone, primaryContactOf, type DirectoryOwner } from '../../utils/ownerDirectory'

interface Row {
  key: string
  label: string
  lines: string[]
  /** Index of the line that is a phone number (shown with a phone icon). */
  phoneAt?: number
  phone?: string | null
}

const props = defineProps<{ owner: DirectoryOwner; categoryLabel: (code?: string | null) => string }>()
const { t } = useI18n()
const { labelFor } = useLegalForms()

const profileRows = computed(() => [
  { kind: 'engagements' as const, label: t('ownerDirectory.profile.engagements') },
  { kind: 'tax' as const, label: t('ownerDirectory.table.taxProfile') },
  { kind: 'payout' as const, label: t('ownerDirectory.table.payoutStatus') },
])

const rows = computed<Row[]>(() => {
  const o = props.owner
  const contact = primaryContactOf(o)
  const unavailable = t('ownerDirectory.row.phoneUnavailable')
  const phone = displayPhone(o.phone)
  const address = postalLinesOf(postalAddressFromWire(o.postal_address)?.line).join(', ')
  const count = o.properties_count ?? 0
  const display = (o.display_name ?? '').trim()
  const contactRow: Row =
    contact.kind === 'none'
      ? { key: 'contact', label: t('ownerDirectory.quick.contact'), lines: [t('ownerDirectory.row.noContact'), unavailable], phoneAt: 1, phone: null }
      : {
          key: 'contact',
          label: t('ownerDirectory.quick.contact'),
          lines: [withSalutation(contact.salutation, contact.name, t), contact.phone ?? unavailable],
          phoneAt: 1,
          phone: contact.phone,
        }
  return [
    { key: 'legalName', label: t('ownerDirectory.quick.legalName'), lines: [legalNameOf(o)].filter(Boolean) },
    { key: 'displayName', label: t('ownerDirectory.quick.displayName'), lines: display ? [display] : [] },
    { key: 'category', label: t('ownerDirectory.quick.category'), lines: [props.categoryLabel(o.owner_type)] },
    { key: 'legalForm', label: t('ownerDirectory.quick.legalForm'), lines: o.legal_form ? [labelFor(o.legal_form) || o.legal_form] : [] },
    { key: 'reference', label: t('ownerDirectory.quick.reference'), lines: o.owner_code ? [o.owner_code] : [] },
    { key: 'email', label: t('ownerDirectory.quick.email'), lines: o.email ? [o.email] : [] },
    { key: 'phone', label: t('ownerDirectory.quick.phone'), lines: [phone ?? unavailable], phoneAt: 0, phone },
    contactRow,
    { key: 'address', label: t('ownerDirectory.quick.address'), lines: address ? [address] : [] },
    { key: 'properties', label: t('ownerDirectory.quick.properties'), lines: [t('ownerDirectory.row.propertiesCount', { count }, count)] },
  ]
})
</script>
