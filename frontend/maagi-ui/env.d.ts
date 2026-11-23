/// <reference types="vite/client" />

declare module '@intlify/unplugin-vue-i18n/messages' {
  import { DefineLocaleMessage } from 'vue-i18n'
  
  const messages: Record<string, DefineLocaleMessage>
  export default messages
}
