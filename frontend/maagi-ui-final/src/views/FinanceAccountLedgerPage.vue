<script setup lang="ts">
import AccountsListView from '@/views/AccountsListView.vue'
</script>

<template>
  <!-- Default Agency tab so we load GET /accounts/agency/ledger, not only renter list + /renters/stats -->
  <AccountsListView default-tab="agency" />
</template>
