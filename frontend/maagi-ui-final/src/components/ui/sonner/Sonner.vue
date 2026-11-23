<script lang="ts" setup>
import { Toaster as Sonner } from 'vue-sonner'
</script>

<template>
  <Sonner
    position="bottom-right"
    :duration="3000"
    :gap="8"
    :visible-toasts="4"
    :rich-colors="true"
    :close-button="true"
    :offset="16"
    :style="{
      '--normal-bg': 'white',
      '--normal-text': '#1e293b',
      '--normal-border': '#e2e8f0',
      '--success-bg': '#f0fdf4',
      '--success-text': '#166534',
      '--success-border': '#bbf7d0',
      '--error-bg': '#fef2f2',
      '--error-text': '#991b1b',
      '--error-border': '#fecaca',
      '--warning-bg': '#fffbeb',
      '--warning-text': '#92400e',
      '--warning-border': '#fde68a',
      '--info-bg': '#eff6ff',
      '--info-text': '#1e40af',
      '--info-border': '#bfdbfe',
      '--width': '380px',
    }"
  />
</template>

<style>
/* Sonner overrides for premium feel */
[data-sonner-toaster] {
  font-family: 'Geist', var(--font-sans), system-ui, -apple-system, sans-serif !important;
}
[data-sonner-toast] {
  border-radius: 12px !important;
  box-shadow: 0 4px 20px -2px rgba(0, 0, 0, 0.08), 0 2px 8px -2px rgba(0, 0, 0, 0.04) !important;
  padding: 14px 16px !important;
  font-size: 13px !important;
  line-height: 1.5 !important;
}
[data-sonner-toast] [data-title] {
  font-weight: 600 !important;
  font-size: 13px !important;
}
[data-sonner-toast] [data-description] {
  font-size: 12.5px !important;
  opacity: 0.8;
}
[data-sonner-toast] [data-close-button] {
  top: 6px !important;
  right: 6px !important;
  border: none !important;
  background: transparent !important;
  opacity: 0.35;
  transition: opacity 0.15s ease;
}
[data-sonner-toast] [data-close-button]:hover {
  opacity: 0.8;
}
/* Dark mode */
.dark [data-sonner-toast] {
  --normal-bg: #18181b !important;
  --normal-text: #e4e4e7 !important;
  --normal-border: #3f3f46 !important;
  box-shadow: 0 4px 20px -2px rgba(0, 0, 0, 0.3), 0 2px 8px -2px rgba(0, 0, 0, 0.2) !important;
}
</style>
