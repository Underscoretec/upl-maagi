<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useToast } from '@/composables/useToast'
import { useTemplateCustomization } from '@/composables/useTemplateCustomization'
import type { ToggleableSection } from '@/composables/useTemplateCustomization'
import { getTemplateVariants, type TemplateVariant } from '@/data/templateVariants'
import { documentApi } from '@/services/documentApi'
import { brandService } from '@/services/brandService'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import Button from '@/components/ui/Button.vue'
import TemplateCustomizationSidebar from '@/components/templates/TemplateCustomizationSidebar.vue'
import { Loader2, ArrowLeft, Palette, Upload, FileCode, Info, X } from 'lucide-vue-next'
import Handlebars from 'handlebars'
import { registerDocumentHandlebarsHelpers } from '@/utils/handlebarsHelpers'
import { useAuthStore } from '@/stores/auth'

registerDocumentHandlebarsHelpers()

const { t, i18next } = useTranslation()
const router = useRouter()
const toast = useToast()
const authStore = useAuthStore()

// State machine
type PageState = 'browsing' | 'customizing' | 'saving' | 'done'
const state = ref<PageState>('browsing')

// Data
const allVariants = ref<TemplateVariant[]>([])
const isLoading = ref(true)
const selectedDocType = ref('all')
const selectedVariant = ref<TemplateVariant | null>(null)
const previewVariant = ref<TemplateVariant | null>(null)

// Document type tabs — matches backend document_type values
const docTypes = computed(() => [
  { value: 'all', label: t('templates.docType.all', 'All') },
  { value: 'invoice', label: t('templates.docType.invoice', 'Invoice') },
  { value: 'receipt', label: t('templates.docType.receipt', 'Receipt') },
  { value: 'lease', label: t('templates.docType.lease', 'Lease') },
  { value: 'statement', label: t('templates.docType.statement', 'Statement') },
  { value: 'notice', label: t('templates.docType.notice', 'Notice') },
  { value: 'letter', label: t('templates.docType.letter', 'Letter') },
  { value: 'contract', label: t('templates.docType.contract', 'Contract') },
  { value: 'report', label: t('templates.docType.report', 'Report') },
  { value: 'work_order', label: t('templates.docType.work_order', 'Work Order') },
  { value: 'inspection', label: t('templates.docType.inspection', 'Inspection') },
  { value: 'proposal_invoice', label: t('templates.docType.proposal_invoice', 'Proposal') },
  { value: 'termination', label: t('templates.docType.termination', 'Termination') },
  { value: 'renewal', label: t('templates.docType.renewal', 'Renewal') },
])

// Filtered variants
const filteredVariants = computed(() => {
  if (selectedDocType.value === 'all') return allVariants.value
  return allVariants.value.filter(v => v.category === selectedDocType.value)
})

// Template customization
const rawHtml = computed(() => selectedVariant.value?.template || '')
const toggleableSections = computed<ToggleableSection[]>(() =>
  (selectedVariant.value as TemplateVariant & { toggleableSections?: ToggleableSection[] })?.toggleableSections || []
)
const customization = useTemplateCustomization(rawHtml, toggleableSections.value)

// Minimal default templates used to generate gallery variants
const defaultTemplates: Record<string, string> = {
  invoice: '<!doctype html><html><head><style>body{font-family:Inter,sans-serif;margin:0;padding:40px;color:#1a1a1a}h1{font-size:24px;margin:0 0 20px}</style></head><body><h1>INVOICE</h1><div class="company-info"></div><div class="bill-to"></div><table style="width:100%;border-collapse:collapse"><thead><tr><th style="text-align:left;padding:8px;border-bottom:2px solid #e5e5e5">Description</th><th style="text-align:right;padding:8px;border-bottom:2px solid #e5e5e5">Amount</th></tr></thead><tbody><tr><td style="padding:8px;border-bottom:1px solid #f0f0f0">{{description}}</td><td style="text-align:right;padding:8px;border-bottom:1px solid #f0f0f0">{{amount}}</td></tr></tbody></table><div style="margin-top:20px;text-align:right;font-size:18px;font-weight:600">Total: {{total}}</div></body></html>',
  receipt: '<!doctype html><html><head><style>body{font-family:Inter,sans-serif;margin:0;padding:40px;color:#1a1a1a}h1{font-size:24px;margin:0 0 20px}</style></head><body><h1>RECEIPT</h1><div class="company-info"></div><div class="payment-details"></div><table style="width:100%;border-collapse:collapse"><thead><tr><th style="text-align:left;padding:8px;border-bottom:2px solid #e5e5e5">Description</th><th style="text-align:right;padding:8px;border-bottom:2px solid #e5e5e5">Amount</th></tr></thead><tbody><tr><td style="padding:8px">{{description}}</td><td style="text-align:right;padding:8px">{{amount}}</td></tr></tbody></table></body></html>',
  lease: '<!doctype html><html><head><style>body{font-family:Inter,sans-serif;margin:0;padding:40px;color:#1a1a1a}h1{font-size:24px;margin:0 0 20px}</style></head><body><h1>LEASE AGREEMENT</h1><div class="parties"></div><div class="property-details"></div><div class="terms"></div></body></html>',
  notice: '<!doctype html><html><head><style>body{font-family:Inter,sans-serif;margin:0;padding:40px;color:#1a1a1a}h1{font-size:24px;margin:0 0 20px}</style></head><body><h1>NOTICE</h1><div class="notice-details"></div><div class="content"></div></body></html>',
  statement: '<!doctype html><html><head><style>body{font-family:Inter,sans-serif;margin:0;padding:40px;color:#1a1a1a}h1{font-size:24px;margin:0 0 20px}</style></head><body><h1>STATEMENT</h1><div class="company-info"></div><div class="owner-info"></div><div class="summary"></div></body></html>',
}

