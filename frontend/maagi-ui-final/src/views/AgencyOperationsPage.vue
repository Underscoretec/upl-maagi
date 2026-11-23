<script setup lang="ts">
import { ref, onMounted, watch, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter, useRoute, RouterLink } from 'vue-router'
import {
  Users,
  Mail,
  MailCheck,
  MailX,
  X,
  ChevronRight,
  Loader2,
  UserPlus,
  Shield,
  Palette,
  FileText,
  UserCheck,
  Clock,
  ArrowUpRight,
  Building2,
  KeyRound,
} from 'lucide-vue-next'
import teamInvitationApi, { type TeamInvitation } from '@/services/teamInvitationApi'
import { userManagementApi, type BackendUser } from '@/services/userManagementApi'
import { useToast } from '@/composables/useToast'
import { useOnboardingTourStore } from '@/stores/onboardingTour'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { AxiosError } from 'axios'

const { t } = useTranslation()
import PageTitle from '@/components/ui/PageTitle.vue'
import { customConfirm } from '@/utils/confirm'
const router = useRouter()
const route = useRoute()
const toast = useToast()
const { record403Permission } = useRolePermissions()

const activeTab = ref<'team' | 'team-members'>('team')

// Sync tab from route query (e.g. /agency-operations?tab=team) and open invite modal when invite=1
function syncFromRoute() {
  const tab = route.query.tab as string
  if (tab === 'team-members') {
    activeTab.value = 'team-members'
  } else {
    activeTab.value = 'team'
    if (route.query.invite === '1') {
      showInviteModal.value = true
      router.replace({ name: 'agency-operations', query: { tab: 'team' } })
    }
  }
}

function setTabAndUrl(tab: 'team' | 'team-members') {
  activeTab.value = tab
  router.replace({ name: 'agency-operations', query: { tab } })
}

// Team members (user list) state
const teamMembers = ref<BackendUser[]>([])
const totalTeamMembers = ref(0)
const isLoadingTeamMembers = ref(false)
const teamMembersError = ref('')

function displayRole(u: BackendUser): string {
  if (u.primary_role) return u.primary_role
  const r = u.roles
  if (Array.isArray(r) && r.length) return typeof r[0] === 'string' ? r[0] : (r[0] as { name?: string })?.name ?? '—'
  return '—'
}

function getTeamMemberStatusBadgeClass(status: string) {
  const s = (status ?? '').toLowerCase()
  const map: Record<string, string> = {
    active: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    pending: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    inactive: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-900 dark:text-zinc-300',
    suspended: 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300',
  }
  return map[s] ?? 'bg-zinc-100 text-zinc-700 dark:bg-zinc-900 dark:text-zinc-300'
}

/**
 * Roles that belong to OWNERS and RENTERS, not the agency team. These get
 * their own dedicated nav entries (Property Owners, Renter Management) and
 * should not pollute the Team Members list — that list is for agency staff
 * only (managers, finance, property managers, admins).
 */
const NON_TEAM_ROLE_SLUGS = new Set([
  'property_owner', 'owner',
  'tenant', 'renter',
  'vendor', 'service_provider',
])

function isAgencyTeamMember(u: BackendUser): boolean {
  // user_type is the canonical signal when the backend returns it; some
  // older user records only have the role list, so fall back to checking
  // any role slug/name against the non-team set.
  const userType = String((u as { user_type?: string }).user_type ?? '').toLowerCase()
  if (userType && NON_TEAM_ROLE_SLUGS.has(userType)) return false

  const roles = u.roles
  const slugs: string[] = []
  if (Array.isArray(roles)) {
    for (const r of roles) {
      if (typeof r === 'string') slugs.push(r.toLowerCase())
      else {
        const slug = (r as { slug?: string; name?: string }).slug ?? (r as { name?: string }).name
        if (slug) slugs.push(String(slug).toLowerCase())
      }
    }
  }
  if (typeof u.primary_role === 'string') slugs.push(u.primary_role.toLowerCase())
  return !slugs.some((s) => NON_TEAM_ROLE_SLUGS.has(s))
}

async function loadTeamMembers() {
  isLoadingTeamMembers.value = true
  teamMembersError.value = ''
  try {
    const res = await userManagementApi.listUsers({ page_size: 100, limit: 100 })
    // Strip owners/renters/vendors out of the Team Members list — those are
    // surfaced from their own dedicated pages.
    teamMembers.value = (res.users ?? []).filter(isAgencyTeamMember)
    totalTeamMembers.value = teamMembers.value.length
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('users:read')
    teamMembersError.value = e instanceof Error ? e.message : 'Failed to load team members'
    teamMembers.value = []
  } finally {
    isLoadingTeamMembers.value = false
  }
}
// Team Management State
const teamInvitations = ref<TeamInvitation[]>([])
const isLoadingInvitations = ref(false)
const showInviteModal = ref(false)
const inviteEmail = ref('')
// Default to a sensible backend role slug
const inviteRole = ref('agency_manager') // matches unified role system slug
const isInviting = ref(false)
const inviteError = ref('')
const inviteSuccess = ref('')

