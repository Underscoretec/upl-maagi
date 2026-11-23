<script setup lang="ts">
import { ref, onMounted, computed, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useAuthStore } from '@/stores/auth'
import { roleService } from '@/services/roleService'
import teamInvitationApi from '@/services/teamInvitationApi'
import { useToast } from '@/composables/useToast'
import {
  Users,
  Plus,
  Trash2,
  ArrowRight,
  ArrowLeft,
  Loader2,
  Mail,
  AlertCircle,
  ChevronDown,
  Check,
} from 'lucide-vue-next'

const router = useRouter()
const { t } = useTranslation()
const authStore = useAuthStore()
const toast = useToast()

const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  if (typeof result === 'object' && result !== null) return fallback
  return (result as string) || fallback
}

interface InviteRow {
  email: string
  role: string
}

interface RoleOption {
  value: string
  slug: string
  name: string
}

// Role description fallbacks keyed by slug
const roleDescFallbacks: Record<string, string> = {
  agency_manager: 'Full access to manage operations',
  property_manager: 'Manage properties and tenants',
  finance_manager: 'Payments, invoices, and reports',
  leasing_agent: 'Handle leases and prospects',
  maintenance_coordinator: 'Maintenance requests and work orders',
  accountant: 'Financial records and statements',
  office_manager: 'Office operations and admin',
  team_leader: 'Lead and coordinate team',
  senior_property_agent: 'Senior property operations',
  property_agent: 'Property viewings and listings',
}

// Reactive getters — called at render time so they respond to language changes
const getRoleLabel = (role: RoleOption): string => {
  return getLabel(`common.roles.${role.slug}`, role.name)
}

const getRoleDescription = (slug: string): string => {
  const fallback = roleDescFallbacks[slug]
  if (!fallback) return ''
  return getLabel(`onboarding.setup.roleDesc.${slug}`, fallback)
}

const invites = ref<InviteRow[]>([{ email: '', role: '' }])
const roles = ref<RoleOption[]>([])
const isLoadingRoles = ref(true)
const isSending = ref(false)
const sendResults = ref<{ successful: number; failed: number } | null>(null)

// Custom dropdown state per row
const openDropdownIndex = ref<number | null>(null)

const toggleDropdown = (index: number) => {
  openDropdownIndex.value = openDropdownIndex.value === index ? null : index
}

const selectRole = (index: number, roleValue: string) => {
  invites.value[index]!.role = roleValue
  openDropdownIndex.value = null
}

const getSelectedRoleLabel = (roleValue: string): string => {
  const role = roles.value.find((r) => r.value === roleValue)
  return role ? getRoleLabel(role) : ''
}

// Close dropdown on outside click
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (!target.closest('.role-dropdown')) {
    openDropdownIndex.value = null
  }
}

