<script setup lang="ts">
import { ref } from 'vue'
import { LogOut, UserCog } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import AccountDialog from '@/features/account/components/AccountDialog.vue'
import { useSignOut } from '@/features/auth/composables/useSignOut'
import { useAuthStore } from '@/features/auth/store'
import { initialsOf } from '@/lib/initials'

const { t } = useI18n()
const auth = useAuthStore()
const signOut = useSignOut()
const accountOpen = ref(false)
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <Button variant="ghost" size="icon" class="rounded-full" :aria-label="t('workspace.account')">
        <Avatar class="size-8 after:border-0" aria-hidden="true"
          ><AvatarFallback class="bg-primary text-xs font-medium text-primary-foreground">{{
            initialsOf(auth.user?.fullName)
          }}</AvatarFallback></Avatar
        >
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="w-56">
      <DropdownMenuLabel class="grid font-normal">
        <span class="truncate font-medium">{{ auth.user?.fullName }}</span>
        <span class="truncate text-xs text-muted-foreground">{{ auth.user?.email }}</span>
      </DropdownMenuLabel>
      <DropdownMenuSeparator />
      <DropdownMenuItem data-testid="account-settings" @select="accountOpen = true">
        <UserCog />
        {{ t('account.menuItem') }}
      </DropdownMenuItem>
      <DropdownMenuSeparator />
      <DropdownMenuItem data-testid="sign-out" @select="signOut.ask">
        <LogOut />
        {{ t('workspace.signOut') }}
      </DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>

  <AccountDialog v-model:open="accountOpen" />
  <ConfirmActionDialog
    :open="signOut.confirming.value"
    :title="t('account.signOut.title')"
    :description="t('account.signOut.description')"
    :confirm-label="t(signOut.pending.value ? 'workspace.signingOut' : 'workspace.signOut')"
    :pending="signOut.pending.value"
    @confirm="signOut.confirm"
    @cancel="signOut.cancel"
  />
</template>
