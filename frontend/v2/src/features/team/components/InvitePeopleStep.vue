<script setup lang="ts">
import { X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { LOCALE_NAMES, SUPPORTED_LOCALES } from '@/i18n'
import { roleLabel } from '../display'
import type { InvitePerson } from '../invite'
import type { ApiRole } from '../types'

/** Step 2: a role and a language for each address, and the optional names. */
defineProps<{ people: InvitePerson[]; roles: ApiRole[] }>()
const emit = defineEmits<{ remove: [index: number] }>()

const { t, te, tm, rt } = useI18n()

/** What the old dialog says each role may do; none for roles it did not describe. */
const permissions = (slug: string) =>
  te(`team.rolePermissions.${slug}.0`) ? (tm(`team.rolePermissions.${slug}`) as string[]) : []
</script>

<template>
  <div class="grid gap-4">
    <p>{{ t('team.inviteDialog.rolesHelp') }}</p>
    <p class="text-xs text-muted-foreground">{{ t('team.inviteDialog.namesHelp') }}</p>

    <fieldset
      v-for="(person, index) in people"
      :key="person.email"
      class="grid min-w-0 gap-4 border-t pt-4 first-of-type:border-t-0 first-of-type:pt-0"
      data-testid="invite-person"
    >
      <legend class="sr-only">{{ person.email }}</legend>
      <div class="flex items-center justify-between gap-2">
        <p class="min-w-0 truncate text-sm font-medium" :title="person.email">{{ person.email }}</p>
        <Button
          v-if="people.length > 1"
          type="button"
          variant="ghost"
          size="icon-sm"
          :aria-label="t('team.inviteDialog.remove', { email: person.email })"
          data-testid="invite-remove"
          @click="emit('remove', index)"
        >
          <X />
        </Button>
      </div>

      <div class="grid items-start gap-4 sm:grid-cols-2">
        <FormField v-slot="{ componentField }" :name="`people[${index}].firstName`">
          <FormItem>
            <FormLabel>{{ t('team.inviteDialog.firstName') }}</FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                maxlength="100"
                :placeholder="t('team.inviteDialog.firstNamePlaceholder')"
                v-bind="componentField"
              />
            </FormControl>
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" :name="`people[${index}].lastName`">
          <FormItem>
            <FormLabel>{{ t('team.inviteDialog.lastName') }}</FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                maxlength="100"
                :placeholder="t('team.inviteDialog.lastNamePlaceholder')"
                v-bind="componentField"
              />
            </FormControl>
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" :name="`people[${index}].role`">
          <FormItem>
            <FormLabel>
              {{ t('team.inviteDialog.role') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <NativeSelect
                class="w-full"
                aria-required="true"
                data-testid="invite-role"
                v-bind="componentField"
              >
                <NativeSelectOption value="">{{
                  t('team.inviteDialog.selectRole')
                }}</NativeSelectOption>
                <NativeSelectOption v-for="role in roles" :key="role.slug" :value="role.slug">
                  {{ roleLabel(t, te, role) }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" :name="`people[${index}].locale`">
          <FormItem>
            <FormLabel>{{ t('team.inviteDialog.locale') }}</FormLabel>
            <FormControl>
              <NativeSelect class="w-full" data-testid="invite-locale" v-bind="componentField">
                <NativeSelectOption v-for="code in SUPPORTED_LOCALES" :key="code" :value="code">
                  {{ LOCALE_NAMES[code] }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
          </FormItem>
        </FormField>
      </div>

      <div v-if="permissions(person.role).length" class="rounded-md bg-muted/50 p-2 text-xs">
        <p class="font-medium">{{ t('team.inviteDialog.permissions') }}</p>
        <ul class="list-disc pl-4 text-muted-foreground">
          <li v-for="(line, n) in permissions(person.role)" :key="n">{{ rt(line) }}</li>
        </ul>
      </div>
    </fieldset>
  </div>
</template>
