<script setup lang="ts">
import { ref, reactive, watch, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import {
  ArrowLeft,
  Loader2,
  FileText,
  Maximize2,
  Minimize2,
  RefreshCw,
  Palette,
  Building2,
  LayoutTemplate,
  ChevronRight
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import RequiredField from '@/components/ui/RequiredField.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import TemplateGallery from '@/components/templates/TemplateGallery.vue'
import Dialog from '@/components/ui/dialog/Dialog.vue'
import DialogContent from '@/components/ui/dialog/DialogContent.vue'
import DialogHeader from '@/components/ui/dialog/DialogHeader.vue'
import DialogTitle from '@/components/ui/dialog/DialogTitle.vue'
import DialogDescription from '@/components/ui/dialog/DialogDescription.vue'
import DialogFooter from '@/components/ui/dialog/DialogFooter.vue'
import ShadowPreview from '@/components/ui/ShadowPreview.vue'
import { documentApi } from '@/services/documentApi'
import { documentBrandApi } from '@/services/documentBrandApi'
import { useToast } from '@/composables/useToast'
import { registerDocumentHandlebarsHelpers } from '@/utils/handlebarsHelpers'
import { getTemplateVariants, type TemplateVariant } from '@/data/templateVariants'
import { mergeCssIntoHtml } from '@/utils/templateCssMerger'
import type { WatermarkConfig } from '@/types/templateStyles'
import type { DocumentBrandSettings } from '@/types/documentBrand'
import { brandService } from '@/services/brandService'
import type { TemplateField } from '@/types/template'
import { initializeFormData } from '@/utils/templateFields'
import TemplateFieldsForm from '@/components/templates/TemplateFieldsForm.vue'
import CanvasTemplateEditor from '@/components/canvas-template-editor/CanvasTemplateEditor.vue'
import { getStartersForDocumentType, type StarterPresetId } from '@/data/starterTemplates'
import { debounce } from '@/utils/async'
import { replaceMergeFieldsWithPlaceholders } from '@/utils/templatePreviewPlaceholders'
import { useTranslation } from 'i18next-vue'
const router = useRouter()
const route = useRoute()
const toast = useToast()
const { t } = useTranslation()

const documentTypes = computed(() => [
  { value: 'invoice', label: t('documents.types.invoice', 'Invoice') },
  { value: 'receipt', label: t('documents.types.receipt', 'Rent Receipt') },
  { value: 'lease', label: t('documents.types.lease', 'Lease Agreement') },
  { value: 'statement', label: t('documents.types.statement', 'Financial Statement') },
  { value: 'notice', label: t('documents.types.notice', 'Termination Notice') },
])

// Edit mode (when route has :id)
const editingTemplateId = ref<string | null>(null)

// Publish prompt after save (template not usable until a version is published)
const showPublishPrompt = ref(false)
const pendingPublishTemplateId = ref<string | null>(null)
const pendingPublishVersionId = ref<string | null>(null)
const isPublishing = ref(false)

// Canvas editor mode (Fabric.js canvas with tools)
const useCanvasMode = ref(false)
const canvasStep = ref(1)
const canvasEditorRef = ref<InstanceType<typeof CanvasTemplateEditor> | null>(null)
/** Predesigned starter template (blank = start from scratch) */
const selectedStarterPreset = ref<StarterPresetId>('blank')

// State
const showTemplateGalleryModal = ref(false)
const selectedTemplateVariant = ref<TemplateVariant | null>(null)
const templateVariants = ref<TemplateVariant[]>([])

// Template Fields & Form Data
const templateFields = ref<TemplateField[]>([])
const templateFormData = ref<Record<string, any>>({})
const isLoadingFields = ref(false)

// Watermark config
const watermarkConfig = ref<WatermarkConfig>({
  enabled: false,
  text: 'DRAFT',
  position: 'diagonal',
  opacity: 0.3,
  color: '#999999',
  fontSize: '48px',
  rotation: -45,
})

// Branding customization
const showBrandingDialog = ref(false)
const isSavingBranding = ref(false)
const localBrandingForDialog = ref<DocumentBrandSettings>({})

// Form Data
const formData = reactive({
  name: '',
  document_type: 'invoice',
  description: '',
  html_template: '',
  css_content: '',
  supported_languages: ['en'],
  based_on_template_id: undefined as string | undefined,
})

const canvasStarterOptions = computed(() => getStartersForDocumentType(formData.document_type || 'invoice'))
watch(canvasStarterOptions, (opts) => {
  const ids = opts.map((o) => o.id)
  if (!ids.includes(selectedStarterPreset.value)) selectedStarterPreset.value = 'blank'
}, { immediate: true })

const isSubmitting = ref(false)
const previewHtml = ref('')
const isGeneratingPreview = ref(false)
const showPdfViewer = ref(false)
const pdfViewerUrl = ref('')
const pdfViewerTitle = ref('')
const showFullscreenPreview = ref(false)

// Helper functions to translate template variant names and descriptions
const getTranslatedTemplateName = (variant: TemplateVariant | null): string => {
  if (!variant) return ''
  const key = `templates.variants.${variant.category}.${variant.styleVariant || variant.id}.name`
  return t(key, variant.name)
}

const getTranslatedTemplateDescription = (variant: TemplateVariant | null): string => {
  if (!variant) return ''
  const key = `templates.variants.${variant.category}.${variant.styleVariant || variant.id}.description`
  return t(key, variant.description)
}

// Computed
const isFormValid = computed(() => {
  return !!(
    formData.name?.trim() &&
    formData.document_type &&
    formData.html_template?.trim()
  )
})

// Initialize local branding when dialog opens
const openBrandingDialog = async () => {
  try {
    const settings = await documentBrandApi.getDocumentBrandSettings()
    localBrandingForDialog.value = {
      primary_color: settings.primary_color || '#2563EB',
      secondary_color: settings.secondary_color || '#3B82F6',
      accent_color: settings.accent_color || '#f59e0b',
      text_color: settings.text_color || '#1f2937',
      background_color: settings.background_color || '#ffffff',
      logo_url: settings.logo_url || '',
      logo_width: settings.logo_width || 150,
      logo_height: settings.logo_height || 50,
      font_family: settings.font_family || 'Inter, sans-serif',
      heading_font: settings.heading_font || 'Inter, sans-serif',
      footer_text: settings.footer_text || '',
    }
    showBrandingDialog.value = true
  } catch (error) {
    console.error('Failed to load branding settings:', error)
    toast.error({ key: 'errors.brandingLoadFailed', fallback: 'Failed to load branding settings' })
  }
}

// PDF sample mapping
const pdfSamples: Record<string, { url: string; title: string }> = {
  invoice: { url: '/facture-1.pdf', title: 'Invoice Sample (Facture)' },
  receipt: { url: '/pdf-samples/Recu_paiement_loyer.pdf', title: 'Receipt Sample (Recu)' },
  statement: { url: '/pdf-samples/Relv_proprietaire M. KOUAME.pdf', title: 'Owner Statement Sample' },
}

const viewPdfSample = () => {
  const sample = pdfSamples[formData.document_type]
  if (sample) {
    pdfViewerUrl.value = sample.url
    pdfViewerTitle.value = sample.title
    showPdfViewer.value = true
  } else {
    toast.error({
      key: 'templates.noPdfSample',
      fallback: 'No PDF sample available for this document type',
    })
  }
}

// Sample Data Generation
const getSampleData = (documentType: string) => {
  const baseDate = new Date().toISOString().split('T')[0]
  const futureDate = new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0]

  // Common company/renter data
  const company = {
          name: 'AGIRE Group',
          contact_name: 'Stephanie Epheliet',
          phone: '0101010101 / 27 22 41 00 16',
    address: { city: 'Abidjan' },
          logo_url: '',
  }

  const renter = {
          name: 'Mme GAVOR Jeanne',
          phone: '07 49 09 94 50',
          email: 'jeannegavo20@gmail.com',
  }

  const property = {
          title: 'Appartement Yopougon Selmer',
          type: 'Appartement',
          bedrooms: 3,
    address: { street: 'Yopougon Selmer', city: 'Yopougon' },
  }

  switch (documentType) {
    case 'invoice':
      return {
        invoiceNumber: 'INV-2025-0001',
        invoiceDate: baseDate,
        dueDate: futureDate,
        status: 'unpaid',
        currency: 'XOF',
        company,
        renter,
        property,
        lease: {
          type: 'Habitation',
          duration: 1,
          start_date: '2024-07-01',
          monthly_rent: 165000,
          payment_frequency: 'Mensuel',
        },
        items: [
          { name: 'Dépôt de garantie', quantity: 2, unitPrice: 165000, totalAmount: 330000 },
          { name: 'Avance de loyer', quantity: 2, unitPrice: 165000, totalAmount: 330000 },
          { name: 'Honoraires Agence', quantity: 1, unitPrice: 165000, totalAmount: 165000 },
          { name: 'Frais de dossier', rate: '10%', unitPrice: 165000, totalAmount: 16500 },
          { name: 'Frais de timbre', totalAmount: 3000 },
        ],
        subtotal: 844500,
        taxAmount: 0,
        total: 844500,
        amountPaid: 844500,
        balanceDue: 0,
        amountInWords: 'HUIT CENT QUARANTE-QUATRE MILLE CINQ CENTS FRANCS CFA',
        notes: 'En cas de désistement, les frais de dossiers et les honoraires d\'Agence ne sont pas remboursés.',
      }
    case 'lease':
      return {
        leaseNumber: 'LEASE-2025-001',
        startDate: baseDate,
        endDate: futureDate,
        monthlyRent: 150000,
        currency: 'XOF',
        propertyAddress: '123 Main Street',
        renterName: 'John Doe',
      }
    case 'receipt':
      return {
        receiptNumber: 'QL016868-25',
        paymentDate: baseDate,
        issueDate: baseDate,
        paymentAmount: 690000,
        paymentMethod: 'Especes',
        currency: 'XOF',
        renter,
        tenant: { name: renter.name, address: property.address ? `${property.address.street || ''}, ${property.address.city || ''}`.trim() || undefined : undefined },
        property: {
          ...property,
          situation: property.address ? `${property.address.city || ''} / ${property.title || ''}`.trim() || '—' : '—',
          descriptif: `Appartement ${property.bedrooms ?? 4} pièce(s)`,
        },
        period: { month: 'Septembre', year: 2025 },
        callPeriod: 'Septembre 2025',
        callAmount: 690000,
        monthlyRent: 675000,
        charges: 15000,
        rent: { monthly: 675000, charges: 15000, total: 690000 },
        paymentTable: { periodLabel: 'Octobre-2025', rent: 675000, charges: 15000, total: 690000 },
        amountInWords: 'Six cent quatre-vingt-dix mille Francs CFA',
        amountRemaining: 0,
        agent: { name: 'KOUADIO ULRICH' },
        agentName: 'KOUADIO ULRICH',
        company,
        generatedBy: 'Stephanie Epheliet',
        generatedAt: new Date().toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' '),
      }
    case 'statement':
      return {
        documentDate: baseDate,
        currency: 'XOF',
        ownerName: 'M. KOUAME',
        period: 'Octobre-2025',
        issue_date: '31 Octobre 2025',
        owner: {
          reference: '0057TK-20',
          address: { city: 'Abobo, Cocody, Treichville, Yopougon', region: 'Arras 1, Plateau Dokui, 2 Plateaux Vallon, Abobo-té, Kouté village' },
        },
        property_nature: 'Concession, Immeuble, Appartement',
        tenant_count: '57',
        locations: [
          {
            name: 'Arras 1',
            rows: [
              { name: 'COFFIE Véronique', monthly_rent: '70 000', arrears: '90 000', rent_due: '160 000', recovered: '70 000', months_recovered: 'Sept-2025', commission: '7 000', unpaid: '90 000' },
              { name: 'KOFFI M\'Boya Véronique Epse LAUBHOUET', monthly_rent: '70 000', arrears: '-', rent_due: '70 000', recovered: '70 000', months_recovered: 'Aout-2025', commission: '7 000', unpaid: '-' },
            ],
            total_monthly_rent: '140 000',
            total_arrears: '90 000',
            total_due: '230 000',
            total_recovered: '140 000',
            total_commission: '14 000',
            total_unpaid: '90 000',
          },
          {
            name: 'Plateau Dokui',
            rows: [
              { name: 'AFFRE Kouassi Félix', monthly_rent: '85 000', arrears: '340 000', rent_due: '425 000', recovered: '170 000', months_recovered: 'Oct-2025 - Nov-2025', commission: '17 000', unpaid: '320 000' },
              { name: 'ATTIE BADI Ibrahim', monthly_rent: '180 000', arrears: '500 000', rent_due: '680 000', recovered: '200 000', months_recovered: 'Sld Aout-2025 - Acpte Sept-2025', commission: '20 000', unpaid: '500 000' },
            ],
            total_monthly_rent: '2 503 000',
            total_arrears: '3 058 400',
            total_due: '5 431 400',
            total_recovered: '1 975 000',
            total_commission: '197 500',
            total_unpaid: '3 716 400',
          },
        ],
        expenses: [
          { date: '31/10/2025', description: 'Commission Agire Group', amount: '347 650' },
          { date: '23/10/2025', description: 'Provision Sécurité Oct 2025 Dokui', amount: '150 000' },
          { date: '22/10/2025', description: 'Remboursement (3) Solde Travaux De Ferronnerie', amount: '85 480' },
          { date: '10/10/2025', description: 'Travaux De Plomberie', amount: '85 480' },
        ],
        summary: {
          previous_balance: '-',
          total_rent_collected: '6 308 800',
          total_expenses: '2 083 130',
          amount_due_to_owner: '4 225 670',
        },
        remittance: {
          mode: 'VIREMENT BANCAIRE',
          bank_name: 'SGBCI',
          references: 'CI008 01111 011115396133 36',
          deposit_date: '04 Novembre 2025',
        },
        company,
      }
    // ... other types fallback
    default:
      return {
        documentNumber: 'DOC-2025-0001',
        documentDate: baseDate,
        currency: 'XOF',
        total: 150000,
        company,
        renter,
        property,
      }
  }
}

