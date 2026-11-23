<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { ownerApi } from '@/services/ownerApi'
import { documentApi } from '@/services/documentApi'
import type { GeneratedDocument } from '@/services/documentApi'
import { useAuthStore } from '@/stores/auth'
import { useToast } from '@/composables/useToast'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import type { Owner } from '@/types/owner'
import { FileText, ArrowLeft, Eye, Download, ChevronLeft, ChevronRight, Plus, LayoutDashboard } from 'lucide-vue-next'

/** Row for table: always from document API (document_type=statement, related_entity=owner:id) */
interface StatementRow {
  id: string
  number: string
  title: string
  date: string
  viewUrl?: string
  downloadUrl?: string
}

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const owner = ref<Owner | null>(null)
const statementRows = ref<StatementRow[]>([])
const totalStatements = ref(0)
const page = ref(1)
const pageSize = ref(10)
const isLoading = ref(true)
const isLoadingStatements = ref(false)
const toast = useToast()

// Filters
const filterStatementType = ref<string | ''>('')
const filterStatus = ref<string | ''>('')
const filterPeriodStart = ref<string | ''>('')
const filterPeriodEnd = ref<string | ''>('')

function applyFilters() {
  page.value = 1
  fetchStatements()
}

function clearFilters() {
  filterStatementType.value = ''
  filterStatus.value = ''
  filterPeriodStart.value = ''
  filterPeriodEnd.value = ''
  page.value = 1
  fetchStatements()
}

// PDF viewer modal state
const isViewerOpen = ref(false)
const viewerLoading = ref(false)
const viewerUrl = ref('')

const ownerName = computed(() => {
  if (!owner.value) return ''
  if (owner.value.owner_type === 'company' && owner.value.company_name) return owner.value.company_name
  return `${owner.value.first_name ?? ''} ${owner.value.last_name ?? ''}`.trim() || owner.value.email
})

const totalPages = computed(() => Math.max(1, Math.ceil(totalStatements.value / pageSize.value)))
const hasPrevPage = computed(() => page.value > 1)
const hasNextPage = computed(() => page.value < totalPages.value)
const isAgencyView = computed(() => Boolean(route.params.ownerId))

const breadcrumbItems = computed(() => {
  const items: { label: string; path?: string }[] = []
  if (isAgencyView.value && route.params.ownerId) {
    items.push({ label: t('owners.title', 'Property Owners'), path: '/owner-management' })
    items.push({ label: ownerName.value, path: `/owner-management/${route.params.ownerId}` })
  } else {
    items.push({ label: t('features.navigation.dashboard', 'Dashboard'), path: '/owner-dashboard' })
  }
  items.push({ label: t('owner.financial.title', 'Financial Statements') })
  return items
})

// Agency: route param → getOwnerById. Portal: resolve owner id from /owners/me/home (owner_profile.id) so document API uses correct owner.
// Fallback chain: getMyHome → search owners by email → metadata.owner_id → user.id (same as OwnerDashboardPage).
async function resolveOwner(): Promise<Owner | null> {
  const ownerIdParam = route.params.ownerId as string | undefined
  if (ownerIdParam) {
    try {
      const o = await ownerApi.getOwnerById(ownerIdParam)
      owner.value = o
      return o
    } catch {
      return null
    }
  }
  const u = authStore.user
  if (!u?.id) return null
  let oid: string
  try {
    const home = await ownerApi.getMyHome()
    oid = (home?.owner_profile as { id?: string } | undefined)?.id ?? ''
  } catch {
    oid = ''
  }
  // Fallback: search owners list by email to find the real owner record
  if (!oid && u.email) {
    try {
      const { owners } = await ownerApi.getOwners({ search: u.email, page: 1, page_size: 10 })
      const match = owners.find(
        (o: Owner) => (o.email || '').toLowerCase() === u.email!.toLowerCase(),
      )
      if (match) oid = match.id
    } catch {
      // owners list not available
    }
  }
  if (!oid) {
    const meta = u.metadata as { owner_id?: string } | undefined
    oid = meta?.owner_id ?? u.id
  }
  // Prefer full owner from API if we have an id that might be an owner entity
  try {
    const o = await ownerApi.getOwnerById(oid)
    owner.value = o
    return o
  } catch {
    owner.value = {
      id: oid,
      first_name: u.firstName ?? '',
      last_name: u.lastName ?? '',
      email: u.email ?? '',
      owner_type: 'individual',
      status: 'active',
    } as Owner
    return owner.value
  }
}