// Load variants on mount
onMounted(async () => {
  isLoading.value = true
  try {
    // Load local variants from base templates
    const localVariants = await getTemplateVariants(defaultTemplates)

    // Also try loading backend templates
    try {
      const response = await documentApi.listTemplates()
      const backendTemplates: TemplateVariant[] = (response.templates || []).map((tmpl) => ({
        id: tmpl.id || tmpl.template_id || '',
        name: tmpl.name || '',
        category: tmpl.document_type || 'invoice',
        template: tmpl.html_template || '',
        description: tmpl.description || '',
      }))
      allVariants.value = [...localVariants, ...backendTemplates]
    } catch {
      allVariants.value = localVariants
    }
  } catch (err) {
    console.error('Failed to load template variants:', err)
    allVariants.value = []
  } finally {
    isLoading.value = false
  }

  // Load brand settings
  try {
    const brand = await brandService.getMergedBrandSettings()
    brandData.value = brand as unknown as Record<string, unknown>
    customization.initFromBrand(brand as unknown as { company_name?: string; primary_color?: string; logo_url?: string; font_family?: string })
  } catch { /* use defaults */ }
})

// Branding data for previews
const brandData = ref<Record<string, unknown>>({})

// Get current language
const currentLang = computed(() => i18next?.language?.startsWith('fr') ? 'fr' : 'en')