const stats = ref({
  totalProperties: 0,
  totalOwners: 0,
  activeRenters: 0,
  totalRevenue: 0,
  pendingApprovals: 0,
  teamMembers: 0,
})

// ── Filters ──
const invitationSearch = ref('')
const invitationStatusFilter = ref<string>('all')

const memberSearch = ref('')
const memberRoleFilter = ref<string>('all')
const memberStatusFilter = ref<string>('all')

// Derived unique roles from team members
const availableRoles = computed(() => {
  const roles = new Set<string>()
  teamMembers.value.forEach(u => {
    const r = displayRole(u)
    if (r && r !== '—') roles.add(r)
  })
  return Array.from(roles).sort()
})

// Derived unique statuses from team members
const availableMemberStatuses = computed(() => {
  const statuses = new Set<string>()
  teamMembers.value.forEach(u => {
    if (u.status) statuses.add(u.status)
  })
  return Array.from(statuses).sort()
})

/**
 * Invitations split: the same `/invitations` endpoint stores invites for
 * agency staff, property owners, and renters. The Team tab is for the
 * agency team only — owner/renter invites are surfaced separately on the
 * Property Network cards (with counts) so the operator still sees them.
 *
 * Match the same role slugs we used for the user list filter.
 */
const isAgencyInvite = (inv: TeamInvitation): boolean => {
  const role = (inv.role ?? '').toLowerCase()
  return !NON_TEAM_ROLE_SLUGS.has(role)
}
const isOwnerInvite = (inv: TeamInvitation): boolean => {
  const role = (inv.role ?? '').toLowerCase()
  return role === 'property_owner' || role === 'owner'
}
const isRenterInvite = (inv: TeamInvitation): boolean => {
  const role = (inv.role ?? '').toLowerCase()
  return role === 'tenant' || role === 'renter'
}

// Counts for the Network cards
const ownerInvitationCount = computed(() =>
  teamInvitations.value.filter((inv) => isOwnerInvite(inv) && inv.status === 'pending').length,
)
const renterInvitationCount = computed(() =>
  teamInvitations.value.filter((inv) => isRenterInvite(inv) && inv.status === 'pending').length,
)

// Filtered invitations — agency-only for the Team tab.
const filteredInvitations = computed(() => {
  let list = teamInvitations.value.filter(isAgencyInvite)
  const q = invitationSearch.value.toLowerCase().trim()
  if (q) {
    list = list.filter(inv => inv.email.toLowerCase().includes(q) || inv.role?.toLowerCase().includes(q))
  }
  if (invitationStatusFilter.value !== 'all') {
    list = list.filter(inv => inv.status === invitationStatusFilter.value)
  }
  return list
})

// Filtered team members
const filteredMembers = computed(() => {
  let list = teamMembers.value
  const q = memberSearch.value.toLowerCase().trim()
  if (q) {
    list = list.filter(u =>
      `${u.first_name} ${u.last_name}`.toLowerCase().includes(q) ||
      u.email?.toLowerCase().includes(q)
    )
  }
  if (memberRoleFilter.value !== 'all') {
    list = list.filter(u => displayRole(u) === memberRoleFilter.value)
  }
  if (memberStatusFilter.value !== 'all') {
    list = list.filter(u => u.status === memberStatusFilter.value)
  }
  return list
})

// Watch activeTab to load data when switching tabs
watch(activeTab, async (newTab) => {
  if (newTab === 'team') {
    await loadInvitations()
  }
  if (newTab === 'team-members') {
    await loadTeamMembers()
  }
})

// Sync tab and invite modal from route when query changes
watch([() => route.query.tab, () => route.query.invite], syncFromRoute)

// Derived stats from already-loaded data — scoped to the agency team
// (owner/renter invitations are reflected on the Network cards instead).
const teamStats = computed(() => {
  const agencyInvites = teamInvitations.value.filter(isAgencyInvite)
  const activeMembers = teamMembers.value.filter(u => (u.status ?? '').toLowerCase() === 'active').length
  const pendingInvites = agencyInvites.filter(i => i.status === 'pending').length
  const acceptedInvites = agencyInvites.filter(i => i.status === 'accepted').length
  const uniqueRoles = new Set(teamMembers.value.map(u => displayRole(u)).filter(r => r !== '—'))
  return {
    totalMembers: teamMembers.value.length,
    activeMembers,
    pendingInvites,
    acceptedInvites,
    totalInvitations: agencyInvites.length,
    rolesCount: uniqueRoles.size,
  }
})

