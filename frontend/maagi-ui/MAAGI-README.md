# MAAGI UI - Vue.js Frontend Application

## 🎯 Project Overview

Modern Vue.js 3 frontend application for MAAGI Real Estate Management System, built with TypeScript, Tailwind CSS, and inspired by TailAdmin design patterns.

## ✨ Features

### 🌍 Internationalization (I18N)
- ✅ English and French language support
- ✅ Dynamic language switching
- ✅ Type-safe translations with Vue I18n

### 🎨 UI/UX Design
- ✅ TailAdmin-inspired responsive design
- ✅ Tailwind CSS with custom color palette
- ✅ Mobile-first responsive layout
- ✅ Professional admin dashboard design

### 🔐 Authentication System
- ✅ JWT-based authentication
- ✅ Pinia state management
- ✅ Role-based access control
- ✅ Protected routes and permissions

### 🧪 Testing Framework
- ✅ Playwright E2E testing setup
- ✅ Cross-browser testing support
- ✅ Mobile viewport testing
- ✅ Test automation ready

## 🏗️ Architecture

### Project Structure
```
src/
├── features/              # Feature-based modules
│   ├── auth/             # Authentication features
│   ├── properties/       # Property management
│   ├── users/           # User management
│   └── dashboard/       # Dashboard features
├── shared/              # Shared components and utilities
│   ├── components/      # Reusable UI components
│   ├── composables/     # Vue composables
│   ├── services/        # API services
│   ├── types/          # TypeScript types
│   └── utils/          # Utility functions
├── layouts/            # Page layouts
├── locales/           # I18N translation files
├── plugins/           # Vue plugins configuration
├── stores/            # Pinia state stores
└── tests/             # Test files
    ├── unit/          # Unit tests
    ├── integration/   # Integration tests
    └── e2e/           # E2E tests
```

### Technology Stack
- **Framework**: Vue.js 3 with Composition API
- **Language**: TypeScript
- **Styling**: Tailwind CSS
- **State Management**: Pinia
- **Routing**: Vue Router 4
- **Internationalization**: Vue I18n
- **Testing**: Playwright (E2E), Vitest (Unit)
- **Build Tool**: Vite
- **Icons**: Heroicons

## 🚀 Getting Started

### Prerequisites
- Node.js 18+ 
- npm or yarn

### Installation
```bash
# Install dependencies
npm install

# Start development server
npm run dev

# Build for production
npm run build

# Run tests
npm run test:e2e
```

## 📱 Available Scripts

- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm run preview` - Preview production build
- `npm run test:unit` - Run unit tests
- `npm run test:e2e` - Run E2E tests
- `npm run lint` - Lint code
- `npm run format` - Format code

## 🎨 UI Components

### Layout Components
- **MainLayout**: Main application layout with sidebar and header
- **AppSidebar**: Navigation sidebar with collapsible menus
- **AppHeader**: Top navigation bar with user menu and language switcher

### Shared Components
- **LanguageSwitcher**: Language selection dropdown
- **Custom Tailwind Components**: Buttons, inputs, cards, and more

## 🔧 Configuration

### Environment Variables
Create `.env.local` file:
```env
VITE_API_URL=http://localhost:8080/api/v1
VITE_WS_URL=ws://localhost:8080/ws
```

### Tailwind CSS
Custom color palette and component classes defined in `tailwind.config.js` and `src/assets/main.css`.

### I18N Configuration
- Translation files: `src/locales/en.json` and `src/locales/fr.json`
- Plugin configuration: `src/plugins/i18n.ts`
- Language switching: `LanguageSwitcher.vue`

## 🧪 Testing

### E2E Testing with Playwright
- Cross-browser testing (Chrome, Firefox, Safari)
- Mobile viewport testing
- Language switching tests
- Authentication flow tests

### Test Configuration
- Configuration: `playwright.config.ts`
- Test files: `tests/e2e/*.spec.ts`

## 📋 Development Status

### ✅ Completed
- [x] Vue.js 3 + TypeScript project setup
- [x] Tailwind CSS configuration
- [x] I18N support (English/French)
- [x] Playwright E2E testing framework
- [x] Feature-based project structure
- [x] TailAdmin-inspired layout components
- [x] Authentication system architecture
- [x] TypeScript type definitions

### 🚧 In Progress
- [ ] Login/Register components
- [ ] Property management interface
- [ ] User management dashboard
- [ ] API integration layer

### 📅 Next Steps
1. **Sprint 1**: Complete authentication UI components
2. **Sprint 2**: Build property management interface
3. **Sprint 3**: Implement user management features
4. **Sprint 4**: API integration and comprehensive testing

## 🤝 Contributing

1. Follow the feature-based architecture
2. Maintain TypeScript strict mode compliance
3. Use Tailwind CSS for styling
4. Write tests for new features
5. Follow Vue.js 3 Composition API patterns

## 📞 Support

For questions and support, contact the development team or refer to the main project documentation.

---

**MAAGI Real Estate Management System** - Modern Vue.js Frontend