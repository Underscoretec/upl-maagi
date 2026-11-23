<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { Building2, Palette, MapPin, Users, Home, Check, ChevronDown } from 'lucide-vue-next'

// ---------------------------------------------------------------------------
// Auth / tenant
// ---------------------------------------------------------------------------
const authStore = useAuthStore()
const tenantId = computed(() => authStore.user?.tenantId ?? '')

// ---------------------------------------------------------------------------
// localStorage helpers
// ---------------------------------------------------------------------------
function lsKey(suffix: string) {
  return `${suffix}_${tenantId.value}`
}

interface OnboardingSteps {
  identity: boolean
  branding: boolean
  contact: boolean
  team: boolean
  property: boolean
  owner: boolean
}

const DEFAULT_STEPS: OnboardingSteps = {
  identity: false,
  branding: false,
  contact: false,
  team: false,
  property: false,
  owner: false,
}

// ---------------------------------------------------------------------------
// State
// ---------------------------------------------------------------------------
const steps = ref<OnboardingSteps>({ ...DEFAULT_STEPS })
const isCollapsed = ref(false)
const isDismissed = ref(false)
const onboardingCompleted = ref(false)

// ---------------------------------------------------------------------------
// Lifecycle
// ---------------------------------------------------------------------------
onMounted(() => {
  loadFromStorage()
})

function loadFromStorage() {
  const tid = tenantId.value
  if (!tid) return

  // Check overall onboarding completion flag
  onboardingCompleted.value = localStorage.getItem(`onboarding_completed_${tid}`) === 'true'

  // Check dismiss flag
  isDismissed.value = localStorage.getItem(`onboarding_checklist_dismissed_${tid}`) === 'true'

  // Load individual step tracking
  const raw = localStorage.getItem(`onboarding_steps_${tid}`)
  if (raw) {
    try {
      const parsed = JSON.parse(raw) as Partial<OnboardingSteps>
      steps.value = { ...DEFAULT_STEPS, ...parsed }
    } catch {
      steps.value = { ...DEFAULT_STEPS }
    }
  } else {
    // No steps stored — keep defaults (all false)
    // Could infer from API data here if needed
    steps.value = { ...DEFAULT_STEPS }
  }
}

// ---------------------------------------------------------------------------
// Checklist items
// ---------------------------------------------------------------------------
const items = computed(() => [
  {
    key: 'identity' as const,
    label: 'Agency profile set up',
    description: 'Name and agency type',
    icon: Building2,
    done: steps.value.identity,
    route: { name: 'profile' },
    actionLabel: 'Complete →',
  },
  {
    key: 'branding' as const,
    label: 'Branding configured',
    description: 'Logo and colors',
    icon: Palette,
    done: steps.value.branding,
    route: { name: 'branding' },
    actionLabel: 'Set up →',
  },
  {
    key: 'contact' as const,
    label: 'Contact details added',
    description: 'Phone, email and address',
    icon: MapPin,
    done: steps.value.contact,
    route: { name: 'profile' },
    actionLabel: 'Add →',
  },
  {
    key: 'team' as const,
    label: 'Team invited',
    description: 'Invite your first team member',
    icon: Users,
    done: steps.value.team,
    route: { name: 'agency-operations' },
    actionLabel: 'Invite →',
  },
  {
    key: 'property' as const,
    label: 'First property added',
    description: 'Add a property to manage',
    icon: Home,
    done: steps.value.property,
    route: { name: 'create-property' },
    actionLabel: 'Add →',
  },
])

const doneCount = computed(() => items.value.filter((i) => i.done).length)
const totalCount = computed(() => items.value.length)
const allDone = computed(() => doneCount.value === totalCount.value)
const progressPercent = computed(() => Math.round((doneCount.value / totalCount.value) * 100))

// ---------------------------------------------------------------------------
// Visibility logic
// ---------------------------------------------------------------------------
const shouldShow = computed(() => {
  if (!tenantId.value) return false
  // Must have completed onboarding flow to show the widget
  if (!onboardingCompleted.value) return false
  // Hide if dismissed
  if (isDismissed.value) return false
  return true
})