// Use document API: document_type=statement, related_entity=owner:id (portal and agency) — same source as before.
async function fetchStatements() {
  const o = owner.value
  if (!o?.id) return
  isLoadingStatements.value = true
  try {
    // Use owner-scoped statements endpoint which lists all generated statements
    const res = await ownerApi.listStatements(o.id, {
      page: page.value,
      limit: pageSize.value,
      statement_type: filterStatementType.value || undefined,
      status: filterStatus.value || undefined,
      period_start: filterPeriodStart.value || undefined,
      period_end: filterPeriodEnd.value || undefined,
    })
    const stmts = res.statements ?? []
    statementRows.value = stmts.map((s) => {
      const id = s.id
      // If backend included a document_path with the document id, route to the
      // owner document viewer. Otherwise fall back to the owner statement
      // detail page (agency) which will poll for the PDF, or to the document
      // viewer as a last resort for portal users.
      let viewPath: string | undefined
      const docPath = s.document_path || ''
      const match = docPath.match(/documents\/([^/]+)/)
      if (match && match[1]) {
        viewPath = `/owner-document/${match[1]}`
      } else if (isAgencyView.value && o.id) {
        viewPath = `/owner-management/${o.id}/statements/${id}`
      } else {
        viewPath = `/owner-document/${id}`
      }

      return {
        id,
        number: s.statement_number || (id ? id.slice(0, 8) : '—'),
        title: s.notes || t('owner.financial.statement', 'Statement'),
        date: s.issued_date || s.created_at || '',
        viewUrl: id ? viewPath : undefined,
        downloadUrl: s.document_path || undefined,
      }
    })
    totalStatements.value = res.total ?? 0
  } catch (e) {
    console.error('Failed to fetch statements:', e)
    statementRows.value = []
    totalStatements.value = 0
  } finally {
    isLoadingStatements.value = false
  }
}

function goToPage(p: number) {
  const next = Math.max(1, Math.min(p, totalPages.value))
  if (next === page.value) return
  page.value = next
  fetchStatements()
}

function formatDate(dateStr: string | undefined) {
  if (!dateStr) return '—'
  return new Date(dateStr).toLocaleDateString('en-GB', { day: '2-digit', month: '2-digit', year: 'numeric' })
}

