<script setup lang="ts">
import { ref, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter } from 'vue-router'
import {
  FileSignature,
  FileX,
  ArrowLeft,
  FileSignature as FileContract,
  ClipboardList,
  Mail,
  AlertCircle,
  FileBarChart,
  FileBarChart as FileSpreadsheet,
  Search,
  Wrench,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import CardHeader from '@/components/ui/card/CardHeader.vue'
import CardTitle from '@/components/ui/card/CardTitle.vue'
import CardContent from '@/components/ui/card/CardContent.vue'
import PageHeader from '@/components/ui/PageHeader.vue'

const router = useRouter()
const { t } = useTranslation()

const documentTypes = computed(() => [
  // NOTE: Invoice, Rent Receipt, and Renewal Offer are intentionally NOT listed here.
  // They must be generated from their owning entity (lease / renter) so context
  // (lease terms, renter identity, amounts) is known up-front. Start those flows
  // from the lease detail page (invoice, renewal) or renter detail page (receipt).
  {
    id: 'lease',
    name: t('documents.generate.lease', 'Lease Agreement'),
    description: t('documents.generate.leaseDescription', 'Create lease agreements for properties'),
    icon: FileSignature,
    color: 'blue',
    route: '/documents/generate/lease',
  },
  {
    id: 'contract',
    name: t('documents.generate.contract', 'Service Contract'),
    description: t('documents.generate.contractDescription', 'Create service contracts and agreements'),
    icon: FileContract,
    color: 'purple',
    route: '/documents/generate/contract',
  },
  {
    id: 'inspection',
    name: t('documents.generate.inspection', 'Inspection Report'),
    description: t('documents.generate.inspectionDescription', 'Generate property inspection reports'),
    icon: ClipboardList,
    color: 'amber',
    route: '/documents/generate/inspection',
  },
  {
    id: 'letter',
    name: t('documents.generate.letter', 'Business Letter'),
    description: t('documents.generate.letterDescription', 'Create formal business letters'),
    icon: Mail,
    color: 'indigo',
    route: '/documents/generate/letter',
  },
  {
    id: 'notice',
    name: t('documents.generate.notice', 'Official Notice'),
    description: t('documents.generate.noticeDescription', 'Create official notices and communications'),
    icon: AlertCircle,
    color: 'orange',
    route: '/documents/generate/notice',
  },
  {
    id: 'statement',
    name: t('documents.generate.statement', 'Financial Statement'),
    description: t('documents.generate.statementDescription', 'Generate owner financial statements'),
    icon: FileBarChart,
    color: 'cyan',
    route: '/documents/generate/statement',
  },
  {
    id: 'proposal_invoice',
    name: t('documents.generate.proposalInvoice', 'Proposal & Invoice'),
    description: t('documents.generate.proposalInvoiceDescription', 'Create proposals that convert to invoices'),
    icon: FileSpreadsheet,
    color: 'pink',
    route: '/documents/generate/proposal-invoice',
  },
  {
    id: 'report',
    name: t('documents.generate.report', 'Business Report'),
    description: t('documents.generate.reportDescription', 'Generate business and activity reports'),
    icon: Search,
    color: 'slate',
    route: '/documents/generate/report',
  },
  {
    id: 'work_order',
    name: t('documents.generate.workOrder', 'Work Order'),
    description: t('documents.generate.workOrderDescription', 'Create maintenance and work orders'),
    icon: Wrench,
    color: 'yellow',
    route: '/documents/generate/work-order',
  },
  {
    id: 'termination',
    name: t('documents.generate.termination', 'Termination Notice'),
    description: t('documents.generate.terminationDescription', 'Create lease termination notices'),
    icon: FileX,
    color: 'red',
    route: '/documents/generate/termination',
  },
])

const breadcrumbItems = computed(() => [
  { label: t('documents.title', 'Documents') },
  { label: t('documents.generate.title', 'Generate Document') },
])

const handleSelectDocumentType = (type: { route: string }) => {
  router.push(type.route)
}
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <!-- Header -->
    <PageHeader
      :title="t('documents.generate.title', 'Generate Document')"
      :description="t('documents.generate.selectType', 'Select the type of document you want to generate')"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <Button variant="ghost" size="sm" @click="router.push('/documents')">
          <ArrowLeft class="h-4 w-4" />
          {{ t('common.buttons.back', 'Back') }}
        </Button>
        <Button variant="outline" size="sm" @click="router.push('/documents')">
          <FileStack class="h-4 w-4" />
          {{ t('documents.management.viewGeneratedDocuments', 'View generated documents') }}
        </Button>
      </template>
    </PageHeader>

    <!-- Document Type Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <Card
        v-for="docType in documentTypes"
        :key="docType.id"
        class="cursor-pointer hover:shadow-lg transition-all duration-200 hover:scale-[1.02]"
        @click="handleSelectDocumentType(docType)"
      >
        <CardHeader>
          <div class="flex items-start justify-between mb-4">
            <div
              :class="[
                'w-12 h-12 rounded-lg flex items-center justify-center',
                docType.color === 'teal' && 'bg-primary-50',
                docType.color === 'blue' && 'bg-primary-50',
                docType.color === 'green' && 'bg-green-50',
                docType.color === 'red' && 'bg-red-50',
                docType.color === 'purple' && 'bg-purple-50',
                docType.color === 'amber' && 'bg-amber-50',
                docType.color === 'indigo' && 'bg-indigo-50',
                docType.color === 'orange' && 'bg-orange-50',
                docType.color === 'cyan' && 'bg-cyan-50',
                docType.color === 'pink' && 'bg-pink-50',
                docType.color === 'slate' && 'bg-slate-50',
                docType.color === 'yellow' && 'bg-yellow-50',
                docType.color === 'teal' && 'bg-primary-50',
              ]"
            >
              <component
                :is="docType.icon"
                :class="[
                  'h-6 w-6',
                  docType.color === 'teal' && 'text-primary-600',
                  docType.color === 'blue' && 'text-primary',
                  docType.color === 'green' && 'text-green-600',
                  docType.color === 'red' && 'text-red-600',
                  docType.color === 'purple' && 'text-purple-600',
                  docType.color === 'amber' && 'text-amber-600',
                  docType.color === 'indigo' && 'text-indigo-600',
                  docType.color === 'orange' && 'text-orange-600',
                  docType.color === 'cyan' && 'text-cyan-600',
                  docType.color === 'pink' && 'text-pink-600',
                  docType.color === 'slate' && 'text-slate-600',
                  docType.color === 'yellow' && 'text-yellow-600',
                  docType.color === 'teal' && 'text-primary',
                ]"
              />
            </div>
          </div>
          <CardTitle class="text-xl mb-2">{{ docType.name }}</CardTitle>
        </CardHeader>
        <CardContent>
          <p class="text-sm text-zinc-600 font-sans mb-4">{{ docType.description }}</p>
          <Button
            :variant="docType.color === 'blue' || docType.color === 'teal' ? 'default' : 'outline'"
            class="w-full"
            @click.stop="handleSelectDocumentType(docType)"
          >
            {{ t('documents.generate.generate', 'Generate') }} {{ docType.name }}
          </Button>
        </CardContent>
      </Card>
    </div>
  </div>
</template>

<style scoped></style>

