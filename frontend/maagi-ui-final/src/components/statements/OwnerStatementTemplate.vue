<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useTranslation } from 'i18next-vue'
import type { OwnerStatementData } from '@/services/ownerStatementTemplateService'
import { OwnerStatementTemplateService } from '@/services/ownerStatementTemplateService'
import { useCompanyBrandingStore } from '@/stores/companyBranding'
import type { CompanyBranding } from '@/types/companyBranding'

const { t } = useTranslation()
const brandingStore = useCompanyBrandingStore()

interface Props {
  statementData: OwnerStatementData
  /** When set, use template-specific branding (global + overrides). Otherwise use global branding. */
  templateId?: string
}

const props = defineProps<Props>()

// Company branding for header/footer (logo, name, email)
const branding = ref<CompanyBranding>({ companyName: '', logoUrl: '', email: '' })

onMounted(async () => {
  const merged = await brandingStore.getTemplateBranding(props.templateId)
  branding.value = merged
})

// Calculate summary using the service
const summary = computed(() =>
  OwnerStatementTemplateService.calculateSummary(props.statementData)
)

const statement = computed(() => props.statementData.statement)
const owner = computed(() => props.statementData.owner)
const properties = computed(() => props.statementData.properties)

// Format period display
const periodDisplay = computed(() => {
  const st = statement.value
  if (st.statement_type === 'monthly' && st.period.month && st.period.year) {
    const monthNames = [
      'Janvier', 'Février', 'Mars', 'Avril', 'Mai', 'Juin',
      'Juillet', 'Août', 'Septembre', 'Octobre', 'Novembre', 'Décembre'
    ]
    return `${monthNames[st.period.month - 1]}-${st.period.year}`
  } else if (st.statement_type === 'quarterly' && st.period.quarter && st.period.year) {
    return `Q${st.period.quarter} ${st.period.year}`
  } else if (st.statement_type === 'annual' && st.period.year) {
    return `Année ${st.period.year}`
  }
  return ''
})