// Rich mock data per document type + language
function getMockData(category: string): Record<string, unknown> {
  const isFr = currentLang.value === 'fr'
  const orgName = (brandData.value.companyName as string) || (brandData.value.company_name as string) || ''
  const brand = brandData.value

  const branding = {
    company_name: orgName,
    companyName: orgName,
    logo_url: (brand.logo_url as string) || (brand.logoUrl as string) || '',
    logoUrl: (brand.logoUrl as string) || (brand.logo_url as string) || '',
    primaryColor: (brand.primaryColor as string) || '#2563EB',
    primary_color: (brand.primaryColor as string) || '#2563EB',
    secondaryColor: (brand.secondaryColor as string) || '#1D4ED8',
    email: (brand.email as string) || 'contact@urbannest.com',
    phone: (brand.phone as string) || '+225 07 00 00 00',
    address: (brand.address as string) || (isFr ? '10 Rue des Jardins' : '10 Garden Street'),
    city: (brand.city as string) || 'Abidjan',
    state: (brand.state as string) || '',
    zipCode: (brand.zipCode as string) || '',
    footerText: (brand.footerText as string) || '',
    website: (brand.website as string) || 'www.urbannest.com',
  }

  const base = {
    branding,
    brand: branding,
    metadata: { language: currentLang.value },
    language: currentLang.value,
  }

  switch (category) {
    case 'invoice':
      return {
        ...base,
        data: {
          invoiceNumber: 'INV-2026-001234',
          invoiceDate: '2026-03-15',
          dueDate: '2026-04-01',
          period: isFr ? 'Mars 2026' : 'March 2026',
          status: isFr ? 'En attente' : 'Pending',
          city: 'Abidjan',
          currency: 'XOF',
          currencyLabel: 'FCFA',
          monthlyRentFormatted: '400 000 FCFA',
          monthlyRentNum: '400 000',
          totalFormatted: '400 000 FCFA',
          totalNum: '400 000',
          totalRentFormatted: '400 000 FCFA',
          totalRentNum: '400 000',
          totalChargesFormatted: '0 FCFA',
          totalChargesNum: '0',
          totalPenaltiesFormatted: '0 FCFA',
          totalPenaltiesNum: '0',
          totalInWords: isFr ? 'quatre cent mille francs CFA' : 'four hundred thousand CFA francs',
          total: 400000,
          subtotal: 400000,
          tenant: { name: isFr ? 'Jean Koné' : 'John Smith', code: 'R-8K2X1', phone: '+225 07 12 34 56', email: 'john@email.com' },
          customer: { name: isFr ? 'Jean Koné' : 'John Smith', email: 'john@email.com', phone: '+225 07 12 34 56' },
          renter: { name: isFr ? 'Jean Koné' : 'John Smith', email: 'john@email.com' },
          property: {
            ownerCode: 'P-8X5UC',
            type: 'Villa',
            location: isFr ? 'Cocody, Abidjan, Côte d\'Ivoire' : 'Cocody, Abidjan, Ivory Coast',
            contractCode: 'LSE-20260115-abc123',
            startDate: '2026-01-15',
            duration: isFr ? '12 mois' : '12 months',
            monthlyRent: 400000,
            charges: 0,
            paymentMode: isFr ? 'Virement bancaire' : 'Bank Transfer',
            address: isFr ? '15 Rue des Palmiers, Cocody' : '15 Palm Street, Cocody',
            city: 'Abidjan',
            unit: 'A-201',
          },
          items: [
            { label: isFr ? 'Loyer Mars 2026' : 'Rent for Mar 2026', rent: 400000, charges: 0, penalties: 0, total: 400000, rentFormatted: '400 000 FCFA', chargesFormatted: '0 FCFA', penaltiesFormatted: '0 FCFA', totalFormatted: '400 000 FCFA', rentNum: '400 000', chargesNum: '0', penaltiesNum: '0', totalNum: '400 000', name: isFr ? 'Loyer Mars 2026' : 'Rent for Mar 2026', description: isFr ? 'Loyer mensuel' : 'Monthly rent', quantity: 1, unitPrice: 400000, taxAmount: 0, totalAmount: 400000 },
          ],
        },
      }
    case 'receipt':
      return {
        ...base,
        data: {
          receiptNumber: 'RCPT-2026-005678',
          paymentDate: '2026-03-10',
          paymentMethod: isFr ? 'Virement bancaire' : 'Bank Transfer',
          paymentAmount: 400000,
          amountPaid: 400000,
          currency: 'XOF',
          transactionId: 'TXN-20260310-XYZ',
          paymentId: 'PAY-20260310-001',
          invoiceNumber: 'INV-2026-001234',
          leaseNumber: 'LSE-20260115-abc123',
          description: isFr ? 'Paiement loyer Mars 2026' : 'Rent payment March 2026',
          customer: { name: isFr ? 'Jean Koné' : 'John Smith', email: 'john@email.com', address: isFr ? '25 Rue des Fleurs, Cocody' : '25 Flower Street, Cocody' },
          renter: { name: isFr ? 'Jean Koné' : 'John Smith', email: 'john@email.com', address: isFr ? '25 Rue des Fleurs, Cocody' : '25 Flower Street, Cocody' },
          property: { title: 'Villa Palmier', address: isFr ? '15 Rue des Palmiers' : '15 Palm Street', city: 'Abidjan' },
          brand: branding,
          items: [
            { description: isFr ? 'Paiement loyer Mars 2026' : 'Rent payment March 2026', amount: 400000 },
          ],
        },
      }
    case 'lease':
      return {
        ...base,
        data: {
          leaseNumber: 'LSE-20260115-abc123',
          leaseStartDate: '2026-01-15',
          leaseEndDate: '2027-01-14',
          leaseDuration: isFr ? '12 mois' : '12 months',
          monthlyRent: 400000,
          securityDeposit: 400000,
          currency: 'XOF',
          rentDueDay: '5th',
          gracePeriod: '5',
          lateFee: 24000,
          noticeRequired: '30',
          petsAllowed: false,
          tenant: { name: isFr ? 'Jean Koné' : 'John Smith', email: 'john@email.com', phone: '+225 07 12 34 56' },
          property: { address: isFr ? '15 Rue des Palmiers, Cocody' : '15 Palm Street, Cocody', city: 'Abidjan', state: '', zipCode: '', type: 'Villa', unit: 'A-201', bedrooms: 3, bathrooms: 2 },
          utilitiesIncluded: [isFr ? 'Eau' : 'Water', isFr ? 'Électricité' : 'Electricity'],
        },
      }
    case 'statement':
      return {
        ...base,
        data: {
          statementPeriod: isFr ? 'Janvier - Mars 2026' : 'January - March 2026',
          previousBalance: 0,
          totalCharges: 1200000,
          totalPayments: 1200000,
          currentBalance: 0,
          amountDue: 0,
          dueDate: '2026-04-05',
          accountHolder: { name: isFr ? 'Pierre Aka' : 'Peter Brown', accountNumber: 'OWN-2026-001', email: 'pierre@email.com', phone: '+225 07 98 76 54' },
          property: { address: isFr ? '15 Rue des Palmiers' : '15 Palm Street', city: 'Abidjan', unit: 'A-201' },
          transactions: [
            { date: '2026-01-05', type: 'CHARGE', description: isFr ? 'Loyer Janvier' : 'January Rent', reference: 'INV-001', amount: 400000, balance: 400000 },
            { date: '2026-01-10', type: 'PAYMENT', description: isFr ? 'Paiement reçu' : 'Payment received', reference: 'PAY-001', amount: 400000, balance: 0 },
            { date: '2026-02-05', type: 'CHARGE', description: isFr ? 'Loyer Février' : 'February Rent', reference: 'INV-002', amount: 400000, balance: 400000 },
            { date: '2026-02-08', type: 'PAYMENT', description: isFr ? 'Paiement reçu' : 'Payment received', reference: 'PAY-002', amount: 400000, balance: 0 },
          ],
        },
      }
    case 'notice':
    case 'termination':
      return {
        ...base,
        data: {
          noticeType: isFr ? 'AVIS DE RÉSILIATION' : 'TERMINATION NOTICE',
          noticeNumber: 'NOT-2026-001',
          issueDate: '2026-03-01',
          effectiveDate: '2026-04-01',
          subject: isFr ? 'Résiliation du bail' : 'Lease Termination',
          urgent: false,
          deadline: '2026-03-31',
          recipient: { name: isFr ? 'Jean Koné' : 'John Smith', email: 'john@email.com', address: isFr ? '25 Rue des Fleurs' : '25 Flower Street', city: 'Abidjan', state: '', zipCode: '', phone: '+225 07 12 34 56' },
          property: { address: isFr ? '15 Rue des Palmiers' : '15 Palm Street' },
          body: isFr
            ? '<p>Par la présente, nous vous informons de la résiliation de votre bail conformément aux termes de votre contrat de location.</p>'
            : '<p>This letter serves as formal notice of the termination of your lease agreement in accordance with the terms of your rental contract.</p>',
          requiresSignature: true,
          actionRequired: [isFr ? 'Libérer les lieux avant le 01/04/2026' : 'Vacate premises by 04/01/2026', isFr ? 'Remettre les clés' : 'Return all keys'],
        },
      }
    case 'letter':
      return {
        ...base,
        data: {
          letterDate: '2026-03-15',
          subject: isFr ? 'Confirmation de renouvellement de bail' : 'Lease Renewal Confirmation',
          salutation: isFr ? 'Cher M. Koné,' : 'Dear Mr. Smith,',
          recipient: { name: isFr ? 'Jean Koné' : 'John Smith', company: '', address: isFr ? '25 Rue des Fleurs' : '25 Flower Street', city: 'Abidjan', state: '', zipCode: '' },
          body: isFr
            ? '<p>Nous avons le plaisir de vous confirmer le renouvellement de votre bail pour la propriété située au 15 Rue des Palmiers, Cocody.</p><p>Les nouvelles conditions prendront effet à compter du 15 janvier 2027.</p>'
            : '<p>We are pleased to confirm the renewal of your lease for the property located at 15 Palm Street, Cocody.</p><p>The new terms will take effect from January 15, 2027.</p>',
          closing: isFr ? 'Cordialement,' : 'Sincerely,',
          signer: { name: 'Sarah Johnson', title: isFr ? 'Directrice des opérations' : 'Operations Director', email: 'sarah@urbannest.com' },
        },
      }
    case 'contract':
      return {
        ...base,
        data: {
          contractNumber: 'CTR-2026-0042',
          effectiveDate: '2026-04-01',
          expirationDate: '2027-03-31',
          status: 'Draft',
          totalAmount: 2400000,
          client: { name: isFr ? 'Jean Koné' : 'John Smith', email: 'john@email.com', phone: '+225 07 12 34 56', address: isFr ? '25 Rue des Fleurs' : '25 Flower Street', city: 'Abidjan', state: '', zipCode: '' },
          services: [
            { name: isFr ? 'Gestion locative' : 'Property Management', description: isFr ? 'Gestion complète du bien' : 'Full property management', frequency: isFr ? 'Mensuel' : 'Monthly', amount: 200000 },
            { name: isFr ? 'Maintenance préventive' : 'Preventive Maintenance', description: isFr ? 'Entretien régulier' : 'Regular upkeep', frequency: isFr ? 'Trimestriel' : 'Quarterly', amount: 150000 },
          ],
          paymentTerms: isFr ? 'Net 30 jours' : 'Net 30 days',
          renewalTerms: isFr ? 'Renouvellement automatique' : 'Auto-renewal',
          terminationNotice: isFr ? '60 jours' : '60 days',
          governingLaw: isFr ? 'la République de Côte d\'Ivoire' : 'the Republic of Ivory Coast',
        },
      }
    case 'report':
      return {
        ...base,
        data: {
          reportTitle: isFr ? 'Rapport de Gestion Immobilière' : 'Property Management Report',
          reportSubtitle: isFr ? 'Résumé Trimestriel T1 2026' : 'Q1 2026 Quarterly Summary',
          reportDate: '2026-03-31',
          reportPeriod: isFr ? 'Janvier - Mars 2026' : 'January - March 2026',
          executiveSummary: isFr
            ? '<p>Ce rapport présente les performances de gestion immobilière pour le premier trimestre 2026. Le portefeuille a maintenu un taux d\'occupation de 94%.</p>'
            : '<p>This report presents property management performance for Q1 2026. The portfolio maintained a 94% occupancy rate.</p>',
          keyMetrics: [
            { label: isFr ? 'Taux d\'occupation' : 'Occupancy Rate', value: '94%', change: 2 },
            { label: isFr ? 'Revenus' : 'Revenue', value: '12.4M', change: 8 },
            { label: isFr ? 'Propriétés gérées' : 'Properties Managed', value: '167', change: 5 },
          ],
          sections: [{ title: isFr ? 'Performance Financière' : 'Financial Performance', content: isFr ? '<p>Revenus totaux en hausse de 8% par rapport au trimestre précédent.</p>' : '<p>Total revenue up 8% compared to previous quarter.</p>' }],
          conclusions: [isFr ? 'Maintenir la stratégie de tarification actuelle' : 'Maintain current pricing strategy', isFr ? 'Augmenter les efforts de marketing' : 'Increase marketing efforts'],
        },
      }
    case 'work_order':
      return {
        ...base,
        data: {
          workOrderNumber: 'WO-2026-0891',
          createdDate: '2026-03-10',
          scheduledDate: '2026-03-15',
          status: isFr ? 'En attente' : 'Pending',
          priority: 'medium',
          category: isFr ? 'Plomberie' : 'Plumbing',
          title: isFr ? 'Fuite robinet cuisine' : 'Kitchen faucet leak',
          description: isFr ? 'Le locataire signale une fuite au robinet de la cuisine nécessitant un remplacement.' : 'Tenant reports kitchen faucet is leaking and requires replacement.',
          assignedTo: 'Pierre Mensah',
          estimatedHours: '2',
          property: { address: isFr ? '15 Rue des Palmiers' : '15 Palm Street', city: 'Abidjan', state: '', zipCode: '', unit: 'A-201' },
          requestedBy: { name: isFr ? 'Jean Koné' : 'John Smith', email: 'john@email.com', phone: '+225 07 12 34 56' },
          tasks: [
            { title: isFr ? 'Couper l\'arrivée d\'eau' : 'Shut off water supply', notes: '' },
            { title: isFr ? 'Remplacer le robinet' : 'Replace faucet', notes: isFr ? 'Modèle standard' : 'Standard model' },
          ],
          materials: [{ name: isFr ? 'Robinet de cuisine' : 'Kitchen faucet', quantity: 1, partNumber: 'FK-220', estimatedCost: 35000 }],
        },
      }
    case 'inspection':
      return {
        ...base,
        data: {
          inspectionNumber: 'INS-2026-0234',
          inspectionDate: '2026-03-20',
          inspectionType: isFr ? 'État des lieux d\'entrée' : 'Move-in Inspection',
          inspector: 'Marie Diallo',
          status: isFr ? 'Terminé' : 'Completed',
          property: { address: isFr ? '15 Rue des Palmiers' : '15 Palm Street', city: 'Abidjan', state: '', zipCode: '', unit: 'A-201', tenant: isFr ? 'Jean Koné' : 'John Smith' },
          areas: [
            { name: isFr ? 'Salon' : 'Living Room', items: [{ name: isFr ? 'Murs' : 'Walls', condition: 'Good', notes: '' }, { name: isFr ? 'Sol' : 'Floor', condition: 'Excellent', notes: '' }] },
            { name: isFr ? 'Cuisine' : 'Kitchen', items: [{ name: isFr ? 'Électroménager' : 'Appliances', condition: 'Good', notes: '' }, { name: isFr ? 'Robinetterie' : 'Plumbing', condition: 'Fair', notes: isFr ? 'Joint à remplacer' : 'Seal needs replacement' }] },
          ],
          summary: { overview: isFr ? 'Propriété en bon état général.' : 'Property in good overall condition.', excellentCount: 3, goodCount: 5, fairCount: 1 },
          recommendations: [isFr ? 'Remplacer le joint du robinet cuisine' : 'Replace kitchen faucet seal'],
        },
      }
    case 'proposal_invoice':
      return {
        ...base,
        data: {
          proposalNumber: 'PROP-2026-0015',
          proposalDate: '2026-03-01',
          validUntil: '2026-04-01',
          status: 'Pending',
          currency: 'XOF',
          introduction: isFr ? 'Nous sommes ravis de vous présenter notre proposition pour la gestion de votre propriété.' : 'We are pleased to present our proposal for managing your property.',
          client: { name: isFr ? 'Pierre Aka' : 'Peter Brown', company: 'Aka Holdings', email: 'pierre@akaholdings.com', phone: '+225 07 98 76 54', address: isFr ? '8 Boulevard Latrille' : '8 Latrille Boulevard', city: 'Abidjan', state: '', zipCode: '' },
          project: { address: isFr ? '15 Rue des Palmiers' : '15 Palm Street', city: 'Abidjan', state: '', zipCode: '', unit: '' },
          items: [
            { name: isFr ? 'Gestion locative' : 'Property Management', description: isFr ? 'Service de gestion complète' : 'Full management service', quantity: 12, unitPrice: 200000, taxAmount: 0, totalAmount: 2400000 },
            { name: isFr ? 'Visite initiale' : 'Initial Inspection', description: isFr ? 'État des lieux complet' : 'Full property inspection', quantity: 1, unitPrice: 75000, taxAmount: 0, totalAmount: 75000 },
          ],
          subtotal: 2475000,
          total: 2475000,
          terms: [isFr ? 'Paiement mensuel' : 'Monthly payment', isFr ? 'Préavis de 30 jours' : '30 days notice required'],
          paymentTerms: [isFr ? 'Premier mois à la signature' : 'First month due on signing'],
          preparedBy: 'Sarah Johnson',
        },
      }
    case 'renewal':
      return {
        ...base,
        data: {
          renewalNumber: 'RNW-2026-0089',
          renewalDate: '2026-03-15',
          newStartDate: '2027-01-15',
          newEndDate: '2028-01-14',
          newMonthlyRent: 420000,
          propertyAddress: isFr ? '15 Rue des Palmiers, Cocody' : '15 Palm Street, Cocody',
          renterName: isFr ? 'Jean Koné' : 'John Smith',
        },
      }
    default:
      return { ...base, data: {} }
  }
}

