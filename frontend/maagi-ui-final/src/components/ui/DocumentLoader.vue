<script setup lang="ts">
import { Loader2 } from 'lucide-vue-next'

interface Props {
  message?: string
  showProgress?: boolean
}

withDefaults(defineProps<Props>(), {
  message: 'Loading your document experience...',
  showProgress: false,
})
</script>

<template>
  <div class="document-loader">
    <div class="loader-content">
      <div class="spinner-container">
        <Loader2 class="spinner" />
      </div>
      <p class="message">{{ message }}</p>
      <div v-if="showProgress" class="progress-bar">
        <div class="progress-fill"></div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.document-loader {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 400px;
  width: 100%;
  padding: 60px 20px;
}

.loader-content {
  text-align: center;
  max-width: 400px;
}

.spinner-container {
  display: flex;
  justify-content: center;
  margin-bottom: 24px;
}

.spinner {
  width: 48px;
  height: 48px;
  color: hsl(var(--primary));
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

.message {
  font-size: 16px;
  font-weight: 500;
  color: hsl(var(--foreground));
  margin-bottom: 16px;
  animation: fadeIn 0.5s ease-in;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(-10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.progress-bar {
  width: 100%;
  height: 4px;
  background: hsl(var(--muted));
  border-radius: 2px;
  overflow: hidden;
  margin-top: 16px;
}

.progress-fill {
  height: 100%;
  background: hsl(var(--primary));
  border-radius: 2px;
  animation: progress 2s ease-in-out infinite;
}

@keyframes progress {
  0% {
    width: 0%;
    transform: translateX(0);
  }
  50% {
    width: 70%;
    transform: translateX(0);
  }
  100% {
    width: 100%;
    transform: translateX(100%);
  }
}
</style>