// Format date (numeric for language neutrality)
const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString('fr-FR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

// Format currency
const formatAmount = (amount: number, currency: string = 'XOF') => {
  if (currency === 'XOF') {
    return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ') + ' FCFA'
  }
  return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}
</script>

<template>
  <div class="owner-statement-template bg-white">
    <!-- Header: company logo and name from branding -->
    <div class="statement-header">
      <div class="flex justify-between items-start mb-6 pb-4 border-b-4 border-primary">
        <div class="logo">
          <img
            v-if="branding.logoUrl"
            :src="branding.logoUrl"
            :alt="branding.companyName || 'Logo'"
            class="h-16 w-auto"
          />
          <div v-else class="h-16 w-24 flex items-center justify-center bg-zinc-200 text-zinc-500 text-xs rounded">
            {{ branding.companyName ? branding.companyName.slice(0, 8) : 'Logo' }}
          </div>
        </div>
        <div class="text-right text-sm">
          <div class="font-bold text-zinc-900">{{ branding.companyName || 'Company' }}</div>
          <div class="text-zinc-600">Gestion Immobilière</div>
          <div class="text-zinc-600">{{ branding.email || '' }}</div>
        </div>
      </div>

      <!-- Document Title -->
      <div class="document-title bg-black text-white text-center py-3 px-4 mb-6">
        <h1 class="text-lg font-bold">
          Relevé de compte mois de : {{ periodDisplay }}
        </h1>
      </div>

      <div class="text-center font-bold text-base mb-6">
        {{ formatDate(statement.issued_date) }}
      </div>
    </div>

    <!-- Owner Information Box -->
    <div class="info-box border border-zinc-300 p-4 mb-6">
      <table class="w-full">
        <tbody>
          <tr class="border-b border-zinc-200">
            <td class="py-2 font-semibold text-zinc-700 w-2/5">Référence du propriétaire</td>
            <td class="py-2 text-zinc-900">{{ owner.tax_info?.tax_id || statement.owner_id.substring(0, 10) }}</td>
          </tr>
          <tr class="border-b border-zinc-200">
            <td class="py-2 font-semibold text-zinc-700">Commune</td>
            <td class="py-2 text-zinc-900">{{ owner.address?.city || '-' }}</td>
          </tr>
          <tr class="border-b border-zinc-200">
            <td class="py-2 font-semibold text-zinc-700">Quartier</td>
            <td class="py-2 text-zinc-900">{{ owner.address?.region || '-' }}</td>
          </tr>
          <tr class="border-b border-zinc-200">
            <td class="py-2 font-semibold text-zinc-700">Nature du bien</td>
            <td class="py-2 text-zinc-900">{{ properties.length > 1 ? 'Terrains/Immeubles' : 'Terrain' }}</td>
          </tr>
          <tr>
            <td class="py-2 font-semibold text-zinc-700">Nombre de locataire</td>
            <td class="py-2 text-zinc-900">{{ statementData.rental_income.length }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Encaissements (Collections) Section -->
    <div class="section-title bg-black text-white py-2 px-4 font-bold text-sm mb-3">
      Encaissements
    </div>

    <div class="mb-6">
      <!-- Properties by location -->
      <div v-for="(location, index) in properties" :key="location.id" class="mb-4">
        <h3 class="font-bold text-zinc-900 mb-2">{{ location.address.city }}</h3>

        <table class="w-full border-collapse border border-zinc-300 text-xs">
          <thead>
            <tr class="bg-zinc-100">
              <th class="border border-zinc-300 px-2 py-2 text-left">#</th>
              <th class="border border-zinc-300 px-2 py-2 text-left">Nom & prénoms</th>
              <th class="border border-zinc-300 px-2 py-2 text-right">Loyer Mensuel</th>
              <th class="border border-zinc-300 px-2 py-2 text-right">Arrièrés loyer</th>
              <th class="border border-zinc-300 px-2 py-2 text-right">Loyer dû</th>
              <th class="border border-zinc-300 px-2 py-2 text-right">Montant recouvré</th>
              <th class="border border-zinc-300 px-2 py-2 text-center">Mois recouvrés</th>
              <th class="border border-zinc-300 px-2 py-2 text-right">Commission Agence</th>
              <th class="border border-zinc-300 px-2 py-2 text-right">Montant Impayés</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td class="border border-zinc-300 px-2 py-2">{{ index + 1 }}</td>
              <td class="border border-zinc-300 px-2 py-2">{{ location.title }}</td>
              <td class="border border-zinc-300 px-2 py-2 text-right font-semibold">
                {{ formatAmount(location.rental_income || 0, summary.currency) }}
              </td>
              <td class="border border-zinc-300 px-2 py-2 text-right">-</td>
              <td class="border border-zinc-300 px-2 py-2 text-right font-semibold">
                {{ formatAmount(location.rental_income || 0, summary.currency) }}
              </td>
              <td class="border border-zinc-300 px-2 py-2 text-right font-semibold">
                {{ formatAmount(location.rental_income || 0, summary.currency) }}
              </td>
              <td class="border border-zinc-300 px-2 py-2 text-center">
                {{ periodDisplay.split('-')[0] }}-{{ statement.period.year }}
              </td>
              <td class="border border-zinc-300 px-2 py-2 text-right font-semibold">
                {{ formatAmount((location.rental_income || 0) * 0.1, summary.currency) }}
              </td>
              <td class="border border-zinc-300 px-2 py-2 text-right">-</td>
            </tr>
            <!-- Total Row -->
            <tr class="bg-black text-white font-bold">
              <td colspan="2" class="border border-zinc-300 px-2 py-2">TOTAL</td>
              <td class="border border-zinc-300 px-2 py-2 text-right">
                {{ formatAmount(summary.total_rent_collected, summary.currency) }}
              </td>
              <td class="border border-zinc-300 px-2 py-2 text-right">-</td>
              <td class="border border-zinc-300 px-2 py-2 text-right">
                {{ formatAmount(summary.total_rent_collected, summary.currency) }}
              </td>
              <td class="border border-zinc-300 px-2 py-2 text-right">
                {{ formatAmount(summary.total_rent_collected, summary.currency) }}
              </td>
              <td class="border border-zinc-300 px-2 py-2 text-center">-</td>
              <td class="border border-zinc-300 px-2 py-2 text-right">
                {{ formatAmount(summary.agency_commission, summary.currency) }}
              </td>
              <td class="border border-zinc-300 px-2 py-2 text-right">-</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Autres Ressources (Other Resources) -->
    <div v-if="statementData.adjustments.filter(a => a.adjustment_type === 'credit').length > 0" class="mb-6">
      <div class="section-title bg-black text-white py-2 px-4 font-bold text-sm mb-3">
        Autres Ressources
      </div>

      <table class="w-full border-collapse border border-zinc-300 text-xs">
        <thead>
          <tr class="bg-zinc-100">
            <th class="border border-zinc-300 px-2 py-2 text-left w-12">#</th>
            <th class="border border-zinc-300 px-2 py-2 text-left">Date</th>
            <th class="border border-zinc-300 px-2 py-2 text-left">Libellé</th>
            <th class="border border-zinc-300 px-2 py-2 text-right">Montant</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="(adj, index) in statementData.adjustments.filter(a => a.adjustment_type === 'credit')"
            :key="adj.id"
            class="hover:bg-zinc-50"
          >
            <td class="border border-zinc-300 px-2 py-2">{{ index + 1 }}</td>
            <td class="border border-zinc-300 px-2 py-2">{{ adj.adjustment_date ? formatDate(adj.adjustment_date) : '' }}</td>
            <td class="border border-zinc-300 px-2 py-2">{{ adj.description }}</td>
            <td class="border border-zinc-300 px-2 py-2 text-right font-semibold">
              {{ formatAmount(adj.amount.amount, adj.amount.currency) }}
            </td>
          </tr>
          <!-- Total Row -->
          <tr class="bg-black text-white font-bold">
            <td colspan="3" class="border border-zinc-300 px-2 py-2">Total</td>
            <td class="border border-zinc-300 px-2 py-2 text-right">
              {{ formatAmount(summary.other_income, summary.currency) }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Dépenses (Expenses) -->
    <div v-if="statementData.expenses.length > 0" class="mb-6">
      <div class="section-title bg-black text-white py-2 px-4 font-bold text-sm mb-3">
        Dépenses
      </div>

      <table class="w-full border-collapse border border-zinc-300 text-xs">
        <thead>
          <tr class="bg-zinc-100">
            <th class="border border-zinc-300 px-2 py-2 text-left">Date</th>
            <th class="border border-zinc-300 px-2 py-2 text-left">Libellés</th>
            <th class="border border-zinc-300 px-2 py-2 text-right">Montant</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="expense in statementData.expenses"
            :key="expense.id"
            class="hover:bg-zinc-50"
          >
            <td class="border border-zinc-300 px-2 py-2">
              {{ formatDate(expense.expense_date || expense.created_at) }}
            </td>
            <td class="border border-zinc-300 px-2 py-2">{{ expense.description }}</td>
            <td class="border border-zinc-300 px-2 py-2 text-right font-semibold">
              {{ formatAmount(expense.amount.amount, expense.amount.currency) }}
            </td>
          </tr>
          <!-- Total Row -->
          <tr class="bg-black text-white font-bold">
            <td colspan="2" class="border border-zinc-300 px-2 py-2">Total</td>
            <td class="border border-zinc-300 px-2 py-2 text-right">
              {{ formatAmount(summary.total_expenses, summary.currency) }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Récapitulatif Général (General Summary) -->
    <div class="section-title bg-black text-white py-2 px-4 font-bold text-sm mb-3">
      Récapitulatif Général
    </div>

    <div class="summary-box bg-zinc-50 border-2 border-black p-4 mb-6">
      <table class="w-full text-sm">
        <tbody>
          <tr class="border-b border-zinc-300">
            <td class="py-2 text-zinc-700">Solde antérieur à reverser</td>
            <td class="py-2 text-right font-semibold">{{ formatAmount(summary.previous_balance, summary.currency) }}</td>
          </tr>
          <tr class="border-b border-zinc-300">
            <td class="py-2 text-zinc-700">Total loyers encaissés</td>
            <td class="py-2 text-right font-semibold">{{ formatAmount(summary.total_rent_collected, summary.currency) }}</td>
          </tr>
          <tr class="border-b border-zinc-300">
            <td class="py-2 text-zinc-700">Total autres Ressources</td>
            <td class="py-2 text-right font-semibold">{{ formatAmount(summary.other_income, summary.currency) }}</td>
          </tr>
          <tr class="border-b border-zinc-300">
            <td class="py-2 text-zinc-700">Total cautions encaissées</td>
            <td class="py-2 text-right font-semibold">-</td>
          </tr>
          <tr class="border-b border-zinc-300">
            <td class="py-2 text-zinc-700">Total dépenses</td>
            <td class="py-2 text-right font-semibold">{{ formatAmount(summary.total_expenses, summary.currency) }}</td>
          </tr>
          <!-- Final Balance Row -->
          <tr class="bg-black text-white">
            <td class="py-3 px-3 font-bold text-base">
              Solde à reverser au {{ formatDate(statement.issued_date) }}
            </td>
            <td class="py-3 px-3 text-right font-bold text-lg">
              {{ formatAmount(summary.amount_due_to_owner, summary.currency) }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Footer: use company name and email from branding -->
    <div class="statement-footer text-center text-xs text-zinc-600 mt-8 pt-4 border-t border-zinc-300">
      <p class="mb-1">Ce document est généré automatiquement par le système de gestion {{ branding.companyName || 'MAAGI' }}</p>
      <p v-if="branding.email">Pour toute question, contactez-nous à {{ branding.email }}</p>
    </div>
  </div>
</template>

<style scoped>
.owner-statement-template {
  max-width: 210mm; /* A4 width */
  margin: 0 auto;
  padding: 20mm;
  font-family: Arial, Helvetica, sans-serif;
  font-size: 10pt;
  line-height: 1.4;
  color: #333;
}

@media print {
  .owner-statement-template {
    padding: 15mm;
  }
}

.document-title {
  font-size: 14pt;
}

.section-title {
  font-size: 11pt;
}

table {
  page-break-inside: avoid;
}

.info-box table tr:last-child td {
  border-bottom: none;
}

/* Ensure proper printing */
@page {
  size: A4;
  margin: 15mm;
}
</style>