// Compile a template with mock data for preview
function compilePreview(template: string, category: string): string {
  try {
    const compiled = Handlebars.compile(template, { noEscape: true })
    return compiled(getMockData(category))
  } catch {
    return template // fallback to raw template on compile error
  }
}

// Select variant for preview (browsing state)
function previewTemplate(variant: TemplateVariant) {
  previewVariant.value = variant
}

// Move to customization state
function useTemplate() {
  if (!previewVariant.value) return
  selectedVariant.value = previewVariant.value
  customization.initFromVariant(previewVariant.value.name)
  state.value = 'customizing'
}

// Back to browsing
function backToGallery() {
  state.value = 'browsing'
  selectedVariant.value = null
}

// Save & publish
async function saveAndPublish() {
  if (!selectedVariant.value || !customization.templateName.value.trim()) {
    toast.error(t('templates.gallery.nameRequired', 'Please enter a template name'))
    return
  }

  state.value = 'saving'
  // Always use a unique name to prevent duplicate errors
  const baseName = customization.templateName.value.trim()
  const templateName = `${baseName} - ${Date.now().toString(36)}`

  try {
    // 1. Create template
    const template = await documentApi.createTemplate({
      name: templateName,
      document_type: selectedVariant.value.category,
      html_template: customization.customizedHtml.value,
      supported_languages: ['en', 'fr'],
    })

    // 2. Get template ID (API returns template_id, not id)
    const templateId = template.id || template.template_id || (template as unknown as Record<string, string>).template_id

    // 3. Auto-publish if we have an ID
    if (templateId) {
      try {
        const versions = await documentApi.listTemplateVersions(templateId)
        const version = versions?.[0]
        const versionId = version?.id || (version as unknown as Record<string, string>)?.version_id
        if (versionId) {
          await documentApi.publishTemplateVersion(templateId, versionId)
        }
      } catch {
        // Publishing failed but template was created — still a success
      }
    }

    state.value = 'done'
  } catch (err: unknown) {
    const msg = (err as { message?: string })?.message || 'Failed to save template'
    const isDuplicateName = /already exists|duplicate key|unique constraint|templates_tenant_id_name_key/i.test(msg)
    if (isDuplicateName) {
      toast.error(t('admin.templates.duplicateName', 'A template with this name already exists. Please choose a different name.'))
    } else {
      toast.error(msg)
    }
    state.value = 'customizing'
  }
}

