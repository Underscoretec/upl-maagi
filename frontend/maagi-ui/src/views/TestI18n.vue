<template>
  <div class="p-8 bg-white text-gray-900">
    <h1 class="text-2xl font-bold mb-4 text-gray-900">i18n Translation Test</h1>
    
    <div class="mb-6">
      <h2 class="text-xl font-semibold mb-2 text-gray-800">Current Locale: {{ locale }}</h2>
      <button @click="toggleLocale" class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-600">
        Toggle Locale
      </button>
    </div>

    <div class="mb-6">
      <h2 class="text-xl font-semibold mb-2 text-gray-800">Direct Translation Tests:</h2>
      <ul class="space-y-2 text-gray-700">
        <li>
          <code class="bg-gray-200 px-1 py-0.5 rounded text-sm">$t('navigation.quickActions')</code> = 
          <span class="font-bold text-blue-600">{{ $t('navigation.quickActions') }}</span>
        </li>
        <li>
          <code class="bg-gray-200 px-1 py-0.5 rounded text-sm">$t('navigation.myHomeDashboard')</code> = 
          <span class="font-bold text-blue-600">{{ $t('navigation.myHomeDashboard') }}</span>
        </li>
        <li>
          <code class="bg-gray-200 px-1 py-0.5 rounded text-sm">$t('navigation.payRent')</code> = 
          <span class="font-bold text-blue-600">{{ $t('navigation.payRent') }}</span>
        </li>
        <li>
          <code class="bg-gray-200 px-1 py-0.5 rounded text-sm">$t('navigation.submitMaintenance')</code> = 
          <span class="font-bold text-blue-600">{{ $t('navigation.submitMaintenance') }}</span>
        </li>
        <li>
          <code class="bg-gray-200 px-1 py-0.5 rounded text-sm">$t('NAVIGATION.QUICKACTIONS')</code> = 
          <span class="font-bold text-blue-600">{{ $t('NAVIGATION.QUICKACTIONS') }}</span>
        </li>
      </ul>
    </div>

    <div class="mb-6">
      <h2 class="text-xl font-semibold mb-2 text-gray-800">i18n Instance Info:</h2>
      <pre class="bg-gray-100 p-4 rounded text-gray-700 overflow-x-auto">{{ i18nInfo }}</pre>
    </div>

    <div class="mb-6">
      <h2 class="text-xl font-semibold mb-2 text-gray-800">Available Messages:</h2>
      <details class="text-gray-700">
        <summary class="cursor-pointer hover:text-blue-600">Click to expand messages</summary>
        <pre class="bg-gray-100 p-4 rounded mt-2 text-xs text-gray-700 overflow-x-auto">{{ messagesInfo }}</pre>
      </details>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { t, locale, messages, availableLocales } = useI18n()

const toggleLocale = () => {
  locale.value = locale.value === 'en' ? 'fr' : 'en'
}

const i18nInfo = computed(() => {
  return JSON.stringify({
    locale: locale.value,
    availableLocales: availableLocales,
    hasMessages: Object.keys(messages.value).length > 0,
    messageLocales: Object.keys(messages.value)
  }, null, 2)
})

const messagesInfo = computed(() => {
  const info: any = {}
  for (const loc of Object.keys(messages.value)) {
    const msgs = messages.value[loc]
    info[loc] = {
      hasNavigation: 'navigation' in msgs,
      hasNAVIGATION: 'NAVIGATION' in msgs,
      navigationKeys: msgs.navigation ? Object.keys(msgs.navigation).slice(0, 10) : [],
      NAVIGATIONKeys: msgs.NAVIGATION ? Object.keys(msgs.NAVIGATION) : []
    }
  }
  return JSON.stringify(info, null, 2)
})
</script>