async function viewDocument(row: StatementRow) {
  // Try the owner-scoped PDF endpoint first: this serves the statement PDF
  // directly for the owner and avoids document id mapping issues.
  const o = owner.value
  if (!row.id) return
  try {
    if (o?.id) {
      try {
        viewerLoading.value = true
        const pdfHeaders: Record<string, string> = {}
        const token = (authStore as any).accessToken || (authStore as any).access_token || null
        if (token) pdfHeaders.Authorization = `Bearer ${token}`
        const pdfResp = await fetch(`/api/v1/owners/${o.id}/statements/${row.id}/pdf?inline=true`, {
          credentials: 'include',
          headers: pdfHeaders,
        })
        if (pdfResp.ok) {
          const blob = await pdfResp.blob()
          if (viewerUrl.value) URL.revokeObjectURL(viewerUrl.value)
          viewerUrl.value = URL.createObjectURL(blob)
          isViewerOpen.value = true
          return
        }
        // If endpoint returns 404/403 or similar, fall through to legacy flow.
        console.warn('Owner-statement PDF endpoint returned', pdfResp.status)
      } catch (err) {
        console.warn('Owner-statement PDF endpoint failed, falling back:', err)
      } finally {
        viewerLoading.value = false
      }

      // Fallback: resolve the authoritative document id at click-time to avoid stale or
      // incorrect document_path values in the list. If a document is available
      // for the statement, navigate to the owner document viewer; otherwise
      // fall back to the statement detail page which will poll for the PDF.
      const stmt = await ownerApi.getStatement(o.id, row.id)
      const docPath = stmt?.document_path || ''
      const match = docPath.match(/documents\/([^/]+)/)
      if (match && match[1]) {
        const documentId = match[1]
        try {
          let doc: GeneratedDocument | null = null
          try {
            doc = await documentApi.getDocument(documentId)
          } catch (docErr) {
            console.warn('Failed to fetch document metadata for validation:', docErr)
          }

          if (doc) {
            const isStatementDoc = (doc.document_type || '').toLowerCase() === 'statement'
            const related = String(doc.related_entity || '')
            const matchesOwner = related.includes(o.id)
            const matchesStatement = related.includes(row.id)
            if (!isStatementDoc || (!matchesOwner && !matchesStatement)) {
              toast.error({ key: 'documents.viewer.mismatch', fallback: 'Document does not match statement. Opening statement details.' })
              if (isAgencyView.value && o.id) {
                return router.push({ name: 'owner-statement-detail', params: { ownerId: o.id, statementId: row.id } })
              }
              return router.push(row.viewUrl || `/owner-document/${row.id}`)
            }
          }

          viewerLoading.value = true
          const dlHeaders: Record<string, string> = {}
          const token2 = (authStore as any).accessToken || (authStore as any).access_token || null
          if (token2) dlHeaders.Authorization = `Bearer ${token2}`
          const resp = await fetch(`/api/v1/documents/${documentId}/download`, {
            credentials: 'include',
            headers: dlHeaders,
          })
          if (resp.ok) {
            const blob = await resp.blob()
            if (viewerUrl.value) URL.revokeObjectURL(viewerUrl.value)
            viewerUrl.value = URL.createObjectURL(blob)
            isViewerOpen.value = true
            return
          }
          throw new Error(`Document download failed: ${resp.status}`)
        } catch (err) {
          console.warn('Same-origin download failed, trying presigned URL fallback:', err)
          try {
            const presigned = await documentApi.getDocumentDownloadUrl(match[1])
            if (presigned) {
              window.open(presigned, '_blank', 'noopener,noreferrer')
              return
            }
          } catch (presignErr) {
            console.error('Presigned URL fallback failed:', presignErr)
          }
          toast.error({ key: 'documents.viewer.openFailed', fallback: 'Failed to open document' })
          return
        } finally {
          viewerLoading.value = false
        }
      }

      // No document yet — for agency users open statement detail which will
      // poll for the PDF and surface the statement data.
      if (isAgencyView.value && o.id) {
        return router.push({ name: 'owner-statement-detail', params: { ownerId: o.id, statementId: row.id } })
      }
    }
  } catch (err) {
    console.warn('Failed to resolve statement document id on view:', err)
  }

  // Last-resort: navigate to previously computed viewUrl (may 404 if wrong)
  if (row.viewUrl) router.push(row.viewUrl)
}

function closeViewer() {
  if (viewerUrl.value) {
    URL.revokeObjectURL(viewerUrl.value)
    viewerUrl.value = ''
  }
  isViewerOpen.value = false
}

function downloadViewedPdf() {
  if (!viewerUrl.value) return
  const a = document.createElement('a')
  a.href = viewerUrl.value
  a.download = 'document.pdf'
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
}

function goToGenerateStatement() {
  if (!owner.value) return
  router.push({ path: '/documents/generate/statement', query: { ownerId: owner.value.id } })
}

function goBack() {
  if (isAgencyView.value && route.params.ownerId) {
    router.push(`/owner-management/${route.params.ownerId}`)
  } else {
    router.push('/owner-dashboard')
  }
}

