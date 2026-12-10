<template>
  <Teleport to="body">
    <div v-if="show" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:p-0">
        <!-- Background overlay -->
        <div
          class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
          @click="$emit('close')"
        ></div>

        <!-- Modal panel -->
        <div class="relative bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:max-w-lg sm:w-full">
          <form @submit.prevent="handleSubmit">
            <div class="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
              <div class="flex items-center justify-between mb-4">
                <h3 class="text-lg font-medium text-gray-900">{{ t('communication.newMessage.title') }}</h3>
                <button
                  type="button"
                  @click="$emit('close')"
                  class="text-gray-400 hover:text-gray-500"
                >
                  <svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                  </svg>
                </button>
              </div>

              <div class="space-y-4">
                <!-- Conversation Type -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.newMessage.conversationType') }}</label>
                  <select
                    v-model="form.type"
                    class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  >
                    <option value="direct">{{ t('communication.conversations.type.direct') }}</option>
                    <option value="group">{{ t('communication.conversations.type.group') }}</option>
                    <option value="support">{{ t('communication.conversations.type.support') }}</option>
                    <option value="maintenance">{{ t('communication.newMessage.types.maintenance') }}</option>
                    <option value="announcement">{{ t('communication.newMessage.types.announcement') }}</option>
                  </select>
                </div>

                <!-- Recipients -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.newMessage.recipients') }}</label>

                  <!-- Quick Select / Broadcast Options -->
                  <div class="mb-2 flex flex-wrap gap-2">
                    <button
                      type="button"
                      @click="selectAllByRole('renter')"
                      class="inline-flex items-center px-2.5 py-1 rounded text-xs font-medium bg-green-100 text-green-800 hover:bg-green-200 transition-colors"
                    >
                      <svg class="w-3 h-3 mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0z" />
                      </svg>
                      {{ t('communication.announcements.targetAudience.allRenters') }}
                    </button>
                    <button
                      type="button"
                      @click="selectAllByRole('owner')"
                      class="inline-flex items-center px-2.5 py-1 rounded text-xs font-medium bg-blue-100 text-blue-800 hover:bg-blue-200 transition-colors"
                    >
                      <svg class="w-3 h-3 mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
                      </svg>
                      {{ t('communication.announcements.targetAudience.allOwners') }}
                    </button>
                    <button
                      type="button"
                      @click="selectAllUsers"
                      class="inline-flex items-center px-2.5 py-1 rounded text-xs font-medium bg-purple-100 text-purple-800 hover:bg-purple-200 transition-colors"
                    >
                      <svg class="w-3 h-3 mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5.882V19.24a1.76 1.76 0 01-3.417.592l-2.147-6.15M18 13a3 3 0 100-6M5.436 13.683A4.001 4.001 0 017 6h1.832c4.1 0 7.625-1.234 9.168-3v14c-1.543-1.766-5.067-3-9.168-3H7a3.988 3.988 0 01-1.564-.317z" />
                      </svg>
                      {{ t('communication.newMessage.broadcastAll') }}
                    </button>
                    <button
                      v-if="form.participants.length > 0"
                      type="button"
                      @click="clearRecipients"
                      class="inline-flex items-center px-2.5 py-1 rounded text-xs font-medium bg-gray-100 text-gray-600 hover:bg-gray-200 transition-colors"
                    >
                      <svg class="w-3 h-3 mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                      </svg>
                      {{ t('communication.common.clear') }}
                    </button>
                  </div>

                  <div class="relative">
                    <input
                      v-model="recipientSearch"
                      type="text"
                      :placeholder="loadingUsers ? t('communication.newMessage.loadingUsers') : t('communication.newMessage.searchUsers')"
                      :disabled="loadingUsers"
                      class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm disabled:bg-gray-100"
                      @focus="showRecipientDropdown = true"
                    />

                    <!-- Recipient Dropdown -->
                    <div
                      v-if="showRecipientDropdown && !loadingUsers && filteredRecipients.length > 0"
                      class="absolute z-10 mt-1 w-full bg-white shadow-lg max-h-60 rounded-md py-1 text-base ring-1 ring-black ring-opacity-5 overflow-auto focus:outline-none sm:text-sm"
                    >
                      <div
                        v-for="recipient in filteredRecipients"
                        :key="recipient.id"
                        @click="addRecipient(recipient)"
                        class="cursor-pointer select-none relative py-2 pl-3 pr-9 hover:bg-blue-50"
                      >
                        <div class="flex items-center">
                          <span class="w-8 h-8 rounded-full bg-gray-200 flex items-center justify-center text-sm font-medium text-gray-600 mr-3">
                            {{ recipient.name.charAt(0).toUpperCase() }}
                          </span>
                          <div>
                            <p class="font-medium text-gray-900">{{ recipient.name }}</p>
                            <p class="text-sm text-gray-500">{{ recipient.role }}</p>
                            <p v-if="recipient.email" class="text-xs text-gray-400">{{ recipient.email }}</p>
                          </div>
                        </div>
                      </div>
                    </div>

                    <!-- Loading State -->
                    <div
                      v-if="showRecipientDropdown && loadingUsers"
                      class="absolute z-10 mt-1 w-full bg-white shadow-lg rounded-md py-3 text-center ring-1 ring-black ring-opacity-5"
                    >
                      <svg class="animate-spin h-5 w-5 text-blue-600 mx-auto" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      <p class="text-sm text-gray-500 mt-1">{{ t('communication.newMessage.loadingUsers') }}</p>
                    </div>
                  </div>

                  <!-- Selected Recipients -->
                  <div v-if="form.participants.length > 0" class="mt-2 flex flex-wrap gap-2">
                    <span
                      v-for="participant in form.participants"
                      :key="participant.id"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800"
                    >
                      {{ participant.name }}
                      <button
                        type="button"
                        @click="removeRecipient(participant.id)"
                        class="ml-1 text-blue-600 hover:text-blue-800"
                      >
                        <svg class="h-3 w-3" fill="currentColor" viewBox="0 0 20 20">
                          <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
                        </svg>
                      </button>
                    </span>
                  </div>
                </div>

                <!-- Subject -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.newMessage.subject') }}</label>
                  <input
                    v-model="form.subject"
                    type="text"
                    :placeholder="t('communication.newMessage.subjectPlaceholder')"
                    required
                    class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  />
                </div>

                <!-- Property (Optional) -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.newMessage.relatedProperty') }}</label>
                  <select
                    v-model="form.propertyId"
                    :disabled="loadingProperties"
                    class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm disabled:bg-gray-100"
                  >
                    <option value="">{{ loadingProperties ? t('communication.newMessage.loadingProperties') : t('communication.newMessage.none') }}</option>
                    <option v-for="property in availableProperties" :key="property.id" :value="property.id">
                      {{ property.name }}
                    </option>
                  </select>
                </div>

                <!-- Message -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.messages.singular') }}</label>
                  <textarea
                    v-model="form.message"
                    rows="4"
                    :placeholder="t('communication.messages.placeholder')"
                    required
                    class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  ></textarea>
                </div>

                <!-- Priority -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.announcements.fields.priority') }}</label>
                  <div class="flex space-x-4">
                    <label class="inline-flex items-center">
                      <input type="radio" v-model="form.priority" value="low" class="form-radio text-blue-600" />
                      <span class="ml-2 text-sm text-gray-700">{{ t('communication.newMessage.priority.low') }}</span>
                    </label>
                    <label class="inline-flex items-center">
                      <input type="radio" v-model="form.priority" value="normal" class="form-radio text-blue-600" />
                      <span class="ml-2 text-sm text-gray-700">{{ t('communication.announcements.priority.normal') }}</span>
                    </label>
                    <label class="inline-flex items-center">
                      <input type="radio" v-model="form.priority" value="high" class="form-radio text-orange-600" />
                      <span class="ml-2 text-sm text-gray-700">{{ t('communication.newMessage.priority.high') }}</span>
                    </label>
                    <label class="inline-flex items-center">
                      <input type="radio" v-model="form.priority" value="urgent" class="form-radio text-red-600" />
                      <span class="ml-2 text-sm text-gray-700">{{ t('communication.announcements.priority.urgent') }}</span>
                    </label>
                  </div>
                </div>
              </div>
            </div>

            <!-- Footer -->
            <div class="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
              <button
                type="submit"
                :disabled="!isValid || sending"
                class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-blue-600 text-base font-medium text-white hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <svg v-if="sending" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ sending ? t('communication.newMessage.creating') : t('communication.newMessage.startConversation') }}
              </button>
              <button
                type="button"
                @click="$emit('close')"
                class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:mt-0 sm:ml-3 sm:w-auto sm:text-sm"
              >
                {{ t('communication.common.cancel') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { messagingApi } from '@/services/messagingApi'
import { userApi } from '@/services/userService'
import { propertyApi } from '@/services/propertyApi'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  close: []
  created: [conversationId: string]
}>()

// Form state
const form = ref({
  type: 'direct',
  subject: '',
  message: '',
  priority: 'normal',
  propertyId: '',
  participants: [] as Array<{ id: string; name: string; role: string }>
})

const sending = ref(false)
const loadingUsers = ref(false)
const loadingProperties = ref(false)
const recipientSearch = ref('')
const showRecipientDropdown = ref(false)

// Recipients from API
const availableRecipients = ref<Array<{ id: string; name: string; role: string; email?: string }>>([])

// Properties from API
const availableProperties = ref<Array<{ id: string; name: string }>>([])

// Fetch users from API
const fetchUsers = async () => {
  loadingUsers.value = true
  try {
    const response = await userApi.getUsers({}, {}, 1, 100)
    console.log('Raw user API response:', response)

    // Response has 'users' property, not 'data'
    if (response?.users && Array.isArray(response.users)) {
      availableRecipients.value = response.users.map((user: any) => {
        // Extract role from roles array (userType is deprecated)
        let role = 'User'
        if (user.roles && user.roles.length > 0) {
          // Primary role from roles array
          role = user.roles[0]?.name || user.roles[0]?.slug || 'User'
        } else if (user.primaryRole) {
          role = typeof user.primaryRole === 'string' ? user.primaryRole : user.primaryRole.name
        } else if (user.role) {
          role = typeof user.role === 'string' ? user.role : user.role.name
        }

        console.log(`User ${user.email}: extracted role = "${role}"`)

        return {
          id: user.id,
          name: user.firstName && user.lastName
            ? `${user.firstName} ${user.lastName}`
            : user.email,
          role: role,
          email: user.email
        }
      })

      console.log('All available recipients after fetch:', availableRecipients.value)
      console.log('Unique roles found:', [...new Set(availableRecipients.value.map(r => r.role))])
    }
  } catch (error) {
    console.warn('Failed to fetch users, using fallback data:', error)
    // Fallback data if API fails
    availableRecipients.value = [
      { id: 'user-1', name: 'Jean Dupont', role: 'Property Owner' },
      { id: 'user-2', name: 'Marie Martin', role: 'Tenant' },
      { id: 'user-3', name: 'Pierre Bernard', role: 'Property Manager' },
    ]
  } finally {
    loadingUsers.value = false
  }
}

// Fetch properties from API
const fetchProperties = async () => {
  loadingProperties.value = true
  try {
    const response = await propertyApi.getProperties({}, 1, 100)
    if (response?.items) {
      availableProperties.value = response.items.map((property: any) => ({
        id: property.id,
        name: property.title || property.name || `Property ${property.id}`
      }))
    }
  } catch (error) {
    console.warn('Failed to fetch properties, using fallback data:', error)
    // Fallback data if API fails
    availableProperties.value = [
      { id: 'prop-1', name: 'Appartement Cocody - 3 chambres' },
      { id: 'prop-2', name: 'Villa Riviera - 5 chambres' },
    ]
  } finally {
    loadingProperties.value = false
  }
}

// Load data when modal opens
watch(() => props.show, (newValue) => {
  if (newValue) {
    fetchUsers()
    fetchProperties()
  } else {
    resetForm()
  }
})

// Computed
const filteredRecipients = computed(() => {
  if (!recipientSearch.value) return availableRecipients.value
  const search = recipientSearch.value.toLowerCase()
  return availableRecipients.value.filter(r =>
    matchesSearch(r.name, search) ||
    matchesSearch(r.role, search)
  ).filter(r => !form.value.participants.some(p => p.id === r.id))
})

const isValid = computed(() => {
  return form.value.subject.trim() !== '' &&
         form.value.message.trim() !== '' &&
         form.value.participants.length > 0
})

// Methods
const addRecipient = (recipient: { id: string; name: string; role: string }) => {
  if (!form.value.participants.some(p => p.id === recipient.id)) {
    form.value.participants.push(recipient)
  }
  recipientSearch.value = ''
  showRecipientDropdown.value = false
}

const removeRecipient = (recipientId: string) => {
  form.value.participants = form.value.participants.filter(p => p.id !== recipientId)
}

// Select all users by role (for broadcast)
const selectAllByRole = (roleType: 'renter' | 'owner') => {
  console.log('selectAllByRole called with:', roleType)
  console.log('Available recipients:', availableRecipients.value)

  const rolePatterns = {
    renter: ['renter', 'tenant', 'locataire', 'tenants'],
    owner: ['owner', 'proprietor', 'propriétaire', 'property owner', 'owners', 'property_owner']
  }

  const patterns = rolePatterns[roleType]
  console.log('Looking for patterns:', patterns)

  const matchingUsers = availableRecipients.value.filter(r => {
    const roleLower = r.role.toLowerCase()
    const matches = patterns.some(pattern => roleLower.includes(pattern))
    console.log(`User ${r.name} with role "${r.role}" -> matches ${roleType}: ${matches}`)
    return matches
  })

  console.log('Matching users found:', matchingUsers.length)

  if (matchingUsers.length === 0) {
    console.warn(`No users found matching role type: ${roleType}. Available roles:`,
      [...new Set(availableRecipients.value.map(r => r.role))])
    toast.warning(t('communication.newMessage.noRecipientsFound', { role: roleType }), t('communication.newMessage.noRecipients'))
    return
  }

  // Add users that aren't already selected
  matchingUsers.forEach(user => {
    if (!form.value.participants.some(p => p.id === user.id)) {
      form.value.participants.push({ id: user.id, name: user.name, role: user.role })
    }
  })

  console.log('Selected participants after broadcast:', form.value.participants)
}

// Select all users (broadcast to everyone)
const selectAllUsers = () => {
  availableRecipients.value.forEach(user => {
    if (!form.value.participants.some(p => p.id === user.id)) {
      form.value.participants.push({ id: user.id, name: user.name, role: user.role })
    }
  })
}

// Clear all recipients
const clearRecipients = () => {
  form.value.participants = []
}

const resetForm = () => {
  form.value = {
    type: 'direct',
    subject: '',
    message: '',
    priority: 'normal',
    propertyId: '',
    participants: []
  }
  recipientSearch.value = ''
}

const handleSubmit = async () => {
  if (!isValid.value || sending.value) return

  sending.value = true

  try {
    // Map form data to API format (matching backend CreateConversationRequest)
    const conversationData = {
      subject: form.value.subject,
      type: form.value.type,
      property_id: form.value.propertyId || undefined,
      // Backend expects participants array with user_id and participant_type
      participants: form.value.participants.map(p => ({
        user_id: p.id,
        participant_type: mapRoleToParticipantType(p.role),
        role: 'member'
      })),
      // Send the message content as initial_message so it's created with the conversation
      initial_message: form.value.message || undefined,
    }

    console.log('Creating conversation with data:', conversationData)

    // Call the API
    const result = await messagingApi.createConversation(conversationData)

    console.log('Conversation created:', result)

    // Emit success event
    emit('created', result.id)
    emit('close')

    // Reset form
    resetForm()
  } catch (error: any) {
    console.error('Failed to create conversation:', error)
    toast.error(error.message || t('communication.newMessage.errors.createFailed'), t('communication.errors.generic'))
  } finally {
    sending.value = false
  }
}

// Close dropdown when clicking outside
const handleClickOutside = (event: MouseEvent) => {
  showRecipientDropdown.value = false
}

// Map user role to participant type for backend API
// Backend expects: renter, owner, staff, system
const mapRoleToParticipantType = (role: string): string => {
  const roleLower = role.toLowerCase()
  if (roleLower.includes('tenant') || roleLower.includes('renter') || roleLower.includes('locataire')) {
    return 'renter' // Backend expects 'renter', not 'tenant'
  }
  if (roleLower.includes('owner') || roleLower.includes('proprietor') || roleLower.includes('propriétaire')) {
    return 'owner'
  }
  if (roleLower.includes('vendor') || roleLower.includes('contractor') || roleLower.includes('fournisseur')) {
    return 'staff' // Vendors are treated as staff in the messaging system
  }
  // Default to staff for property managers, admins, etc.
  return 'staff'
}
</script>