// ── Upload HBS Modal ──
const showUploadModal = ref(false)
const uploadForm = ref({
  name: '',
  documentType: 'invoice',
  file: null as File | null,
  fileContent: '',
})
const uploadSaving = ref(false)

function onUploadFileChange(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  uploadForm.value.file = file
  const reader = new FileReader()
  reader.onload = () => { uploadForm.value.fileContent = reader.result as string }
  reader.readAsText(file)
}

async function submitUpload() {
  const { name, documentType, fileContent } = uploadForm.value
  if (!name.trim() || !fileContent.trim()) {
    toast.error(t('templates.gallery.uploadRequired', 'Please provide a name and upload a file'))
    return
  }
  uploadSaving.value = true
  try {
    const template = await documentApi.createTemplate({
      name: name.trim(),
      document_type: documentType,
      html_template: fileContent,
      supported_languages: ['en', 'fr'],
    })
    // Auto-publish
    const tplId = template.id || template.template_id || (template as unknown as Record<string, string>).template_id
    if (tplId) {
      const versions = await documentApi.listTemplateVersions(tplId)
      const version = versions?.[0]
      const verId = version?.id || (version as unknown as Record<string, string>)?.version_id
      if (verId) {
        await documentApi.publishTemplateVersion(tplId, verId)
      }
    }
    toast.success(t('templates.gallery.uploadSuccess', 'Template uploaded and published'))
    showUploadModal.value = false
    router.push({ name: 'administration-templates' })
  } catch (err: unknown) {
    const errMsg = (err as { response?: { data?: { message?: string } } })?.response?.data?.message || (err as { message?: string })?.message || ''
    if (errMsg.includes('duplicate') || errMsg.includes('unique constraint')) {
      toast.error(t('templates.gallery.duplicateName', 'A template with that name already exists. Please choose a different name.'))
    } else {
      toast.error(errMsg || t('templates.gallery.uploadFailed', 'Failed to upload template'))
    }
  } finally {
    uploadSaving.value = false
  }
}

