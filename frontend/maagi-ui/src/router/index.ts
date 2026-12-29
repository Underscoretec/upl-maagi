import { createRouter, createWebHistory } from 'vue-router'
import type { RouteLocationNormalized, NavigationGuardNext } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { i18n } from '@/plugins/i18n'
import { setCurrentRouteRequiresAuth } from '@/services/apiClient'
import { tenantGuard, requireTenantFeature, checkTenantLimits } from '@/router/guards/tenantGuard'
import {
  enhancedRequireAuth,
  requirePermission,
  requireRole,
  enhancedRouteGuard,
  requireAdmin,
  requireAgencyAdmin
} from '@/router/guards/roleGuards'

// Authentication Views
import LoginView from '@/features/auth/views/SimpleLoginView.vue'
import EnhancedLoginView from '@/features/auth/components/EnhancedLoginForm.vue'
import UnifiedLoginView from '@/features/auth/views/UnifiedLoginView.vue'
import RegisterView from '@/features/auth/views/RegisterView.vue'

// Dashboard Views

// Legacy route guard (kept for compatibility)
async function requireAuth(
  to: RouteLocationNormalized,
  from: RouteLocationNormalized,
  next: NavigationGuardNext
) {
  // Use enhanced auth guard for better role system support
  return enhancedRequireAuth(to, from, next)
}

async function requireGuest(
  to: RouteLocationNormalized,
  from: RouteLocationNormalized,
  next: NavigationGuardNext
) {
  const authStore = useAuthStore()

  // Check if user is already authenticated
  if (authStore.isAuthenticated) {
    // Redirect to dashboard if already logged in
    next({ name: 'dashboard' })
    return
  }

  next()
}

/**
 * Whether self-service signup is enabled.
 * Controlled by VITE_SELF_SIGNUP_ENABLED env variable (defaults to false).
 * Set to "true" to enable tenant, owner, and renter self-registration.
 */
export const isSelfSignupEnabled = import.meta.env.VITE_SELF_SIGNUP_ENABLED === 'true'

/**
 * Route guard that blocks signup routes when self-signup is disabled.
 */
