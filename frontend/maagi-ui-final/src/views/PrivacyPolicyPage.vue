<script setup lang="ts">
import { useTranslation } from 'i18next-vue'
import { useRouter } from 'vue-router'
import { ArrowLeft, Shield } from 'lucide-vue-next'
import MaagiLogo from '@/components/ui/MaagiLogo.vue'

const { t } = useTranslation()
const router = useRouter()

const effectiveDate = '2026-01-01'

const sections = [
  {
    titleKey: 'privacy.sections.collect.title',
    titleFallback: 'Information We Collect',
    contentKey: 'privacy.sections.collect.content',
    contentFallback: `We collect information you provide when creating an account, managing properties, or using our services. This includes:\n\n• Account data: Name, email address, phone number, organization name\n• Property data: Property details, addresses, tenant information, lease terms\n• Financial data: Rent amounts, payment records, invoice details (we do not store credit card numbers)\n• Usage data: How you interact with the platform, features used, and session information\n• Device data: Browser type, IP address, and device identifiers for security purposes`,
  },
  {
    titleKey: 'privacy.sections.use.title',
    titleFallback: 'How We Use Your Information',
    contentKey: 'privacy.sections.use.content',
    contentFallback: `Your information is used to:\n\n• Provide and maintain our property management services\n• Process rent payments, generate invoices, and manage financial records\n• Send notifications about leases, payments, and maintenance requests\n• Improve our platform through anonymized usage analytics\n• Ensure security and prevent unauthorized access\n• Comply with legal and regulatory requirements`,
  },
  {
    titleKey: 'privacy.sections.sharing.title',
    titleFallback: 'Information Sharing',
    contentKey: 'privacy.sections.sharing.content',
    contentFallback: `We do not sell your personal information. We may share data with:\n\n• Your organization members: Team members within your agency can access shared property and tenant data based on their assigned roles\n• Service providers: Payment processors, email delivery services, and cloud hosting providers that help us operate the platform\n• Legal compliance: When required by law, court order, or to protect the rights and safety of our users\n\nAll third-party providers are bound by data processing agreements and are required to protect your information.`,
  },
  {
    titleKey: 'privacy.sections.security.title',
    titleFallback: 'Data Security',
    contentKey: 'privacy.sections.security.content',
    contentFallback: `We implement industry-standard security measures:\n\n• All data is encrypted in transit (TLS) and at rest (AES-256)\n• Role-based access control ensures users only see data relevant to their role\n• Multi-tenant isolation prevents data leakage between organizations\n• Regular security audits and vulnerability assessments\n• Secure authentication with support for passkeys and multi-factor authentication`,
  },
  {
    titleKey: 'privacy.sections.retention.title',
    titleFallback: 'Data Retention',
    contentKey: 'privacy.sections.retention.content',
    contentFallback: `We retain your data for as long as your account is active or as needed to provide services. Specifically:\n\n• Account data: Retained until you request deletion\n• Financial records: Retained for a minimum of 10 years as required by law\n• Lease and property data: Retained for the duration of the lease plus 5 years\n• Usage logs: Retained for 12 months for security and analytics purposes\n\nYou may request deletion of your personal data at any time, subject to legal retention requirements.`,
  },
  {
    titleKey: 'privacy.sections.rights.title',
    titleFallback: 'Your Rights',
    contentKey: 'privacy.sections.rights.content',
    contentFallback: `Depending on your jurisdiction, you have the right to:\n\n• Access: Request a copy of your personal data\n• Rectification: Correct inaccurate or incomplete data\n• Erasure: Request deletion of your personal data\n• Portability: Receive your data in a structured, machine-readable format\n• Restriction: Limit how we process your data\n• Objection: Object to processing based on legitimate interests\n\nTo exercise any of these rights, contact us at privacy@maagi.com.`,
  },
  {
    titleKey: 'privacy.sections.cookies.title',
    titleFallback: 'Cookies & Local Storage',
    contentKey: 'privacy.sections.cookies.content',
    contentFallback: `We use essential cookies and local storage to:\n\n• Keep you signed in across sessions\n• Remember your language preference\n• Store onboarding progress\n\nWe do not use third-party tracking cookies or advertising pixels. Analytics data is collected anonymously and cannot be traced to individual users.`,
  },
  {
    titleKey: 'privacy.sections.changes.title',
    titleFallback: 'Changes to This Policy',
    contentKey: 'privacy.sections.changes.content',
    contentFallback: `We may update this Privacy Policy from time to time. When we make significant changes, we will notify you through the platform or via email. Continued use of MAAGI after changes are posted constitutes acceptance of the updated policy.`,
  },
]
</script>

