<script setup lang="ts">
/**
 * Design-system style guide (/design-system). Agency admins only, not in the navigation.
 * Internal review page: copy is English on purpose (not a product screen).
 */
import { ref } from 'vue'
import { PlusIcon, BuildingOffice2Icon, UsersIcon, TrashIcon, InboxIcon, PencilSquareIcon, ChartPieIcon, InformationCircleIcon, CreditCardIcon } from '@heroicons/vue/24/outline'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import {
  DsButton, DsIconButton, DsBadge, DsCard, DsKpiTile, DsPageHeader, DsDrawer, DsDialog, DsField, DsInput, DsEmptyState, DsTabs, DsProgressBar, DsAlert,
  DS_CATEGORY_TONES,
} from '@/shared/components/ds'

const tab = ref('all')
const tabs = [
  { value: 'all', label: 'All', count: 128, icon: UsersIcon },
  { value: 'active', label: 'Active', count: 96, icon: InformationCircleIcon },
  { value: 'pending', label: 'Pending', count: 12, icon: CreditCardIcon },
  { value: 'archived', label: 'Archived', disabled: true },
]
const kpi = ref('owners')
const drawer = ref(false)
const drawerSize = ref<'sm' | 'md' | 'lg'>('sm')
const dialog = ref(false)
const breakdown = ref(false)
function openDrawer(size: 'sm' | 'md' | 'lg') { drawerSize.value = size; drawer.value = true }
const name = ref('')
const email = ref('not-an-email')
const select = ref('b')
const loading = ref(false)
function fakeLoad() { loading.value = true; setTimeout(() => (loading.value = false), 1500) }

const palettes = [
  { name: 'primary', steps: [
    'bg-primary-50', 'bg-primary-100', 'bg-primary-200', 'bg-primary-300', 'bg-primary-400', 'bg-primary-500', 'bg-primary-600', 'bg-primary-700', 'bg-primary-800', 'bg-primary-900'] },
  { name: 'secondary', steps: [
    'bg-secondary-50', 'bg-secondary-100', 'bg-secondary-200', 'bg-secondary-300', 'bg-secondary-400', 'bg-secondary-500', 'bg-secondary-600', 'bg-secondary-700', 'bg-secondary-800', 'bg-secondary-900'] },
  { name: 'success', steps: ['bg-success-50', 'bg-success-100', 'bg-success-500', 'bg-success-600', 'bg-success-700'] },
  { name: 'warning', steps: ['bg-warning-50', 'bg-warning-100', 'bg-warning-500', 'bg-warning-600', 'bg-warning-700'] },
  { name: 'danger', steps: ['bg-danger-50', 'bg-danger-100', 'bg-danger-500', 'bg-danger-600', 'bg-danger-700'] },
  { name: 'info', steps: ['bg-info-50', 'bg-info-100', 'bg-info-200', 'bg-info-600', 'bg-info-700'] },
  { name: 'roles', steps: ['bg-line', 'bg-line-strong', 'bg-surface-muted', 'bg-surface-selected', 'bg-ink', 'bg-ink-muted', 'bg-ink-subtle'] },
]
const typeScale = [
  { cls: 'text-page-title', name: 'page-title', spec: '24 / 32, 700' },
  { cls: 'text-section-title', name: 'section-title', spec: '18 / 28, 600' },
  { cls: 'text-card-title', name: 'card-title', spec: '15 / 22, 600' },
  { cls: 'text-body', name: 'body', spec: '14 / 22, 400' },
  { cls: 'text-small', name: 'small', spec: '13 / 20, 400' },
  { cls: 'text-caption', name: 'caption', spec: '12 / 16, 500' },
]
const radii = [['rounded-sm', '6'], ['rounded-md', '8'], ['rounded-lg', '10'], ['rounded-xl', '12']]
const shadows = ['shadow-card', 'shadow-popover', 'shadow-drawer']
const selectOptions = [{ value: 'a', label: 'Option A' }, { value: 'b', label: 'Option B' }, { value: 'c', label: 'Option C' }]
const rows = [
  { ref: 'INV-2026-0041', name: 'Marie Dupont', amount: 1250000, tone: 'success' as const, status: 'Paid' },
  { ref: 'INV-2026-0042', name: 'Kofi Mensah', amount: 380500, tone: 'warning' as const, status: 'Due soon' },
  { ref: 'INV-2026-0043', name: 'Awa Diallo', amount: 92000, tone: 'danger' as const, status: 'Overdue' },
]
</script>

