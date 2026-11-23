<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Plus, UserCheck } from 'lucide-vue-next'
import PageHeader from '@/components/ui/PageHeader.vue'
import { maintenanceApi, type Contractor } from '@/services/maintenanceApi'

const { t } = useTranslation()
const isLoading = ref(false)
const contractors = ref<Contractor[]>([])
const searchQuery = ref('')
const showCreate = ref(false)
const isSaving = ref(false)
const form = ref({
  name: '',
  email: '',
  phone: '',
  company: '',
  specialization: '',
})

const breadcrumbItems = computed(() => [
  { label: t('maintenance.title', 'Maintenance'), path: '/maintenance/requests' },
  { label: t('maintenance.contractors.title', 'Contractors') },
])

const filteredContractors = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return contractors.value
  return contractors.value.filter((c) =>
    `${c.name} ${c.company || ''} ${c.email} ${c.specialization || ''}`.toLowerCase().includes(q),
  )
})

const loadContractors = async () => {
  isLoading.value = true
  try {
    const res = await maintenanceApi.listContractors({ page: 1, page_size: 200 })
    contractors.value = res.contractors || []
  } finally {
    isLoading.value = false
  }
}

const createContractor = async () => {
  if (!form.value.name || !form.value.email || !form.value.phone) return
  isSaving.value = true
  try {
    await maintenanceApi.createContractor({
      name: form.value.name,
      email: form.value.email,
      phone: form.value.phone,
      company: form.value.company || undefined,
      specialization: form.value.specialization || undefined,
    })
    showCreate.value = false
    form.value = { name: '', email: '', phone: '', company: '', specialization: '' }
    await loadContractors()
  } finally {
    isSaving.value = false
  }
}

onMounted(loadContractors)
</script>

<template>
  <div class="bg-zinc-50 text-foreground">
    <div class="max-w-7xl mx-auto space-y-6">
      <PageHeader
        :title="t('contractors.title', 'Contractors')"
        :description="t('contractors.description', 'Manage contractors for maintenance assignments.')"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <button class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-zinc-900 text-white text-sm font-medium" @click="showCreate = true">
            <Plus class="w-4 h-4" /> {{ t('contractors.addContractor', 'Add contractor') }}
          </button>
        </template>
      </PageHeader>

      <div class="rounded-xl border border-zinc-100 bg-white p-4">
        <input
          v-model="searchQuery"
          type="text"
          :placeholder="t('contractors.searchPlaceholder', 'Search contractors...')"
          class="w-full px-3 py-2 rounded-lg border border-zinc-200 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
        />
      </div>

      <div class="rounded-2xl border border-zinc-100 bg-white overflow-hidden">
        <div v-if="isLoading" class="p-6 text-sm text-zinc-500">{{ t('contractors.loading', 'Loading contractors...') }}</div>
        <div v-else-if="!filteredContractors.length" class="p-8 text-center text-zinc-500">
          <UserCheck class="w-10 h-10 mx-auto mb-2 text-zinc-300" />
          {{ t('contractors.empty', 'No contractors found.') }}
        </div>
        <table v-else class="w-full">
          <thead class="bg-zinc-50/50 border-b border-zinc-100">
            <tr>
              <th class="px-6 py-3 text-left text-[10px] uppercase tracking-wider text-zinc-500">{{ t('contractors.table.contractor', 'Contractor') }}</th>
              <th class="px-6 py-3 text-left text-[10px] uppercase tracking-wider text-zinc-500">{{ t('contractors.table.company', 'Company') }}</th>
              <th class="px-6 py-3 text-left text-[10px] uppercase tracking-wider text-zinc-500">{{ t('contractors.table.specialization', 'Specialization') }}</th>
              <th class="px-6 py-3 text-left text-[10px] uppercase tracking-wider text-zinc-500">{{ t('contractors.table.status', 'Status') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="c in filteredContractors" :key="c.id">
              <td class="px-6 py-3">
                <p class="font-medium">{{ c.name }}</p>
                <p class="text-xs text-muted-foreground">{{ c.email }} · {{ c.phone }}</p>
              </td>
              <td class="px-6 py-3 text-sm">{{ c.company || '—' }}</td>
              <td class="px-6 py-3 text-sm">{{ c.specialization || '—' }}</td>
              <td class="px-6 py-3 text-sm capitalize">{{ c.status }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <div v-if="showCreate" class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50 p-4" @click.self="showCreate = false">
      <div class="bg-card border border-border rounded-xl p-6 max-w-lg w-full">
        <h2 class="text-xl font-semibold mb-4">{{ t('contractors.create.title', 'Create contractor') }}</h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <input v-model="form.name" :placeholder="t('contractors.create.namePlaceholder', 'Name *')" class="px-3 py-2 rounded-lg border border-zinc-200 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" />
          <input v-model="form.email" :placeholder="t('contractors.create.emailPlaceholder', 'Email *')" class="px-3 py-2 rounded-lg border border-zinc-200 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" />
          <input v-model="form.phone" :placeholder="t('contractors.create.phonePlaceholder', 'Phone *')" class="px-3 py-2 rounded-lg border border-zinc-200 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" />
          <input v-model="form.company" :placeholder="t('contractors.create.companyPlaceholder', 'Company')" class="px-3 py-2 rounded-lg border border-zinc-200 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" />
          <input v-model="form.specialization" :placeholder="t('contractors.create.specializationPlaceholder', 'Specialization')" class="px-3 py-2 rounded-lg border border-zinc-200 bg-white text-sm sm:col-span-2 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" />
        </div>
        <div class="flex gap-3 mt-5">
          <button class="flex-1 px-4 py-2 rounded-lg border border-zinc-200 text-sm" @click="showCreate = false">{{ t('contractors.create.cancel', 'Cancel') }}</button>
          <button class="flex-1 px-4 py-2 rounded-lg bg-zinc-900 text-white text-sm disabled:opacity-50" :disabled="isSaving || !form.name || !form.email || !form.phone" @click="createContractor">
            {{ isSaving ? t('contractors.create.saving', 'Saving...') : t('contractors.create.submit', 'Create') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