<template>
  <div class="min-h-screen bg-white">
    <!-- Header -->
    <div class="border-b border-zinc-100">
      <div class="max-w-4xl mx-auto px-6 py-6 sm:py-8 flex items-center justify-between">
        <MaagiLogo size="md" variant="full" />
        <button
          @click="router.back()"
          class="inline-flex items-center gap-2 text-sm text-zinc-500 hover:text-zinc-900 transition-colors"
        >
          <ArrowLeft class="w-4 h-4" />
          {{ t('common.buttons.back', 'Back') }}
        </button>
      </div>
    </div>

    <!-- Hero -->
    <div class="border-b border-zinc-100 bg-zinc-50">
      <div class="max-w-4xl mx-auto px-6 py-10 sm:py-16">
        <div class="flex items-center gap-3 mb-4">
          <div class="w-10 h-10 rounded-xl bg-zinc-900 flex items-center justify-center">
            <Shield class="w-5 h-5 text-white" :stroke-width="2" />
          </div>
          <span class="text-xs font-semibold text-zinc-400 uppercase tracking-widest">{{ t('privacy.legal', 'Legal') }}</span>
        </div>
        <h1 class="text-3xl sm:text-4xl font-bold text-zinc-900 tracking-tight">
          {{ t('privacy.title', 'Privacy Policy') }}
        </h1>
        <p class="mt-3 text-lg text-zinc-500 max-w-xl">
          {{ t('privacy.subtitle', 'How MAAGI collects, uses, and protects your information.') }}
        </p>
        <p class="mt-4 text-sm text-zinc-400">
          {{ t('privacy.effectiveDate', 'Effective date') }}: {{ new Date(effectiveDate).toLocaleDateString(undefined, { year: 'numeric', month: 'long', day: 'numeric' }) }}
        </p>
      </div>
    </div>

    <!-- Content -->
    <div class="max-w-4xl mx-auto px-6 py-12 sm:py-16 relative overflow-hidden">
      <!-- Decorative -->
      <Shield
        :stroke-width="0.6"
        class="pointer-events-none select-none absolute -bottom-16 -right-16 w-80 h-80 text-zinc-900/[0.02] rotate-12"
        aria-hidden="true"
      />
      <div class="prose-privacy space-y-12">
        <section v-for="(section, idx) in sections" :key="idx" :id="'section-' + idx">
          <h2 class="text-xl font-semibold text-zinc-900 mb-4 pb-3 border-b border-zinc-100">
            {{ t(section.titleKey, section.titleFallback) }}
          </h2>
          <div class="text-[15px] text-zinc-600 leading-[1.8] whitespace-pre-line">
            {{ t(section.contentKey, section.contentFallback) }}
          </div>
        </section>
      </div>

      <!-- Contact -->
      <div class="mt-16 border border-zinc-200 rounded-2xl p-8 sm:p-10 flex flex-col sm:flex-row items-start sm:items-center gap-6">
        <div class="flex-1">
          <h3 class="text-lg font-semibold text-zinc-900 mb-1">
            {{ t('privacy.contact.title', 'Questions about your privacy?') }}
          </h3>
          <p class="text-sm text-zinc-500">
            {{ t('privacy.contact.subtitle', 'Our team is here to help with any privacy-related concerns.') }}
          </p>
        </div>
        <a
          href="mailto:privacy@maagi.com"
          class="inline-flex items-center gap-2 px-6 py-3 bg-zinc-900 text-white rounded-xl text-sm font-medium hover:bg-zinc-800 transition-colors shrink-0"
        >
          privacy@maagi.com
        </a>
      </div>
    </div>

    <!-- Footer -->
    <div class="border-t border-zinc-100 py-8">
      <p class="text-center text-xs text-zinc-400">
        &copy; {{ new Date().getFullYear() }} MAAGI. {{ t('privacy.allRightsReserved', 'All rights reserved.') }}
      </p>
    </div>
  </div>
</template>

<style scoped>
.prose-privacy h2 {
  scroll-margin-top: 2rem;
}
</style>