onMounted(async () => {
  syncFromRoute()
  // Load both datasets so stats are always available
  await Promise.all([loadInvitations(), loadTeamMembers()])
})

// Load team invitations
const loadInvitations = async () => {
  isLoadingInvitations.value = true
  try {
    const response = await teamInvitationApi.listInvitations({ limit: 50 })
    teamInvitations.value = 'invitations' in response ? response.invitations : []
  } catch (error: unknown) {
    console.error('Failed to load invitations:', error)
    // If endpoint doesn't exist (404), silently return empty list
    // Other errors will be logged but won't break the UI
    if (error instanceof AxiosError && error.response?.status === 404) {
      teamInvitations.value = []
    }
  } finally {
    isLoadingInvitations.value = false
  }
}

// Send team invitation
const sendInvitation = async () => {
  inviteError.value = ''
  inviteSuccess.value = ''

  if (!inviteEmail.value || !inviteEmail.value.includes('@')) {
    inviteError.value = t('features.agencyOperations.invalidEmail', 'Please enter a valid email address')
    return
  }

  isInviting.value = true
  try {
    await teamInvitationApi.createBulkInvitations([
      { email: inviteEmail.value, role: inviteRole.value },
    ])
    const sentMsg = t('features.agencyOperations.invitationSent', 'Invitation sent to {{email}}', { email: inviteEmail.value })
    inviteSuccess.value = sentMsg
    toast.success(sentMsg)
    useOnboardingTourStore().markStepComplete('invite-team')
    inviteEmail.value = ''
    showInviteModal.value = false
    // Reload invitations
    await loadInvitations()
  } catch (error: unknown) {
    const axiosError = error as { response?: { data?: { message?: string }; status?: number } }
    const errorMessage =
      error instanceof Error
        ? error.message
        : axiosError.response?.data?.message || t('renters.errors.sendInvitationFailed', 'Failed to send invitation')
    inviteError.value = errorMessage

    // If endpoint not available, show helpful message
    if (
      error instanceof AxiosError &&
      (axiosError.response?.status === 404 || errorMessage.includes('not yet available'))
    ) {
      inviteError.value = t(
        'features.agencyOperations.featureUnavailable',
        'Team invitation feature is not yet available. Please contact support to enable this feature.'
      )
    }
  } finally {
    isInviting.value = false
  }
}

// Resend invitation
const resendInvitation = async (invitationId: string) => {
  try {
    await teamInvitationApi.resendInvitation(invitationId)
    toast.success(t('features.agencyOperations.invitationResent', 'Invitation resent successfully'))
    await loadInvitations()
  } catch (error: unknown) {
    console.error('Failed to resend invitation:', error)
    const axiosError = error as { response?: { data?: { message?: string } } }
    const errorMessage =
      error instanceof Error
        ? error.message
        : axiosError.response?.data?.message ||
          t('features.agencyOperations.resendFailed', 'Failed to resend invitation')
    toast.error(errorMessage)
  }
}