// Default Templates - Clean Modern Design
const defaultTemplates: Record<string, string> = {
  invoice: `<!doctype html>
<html>
  <head>
    <style>
    * {
        margin: 0;
        padding: 0;
      box-sizing: border-box;
    }
    body {
      font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
      padding: 40px;
      color: #1a1a1a;
      background: #ffffff;
      line-height: 1.6;
      }
      .invoice-container {
      max-width: 800px;
        margin: 0 auto;
      }
    .header-section {
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
      margin-bottom: 40px;
    }
    .logo-placeholder {
      width: 120px;
      height: 60px;
      background: #f5f5f5;
      display: flex;
      align-items: center;
      justify-content: center;
      color: #999;
      font-size: 14px;
      border-radius: 4px;
      }
    .invoice-title-section {
        text-align: right;
    }
    .invoice-title {
      font-size: 32px;
      font-weight: 700;
      color: #2563eb;
      margin-bottom: 8px;
      letter-spacing: -0.5px;
      }
    .invoice-number {
      font-size: 14px;
      color: #1a1a1a;
      font-weight: 400;
    }
    .details-section {
      display: flex;
      justify-content: space-between;
      margin-bottom: 40px;
      gap: 40px;
      }
    .bill-to, .details {
      flex: 1;
      }
    .section-heading {
        font-size: 12px;
      font-weight: 700;
      text-transform: uppercase;
      color: #f97316;
      margin-bottom: 12px;
      letter-spacing: 0.5px;
      }
    .details {
      text-align: right;
    }
    .details .section-heading {
      text-align: right;
      }
    .bill-to-content, .details-content {
      font-size: 14px;
      color: #1a1a1a;
      line-height: 1.8;
      }
    .items-table {
        width: 100%;
        border-collapse: collapse;
      margin-bottom: 30px;
      }
    .items-table thead {
      background: #f9fafb;
      }
    .items-table th {
      padding: 12px 16px;
        text-align: left;
      font-size: 12px;
      font-weight: 600;
      color: #1a1a1a;
      text-transform: uppercase;
      letter-spacing: 0.5px;
      }
    .items-table th:last-child,
    .items-table td:last-child {
        text-align: right;
      }
    .items-table th:nth-child(2),
    .items-table td:nth-child(2) {
      text-align: right;
      }
    .items-table td {
      padding: 16px;
      font-size: 14px;
      color: #1a1a1a;
      border-bottom: 1px solid #f0f0f0;
    }
    .items-table tbody tr:last-child td {
      border-bottom: none;
    }
    .total-section {
      text-align: right;
        margin-top: 30px;
      padding-top: 20px;
    }
    .total-label {
      font-size: 14px;
      font-weight: 600;
      color: #1a1a1a;
      margin-right: 16px;
    }
    .total-amount {
      font-size: 24px;
      font-weight: 700;
      color: #2563eb;
    }
    .footer {
        text-align: center;
      margin-top: 60px;
      padding-top: 20px;
      border-top: 1px solid #f0f0f0;
      font-size: 12px;
      color: #999;
      }
    </style>
  </head>
  <body>
    <div class="invoice-container">
    <!-- Header -->
    <div class="header-section">
      <div class="logo-placeholder">Logo</div>
      <div class="invoice-title-section">
        <div class="invoice-title">INVOICE</div>
        <div class="invoice-number">#{{data.invoiceNumber}}</div>
          </div>
          </div>

    <!-- Details Section -->
    <div class="details-section">
      <div class="bill-to">
        <div class="section-heading">Bill To</div>
        <div class="bill-to-content">
          {{data.renter.name}}<br>
          {{#if data.renter.address}}{{data.renter.address}}<br>{{/if}}
          {{#if data.renter.email}}{{data.renter.email}}{{/if}}
          </div>
        </div>
      <div class="details">
        <div class="section-heading">Details</div>
        <div class="details-content">
          Date: {{formatDate data.invoiceDate "DD/MM/YYYY"}}<br>
          Due: {{formatDate data.dueDate "DD/MM/YYYY"}}
          </div>
        </div>
      </div>

    <!-- Items Table -->
    <table class="items-table">
        <thead>
          <tr>
          <th>Description</th>
          <th>Qty</th>
          <th>Amount</th>
          </tr>
        </thead>
        <tbody>
          {{#each data.items}}
          <tr>
            <td>{{name}}</td>
          <td>{{#if quantity}}{{quantity}}{{else}}1{{/if}}</td>
          <td>{{formatCurrency totalAmount ../data.currency}}</td>
          </tr>
          {{/each}}
        </tbody>
      </table>

    <!-- Total -->
    <div class="total-section">
      <span class="total-label">Total</span>
      <span class="total-amount">{{formatCurrency data.total data.currency}}</span>
      </div>

    <!-- Footer -->
    <div class="footer">
      {{#if data.company.name}}{{data.company.name}}{{/if}}{{#if data.company.phone}} • {{data.company.phone}}{{/if}}{{#if data.company.website}} • {{data.company.website}}{{/if}}
      </div>
    </div>
  </body>
</html>`,
  receipt: `<!doctype html>
<html>
  <head>
    <style>
    * {
        margin: 0;
        padding: 0;
      box-sizing: border-box;
    }
    body {
      font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
      padding: 40px;
      color: #1a1a1a;
      background: #ffffff;
      line-height: 1.6;
      }
      .receipt-container {
      max-width: 600px;
        margin: 0 auto;
      }
    .header-section {
      text-align: center;
      margin-bottom: 40px;
      padding-bottom: 30px;
      border-bottom: 2px solid #2563eb;
      }
    .receipt-title {
      font-size: 28px;
      font-weight: 700;
      color: #1a1a1a;
      margin-bottom: 8px;
      letter-spacing: -0.5px;
      }
    .company-name {
      font-size: 14px;
      color: #666;
    }
    .receipt-info {
      display: flex;
      justify-content: space-between;
      margin-bottom: 30px;
      font-size: 14px;
      }
    .amount-box {
      background: #eff6ff;
      border: 2px solid #2563eb;
      padding: 24px;
        text-align: center;
      border-radius: 8px;
      margin: 30px 0;
    }
    .amount-label {
      font-size: 12px;
      font-weight: 600;
      color: #2563eb;
        text-transform: uppercase;
      letter-spacing: 0.5px;
      margin-bottom: 8px;
      }
    .amount-value {
      font-size: 32px;
      font-weight: 700;
      color: #2563eb;
    }
    .payment-details {
      margin: 30px 0;
      font-size: 14px;
      line-height: 1.8;
    }
    .footer {
      text-align: center;
      margin-top: 40px;
      padding-top: 20px;
      border-top: 1px dashed #e0e0e0;
      font-size: 12px;
      color: #999;
    }
  </style>
</head>
<body>
  <div class="receipt-container">
    <div class="header-section">
      <div class="receipt-title">PAYMENT RECEIPT</div>
      <div class="company-name">{{data.company.name}}</div>
    </div>
    <div class="receipt-info">
      <div>
        <strong>Receipt #:</strong> {{data.receiptNumber}}<br>
        <strong>Date:</strong> {{formatDate data.paymentDate "DD/MM/YYYY"}}
      </div>
      <div>
        <strong>Payment Method:</strong> {{data.paymentMethod}}
      </div>
    </div>
    <div class="amount-box">
      <div class="amount-label">Amount Paid</div>
      <div class="amount-value">{{formatCurrency data.paymentAmount data.currency}}</div>
    </div>
    <div class="payment-details">
      <p>Received from <strong>{{data.renter.name}}</strong> for rental payment.</p>
      <p><strong>Property:</strong> {{data.property.address.street}}</p>
      <p><strong>Period:</strong> {{data.period.month}} {{data.period.year}}</p>
    </div>
    <div class="footer">
      Thank you for your payment!
    </div>
  </div>
</body>
</html>`,
  lease: `<!doctype html>
<html>
<head>
  <style>
    * {
      margin: 0;
      padding: 0;
      box-sizing: border-box;
      }
    body {
      font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
      padding: 40px;
      color: #1a1a1a;
      background: #ffffff;
      line-height: 1.8;
    }
    .lease-container {
      max-width: 800px;
      margin: 0 auto;
    }
    h1 {
      text-align: center;
      font-size: 32px;
      font-weight: 700;
      color: #1a1a1a;
      margin-bottom: 40px;
      text-transform: uppercase;
      letter-spacing: 1px;
      }
    .parties {
      display: flex;
      justify-content: space-between;
      margin-bottom: 40px;
      gap: 40px;
    }
    .party {
      flex: 1;
      }
    .party-label {
      font-size: 12px;
      font-weight: 700;
      color: #f97316;
      text-transform: uppercase;
      letter-spacing: 0.5px;
      margin-bottom: 12px;
    }
    .party-content {
      font-size: 14px;
      line-height: 1.8;
      }
    .section {
      margin-bottom: 30px;
      }
    h2 {
      font-size: 16px;
      font-weight: 700;
      color: #1a1a1a;
      border-bottom: 2px solid #2563eb;
      padding-bottom: 8px;
      margin-bottom: 16px;
        margin-top: 30px;
    }
    .section p {
      font-size: 14px;
      color: #1a1a1a;
      margin-bottom: 12px;
      }
    .signatures {
      margin-top: 60px;
        display: flex;
      justify-content: space-between;
      gap: 40px;
    }
    .signature-box {
      flex: 1;
      border-top: 2px solid #1a1a1a;
      padding-top: 12px;
        text-align: center;
      font-size: 14px;
      font-weight: 600;
      }
    </style>
  </head>
  <body>
  <div class="lease-container">
    <h1>Lease Agreement</h1>
    <div class="parties">
      <div class="party">
        <div class="party-label">Landlord</div>
        <div class="party-content">
          {{data.company.name}}<br>
          {{data.company.address.city}}
      </div>
          </div>
      <div class="party">
        <div class="party-label">Tenant</div>
        <div class="party-content">
          {{data.renterName}}
        </div>
        </div>
        </div>
    <div class="section">
      <h2>1. Property</h2>
      <p>The Landlord agrees to rent to the Tenant the property located at: <strong>{{data.propertyAddress}}</strong>.</p>
      </div>
    <div class="section">
      <h2>2. Term</h2>
      <p>The lease begins on <strong>{{formatDate data.startDate "DD MMM YYYY"}}</strong> and ends on <strong>{{formatDate data.endDate "DD MMM YYYY"}}</strong>.</p>
        </div>
    <div class="section">
      <h2>3. Rent</h2>
      <p>The Tenant agrees to pay a monthly rent of <strong>{{formatCurrency data.monthlyRent data.currency}}</strong>.</p>
        </div>
    <div class="signatures">
      <div class="signature-box">Landlord Signature</div>
      <div class="signature-box">Tenant Signature</div>
      </div>
    </div>
  </body>
</html>`,
  notice: `<!doctype html>
<html>
  <head>
    <style>
    * {
      margin: 0;
      padding: 0;
      box-sizing: border-box;
    }
    body {
      font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
      padding: 40px;
      color: #1a1a1a;
      background: #ffffff;
      line-height: 1.8;
    }
    .notice-container {
      max-width: 700px;
      margin: 0 auto;
    }
    .date {
      text-align: right;
      font-size: 14px;
      color: #666;
      margin-bottom: 40px;
    }
    h1 {
      text-align: center;
      font-size: 28px;
      font-weight: 700;
      color: #dc2626;
      margin-bottom: 40px;
      text-transform: uppercase;
      letter-spacing: 1px;
    }
    .notice-content {
      font-size: 14px;
      line-height: 1.8;
    }
    .notice-content p {
      margin-bottom: 16px;
    }
    .notice-content strong {
      font-weight: 600;
      color: #1a1a1a;
    }
    .signature {
      margin-top: 50px;
      font-size: 14px;
    }
    .signature p {
      margin-bottom: 8px;
    }
    </style>
  </head>
  <body>
  <div class="notice-container">
    <div class="date">{{formatDate data.documentDate "DD MMM YYYY"}}</div>
    <h1>Notice to Tenant</h1>
    <div class="notice-content">
      <p><strong>To:</strong> {{data.renter.name}}</p>
      <p><strong>Property:</strong> {{data.property.address.street}}</p>
      <p>This notice serves to inform you regarding the above property.</p>
      <p>Please contact the management office immediately.</p>
    </div>
    <div class="signature">
      <p>Sincerely,</p>
      <p><strong>{{data.company.name}}</strong></p>
    </div>
  </div>
  </body>
</html>`,
  statement: `<!doctype html>
<html>
  <head>
    <style>
    * {
        margin: 0;
        padding: 0;
      box-sizing: border-box;
    }
    body {
      font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
      padding: 40px;
      color: #1a1a1a;
      background: #ffffff;
      line-height: 1.6;
      }
      .statement-container {
      max-width: 800px;
        margin: 0 auto;
    }
    h1 {
      font-size: 28px;
      font-weight: 700;
      color: #1a1a1a;
      border-bottom: 3px solid #2563eb;
      padding-bottom: 12px;
      margin-bottom: 30px;
      }
    .statement-header {
      margin-bottom: 30px;
      font-size: 14px;
      line-height: 1.8;
      }
    .statement-header strong {
      font-weight: 600;
      }
    table {
        width: 100%;
        border-collapse: collapse;
      margin: 30px 0;
    }
    thead {
      background: #f9fafb;
    }
    th {
      padding: 12px 16px;
        text-align: left;
      font-size: 12px;
      font-weight: 600;
      color: #1a1a1a;
      text-transform: uppercase;
      letter-spacing: 0.5px;
      }
    th.amount, td.amount {
      text-align: right;
    }
    td {
      padding: 16px;
      font-size: 14px;
      color: #1a1a1a;
      border-bottom: 1px solid #f0f0f0;
      }
    tbody tr:last-child td {
      border-bottom: none;
    }
    .summary {
      margin-top: 40px;
      background: #f9fafb;
      padding: 24px;
      border-radius: 8px;
    }
    .summary p {
      font-size: 14px;
      margin-bottom: 12px;
    }
    .summary h3 {
      font-size: 20px;
      font-weight: 700;
      color: #2563eb;
      margin-top: 16px;
      }
    </style>
  </head>
  <body>
    <div class="statement-container">
    <h1>Financial Statement</h1>
    <div class="statement-header">
      <p><strong>Owner:</strong> {{data.ownerName}}</p>
      <p><strong>Period:</strong> {{data.period}}</p>
        </div>
    <table>
        <thead>
          <tr>
            <th>Date</th>
            <th>Description</th>
          <th class="amount">Amount</th>
          </tr>
        </thead>
        <tbody>
          {{#each data.transactions}}
          <tr>
          <td>{{date}}</td>
            <td>{{description}}</td>
          <td class="amount">{{formatCurrency amount ../data.currency}}</td>
          </tr>
          {{/each}}
        </tbody>
      </table>
    <div class="summary">
      <p><strong>Total Income:</strong> {{formatCurrency data.totalIncome data.currency}}</p>
      <p><strong>Total Expenses:</strong> {{formatCurrency data.totalExpenses data.currency}}</p>
      <h3>Net Income: {{formatCurrency data.netIncome data.currency}}</h3>
      </div>
    </div>
  </body>
</html>`
}