async function requireSelfSignup(
  to: RouteLocationNormalized,
  from: RouteLocationNormalized,
  next: NavigationGuardNext
) {
  if (!isSelfSignupEnabled) {
    next({ name: 'login' })
    return
  }
  // Also enforce guest-only
  const authStore = useAuthStore()
  if (authStore.isAuthenticated) {
    next({ name: 'dashboard' })
    return
  }
  next()
}

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    // Test route for i18n debugging
    {
      path: '/test-i18n',
      name: 'test-i18n',
      component: () => import('@/views/TestI18n.vue'),
      meta: {
        title: 'i18n Test',
        layout: 'default'
      }
    },
    
    // Redirect root based on user role
    {
      path: '/',
      name: 'home',
      beforeEnter: async (to, from, next) => {
        const authStore = useAuthStore()

        // Initialize auth state if not already done
        if (!authStore.isInitialized) {
          try {
            await authStore.initialize()
          } catch (error) {
            console.warn('Failed to initialize auth state:', error)
          }
        }

        // If not authenticated, redirect to login
        if (!authStore.isAuthenticated) {
          next({ name: 'login' })
          return
        }

        // Role-based redirection
        const user = authStore.user
        const userProfile = user?.uiProfile

        switch (userProfile) {
          case 'ADMIN_DASHBOARD':
            next({ name: 'system-overview' })
            break
          case 'AGENCY_DASHBOARD':
            next({ name: 'agency-overview' })
            break
          case 'FINANCIAL_DASHBOARD':
            next({ name: 'financial-overview' })
            break
          case 'PROPERTY_DASHBOARD':
            next({ name: 'property-overview' })
            break
          case 'OWNER_PORTAL':
            next({ name: 'owner-portal-home' })
            break
          case 'VENDOR_PORTAL':
            next({ name: 'vendor-messages' })
            break
          case 'RENTER_PORTAL':
            next({ name: 'renter-dashboard' })
            break
          default:
            next({ name: 'agency-overview' })
            break
        }
      }
    },
    
    // Authentication Routes (Guest only)
    {
      path: '/login',
      name: 'login',
      component: UnifiedLoginView,
      beforeEnter: requireGuest,
      meta: {
        title: 'Sign In',
        layout: 'auth'
      }
    },
    {
      path: '/legacy-login',
      name: 'legacy-login',
      component: EnhancedLoginView,
      beforeEnter: requireGuest,
      meta: {
        title: 'Sign In (Legacy)',
        layout: 'auth'
      }
    },
    {
      path: '/register',
      name: 'register',
      component: RegisterView,
      beforeEnter: requireSelfSignup,
      meta: {
        title: 'Sign Up',
        layout: 'auth'
      }
    },
    {
      path: '/tenant/register',
      name: 'tenant-self-registration',
      component: () => import('@/features/tenants/views/TenantSelfRegistrationView.vue'),
      beforeEnter: requireSelfSignup,
      meta: {
        title: 'Tenant Registration',
        layout: 'guest'
      }
    },
    {
      path: '/tenant/activate',
      name: 'tenant-activation',
      component: () => import('@/features/tenants/views/TenantActivationView.vue'),
      meta: {
        title: 'Activate Account',
        layout: 'guest'
      }
    },
    {
      path: '/activate',
      name: 'activate',
      component: () => import('@/features/auth/views/ActivationView.vue'),
      beforeEnter: requireGuest,
      meta: {
        title: 'Activate Account',
        layout: 'auth'
      }
    },
    
    // Multi-tenant Signup Routes (gated by self-signup feature flag)
    {
      path: '/signup',
      name: 'signup-landing',
      component: () => import('@/views/onboarding/WelcomeView.vue'),
      beforeEnter: requireSelfSignup,
      meta: {
        title: 'Welcome to MAAGI',
        layout: 'auth'
      }
    },
    {
      path: '/signup/agency',
      name: 'signup-agency',
      component: () => import('@/views/onboarding/AgencySignupView.vue'),
      beforeEnter: requireSelfSignup,
      meta: {
        title: 'Create Your Agency Account',
        layout: 'auth'
      }
    },
    {
      // Public: a renter pays a lease balance from a secure link (SMS, WhatsApp,
      // email) without signing in. The token in the URL is the credential.
      path: '/pay/:token',
      name: 'public-payment-link',
      component: () => import('@/features/renters/views/PublicPaymentLinkView.vue'),
      meta: { title: 'Pay', layout: 'guest', requiresAuth: false }
    },
    {
      path: '/signup/agency/magic-link',
      name: 'signup-agency-magic-link',
      component: () => import('@/views/onboarding/AgencyMagicLinkSignupView.vue'),
      beforeEnter: requireSelfSignup,
      meta: {
        title: 'Sign in with Magic Link',
        layout: 'auth'
      }
    },
    {
      path: '/signup/owner',
      name: 'signup-owner',
      component: () => import('@/features/auth/views/OwnerSignupView.vue'),
      beforeEnter: requireSelfSignup,
      meta: {
        title: 'Property Owner Signup',
        layout: 'auth'
      }
    },
    {
      path: '/signup/renter',
      name: 'signup-renter',
      component: () => import('@/features/auth/views/RenterSignupView.vue'),
      beforeEnter: requireSelfSignup,
      meta: {
        title: 'Renter Signup',
        layout: 'auth'
      }
    },
    {
      path: '/signup/success',
      name: 'signup-success',
      component: () => import('@/features/auth/views/SignupSuccessView.vue'),
      beforeEnter: requireSelfSignup,
      meta: {
        title: 'Welcome to MAAGI',
        layout: 'auth'
      }
    },

    // Agency Onboarding Routes (Phase 1)
    {
      path: '/onboarding/welcome',
      name: 'onboarding-welcome',
      component: () => import('@/views/onboarding/WelcomeView.vue'),
      beforeEnter: requireSelfSignup,
      meta: {
        title: 'Welcome to MAAGI',
        layout: 'guest'
      }
    },
    {
      path: '/onboarding/setup',
      name: 'setup-wizard',
      component: () => import('@/views/onboarding/SetupWizardView.vue'),
      beforeEnter: requireSelfSignup,
      meta: {
        title: 'Setup Wizard',
        requiresAuth: false,
        layout: 'auth'
      }
    },
    {
      path: '/onboarding/team',
      name: 'team-setup',
      component: () => import('@/views/onboarding/TeamSetupView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Team Setup',
        requiresAuth: true,
        layout: 'minimal'
      }
    },
    {
      path: '/onboarding/import',
      name: 'import',
      component: () => import('@/views/onboarding/ImportView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Import Data',
        requiresAuth: true,
        layout: 'minimal'
      }
    },
    {
      path: '/invitation/accept',
      name: 'invitation-accept',
      component: () => import('@/components/team/InvitationAccept.vue'),
      meta: {
        title: 'Accept Invitation',
        layout: 'guest'
      }
    },
    {
      path: '/invitations/accept',
      name: 'invitations-accept',
      component: () => import('@/features/auth/views/InvitationAcceptanceView.vue'),
      meta: {
        title: 'Accept Invitation',
        layout: 'guest',
        requiresAuth: false
      }
    },
    {
      // Deprecated alias — renter-invitation emails historically embedded this
      // path. The canonical accept page now handles every party type (the API
      // /invitations/{validate,accept} resolve renter tokens too), so redirect
      // here, preserving the token/lang query. Keep until the longest-lived
      // outstanding renter-invitation token expires (email links never hard-move).
      path: '/rental/invitations/accept',
      name: 'renter-invitation-accept',
      redirect: (to) => ({ name: 'invitations-accept', query: to.query })
    },
    {
      path: '/invitations/verify-magic-link',
      name: 'invitations-verify-magic-link',
      component: () => import('@/features/auth/views/InvitationMagicLinkVerifyView.vue'),
      meta: {
        title: 'Verify Magic Link',
        layout: 'guest',
        requiresAuth: false
      }
    },
    {
      path: '/auth/verify',
      name: 'magic-link-verify',
      component: () => import('@/components/auth/MagicLinkVerification.vue'),
      meta: {
        title: 'Verifying Magic Link',
        layout: 'auth'
      }
    },

    // Protected Routes (Authentication required)
    {
      // The legacy generic dashboard is retired. 'dashboard' is kept as a stable
      // name — many route guards fall back to it (next({ name: 'dashboard' })) — but
      // it now dispatches to each role's real landing instead of rendering a page.
      path: '/dashboard',
      name: 'dashboard',
      redirect: () => {
        const authStore = useAuthStore()
        if (!authStore.isAuthenticated) return { name: 'login' }
        switch (authStore.user?.uiProfile) {
          case 'ADMIN_DASHBOARD': return { name: 'system-overview' }
          case 'AGENCY_DASHBOARD': return { name: 'agency-overview' }
          case 'FINANCIAL_DASHBOARD': return { name: 'financial-overview' }
          case 'PROPERTY_DASHBOARD': return { name: 'property-overview' }
          case 'OWNER_PORTAL': return { name: 'owner-portal-home' }
          case 'VENDOR_PORTAL': return { name: 'vendor-messages' }
          case 'RENTER_PORTAL': return { name: 'renter-dashboard' }
          default: return { name: 'agency-overview' }
        }
      }
    },

    // Property Routes (Lazy loaded)
    {
      path: '/properties',
      name: 'properties-list',
      component: () => import('@/features/properties/views/PropertyListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Properties',
        requiresAuth: true
      }
    },
    {
      // Tenant-wide units filtered by ?status= — the Dashboard portfolio drill-down.
      path: '/units',
      name: 'units-list',
      component: () => import('@/features/properties/views/UnitsListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Units',
        requiresAuth: true
      }
    },
    {
      path: '/properties/create/:ownerId?',
      name: 'properties-create',
      component: () => import('@/features/properties/views/PropertyCreateView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        // Check tenant property limit before allowing property creation
        await checkTenantLimits('properties')(to, from, next)
      },
      meta: {
        title: 'Create Property',
        requiresAuth: true
      }
    },
    {
      path: '/properties/search',
      name: 'properties-search',
      component: () => import('@/features/properties/views/PropertySearchView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Search Properties',
        requiresAuth: true
      }
    },
    {
      path: '/properties/:id',
      name: 'properties-detail',
      component: () => import('@/features/properties/views/PropertyDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Property Details',
        requiresAuth: true
      }
    },
    {
      path: '/properties/:id/edit',
      name: 'properties-edit',
      component: () => import('@/features/properties/views/PropertyEditView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Edit Property',
        requiresAuth: true
      }
    },
    
    // Property Owner Routes
    {
      path: '/owners',
      name: 'owners-list',
      component: () => import('@/features/owners/views/OwnerListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owners',
        requiresAuth: true
      }
    },
    {
      path: '/owners/create',
      name: 'owners-create',
      component: () => import('@/features/owners/views/OwnerCreateView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Add Property Owner',
        requiresAuth: true
      }
    },
    {
      path: '/owners/:id',
      name: 'owners-detail',
      component: () => import('@/features/owners/views/OwnerDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owner Details',
        requiresAuth: true
      }
    },
    {
      path: '/owners/:id/edit',
      name: 'owners-edit',
      component: () => import('@/features/owners/views/OwnerEditView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Edit Owner',
        requiresAuth: true
      }
    },

    // Consolidated Leasing workspace — one shell with tabs that reuse the
    // existing leasing views (Overview folds the old Lease Dashboard). The
    // legacy top-level routes below are kept and (Phase 2) redirect here.
    {
      path: '/leasing',
      component: () => import('@/features/leases/views/LeasingWorkspaceView.vue'),
      beforeEnter: requireAuth,
      meta: { title: 'Leasing', requiresAuth: true },
      children: [
        // Default to the Renters tab (proposal's people-focused default view).
        { path: '', redirect: { name: 'leasing-renters' } },
        // Overview retired (feedback #2) — its KPIs now live in the Renters/Leases
        // tab headers. Keep the path as a redirect for back-compat.
        { path: 'overview', redirect: { name: 'leasing-leases' } },
        {
          path: 'renters',
          name: 'leasing-renters',
          component: () => import('@/features/renters/views/RenterListView.vue'),
          meta: { title: 'Leasing — Renters', requiresAuth: true }
        },
        {
          path: 'leases',
          name: 'leasing-leases',
          component: () => import('@/features/leases/views/LeaseListView.vue'),
          meta: { title: 'Leasing — Leases', requiresAuth: true }
        },
        {
          path: 'calendar',
          name: 'leasing-calendar',
          component: () => import('@/views/CalendarView.vue'),
          meta: { title: 'Leasing — Calendar', requiresAuth: true }
        }
      ]
    },

    // Lease Management Routes
    // Legacy leasing paths now redirect into the consolidated workspace tabs
    // (names kept so existing router-links keep resolving).
    {
      path: '/leases/dashboard',
      name: 'lease-dashboard',
      redirect: { name: 'leasing-leases' }
    },
    {
      path: '/leases',
      name: 'leases',
      redirect: { name: 'leasing-leases' }
    },
    {
      path: '/leases/create',
      name: 'leases-create',
      component: () => import('@/features/leases/views/LeaseCreateView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Create Lease',
        requiresAuth: true
      }
    },
    {
      path: '/leases/:id',
      name: 'leases-detail',
      component: () => import('@/features/leases/views/LeaseDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Lease Details',
        requiresAuth: true
      }
    },
    {
      path: '/leases/:id/edit',
      name: 'leases-edit',
      component: () => import('@/features/leases/views/LeaseEditView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Edit Lease',
        requiresAuth: true
      }
    },

    // Engagement Management Routes
    {
      path: '/engagements',
      name: 'engagements',
      component: () => import('@/features/engagements/views/EngagementListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Engagements',
        requiresAuth: true
      }
    },
    {
      path: '/engagements/create',
      name: 'engagements-create',
      component: () => import('@/features/engagements/views/EngagementCreateView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Create Engagement',
        requiresAuth: true
      }
    },
    {
      path: '/engagements/:id',
      name: 'engagements-detail',
      component: () => import('@/features/engagements/views/EngagementDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Engagement Details',
        requiresAuth: true
      }
    },
    {
      path: '/engagements/:id/edit',
      name: 'engagements-edit',
      component: () => import('@/features/engagements/views/EngagementEditView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Edit Engagement',
        requiresAuth: true
      }
    },

    // Import Management Routes
    {
      path: '/import-history',
      name: 'import-history',
      component: () => import('@/features/import/views/ImportHistoryView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Import History',
        requiresAuth: true
      }
    },

    // Documents Hub
    {
      path: '/documents-hub',
      name: 'documents-hub',
      component: () => import('@/features/documents/views/DocumentsHubView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Documents Hub',
        requiresAuth: true
      }
    },

    // Document Templates Management
    {
      path: '/documents/templates',
      name: 'document-templates',
      component: () => import('@/features/documents/views/TemplateManagementView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Document Templates',
        requiresAuth: true
      }
    },

    // Workflow Document Outputs Settings
    {
      path: '/documents/workflow-outputs',
      name: 'document-workflow-outputs',
      component: () => import('@/features/documents/views/WorkflowDocumentOutputsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Workflow Document Outputs',
        requiresAuth: true
      }
    },

    // User Management Routes (Admin only)
    {
      path: '/users',
      name: 'users-list',
      component: () => import('@/features/users/views/UserListView.vue'),
      beforeEnter: requirePermission('users', 'read'),
      meta: {
        title: 'Users',
        requiresAuth: true,
        requiresPermission: { resource: 'users', action: 'read' },
        fallbackRoute: 'dashboard'
      }
    },
    {
      path: '/users/create',
      name: 'users-create',
      component: () => import('@/features/users/views/UserCreateView.vue'),
      beforeEnter: async (to, from, next) => {
        // Use enhanced permission guard first
        await requirePermission('users', 'create')(to, from, () => {})
        
        // Then check tenant limits
        await checkTenantLimits('users')(to, from, next)
      },
      meta: {
        title: 'Create User',
        requiresAuth: true,
        requiresPermission: { resource: 'users', action: 'create' },
        fallbackRoute: 'users-list'
      }
    },
    {
      path: '/users/:id',
      name: 'users-detail',
      component: () => import('@/features/users/views/UserDetailView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()

        // Debug: log permission check result
        const hasPermission = authStore.hasPermission('users', 'read')
        console.log('[users-detail guard] hasPermission("users", "read"):', hasPermission)
        console.log('[users-detail guard] user:', authStore.user?.email, 'uiProfile:', authStore.user?.uiProfile)

        // Temporarily allow access for debugging
        // if (!hasPermission) {
        //   next({ name: 'dashboard' })
        //   return
        // }

        next()
      },
      meta: {
        title: 'User Details',
        requiresAuth: true,
        requiresPermission: { resource: 'users', action: 'read' },
        fallbackRoute: 'dashboard'
      }
    },
    {
      path: '/users/:id/edit',
      name: 'users-edit',
      component: () => import('@/features/users/views/UserEditView.vue'),
      beforeEnter: requirePermission('users', 'update'),
      meta: {
        title: 'Edit User',
        requiresAuth: true,
        requiresPermission: { resource: 'users', action: 'update' },
        fallbackRoute: 'users-detail'
      }
    },

    // Role Management Routes (Admin only)
    {
      path: '/roles',
      name: 'roles-list',
      component: () => import('@/features/roles/views/RoleListView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()

        if (!authStore.isAdmin() && !authStore.hasPermission('roles', 'read')) {
          next({ name: 'dashboard' })
          return
        }

        next()
      },
      meta: {
        title: 'Roles & Permissions',
        requiresAuth: true,
        requiresPermission: { resource: 'roles', action: 'read' }
      }
    },
    {
      path: '/roles/create',
      name: 'roles-create',
      component: () => import('@/features/roles/views/RoleCreateView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()

        if (!authStore.isAdmin() && !authStore.hasPermission('roles', 'create')) {
          next({ name: 'roles-list' })
          return
        }

        next()
      },
      meta: {
        title: 'Create Role',
        requiresAuth: true,
        requiresPermission: { resource: 'roles', action: 'create' }
      }
    },
    {
      path: '/roles/:id',
      name: 'roles-detail',
      component: () => import('@/features/roles/views/RoleDetailView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()

        if (!authStore.isAdmin() && !authStore.hasPermission('roles', 'read')) {
          next({ name: 'dashboard' })
          return
        }

        next()
      },
      meta: {
        title: 'Role Details',
        requiresAuth: true,
        requiresPermission: { resource: 'roles', action: 'read' }
      }
    },
    {
      path: '/roles/:id/edit',
      name: 'roles-edit',
      component: () => import('@/features/roles/views/RoleEditView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()

        if (!authStore.isAdmin() && !authStore.hasPermission('roles', 'update')) {
          next({ name: 'roles-detail', params: { id: to.params.id } })
          return
        }

        next()
      },
      meta: {
        title: 'Edit Role',
        requiresAuth: true,
        requiresPermission: { resource: 'roles', action: 'update' }
      }
    },
    {
      path: '/permissions/matrix',
      name: 'permissions-matrix',
      component: () => import('@/features/roles/components/PermissionMatrix.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()
        
        if (!authStore.isAdmin() && !authStore.hasPermission('roles', 'read')) {
          next({ name: 'dashboard' })
          return
        }

        next()
      },
      meta: {
        title: 'Permission Matrix',
        requiresAuth: true,
        requiresPermission: { resource: 'roles', action: 'read' }
      }
    },
    {
      path: '/role-assignments',
      name: 'role-assignments',
      component: () => import('@/features/roles/views/RoleListView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()
        
        if (!authStore.isAdmin() && !authStore.hasPermission('roles', 'read')) {
          next({ name: 'dashboard' })
          return
        }

        next()
      },
      meta: {
        title: 'Role Assignments',
        requiresAuth: true,
        requiresPermission: { resource: 'roles', action: 'read' }
      }
    },
    
    // Settings Routes — more specific paths must come first
    {
      path: '/settings/data-management',
      name: 'settings-data-management',
      component: () => import('@/features/settings/views/DataManagementView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Data Management',
        requiresAuth: true
      }
    },
    // Numbering + accounting are now edited inline in the Configuration shell;
    // keep the old paths/names as redirects so deep-links still resolve.
    {
      path: '/settings/lease-numbering',
      name: 'settings-lease-numbering',
      redirect: { name: 'agency-configuration', query: { section: 'documents' } }
    },
    {
      path: '/settings/invoice-numbering',
      name: 'settings-invoice-numbering',
      redirect: { name: 'agency-configuration', query: { section: 'documents' } }
    },
    {
      path: '/settings/renter-statement-numbering',
      name: 'settings-renter-statement-numbering',
      redirect: { name: 'agency-configuration', query: { section: 'documents' } }
    },
    {
      path: '/settings/accounting',
      name: 'settings-accounting',
      redirect: { name: 'agency-configuration', query: { section: 'financePayments' } }
    },
    {
      path: '/settings/payment-gateways',
      name: 'settings-payment-gateways',
      component: () => import('@/features/settings/views/PaymentGatewaySettings.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Payment Gateway Settings',
        requiresAuth: true
      }
    },
    // Customizations framework — the preview hub + financial editor are retired;
    // their content now lives inline in the Configuration shell. Keep the paths
    // as redirects so any saved links / in-app references still resolve.
    {
      path: '/settings/customizations',
      name: 'customizations',
      redirect: { name: 'agency-configuration', query: { section: 'financePayments' } }
    },
    {
      path: '/settings/customizations/financial',
      name: 'customizations-financial',
      redirect: { name: 'agency-configuration', query: { section: 'financePayments' } }
    },
    {
      path: '/settings/customizations/schemas',
      name: 'customizations-schemas',
      redirect: { name: 'agency-configuration', query: { section: 'documents' } }
    },
    {
      path: '/settings',
      name: 'settings',
      component: () => import('@/features/settings/views/SettingsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Settings',
        requiresAuth: true
      }
    },

    // Agency Configuration Routes
    {
      path: '/configuration',
      name: 'agency-configuration',
      component: () => import('@/views/AgencyConfigurationView.vue'),
      beforeEnter: requireAgencyAdmin(),
      meta: {
        title: 'Agency Configuration',
        requiresAuth: true,
        requiresRole: ['agency_admin', 'agency_owner']
      }
    },

    {
      path: '/configuration/workflows',
      name: 'workflow-settings',
      component: () => import('@/views/WorkflowSettingsView.vue'),
      beforeEnter: requireAgencyAdmin(),
      meta: {
        title: 'Workflow Settings',
        requiresAuth: true,
        requiresRole: ['agency_admin', 'agency_owner']
      }
    },

    // Design-system style guide (agency admins only, not in the navigation)
    {
      path: '/design-system',
      name: 'design-system',
      component: () => import('@/views/dev/DesignSystemView.vue'),
      beforeEnter: requireAgencyAdmin(),
      meta: {
        title: 'Design System',
        requiresAuth: true,
        requiresRole: ['agency_admin', 'agency_owner']
      }
    },

    // Scheduling Routes
    {
      path: '/schedules',
      name: 'schedules',
      component: () => import('@/views/SchedulingView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Schedules',
        requiresAuth: true
      }
    },
    {
      path: '/schedules/:id',
      name: 'schedule-detail',
      component: () => import('@/views/SchedulingView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Schedule Details',
        requiresAuth: true
      }
    },

    // Calendar
    {
      path: '/calendar',
      name: 'agency-calendar',
      component: () => import('@/views/CalendarView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Calendar',
        requiresAuth: true,
      },
    },

    // Security Dashboard (Admin only)
    {
      path: '/security',
      name: 'security-dashboard',
      component: () => import('@/features/security/views/SecurityDashboardView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()
        
        if (!authStore.hasPermission('security', 'read')) {
          next({ name: 'dashboard' })
          return
        }
        
        next()
      },
      meta: {
        title: 'Security Dashboard',
        requiresAuth: true,
        requiresPermission: { resource: 'security', action: 'read' }
      }
    },

    // Tenant Management Routes (Admin only)
    {
      path: '/tenants',
      name: 'tenants-list',
      component: () => import('@/features/tenants/views/TenantManagementView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()

        if (!authStore.hasPermission('tenants', 'read')) {
          next({ name: 'dashboard' })
          return
        }

        next()
      },
      meta: {
        title: 'Tenant Management',
        requiresAuth: true,
        requiresPermission: { resource: 'tenants', action: 'read' }
      }
    },
    {
      path: '/tenants/operations-center',
      name: 'tenant-operations-center',
      component: () => import('@/features/tenants/views/TenantOperationsCenterView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()

        if (!authStore.hasPermission('tenants', 'manage')) {
          next({ name: 'dashboard' })
          return
        }

        next()
      },
      meta: {
        title: 'Tenant Operations Center',
        requiresAuth: true,
        requiresPermission: { resource: 'tenants', action: 'manage' }
      }
    },
    {
      path: '/tenants/templates',
      name: 'tenant-templates',
      component: () => import('@/features/tenants/views/TenantTemplatesView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()

        if (!authStore.hasPermission('tenants', 'manage')) {
          next({ name: 'dashboard' })
          return
        }

        next()
      },
      meta: {
        title: 'Tenant Templates',
        requiresAuth: true,
        requiresPermission: { resource: 'tenants', action: 'manage' }
      }
    },
    {
      path: '/tenants/health-monitoring',
      name: 'tenant-health-monitoring',
      component: () => import('@/features/tenants/views/TenantHealthMonitoringView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()

        if (!authStore.hasPermission('tenants', 'manage')) {
          next({ name: 'dashboard' })
          return
        }

        next()
      },
      meta: {
        title: 'Tenant Health Monitoring',
        requiresAuth: true,
        requiresPermission: { resource: 'tenants', action: 'manage' }
      }
    },
    {
      path: '/tenants/analytics',
      name: 'tenant-analytics',
      component: () => import('@/features/tenants/views/TenantAnalyticsDashboardView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()

        if (!authStore.hasPermission('tenants', 'read')) {
          next({ name: 'dashboard' })
          return
        }

        next()
      },
      meta: {
        title: 'Tenant Analytics',
        requiresAuth: true,
        requiresPermission: { resource: 'tenants', action: 'read' }
      }
    },
    {
      path: '/tenants/:id',
      name: 'tenant-detail',
      component: () => import('@/features/tenants/views/TenantDetailView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()
        
        if (!authStore.hasPermission('tenants', 'read')) {
          next({ name: 'dashboard' })
          return
        }
        
        next()
      },
      meta: {
        title: 'Tenant Details',
        requiresAuth: true,
        requiresPermission: { resource: 'tenants', action: 'read' }
      }
    },
    {
      path: '/tenants/:id/edit',
      name: 'tenant-edit',
      component: () => import('@/features/tenants/views/TenantEditView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        const authStore = useAuthStore()
        
        if (!authStore.hasPermission('tenants', 'update')) {
          next({ name: 'tenant-detail', params: { id: to.params.id } })
          return
        }
        
        next()
      },
      meta: {
        title: 'Edit Tenant',
        requiresAuth: true,
        requiresPermission: { resource: 'tenants', action: 'update' }
      }
    },
    
    // Profile Routes
    {
      path: '/profile',
      name: 'profile',
      component: () => import('@/features/auth/views/ProfileView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Profile',
        requiresAuth: true
      }
    },
    { path: '/profile/owner', redirect: '/owner/settings' },
    {
      path: '/profile/settings',
      name: 'profile-settings',
      component: () => import('@/features/auth/views/ProfileView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Profile Settings',
        requiresAuth: true
      }
    },
    {
      path: '/profile/tenant',
      name: 'tenant-profile',
      component: () => import('@/features/auth/views/ProfileView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Tenant Profile',
        requiresAuth: true
      }
    },
    {
      path: '/profile/renter',
      name: 'renter-profile',
      component: () => import('@/features/renters/views/RenterProfileSettingsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Profile & Settings',
        requiresAuth: true
      }
    },
    
    // Renter Portal Routes
    {
      path: '/renter/dashboard',
      name: 'renter-dashboard',
      component: () => import('@/features/renters/views/RenterDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Renter Dashboard',
        requiresAuth: true
      }
    },
    {
      path: '/renter/maintenance/request',
      name: 'renter-maintenance-request',
      component: () => import('@/features/renters/views/RenterMaintenanceRequestView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Submit Maintenance Request',
        requiresAuth: true
      }
    },
    {
      path: '/renter/maintenance',
      name: 'renter-maintenance-list',
      component: () => import('@/features/renters/views/RenterMaintenanceListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Maintenance Requests',
        requiresAuth: true
      }
    },
    {
      path: '/renter/maintenance',
      name: 'renter-maintenance',
      component: () => import('@/features/renters/views/RenterMaintenanceDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Maintenance',
        requiresAuth: true
      }
    },
    {
      path: '/renter/maintenance/history',
      name: 'renter-maintenance-history',
      component: () => import('@/features/renters/views/RenterMaintenanceHistoryView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Maintenance History',
        requiresAuth: true
      }
    },
    {
      path: '/renter/maintenance/:id',
      name: 'renter-maintenance-detail',
      component: () => import('@/features/renters/views/RenterMaintenanceDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Maintenance Request Details',
        requiresAuth: true
      }
    },
    {
      // Legacy mock "Payment Dashboard" retired — the real renter payment
      // flow (mobile money via MobileMoneyPaymentModal) lives on the
      // invoices list, where the renter picks the invoice to pay.
      path: '/renter/payment',
      name: 'renter-payment',
      redirect: { name: 'renter-invoices' },
      meta: {
        title: 'Redirecting to Invoices',
        deprecated: true
      }
    },
    {
      path: '/renter/payment/history',
      name: 'renter-payment-history',
      component: () => import('@/features/renters/views/RenterPaymentHistoryView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Payment History',
        requiresAuth: true
      }
    },
    {
      path: '/renter/payment/methods',
      name: 'renter-payment-methods',
      component: () => import('@/features/renters/views/RenterPaymentMethodsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Payment Methods',
        requiresAuth: true
      }
    },
    {
      // Legacy mock "Payment Dashboard" retired — see 'renter-payment' above.
      path: '/renter/payment/dashboard',
      name: 'renter-payment-dashboard',
      redirect: { name: 'renter-invoices' },
      meta: {
        title: 'Redirecting to Invoices',
        deprecated: true
      }
    },
    {
      path: '/renter/payments/:id/status',
      name: 'renter-payment-status',
      component: () => import('@/features/renters/views/RenterPaymentStatusView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Payment Status',
        requiresAuth: true
      }
    },
    {
      // Return target for redirect-model mobile-money providers. The
      // provider's hosted checkout page (or, in dev, the mock provider's
      // checkout page) redirects the browser back here after the renter
      // completes/cancels payment on their end. We stash the payment id in
      // localStorage before leaving the app (see MobileMoneyPaymentModal),
      // then resume on the status page, which polls to a terminal state.
      path: '/renter/payments/return',
      name: 'renter-payment-return',
      component: () => import('@/features/renters/views/RenterPaymentReturnView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Payment Return',
        requiresAuth: true
      }
    },
    {
      path: '/renter/notifications',
      name: 'renter-notifications',
      component: () => import('@/features/renters/views/RenterNotificationsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Notifications',
        requiresAuth: true
      }
    },
    {
      path: '/renter/preferences',
      name: 'renter-preferences',
      component: () => import('@/features/renters/views/RenterProfileSettingsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Profile & Settings',
        requiresAuth: true
      }
    },
    {
      path: '/renter/lease/balance',
      name: 'renter-lease-balance',
      component: () => import('@/features/renters/views/RenterLeaseBalanceView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Lease Balance',
        requiresAuth: true
      }
    },
    {
      path: '/renter/emergency-contact',
      name: 'renter-emergency-contact',
      component: () => import('@/features/renters/views/RenterEmergencyContactView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Emergency Contact',
        requiresAuth: true
      }
    },
    {
      path: '/renter/messages',
      name: 'renter-messages',
      component: () => import('@/features/renters/views/RenterMessagesView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Messages',
        requiresAuth: true
      }
    },
    {
      path: '/renter/contact-manager',
      name: 'renter-contact-manager',
      component: () => import('@/features/renters/views/RenterContactManagerView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Contact Manager',
        requiresAuth: true
      }
    },
    {
      path: '/renter/announcements',
      name: 'renter-announcements',
      component: () => import('@/features/renters/views/RenterAnnouncementsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Announcements',
        requiresAuth: true
      }
    },
    {
      path: '/renter/lease/agreement',
      name: 'renter-lease-agreement',
      component: () => import('@/features/renters/views/RenterLeaseAgreementView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Lease Agreement',
        requiresAuth: true
      }
    },
    {
      path: '/renter/documents/property',
      name: 'renter-property-documents',
      component: () => import('@/features/renters/views/RenterPropertyDocumentsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Property Documents',
        requiresAuth: true
      }
    },
    {
      path: '/renter/documents/upload',
      name: 'renter-upload-documents',
      component: () => import('@/features/renters/views/RenterUploadDocumentsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Upload Documents',
        requiresAuth: true
      }
    },
    {
      path: '/renter/statements',
      name: 'renter-statements',
      component: () => import('@/features/renters/views/RenterStatementsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Statements',
        requiresAuth: true
      }
    },
    {
      // Renter-portal self-service computed Account Statement (the
      // cumulative ledger) — distinct from 'renter-statements' above, which
      // lists the persisted per-period Rent Notices (avis).
      path: '/renter/account-statement',
      name: 'renter-account-statement',
      component: () => import('@/features/renters/views/RenterPortalAccountStatementView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'My Account Statement',
        requiresAuth: true
      }
    },
    {
      path: '/renter/receipts',
      name: 'renter-receipts',
      component: () => import('@/features/renters/views/RenterReceiptsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Receipts',
        requiresAuth: true
      }
    },
    {
      path: '/renter/invoices',
      name: 'renter-invoices',
      component: () => import('@/features/renters/views/RenterInvoicesView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'My Invoices',
        requiresAuth: true
      }
    },
    {
      path: '/renter/lease/overview',
      name: 'renter-lease-overview',
      component: () => import('@/features/renters/views/RenterLeaseOverviewView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Lease Overview',
        requiresAuth: true
      }
    },
    {
      path: '/renter/lease/renewal-options',
      name: 'renter-renewal-options',
      component: () => import('@/features/renters/views/RenterRenewalOptionsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Renewal Options',
        requiresAuth: true
      }
    },
    {
      path: '/renter/move-in/checklist',
      name: 'renter-move-in-checklist',
      component: () => import('@/features/renters/views/RenterMoveInChecklistView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Move-In Checklist',
        requiresAuth: true
      }
    },
    {
      path: '/renter/move-out/process',
      name: 'renter-move-out-process',
      component: () => import('@/features/renters/views/RenterMoveOutProcessView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Move-Out Process',
        requiresAuth: true
      }
    },
    {
      path: '/renter/lease/modifications',
      name: 'renter-lease-modifications',
      component: () => import('@/features/renters/views/RenterLeaseModificationsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Lease Modifications',
        requiresAuth: true
      }
    },
    
    // Property Tax Routes
    {
      path: '/property-tax',
      name: 'property-tax-dashboard',
      component: () => import('@/features/property-tax/views/PropertyTaxDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'propertyTax.dashboard.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/notices',
      name: 'property-tax-notices',
      // Tax notices screen retired (showed invented data); land on the tax dashboard.
      redirect: { name: 'property-tax-dashboard' }
    },
    {
      path: '/property-tax/notices/create',
      name: 'property-tax-notices-create',
      // Tax notices screen retired (showed invented data); land on the tax dashboard.
      redirect: { name: 'property-tax-dashboard' }
    },
    {
      path: '/property-tax/notices/:id',
      name: 'property-tax-notices-detail',
      // Tax notices screen retired (showed invented data); land on the tax dashboard.
      redirect: { name: 'property-tax-dashboard' }
    },
    {
      path: '/property-tax/notices/:id/edit',
      name: 'property-tax-notices-edit',
      // Tax notices screen retired (showed invented data); land on the tax dashboard.
      redirect: { name: 'property-tax-dashboard' }
    },
    {
      path: '/property-tax/payments',
      name: 'property-tax-payments',
      component: () => import('@/features/property-tax/views/TaxPaymentsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Tax Payments',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/legal-proceedings',
      name: 'property-tax-legal-proceedings',
      component: () => import('@/features/property-tax/views/LegalProceedingsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Legal Proceedings',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/reports',
      name: 'property-tax-reports',
      component: () => import('@/features/property-tax/views/TaxReportsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'propertyTax.reports.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/amending-declarations',
      name: 'property-tax-amending-declarations',
      component: () => import('@/features/property-tax/views/AmendingDeclarationsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Amending Declarations',
        requiresAuth: true
      }
    },
    {
      // Property declarations on the tax files (P1.3); the old yearly records moved to /declarations/records.
      path: '/property-tax/declarations',
      name: 'property-tax-declarations',
      component: () => import('@/features/property-tax/views/PropertyDeclarationsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.declarations.menuTitle',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/declarations/records',
      name: 'property-tax-declaration-records',
      component: () => import('@/features/property-tax/views/TaxDeclarationsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'propertyTax.records.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/property-declarations/:id',
      name: 'property-tax-property-declaration',
      component: () => import('@/features/property-tax/views/PropertyDeclarationView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.declarations.menuTitle',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/declarations/:id',
      name: 'property-tax-declaration-detail',
      component: () => import('@/features/property-tax/views/TaxDeclarationDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Tax Declaration Details',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/owners/:ownerCode/summary',
      name: 'owner-tax-summary',
      component: () => import('@/features/property-tax/views/OwnerTaxSummaryView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.ownerSummary.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/register',
      name: 'property-tax-register',
      component: () => import('@/features/property-tax/views/TaxRegisterView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.register.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/expense-links',
      name: 'property-tax-expense-links',
      component: () => import('@/features/property-tax/views/TaxExpenseLinksView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.expenseLinks.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/tax-files',
      name: 'property-tax-files',
      component: () => import('@/features/property-tax/views/TaxFilesView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.files.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/statements',
      name: 'property-tax-statements',
      component: () => import('@/features/property-tax/views/TaxStatementsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.statements.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/statements/new',
      name: 'property-tax-statement-new',
      component: () => import('@/features/property-tax/views/TaxStatementView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.statements.newTitle',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/statements/:id',
      name: 'property-tax-statement',
      component: () => import('@/features/property-tax/views/TaxStatementView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.statements.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/receipts',
      name: 'property-tax-receipts',
      component: () => import('@/features/property-tax/views/TaxReceiptsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.receipts.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/receipts/new',
      name: 'property-tax-receipt-new',
      component: () => import('@/features/property-tax/views/TaxReceiptView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.receipts.newTitle',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/receipts/:id',
      name: 'property-tax-receipt',
      component: () => import('@/features/property-tax/views/TaxReceiptView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.receipts.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/withholding',
      name: 'property-tax-withholding',
      component: () => import('@/features/property-tax/views/TaxWithholdingView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.withholding.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/tax-files/:id',
      name: 'property-tax-file',
      component: () => import('@/features/property-tax/views/TaxFileDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.files.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/services',
      name: 'property-tax-services',
      component: () => import('@/features/property-tax/views/TaxServicesView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.services.title',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/office-visits',
      name: 'property-tax-office-visit',
      component: () => import('@/features/property-tax/views/TaxOfficeVisitView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.visit.back',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/accounts/:id/documents',
      name: 'property-tax-taxpayer-documents',
      component: () => import('@/features/property-tax/views/TaxpayerDocumentsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.documents.pageTitle',
        requiresAuth: true
      }
    },
    {
      path: '/property-tax/accounts',
      name: 'property-tax-accounts',
      component: () => import('@/components/tax/PropertyTaxAccountList.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'tax.propertyTaxAccount.title',
        requiresAuth: true
      }
    },

    // Financial Management Routes (Phase 1)
    {
      path: '/financial',
      name: 'financial-dashboard',
      component: () => import('@/features/financial/views/FinancialDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Financial Dashboard',
        requiresAuth: true
      }
    },
    {
      path: '/financial/payments',
      name: 'owner-payments',
      component: () => import('@/features/financial/views/PaymentCenterView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Payment Center',
        requiresAuth: true
      }
    },
    {
      path: '/financial/payment-center',
      name: 'payment-center',
      component: () => import('@/features/financial/views/PaymentCenterView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Payment Center',
        requiresAuth: true
      }
    },
    {
      // Owner statements are generated and sent from Finance › Statements › Owners,
      // or one owner at a time from the owner details Statements tab.
      path: '/financial/statements',
      name: 'financial-statements',
      redirect: (to) =>
        typeof to.query.ownerId === 'string' && to.query.ownerId
          ? { name: 'owners-detail', params: { id: to.query.ownerId }, query: { tab: 'statements' } }
          : { name: 'statements-workspace', query: { tab: 'owner' } }
    },
    {
      // The standalone calculator is retired: commission is set per lease, with the agency default under Configuration.
      path: '/financial/commissions',
      name: 'commission-calculator',
      redirect: { name: 'agency-configuration', query: { section: 'billing', sub: 'commissions' } }
    },
    {
      path: '/financial/transfers',
      name: 'transfer-orders',
      component: () => import('@/features/financial/views/TransferOrdersView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Transfer Orders',
        requiresAuth: true
      }
    },
    {
      path: '/financial/owner-reports',
      name: 'owner-financial-reports',
      component: () => import('@/features/reports/views/ReportsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owner Financial Reports',
        requiresAuth: true
      }
    },
    {
      path: '/financial/operations',
      name: 'financial-operations',
      component: () => import('@/features/financial/views/FinancialDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Financial Operations',
        requiresAuth: true
      }
    },

    // Account Ledger Routes
    {
      path: '/financial/accounts',
      name: 'accounts-list',
      component: () => import('@/features/financial/views/AccountsListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Account Ledger',
        requiresAuth: true
      }
    },
    {
      path: '/financial/accounts/:type/:id',
      name: 'account-detail',
      component: () => import('@/features/financial/views/AccountDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Account Detail',
        requiresAuth: true
      }
    },

    // ---------------------------------------------------------------------------
    // Invoices module — agency-facing list/detail for GET /api/v1/invoices
    // ---------------------------------------------------------------------------
    {
      path: '/financial/invoices',
      name: 'financial-invoices',
      component: () => import('@/features/financial/views/InvoiceListView.vue'),
      beforeEnter: requirePermission('financial', 'read'),
      meta: {
        title: 'Invoices',
        requiresAuth: true,
        requiredPermission: 'financial:read'
      }
    },
    {
      path: '/financial/invoices/:id',
      name: 'financial-invoice-detail',
      component: () => import('@/features/financial/views/InvoiceDetailView.vue'),
      beforeEnter: requirePermission('financial', 'read'),
      meta: {
        title: 'Invoice Details',
        requiresAuth: true,
        requiredPermission: 'financial:read'
      }
    },

    {
      path: '/financial/owner-advances',
      name: 'owner-advances',
      component: () => import('@/features/financial/views/OwnerAdvancesListView.vue'),
      beforeEnter: requirePermission('financial', 'read'),
      meta: {
        title: 'Owner advances',
        requiresAuth: true,
        requiredPermission: 'financial:read'
      }
    },

    // Lines under review are a tab of the owner advances page.
    {
      path: '/financial/under-review',
      name: 'financial-under-review',
      redirect: { name: 'payment-center', query: { tab: 'approvals' } }
    },

    // Customer Experience Routes (Phase 2)
    {
      path: '/onboarding',
      name: 'tenant-onboarding',
      component: () => import('@/features/onboarding/views/TenantOnboardingView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Tenant Onboarding',
        requiresAuth: true
      }
    },
    {
      path: '/communication',
      name: 'communication-center',
      component: () => import('@/features/communication/views/CommunicationCenterView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Communication Center',
        requiresAuth: true
      }
    },
    // Universal inbox route - redirects to role-appropriate announcements/messages view
    {
      path: '/inbox',
      name: 'inbox',
      beforeEnter: async (to, from, next) => {
        const authStore = useAuthStore()

        if (!authStore.isInitialized) {
          try {
            await authStore.initialize()
          } catch (error) {
            console.warn('Failed to initialize auth state:', error)
          }
        }

        if (!authStore.isAuthenticated) {
          next({ name: 'login', query: { redirect: '/inbox' } })
          return
        }

        const userProfile = authStore.user?.uiProfile

        switch (userProfile) {
          case 'RENTER_PORTAL':
            next({ name: 'renter-announcements' })
            break
          case 'OWNER_PORTAL':
            next({ name: 'owner-portal-announcements' })
            break
          case 'VENDOR_PORTAL':
            next({ name: 'vendor-messages' })
            break
          case 'ADMIN_DASHBOARD':
          case 'AGENCY_DASHBOARD':
          case 'PROPERTY_DASHBOARD':
          case 'FINANCIAL_DASHBOARD':
            next({ name: 'communication-center' })
            break
          default:
            next({ name: 'communication-center' })
            break
        }
      },
      meta: {
        title: 'Inbox',
        requiresAuth: true
      }
    },
    {
      path: '/notifications',
      name: 'notification-center',
      component: () => import('@/features/notifications/views/NotificationCenterView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Notification Center',
        requiresAuth: true
      }
    },

    // Reports Routes
    {
      path: '/reports',
      name: 'reports',
      component: () => import('@/features/reports/views/ReportsView.vue'),
      beforeEnter: async (to, from, next) => {
        await requireAuth(to, from, () => {})
        // Check if tenant has reports module enabled
        await requireTenantFeature('reports')(to, from, next)
      },
      meta: {
        title: 'Reports',
        requiresAuth: true,
        requiresTenantFeature: 'reports'
      }
    },
    
    // Forgot Password (Guest only)
    {
      path: '/forgot-password',
      name: 'forgot-password',
      component: () => import('@/features/auth/views/ForgotPasswordView.vue'),
      beforeEnter: requireGuest,
      meta: {
        title: 'Forgot Password',
        layout: 'auth'
      }
    },
    // Reset Password (Guest only)
    {
      path: '/reset-password',
      name: 'reset-password',
      component: () => import('@/features/auth/views/ResetPasswordView.vue'),
      beforeEnter: requireGuest,
      meta: {
        title: 'Reset Password',
        layout: 'auth'
      }
    },
    
    // System Administration Routes (New Role-Based Navigation)
    {
      path: '/admin/operations-center',
      name: 'operations-center-dashboard',
      component: () => import('@/features/admin/views/OperationsCenterDashboard.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Operations Center',
        requiresAuth: true
      }
    },
    {
      path: '/system/overview',
      name: 'system-overview',
      component: () => import('@/features/admin/views/SystemOverviewView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'System Overview',
        requiresAuth: true
      }
    },
    {
      path: '/system/platform-intelligence',
      name: 'platform-intelligence',
      component: () => import('@/features/admin/views/PlatformIntelligenceDashboard.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Platform Intelligence',
        requiresAuth: true
      }
    },
    {
      path: '/system/workflow-definitions',
      name: 'workflow-definitions',
      component: () => import('@/features/admin/views/WorkflowDefinitionsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Workflow Definitions',
        requiresAdmin: true
      }
    },
    {
      path: '/system/users',
      name: 'system-users',
      component: () => import('@/features/users/views/UserListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'System Users',
        requiresAuth: true
      }
    },
    {
      path: '/system/roles',
      name: 'system-roles',
      component: () => import('@/features/roles/views/RoleListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'System Roles',
        requiresAuth: true
      }
    },
    {
      path: '/system/tenant-statistics',
      name: 'tenant-statistics',
      component: () => import('@/features/tenants/views/TenantManagementView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Tenant Statistics',
        requiresAuth: true
      }
    },
    {
      path: '/system/access-audit',
      name: 'access-audit',
      component: () => import('@/features/security/views/SecurityDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Access Audit',
        requiresAuth: true
      }
    },
    {
      path: '/system/platform-usage',
      name: 'platform-usage',
      component: () => import('@/features/dashboard/views/DashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Platform Usage',
        requiresAuth: true
      }
    },
    {
      path: '/system/tenant-health',
      name: 'tenant-health',
      component: () => import('@/features/tenants/views/TenantManagementView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Tenant Health',
        requiresAuth: true
      }
    },
    {
      path: '/system/performance',
      name: 'system-performance',
      component: () => import('@/features/dashboard/views/DashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'System Performance',
        requiresAuth: true
      }
    },
    {
      path: '/system/security-center',
      name: 'security-center',
      component: () => import('@/features/admin/views/SecurityComplianceDashboard.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Security & Compliance',
        requiresAuth: true
      }
    },
    {
      path: '/system/config',
      name: 'platform-config',
      component: () => import('@/features/admin/views/ControlPlaneConfigView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Platform Configuration',
        requiresAuth: true
      }
    },
    {
      path: '/system/reports',
      name: 'system-reports',
      component: () => import('@/features/reports/views/ReportsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'System Reports',
        requiresAuth: true
      }
    },
    {
      // Retired by the regulatory L1 cutover — the country editor now lives in the
      // Country profiles tab of the unified control-plane config surface.
      path: '/system/country-payment-defaults',
      name: 'country-payment-defaults',
      redirect: { name: 'platform-config', query: { tab: 'countries' } }
    },

    // Agency Administration Routes
    {
      // Old agency dashboard retired — redirect to the new Agency Overview.
      path: '/agency',
      name: 'agency-dashboard',
      redirect: { name: 'agency-overview' }
    },
    {
      path: '/agency/overview',
      name: 'agency-overview',
      component: () => import('@/features/home/views/OverviewView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Agency Overview',
        requiresAuth: true
      }
    },
    {
      path: '/agency/my-work',
      name: 'agency-my-work',
      component: () => import('@/features/home/views/MyWorkView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'My Work',
        requiresAuth: true
      }
    },
    {
      // Agency-owner approval of proforma terms that differ from the agency defaults.
      // Opened from My Work approval items (link_entity_type "prospect").
      path: '/agency/my-work/approvals/prospects/:prospectId',
      name: 'lease-approval-prospect',
      component: () => import('@/features/leases/views/LeaseApprovalView.vue'),
      beforeEnter: requirePermission('leases', 'approve_terms'),
      meta: {
        title: 'Approve lease terms',
        requiresAuth: true,
        requiresPermission: { resource: 'leases', action: 'approve_terms' },
        fallbackRoute: 'agency-my-work'
      }
    },
    {
      path: '/agency/property-owners',
      name: 'agency-property-owners',
      component: () => import('@/features/owners/views/OwnerListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owners',
        requiresAuth: true
      }
    },
    {
      path: '/agency/properties',
      name: 'agency-properties',
      component: () => import('@/features/properties/views/PropertyListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Properties',
        requiresAuth: true
      }
    },
    {
      path: '/agency/properties/rental',
      name: 'agency-properties-rental',
      component: () => import('@/features/properties/views/PropertyListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Rental Properties',
        requiresAuth: true
      }
    },
    {
      path: '/agency/properties/sale',
      name: 'agency-properties-sale',
      component: () => import('@/features/properties/views/PropertyListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Sale Properties',
        requiresAuth: true
      }
    },
    // Prospect Management Routes — independent / self-contained (proposal §2);
    // NOT a workspace tab. Reachable from the Leasing sidebar shortcut.
    {
      path: '/prospects',
      name: 'prospects',
      component: () => import('@/features/prospects/views/ProspectListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Prospects',
        requiresAuth: true
      }
    },
    {
      path: '/prospects/:id',
      name: 'prospect-detail',
      component: () => import('@/features/prospects/views/ProspectDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Prospect Details',
        requiresAuth: true
      }
    },
    // Redirect old routes
    {
      path: '/agency/prospects',
      redirect: '/prospects'
    },
    {
      path: '/agency/renters',
      name: 'agency-renters',
      component: () => import('@/features/renters/views/RenterDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Renters',
        requiresAuth: true
      }
    },
    {
      path: '/agency/renters/screening',
      name: 'agency-renters-screening',
      component: () => import('@/features/renters/views/RenterDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Applicant Screening',
        requiresAuth: true
      }
    },
    {
      path: '/agency/renters/onboarding',
      name: 'agency-renters-onboarding',
      component: () => import('@/features/onboarding/views/TenantOnboardingView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Renter Onboarding',
        requiresAuth: true
      }
    },
    {
      path: '/agency/renters/active',
      name: 'agency-renters-active',
      component: () => import('@/features/renters/views/RenterDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Active Renters',
        requiresAuth: true
      }
    },
    {
      path: '/agency/renters/offboarding',
      name: 'agency-renters-offboarding',
      component: () => import('@/features/renters/views/RenterDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Renter Offboarding',
        requiresAuth: true
      }
    },
    {
      path: '/agency/operations',
      name: 'agency-operations',
      component: () => import('@/features/dashboard/views/DashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Operations',
        requiresAuth: true
      }
    },
    {
      path: '/agency/operations/staff',
      name: 'agency-operations-staff',
      component: () => import('@/features/users/views/UserListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Staff Management',
        requiresAuth: true
      }
    },
    {
      path: '/agency/operations/analytics',
      name: 'agency-operations-analytics',
      component: () => import('@/features/dashboard/views/DashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Performance Analytics',
        requiresAuth: true
      }
    },
    {
      // Consolidated into the Insights Reports home (kept as a redirect for bookmarks)
      path: '/agency/operations/reports',
      name: 'agency-operations-reports',
      redirect: { name: 'insights-reports' },
      meta: {
        title: 'Operations Reports',
        requiresAuth: true,
        requiresPermission: { resource: 'agency_financials', action: 'view' }
      }
    },
    {
      path: '/agency/owner-dashboard',
      name: 'owner-dashboard',
      component: () => import('@/features/owners/views/OwnerListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owner Dashboard',
        requiresAuth: true
      }
    },
    {
      path: '/agency/owner-agreements',
      name: 'owner-agreements',
      component: () => import('@/features/agreements/views/AgreementListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owner Agreements',
        requiresAuth: true
      }
    },
    {
      path: '/agency/bulk-financial',
      name: 'bulk-financial-processing',
      component: () => import('@/features/financial/views/FinancialDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Bulk Financial Processing',
        requiresAuth: true
      }
    },
    {
      path: '/agency/team',
      name: 'team-management',
      component: () => import('@/features/users/views/UserListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Team Management',
        requiresAuth: true
      }
    },
    {
      path: '/agency/customer-experience',
      name: 'customer-experience',
      component: () => import('@/features/communication/views/CommunicationCenterView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Customer Experience',
        requiresAuth: true
      }
    },
    {
      // Consolidated into the Insights Reports home (kept as a redirect for bookmarks)
      path: '/agency/multi-owner-reports',
      name: 'multi-owner-reports',
      redirect: { name: 'insights-reports' },
      meta: {
        title: 'Multi-Owner Reports',
        requiresAuth: true,
        requiresPermission: { resource: 'agency_financials', action: 'view' }
      }
    },

    // Agency Maintenance Management Routes
    {
      path: '/agency/maintenance',
      name: 'agency-maintenance-dashboard',
      component: () => import('@/features/maintenance/views/MaintenanceDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Maintenance Dashboard',
        requiresAuth: true
      }
    },
    {
      path: '/agency/maintenance/requests',
      name: 'agency-maintenance-requests',
      component: () => import('@/features/maintenance/views/MaintenanceRequestListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Maintenance Requests',
        requiresAuth: true
      }
    },
    {
      path: '/agency/maintenance/requests/new',
      name: 'agency-maintenance-request-create',
      component: () => import('@/features/maintenance/views/CreateMaintenanceRequestView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Create Maintenance Request',
        requiresAuth: true
      }
    },
    {
      path: '/agency/maintenance/requests/:id',
      name: 'agency-maintenance-request-detail',
      component: () => import('@/features/maintenance/views/MaintenanceRequestDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Maintenance Request Details',
        requiresAuth: true
      }
    },
    {
      path: '/agency/maintenance/contractors',
      name: 'agency-maintenance-contractors',
      component: () => import('@/features/maintenance/views/ContractorListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Contractor Management',
        requiresAuth: true
      }
    },

    // Owner Portal Routes (canonical /owner/* paths)
    {
      path: '/owner/dashboard',
      name: 'owner-portal-home',
      component: () => import('@/features/owners/views/OwnerDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.portal.home',
        requiresAuth: true
      }
    },
    {
      path: '/owner/properties',
      name: 'owner-portal-properties',
      component: () => import('@/features/owners/views/OwnerPropertiesView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.properties.title',
        requiresAuth: true
      }
    },
    {
      path: '/owner/properties/:id',
      name: 'owner-portal-property-detail',
      component: () => import('@/features/owners/views/OwnerPropertyDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.propertyDetail.title',
        requiresAuth: true
      }
    },
    {
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.portal.taxCenter',
        requiresAuth: true
      }
    },
    {
      path: '/owner/maintenance',
      name: 'owner-maintenance',
      component: () => import('@/features/owners/views/OwnerMaintenanceView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.portal.maintenanceTitle',
        requiresAuth: true
      }
    },

    {
      path: '/owner/annual-statement',
      name: 'owner-annual-statement',
      component: () => import('@/features/owners/components/reports/AnnualStatement.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.reports.annualStatement.title',
        requiresAuth: true
      }
    },

    {
      path: '/owner/announcements',
      name: 'owner-portal-announcements',
      component: () => import('@/features/owners/views/OwnerAnnouncementsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.portal.announcements',
        requiresAuth: true
      }
    },
    {
      path: '/owner/payments',
      name: 'owner-portal-payments',
      component: () => import('@/features/owners/views/OwnerPaymentsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.portal.paymentsTitle',
        requiresAuth: true
      }
    },
    {
      path: '/owner/documents',
      name: 'owner-documents',
      component: () => import('@/features/owners/views/OwnerDocumentsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.portal.documentsTitle',
        requiresAuth: true
      }
    },
    {
      path: '/owner/messages',
      name: 'owner-messages',
      component: () => import('@/features/owners/views/OwnerMessagesView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.portal.messagesTitle',
        requiresAuth: true
      }
    },
    {
      path: '/owner/settings',
      name: 'owner-settings',
      component: () => import('@/features/owners/views/OwnerPortalSettingsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.portal.settings.title',
        requiresAuth: true
      }
    },
    {
      path: '/owner/finances',
      name: 'owner-finances',
      component: () => import('@/features/owners/views/OwnerFinancesView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.finances.title',
        requiresAuth: true
      }
    },
    {
      path: '/owner/tax-center',
      name: 'owner-portal-tax-center',
      component: () => import('@/features/owners/views/OwnerTaxCenterView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.portal.taxCenter',
        requiresAuth: true
      }
    },

    {
      path: '/owner/statements',
      name: 'owner-portal-statements',
      component: () => import('@/features/owners/views/OwnerPortalStatementsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'owner.portal.myStatements.title',
        requiresAuth: true
      }
    },

    // Legacy /my/* redirects — kept for backward compatibility
    { path: '/my/overview', redirect: '/owner/dashboard' },
    { path: '/my/payments', redirect: '/owner/payments' },
    { path: '/my/documents', redirect: '/owner/documents' },
    { path: '/my/messages', redirect: '/owner/messages' },
    { path: '/my/announcements', redirect: '/owner/announcements' },
    { path: '/my/properties', redirect: '/owner/properties' },
    { path: '/my/property-performance', redirect: '/owner/properties' },
    { path: '/my/maintenance', redirect: '/owner/maintenance' },
    { path: '/my/financial-summary', redirect: '/owner/finances' },
    { path: '/my/statements', redirect: '/owner/payments' },
    { path: '/my/tax-center', redirect: '/owner/tax-center' },
    { path: '/my/tax-notices', redirect: '/owner/tax-center' },
    { path: '/my/tax-payments', redirect: '/owner/tax-center' },
    { path: '/my/tax-reports', redirect: '/owner/tax-center' },

    // Property Manager Routes
    {
      path: '/property-manager/overview',
      name: 'property-overview',
      component: () => import('@/features/properties/views/PropertyListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Property Overview',
        requiresAuth: true
      }
    },
    {
      path: '/property-manager/properties',
      name: 'properties-dashboard',
      component: () => import('@/features/properties/views/PropertyListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Properties Dashboard',
        requiresAuth: true
      }
    },
    {
      path: '/property-manager/property-performance',
      name: 'property-performance',
      component: () => import('@/features/properties/views/PropertyDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Property Performance',
        requiresAuth: true
      }
    },
    {
      path: '/property-manager/maintenance',
      name: 'maintenance-overview',
      component: () => import('@/features/properties/views/PropertyDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Maintenance Overview',
        requiresAuth: true
      }
    },
    {
      path: '/property-manager/owner-relationships',
      name: 'owner-relationships',
      component: () => import('@/features/owners/views/OwnerListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owner Relationships',
        requiresAuth: true
      }
    },
    {
      path: '/property-manager/financial-summary',
      name: 'financial-summary',
      component: () => import('@/features/financial/views/FinancialDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Financial Summary',
        requiresAuth: true
      }
    },

    // Financial Manager Routes
    {
      path: '/financial/overview',
      name: 'financial-overview',
      component: () => import('@/features/financial/views/FinancialManagerDashboard.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Financial Overview',
        requiresAuth: true
      }
    },
    {
      // Owner payouts are prepared in the Payment Center.
      path: '/financial/process-payments',
      name: 'process-payments',
      redirect: { name: 'payment-center' }
    },
    {
      // Owner payouts are prepared in the Payment Center.
      path: '/financial/batch-operations',
      name: 'batch-operations',
      redirect: { name: 'payment-center' }
    },
    {
      path: '/financial/transfer-management',
      name: 'transfer-management',
      component: () => import('@/features/financial/views/TransferOrdersView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Transfer Management',
        requiresAuth: true
      }
    },
    {
      // Consolidated into the Insights Reports home (kept as a redirect for bookmarks)
      path: '/financial/reports',
      name: 'financial-reports',
      redirect: { name: 'insights-reports' },
      meta: {
        title: 'Financial Reports',
        requiresAuth: true,
        requiresPermission: { resource: 'agency_financials', action: 'view' }
      }
    },

    // Tenant/Renter Routes - Migration: redirect old tenant routes to new renter routes
    {
      path: '/tenant/dashboard',
      name: 'tenant-dashboard',
      redirect: { name: 'renter-dashboard' },
      meta: {
        title: 'Redirecting to Renter Dashboard',
        deprecated: true
      }
    },
    {
      path: '/renter/dashboard',
      name: 'renter-dashboard',
      component: () => import('@/features/renters/views/RenterDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'My Home Dashboard',
        requiresAuth: true
      }
    },
    {
      path: '/tenant/pay-rent',
      name: 'pay-rent',
      redirect: { name: 'renter-invoices' },
      meta: {
        title: 'Redirecting to Renter Payment',
        deprecated: true
      }
    },
    {
      path: '/tenant/submit-maintenance',
      name: 'submit-maintenance',
      redirect: { name: 'renter-maintenance-request' },
      meta: {
        title: 'Redirecting to Renter Maintenance',
        deprecated: true
      }
    },
    // DEPRECATED: Essential old tenant routes kept active but redirecting to appropriate renter equivalents
    {
      path: '/tenant/upload-document',
      name: 'upload-document',
      redirect: { name: 'settings' },
      meta: {
        title: 'Redirecting to Settings',
        deprecated: true
      }
    },
    {
      path: '/tenant/notifications',
      name: 'tenant-notifications',
      redirect: { name: 'notification-center' },
      meta: {
        title: 'Redirecting to Notification Center',
        deprecated: true
      }
    },
    {
      path: '/tenant/contact-manager',
      name: 'contact-manager',
      redirect: { name: 'dashboard' },
      meta: {
        title: 'Redirecting to Dashboard',
        deprecated: true
      }
    },
    {
      path: '/tenant/make-payment',
      name: 'make-payment',
      redirect: { name: 'renter-invoices' },
      meta: {
        title: 'Redirecting to Renter Payment',
        deprecated: true
      }
    },
    // Missing payment and property routes - temporary redirects
    {
      path: '/payment-history',
      name: 'payment-history',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    {
      path: '/lease-balance',
      name: 'lease-balance',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    {
      path: '/payment-methods',
      name: 'payment-methods',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    {
      path: '/property-details',
      name: 'property-details',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    {
      path: '/lease-information',
      name: 'lease-information',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    {
      path: '/property-handbook',
      name: 'property-handbook',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    {
      path: '/lease-agreement',
      name: 'lease-agreement',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    {
      path: '/uploaded-documents',
      name: 'uploaded-documents',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    {
      path: '/property-documents',
      name: 'property-documents',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    {
      path: '/maintenance-status',
      name: 'maintenance-status',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    {
      path: '/property-notices',
      name: 'property-notices',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    {
      path: '/communication-history',
      name: 'communication-history',
      redirect: { name: 'dashboard' },
      meta: { title: 'Redirecting to Dashboard', deprecated: true }
    },
    // DEPRECATED: Additional old tenant routes - commented out during renter migration
    /*
    {
      path: '/tenant/payment-history',
      name: 'payment-history',
      component: () => import('@/features/financial/views/StatementsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Payment History',
        requiresAuth: true
      }
    },
    {
      path: '/tenant/lease-balance',
      name: 'lease-balance',
      component: () => import('@/features/agreements/views/AgreementListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Lease Balance',
        requiresAuth: true
      }
    },
    {
      // Renters manage their payment methods in the renter portal.
      path: '/tenant/payment-methods',
      name: 'payment-methods',
      redirect: { name: 'renter-payment-methods' }
    },
    {
      path: '/tenant/property-details',
      name: 'property-details',
      component: () => import('@/features/properties/views/PropertyDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Property Details',
        requiresAuth: true
      }
    },
    {
      path: '/tenant/lease-information',
      name: 'lease-information',
      component: () => import('@/features/agreements/views/AgreementDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Lease Information',
        requiresAuth: true
      }
    },
    {
      path: '/tenant/property-handbook',
      name: 'property-handbook',
      component: () => import('@/features/properties/views/PropertyDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Property Handbook',
        requiresAuth: true
      }
    },
    {
      path: '/tenant/lease-agreement',
      name: 'lease-agreement',
      component: () => import('@/features/agreements/views/AgreementDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Lease Agreement',
        requiresAuth: true
      }
    },
    {
      path: '/tenant/uploaded-documents',
      name: 'uploaded-documents',
      component: () => import('@/features/settings/views/SettingsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Uploaded Documents',
        requiresAuth: true
      }
    },
    {
      path: '/tenant/property-documents',
      name: 'property-documents',
      component: () => import('@/features/properties/views/PropertyDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Property Documents',
        requiresAuth: true
      }
    },
    {
      path: '/tenant/maintenance-status',
      name: 'maintenance-status',
      component: () => import('@/features/properties/views/PropertyDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Maintenance Status',
        requiresAuth: true
      }
    },
    {
      path: '/tenant/property-notices',
      name: 'property-notices',
      component: () => import('@/features/notifications/views/NotificationCenterView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Property Notices',
        requiresAuth: true
      }
    },
    {
      path: '/tenant/communication-history',
      name: 'communication-history',
      component: () => import('@/features/communication/views/CommunicationCenterView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Communication History',
        requiresAuth: true
      }
    },
    */

    // F2a Collections workspace — read-only incoming-payments view with
    // header KPIs and a derived clearance_state per row
    // (GET /api/v1/collections, permission collections:view).
    {
      path: '/collections',
      name: 'collections',
      component: () => import('@/features/financial/views/CollectionsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Collections',
        requiresAuth: true
      }
    },

    {
      // Arrears (Impayés) case queue — renters behind on payments, aggregated
      // from overdue invoices (GET /api/v1/arrears, gated collections:view).
      path: '/arrears',
      name: 'arrears',
      component: () => import('@/features/financial/views/ArrearsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Arrears',
        requiresAuth: true
      }
    },

    {
      // Move-ins / Move-outs operations workspace — lease handover lifecycle +
      // artifacts (GET /api/v1/move-events, gated move:view).
      path: '/move-events',
      name: 'move-events',
      component: () => import('@/features/operations/views/MoveEventsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Move-ins / Move-outs',
        requiresAuth: true
      }
    },

    // Financial Control Center cockpit (Build 2,
    // docs/proposals/agency/finance-control-center-and-clearance.md §4) —
    // single-call monthly collection-to-disbursement cycle view
    // (GET /api/v1/reporting/control-center). The WHOLE response is gated
    // server-side on financial:view (403, not a degraded 200).
    {
      path: '/control-center',
      name: 'control-center',
      component: () => import('@/features/financial/views/ControlCenterView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Financial Control Center',
        requiresAuth: true
      }
    },

    // Unified Statements workspace (owner + renter statements) — step 3 of
    // docs/proposals/agency/renter-statements-and-document-culture.md §6.
    {
      path: '/statements',
      name: 'statements-workspace',
      component: () => import('@/features/financial/views/StatementsWorkspaceView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Statements',
        requiresAuth: true
      }
    },

    // Owner-specific parameterized routes (for agency admin navigation)
    {
      path: '/owners/:ownerId/properties',
      name: 'owner-properties',
      component: () => import('@/features/properties/views/PropertyListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owner Properties',
        requiresAuth: true
      }
    },
    {
      path: '/owners/:ownerId/financials',
      name: 'owner-financials',
      component: () => import('@/features/financial/views/FinancialDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owner Financials',
        requiresAuth: true
      }
    },
    {
      // The owner's statements live on the owner details Statements tab.
      path: '/owners/:id/statements',
      name: 'owner-statements',
      redirect: (to) => ({ name: 'owners-detail', params: { id: to.params.id }, query: { tab: 'statements' } })
    },
    {
      path: '/owners/:id/statements/preview',
      name: 'owner-statement-preview',
      component: () => import('@/features/owners/views/OwnerStatementPreviewView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Statement Preview',
        requiresAuth: true
      }
    },
    {
      path: '/owners/:ownerId/statements/:statementId',
      name: 'owner-statement-detail',
      component: () => import('@/features/owners/views/OwnerStatementDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Statement Details',
        requiresAuth: true
      }
    },
    {
      path: '/owners/:id/statements/:statement_id/review',
      name: 'owner-statement-review',
      component: () => import('@/features/owners/views/OwnerStatementReviewView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Review Statement',
        requiresAuth: true
      }
    },
    {
      path: '/owners/:ownerId/tax-center',
      name: 'owner-tax-center',
      component: () => import('@/features/property-tax/views/PropertyTaxDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owner Tax Center',
        requiresAuth: true
      }
    },
    {
      path: '/owners/:ownerId/reports',
      name: 'owner-reports',
      component: () => import('@/features/reports/views/ReportsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owner Reports',
        requiresAuth: true
      }
    },
    {
      path: '/owners/:ownerId/financial-summary',
      name: 'owner-financial-summary',
      component: () => import('@/features/financial/views/FinancialDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owner Financial Summary',
        requiresAuth: true
      }
    },
    {
      path: '/owners/:ownerId/tax-status',
      name: 'owner-tax-status',
      component: () => import('@/features/property-tax/views/PropertyTaxDashboardView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Owner Tax Status',
        requiresAuth: true
      }
    },
    {
      // An owner's statements and payment history live on the owner details Statements tab.
      path: '/owners/:ownerId/payment-history',
      name: 'owner-payment-history',
      redirect: (to) => ({ name: 'owners-detail', params: { id: to.params.ownerId }, query: { tab: 'statements' } })
    },

    // Phase 4: Renter Management Routes (NEW)
    {
      path: '/renters',
      name: 'renters',
      redirect: { name: 'leasing-renters' }
    },
    {
      path: '/renters/create',
      name: 'renters-create',
      component: () => import('@/features/renters/views/RenterCreateView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Add Renter',
        requiresAuth: true
      }
    },
    {
      path: '/renters/:id',
      name: 'renters-detail',
      component: () => import('@/features/renters/views/RenterDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Renter Details',
        requiresAuth: true
      }
    },
    {
      path: '/renters/:id/edit',
      name: 'renters-edit',
      component: () => import('@/features/renters/views/RenterEditView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Edit Renter',
        requiresAuth: true
      }
    },
    {
      // Agency-side computed Renter Account Statement (the cumulative
      // ledger) — deep-linked from the Statements workspace's renter rows
      // (optionally scoped with ?lease_id=) and from the renter detail page.
      path: '/renters/:id/account-statement',
      name: 'renter-account-statement-detail',
      component: () => import('@/features/renters/views/RenterAccountStatementView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Renter Account Statement',
        requiresAuth: true
      }
    },
    {
      path: '/renters/screening',
      name: 'renter-screening',
      component: () => import('@/features/renters/views/RenterScreeningView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Applicant Screening',
        requiresAuth: true
      }
    },
    {
      path: '/renters/onboarding',
      name: 'renter-onboarding',
      component: () => import('@/features/onboarding/views/TenantOnboardingView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Renter Onboarding',
        requiresAuth: true
      }
    },
    {
      path: '/renters/active',
      name: 'active-renters',
      component: () => import('@/features/renters/views/ActiveRentersView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Active Renters',
        requiresAuth: true
      }
    },
    {
      path: '/renters/offboarding',
      name: 'renter-offboarding',
      component: () => import('@/features/renters/views/RenterOffboardingView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Renter Offboarding',
        requiresAuth: true
      }
    },

    // Phase 4: Operations Management Routes (NEW)
    {
      path: '/operations/staff',
      name: 'staff-management',
      component: () => import('@/features/operations/views/StaffManagementView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Staff Management',
        requiresAuth: true
      }
    },
    {
      path: '/operations/analytics',
      name: 'performance-analytics',
      component: () => import('@/features/operations/views/PerformanceAnalyticsView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Performance Analytics',
        requiresAuth: true
      }
    },

    // ---------------------------------------------------------------------------
    // Expenses module
    // ---------------------------------------------------------------------------
    {
      path: '/expenses',
      name: 'expenses-list',
      component: () => import('@/features/expenses/views/ExpenseListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Expenses',
        requiresAuth: true,
        requiredPermission: 'expenses:read'
      }
    },
    {
      path: '/expenses/new',
      name: 'expenses-new',
      component: () => import('@/features/expenses/views/RecordExpenseView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Record Expense',
        requiresAuth: true,
        requiredPermission: 'expenses:write'
      }
    },
    {
      path: '/expenses/:id',
      name: 'expenses-detail',
      component: () => import('@/features/expenses/views/ExpenseDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Expense Details',
        requiresAuth: true,
        requiredPermission: 'expenses:read'
      }
    },
    // ---------------------------------------------------------------------------
    // Vendors module
    // ---------------------------------------------------------------------------
    {
      path: '/vendors',
      name: 'vendors-list',
      component: () => import('@/features/expenses/views/VendorListView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Vendors',
        requiresAuth: true,
        requiredPermission: 'expenses:read'
      }
    },
    {
      path: '/vendors/:id',
      name: 'vendors-detail',
      component: () => import('@/features/expenses/views/VendorDetailView.vue'),
      beforeEnter: requireAuth,
      meta: {
        title: 'Vendor Details',
        requiresAuth: true,
        requiredPermission: 'expenses:read'
      }
    },

    // ---------------------------------------------------------------------------
    // Insights — Reports home (agency roll-up reports; owner and tax reports are
    // linked from it). Canonical address /insights/reports/*, gated by
    // insights:view. The legacy /analytics/reports/* addresses stay as
    // redirects (same route names) so bookmarks and name-based links keep working.
    // ---------------------------------------------------------------------------
    {
      path: '/insights/reports',
      name: 'insights-reports',
      component: () => import('@/features/reports/views/ReportsListView.vue'),
      beforeEnter: requirePermission('insights', 'view'),
      meta: {
        requiresAuth: true,
        title: 'Reports',
        requiresPermission: { resource: 'insights', action: 'view' },
        fallbackRoute: 'dashboard'
      }
    },
    {
      path: '/insights/reports/submit',
      name: 'insights-reports-submit',
      component: () => import('@/features/reports/views/SubmitReportView.vue'),
      beforeEnter: requirePermission('insights', 'view'),
      meta: {
        requiresAuth: true,
        title: 'Submit Report',
        requiresPermission: { resource: 'insights', action: 'view' },
        fallbackRoute: 'dashboard'
      }
    },
    {
      path: '/insights/reports/:id',
      name: 'insights-reports-detail',
      component: () => import('@/features/reports/views/ReportDetailView.vue'),
      beforeEnter: requirePermission('insights', 'view'),
      meta: {
        requiresAuth: true,
        title: 'Report Details',
        requiresPermission: { resource: 'insights', action: 'view' },
        fallbackRoute: 'dashboard'
      },
      props: true
    },
    {
      path: '/analytics/reports',
      name: 'analytics-reports',
      redirect: (to) => ({ name: 'insights-reports', query: to.query }),
      meta: {
        requiresAuth: true,
        title: 'Reports',
        requiresPermission: { resource: 'insights', action: 'view' }
      }
    },
    {
      path: '/analytics/reports/submit',
      name: 'analytics-reports-submit',
      redirect: (to) => ({ name: 'insights-reports-submit', query: to.query }),
      meta: {
        requiresAuth: true,
        title: 'Submit Report',
        requiresPermission: { resource: 'insights', action: 'view' }
      }
    },
    {
      path: '/analytics/reports/:id',
      name: 'analytics-reports-detail',
      redirect: (to) => ({
        name: 'insights-reports-detail',
        params: { id: to.params.id },
        query: to.query
      }),
      meta: {
        requiresAuth: true,
        title: 'Report Details',
        requiresPermission: { resource: 'insights', action: 'view' }
      }
    },

    // 404 Not Found
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('@/views/NotFoundView.vue'),
      meta: {
        title: 'Page Not Found'
      }
    }
  ]
})

// Global navigation guard to initialize auth state and tenant context
router.beforeEach(async (to, from, next) => {
  // Tell apiClient whether this route requires auth so its 401 handler
  // knows whether to redirect to /login or stay on the current page.
  setCurrentRouteRequiresAuth(to.meta.requiresAuth !== false)

  const authStore = useAuthStore()

  // Initialize auth state on first navigation if not already initialized
  if (!authStore.isInitialized) {
    try {
      await authStore.initialize()
    } catch (error) {
      console.warn('Failed to initialize auth state:', error)
      // Don't block navigation on initialization failure
    }
  }

  // Apply tenant guard for authenticated routes
  await tenantGuard(to, from, next)
})

// Global after hook to update page title
router.afterEach((to) => {
  const rawTitle = to.meta.title as string || 'MAAGI'
  // Resolve i18n key paths (e.g. 'owner.portal.messagesTitle') to their translated value.
  // Plain strings that are not registered keys are returned as-is by t().
  const title = i18n.global.te(rawTitle) ? i18n.global.t(rawTitle) : rawTitle
  document.title = `${title} - MAAGI Real Estate Management`
})

export default router
// HMR poke at Fri Jun 19 12:29:15 PDT 2026