// ---------------------------------------------------------------------------
// Actions
// ---------------------------------------------------------------------------
function toggleCollapse() {
  isCollapsed.value = !isCollapsed.value
}

function dismiss() {
  const tid = tenantId.value
  if (!tid) return
  localStorage.setItem(`onboarding_checklist_dismissed_${tid}`, 'true')
  isDismissed.value = true
}
</script>

<template>
  <Transition name="checklist-fade">
    <div
      v-if="shouldShow"
      class="rounded-3xl border border-zinc-100 bg-white shadow-sm overflow-hidden"
    >
      <!-- ------------------------------------------------------------------ -->
      <!-- Header                                                               -->
      <!-- ------------------------------------------------------------------ -->
      <button
        type="button"
        class="w-full flex items-center justify-between gap-4 px-6 py-5 text-left group transition-colors hover:bg-zinc-50/60"
        :aria-expanded="!isCollapsed"
        aria-controls="setup-checklist-body"
        @click="toggleCollapse"
      >
        <!-- Left: title + fraction -->
        <div class="flex items-center gap-3 min-w-0">
          <div class="flex-shrink-0 w-8 h-8 rounded-xl bg-primary/8 flex items-center justify-center">
            <Check class="w-4 h-4 text-primary" aria-hidden="true" />
          </div>
          <div class="min-w-0">
            <span class="block text-sm font-semibold text-zinc-900 tracking-tight">
              {{ $t('common.getStarted') }}
            </span>
            <span class="block text-xs text-zinc-400 font-medium mt-0.5">
              {{ doneCount }}/{{ totalCount }} completed
            </span>
          </div>
        </div>

        <!-- Right: progress fraction + chevron -->
        <div class="flex items-center gap-3 flex-shrink-0">
          <!-- Circular-ish progress badge -->
          <span
            class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold tabular-nums"
            :class="allDone ? 'bg-emerald-50 text-emerald-700' : 'bg-primary/8 text-primary'"
          >
            {{ doneCount }}/{{ totalCount }}
          </span>

          <!-- Chevron -->
          <div
            class="w-6 h-6 flex items-center justify-center rounded-lg text-zinc-400 group-hover:text-zinc-600 transition-all duration-200"
            :class="isCollapsed ? 'rotate-0' : 'rotate-180'"
          >
            <ChevronDown class="w-4 h-4 transition-transform duration-200" aria-hidden="true" />
          </div>
        </div>
      </button>

      <!-- Progress bar -->
      <div class="h-0.5 w-full bg-zinc-100 overflow-hidden">
        <div
          class="h-full bg-primary transition-all duration-500 ease-out"
          :style="{ width: `${progressPercent}%` }"
          role="progressbar"
          :aria-valuenow="progressPercent"
          aria-valuemin="0"
          aria-valuemax="100"
        />
      </div>

      <!-- ------------------------------------------------------------------ -->
      <!-- Collapsible body                                                     -->
      <!-- ------------------------------------------------------------------ -->
      <Transition name="checklist-expand">
        <div
          v-show="!isCollapsed"
          id="setup-checklist-body"
        >
          <ul class="px-4 py-3 space-y-1" role="list">
            <li
              v-for="item in items"
              :key="item.key"
              class="flex items-center gap-3 px-3 py-2.5 rounded-2xl transition-colors"
              :class="item.done ? 'opacity-60' : 'hover:bg-zinc-50'"
            >
              <!-- Step icon -->
              <div
                class="flex-shrink-0 w-8 h-8 rounded-xl flex items-center justify-center transition-colors"
                :class="item.done ? 'bg-emerald-50' : 'bg-zinc-100'"
              >
                <component
                  :is="item.done ? Check : item.icon"
                  class="w-4 h-4 transition-colors"
                  :class="item.done ? 'text-emerald-600' : 'text-zinc-400'"
                  aria-hidden="true"
                />
              </div>

              <!-- Label + description -->
              <div class="flex-1 min-w-0">
                <p
                  class="text-sm font-medium leading-tight transition-colors"
                  :class="item.done ? 'text-zinc-400 line-through decoration-zinc-300' : 'text-zinc-800'"
                >
                  {{ item.label }}
                </p>
                <p
                  class="text-xs mt-0.5 transition-colors"
                  :class="item.done ? 'text-zinc-300' : 'text-zinc-400'"
                >
                  {{ item.description }}
                </p>
              </div>

              <!-- Action link (only when not done) -->
              <RouterLink
                v-if="!item.done"
                :to="item.route"
                class="flex-shrink-0 text-xs font-semibold text-primary hover:text-primary/80 transition-colors px-2.5 py-1.5 rounded-xl hover:bg-primary/8 whitespace-nowrap"
              >
                {{ item.actionLabel }}
              </RouterLink>

              <!-- Done checkmark indicator -->
              <div
                v-else
                class="flex-shrink-0 w-5 h-5 rounded-full bg-emerald-100 flex items-center justify-center"
                :aria-label="$t('common.done')"
              >
                <Check class="w-3 h-3 text-emerald-600" aria-hidden="true" />
              </div>
            </li>
          </ul>

          <!-- ---------------------------------------------------------------- -->
          <!-- Footer: dismiss when all done, or subtle hint when in progress   -->
          <!-- ---------------------------------------------------------------- -->
          <div class="px-6 pb-5 pt-1">
            <Transition name="checklist-fade" mode="out-in">
              <!-- All done — show dismiss -->
              <div
                v-if="allDone"
                key="dismiss"
                class="flex items-center justify-between gap-4 rounded-2xl bg-emerald-50 border border-emerald-100 px-4 py-3"
              >
                <div class="flex items-center gap-2">
                  <Check class="w-4 h-4 text-emerald-600 flex-shrink-0" aria-hidden="true" />
                  <span class="text-sm font-medium text-emerald-800">
                    {{ $t('common.agencySetupComplete') }}
                  </span>
                </div>
                <button
                  type="button"
                  class="text-xs font-semibold text-emerald-700 hover:text-emerald-900 underline underline-offset-2 transition-colors whitespace-nowrap"
                  @click="dismiss"
                >
                  {{ $t('common.dismissSetupGuide') }}
                </button>
              </div>

              <!-- In progress — subtle hint -->
              <div
                v-else
                key="hint"
                class="flex items-center justify-between gap-2"
              >
                <p class="text-xs text-zinc-400">
                  {{ totalCount - doneCount }} step{{ totalCount - doneCount === 1 ? '' : 's' }} remaining
                </p>
                <div class="flex items-center gap-1.5">
                  <div
                    v-for="item in items"
                    :key="item.key"
                    class="w-1.5 h-1.5 rounded-full transition-colors duration-300"
                    :class="item.done ? 'bg-primary' : 'bg-zinc-200'"
                    :aria-label="item.done ? `${item.label}: done` : `${item.label}: pending`"
                  />
                </div>
              </div>
            </Transition>
          </div>
        </div>
      </Transition>
    </div>
  </Transition>
</template>

<style scoped>
/* Fade transition for mount/unmount */
.checklist-fade-enter-active,
.checklist-fade-leave-active {
  transition: opacity 0.2s ease;
}
.checklist-fade-enter-from,
.checklist-fade-leave-to {
  opacity: 0;
}

/* Expand/collapse transition */
.checklist-expand-enter-active,
.checklist-expand-leave-active {
  transition:
    max-height 0.28s cubic-bezier(0.4, 0, 0.2, 1),
    opacity 0.2s ease;
  overflow: hidden;
  max-height: 600px;
}
.checklist-expand-enter-from,
.checklist-expand-leave-to {
  max-height: 0;
  opacity: 0;
}

/* Primary color utility (relies on CSS var --color-primary or Tailwind primary) */
.bg-primary\/8 {
  background-color: rgb(var(--color-primary, 37 99 235) / 0.08);
}
.hover\:bg-primary\/8:hover {
  background-color: rgb(var(--color-primary, 37 99 235) / 0.08);
}
</style>
