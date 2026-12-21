<script setup lang="ts">
import { ref } from 'vue'
import { LogOut } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuthStore } from '@/features/auth/store'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'

const { t } = useI18n()
const auth = useAuthStore()
const signingOut = ref(false)

const initials = () =>
  (auth.user?.fullName ?? '?')
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part.charAt(0).toUpperCase())
    .join('')

// The session watcher (features/auth/session.ts) sends the user to the login page.
async function signOut() {
  signingOut.value = true
  try {
    await auth.logout()
  } finally {
    signingOut.value = false
  }
}
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <Button variant="ghost" size="icon" class="rounded-full" :aria-label="t('workspace.account')">
        <Avatar class="size-8 after:border-0" aria-hidden="true"
          ><AvatarFallback class="bg-primary text-xs font-medium text-primary-foreground">{{
            initials()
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
      <DropdownMenuItem :disabled="signingOut" data-testid="sign-out" @select="signOut">
        <LogOut />
        {{ t(signingOut ? 'workspace.signingOut' : 'workspace.signOut') }}
      </DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