// Helpers
const addWatermarkToTemplate = (templateHtml: string): string => {
  if (!watermarkConfig.value.enabled) return templateHtml
  return mergeCssIntoHtml(templateHtml, '', '', watermarkConfig.value)
}

const getMergedBranding = async () => {
  return await brandService.getMergedBrandSettings()
}

// Preview Generation: show merge fields as styled placeholders (no fake data); only branding is resolved
const generatePreview = async () => {
  if (!formData.html_template.trim()) {
    previewHtml.value = ''
    return
  }

  isGeneratingPreview.value = true

  requestAnimationFrame(async () => {
    try {
      const branding = await getMergedBranding()
      const brandingData = {
        companyName: branding.companyName || 'AGIRE Group',
        logoUrl: branding.logoUrl || '',
        logoWidth: branding.logoWidth,
        logoHeight: branding.logoHeight,
        phone: branding.phone || '',
        email: branding.email || 'info@agiregroup.com',
        website: (branding as unknown as Record<string, unknown>).website ?? '',
        address: (branding as unknown as Record<string, unknown>).address ?? { city: 'Abidjan' },
        primaryColor: branding.primaryColor || '#2563EB',
        secondaryColor: branding.secondaryColor || '#3B82F6',
        accentColor: branding.accentColor || '#f59e0b',
        textColor: branding.textColor || '#1f2937',
        backgroundColor: branding.backgroundColor || '#ffffff',
        fontFamily: branding.fontFamily || 'Inter, sans-serif',
        headingFont: branding.headingFont || 'Inter, sans-serif',
        footerText: branding.footerText || '',
      }

      let templateHtml = formData.html_template
      if (watermarkConfig.value.enabled) {
        templateHtml = addWatermarkToTemplate(templateHtml)
      }

      templateHtml = templateHtml.replace(/\{\{branding\.(\w+)\}\}/g, (_match, key) => {
        const value = (brandingData as Record<string, unknown>)[key] ?? ''
        return String(value)
      })

      previewHtml.value = replaceMergeFieldsWithPlaceholders(templateHtml)
    } catch (error: unknown) {
      console.error('Failed to generate preview:', error)
      previewHtml.value = `<div style="padding:20px;color:red">Preview Error: ${(error as Error).message}</div>`
    } finally {
      isGeneratingPreview.value = false
    }
  })
}

