/**
 * Icon Utility
 *
 * This utility helps you find and use icons from multiple libraries:
 * - Lucide (default): Modern, consistent icon set
 * - Heroicons: Popular icon set with outline and solid variants
 * - Iconify: Access to 200,000+ icons from various icon sets
 *
 * Usage:
 * 1. For Lucide icons (default):
 *    import { Wallet } from 'lucide-vue-next'
 *    <Wallet class="w-5 h-5" />
 *
 * 2. For Heroicons:
 *    import { WalletIcon } from '@heroicons/vue/24/outline'
 *    <WalletIcon class="w-5 h-5" />
 *
 * 3. For Iconify (best for finding specific icons):
 *    import Icon from '@/components/ui/Icon.vue'
 *    <Icon name="mdi:wallet" library="iconify" :size="20" />
 *    <Icon name="heroicons:wallet" library="iconify" :size="20" />
 *    <Icon name="lucide:wallet" library="iconify" :size="20" />
 *
 * Iconify Icon Sets:
 * - lucide: Lucide icons
 * - heroicons: Heroicons (outline and solid)
 * - mdi: Material Design Icons (7000+ icons)
 * - carbon: IBM Carbon Design System
 * - tabler: Tabler Icons
 * - remix: Remix Icon
 * - And many more at https://icon-sets.iconify.design/
 */

export type IconLibrary = 'lucide' | 'heroicons' | 'iconify'

/**
 * Icon suggestions by category
 * Use this to find the best icon for your use case
 */