// HBS guide content per document type
const hbsGuide = computed(() => {
  const type = uploadForm.value.documentType
  const guides: Record<string, { title: string; fields: string[]; example: string }> = {
    invoice: {
      title: t('templates.gallery.guideTitle.invoice', 'Available fields for invoices'),
      fields: ['data.invoiceNumber', 'data.invoiceDate', 'data.dueDate', 'data.period', 'data.currency', 'data.total', 'data.totalInWords', 'data.tenant.name', 'data.tenant.code', 'data.tenant.phone', 'data.property.location', 'data.property.type', 'data.property.ownerCode', 'data.property.monthlyRent', 'data.property.paymentMode', 'data.items[].label', 'data.items[].rent', 'data.items[].charges', 'data.items[].penalties', 'data.items[].total', 'data.monthlyRentFormatted', 'data.totalFormatted', 'data.totalRentFormatted', 'data.totalChargesFormatted', 'data.totalPenaltiesFormatted', 'branding.company_name', 'branding.logo_url', 'branding.footer_text'],
      example: '{{data.invoiceNumber}} · {{data.totalFormatted}} · {{data.tenant.name}}',
    },
    receipt: {
      title: t('templates.gallery.guideTitle.receipt', 'Available fields for receipts'),
      fields: ['data.receiptNumber', 'data.paymentDate', 'data.paymentMethod', 'data.paymentAmount', 'data.currency', 'data.transactionId', 'data.renter.name', 'data.renter.email', 'data.property.title', 'data.items[].description', 'data.items[].amount', 'data.brand.companyName', 'data.brand.logoUrl'],
      example: '{{data.receiptNumber}} · {{formatCurrency data.paymentAmount data.currency}}',
    },
    lease: {
      title: t('templates.gallery.guideTitle.lease', 'Available fields for leases'),
      fields: ['data.leaseNumber', 'data.leaseStartDate', 'data.leaseEndDate', 'data.monthlyRent', 'data.securityDeposit', 'data.currency', 'data.tenant.name', 'data.tenant.email', 'data.property.address', 'data.property.city', 'data.property.type', 'data.property.unit', 'data.rentDueDay', 'data.gracePeriod', 'branding.companyName'],
      example: '{{data.leaseNumber}} · {{formatCurrency data.monthlyRent data.currency}}',
    },
    statement: {
      title: t('templates.gallery.guideTitle.statement', 'Available fields for statements'),
      fields: ['data.statementPeriod', 'data.previousBalance', 'data.totalCharges', 'data.totalPayments', 'data.currentBalance', 'data.amountDue', 'data.dueDate', 'data.accountHolder.name', 'data.property.address', 'data.transactions[].date', 'data.transactions[].type', 'data.transactions[].description', 'data.transactions[].amount'],
      example: '{{data.statementPeriod}} · {{formatCurrency data.amountDue}}',
    },
    notice: {
      title: t('templates.gallery.guideTitle.notice', 'Available fields for notices'),
      fields: ['data.noticeType', 'data.noticeNumber', 'data.issueDate', 'data.effectiveDate', 'data.subject', 'data.deadline', 'data.recipient.name', 'data.body', 'data.actionRequired[]', 'branding.companyName'],
      example: '{{data.noticeType}} · {{data.recipient.name}}',
    },
  }
  return guides[type] || {
    title: t('templates.gallery.guideTitle.generic', 'Available generic fields'),
    fields: ['data.*', 'branding.company_name', 'branding.logo_url', 'branding.footer_text', '{{formatCurrency amount currency}}', '{{formatDate date "DD/MM/YYYY"}}'],
    example: '{{data.documentNumber}} · {{branding.company_name}}',
  }
})
</script>

