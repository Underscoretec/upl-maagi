<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { AlertTriangle, Building, Users, ChevronRight } from 'lucide-vue-next'
import { propertyApi } from '@/services/propertyApi'
import { ownerApi } from '@/services/ownerApi'

const { t } = useTranslation()
const router = useRouter()

const draftPropertiesCount = ref(0)
const pendingOwnersCount = ref(0)
const isLoading = ref(true)

onMounted(async () => {
  await fetchCounts()
})

const fetchCounts = async () => {
  isLoading.value = true
  try {
    // Use the same filters as DraftApprovalsPage
    // Properties: filter by property_status 'inactive' or 'under_construction'
    // We'll check both and combine the counts
    const [draftResponse, underConstructionResponse, ownersResponse] = await Promise.all([
      propertyApi.getProperties({ status: 'inactive', page_size: 1 }).catch(() => ({
        success: true,
        data: { properties: [], total: 0, page: 1, page_size: 1 },
      })),
      propertyApi.getProperties({ status: 'under_construction', page_size: 1 }).catch(() => ({
        success: true,
        data: { properties: [], total: 0, page: 1, page_size: 1 },
      })),
      ownerApi.getOwners({ page_size: 100 }).catch(() => ({
        owners: [],
        total: 0,
      })),
    ])

    // Combine draft and under_construction counts
    const draftCount = draftResponse.data?.total || 0
    const underConstructionCount = underConstructionResponse.data?.total || 0
    draftPropertiesCount.value = draftCount + underConstructionCount

    // Filter owners by verification_status: 'pending' on the client side
    // since ownerApi doesn't support verification_status filter yet
    const allOwners = ownersResponse.owners || []
    const pendingOwners = allOwners.filter((owner: any) => owner.verification_status === 'pending')
    pendingOwnersCount.value = pendingOwners.length
  } catch (error) {
    console.error('Failed to fetch draft counts:', error)
    draftPropertiesCount.value = 0
    pendingOwnersCount.value = 0
  } finally {
    isLoading.value = false
  }
}

const totalPending = () => draftPropertiesCount.value + pendingOwnersCount.value

const goToDraftApprovals = () => {
  router.push('/draft-approvals')
}
</script>

<template>
  <div
    v-if="totalPending() > 0"
    class="bg-white rounded-[12px] p-6 h-[320px] flex flex-col border border-[#F1F5F9] shadow-[0_1px_2px_0_rgba(0,0,0,0.05),0_4px_6px_-1px_rgba(0,0,0,0.02)] hover:shadow-[0_1px_2px_0_rgba(0,0,0,0.05),0_4px_6px_-1px_rgba(0,0,0,0.08)] transition-all duration-200 cursor-pointer"
    @click="goToDraftApprovals"
  >
    <div class="flex items-start justify-between mb-6">
      <div class="flex items-center gap-3">
        <div class="p-2 bg-[#F8FAFC] rounded-lg">
          <AlertTriangle class="w-5 h-5 text-[#475569] stroke-[1.5]" />
        </div>
        <div>
          <h3 class="text-base font-semibold text-[#0F172A]">
            {{ t('admin.draftApprovals.widget.title') }}
          </h3>
          <p class="text-sm text-[#475569] mt-0.5">
            {{ t('admin.draftApprovals.widget.description') }}
          </p>
        </div>
      </div>
      <ChevronRight class="w-5 h-5 text-[#475569]" />
    </div>

    <div class="flex items-center gap-8 mb-6 flex-1">
      <div class="flex-1">
        <div class="flex items-center gap-2 mb-2">
          <Building class="w-4 h-4 text-[#475569] stroke-[1.5]" />
          <span class="text-xs font-medium text-[#64748B]">
            {{ t('admin.draftApprovals.widget.properties') }}
          </span>
        </div>
        <p class="text-[28px] font-bold text-[#0F172A] leading-none">{{ draftPropertiesCount }}</p>
      </div>

      <div class="w-px h-12 bg-[#E2E8F0]"></div>

      <div class="flex-1">
        <div class="flex items-center gap-2 mb-2">
          <Users class="w-4 h-4 text-[#475569] stroke-[1.5]" />
          <span class="text-xs font-medium text-[#64748B]">
            {{ t('admin.draftApprovals.widget.owners') }}
          </span>
        </div>
        <p class="text-[28px] font-bold text-[#0F172A] leading-none">{{ pendingOwnersCount }}</p>
      </div>
    </div>

    <button
      class="w-full flex items-center justify-center gap-2 px-4 h-11 bg-primary text-white font-semibold text-sm rounded-[12px] hover:bg-primary-700 transition-colors duration-200"
    >
      <span>{{ t('admin.draftApprovals.widget.reviewButton') }}</span>
      <ChevronRight class="w-4 h-4" />
    </button>
  </div>
</template>