// Handlers
const handleTemplateSelect = async (variant: TemplateVariant) => {
  const wasCanvasMode = useCanvasMode.value
  if (wasCanvasMode) {
    useCanvasMode.value = false
    toast.success({
      key: 'documents.createTemplate.templateLoadedHtmlMode',
      fallback: "Template loaded in HTML mode. You can continue editing there or switch back to canvas to start from a blank design.",
    })
  }
  selectedTemplateVariant.value = variant
  formData.html_template = variant.template
  formData.based_on_template_id = undefined
  showTemplateGalleryModal.value = false

  // Fetch template fields if template has an ID
  if (variant.id) {
    await loadTemplateFields(variant.id)
  } else {
    // Local template - clear fields
    templateFields.value = []
    templateFormData.value = {}
  }

  generatePreview()
}

// Load template fields from API
const loadTemplateFields = async (templateId: string) => {
  isLoadingFields.value = true
  try {
    const fullTemplate = await documentApi.getTemplate(templateId)
    templateFields.value = fullTemplate.fields || []

    // Initialize form data with defaults
    if (templateFields.value.length > 0) {
      templateFormData.value = initializeFormData(templateFields.value)
      // Merge with sample data for better defaults
      const sampleData = getSampleData(formData.document_type)
      templateFormData.value = {
        ...templateFormData.value,
        ...sampleData,
      }
    } else {
      templateFormData.value = {}
    }
  } catch (error) {
    console.error('Failed to load template fields:', error)
    templateFields.value = []
    templateFormData.value = {}
  } finally {
    isLoadingFields.value = false
  }
}

const handleSubmit = async () => {
  if (!formData.name) return toast.error({ key: 'documents.createTemplate.templateNameRequired', fallback: t('documents.createTemplate.templateNameRequired', 'Template Name is required') })
  if (!formData.html_template) return toast.error({ key: 'documents.createTemplate.noTemplateContent', fallback: t('documents.createTemplate.noTemplateContent', 'No template content selected') })

  isSubmitting.value = true
  try {
    let finalHtmlTemplate = formData.html_template
    if (watermarkConfig.value.enabled) {
      finalHtmlTemplate = addWatermarkToTemplate(finalHtmlTemplate)
    }

    if (editingTemplateId.value) {
      await documentApi.updateTemplate(editingTemplateId.value, {
        name: formData.name,
        description: formData.description,
      })
      const version = await documentApi.createTemplateVersion(editingTemplateId.value, {
        html_template: finalHtmlTemplate,
        css_content: formData.css_content || '',
        change_notes: 'Updated from template editor',
      })
      toast.success({ key: 'success', fallback: 'Template updated successfully' })
      pendingPublishTemplateId.value = editingTemplateId.value
      pendingPublishVersionId.value = version.id ?? (version as { version_id?: string }).version_id ?? null
      showPublishPrompt.value = true
    } else {
      const created = await documentApi.createTemplate({
        name: formData.name,
        document_type: formData.document_type,
        description: formData.description,
        html_template: finalHtmlTemplate,
        css_content: '',
        supported_languages: formData.supported_languages,
        ...(formData.based_on_template_id ? { based_on_template_id: formData.based_on_template_id } : {}),
      })
      toast.success({ key: 'success', fallback: 'Template created successfully' })
      const templateId = created.id ?? (created as { template_id?: string }).template_id ?? null
      if (templateId) {
        const versions = await documentApi.listTemplateVersions(templateId)
        const latest = (versions || []).sort((a: { version_number?: number }, b: { version_number?: number }) => (b.version_number ?? 0) - (a.version_number ?? 0))[0]
        const versionId = latest?.id ?? (latest as { version_id?: string })?.version_id ?? null
        pendingPublishTemplateId.value = templateId
        pendingPublishVersionId.value = versionId
        showPublishPrompt.value = true
      } else {
        setTimeout(() => router.push({ name: 'administration-templates' }), 1000)
      }
    }
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : 'Failed to save template'
    const isDuplicateName = /already exists|duplicate key|unique constraint|templates_tenant_id_name_key/i.test(message)
    if (isDuplicateName) {
      toast.error({
        key: 'admin.templates.duplicateName',
        fallback: 'A template with this name already exists. Please choose a different name.',
      })
    } else {
      toast.error({ key: 'error', fallback: message })
    }
  } finally {
    isSubmitting.value = false
  }
}

const saveTemplateBranding = async () => {
  isSavingBranding.value = true
  try {
    await documentBrandApi.updateDocumentBrandSettings(localBrandingForDialog.value)
    toast.success({ key: 'saved', fallback: 'Branding saved' })
    showBrandingDialog.value = false
    generatePreview()
  } catch (error) {
    toast.error({ key: 'error', fallback: 'Failed to save branding' })
  } finally {
    isSavingBranding.value = false
  }
}

// Canvas editor flow
function goToCanvasStep2() {
  if (formData.name?.trim() && formData.document_type) canvasStep.value = 2
}
function canvasBack() {
  canvasStep.value = 1
}
function onCanvasFooterRightClick() {
  if (canvasStep.value === 1) goToCanvasStep2()
  else handleCanvasSave()
}
async function handleCanvasSave() {
  const editor = canvasEditorRef.value
  if (!editor) {
    toast.error({ key: 'error', fallback: 'Canvas editor not ready' })
    return
  }
  const html = editor.getExportedHtml()
  if (!html?.trim()) {
    toast.error({ key: 'error', fallback: 'Add some content to the canvas before saving' })
    return
  }
  isSubmitting.value = true
  try {
    if (editingTemplateId.value) {
      await documentApi.updateTemplate(editingTemplateId.value, {
        name: formData.name.trim(),
        description: formData.description?.trim() || undefined,
      })
      const version = await documentApi.createTemplateVersion(editingTemplateId.value, {
        html_template: html,
        css_content: '',
        change_notes: 'Updated from canvas editor',
      })
      toast.success({ key: 'success', fallback: 'Template updated successfully' })
      pendingPublishTemplateId.value = editingTemplateId.value
      pendingPublishVersionId.value = version.id ?? (version as { version_id?: string }).version_id ?? null
      showPublishPrompt.value = true
      editor.clearDraft?.()
    } else {
      const created = await documentApi.createTemplate({
        name: formData.name.trim(),
        document_type: formData.document_type,
        description: formData.description?.trim() || undefined,
        html_template: html,
        supported_languages: ['en'],
      })
      toast.success({ key: 'success', fallback: 'Template created successfully' })
      editor.clearDraft?.()
      const templateId = created.id ?? (created as { template_id?: string }).template_id ?? null
      if (templateId) {
        const versions = await documentApi.listTemplateVersions(templateId)
        const latest = (versions || []).sort((a: { version_number?: number }, b: { version_number?: number }) => (b.version_number ?? 0) - (a.version_number ?? 0))[0]
        const versionId = latest?.id ?? (latest as { version_id?: string })?.version_id ?? null
        pendingPublishTemplateId.value = templateId
        pendingPublishVersionId.value = versionId
        showPublishPrompt.value = true
      } else {
        setTimeout(() => router.push({ name: 'administration-templates' }), 1000)
      }
    }
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : 'Failed to save template'
    const isDuplicateName = /already exists|duplicate key|unique constraint|templates_tenant_id_name_key/i.test(message)
    if (isDuplicateName) {
      toast.error({
        key: 'admin.templates.duplicateName',
        fallback: 'A template with this name already exists. Please choose a different name.',
      })
    } else {
      toast.error({ key: 'error', fallback: message })
    }
  } finally {
    isSubmitting.value = false
  }
}
const isCanvasFormValid = computed(() => !!(formData.name?.trim() && formData.document_type))