<template>
  <main class="mx-auto max-w-6xl space-y-10 px-6 py-8">
    <DsPageHeader title="MAAGI design system" subtitle="Tokens and components. Source: docs/design/maagi-design-system.md">
      <template #actions>
        <DsButton variant="secondary" @click="openDrawer('sm')">Open drawer</DsButton>
        <DsButton variant="secondary" @click="dialog = true">Open dialog</DsButton>
      </template>
    </DsPageHeader>

    <section aria-labelledby="ds-type">
      <h2 id="ds-type" class="text-section-title mb-4 text-ink">Typography (Inter variable)</h2>
      <DsCard>
        <div class="space-y-3">
          <p v-for="t in typeScale" :key="t.name" class="flex flex-wrap items-baseline gap-x-6">
            <span class="w-40 flex-none text-caption text-secondary-500">{{ t.name }} &middot; {{ t.spec }}</span>
            <span :class="[t.cls, 'text-ink']">Résidence Les Palmiers, Abidjan</span>
          </p>
          <p class="flex flex-wrap items-baseline gap-x-6 border-t border-line pt-3">
            <span class="w-40 flex-none text-caption text-secondary-500">tabular-nums</span>
            <span class="tabular-nums text-body text-ink">1 250 000 &middot; 380 500 &middot; 92 000 &middot; 1 111 111</span>
          </p>
          <p class="flex flex-wrap items-baseline gap-x-6">
            <span class="w-40 flex-none text-caption text-secondary-500">proportional</span>
            <span class="text-body text-ink">1 250 000 &middot; 380 500 &middot; 92 000 &middot; 1 111 111</span>
          </p>
        </div>
      </DsCard>
    </section>

    <section aria-labelledby="ds-colours">
      <h2 id="ds-colours" class="text-section-title mb-4 text-ink">Colours</h2>
      <DsCard>
        <div class="space-y-4">
          <div v-for="p in palettes" :key="p.name">
            <p class="mb-1.5 text-caption text-secondary-500">{{ p.name }}</p>
            <div class="flex flex-wrap gap-1.5">
              <span v-for="c in p.steps" :key="c" class="h-10 w-14 rounded-md border border-line" :class="c" :title="c" />
            </div>
          </div>
          <div>
            <p class="mb-1.5 text-caption text-secondary-500">Categorical tints (background / foreground)</p>
            <div class="flex flex-wrap gap-2">
              <DsBadge v-for="t in DS_CATEGORY_TONES" :key="t" :tone="t">{{ t }}</DsBadge>
            </div>
          </div>
        </div>
      </DsCard>
    </section>

    <section aria-labelledby="ds-tokens">
      <h2 id="ds-tokens" class="text-section-title mb-4 text-ink">Radius, shadow, control height</h2>
      <DsCard>
        <div class="flex flex-wrap items-end gap-6">
          <div v-for="r in radii" :key="r[0]" class="text-center">
            <div class="h-16 w-16 border border-line-strong bg-surface-muted" :class="r[0]" />
            <p class="mt-1 text-caption text-secondary-500">{{ r[1] }} px</p>
          </div>
          <div v-for="s in shadows" :key="s" class="text-center">
            <div class="h-16 w-24 rounded-xl bg-white" :class="s" />
            <p class="mt-2 text-caption text-secondary-500">{{ s }}</p>
          </div>
          <div class="text-center">
            <div class="h-control w-24 rounded-lg border border-line bg-white" />
            <p class="mt-1 text-caption text-secondary-500">h-control 44</p>
          </div>
          <div class="text-center">
            <div class="h-control-sm w-24 rounded-lg border border-line bg-white" />
            <p class="mt-1 text-caption text-secondary-500">h-control-sm 36</p>
          </div>
        </div>
      </DsCard>
    </section>

    <section aria-labelledby="ds-buttons">
      <h2 id="ds-buttons" class="text-section-title mb-4 text-ink">Buttons</h2>
      <DsCard>
        <div class="space-y-4">
          <div class="flex flex-wrap items-center gap-3">
            <DsButton><template #icon><PlusIcon /></template>Primary</DsButton>
            <DsButton variant="secondary">Secondary</DsButton>
            <DsButton variant="ghost">Ghost</DsButton>
            <DsButton variant="danger"><template #icon><TrashIcon /></template>Danger</DsButton>
            <DsButton disabled>Disabled</DsButton>
            <DsButton :loading="loading" @click="fakeLoad">Loading (click)</DsButton>
          </div>
          <div class="flex flex-wrap items-center gap-3">
            <DsButton size="sm">Small primary</DsButton>
            <DsButton size="sm" variant="secondary">Small secondary</DsButton>
            <DsButton size="sm" variant="ghost">Small ghost</DsButton>
            <DsIconButton label="Edit"><PencilSquareIcon /></DsIconButton>
            <DsIconButton label="Edit" variant="secondary" size="sm"><PencilSquareIcon /></DsIconButton>
          </div>
        </div>
      </DsCard>
    </section>

    <section aria-labelledby="ds-badges">
      <h2 id="ds-badges" class="text-section-title mb-4 text-ink">Badges and pills</h2>
      <DsCard>
        <div class="flex flex-wrap items-center gap-2">
          <DsBadge dot>Neutral</DsBadge>
          <DsBadge tone="info" dot>Info</DsBadge>
          <DsBadge tone="success" dot>Success</DsBadge>
          <DsBadge tone="warning" dot>Warning</DsBadge>
          <DsBadge tone="danger" dot>Danger</DsBadge>
          <DsBadge tone="success" size="sm">Small</DsBadge>
        </div>
      </DsCard>
    </section>

    <section aria-labelledby="ds-kpi">
      <h2 id="ds-kpi" class="text-section-title mb-4 text-ink">KPI tiles (click to select)</h2>
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <DsKpiTile label="Owners" :value="128" hint="+4 this month" interactive :selected="kpi === 'owners'" @select="kpi = 'owners'">
          <template #icon><UsersIcon class="h-5 w-5" /></template>
        </DsKpiTile>
        <DsKpiTile label="Properties" :value="342" interactive :selected="kpi === 'props'" @select="kpi = 'props'">
          <template #icon><BuildingOffice2Icon class="h-5 w-5" /></template>
        </DsKpiTile>
        <DsKpiTile label="Collected" value="12 480 000" hint="FCFA" interactive :selected="kpi === 'coll'" @select="kpi = 'coll'" />
        <DsKpiTile label="Static tile" :value="7" />
      </div>
      <h3 class="mb-2 mt-6 text-card-title text-ink">Action tile and compact strip</h3>
      <p class="mb-3 text-small text-secondary-500">The action tile has no value (icon, label, chevron). With <code>compact="mobile"</code> the strip is one scrollable row under 640 px; resize to check.</p>
      <div class="-mx-1 flex gap-3 overflow-x-auto px-1 pb-1 sm:mx-0 sm:grid sm:grid-cols-2 sm:overflow-visible sm:px-0 lg:grid-cols-4">
        <DsKpiTile label="All" :value="128" interactive compact="mobile" :selected="kpi === 'owners'" @select="kpi = 'owners'">
          <template #icon><UsersIcon class="h-5 w-5" /></template>
        </DsKpiTile>
        <DsKpiTile label="Active" :value="96" interactive compact="mobile" :selected="kpi === 'props'" @select="kpi = 'props'" />
        <DsKpiTile label="Inactive" :value="32" interactive compact="mobile" :selected="kpi === 'coll'" @select="kpi = 'coll'" />
        <DsKpiTile action compact="mobile" label="Owner breakdown" short-label="Breakdown" :selected="breakdown" aria-haspopup="dialog" :aria-expanded="breakdown" @select="breakdown = !breakdown">
          <template #icon><ChartPieIcon class="h-5 w-5" /></template>
        </DsKpiTile>
      </div>
    </section>

    <section aria-labelledby="ds-forms">
      <h2 id="ds-forms" class="text-section-title mb-4 text-ink">Form fields</h2>
      <DsCard title="Owner details" subtitle="DsField + DsInput + SelectMenu (the DS select)">
        <template #actions><DsButton size="sm" variant="secondary">Edit</DsButton></template>
        <div class="grid gap-4 md:grid-cols-3">
          <DsField label="Full name" hint="As on the ID document" required><DsInput v-model="name" placeholder="Marie Dupont" /></DsField>
          <DsField label="Email" error="Enter a valid email address"><DsInput v-model="email" type="email" /></DsField>
          <DsField label="Type" v-slot="{ id }"><SelectMenu :id="id" v-model="select" :options="selectOptions" /></DsField>
        </div>
        <template #footer><div class="flex justify-end gap-2"><DsButton variant="ghost">Cancel</DsButton><DsButton>Save</DsButton></div></template>
      </DsCard>
    </section>

    <section aria-labelledby="ds-tabs">
      <h2 id="ds-tabs" class="text-section-title mb-4 text-ink">Tabs and table</h2>
      <DsCard padding="none">
        <div class="px-5 pt-2"><DsTabs v-model="tab" :tabs="tabs" aria-label="Demo tabs" /></div>
        <div class="overflow-x-auto">
          <table class="min-w-full text-left text-small">
            <thead class="bg-surface-muted text-caption uppercase tracking-wide text-secondary-500">
              <tr><th class="px-5 py-3 font-semibold">Reference</th><th class="px-5 py-3 font-semibold">Renter</th><th class="px-5 py-3 text-right font-semibold">Amount (FCFA)</th><th class="px-5 py-3 font-semibold">Status</th></tr>
            </thead>
            <tbody class="divide-y divide-line">
              <tr v-for="r in rows" :key="r.ref" class="hover:bg-surface-muted">
                <td class="px-5 py-3 font-medium text-ink">{{ r.ref }}</td>
                <td class="px-5 py-3 text-secondary-700">{{ r.name }}</td>
                <td class="px-5 py-3 text-right tabular-nums text-ink">{{ r.amount.toLocaleString('fr-FR') }}</td>
                <td class="px-5 py-3"><DsBadge :tone="r.tone" dot>{{ r.status }}</DsBadge></td>
              </tr>
            </tbody>
          </table>
        </div>
      </DsCard>
    </section>

    <section aria-labelledby="ds-progress">
      <h2 id="ds-progress" class="text-section-title mb-4 text-ink">Progress bar and alert</h2>
      <div class="space-y-4">
        <DsCard>
          <div class="space-y-2">
            <div class="flex items-baseline justify-between"><span class="text-card-title text-ink">98 of 143 eligible properties verified</span><span class="text-card-title tabular-nums text-success-700">68.5 %</span></div>
            <DsProgressBar label="98 verified, 12 in review, 25 missing, 8 without a file" :total="143" :segments="[{ value: 98, tone: 'success', label: 'Verified' }, { value: 12, tone: 'warning', label: 'In review' }, { value: 25, tone: 'neutral', label: 'Missing' }, { value: 8, tone: 'danger', label: 'No file' }]" />
          </div>
        </DsCard>
        <DsAlert title="8 eligible properties have no annual file for 2026">
          Review them to create the missing files.
          <template #actions><DsButton size="sm" variant="secondary">Review</DsButton></template>
        </DsAlert>
        <DsAlert tone="danger" title="1 declaration was returned by the tax office" />
      </div>
    </section>

    <section aria-labelledby="ds-empty">
      <h2 id="ds-empty" class="text-section-title mb-4 text-ink">Empty state</h2>
      <DsCard>
        <DsEmptyState title="No owners yet" description="Add your first owner to start managing their properties.">
          <template #icon><InboxIcon class="h-6 w-6" /></template>
          <template #actions><DsButton><template #icon><PlusIcon /></template>Add owner</DsButton></template>
        </DsEmptyState>
      </DsCard>
    </section>

    <DsDrawer v-model="drawer" title="Filters" subtitle="Narrow the list" :size="drawerSize" testid="demo-drawer" close-label="Close">
      <div class="space-y-4">
        <DsField label="Name"><DsInput v-model="name" /></DsField>
        <DsField label="Type" v-slot="{ id }"><SelectMenu :id="id" v-model="select" :options="selectOptions" /></DsField>
      </div>
      <div class="mt-4 flex gap-2">
        <DsButton size="sm" variant="secondary" @click="drawerSize = 'sm'">400</DsButton>
        <DsButton size="sm" variant="secondary" @click="drawerSize = 'md'">440</DsButton>
        <DsButton size="sm" variant="secondary" @click="drawerSize = 'lg'">560</DsButton>
      </div>
      <template #footer>
        <DsButton variant="ghost" @click="drawer = false">Reset</DsButton>
        <DsButton @click="drawer = false">Apply</DsButton>
      </template>
    </DsDrawer>

    <DsDialog v-model:open="dialog" title="Add to group" subtitle="3 owners selected" testid="demo-dialog" close-label="Close">
      <DsField label="Group" v-slot="{ id }"><SelectMenu :id="id" v-model="select" :options="selectOptions" /></DsField>
      <template #footer>
        <DsButton variant="secondary" @click="dialog = false">Cancel</DsButton>
        <DsButton @click="dialog = false">Add</DsButton>
      </template>
    </DsDialog>
  </main>
</template>
