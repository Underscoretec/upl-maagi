<!--
  LeasingWorkspaceView — the consolidated Leasing work area shell.

  A thin nested-route outlet. Each leasing screen (Renters / Leases / Calendar)
  supplies its own header (title + KPIs + Export / New Lease) and renders the
  shared <LeasingTabs> sub-nav directly above its list, per the consolidation
  proposal. Prospects stays independent (its own sidebar item, not a tab).
-->
<template>
  <router-view />
</template>

<script setup lang="ts">
// No shell chrome: the tab strip lives in <LeasingTabs>, rendered by each child
// view below its title + KPIs so the layout reads title → KPIs → tabs → table.
</script>
