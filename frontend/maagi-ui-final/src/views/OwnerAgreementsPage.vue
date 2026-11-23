<script setup lang="ts">
import PageTitle from '@/components/ui/PageTitle.vue'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
</script>

<template>
  <div class="">
    <div class="max-w-[1920px] mx-auto">
      <Breadcrumb :items="[{ label: 'Owner agreements' }]" />
      <PageTitle
        :title="$t('owners.agreements.title')"
        :subtitle="$t('owners.agreements.subtitle')"
      />
      <p class="mt-4 text-zinc-500">
        Agreement management will be available here when the backend endpoint is enabled. The backend has the implementation in <code class="text-xs bg-zinc-100 px-1.5 py-0.5 rounded">internal/modules/owner/presentation/routes/agreement_routes.go</code> but <code class="text-xs bg-zinc-100 px-1.5 py-0.5 rounded">SetupAgreementRoutes</code> is not yet called from the bootstrap.
      </p>
    </div>
  </div>
</template>