function redirectToTemplatesList() {
  router.push({ name: 'administration-templates' })
}
function closePublishPrompt() {
  showPublishPrompt.value = false
  pendingPublishTemplateId.value = null
  pendingPublishVersionId.value = null
  redirectToTemplatesList()
}
async function handlePublishNow() {
  const templateId = pendingPublishTemplateId.value
  const versionId = pendingPublishVersionId.value
  if (!templateId || !versionId) {
    closePublishPrompt()
    return
  }
  isPublishing.value = true
  try {
    await documentApi.publishTemplateVersion(templateId, versionId)
    toast.success({ key: 'admin.templates.publishSuccess', fallback: 'Template published successfully.' })
    closePublishPrompt()
  } catch (err: unknown) {
    const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Failed to publish template'
    toast.error({ key: 'admin.templates.publishError', fallback: msg })
  } finally {
    isPublishing.value = false
  }
}

const isLoadingTemplates = ref(false)
/** Brand loaded when gallery modal opens, for template preview context */
const galleryBrand = ref<Awaited<ReturnType<typeof brandService.getMergedBrandSettings>> | null>(null)

function getSampleDataForType(documentType: string): Record<string, unknown> {
  const d = new Date().toISOString().split('T')[0]
  const base: Record<string, unknown> = {
    documentNumber: 'PREVIEW',
    documentDate: d,
    invoiceDate: d,
    total: 0,
    currency: 'XOF',
  }
  switch (documentType) {
    case 'lease':
      return { ...base, leaseNumber: 'PREVIEW', startDate: d, endDate: d, monthlyRent: 0, propertyAddress: '—', renterName: '—' }
    case 'invoice':
      return {
        ...base,
        invoiceNumber: 'PREVIEW',
        dueDate: d,
        items: [{ name: 'Loyer', quantity: 1, unitPrice: 0, totalAmount: 0 }],
        company: {},
        renter: { name: '—', email: '—', phone: '—', address: '—' },
        customer: { name: '—', email: '—', phone: '—', address: '—' },
        property: {},
        lease: {},
      }
    case 'receipt':
      return {
        ...base,
        receiptNumber: 'QL-PREVIEW',
        paymentDate: d,
        issueDate: d,
        paymentAmount: 690000,
        paymentMethod: 'Bank Transfer',
        transactionId: 'TXN-PREVIEW-001',
        paymentId: 'PAY-PREVIEW-001',
        invoiceNumber: 'INV-PREVIEW-001',
        currency: 'XOF',
        renter: {
          name: 'Awa Konate',
          email: 'awa.konate@example.com',
          address: 'Cocody, Abidjan',
        },
        property: {
          title: 'Residence Les Palmiers - Apt 3B',
          property_code: 'PROP-ABJ-003',
          situation: 'Cocody / Residence Les Palmiers',
          descriptif: 'Appartement 4 piece(s)',
        },
        items: [
          { description: 'Monthly rent - March 2026', amount: 675000 },
          { description: 'Service charges', amount: 15000 },
        ],
        notes: 'Payment received and posted to tenant account.',
        period: { month: 'Septembre', year: 2025 },
        callPeriod: 'Septembre 2025',
        callAmount: 690000,
        monthlyRent: 675000,
        charges: 15000,
        rent: { monthly: 675000, charges: 15000, total: 690000 },
        paymentTable: { periodLabel: 'Octobre-2025', rent: 675000, charges: 15000, total: 690000 },
        amountInWords: 'Six cent quatre-vingt-dix mille Francs CFA',
        amountRemaining: 0,
        agentName: '—',
      }
    case 'statement':
      return { ...base, owner: {}, property: {}, period: {}, data: {} }
    case 'notice':
    case 'termination':
      return { ...base, terminationNumber: 'PREVIEW', terminationDate: d, effectiveDate: d, propertyAddress: '—', renterName: '—' }
    case 'letter':
    case 'renewal':
      return { ...base, renewalNumber: 'PREVIEW', renewalDate: d, newStartDate: d, newEndDate: d, newMonthlyRent: 0, propertyAddress: '—', renterName: '—' }
    default:
      return base
  }
}

function brandToPreviewContext(brand: Awaited<ReturnType<typeof brandService.getMergedBrandSettings>> | null): Record<string, unknown> {
  if (!brand) return {}
  return {
    logo_url: brand.logoUrl,
    company_name: brand.companyName,
    city: 'Abidjan',
    address: '',
    zip_code: '',
    phone: '',
    email: brand.email,
    website: '',
    footer_text: brand.footerText,
  }
}

/** Handlebars context for gallery template preview (data + branding for templates that use root-level branding) */
const galleryPreviewContext = computed(() => {
  const sample = getSampleDataForType(formData.document_type)
  const brand = galleryBrand.value
  const brandData = brand
    ? {
        logoUrl: brand.logoUrl,
        companyName: brand.companyName,
        email: brand.email,
        primaryColor: brand.primaryColor,
        secondaryColor: brand.secondaryColor,
        footerText: brand.footerText,
      }
    : {}
  return {
    data: { ...sample, brand: brandData },
    branding: brandToPreviewContext(brand),
  }
})

const loadTemplates = async () => {
  isLoadingTemplates.value = true
  try {
    // Load local variants
    const localVariants = await getTemplateVariants(defaultTemplates)

    // Load backend templates
    const response = await documentApi.listTemplates()
    const backendTemplates = response.templates.map(t => ({
      id: t.id || '',
      name: t.name,
      category: t.document_type,
      template: t.html_template,
      description: t.description || 'Custom saved template',
      styleVariant: 'custom',
      industry: 'custom',
      layout: 'custom'
    })) as TemplateVariant[]

    templateVariants.value = [...localVariants, ...backendTemplates]
  } catch (error) {
    console.error('Failed to load templates:', error)
    // Fallback to local variants
    templateVariants.value = await getTemplateVariants(defaultTemplates)
  } finally {
    isLoadingTemplates.value = false
  }
}

// Watchers
watch(() => formData.document_type, () => {
  // If no template is selected, try to load a default one or reset
  // Could auto-select first variant here if desired
})

watch(() => watermarkConfig.value, generatePreview, { deep: true })

watch(showTemplateGalleryModal, async (isOpen) => {
  if (isOpen) {
    loadTemplates()
    try {
      galleryBrand.value = await brandService.getMergedBrandSettings()
    } catch {
      galleryBrand.value = null
    }
  }
})

// Real-time preview updates with debounce
const debouncedPreviewUpdate = debounce(async () => {
  await generatePreview()
}, 400)

// Watch template form data changes
watch(
  () => templateFormData.value,
  () => {
    if (formData.html_template.trim()) {
      debouncedPreviewUpdate()
    }
  },
  { deep: true }
)

// Watch HTML template changes for real-time preview
watch(
  () => formData.html_template,
  () => {
    if (formData.html_template.trim()) {
      debouncedPreviewUpdate()
    } else {
      previewHtml.value = ''
    }
  }
)

// Watch document type changes
watch(
  () => formData.document_type,
  () => {
    if (formData.html_template.trim()) {
      generatePreview()
    }
  }
)

const loadTemplateForEdit = async (templateId: string) => {
  try {
    const t = await documentApi.getTemplate(templateId)
    formData.name = t.name
    formData.document_type = t.document_type
    formData.description = t.description ?? ''
    formData.html_template = t.html_template ?? ''
    if (t.css_content) formData.css_content = t.css_content
  } catch (error) {
    console.error('Failed to load template for edit:', error)
    toast.error({ key: 'error', fallback: 'Failed to load template' })
    router.push({ name: 'administration-templates' })
  }
}

// Lifecycle
onMounted(async () => {
  const id = route.params.id as string | undefined
  if (id) {
    editingTemplateId.value = id
    await loadTemplateForEdit(id)
  }
  registerDocumentHandlebarsHelpers()
  await loadTemplates()
})
</script>

