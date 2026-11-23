<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'

const props = defineProps<{
  html: string
}>()

const container = ref<HTMLElement | null>(null)
let shadowRoot: ShadowRoot | null = null

const updateShadowContent = () => {
  if (!container.value) return

  if (!shadowRoot) {
    shadowRoot = container.value.attachShadow({ mode: 'open' })
  }

  // Inject basic reset styles to ensure consistent rendering
  // You might want to add more base styles here if needed
  const baseStyles = `
    <style>
      :host {
        display: block;
        width: 100%;
        height: 100%;
        overflow: auto;
      }
      /* Reset basic styles */
      body {
        margin: 0;
        padding: 20px 24px;
        font-family: sans-serif;
        width: 100%;
        max-width: 100%;
        overflow-x: auto;
        word-wrap: break-word;
      }
      * {
        box-sizing: border-box;
      }
      /* Ensure tables wrap properly */
      table {
        width: 100%;
        max-width: 100%;
        table-layout: auto;
        border-collapse: collapse;
        word-wrap: break-word;
      }
      /* Ensure text wraps */
      p, div, span, td, th {
        word-wrap: break-word;
        overflow-wrap: break-word;
        max-width: 100%;
      }
      /* Prevent horizontal overflow */
      img {
        max-width: 100%;
        height: auto;
      }
    </style>
  `

  shadowRoot.innerHTML = baseStyles + props.html
}

watch(() => props.html, updateShadowContent)

onMounted(() => {
  updateShadowContent()
})
</script>

<template>
  <div ref="container" class="shadow-preview-container"></div>
</template>

<style scoped>
.shadow-preview-container {
  width: 100%;
  height: 100%;
  max-width: 100%;
  overflow: auto;
  /* Ensure content wraps within container */
}
</style>