<template>
  <div class="bg-zinc-50">
    <!-- Saving overlay -->
    <div v-if="state === 'saving'" class="fixed inset-0 z-50 bg-white/80 backdrop-blur-sm flex items-center justify-center">
      <div class="text-center">
        <Loader2 class="w-8 h-8 text-primary animate-spin mx-auto mb-3" />
        <p class="text-sm text-zinc-500">{{ t('templates.gallery.saving', 'Saving template...') }}</p>
      </div>
    </div>

    <!-- Success modal -->
    <Teleport to="body">
      <div v-if="state === 'done'" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 backdrop-blur-sm p-4">
        <div class="bg-white rounded-3xl shadow-2xl w-full max-w-sm p-8 text-center">
          <div class="w-14 h-14 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <svg class="w-7 h-7 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
          </div>
          <h2 class="text-lg font-semibold text-zinc-900 mb-1">{{ t('templates.gallery.successTitle', 'Template Created!') }}</h2>
          <p class="text-sm text-zinc-500 mb-6">{{ t('templates.gallery.successMessage', 'Your template has been saved and published.') }}</p>
          <div class="flex gap-3">
            <Button variant="outline" class="flex-1" @click="state = 'browsing'; selectedVariant = null; previewVariant = null">
              {{ t('templates.gallery.createAnother', 'Create Another') }}
            </Button>
            <Button class="flex-1" @click="router.push({ name: 'administration-templates' })">
              {{ t('templates.gallery.viewTemplates', 'View Templates') }}
            </Button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- BROWSING STATE -->
    <div v-if="state === 'browsing'" class="p-6 lg:p-8 max-w-[1920px] mx-auto">
      <!-- Header -->
      <div class="flex items-center justify-between mb-8">
        <div>
          <Breadcrumb :items="[
            { label: t('templates.title', 'Templates'), to: { name: 'administration-templates' } },
            { label: t('templates.gallery.pageTitle', 'Template Gallery') }
          ]" class="mb-2" />
          <h1 class="text-2xl font-semibold tracking-tight text-zinc-900">{{ t('templates.gallery.pageTitle', 'Template Gallery') }}</h1>
          <p class="text-sm text-zinc-500 mt-1">{{ t('templates.gallery.subtitle', 'Choose a professionally designed template and make it your own') }}</p>
        </div>
        <Button variant="outline" @click="showUploadModal = true">
          <Upload class="w-4 h-4 mr-2" />
          {{ t('templates.gallery.uploadHbs', 'Upload HBS Template') }}
        </Button>
      </div>

      <!-- Document type filter tabs (sticky) -->
      <div class="sticky top-0 z-10 bg-zinc-50 py-3 -mx-6 px-6 lg:-mx-8 lg:px-8 flex gap-2 mb-6 overflow-x-auto scrollbar-hide">
        <button v-for="dt in docTypes" :key="dt.value" type="button"
          class="px-4 py-2 rounded-xl text-sm font-medium transition-colors whitespace-nowrap shrink-0"
          :class="selectedDocType === dt.value
            ? 'bg-primary text-white'
            : 'bg-white border border-zinc-200 text-zinc-600 hover:bg-zinc-50'"
          @click="selectedDocType = dt.value">
          {{ dt.label }}
        </button>
      </div>

      <!-- Loading state -->
      <div v-if="isLoading" class="flex items-center justify-center py-24">
        <Loader2 class="w-6 h-6 text-zinc-400 animate-spin" />
      </div>

      <!-- Gallery grid + preview -->
      <div v-else class="grid grid-cols-1 lg:grid-cols-12 gap-8">
        <!-- Cards grid -->
        <div class="lg:col-span-7">
          <div class="grid grid-cols-2 md:grid-cols-3 gap-4">
            <button v-for="variant in filteredVariants" :key="variant.id" type="button"
              class="bg-white rounded-2xl border p-4 text-left transition-all"
              :class="previewVariant?.id === variant.id ? 'border-primary ring-2 ring-primary/20' : 'border-zinc-200 hover:border-zinc-300'"
              @click="previewTemplate(variant)">
              <!-- Template mini preview with mock data -->
              <div class="aspect-[3/4] rounded-xl bg-white border border-zinc-100 mb-3 overflow-hidden relative">
                <iframe
                  :srcdoc="compilePreview(variant.template, variant.category)"
                  class="absolute inset-0 w-full h-full border-0 pointer-events-none"
                  style="transform: scale(0.22); transform-origin: top left; width: 454%; height: 454%;"
                  sandbox="allow-same-origin"
                  tabindex="-1"
                />
              </div>
              <p class="text-sm font-medium text-zinc-900 truncate">{{ variant.name }}</p>
              <p class="text-xs text-zinc-400 mt-0.5 capitalize">{{ variant.category }}</p>
            </button>
          </div>

          <p v-if="filteredVariants.length === 0" class="text-center text-zinc-400 py-12">
            {{ t('common.placeholders.noTemplatesForCategory', 'No templates found for this category.') }}
          </p>
        </div>

        <!-- Preview panel -->
        <div class="lg:col-span-5 sticky top-8 self-start">
          <div v-if="previewVariant" class="bg-white rounded-3xl border border-zinc-100 shadow-sm overflow-hidden">
            <div class="p-4 border-b border-zinc-100">
              <h3 class="font-semibold text-zinc-900">{{ previewVariant.name }}</h3>
              <p class="text-xs text-zinc-500 mt-0.5">{{ previewVariant.description }}</p>
            </div>
            <div class="h-[500px] overflow-auto bg-zinc-50 p-4">
              <iframe :srcdoc="compilePreview(previewVariant.template, previewVariant.category)" class="w-full h-full bg-white rounded-lg shadow-sm border-0" sandbox="allow-same-origin" />
            </div>
            <div class="p-4 border-t border-zinc-100">
              <Button class="w-full" @click="useTemplate">
                {{ t('templates.gallery.useThisTemplate', 'Use This Template') }}
              </Button>
            </div>
          </div>

          <div v-else class="bg-white rounded-3xl border border-zinc-100 shadow-sm p-12 text-center">
            <Palette class="w-10 h-10 text-zinc-300 mx-auto mb-3" />
            <p class="text-sm text-zinc-400">{{ t('templates.gallery.selectToPreview', 'Select a template to preview') }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- CUSTOMIZING STATE -->
    <div v-if="state === 'customizing'" class="flex h-screen overflow-hidden">
      <!-- Sidebar -->
      <TemplateCustomizationSidebar
        :variant="selectedVariant!"
        :customization="customization"
      />

      <!-- Live preview -->
      <div class="flex-1 flex flex-col bg-zinc-100 overflow-hidden">
        <!-- Top bar -->
        <div class="flex items-center justify-between px-6 py-3 bg-white border-b border-zinc-200">
          <button type="button" class="flex items-center gap-2 text-sm text-zinc-500 hover:text-zinc-700" @click="backToGallery">
            <ArrowLeft class="w-4 h-4" />
            {{ t('templates.gallery.backToGallery', 'Back to Gallery') }}
          </button>
          <Button @click="saveAndPublish" :disabled="!customization.templateName.value.trim()">
            {{ t('templates.gallery.saveAndPublish', 'Save & Publish') }}
          </Button>
        </div>

        <!-- Preview iframe -->
        <div class="flex-1 overflow-auto p-8 flex items-start justify-center">
          <div class="bg-white shadow-lg rounded-lg w-full max-w-3xl" style="min-height: 800px;">
            <iframe :srcdoc="customization.customizedHtml.value" class="w-full border-0" style="min-height: 800px;" sandbox="allow-same-origin" />
          </div>
        </div>
      </div>
    </div>

    <!-- Upload HBS Template Modal -->
    <Teleport to="body">
      <div v-if="showUploadModal" class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-4" @click.self="showUploadModal = false">
        <div class="bg-white rounded-3xl shadow-2xl w-full max-w-2xl max-h-[90vh] overflow-hidden flex flex-col">
          <!-- Header -->
          <div class="flex items-center justify-between px-8 py-5 border-b border-zinc-100">
            <div class="flex items-center gap-3">
              <div class="w-10 h-10 bg-primary-50 text-primary rounded-2xl flex items-center justify-center">
                <FileCode class="w-5 h-5" />
              </div>
              <div>
                <h2 class="text-lg font-semibold text-zinc-900">{{ t('templates.gallery.uploadTitle', 'Upload HBS Template') }}</h2>
                <p class="text-xs text-zinc-500">{{ t('templates.gallery.uploadSubtitle', 'Upload a custom Handlebars template file') }}</p>
              </div>
            </div>
            <button type="button" class="p-2 text-zinc-400 hover:text-zinc-600 rounded-xl hover:bg-zinc-100 transition-colors" @click="showUploadModal = false">
              <X class="w-5 h-5" />
            </button>
          </div>

          <!-- Body -->
          <div class="flex-1 overflow-y-auto px-8 py-6 space-y-5">
            <!-- Template name -->
            <div>
              <label class="text-sm font-medium text-zinc-700 mb-1.5 block">{{ t('templates.gallery.templateName', 'Template Name') }}</label>
              <input v-model="uploadForm.name" type="text" class="w-full h-11 rounded-2xl border border-zinc-200 px-4 text-sm focus:ring-2 focus:ring-primary-200 focus:border-primary transition-colors" :placeholder="t('templates.gallery.namePlaceholder', 'e.g., Custom Rent Invoice')" />
            </div>

            <!-- Document type -->
            <div>
              <label class="text-sm font-medium text-zinc-700 mb-1.5 block">{{ t('templates.gallery.documentType', 'Document Type') }}</label>
              <select v-model="uploadForm.documentType" class="w-full h-11 rounded-2xl border border-zinc-200 px-4 text-sm bg-white focus:ring-2 focus:ring-primary-200 focus:border-primary transition-colors">
                <option v-for="dt in docTypes.filter(d => d.value !== 'all')" :key="dt.value" :value="dt.value">{{ dt.label }}</option>
              </select>
            </div>

            <!-- File upload -->
            <div>
              <label class="text-sm font-medium text-zinc-700 mb-1.5 block">{{ t('templates.gallery.hbsFile', 'Template File (.hbs or .html)') }}</label>
              <label class="flex flex-col items-center justify-center w-full h-32 border-2 border-dashed border-zinc-200 rounded-2xl cursor-pointer hover:border-primary-300 hover:bg-primary-50/30 transition-all">
                <Upload class="w-8 h-8 text-zinc-300 mb-2" />
                <span v-if="uploadForm.file" class="text-sm font-medium text-primary">{{ uploadForm.file.name }}</span>
                <span v-else class="text-sm text-zinc-400">{{ t('templates.gallery.dropOrClick', 'Click to select .hbs or .html file') }}</span>
                <input type="file" accept=".hbs,.html,.htm" class="hidden" @change="onUploadFileChange" />
              </label>
            </div>

            <!-- HBS Guide (dynamic per document type) -->
            <div class="bg-zinc-50 border border-zinc-100 rounded-2xl p-5">
              <div class="flex items-center gap-2 mb-3">
                <Info class="w-4 h-4 text-primary" />
                <h3 class="text-sm font-semibold text-zinc-900">{{ hbsGuide.title }}</h3>
              </div>
              <p class="text-xs text-zinc-500 mb-3">{{ t('templates.gallery.hbsGuideIntro', 'Use these Handlebars variables in your template. They will be replaced with real data when generating documents.') }}</p>
              <div class="flex flex-wrap gap-1.5 mb-3">
                <code v-for="field in hbsGuide.fields" :key="field" v-text="field" class="text-[10px] bg-white border border-zinc-200 text-zinc-600 px-2 py-1 rounded-lg font-mono" />
              </div>
              <div class="mt-3 pt-3 border-t border-zinc-200">
                <p class="text-xs text-zinc-500 mb-1">{{ t('templates.gallery.hbsHelpers', 'Available helpers:') }}</p>
                <div class="flex flex-wrap gap-1.5">
                  <code class="text-[10px] bg-primary-50 text-primary-700 px-2 py-1 rounded-lg font-mono">formatCurrency amount currency</code>
                  <code class="text-[10px] bg-primary-50 text-primary-700 px-2 py-1 rounded-lg font-mono">formatDate date "DD/MM/YYYY"</code>
                  <code class="text-[10px] bg-primary-50 text-primary-700 px-2 py-1 rounded-lg font-mono">#if condition ... /if</code>
                  <code class="text-[10px] bg-primary-50 text-primary-700 px-2 py-1 rounded-lg font-mono">#each array ... /each</code>
                </div>
              </div>
              <div class="mt-3 pt-3 border-t border-zinc-200">
                <p class="text-xs text-zinc-500">{{ t('templates.gallery.hbsExample', 'Example usage:') }}</p>
                <code v-text="hbsGuide.example" class="text-xs text-zinc-700 font-mono mt-1 block" />
              </div>
            </div>

            <!-- Preview (if file loaded) -->
            <div v-if="uploadForm.fileContent" class="border border-zinc-200 rounded-2xl overflow-hidden">
              <div class="px-4 py-2 bg-zinc-50 border-b border-zinc-100 text-xs font-medium text-zinc-500">{{ t('templates.gallery.preview', 'Preview') }}</div>
              <div class="h-64 overflow-auto bg-white">
                <iframe :srcdoc="compilePreview(uploadForm.fileContent, uploadForm.documentType)" class="w-full h-full border-0" sandbox="allow-same-origin" />
              </div>
            </div>
          </div>

          <!-- Footer -->
          <div class="flex items-center justify-end gap-3 px-8 py-4 border-t border-zinc-100 bg-zinc-50/50">
            <Button variant="outline" @click="showUploadModal = false">
              {{ t('common.cancel', 'Cancel') }}
            </Button>
            <Button :disabled="uploadSaving || !uploadForm.name.trim() || !uploadForm.fileContent" @click="submitUpload">
              <Loader2 v-if="uploadSaving" class="w-4 h-4 animate-spin mr-2" />
              {{ uploadSaving ? t('templates.gallery.uploading', 'Uploading...') : t('templates.gallery.uploadAndPublish', 'Upload & Publish') }}
            </Button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
