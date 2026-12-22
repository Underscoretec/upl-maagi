<script setup lang="ts">
import { ref } from 'vue'
import { ChevronsUpDown, LogOut, UserCog } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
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
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import AccountDialog from '@/features/account/components/AccountDialog.vue'
import { useSignOut } from '@/features/auth/composables/useSignOut'
import { useAuthStore } from '@/features/auth/store'
import { initialsOf } from '@/lib/initials'

const { t } = useI18n()
const auth = useAuthStore()
const { isMobile } = useSidebar()
const signOut = useSignOut()
const accountOpen = ref(false)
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
              {{ initialsOf(auth.user?.fullName) }}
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
          <DropdownMenuItem data-testid="account-settings" @select="accountOpen = true">
            <UserCog />
            {{ t('account.menuItem') }}
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem data-testid="sign-out" @select="signOut.ask">
            <LogOut />
            {{ t('agency.shell.signOut') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <!-- One-click sign-out, as in the design; hidden when collapsed to icons. -->
      <Tooltip>
        <TooltipTrigger as-child>
          <SidebarMenuAction
            class="top-1/2! -translate-y-1/2"
            :aria-label="t('agency.shell.signOut')"
            data-testid="sign-out-quick"
            @click="signOut.ask"
          >
            <LogOut />
          </SidebarMenuAction>
        </TooltipTrigger>
        <TooltipContent>{{ t('agency.shell.signOut') }}</TooltipContent>
      </Tooltip>
    </SidebarMenuItem>
  </SidebarMenu>

  <AccountDialog v-model:open="accountOpen" />
  <ConfirmActionDialog
    :open="signOut.confirming.value"
    :title="t('account.signOut.title')"
    :description="t('account.signOut.description')"
    :confirm-label="t(signOut.pending.value ? 'agency.shell.signingOut' : 'agency.shell.signOut')"
    :pending="signOut.pending.value"
    @confirm="signOut.confirm"
    @cancel="signOut.cancel"
  />
</template>