// Revoke invitation
const revokeInvitation = async (invitationId: string) => {
  const confirmed = await customConfirm(
    t('features.agencyOperations.revokeConfirm', 'Are you sure you want to revoke this invitation?'),
    {
      title: t('features.agencyOperations.revokeTitle', 'Revoke Invitation'),
      type: 'warning',
      confirmText: t('common.buttons.revoke', 'Revoke'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )
  if (!confirmed) return

  try {
    await teamInvitationApi.revokeInvitation(invitationId)
    toast.success(t('features.agencyOperations.invitationRevoked', 'Invitation revoked successfully'))
    await loadInvitations()
  } catch (error: unknown) {
    console.error('Failed to revoke invitation:', error)
    const axiosError = error as { response?: { data?: { message?: string } } }
    const errorMessage =
      error instanceof Error
        ? error.message
        : axiosError.response?.data?.message ||
          t('features.agencyOperations.revokeFailed', 'Failed to revoke invitation')
    toast.error(errorMessage)
  }
}

// Get status badge class
const getStatusBadgeClass = (status: string) => {
  const statusMap: Record<string, string> = {
    pending: 'bg-yellow-50 text-yellow-700 border-yellow-200',
    accepted: 'bg-primary/10 text-primary border-primary/20',
    revoked: 'bg-destructive/10 text-destructive border-destructive/20',
    expired: 'bg-muted text-muted-foreground border-border',
  }
  return statusMap[status] || 'bg-muted text-muted-foreground border-border'
}

// Format date (numeric for language neutrality)
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <!-- Header -->
    <PageTitle
      :title="t('features.navigation.agencyOperations')"
      :description="t('features.agencyOperations.description')"
      size="md"
    />

    <!-- Summary Stats -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
      <div class="bg-card border border-slate-200/60 rounded-xl p-5">
        <div class="flex items-center justify-between mb-3">
          <span class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('features.agencyOperations.stats.totalTeam', 'Team Size') }}</span>
          <div class="w-8 h-8 bg-slate-100 rounded-lg flex items-center justify-center">
            <Users class="w-4 h-4 text-slate-600" />
          </div>
        </div>
        <div class="text-2xl font-bold text-foreground">{{ String(teamStats.totalMembers).padStart(2, '0') }}</div>
        <p class="text-xs text-slate-400 mt-1">{{ t('features.agencyOperations.stats.activeCount', '{count} active', { count: teamStats.activeMembers }) }}</p>
      </div>

      <div class="bg-card border border-slate-200/60 rounded-xl p-5">
        <div class="flex items-center justify-between mb-3">
          <span class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('features.agencyOperations.stats.pendingInvites', 'Pending') }}</span>
          <div class="w-8 h-8 bg-amber-50 rounded-lg flex items-center justify-center">
            <Clock class="w-4 h-4 text-amber-600" />
          </div>
        </div>
        <div class="text-2xl font-bold text-foreground">{{ String(teamStats.pendingInvites).padStart(2, '0') }}</div>
        <p class="text-xs text-slate-400 mt-1">{{ t('features.agencyOperations.stats.awaitingResponse', 'Awaiting response') }}</p>
      </div>

      <div class="bg-card border border-slate-200/60 rounded-xl p-5">
        <div class="flex items-center justify-between mb-3">
          <span class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('features.agencyOperations.stats.invitations', 'Invitations') }}</span>
          <div class="w-8 h-8 bg-primary-50 rounded-lg flex items-center justify-center">
            <MailCheck class="w-4 h-4 text-primary" />
          </div>
        </div>
        <div class="text-2xl font-bold text-foreground">{{ String(teamStats.totalInvitations).padStart(2, '0') }}</div>
        <p class="text-xs text-slate-400 mt-1">{{ t('features.agencyOperations.stats.acceptedCount', '{count} accepted', { count: teamStats.acceptedInvites }) }}</p>
      </div>

      <div class="bg-card border border-slate-200/60 rounded-xl p-5">
        <div class="flex items-center justify-between mb-3">
          <span class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('features.agencyOperations.stats.roles', 'Roles') }}</span>
          <div class="w-8 h-8 bg-indigo-50 rounded-lg flex items-center justify-center">
            <Shield class="w-4 h-4 text-indigo-600" />
          </div>
        </div>
        <div class="text-2xl font-bold text-foreground">{{ String(teamStats.rolesCount).padStart(2, '0') }}</div>
        <p class="text-xs text-slate-400 mt-1">{{ t('features.agencyOperations.stats.uniqueRoles', 'Unique roles assigned') }}</p>
      </div>
    </div>

    <!-- Quick Actions -->
    <div class="mb-8">
      <h3 class="text-xs font-bold text-slate-400 uppercase tracking-widest mb-3">{{ t('features.agencyOperations.quickActions.title', 'Quick Actions') }}</h3>
      <div class="grid grid-cols-2 md:grid-cols-4 gap-3">
        <button
          @click="showInviteModal = true"
          class="group flex items-center gap-3 p-4 bg-card border border-slate-200/60 rounded-xl hover:border-primary/30 hover:shadow-sm transition-all text-left"
        >
          <div class="w-9 h-9 bg-primary/10 rounded-lg flex items-center justify-center group-hover:scale-110 transition-transform">
            <UserPlus class="w-4 h-4 text-primary" />
          </div>
          <div class="min-w-0">
            <p class="text-sm font-semibold text-foreground truncate">{{ t('features.agencyOperations.quickActions.inviteMember', 'Invite Member') }}</p>
            <p class="text-[11px] text-slate-400">{{ t('features.agencyOperations.quickActions.inviteDesc', 'Send an invitation') }}</p>
          </div>
        </button>

        <RouterLink
          to="/roles"
          class="group flex items-center gap-3 p-4 bg-card border border-slate-200/60 rounded-xl hover:border-indigo-300 hover:shadow-sm transition-all text-left"
        >
          <div class="w-9 h-9 bg-indigo-50 rounded-lg flex items-center justify-center group-hover:scale-110 transition-transform">
            <Shield class="w-4 h-4 text-indigo-600" />
          </div>
          <div class="min-w-0 flex-1">
            <p class="text-sm font-semibold text-foreground truncate">{{ t('features.agencyOperations.quickActions.manageRoles', 'Manage Roles') }}</p>
            <p class="text-[11px] text-slate-400">{{ t('features.agencyOperations.quickActions.rolesDesc', 'Permissions & access') }}</p>
          </div>
          <ArrowUpRight class="w-3.5 h-3.5 text-slate-300 shrink-0" />
        </RouterLink>

        <RouterLink
          to="/settings/brand"
          class="group flex items-center gap-3 p-4 bg-card border border-slate-200/60 rounded-xl hover:border-purple-300 hover:shadow-sm transition-all text-left"
        >
          <div class="w-9 h-9 bg-purple-50 rounded-lg flex items-center justify-center group-hover:scale-110 transition-transform">
            <Palette class="w-4 h-4 text-purple-600" />
          </div>
          <div class="min-w-0 flex-1">
            <p class="text-sm font-semibold text-foreground truncate">{{ t('features.agencyOperations.quickActions.brandSettings', 'Brand Settings') }}</p>
            <p class="text-[11px] text-slate-400">{{ t('features.agencyOperations.quickActions.brandDesc', 'Logo & templates') }}</p>
          </div>
          <ArrowUpRight class="w-3.5 h-3.5 text-slate-300 shrink-0" />
        </RouterLink>

        <RouterLink
          to="/documents"
          class="group flex items-center gap-3 p-4 bg-card border border-slate-200/60 rounded-xl hover:border-sky-300 hover:shadow-sm transition-all text-left"
        >
          <div class="w-9 h-9 bg-sky-50 rounded-lg flex items-center justify-center group-hover:scale-110 transition-transform">
            <FileText class="w-4 h-4 text-sky-600" />
          </div>
          <div class="min-w-0 flex-1">
            <p class="text-sm font-semibold text-foreground truncate">{{ t('features.agencyOperations.quickActions.documents', 'Documents') }}</p>
            <p class="text-[11px] text-slate-400">{{ t('features.agencyOperations.quickActions.documentsDesc', 'Templates & files') }}</p>
          </div>
          <ArrowUpRight class="w-3.5 h-3.5 text-slate-300 shrink-0" />
        </RouterLink>
      </div>
    </div>

    <!-- Property Network: owners & renters live in their own pages, not in
         the Team Members list. Surface them here with quick links so the
         agency operator has a single launchpad. -->
    <div class="mb-8">
      <h3 class="text-xs font-bold text-slate-400 uppercase tracking-widest mb-1">
        {{ t('features.agencyOperations.network.title', 'Property Network') }}
      </h3>
      <p class="text-xs text-slate-400 mb-3">
        {{ t('features.agencyOperations.network.subtitle', 'Owners and renters are managed separately from your agency team.') }}
      </p>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
        <RouterLink
          to="/property-owners"
          class="group flex items-center gap-3 p-4 bg-card border border-slate-200/60 rounded-xl hover:border-emerald-300 hover:shadow-sm transition-all text-left"
        >
          <div class="w-10 h-10 bg-emerald-50 rounded-lg flex items-center justify-center group-hover:scale-110 transition-transform">
            <Building2 class="w-5 h-5 text-emerald-600" />
          </div>
          <div class="min-w-0 flex-1">
            <p class="text-sm font-semibold text-foreground">{{ t('features.agencyOperations.network.owners', 'Property Owners') }}</p>
            <p class="text-[11px] text-slate-400">{{ t('features.agencyOperations.network.ownersDesc', 'Onboard and manage owners who entrust their properties to your agency.') }}</p>
            <p
              v-if="ownerInvitationCount > 0"
              class="text-[10px] font-bold text-amber-600 uppercase tracking-wider mt-1"
            >
              {{ ownerInvitationCount }} {{ t('features.agencyOperations.network.pendingInvites', 'pending invites') }}
            </p>
          </div>
          <ArrowUpRight class="w-3.5 h-3.5 text-slate-300 shrink-0" />
        </RouterLink>

        <RouterLink
          to="/renter-management"
          class="group flex items-center gap-3 p-4 bg-card border border-slate-200/60 rounded-xl hover:border-sky-300 hover:shadow-sm transition-all text-left"
        >
          <div class="w-10 h-10 bg-sky-50 rounded-lg flex items-center justify-center group-hover:scale-110 transition-transform">
            <KeyRound class="w-5 h-5 text-sky-600" />
          </div>
          <div class="min-w-0 flex-1">
            <p class="text-sm font-semibold text-foreground">{{ t('features.agencyOperations.network.renters', 'Renters') }}</p>
            <p class="text-[11px] text-slate-400">{{ t('features.agencyOperations.network.rentersDesc', 'Onboard and manage tenants across your portfolio.') }}</p>
            <p
              v-if="renterInvitationCount > 0"
              class="text-[10px] font-bold text-amber-600 uppercase tracking-wider mt-1"
            >
              {{ renterInvitationCount }} {{ t('features.agencyOperations.network.pendingInvites', 'pending invites') }}
            </p>
          </div>
          <ArrowUpRight class="w-3.5 h-3.5 text-slate-300 shrink-0" />
        </RouterLink>
      </div>
    </div>

    <!-- Tabs: Team, Team members -->
    <div class="border-b border-border mb-6">
      <nav class="flex gap-2 sm:gap-4" :aria-label="$t('common.tabs')">
        <button
          @click="setTabAndUrl('team')"
          :class="[
            'flex items-center justify-center gap-2 py-2 px-4 text-sm font-medium rounded-t-md transition-colors',
            activeTab === 'team'
              ? 'text-primary border-b-2 border-primary'
              : 'text-muted-foreground hover:text-foreground',
          ]"
        >
          <Mail class="w-4 h-4" />
          <span>{{ t('features.agencyOperations.tabs.team') }}</span>
        </button>
        <button
          @click="setTabAndUrl('team-members')"
          :class="[
            'flex items-center justify-center gap-2 py-2 px-4 text-sm font-medium rounded-t-md transition-colors',
            activeTab === 'team-members'
              ? 'text-primary border-b-2 border-primary'
              : 'text-muted-foreground hover:text-foreground',
          ]"
        >
          <Users class="w-4 h-4" />
          <span>{{ t('features.agencyOperations.tabs.teamMembers') }}</span>
        </button>
      </nav>
    </div>

    <!-- Team Tab (invitations) -->
    <div v-if="activeTab === 'team'" class="mt-6 space-y-6">
      <div class="bg-card border border-zinc-200/60 rounded-lg">
        <div class="px-6 pt-6">
          <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3">
            <div>
              <div class="text-lg font-semibold text-foreground">{{ t('features.agencyOperations.team.title') }}</div>
              <p class="text-sm text-muted-foreground">{{ t('features.agencyOperations.team.subtitle') }}</p>
            </div>
            <button
              data-tour="invite-team"
              @click="showInviteModal = true"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium bg-primary text-white hover:bg-primary/90 transition-colors shrink-0"
            >
              <Mail class="w-4 h-4" />
              {{ t('features.agencyOperations.team.inviteButton') }}
            </button>
          </div>

          <!-- Search & Filter -->
          <div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 mt-4">
            <div class="relative flex-1">
              <input
                v-model="invitationSearch"
                type="text"
                :placeholder="t('features.agencyOperations.filters.searchInvitations', 'Search by email or role...')"
                class="w-full pl-4 pr-3 py-2 text-sm border border-zinc-200/60 rounded-lg bg-background text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
              />
            </div>
            <select
              v-model="invitationStatusFilter"
              class="px-3 py-2 text-sm border border-zinc-200/60 rounded-lg bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary sm:w-[160px]"
            >
              <option value="all">{{ t('features.agencyOperations.filters.allStatuses', 'All statuses') }}</option>
              <option value="pending">{{ t('features.agencyOperations.filters.pending', 'Pending') }}</option>
              <option value="accepted">{{ t('features.agencyOperations.filters.accepted', 'Accepted') }}</option>
              <option value="revoked">{{ t('features.agencyOperations.filters.revoked', 'Revoked') }}</option>
              <option value="expired">{{ t('features.agencyOperations.filters.expired', 'Expired') }}</option>
            </select>
          </div>
        </div>
        <div class="px-6 pb-6 pt-4">
          <!-- Loading State -->
          <div v-if="isLoadingInvitations" class="flex items-center justify-center py-12">
            <div
              class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary"
            ></div>
          </div>

          <!-- Empty State -->
          <div v-else-if="teamInvitations.length === 0" class="text-center py-12">
            <Users class="w-12 h-12 text-muted-foreground mx-auto mb-4" />
            <h3 class="text-lg font-medium text-foreground mb-2">{{ t('features.agencyOperations.team.emptyState.title') }}</h3>
            <p class="text-sm text-muted-foreground mb-6">
              {{ t('features.agencyOperations.team.emptyState.description') }}
            </p>
          </div>

          <!-- No filter results -->
          <div v-else-if="filteredInvitations.length === 0" class="text-center py-12">
            <Search class="w-10 h-10 text-muted-foreground mx-auto mb-3" />
            <p class="text-sm text-muted-foreground">{{ t('features.agencyOperations.filters.noResults', 'No invitations match your filters.') }}</p>
          </div>

          <!-- Invitations List -->
          <div v-else class="space-y-3">
            <div
              v-for="invitation in filteredInvitations"
              :key="invitation.id"
              class="flex items-center justify-between p-4 rounded-lg border border-zinc-200/60 hover:bg-muted/30 transition-colors"
            >
              <div class="flex items-center gap-4 flex-1">
                <div class="flex-1">
                  <p class="text-sm font-medium text-foreground">{{ invitation.email }}</p>
                  <p class="text-xs text-muted-foreground mt-1">
                    {{ t('features.agencyOperations.team.invitation.role') }}: {{ t(`features.agencyOperations.team.roles.${invitation.role}`, invitation.role) }} • {{ t('features.agencyOperations.team.invitation.created') }} {{ formatDate(invitation.created_at) }}
                  </p>
                </div>
                <span
                  :class="[
                    'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border',
                    getStatusBadgeClass(invitation.status),
                  ]"
                >
                  {{ t(`features.agencyOperations.team.invitation.status.${invitation.status}`, invitation.status) }}
                </span>
              </div>

              <div class="flex items-center gap-2">
                <button
                  v-if="invitation.status === 'pending'"
                  @click="resendInvitation(invitation.id)"
                  class="p-2 text-muted-foreground hover:text-foreground hover:bg-accent rounded-md transition-colors"
                  :title="t('features.agencyOperations.team.actions.resend')"
                >
                  <MailCheck class="w-4 h-4" />
                </button>
                <button
                  v-if="invitation.status === 'pending'"
                  @click="revokeInvitation(invitation.id)"
                  class="p-2 text-destructive/70 hover:text-destructive hover:bg-destructive/10 rounded-md transition-colors"
                  :title="t('features.agencyOperations.team.actions.revoke')"
                >
                  <MailX class="w-4 h-4" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Invite Modal -->
      <div
        v-if="showInviteModal"
        class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50"
      >
        <div class="bg-card border border-zinc-200/60 rounded-lg p-6 max-w-md w-full mx-4">
          <div class="flex items-center justify-between mb-4">
            <h2 class="text-lg font-semibold text-foreground">{{ t('features.agencyOperations.team.modal.title') }}</h2>
            <button
              @click="showInviteModal = false"
              class="p-2 text-muted-foreground hover:text-foreground hover:bg-accent rounded-md transition-colors"
            >
              <X class="w-4 h-4" />
            </button>
          </div>

          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-foreground mb-2">{{ t('features.agencyOperations.team.modal.emailLabel') }}</label>
              <input
                v-model="inviteEmail"
                type="email"
                :placeholder="t('features.agencyOperations.team.modal.emailPlaceholder')"
                class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-foreground mb-2">{{ t('features.agencyOperations.team.modal.roleLabel') }}</label>
              <select
                v-model="inviteRole"
                class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
              >
                <option value="agency_admin">
                  {{ t('features.agencyOperations.team.roles.agencyAdmin', 'Agency Administrator') }}
                </option>
                <option value="agency_manager">
                  {{ t('features.agencyOperations.team.roles.agencyManager', 'Agency Manager') }}
                </option>
                <option value="property_manager">
                  {{ t('features.agencyOperations.team.roles.propertyManager', 'Property Manager') }}
                </option>
                <option value="finance_manager">
                  {{ t('features.agencyOperations.team.roles.financeManager', 'Finance Manager') }}
                </option>
              </select>
            </div>

            <div v-if="inviteError" class="text-sm text-destructive">{{ inviteError }}</div>
            <div v-if="inviteSuccess" class="text-sm text-primary">{{ inviteSuccess }}</div>

            <div class="flex gap-3 justify-end">
              <button
                @click="showInviteModal = false"
                class="px-4 py-2 text-sm font-medium rounded-md border border-zinc-200/60 hover:bg-accent transition-colors"
              >
                {{ t('common.buttons.cancel') }}
              </button>
              <button
                @click="sendInvitation"
                class="px-4 py-2 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50"
                :disabled="isInviting"
              >
                {{ isInviting ? t('features.agencyOperations.team.modal.sending') : t('features.agencyOperations.team.modal.sendButton') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Team members tab (user list) -->
    <div v-if="activeTab === 'team-members'" class="mt-6 space-y-6">
      <div class="bg-card border border-zinc-200/60 rounded-lg">
        <div class="px-6 pt-6">
          <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3">
            <div>
              <div class="text-lg font-semibold text-foreground">{{ t('features.agencyOperations.tabs.teamMembers') }}</div>
              <p class="text-sm text-muted-foreground">{{ t('features.agencyOperations.team.subtitle') }}</p>
            </div>
            <button
              @click="router.push({ name: 'agency-operations', query: { tab: 'team', invite: '1' } })"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium bg-primary text-white hover:bg-primary/90 transition-colors shrink-0"
            >
              <Mail class="w-4 h-4" />
              {{ t('features.agencyOperations.team.inviteButton') }}
            </button>
          </div>

          <!-- Search & Filters -->
          <div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 mt-4">
            <div class="relative flex-1">
              <input
                v-model="memberSearch"
                type="text"
                :placeholder="t('features.agencyOperations.filters.searchMembers', 'Search by name or email...')"
                class="w-full pl-4 pr-3 py-2 text-sm border border-zinc-200/60 rounded-lg bg-background text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
              />
            </div>
            <select
              v-model="memberRoleFilter"
              class="px-3 py-2 text-sm border border-zinc-200/60 rounded-lg bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary sm:w-[160px]"
            >
              <option value="all">{{ t('features.agencyOperations.filters.allRoles', 'All roles') }}</option>
              <option v-for="role in availableRoles" :key="role" :value="role">{{ t(`features.agencyOperations.team.roles.${role}`, role) }}</option>
            </select>
            <select
              v-model="memberStatusFilter"
              class="px-3 py-2 text-sm border border-zinc-200/60 rounded-lg bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary sm:w-[160px]"
            >
              <option value="all">{{ t('features.agencyOperations.filters.allStatuses', 'All statuses') }}</option>
              <option v-for="s in availableMemberStatuses" :key="s" :value="s">{{ s }}</option>
            </select>
          </div>
        </div>
        <div class="px-6 pb-6 pt-4">
          <div v-if="isLoadingTeamMembers" class="flex items-center justify-center py-12">
            <Loader2 class="w-8 h-8 animate-spin text-muted-foreground" />
          </div>
          <div v-else-if="teamMembersError" class="p-4 bg-red-50 dark:bg-red-900/20 text-red-700 dark:text-red-300 rounded-lg border border-red-100 dark:border-red-800">
            {{ teamMembersError }}
          </div>
          <div
            v-else-if="teamMembers.length === 0"
            class="text-center py-12"
          >
            <Users class="w-12 h-12 text-muted-foreground mx-auto mb-4" />
            <h3 class="text-lg font-medium text-foreground mb-2">{{ t('features.agencyOperations.team.emptyState.title') }}</h3>
            <p class="text-sm text-muted-foreground mb-6">{{ t('features.agencyOperations.team.emptyState.description') }}</p>
            <button
              @click="router.push({ name: 'agency-operations', query: { tab: 'team', invite: '1' } })"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium bg-primary text-white hover:bg-primary/90"
            >
              <Mail class="w-4 h-4" />
              {{ t('features.agencyOperations.team.inviteButton') }}
            </button>
          </div>
          <!-- No filter results -->
          <div v-else-if="filteredMembers.length === 0" class="text-center py-12">
            <Search class="w-10 h-10 text-muted-foreground mx-auto mb-3" />
            <p class="text-sm text-muted-foreground">{{ t('features.agencyOperations.filters.noMemberResults', 'No team members match your filters.') }}</p>
          </div>
          <ul v-else class="divide-y divide-zinc-200/60">
            <li
              v-for="u in filteredMembers"
              :key="u.id"
              class="flex items-center gap-4 px-4 py-4 hover:bg-muted/30 transition-colors cursor-pointer"
              @click="router.push({ name: 'users-detail', params: { id: u.id } })"
            >
              <div class="flex-1 min-w-0">
                <p class="font-medium text-foreground">{{ u.first_name }} {{ u.last_name }}</p>
                <p class="text-sm text-muted-foreground truncate">{{ u.email }}</p>
              </div>
              <span class="text-sm text-muted-foreground truncate max-w-[140px]">{{ displayRole(u) }}</span>
              <span
                :class="['inline-flex px-2.5 py-1 text-xs font-medium rounded-md border shrink-0', getTeamMemberStatusBadgeClass(u.status ?? '')]"
              >
                {{ u.status ?? '—' }}
              </span>
              <ChevronRight class="w-5 h-5 text-muted-foreground shrink-0" aria-hidden />
            </li>
          </ul>
        </div>
      </div>
    </div>
  </div>
</template>
