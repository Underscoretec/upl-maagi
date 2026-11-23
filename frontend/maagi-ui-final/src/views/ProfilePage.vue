<script setup lang="ts">
import { ref, onMounted, computed, reactive, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useAuthStore } from '@/stores/auth'
import { useFeatureFlags } from '@/composables/useFeatureFlags'
import { useToast } from '@/composables/useToast'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/input/Input.vue'
import { authApi, type PasskeyCredential } from '@/services/authApi'
import { passkeyService } from '@/services/passkeyService'
import { Loader2, Trash2, Plus, Key, Save, X, Pencil } from 'lucide-vue-next'

const { t } = useTranslation()
const authStore = useAuthStore()
const { webauthnEnabled } = useFeatureFlags()
const toast = useToast()

const user = computed(() => authStore.user)
const passkeys = ref<PasskeyCredential[]>([])
const isLoadingPasskeys = ref(false)
const isRegisteringPasskey = ref(false)
const newPasskeyName = ref('')
const showAddPasskeyModal = ref(false)

/**
 * Editable profile state. Email stays read-only because changing it requires
 * a verification flow (out of scope for this form). Phone is editable so
 * renters can keep their contact details up to date for maintenance comms.
 */
const isEditing = ref(false)
const isSavingProfile = ref(false)
const profileForm = reactive({
  firstName: '',
  lastName: '',
  phone: '',
})

function syncProfileFormFromStore(): void {
  profileForm.firstName = user.value?.firstName || ''
  profileForm.lastName = user.value?.lastName || ''
  profileForm.phone = user.value?.phone || ''
}

watch(
  user,
  () => {
    if (!isEditing.value) syncProfileFormFromStore()
  },
  { immediate: true },
)

function startEditing(): void {
  syncProfileFormFromStore()
  isEditing.value = true
}

function cancelEditing(): void {
  syncProfileFormFromStore()
  isEditing.value = false
}

async function saveProfile(): Promise<void> {
  isSavingProfile.value = true
  try {
    const updated = await authApi.updateProfile({
      firstName: profileForm.firstName.trim(),
      lastName: profileForm.lastName.trim(),
      phone: profileForm.phone.trim(),
    })
    authStore.setUser(updated)
    isEditing.value = false
    toast.success({
      key: 'toasts.profile.updated',
      fallback: 'Profile updated successfully',
    })
  } catch (error: unknown) {
    const message =
      (error as { message?: string })?.message ||
      t('profile.errors.updateFailed', 'Failed to update profile')
    toast.error({
      key: 'toasts.profile.updateFailed',
      fallback: message,
    })
  } finally {
    isSavingProfile.value = false
  }
}

onMounted(() => {
  loadPasskeys()
})

const loadPasskeys = async () => {
  isLoadingPasskeys.value = true
  try {
    passkeys.value = await authApi.listPasskeyCredentials()
  } catch (error) {
    console.error('Failed to load passkeys:', error)
    // Silently fail or show toast if needed, but page should still load
  } finally {
    isLoadingPasskeys.value = false
  }
}

const handleAddPasskey = async () => {
  if (!passkeyService.isSupported()) {
    toast.error({
      key: 'toasts.auth.passkeyNotSupported',
      fallback: 'Passkeys are not supported in this browser',
    })
    return
  }

  isRegisteringPasskey.value = true
  try {
    await passkeyService.registerPasskey(newPasskeyName.value || 'My Passkey')
    toast.success({
      key: 'toasts.profile.passkeyAdded',
      fallback: 'Passkey added successfully',
    })
    showAddPasskeyModal.value = false
    newPasskeyName.value = ''
    await loadPasskeys()
  } catch (error: any) {
    console.error('Failed to register passkey:', error)
    
    let errorMessage = error.message || t('profile.errors.addPasskeyFailed', 'Failed to add passkey')
    // Handle stale session/foreign key errors specifically
    if (errorMessage.includes('foreign key constraint') || errorMessage.includes('passkey_sessions_user_id_fkey')) {
      errorMessage = 'Your session appears to be stale. Please log out and log in again.'
    }
    
    toast.error({
      key: 'toasts.profile.passkeyAddFailed',
      fallback: errorMessage,
    })
  } finally {
    isRegisteringPasskey.value = false
  }
}

const handleDeletePasskey = async (id: string) => {
  if (!confirm(t('common.profile.security.confirmDeletePasskey', 'Are you sure you want to delete this passkey?'))) {
    return
  }

  try {
    await authApi.deletePasskeyCredential(id)
    toast.success({
      key: 'toasts.profile.passkeyDeleted',
      fallback: 'Passkey deleted successfully',
    })
    await loadPasskeys()
  } catch (error: any) {
    console.error('Failed to delete passkey:', error)
    toast.error({
      key: 'toasts.profile.passkeyDeleteFailed',
      fallback: error.message || t('profile.errors.deletePasskeyFailed', 'Failed to delete passkey'),
    })
  }
}
</script>

