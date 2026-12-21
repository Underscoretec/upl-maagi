<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronsUpDown, LogOut } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  SidebarMenu,
  SidebarMenuAction,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from '@/components/ui/sidebar'
import { useAuthStore } from '@/features/auth/store'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'

const { t } = useI18n()
const auth = useAuthStore()
const { isMobile } = useSidebar()
const signingOut = ref(false)

const initials = computed(() =>
  (auth.user?.fullName ?? '?')
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part.charAt(0).toUpperCase())
    .join(''),
)

// The session watcher (features/auth/session.ts) then sends the user to login.
async function signOut() {
  if (signingOut.value) return
  signingOut.value = true
  try {
    await auth.logout()
  } finally {
    signingOut.value = false
  }
}
</script>

<template>
  <SidebarMenu>
    <SidebarMenuItem>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <SidebarMenuButton
            size="lg"
            class="data-[state=open]:bg-sidebar-accent"
            :aria-label="t('agency.shell.account')"
          >
            <span
              class="flex size-8 shrink-0 items-center justify-center rounded-full bg-primary text-xs font-medium text-primary-foreground"
              aria-hidden="true"
            >
              {{ initials }}
            </span>
            <span class="grid flex-1 text-left leading-tight">
              <span class="truncate font-medium">{{ auth.user?.fullName }}</span>
              <span class="truncate text-xs text-muted-foreground">{{
                auth.user?.role?.name
              }}</span>
            </span>
            <ChevronsUpDown
              class="ml-auto size-4 opacity-60 group-has-data-[sidebar=menu-action]/menu-item:hidden"
            />
          </SidebarMenuButton>
        </DropdownMenuTrigger>
        <DropdownMenuContent
          class="min-w-56 rounded-lg"
          :side="isMobile ? 'bottom' : 'right'"
          align="end"
          :side-offset="4"
        >
          <DropdownMenuLabel class="grid font-normal">
            <span class="truncate font-medium">{{ auth.user?.fullName }}</span>
            <span class="truncate text-xs text-muted-foreground">{{ auth.user?.email }}</span>
            <span v-if="auth.user?.agencyName" class="truncate text-xs text-muted-foreground">
              {{ auth.user.agencyName }}
            </span>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem :disabled="signingOut" data-testid="sign-out" @select="signOut">
            <LogOut />
            {{ t(signingOut ? 'agency.shell.signingOut' : 'agency.shell.signOut') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <!-- One-click sign-out, as in the design; hidden when collapsed to icons. -->
      <Tooltip>
        <TooltipTrigger as-child>
          <SidebarMenuAction
            class="top-1/2! -translate-y-1/2"
            :aria-label="t('agency.shell.signOut')"
            :disabled="signingOut"
            data-testid="sign-out-quick"
            @click="signOut"
          >
            <LogOut />
          </SidebarMenuAction>
        </TooltipTrigger>
        <TooltipContent>{{ t('agency.shell.signOut') }}</TooltipContent>
      </Tooltip>
    </SidebarMenuItem>
  </SidebarMenu>
</template>
