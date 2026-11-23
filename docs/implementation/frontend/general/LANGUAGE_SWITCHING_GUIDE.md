# 🌍 How to View the French Version of MAAGI

## 📱 **Current Methods to Switch Language**

### **Method 1: Using the Language Switcher in the App** ✅
1. **Open the app**: Navigate to `http://localhost:5174`
2. **Login to the app**: Use demo credentials `demo@maagi.com / demo123`
3. **Look for the language switcher** in the top navigation bar (AppHeader)
   - You'll see a flag icon (🇺🇸 for English or 🇫🇷 for French)
   - Click on it to open the dropdown
   - Select **"Français 🇫🇷"** to switch to French

### **Method 2: Browser Developer Tools** 🛠️
1. Open Chrome/Firefox Developer Tools (F12)
2. Go to the **Application** tab (Chrome) or **Storage** tab (Firefox)
3. Find **Local Storage** → `http://localhost:5174`
4. Add or modify the key:
   - Key: `locale`
   - Value: `fr`
5. Refresh the page

### **Method 3: JavaScript Console** 💻
1. Open Developer Console (F12)
2. Run this command:
```javascript
localStorage.setItem('locale', 'fr');
location.reload();
```

### **Method 4: Direct URL with Language Persistence**
Since the language preference is stored in localStorage, once you set it to French, it will persist across sessions until changed.

## 🔍 **Where the Language Switcher Appears**

The language switcher is located in:
- **Main App Header** (after login) - Top right corner near user menu
- Shows current language flag and name
- Dropdown with both English and French options

## ⚠️ **Current Issues**

### **Views with Working i18n (Will Show French):**
- ✅ Registration form (`/register`)
- ✅ Dashboard (partially)
- ✅ Property management views
- ✅ Property tax views
- ✅ Main navigation menu

### **Views WITHOUT i18n (Will Show English):**
- ❌ **Login page** (`/login`) - Currently hardcoded English
- ❌ **New signup flows** (`/signup/*`) - All hardcoded English
- ❌ **User management** (`/users/*`) - No translations
- ❌ **Role management** (`/roles/*`) - No translations
- ❌ **Settings** (`/settings`) - No translations

## 🧪 **Testing the French Version**

### **Quick Test Steps:**
1. Set language to French using any method above
2. Navigate to `/register` - Should show French text
3. Check these translated elements:
   - "S'inscrire" instead of "Sign Up"
   - "Prénom" instead of "First Name"
   - "Nom" instead of "Last Name"
   - "Créez votre compte" instead of "Create your account"

### **Testing Property Views:**
After login, navigate to Properties section:
- "Propriétés" instead of "Properties"
- "Créer une propriété" instead of "Create Property"
- "Chambres" instead of "Bedrooms"
- "Salles de bain" instead of "Bathrooms"

## 📊 **Coverage Report**

### **Fully Translated Modules:**
- Property management (90% coverage)
- Property tax management (95% coverage)
- Form validations
- Common UI elements

### **Partially Translated:**
- Dashboard (60% coverage)
- Navigation menu (80% coverage)
- User profile (50% coverage)

### **Not Translated:**
- Login page (0% coverage)
- User management (0% coverage)
- New signup flows (0% coverage)
- Settings (0% coverage)
- Reports (0% coverage)

## 🚀 **Development Tips**

### **To Add i18n to a Component:**
```vue
<script setup lang="ts">
import { useI18n } from 'vue-i18n'
const { t } = useI18n()
</script>

<template>
  <h1>{{ t('module.title') }}</h1>
</template>
```

### **To Test Both Languages Quickly:**
Create this bookmarklet:
```javascript
javascript:(function(){
  const current = localStorage.getItem('locale');
  const next = current === 'fr' ? 'en' : 'fr';
  localStorage.setItem('locale', next);
  location.reload();
})();
```

## 📝 **Translation Files Location**
- **English**: `/src/locales/en.json`
- **French**: `/src/locales/fr.json`
- **i18n Config**: `/src/plugins/i18n.ts`
- **Language Switcher**: `/src/shared/components/LanguageSwitcher.vue`

## 🎯 **Priority Fix List**

To make the app fully bilingual, these components need i18n urgently:

1. **SimpleLoginView.vue** - Main login page
2. **SignupLandingView.vue** - Signup selection
3. **UserListView.vue** - User management
4. **UserCreateView.vue** - User creation form
5. **SettingsView.vue** - Settings page

---

## 💡 **Quick Language Toggle Script**

Save this as a browser bookmark for quick language switching:
```
Name: Toggle MAAGI Language
URL: javascript:(function(){const c=localStorage.getItem('locale');localStorage.setItem('locale',c==='fr'?'en':'fr');location.reload()})();
```

Click the bookmark anytime to instantly switch between English and French!