export const iconSuggestions = {
  // Financial/Money
  money: {
    lucide: 'Wallet',
    heroicons: 'WalletIcon',
    iconify: 'lucide:wallet',
    alternatives: ['mdi:wallet', 'heroicons:banknotes', 'carbon:money'],
  },
  revenue: {
    lucide: 'TrendingUp',
    heroicons: 'ChartBarIcon',
    iconify: 'lucide:trending-up',
    alternatives: ['mdi:chart-line', 'heroicons:arrow-trending-up'],
  },
  invoice: {
    lucide: 'Receipt',
    heroicons: 'DocumentTextIcon',
    iconify: 'lucide:receipt',
    alternatives: ['mdi:receipt', 'heroicons:document-text'],
  },
  payment: {
    lucide: 'CreditCard',
    heroicons: 'CreditCardIcon',
    iconify: 'lucide:credit-card',
    alternatives: ['mdi:credit-card', 'heroicons:credit-card'],
  },
  lease: {
    lucide: 'FileSignature',
    heroicons: 'DocumentTextIcon',
    iconify: 'lucide:file-signature',
    alternatives: ['mdi:file-sign', 'heroicons:document-duplicate'],
  },

  // Actions
  add: {
    lucide: 'Plus',
    heroicons: 'PlusIcon',
    iconify: 'lucide:plus',
    alternatives: ['mdi:plus', 'heroicons:plus'],
  },
  edit: {
    lucide: 'Edit',
    heroicons: 'PencilIcon',
    iconify: 'lucide:edit',
    alternatives: ['mdi:pencil', 'heroicons:pencil'],
  },
  delete: {
    lucide: 'Trash2',
    heroicons: 'TrashIcon',
    iconify: 'lucide:trash-2',
    alternatives: ['mdi:delete', 'heroicons:trash'],
  },
  view: {
    lucide: 'Eye',
    heroicons: 'EyeIcon',
    iconify: 'lucide:eye',
    alternatives: ['mdi:eye', 'heroicons:eye'],
  },

  // Status
  success: {
    lucide: 'CheckCircle',
    heroicons: 'CheckCircleIcon',
    iconify: 'lucide:check-circle',
    alternatives: ['mdi:check-circle', 'heroicons:check-circle'],
  },
  error: {
    lucide: 'XCircle',
    heroicons: 'XCircleIcon',
    iconify: 'lucide:x-circle',
    alternatives: ['mdi:close-circle', 'heroicons:x-circle'],
  },
  warning: {
    lucide: 'AlertTriangle',
    heroicons: 'ExclamationTriangleIcon',
    iconify: 'lucide:alert-triangle',
    alternatives: ['mdi:alert', 'heroicons:exclamation-triangle'],
  },
  info: {
    lucide: 'Info',
    heroicons: 'InformationCircleIcon',
    iconify: 'lucide:info',
    alternatives: ['mdi:information', 'heroicons:information-circle'],
  },

  // Navigation
  home: {
    lucide: 'Home',
    heroicons: 'HomeIcon',
    iconify: 'lucide:home',
    alternatives: ['mdi:home', 'heroicons:home'],
  },
  back: {
    lucide: 'ArrowLeft',
    heroicons: 'ArrowLeftIcon',
    iconify: 'lucide:arrow-left',
    alternatives: ['mdi:arrow-left', 'heroicons:arrow-left'],
  },
  next: {
    lucide: 'ArrowRight',
    heroicons: 'ArrowRightIcon',
    iconify: 'lucide:arrow-right',
    alternatives: ['mdi:arrow-right', 'heroicons:arrow-right'],
  },

  // People
  user: {
    lucide: 'User',
    heroicons: 'UserIcon',
    iconify: 'lucide:user',
    alternatives: ['mdi:account', 'heroicons:user'],
  },
  users: {
    lucide: 'Users',
    heroicons: 'UsersIcon',
    iconify: 'lucide:users',
    alternatives: ['mdi:account-group', 'heroicons:users'],
  },
  /** Property owners = people who own buildings (use account-tie / business person, not building) */
  propertyOwners: {
    lucide: 'Building2',
    heroicons: 'BuildingOfficeIcon',
    iconify: 'mdi:account-tie',
    alternatives: ['mdi:account-tie-hat', 'carbon:user-identification', 'tabler:user-star', 'mdi:domain'],
  },
  /** Groups of people (e.g. owner groups) */
  usersGroup: {
    lucide: 'UsersRound',
    heroicons: 'UsersIcon',
    iconify: 'mdi:account-group',
    alternatives: ['tabler:users-group', 'carbon:group', 'remix:group-line'],
  },
  /** Prospects / leads = searching for people */
  prospectSearch: {
    lucide: 'UserSearch',
    heroicons: 'MagnifyingGlassIcon',
    iconify: 'mdi:account-search',
    alternatives: ['tabler:user-search', 'carbon:user-search'],
  },

  // Properties
  building: {
    lucide: 'Building2',
    heroicons: 'BuildingOfficeIcon',
    iconify: 'lucide:building-2',
    alternatives: ['mdi:office-building', 'heroicons:building-office'],
  },
  property: {
    lucide: 'Home',
    heroicons: 'HomeIcon',
    iconify: 'lucide:home',
    alternatives: ['mdi:home-variant', 'heroicons:home'],
  },

  // Documents & files
  documents: {
    lucide: 'FolderOpen',
    heroicons: 'FolderIcon',
    iconify: 'mdi:folder-open',
    alternatives: ['carbon:folder-open', 'tabler:folder-open', 'remix:folder-open-line'],
  },
  documentTemplates: {
    lucide: 'FileStack',
    heroicons: 'DocumentDuplicateIcon',
    iconify: 'mdi:file-document-multiple',
    alternatives: ['carbon:document-multiple', 'tabler:files', 'remix:file-list-3-line'],
  },

  // Maintenance
  maintenance: {
    lucide: 'Wrench',
    heroicons: 'WrenchScrewdriverIcon',
    iconify: 'mdi:wrench',
    alternatives: ['carbon:tool', 'tabler:tool', 'heroicons:wrench-screwdriver'],
  },
  tools: {
    lucide: 'Settings',
    heroicons: 'Cog6ToothIcon',
    iconify: 'lucide:settings',
    alternatives: ['mdi:cog', 'heroicons:cog-6-tooth'],
  },
}

/**
 * Get icon suggestion for a category
 */
export function getIconSuggestion(
  category: keyof typeof iconSuggestions,
  library: IconLibrary = 'lucide',
): string {
  const suggestion = iconSuggestions[category]
  if (!suggestion) return ''

  switch (library) {
    case 'lucide':
      return suggestion.lucide
    case 'heroicons':
      return suggestion.heroicons
    case 'iconify':
      return suggestion.iconify
    default:
      return suggestion.lucide
  }
}