onMounted(async () => {
  document.addEventListener('click', handleClickOutside)
  try {
    const allRoles = await roleService.listRoles({ category: 'agency' })
    // Exclude agency_admin/agency_administrator — that's the user creating the org
    roles.value = allRoles
      .filter((r) => {
        const slug = (r.slug || '').toLowerCase()
        return slug !== 'agency_administrator' && slug !== 'agency_admin'
      })
      .map((r) => {
        const slug = r.slug || ''
        return {
          value: slug || r.id,
          slug,
          name: r.name,
        }
      })
  } catch {
    roles.value = [
      { value: 'agency_manager', slug: 'agency_manager', name: 'Agency Manager' },
      { value: 'property_manager', slug: 'property_manager', name: 'Property Manager' },
      { value: 'finance_manager', slug: 'finance_manager', name: 'Finance Manager' },
    ]
  } finally {
    isLoadingRoles.value = false
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})

const addRow = () => {
  invites.value.push({ email: '', role: '' })
}

const removeRow = (index: number) => {
  if (invites.value.length > 1) {
    invites.value.splice(index, 1)
  }
}

const validInvites = computed(() =>
  invites.value.filter((inv) => inv.email.trim() && inv.role),
)

const canSend = computed(() => validInvites.value.length > 0 && !isSending.value)

const handleSendInvites = async () => {
  if (!canSend.value) return
  try {
    isSending.value = true
    const payload = validInvites.value.map((inv) => ({
      email: inv.email.trim(),
      role: inv.role,
    }))
    const result = await teamInvitationApi.createBulkInvitations(payload)
    sendResults.value = {
      successful: result.summary.successful,
      failed: result.summary.failed,
    }
    if (result.summary.successful > 0) {
      toast.success({
        key: 'toasts.onboarding.invitesSent',
        fallback: `${result.summary.successful} invitation(s) sent successfully.`,
      })
    }
    if (result.summary.failed > 0) {
      toast.error({
        key: 'toasts.onboarding.invitesFailed',
        fallback: `${result.summary.failed} invitation(s) failed.`,
      }, { timeout: 5000 })
    }
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : 'Failed to send invitations.'
    toast.error({ key: 'toasts.onboarding.inviteError', fallback: msg }, { timeout: 5000 })
  } finally {
    isSending.value = false
  }
}

const goBack = () => {
  router.push({ name: 'onboarding-welcome' })
}

const goToNext = () => {
  router.push({ name: 'team-setup' })
}

const skipStep = () => {
  router.push({ name: 'team-setup' })
}
</script>

<template>
  <div class="min-h-[calc(100vh-64px)] bg-zinc-50">
    <div class="w-full max-w-3xl mx-auto">
      <!-- Step indicator -->
      <div class="flex items-center gap-2 mb-8">
        <div class="flex items-center gap-2 text-sm text-primary font-medium">
          <span class="w-6 h-6 rounded-full bg-primary text-white flex items-center justify-center text-xs font-bold">1</span>
          {{ getLabel('onboarding.setup.stepLabel', 'Invite team') }}
        </div>
        <div class="h-px flex-1 bg-zinc-200" />
        <div class="flex items-center gap-2 text-sm text-zinc-400">
          <span class="w-6 h-6 rounded-full bg-zinc-200 text-zinc-400 flex items-center justify-center text-xs font-bold">2</span>
          {{ getLabel('onboarding.team.stepLabel', 'Add data') }}
        </div>
      </div>

      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center gap-3 mb-2">
          <Users class="w-6 h-6 text-primary" />
          <h1 class="text-2xl font-bold text-zinc-900">
            {{ getLabel('onboarding.setup.title', 'Invite your team') }}
          </h1>
        </div>
        <p class="text-base text-zinc-500">
          {{ getLabel('onboarding.setup.subtitle', 'Add team members who will help manage your properties. You can always add more later.') }}
        </p>
      </div>

      <!-- Invite form -->
      <div class="bg-white rounded-xl border border-zinc-200 p-6 mb-6">
        <div class="space-y-3">
          <div
            v-for="(invite, index) in invites"
            :key="index"
            class="flex items-center gap-3"
          >
            <!-- Email input -->
            <div class="flex-1 relative">
              <!-- <Mail class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-zinc-400" /> -->
              <input
                v-model="invite.email"
                type="email"
                :placeholder="getLabel('onboarding.setup.emailPlaceholder', 'team@example.com')"
                class="w-full h-11 pl-10 pr-4 border border-zinc-200 rounded-lg bg-white text-sm text-zinc-900 placeholder:text-zinc-400 focus:border-primary focus:shadow-[0_0_0_4px_rgba(6,44,37,0.08)] outline-none"
              />
            </div>

            <!-- Custom role dropdown -->
            <div class="relative role-dropdown min-w-[220px]">
              <button
                type="button"
                @click.stop="toggleDropdown(index)"
                class="w-full h-11 px-3 border rounded-lg bg-white text-sm text-left flex items-center justify-between gap-2 transition-colors"
                :class="openDropdownIndex === index
                  ? 'border-primary shadow-[0_0_0_4px_rgba(6,44,37,0.08)]'
                  : 'border-zinc-200 hover:border-zinc-300'"
              >
                <div class="flex items-center gap-2 truncate">
                  <span :class="invite.role ? 'text-zinc-900' : 'text-zinc-400'" class="truncate">
                    {{ invite.role ? getSelectedRoleLabel(invite.role) : getLabel('onboarding.setup.selectRole', 'Select a role') }}
                  </span>
                </div>
                <ChevronDown
                  class="w-4 h-4 text-zinc-400 shrink-0 transition-transform duration-200"
                  :class="{ 'rotate-180': openDropdownIndex === index }"
                />
              </button>

              <!-- Dropdown panel -->
              <Transition
                enter-active-class="transition duration-150 ease-out"
                enter-from-class="opacity-0 -translate-y-1"
                enter-to-class="opacity-100 translate-y-0"
                leave-active-class="transition duration-100 ease-in"
                leave-from-class="opacity-100 translate-y-0"
                leave-to-class="opacity-0 -translate-y-1"
              >
                <div
                  v-if="openDropdownIndex === index"
                  class="absolute z-50 top-full left-0 mt-1 w-72 bg-white border border-zinc-200 rounded-xl shadow-lg py-1 max-h-64 overflow-y-auto"
                >
                  <button
                    v-for="role in roles"
                    :key="role.value"
                    type="button"
                    @click.stop="selectRole(index, role.value)"
                    class="w-full px-3 py-2.5 text-left flex items-start gap-3 hover:bg-zinc-50 transition-colors"
                    :class="{ 'bg-zinc-50': invite.role === role.value }"
                  >
                    <div class="flex-1 min-w-0">
                      <div class="flex items-center gap-2">
                        <span class="text-sm font-medium text-zinc-900">{{ getRoleLabel(role) }}</span>
                        <Check v-if="invite.role === role.value" class="w-3.5 h-3.5 text-primary shrink-0" />
                      </div>
                      <p v-if="getRoleDescription(role.slug)" class="text-xs text-zinc-500 mt-0.5">
                        {{ getRoleDescription(role.slug) }}
                      </p>
                    </div>
                  </button>
                  <div v-if="roles.length === 0 && !isLoadingRoles" class="px-3 py-4 text-sm text-zinc-400 text-center">
                    {{ getLabel('onboarding.setup.noRoles', 'No roles available') }}
                  </div>
                  <div v-if="isLoadingRoles" class="px-3 py-4 flex items-center justify-center">
                    <Loader2 class="w-4 h-4 animate-spin text-zinc-400" />
                  </div>
                </div>
              </Transition>
            </div>

            <!-- Remove button -->
            <button
              type="button"
              @click="removeRow(index)"
              :disabled="invites.length <= 1"
              class="w-9 h-9 flex items-center justify-center rounded-lg text-zinc-400 hover:text-red-600 hover:bg-red-50 disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
            >
              <Trash2 class="w-4 h-4" />
            </button>
          </div>
        </div>
        <button
          type="button"
          @click="addRow"
          class="mt-4 inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:text-primary"
        >
          <Plus class="w-4 h-4" />
          {{ getLabel('onboarding.setup.addAnother', 'Add another') }}
        </button>
      </div>

      <!-- Results feedback -->
      <div
        v-if="sendResults"
        class="mb-6 p-4 rounded-lg border"
        :class="sendResults.failed > 0 ? 'bg-amber-50 border-[#FDE68A]' : 'bg-zinc-50 border-primary/10'"
      >
        <div class="flex items-start gap-3">
          <AlertCircle v-if="sendResults.failed > 0" class="w-5 h-5 text-amber-600 shrink-0 mt-0.5" />
          <div class="text-sm">
            <p v-if="sendResults.successful > 0" class="text-zinc-900">
              {{ sendResults.successful }} {{ getLabel('onboarding.setup.invitesSentCount', 'invitation(s) sent successfully.') }}
            </p>
            <p v-if="sendResults.failed > 0" class="text-amber-600">
              {{ sendResults.failed }} {{ getLabel('onboarding.setup.invitesFailedCount', 'invitation(s) failed. Check the emails and try again.') }}
            </p>
          </div>
        </div>
      </div>

      <!-- Actions -->
      <div class="flex items-center justify-between">
        <button
          @click="goBack"
          class="inline-flex items-center gap-2 h-11 px-5 rounded-lg border border-zinc-200 text-sm font-medium text-zinc-500 hover:text-zinc-900 hover:border-zinc-300 transition-colors"
        >
          <ArrowLeft class="w-4 h-4" />
          {{ getLabel('common.buttons.back', 'Back') }}
        </button>
        <div class="flex items-center gap-3">
          <button
            @click="skipStep"
            class="h-11 px-5 rounded-lg text-sm font-medium text-zinc-500 hover:text-zinc-900 transition-colors"
          >
            {{ getLabel('onboarding.setup.skipStep', 'Skip this step') }}
          </button>
          <button
            v-if="!sendResults"
            @click="handleSendInvites"
            :disabled="!canSend"
            class="inline-flex items-center justify-center gap-2 h-11 px-6 rounded-lg bg-primary text-white font-semibold text-sm hover:bg-primary-700 disabled:bg-zinc-100 disabled:text-zinc-400 disabled:cursor-not-allowed transition-colors"
          >
            <Loader2 v-if="isSending" class="w-4 h-4 animate-spin" />
            <template v-else>
              <Mail class="w-4 h-4" />
              {{ getLabel('onboarding.setup.sendInvites', 'Send invitations') }}
            </template>
          </button>
          <button
            v-else
            @click="goToNext"
            class="inline-flex items-center justify-center gap-2 h-11 px-6 rounded-lg bg-primary text-white font-semibold text-sm hover:bg-primary-700 transition-colors"
          >
            {{ getLabel('onboarding.setup.continue', 'Continue') }}
            <ArrowRight class="w-4 h-4" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