<template>
  <div class="bg-zinc-50 dark:bg-zinc-50 flex flex-col">
    <!-- Sticky header -->
    <div class="sticky top-0 z-10 bg-white dark:bg-card border-b border-zinc-200 dark:border-border -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 py-4">
      <PageHeader
        :title="editingTemplateId ? t('documents.createTemplate.editTitle', 'Edit Template') : t('documents.createTemplate.title', 'Create New Template')"
        :breadcrumbs="[{ label: t('documents.title', 'Documents'), path: '/documents' }, { label: editingTemplateId ? t('documents.createTemplate.editTitle', 'Edit Template') : t('documents.createTemplate.title', 'Create New Template') }]"
      >
        <template #actions>
          <button
            type="button"
            class="px-4 py-2 text-sm font-semibold uppercase tracking-wider text-zinc-500 dark:text-muted-foreground bg-white dark:bg-background border border-zinc-200 dark:border-border rounded-lg hover:bg-zinc-50 dark:hover:bg-muted transition-colors"
            @click="router.push('/documents')"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
        </template>
      </PageHeader>
    </div>

    <!-- Canvas editor flow (Fabric.js canvas with tools) -->
    <template v-if="useCanvasMode">
      <div class="flex items-center gap-4 px-6 py-2 border-b border-border bg-card shrink-0">
        <Button variant="ghost" size="icon" title="Back to details" @click="canvasStep = 1">
          <ArrowLeft class="h-4 w-4" />
        </Button>
        <span class="text-sm text-muted-foreground">{{ formData.name || 'Untitled' }}</span>
        <span class="text-sm text-muted-foreground">{{ documentTypes.find(d => d.value === formData.document_type)?.label ?? formData.document_type }}</span>
        <div class="flex-1" />
        <Button variant="outline" size="sm" class="text-xs" @click="showTemplateGalleryModal = true">
          {{ t('documents.createTemplate.fromGallery', 'From gallery') }}
        </Button>
      </div>
      <template v-if="canvasStep === 1">
        <div class="flex-1 overflow-auto flex items-start justify-center p-8">
          <div class="w-full max-w-md bg-white dark:bg-card border border-border rounded-xl shadow-sm p-8">
            <h2 class="text-lg font-semibold text-foreground mb-6">{{ t('documents.createTemplate.basicInfo', 'Template Details') }}</h2>
            <div class="space-y-4">
              <div>
                <label class="text-sm font-medium text-foreground mb-1.5 block">{{ t('documents.createTemplate.templateName', 'Template Name') }} <RequiredField /></label>
                <input v-model="formData.name" type="text" class="w-full px-3 py-2 bg-background border border-border rounded-md text-sm" :placeholder="t('documents.createTemplate.templateNamePlaceholder', 'e.g. Professional Invoice')" />
              </div>
              <div>
                <label class="text-sm font-medium text-foreground mb-1.5 block">{{ t('documents.createTemplate.documentType', 'Document Type') }} <RequiredField /></label>
                <select v-model="formData.document_type" class="w-full px-3 py-2 bg-background border border-border rounded-md text-sm">
                  <option v-for="type in documentTypes" :key="type.value" :value="type.value">{{ type.label }}</option>
                </select>
              </div>
              <div>
                <label class="text-sm font-medium text-foreground mb-1.5 block">{{ t('documents.createTemplate.templateDescription', 'Description') }}</label>
                <textarea v-model="formData.description" rows="2" class="w-full px-3 py-2 bg-background border border-border rounded-md text-sm resize-none" :placeholder="t('documents.createTemplate.descriptionPlaceholder', 'Optional description...')" />
              </div>
              <div>
                <label class="text-sm font-medium text-foreground mb-2 block">{{ t('documents.createTemplate.startFrom', 'Start from') }}</label>
                <p class="text-xs text-muted-foreground mb-3">{{ t('documents.createTemplate.startFromHint', 'Choose a blank canvas or a predesigned layout to edit.') }}</p>
                <div class="space-y-2">
                  <label
                    v-for="opt in canvasStarterOptions"
                    :key="opt.id"
                    class="flex items-start gap-3 p-3 rounded-lg border cursor-pointer transition-colors"
                    :class="selectedStarterPreset === opt.id ? 'border-primary bg-primary/5' : 'border-border hover:bg-muted/50'"
                  >
                    <input v-model="selectedStarterPreset" type="radio" :value="opt.id" class="mt-1" />
                    <div class="flex-1 min-w-0">
                      <span class="text-sm font-medium text-foreground">{{ opt.name }}</span>
                      <p class="text-xs text-muted-foreground mt-0.5">{{ opt.description }}</p>
                    </div>
                  </label>
                </div>
              </div>
            </div>
            <div class="mt-8 flex justify-end">
              <Button :disabled="!isCanvasFormValid" @click="goToCanvasStep2">{{ t('documents.createTemplate.design', 'Continue to design') }}</Button>
            </div>
          </div>
        </div>
      </template>
      <template v-else>
        <div class="flex-1 min-h-0 flex flex-col">
          <CanvasTemplateEditor
            ref="canvasEditorRef"
            :document-type="formData.document_type"
            :template-name="formData.name"
            :starter-preset="selectedStarterPreset"
          />
        </div>
      </template>
      <FormFixedFooter
        :left-label="canvasStep === 2 ? t('common.buttons.back', 'Back') : undefined"
        :show-left="canvasStep === 2"
        :right-label="isSubmitting ? t('common.labels.loading', 'Saving...') : (canvasStep === 1 ? t('documents.createTemplate.design', 'Continue to design') : t('documents.createTemplate.updateTemplate', 'Save Template'))"
        :right-loading="isSubmitting"
        :right-disabled="(canvasStep === 1 ? !isCanvasFormValid : false) || isSubmitting"
        @left-click="canvasBack"
        @right-click="onCanvasFooterRightClick"
      />
    </template>

    <!-- Gallery flow (default) -->
    <template v-else>
    <!-- Main Content -->
    <div class="flex-1 flex overflow-hidden pb-24">
      <!-- Left Sidebar: Configuration (onboarding-style card) -->
      <div class="w-[400px] border-r border-zinc-200 dark:border-border bg-white dark:bg-card overflow-y-auto shrink-0 flex flex-col shadow-sm">
        <div class="p-6 space-y-8">

          <!-- Basic Info -->
          <div class="space-y-4">
            <h2 class="text-xs font-semibold uppercase tracking-wider text-zinc-500 dark:text-muted-foreground">{{ t('documents.createTemplate.basicInfo', 'Template Details') }}</h2>
            <div class="space-y-3">
          <div>
                <label class="text-sm font-medium text-foreground mb-1.5 block">{{ t('documents.createTemplate.templateName', 'Template Name') }} <RequiredField /></label>
                <input v-model="formData.name" type="text" class="w-full px-3 py-2 bg-background border border-border rounded-md text-sm focus:ring-2 focus:ring-primary focus:border-primary" :placeholder="t('documents.createTemplate.templateNamePlaceholder', 'e.g. Professional Invoice')" />
        </div>

              <div>
                <label class="text-sm font-medium text-foreground mb-1.5 block">{{ t('documents.createTemplate.documentType', 'Document Type') }} <RequiredField /></label>
                <select v-model="formData.document_type" class="w-full px-3 py-2 bg-background border border-border rounded-md text-sm focus:ring-2 focus:ring-primary focus:border-primary">
                  <option v-for="type in documentTypes" :key="type.value" :value="type.value">{{ type.label }}</option>
                </select>
      </div>

            <div>
                <label class="text-sm font-medium text-foreground mb-1.5 block">{{ t('documents.createTemplate.templateDescription', 'Description') }}</label>
                <textarea v-model="formData.description" rows="2" class="w-full px-3 py-2 bg-background border border-border rounded-md text-sm resize-none focus:ring-2 focus:ring-primary focus:border-primary" :placeholder="t('documents.createTemplate.descriptionPlaceholder', 'Optional description...')"></textarea>
            </div>
          </div>
          </div>

          <div class="h-px bg-border"></div>

          <!-- Template Selection -->
          <div class="space-y-4">
            <div class="flex items-center justify-between">
              <h2 class="text-xs font-semibold uppercase tracking-wider text-zinc-500 dark:text-muted-foreground">{{ t('documents.createTemplate.design', 'Design') }}</h2>
              <div class="flex items-center gap-1">
                <Button variant="ghost" size="sm" class="h-8 text-xs" @click="showTemplateGalleryModal = true">
                  <LayoutTemplate class="h-3 w-3 mr-1.5" />
                  {{ t('documents.createTemplate.changeTemplate', 'Change Template') }}
                </Button>
                <Button variant="ghost" size="sm" class="h-8 text-xs" @click="useCanvasMode = true; canvasStep = 1">
                  {{ t('documents.createTemplate.designWithCanvas', 'Design with canvas') }}
                </Button>
              </div>
        </div>

            <div v-if="selectedTemplateVariant" class="border border-border rounded-lg p-3 bg-muted/30">
              <div class="flex items-start gap-3">
                <div class="w-12 h-12 bg-primary/10 rounded flex items-center justify-center shrink-0 text-primary">
                  <FileText class="h-6 w-6" />
          </div>
          <div>
                  <p class="text-sm font-medium text-foreground">{{ getTranslatedTemplateName(selectedTemplateVariant) }}</p>
                  <p class="text-xs text-muted-foreground line-clamp-1">{{ getTranslatedTemplateDescription(selectedTemplateVariant) }}</p>
            </div>
              </div>
            </div>
            <div v-else class="border border-dashed border-border rounded-lg p-6 text-center">
              <p class="text-sm text-muted-foreground mb-3">{{ t('documents.createTemplate.noTemplateSelected', 'No template selected') }}</p>
              <Button variant="outline" size="sm" @click="showTemplateGalleryModal = true">{{ t('documents.createTemplate.openGallery', 'Open Gallery') }}</Button>
              <p class="text-xs text-muted-foreground mt-3">or</p>
              <Button variant="outline" size="sm" class="mt-2" @click="useCanvasMode = true; canvasStep = 1">
                <LayoutTemplate class="h-4 w-4 mr-2" />
                {{ t('documents.createTemplate.designWithCanvas', 'Design with canvas') }}
              </Button>
          </div>
        </div>

          <div class="h-px bg-border"></div>

          <!-- Template Data Fields -->
          <div v-if="templateFields.length > 0" class="space-y-4">
            <h2 class="text-sm font-semibold uppercase text-muted-foreground tracking-wider">{{ t('documents.createTemplate.templateData', 'Template Data') }}</h2>
            <div v-if="isLoadingFields" class="flex items-center justify-center py-8">
              <Loader2 class="h-5 w-5 animate-spin text-muted-foreground" />
            </div>
            <div v-else class="max-h-[600px] overflow-y-auto pr-2">
              <TemplateFieldsForm
                :fields="templateFields"
                v-model="templateFormData"
              />
        </div>
      </div>

          <div class="h-px bg-border"></div>

          <!-- Branding & Styling -->
          <div class="space-y-4">
            <h2 class="text-xs font-semibold uppercase tracking-wider text-zinc-500 dark:text-muted-foreground">{{ t('documents.createTemplate.styling', 'Styling') }}</h2>

            <button class="w-full flex items-center justify-between p-3 border border-border rounded-lg hover:bg-muted/50 transition-colors text-left group" @click="openBrandingDialog">
              <div class="flex items-center gap-3">
                <div class="w-8 h-8 rounded-full bg-primary-100 text-primary-600 flex items-center justify-center group-hover:scale-110 transition-transform">
                <Building2 class="h-4 w-4" />
            </div>
                <div>
                  <p class="text-sm font-medium text-foreground">{{ t('documents.createTemplate.agencyBranding', 'Agency Branding') }}</p>
                  <p class="text-xs text-muted-foreground">{{ t('documents.createTemplate.agencyBrandingDescription', 'Logo, colors, contact info') }}</p>
            </div>
          </div>
              <ChevronRight class="h-4 w-4 text-muted-foreground" />
            </button>

            <!-- Watermark Toggle -->
            <div class="p-3 border border-border rounded-lg space-y-3">
            <div class="flex items-center justify-between">
                <div class="flex items-center gap-2">
                  <div class="w-8 h-8 rounded-full bg-zinc-100 text-zinc-600 flex items-center justify-center">
                    <Palette class="h-4 w-4" />
            </div>
                  <span class="text-sm font-medium text-foreground">{{ t('documents.createTemplate.watermark', 'Watermark') }}</span>
                </div>
                <input type="checkbox" v-model="watermarkConfig.enabled" class="toggle-checkbox" @change="generatePreview" />
              </div>

              <div v-if="watermarkConfig.enabled" class="pt-2 space-y-3 border-t border-border">
              <div>
                  <label class="text-xs text-muted-foreground mb-1 block">{{ t('common.labels.text', 'Text') }}</label>
                  <input v-model="watermarkConfig.text" type="text" class="w-full px-2 py-1 text-xs border border-border rounded" @input="generatePreview" />
              </div>
                <div class="grid grid-cols-2 gap-2">
              <div>
                    <label class="text-xs text-muted-foreground mb-1 block">{{ t('documents.createTemplate.opacity', 'Opacity') }}</label>
                    <input v-model.number="watermarkConfig.opacity" type="number" step="0.1" min="0" max="1" class="w-full px-2 py-1 text-xs border border-border rounded" @input="generatePreview" />
              </div>
              <div>
                    <label class="text-xs text-muted-foreground mb-1 block">{{ t('documents.createTemplate.rotation', 'Rotation') }}</label>
                    <input v-model.number="watermarkConfig.rotation" type="number" class="w-full px-2 py-1 text-xs border border-border rounded" @input="generatePreview" />
              </div>
          </div>
        </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Panel: Live Preview -->
      <div class="flex-1 bg-muted/30 p-8 flex flex-col overflow-hidden relative">
        <!-- Toolbar -->
        <div class="absolute top-4 right-8 z-10 flex items-center gap-2 bg-background/80 backdrop-blur border border-border p-1.5 rounded-lg shadow-sm">
              <Button
            variant="ghost"
            size="icon"
            class="h-8 w-8"
            @click="generatePreview"
            title="Refresh Preview"
            :disabled="isGeneratingPreview || !formData.html_template.trim()"
              >
            <RefreshCw class="h-4 w-4" :class="{ 'animate-spin': isGeneratingPreview }" />
              </Button>
          <div class="w-px h-4 bg-border"></div>
              <Button
            variant="ghost"
            size="icon"
            class="h-8 w-8"
            @click="showFullscreenPreview = true"
            title="Fullscreen Preview"
            :disabled="!previewHtml"
              >
            <Maximize2 class="h-4 w-4" />
              </Button>
            </div>

        <!-- Preview Container -->
        <div class="preview-container flex-1 flex items-center justify-center overflow-auto p-4">
          <!-- Loading State -->
          <div v-if="isGeneratingPreview && !previewHtml" class="flex flex-col items-center justify-center py-12">
            <Loader2 class="h-8 w-8 animate-spin text-primary mb-4" />
            <p class="text-sm text-muted-foreground">{{ t('documents.createTemplate.generatingPreview', 'Generating preview...') }}</p>
          </div>

          <!-- Preview Content -->
          <div
            v-else-if="previewHtml"
            class="preview-wrapper w-full max-w-full min-h-full bg-white shadow-lg rounded-sm transition-all duration-300 transform origin-top"
            :class="{ 'opacity-50 blur-[1px]': isGeneratingPreview }"
          >
            <div class="p-8">
              <ShadowPreview :html="previewHtml" class="w-full h-full max-w-full" />
              </div>
            </div>

          <!-- Empty State -->
          <div v-else class="flex flex-col items-center justify-center h-[297mm] text-muted-foreground">
            <FileText class="h-16 w-16 mb-4 opacity-20" />
            <p class="text-sm mb-2">{{ t('documents.createTemplate.selectTemplateToPreview', 'Select a template to view preview') }}</p>
            <Button variant="outline" class="mt-4" @click="showTemplateGalleryModal = true">
              <LayoutTemplate class="h-4 w-4 mr-2" />
              {{ t('documents.createTemplate.selectTemplate', 'Select Template') }}
            </Button>
          </div>
          </div>
        </div>
      </div>

    <!-- Fixed footer (onboarding-style) -->
    <FormFixedFooter
      :left-label="t('common.buttons.back', 'Back')"
      :show-left="true"
      :right-label="isSubmitting ? t('common.labels.loading', 'Saving...') : t('documents.createTemplate.updateTemplate', 'Save Template')"
      :right-loading="isSubmitting"
      :right-disabled="!isFormValid || isSubmitting"
      @left-click="router.push('/documents')"
      @right-click="handleSubmit"
    />
    </template>

    <!-- Modals -->
    <Dialog v-model:open="showTemplateGalleryModal">
      <DialogContent class="w-[92vw] min-w-[1600px] h-[90vh] flex flex-col p-0 gap-0">
        <DialogHeader class="p-6 border-b border-border shrink-0">
          <DialogTitle>{{ t('documents.createTemplate.templateGallery', 'Template Gallery') }}</DialogTitle>
          <DialogDescription>{{ t('documents.createTemplate.chooseStartingPoint', 'Choose a starting point for your document') }}</DialogDescription>
          <p v-if="useCanvasMode" class="text-sm text-muted-foreground mt-2">
            {{ t('documents.createTemplate.galleryFromCanvasHint', 'Selecting a template will switch to HTML mode with that template.') }}
          </p>
        </DialogHeader>
        <div class="flex-1 min-h-0 overflow-hidden flex flex-col">
          <div v-if="isLoadingTemplates" class="flex justify-center items-center flex-1">
            <Loader2 class="animate-spin h-8 w-8 text-primary" />
          </div>
          <TemplateGallery
            v-else
            class="flex-1 min-h-0"
            :document-type="formData.document_type"
            :variants="templateVariants"
            :selected-template-id="selectedTemplateVariant?.id || null"
            :preview-context="galleryPreviewContext"
            @select="handleTemplateSelect"
          />
        </div>
        <DialogFooter class="p-4 border-t border-border shrink-0">
          <Button variant="outline" @click="showTemplateGalleryModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Branding Dialog (Reused logic) -->
    <Dialog v-model:open="showBrandingDialog">
      <DialogContent class="max-w-2xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{{ t('documents.createTemplate.agencyBranding', 'Agency Branding') }}</DialogTitle>
          <DialogDescription>{{ t('documents.createTemplate.agencyBrandingDialogDescription', 'Customize how your agency appears on documents.') }}</DialogDescription>
        </DialogHeader>

        <div class="space-y-6 py-4">
          <!-- Colors Section -->
            <div>
            <h3 class="text-sm font-semibold text-foreground mb-3">{{ t('settings.documentBranding.colors', 'Colors') }}</h3>
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="text-sm font-medium mb-1 block">{{ t('settings.documentBranding.primaryColor', 'Primary Color') }}</label>
                <div class="flex gap-2">
                  <input v-model="localBrandingForDialog.primary_color" type="color" class="h-9 w-9 p-0 border-0 rounded cursor-pointer" @input="generatePreview" />
                  <input v-model="localBrandingForDialog.primary_color" type="text" class="flex-1 px-3 py-2 border border-border rounded-md text-sm uppercase" @input="generatePreview" />
            </div>
          </div>
            <div>
                <label class="text-sm font-medium mb-1 block">{{ t('settings.documentBranding.secondaryColor', 'Secondary Color') }}</label>
                <div class="flex gap-2">
                  <input v-model="localBrandingForDialog.secondary_color" type="color" class="h-9 w-9 p-0 border-0 rounded cursor-pointer" @input="generatePreview" />
                  <input v-model="localBrandingForDialog.secondary_color" type="text" class="flex-1 px-3 py-2 border border-border rounded-md text-sm uppercase" @input="generatePreview" />
            </div>
              </div>
              <div>
                <label class="text-sm font-medium mb-1 block">{{ t('settings.documentBranding.accentColor', 'Accent Color') }}</label>
                <div class="flex gap-2">
                  <input v-model="localBrandingForDialog.accent_color" type="color" class="h-9 w-9 p-0 border-0 rounded cursor-pointer" @input="generatePreview" />
                  <input v-model="localBrandingForDialog.accent_color" type="text" class="flex-1 px-3 py-2 border border-border rounded-md text-sm uppercase" @input="generatePreview" />
              </div>
            </div>
            <div>
                <label class="text-sm font-medium mb-1 block">{{ t('settings.documentBranding.textColor', 'Text Color') }}</label>
                <div class="flex gap-2">
                  <input v-model="localBrandingForDialog.text_color" type="color" class="h-9 w-9 p-0 border-0 rounded cursor-pointer" @input="generatePreview" />
                  <input v-model="localBrandingForDialog.text_color" type="text" class="flex-1 px-3 py-2 border border-border rounded-md text-sm uppercase" @input="generatePreview" />
            </div>
              </div>
            <div>
                <label class="text-sm font-medium mb-1 block">{{ t('settings.documentBranding.backgroundColor', 'Background Color') }}</label>
                <div class="flex gap-2">
                  <input v-model="localBrandingForDialog.background_color" type="color" class="h-9 w-9 p-0 border-0 rounded cursor-pointer" @input="generatePreview" />
                  <input v-model="localBrandingForDialog.background_color" type="text" class="flex-1 px-3 py-2 border border-border rounded-md text-sm uppercase" @input="generatePreview" />
                </div>
              </div>
            </div>
          </div>

          <!-- Logo Section -->
          <div>
            <h3 class="text-sm font-semibold text-foreground mb-3">{{ t('settings.documentBranding.logo', 'Logo') }}</h3>
          <div class="space-y-4">
              <div>
                <label class="text-sm font-medium mb-1 block">{{ t('settings.documentBranding.logoUrl', 'Logo URL') }}</label>
                <input v-model="localBrandingForDialog.logo_url" type="text" class="w-full px-3 py-2 border border-border rounded-md" :placeholder="t('settings.documentBranding.logoUrlPlaceholder', 'https://...')" @input="generatePreview" />
              </div>
            <div class="grid grid-cols-2 gap-4">
              <div>
                  <label class="text-sm font-medium mb-1 block">{{ t('settings.documentBranding.logoWidth', 'Width (px)') }}</label>
                  <input v-model.number="localBrandingForDialog.logo_width" type="number" min="1" max="1000" class="w-full px-3 py-2 border border-border rounded-md text-sm" @input="generatePreview" />
              </div>
              <div>
                  <label class="text-sm font-medium mb-1 block">{{ t('settings.documentBranding.logoHeight', 'Height (px)') }}</label>
                  <input v-model.number="localBrandingForDialog.logo_height" type="number" min="1" max="1000" class="w-full px-3 py-2 border border-border rounded-md text-sm" @input="generatePreview" />
                </div>
              </div>
            </div>
          </div>

          <!-- Typography Section -->
          <div>
            <h3 class="text-sm font-semibold text-foreground mb-3">{{ t('settings.documentBranding.typography', 'Typography') }}</h3>
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="text-sm font-medium mb-1 block">{{ t('settings.documentBranding.bodyFont', 'Body Font') }}</label>
                <select v-model="localBrandingForDialog.font_family" class="w-full px-3 py-2 border border-border rounded-md text-sm" @change="generatePreview">
                  <option value="Inter, sans-serif">Inter</option>
                  <option value="Roboto, sans-serif">Roboto</option>
                  <option value="Open Sans, sans-serif">Open Sans</option>
                  <option value="Lato, sans-serif">Lato</option>
                  <option value="Montserrat, sans-serif">Montserrat</option>
                  <option value="Times New Roman, serif">Times New Roman</option>
                  <option value="Georgia, serif">Georgia</option>
                  <option value="Arial, sans-serif">Arial</option>
                </select>
              </div>
              <div>
                <label class="text-sm font-medium mb-1 block">{{ t('settings.documentBranding.headingFont', 'Heading Font') }}</label>
                <select v-model="localBrandingForDialog.heading_font" class="w-full px-3 py-2 border border-border rounded-md text-sm" @change="generatePreview">
                  <option value="Inter, sans-serif">Inter</option>
                  <option value="Roboto, sans-serif">Roboto</option>
                  <option value="Open Sans, sans-serif">Open Sans</option>
                  <option value="Lato, sans-serif">Lato</option>
                  <option value="Montserrat, sans-serif">Montserrat</option>
                  <option value="Times New Roman, serif">Times New Roman</option>
                  <option value="Georgia, serif">Georgia</option>
                  <option value="Arial, sans-serif">Arial</option>
                </select>
              </div>
            </div>
          </div>

          <!-- Footer Section -->
          <div>
            <h3 class="text-sm font-semibold text-foreground mb-3">{{ t('settings.documentBranding.footer', 'Footer') }}</h3>
            <div>
              <label class="text-sm font-medium mb-1 block">{{ t('settings.documentBranding.footerText', 'Footer Text') }}</label>
              <textarea v-model="localBrandingForDialog.footer_text" rows="2" class="w-full px-3 py-2 border border-border rounded-md resize-none" :placeholder="t('settings.documentBranding.footerTextPlaceholder', 'Company info for footer...')" @input="generatePreview"></textarea>
            </div>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" @click="showBrandingDialog = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
          <Button @click="saveTemplateBranding" :disabled="isSavingBranding">
            <Loader2 v-if="isSavingBranding" class="h-4 w-4 mr-2 animate-spin" />
            {{ t('common.buttons.save', 'Save Changes') }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Publish template prompt (after save) -->
    <Dialog v-model:open="showPublishPrompt">
      <DialogContent class="max-w-md">
        <DialogHeader>
          <DialogTitle>{{ t('documents.createTemplate.publishPromptTitle', 'Template saved') }}</DialogTitle>
          <DialogDescription>{{ t('documents.createTemplate.publishPromptMessage', 'Publish this version now so it can be used when generating documents?') }}</DialogDescription>
        </DialogHeader>
        <DialogFooter class="gap-2 sm:gap-0">
          <Button variant="outline" :disabled="isPublishing" @click="closePublishPrompt">
            {{ t('documents.createTemplate.publishLater', 'Later') }}
          </Button>
          <Button :disabled="isPublishing" @click="handlePublishNow">
            <Loader2 v-if="isPublishing" class="h-4 w-4 mr-2 animate-spin" />
            {{ t('documents.createTemplate.publishNow', 'Publish now') }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Fullscreen Preview -->
    <Teleport to="body">
      <div v-if="showFullscreenPreview" class="fullscreen-preview-modal fixed inset-0 z-50 bg-background flex flex-col">
        <div class="h-16 px-6 border-b border-border flex items-center justify-between flex-shrink-0">
          <div>
            <h2 class="font-semibold text-lg">{{ t('documents.createTemplate.fullscreenPreview', 'Fullscreen Preview') }}</h2>
            <p class="text-sm text-muted-foreground mt-1">{{ t('documents.createTemplate.fullscreenPreviewDescription', 'View your document template in fullscreen') }}</p>
          </div>
          <div class="flex items-center gap-2">
            <Button variant="ghost" size="icon" @click="generatePreview" title="Refresh Preview">
              <RefreshCw class="h-4 w-4" :class="{ 'animate-spin': isGeneratingPreview }" />
            </Button>
            <Button variant="outline" @click="showFullscreenPreview = false">
              <Minimize2 class="h-4 w-4 mr-2" /> Exit
            </Button>
          </div>
        </div>
        <div class="fullscreen-preview-content flex-1 overflow-auto p-8 bg-muted/30 flex justify-center">
          <div v-if="isGeneratingPreview && !previewHtml" class="flex flex-col items-center justify-center h-full">
            <Loader2 class="h-8 w-8 animate-spin text-primary mb-4" />
            <p class="text-sm text-muted-foreground">{{ t('documents.createTemplate.generatingPreview', 'Generating preview...') }}</p>
            </div>
          <div v-else-if="previewHtml" class="fullscreen-preview-wrapper w-full max-w-full min-h-full p-8 bg-white shadow-lg rounded-sm" :class="{ 'opacity-50 blur-[1px]': isGeneratingPreview }">
            <ShadowPreview :html="previewHtml" class="w-full h-full max-w-full" />
          </div>
          <div v-else class="flex flex-col items-center justify-center h-full text-muted-foreground">
            <FileText class="h-16 w-16 mb-4 opacity-20" />
            <p class="text-sm">{{ t('documents.detail.noPreview', 'No preview available') }}</p>
          </div>
        </div>
      </div>
    </Teleport>

  </div>
</template>

<style scoped>
/* Custom scrollbar for sidebar */
::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}
::-webkit-scrollbar-track {
  background: transparent;
}
::-webkit-scrollbar-thumb {
  background: hsl(var(--border));
  border-radius: 3px;
}
::-webkit-scrollbar-thumb:hover {
  background: hsl(var(--muted-foreground) / 0.5);
}

/* Preview Container - CSS Isolation */
.preview-container {
  isolation: isolate;
  contain: layout style paint;
  position: relative;
}

.preview-wrapper {
  isolation: isolate;
  contain: layout style paint;
  position: relative;
  /* Ensure the wrapper creates a new stacking context */
  transform: translateZ(0);
  will-change: contents;
}

/* Ensure ShadowPreview container is properly isolated */
.preview-wrapper :deep(.shadow-preview-container) {
  isolation: isolate;
  contain: layout style paint;
  position: relative;
}

/* Fullscreen Preview Modal - CSS Isolation */
.fullscreen-preview-modal {
  isolation: isolate;
  contain: layout style paint;
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 50;
}

.fullscreen-preview-content {
  isolation: isolate;
  contain: layout style paint;
  position: relative;
}

.fullscreen-preview-wrapper {
  isolation: isolate;
  contain: layout style paint;
  position: relative;
  /* Ensure the wrapper creates a new stacking context */
  transform: translateZ(0);
  will-change: contents;
}

/* Prevent any styles from leaking out of the preview */
.fullscreen-preview-modal :deep(*) {
  /* Reset any global styles that might affect the preview */
  box-sizing: border-box;
}

/* Ensure ShadowPreview container is properly isolated */
.fullscreen-preview-wrapper :deep(.shadow-preview-container) {
  isolation: isolate;
  contain: layout style paint;
  position: relative;
}
</style>
