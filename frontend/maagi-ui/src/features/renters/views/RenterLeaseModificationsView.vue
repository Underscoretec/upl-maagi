<template>
  <div class="p-6">
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('renter.lifecycle.leaseModifications') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('renter.lifecycle.leaseModificationsDescription') }}
      </p>
    </div>

    <div class="card p-6">
      <div class="text-center py-12">
        <PencilSquareIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('common.comingSoon') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('renter.lifecycle.leaseModificationsComingSoon') }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { PencilSquareIcon } from '@heroicons/vue/24/outline'
</script>