<template>
  <div class="max-w-4xl mx-auto">
    <PageHeader
      :title="t('common.profile.title', 'Profile & Settings')"
      :breadcrumbs="[{ label: t('common.settings.title', 'Settings'), path: '/settings' }, { label: t('common.profile.title', 'Profile') }]"
    />

    <div class="space-y-8 mt-6">
      <!-- Profile Information -->
      <section class="bg-white rounded-lg border border-zinc-200 p-6 shadow-sm">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg font-semibold text-zinc-900">{{ t('common.profile.info.title', 'Personal Information') }}</h2>
          <div class="flex items-center gap-2">
            <template v-if="!isEditing">
              <Button variant="outline" size="sm" @click="startEditing">
                <Pencil class="w-4 h-4 mr-2" />
                {{ t('common.buttons.edit', 'Edit') }}
              </Button>
            </template>
            <template v-else>
              <Button variant="ghost" size="sm" :disabled="isSavingProfile" @click="cancelEditing">
                <X class="w-4 h-4 mr-2" />
                {{ t('common.buttons.cancel', 'Cancel') }}
              </Button>
              <Button size="sm" :disabled="isSavingProfile" @click="saveProfile">
                <Loader2 v-if="isSavingProfile" class="w-4 h-4 mr-2 animate-spin" />
                <Save v-else class="w-4 h-4 mr-2" />
                {{ t('common.buttons.save', 'Save') }}
              </Button>
            </template>
          </div>
        </div>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-1">{{ t('common.profile.info.firstName', 'First Name') }}</label>
            <Input
              v-if="isEditing"
              v-model="profileForm.firstName"
              :placeholder="t('common.profile.info.firstName', 'First Name')"
            />
            <Input v-else :model-value="user?.firstName" disabled class="bg-zinc-50" />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-1">{{ t('common.profile.info.lastName', 'Last Name') }}</label>
            <Input
              v-if="isEditing"
              v-model="profileForm.lastName"
              :placeholder="t('common.profile.info.lastName', 'Last Name')"
            />
            <Input v-else :model-value="user?.lastName" disabled class="bg-zinc-50" />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-1">{{ t('common.profile.info.phone', 'Phone') }}</label>
            <Input
              v-if="isEditing"
              v-model="profileForm.phone"
              type="tel"
              :placeholder="t('common.profile.info.phonePlaceholder', '+225 0X XX XX XX')"
            />
            <Input v-else :model-value="user?.phone || '—'" disabled class="bg-zinc-50" />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-1">{{ t('common.profile.info.email', 'Email') }}</label>
            <!--
              Email stays read-only here: changing it requires verification of
              the new address (separate flow). Renters with the wrong email on
              file should ask their agency to update it.
            -->
            <Input :model-value="user?.email" disabled class="bg-zinc-50" />
            <p v-if="isEditing" class="text-xs text-zinc-500 mt-1">
              {{ t('common.profile.info.emailReadonlyHint', 'Email cannot be changed here. Contact your agency to update it.') }}
            </p>
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-1">{{ t('common.profile.info.role', 'Role') }}</label>
            <div class="px-3 py-2 bg-zinc-50 border border-zinc-200 rounded-md text-zinc-700 capitalize">
              {{ t(`common.roles.${user?.userType}`, user?.userType?.replace('_', ' ') || '') }}
            </div>
          </div>
        </div>
      </section>

      <!-- Security Settings (Passkeys) – only when WebAuthn is enabled -->
      <section v-if="webauthnEnabled" class="bg-white rounded-lg border border-zinc-200 p-6 shadow-sm">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg font-semibold text-zinc-900">{{ t('common.profile.security.title', 'Security') }}</h2>
          <Button v-if="!showAddPasskeyModal" @click="showAddPasskeyModal = true" variant="outline" size="sm">
            <Plus class="w-4 h-4 mr-2" />
            {{ t('common.profile.security.addPasskey', 'Add Passkey') }}
          </Button>
        </div>

        <!-- Add Passkey Form -->
        <div v-if="showAddPasskeyModal" class="mb-6 p-4 bg-zinc-50 rounded-lg border border-zinc-200">
          <h3 class="text-sm font-medium text-zinc-900 mb-3">{{ t('common.profile.security.newPasskey', 'New Passkey') }}</h3>
          <div class="flex gap-3">
            <Input 
              v-model="newPasskeyName" 
              :placeholder="t('common.profile.security.passkeyNamePlaceholder', 'e.g. MacBook Pro, iPhone')"
              class="flex-1"
            />
            <Button @click="handleAddPasskey" :disabled="isRegisteringPasskey">
              <Loader2 v-if="isRegisteringPasskey" class="w-4 h-4 mr-2 animate-spin" />
              {{ t('common.buttons.save', 'Save') }}
            </Button>
            <Button variant="ghost" @click="showAddPasskeyModal = false">
              {{ t('common.buttons.cancel', 'Cancel') }}
            </Button>
          </div>
        </div>

        <!-- Passkeys List -->
        <div class="space-y-4">
          <h3 class="text-sm font-medium text-zinc-700 flex items-center gap-2">
            <Key class="w-4 h-4" />
            {{ t('common.profile.security.passkeys', 'Passkeys') }}
          </h3>
          
          <div v-if="isLoadingPasskeys" class="flex justify-center py-4">
            <Loader2 class="w-6 h-6 text-zinc-400 animate-spin" />
          </div>

          <div v-else-if="passkeys.length === 0" class="text-sm text-zinc-500 italic">
            {{ t('common.profile.security.noPasskeys', 'No passkeys registered yet.') }}
          </div>

          <div v-else class="divide-y divide-zinc-100">
            <div v-for="passkey in passkeys" :key="passkey.id" class="py-3 flex items-center justify-between">
              <div>
                <p class="text-sm font-medium text-zinc-900">{{ passkey.name || t('common.profile.security.unnamedPasskey', 'Unnamed Passkey') }}</p>
                <p class="text-xs text-zinc-500">
                  {{ t('common.profile.security.created', 'Created') }}: {{ new Date(passkey.created_at).toLocaleDateString() }}
                </p>
              </div>
              <button 
                @click="handleDeletePasskey(passkey.id)"
                class="p-2 text-zinc-400 hover:text-red-600 hover:bg-red-50 rounded-md transition-colors"
                :title="t('common.buttons.delete', 'Delete')"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>
