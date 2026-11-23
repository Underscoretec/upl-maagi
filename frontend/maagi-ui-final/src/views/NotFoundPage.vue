<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { Home, ArrowLeft, Search } from 'lucide-vue-next'

const router = useRouter()
const { t } = useTranslation()

const goHome = () => {
  router.push('/')
}

const goBack = () => {
  router.back()
}
</script>

<template>
  <div class="min-h-screen bg-background flex items-center justify-center px-4">
    <div class="max-w-2xl w-full text-center">
      <!-- 404 Illustration -->
      <div class="mb-8">
        <div class="relative inline-block">
          <h1 class="text-[150px] md:text-[200px] font-bold text-primary/20 leading-none">404</h1>
          <div class="absolute inset-0 flex items-center justify-center">
            <Search class="w-20 h-20 md:w-24 md:h-24 text-primary animate-pulse" />
          </div>
        </div>
      </div>

      <!-- Message -->
      <div class="mb-8">
        <h2 class="text-3xl md:text-4xl font-bold text-foreground mb-4">{{ t('pages.notFound.title', 'Page Not Found') }}</h2>
        <p class="text-lg text-muted-foreground mb-2">
          {{ t('pages.notFound.message', "Oops! The page you're looking for doesn't exist.") }}
        </p>
        <p class="text-muted-foreground">
          {{ t('pages.notFound.hint', 'It might have been moved, deleted, or you may have typed the URL incorrectly.') }}
        </p>
      </div>

      <!-- Action Buttons -->
      <div class="flex flex-col sm:flex-row items-center justify-center gap-4 mb-8">
        <button
          @click="goBack"
          class="inline-flex items-center gap-2 px-6 py-3 text-sm font-medium text-foreground bg-muted hover:bg-muted/80 rounded-lg transition-colors"
        >
          <ArrowLeft class="w-4 h-4" />
          {{ t('pages.notFound.goBack', 'Go Back') }}
        </button>
        <button
          @click="goHome"
          class="inline-flex items-center gap-2 px-6 py-3 text-sm font-medium text-primary-foreground bg-primary hover:bg-primary/90 rounded-lg transition-colors shadow-sm"
        >
          <Home class="w-4 h-4" />
          {{ t('pages.notFound.backToHome', 'Back to Home') }}
        </button>
      </div>

      <!-- Quick Links -->
      <div class="border-t border-border pt-6">
        <p class="text-sm font-medium text-foreground mb-3">
          {{ t('pages.notFound.quickLinks', 'Quick Links:') }}
        </p>
        <div class="flex flex-wrap justify-center gap-3">
          <router-link
            :to="{ name: 'properties' }"
            class="text-sm text-primary hover:text-primary/80 hover:underline"
          >
            {{ t('features.navigation.properties', 'Properties') }}
          </router-link>
          <span class="text-muted-foreground">•</span>
          <router-link
            :to="{ name: 'maintenance-requests' }"
            class="text-sm text-primary hover:text-primary/80 hover:underline"
          >
            {{ t('features.navigation.maintenance', 'Maintenance') }}
          </router-link>
          <span class="text-muted-foreground">•</span>
          <router-link
            :to="{ name: 'property-owners' }"
            class="text-sm text-primary hover:text-primary/80 hover:underline"
          >
            {{ t('features.navigation.propertyOwners', 'Property Owners') }}
          </router-link>
          <span class="text-muted-foreground">•</span>
          <router-link
            :to="{ name: 'renter-management' }"
            class="text-sm text-primary hover:text-primary/80 hover:underline"
          >
            {{ t('features.navigation.renterManagement', 'Renters') }}
          </router-link>
          <span class="text-muted-foreground">•</span>
          <router-link
            :to="{ name: 'invoices' }"
            class="text-sm text-primary hover:text-primary/80 hover:underline"
          >
            {{ t('features.navigation.invoices', 'Invoices') }}
          </router-link>
          <span class="text-muted-foreground">•</span>
          <router-link
            :to="{ name: 'lease-management' }"
            class="text-sm text-primary hover:text-primary/80 hover:underline"
          >
            {{ t('features.navigation.leases', 'Leases') }}
          </router-link>
        </div>
      </div>

      <!-- Help Text -->
      <div class="mt-8 pt-6 border-t border-border">
        <p class="text-sm text-muted-foreground">
          {{ t('pages.notFound.helpText', 'If you believe this is an error, please contact support or check the URL.') }}
        </p>
      </div>
    </div>
  </div>
</template>