onMounted(async () => {
  isLoading.value = true
  try {
    const o = await resolveOwner()
    if (o) await fetchStatements()
    // When owner portal: do not redirect if owner unresolved; show "no owner" state instead
  } finally {
    isLoading.value = false
  }
})

watch(
  () => route.params.ownerId,
  async () => {
    const o = await resolveOwner()
    if (o) await fetchStatements()
  },
)
</script>

<template>
  <div class="bg-zinc-50 text-foreground">
    <div class="max-w-[1920px] mx-auto space-y-8">
      <!-- Page header: normal design -->
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <Breadcrumb :items="breadcrumbItems" class="!mb-4" />
          <h1 class="text-3xl sm:text-4xl font-bold text-foreground">{{ t('owner.financial.title', 'Financial Statements') }}</h1>
          <p class="text-sm text-muted-foreground mt-1">{{ t('owner.financial.subtitle', 'Statement documents for this owner. Managed by your agency.') }}</p>
        </div>
        <div class="flex items-center gap-3">
          <button
            v-if="owner"
            type="button"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
            @click="goBack"
          >
            <ArrowLeft class="w-4 h-4" />
            {{ isAgencyView ? t('owner.financial.backToOwner', 'Back to owner') + ' ' + ownerName : t('common.backToDashboard', 'Back to Dashboard') }}
          </button>
          <button
            v-else
            type="button"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
            @click="router.push({ name: 'owner-dashboard' })"
          >
            <LayoutDashboard class="w-4 h-4" />
            {{ t('common.backToDashboard', 'Back to Dashboard') }}
          </button>
          <a
            v-if="isAgencyView && owner"
            href="#"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
            @click.prevent="goToGenerateStatement"
          >
            <Plus class="w-4 h-4" />
            {{ t('owner.financial.generateStatement', 'Generate statement') }}
          </a>
        </div>
      </div>

      <div v-if="isLoading" class="flex items-center justify-center min-h-[40vh]">
        <div class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary" />
      </div>

      <template v-else>
        <div v-if="!owner" class="bg-card border border-slate-100 rounded-3xl shadow-sm p-10 text-center max-w-xl mx-auto">
          <FileText class="w-16 h-16 text-slate-300 mx-auto mb-4" />
          <p class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">{{ t('owner.financial.noAccess', 'Statements not available') }}</p>
          <h3 class="text-xl font-bold text-foreground mb-2">{{ t('owner.financial.noAccess', 'Statements not available') }}</h3>
          <p class="text-sm text-muted-foreground mb-6">
            {{ t('owner.financial.noAccessHint', 'Your account may not be linked to an owner profile. Contact your agency for access.') }}
          </p>
          <button
            type="button"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
            @click="router.push({ name: 'owner-dashboard' })"
          >
            {{ t('common.backToDashboard', 'Back to Dashboard') }}
          </button>
        </div>

        <template v-else>
          <div class="bg-card border border-slate-100 rounded-3xl shadow-sm overflow-hidden">
            <div class="px-8 py-6 border-b border-slate-100 flex items-center gap-3">
              <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
              <div class="w-10 h-10 rounded-2xl bg-slate-50 border border-slate-100 flex items-center justify-center text-slate-600">
                <FileText class="w-5 h-5" />
              </div>
              <h2 class="text-xl font-extrabold tracking-tight text-foreground">
                {{ t('owner.financial.statements', 'Statements') }}
              </h2>
            </div>

            <div class="p-8">
              <!-- Filters -->
              <div class="flex flex-wrap items-end gap-3 mb-6">
                <div class="flex items-center gap-2">
                  <label class="text-xs text-muted-foreground mr-2">{{ t('owner.financial.filter.type', 'Type') }}</label>
                  <select v-model="filterStatementType" class="px-3 py-1 rounded border bg-card text-sm">
                    <option value="">{{ t('common.all', 'All') }}</option>
                    <option value="monthly">{{ t('statements.types.monthly', 'Monthly') }}</option>
                    <option value="quarterly">{{ t('statements.types.quarterly', 'Quarterly') }}</option>
                    <option value="annual">{{ t('statements.types.annual', 'Annual') }}</option>
                  </select>
                </div>

                <div class="flex items-center gap-2">
                  <label class="text-xs text-muted-foreground mr-2">{{ t('owner.financial.filter.status', 'Status') }}</label>
                  <select v-model="filterStatus" class="px-3 py-1 rounded border bg-card text-sm">
                    <option value="">{{ t('common.all', 'All') }}</option>
                    <option value="draft">{{ t('statements.status.draft', 'Draft') }}</option>
                    <option value="issued">{{ t('statements.status.issued', 'Issued') }}</option>
                    <option value="sent">{{ t('statements.status.sent', 'Sent') }}</option>
                    <option value="paid">{{ t('statements.status.paid', 'Paid') }}</option>
                  </select>
                </div>

                <div class="flex items-center gap-2">
                  <label class="text-xs text-muted-foreground mr-2">{{ t('owner.financial.filter.start', 'From') }}</label>
                  <DatePicker v-model="filterPeriodStart" :placeholder="t('owner.financial.filter.start', 'From')" />
                </div>

                <div class="flex items-center gap-2">
                  <label class="text-xs text-muted-foreground mr-2">{{ t('owner.financial.filter.end', 'To') }}</label>
                  <DatePicker v-model="filterPeriodEnd" :placeholder="t('owner.financial.filter.end', 'To')" />
                </div>

                <div class="ml-auto flex items-center gap-2">
                  <button @click="applyFilters" class="px-3 py-1.5 rounded bg-primary text-white text-sm">{{ t('common.apply', 'Apply') }}</button>
                  <button @click="clearFilters" class="px-3 py-1.5 rounded border bg-card text-sm">{{ t('common.clear', 'Clear') }}</button>
                </div>
              </div>
              <div v-if="isLoadingStatements" class="flex justify-center py-12">
                <div class="animate-spin rounded-full h-10 w-10 border-4 border-border border-t-primary" />
              </div>

              <div v-else-if="statementRows.length === 0" class="text-center py-12 rounded-xl border border-dashed border-slate-200">
                <FileText class="w-12 h-12 text-slate-300 mx-auto mb-4" />
                <p class="text-muted-foreground mb-4">{{ t('owner.financial.noStatements', 'No statement documents yet.') }}</p>
                <button
                  v-if="isAgencyView"
                  type="button"
                  class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
                  @click="goToGenerateStatement"
                >
                  <Plus class="w-4 h-4" />
                  {{ t('owner.financial.generateStatement', 'Generate statement') }}
                </button>
              </div>

              <template v-else>
                <div class="border border-slate-100 rounded-xl overflow-hidden">
                  <table class="w-full text-sm">
                    <thead class="bg-slate-50/50 border-b border-slate-100">
                      <tr>
                        <th class="text-left py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('owner.financial.documentNumber', 'Document') }}</th>
                        <th class="text-left py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('owner.financial.columnTitle', 'Title') }}</th>
                        <th class="text-left py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('owner.financial.date', 'Date') }}</th>
                        <th class="text-right py-3 px-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('common.actions', 'Actions') }}</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr
                        v-for="row in statementRows"
                        :key="row.id"
                        class="border-b border-slate-100 last:border-0 hover:bg-slate-50/50 transition-colors"
                      >
                        <td class="py-4 px-4 font-medium text-foreground">{{ row.number }}</td>
                        <td class="py-4 px-4 text-muted-foreground">{{ row.title }}</td>
                        <td class="py-4 px-4 text-muted-foreground">{{ formatDate(row.date) }}</td>
                        <td class="py-4 px-4 text-right">
                          <div class="flex items-center justify-end gap-2">
                            <button
                              v-if="row.viewUrl"
                              type="button"
                              class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg border border-border bg-card hover:bg-muted/50 text-foreground"
                              @click="viewDocument(row)"
                            >
                              <Eye class="w-3.5 h-3.5" />
                              {{ t('common.view', 'View') }}
                            </button>
                            <a
                              v-if="row.downloadUrl"
                              :href="row.downloadUrl"
                              target="_blank"
                              rel="noopener noreferrer"
                              class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg border border-border bg-card hover:bg-muted/50 text-foreground"
                            >
                              <Download class="w-3.5 h-3.5" />
                              {{ t('common.download', 'Download') }}
                            </a>
                          </div>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- PDF Viewer Modal -->
                <div
                  v-if="isViewerOpen"
                  class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4"
                  @keydown.esc="closeViewer"
                >
                  <div class="w-full max-w-4xl h-[80vh] bg-white rounded-lg overflow-hidden shadow-lg">
                    <div class="flex items-center justify-between p-3 border-b">
                      <div class="text-sm font-medium">{{ t('documents.viewer.title', 'Document Preview') }}</div>
                      <div class="flex items-center gap-2">
                        <button
                          type="button"
                          class="inline-flex items-center gap-2 px-3 py-1.5 text-xs font-medium rounded bg-card border"
                          @click="downloadViewedPdf"
                        >
                          <Download class="w-4 h-4" />
                          {{ t('documents.viewer.download', 'Download') }}
                        </button>
                        <button
                          type="button"
                          class="inline-flex items-center gap-2 px-3 py-1.5 text-xs font-medium rounded bg-card border"
                          @click="closeViewer"
                        >
                          {{ t('common.close', 'Close') }}
                        </button>
                      </div>
                    </div>
                    <div class="h-full">
                      <iframe v-if="viewerUrl" :src="viewerUrl" class="w-full h-full" frameborder="0"></iframe>
                      <div v-else class="flex items-center justify-center h-full">
                        <div class="text-muted-foreground">{{ t('documents.viewer.loading', 'Loading…') }}</div>
                      </div>
                    </div>
                  </div>
                </div>

                <div
                  v-if="totalPages > 1"
                  class="mt-6 flex items-center justify-between border-t border-slate-100 pt-4"
                >
                  <p class="text-sm text-muted-foreground">
                    {{ t('owner.financial.showing', 'Showing') }}
                    {{ (page - 1) * pageSize + 1 }}-{{ Math.min(page * pageSize, totalStatements) }}
                    {{ t('owner.financial.of', 'of') }} {{ totalStatements }}
                  </p>
                  <div class="flex items-center gap-2">
                    <button
                      type="button"
                      :disabled="!hasPrevPage"
                      class="inline-flex items-center gap-1 px-3 py-2 text-sm font-medium rounded-lg border border-border bg-card hover:bg-muted/50 disabled:opacity-50 disabled:pointer-events-none text-foreground"
                      @click="goToPage(page - 1)"
                    >
                      <ChevronLeft class="w-4 h-4" />
                      {{ t('common.previous', 'Previous') }}
                    </button>
                    <span class="text-sm text-muted-foreground px-2">
                      {{ t('owner.financial.page', 'Page') }} {{ page }} {{ t('owner.financial.ofPage', 'of') }} {{ totalPages }}
                    </span>
                    <button
                      type="button"
                      :disabled="!hasNextPage"
                      class="inline-flex items-center gap-1 px-3 py-2 text-sm font-medium rounded-lg border border-border bg-card hover:bg-muted/50 disabled:opacity-50 disabled:pointer-events-none text-foreground"
                      @click="goToPage(page + 1)"
                    >
                      {{ t('common.next', 'Next') }}
                      <ChevronRight class="w-4 h-4" />
                    </button>
                  </div>
                </div>
              </template>
            </div>
          </div>
        </template>
      </template>
    </div>
  </div>
</template>
