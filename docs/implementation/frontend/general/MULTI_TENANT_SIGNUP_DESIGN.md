# 🏢 Multi-Tenant Self-Service Signup Design Proposal

## 📋 **Executive Summary**

This proposal outlines a comprehensive self-service signup system for MAAGI's multi-tenant property management platform. The design supports three distinct user flows:

1. **Property Management Agencies** - Create new tenant organizations
2. **Property Owners** - Join existing agencies or create their own
3. **Renters/Tenants** - Join existing agencies for payments and maintenance requests

## 🎯 **Business Requirements**

### **User Types & Relationships**
```
Agency (Tenant Organization)
├── Agency Admin (Creator)
├── Property Managers
├── Property Owners
└── Renters/Tenants
```

### **Signup Flows**
1. **Agency Registration** - New agencies can self-register
2. **Owner Registration** - Can join agencies or create their own
3. **Renter Registration** - Must join existing agencies

## 🎨 **User Experience Design**

### **1. Landing Page Enhancement**
```
Current Login Page → Enhanced Welcome Page
├── Sign In (Existing Users)
├── Get Started (New Users)
│   ├── I'm a Property Management Agency
│   ├── I'm a Property Owner
│   └── I'm a Renter/Tenant
```

### **2. Multi-Step Signup Wizard**

#### **Step 1: User Type Selection**
```
┌─────────────────────────────────────────┐
│  🏢 Property Management Agency          │
│  Start managing properties for clients  │
│  ✓ Create organization                  │
│  ✓ Invite team members                  │
│  ✓ Add properties and owners            │
└─────────────────────────────────────────┘

┌─────────────────────────────────────────┐
│  🏠 Property Owner                      │
│  Manage your properties                 │
│  ✓ Join existing agency or create own   │
│  ✓ Add your properties                  │
│  ✓ Manage tenants                       │
└─────────────────────────────────────────┘

┌─────────────────────────────────────────┐
│  🏡 Renter/Tenant                       │
│  Pay rent and submit maintenance        │
│  ✓ Find your property management agency │
│  ✓ Access payment portal               │
│  ✓ Submit maintenance requests          │
└─────────────────────────────────────────┘
```

#### **Step 2: Account Creation**
- Personal information (name, email, phone)
- Password setup with strength validation
- Terms and conditions acceptance

#### **Step 3: Organization Setup** (Varies by user type)

**For Agencies:**
- Agency name and description
- Business license information
- Contact information
- Service areas (geographic)
- Subscription plan selection

**For Property Owners:**
- Choose: Join existing agency OR Create own agency
- If joining: Agency search and request access
- If creating: Mini agency setup

**For Renters:**
- Agency selection (search by name/code)
- Property identification
- Lease information verification

#### **Step 4: Verification & Approval**
- Email verification
- Agency approval process (if joining existing)
- Welcome and next steps

## 🔧 **Technical Implementation**

### **New Components Structure**
```
src/features/auth/
├── views/
│   ├── SignupLandingView.vue          # User type selection
│   ├── AgencySignupView.vue           # Agency registration
│   ├── OwnerSignupView.vue            # Owner registration  
│   ├── RenterSignupView.vue           # Renter registration
│   └── SignupSuccessView.vue          # Success confirmation
├── components/
│   ├── UserTypeSelector.vue           # User type cards
│   ├── AgencySignupForm.vue          # Multi-step agency form
│   ├── OwnerSignupForm.vue           # Owner-specific form
│   ├── RenterSignupForm.vue          # Renter-specific form
│   ├── AgencySearcher.vue            # Find agency component
│   ├── SubscriptionSelector.vue      # Plan selection
│   └── SignupWizard.vue              # Wizard wrapper
└── composables/
    ├── useSignupWizard.ts            # Wizard state management
    ├── useAgencySearch.ts            # Agency lookup
    └── useSignupValidation.ts        # Form validation
```

### **API Endpoints Required**
```
POST /api/v1/auth/signup/agency         # Create new agency
POST /api/v1/auth/signup/owner          # Owner registration
POST /api/v1/auth/signup/renter         # Renter registration
GET  /api/v1/agencies/search            # Search agencies
POST /api/v1/agencies/:id/join-request  # Request to join agency
GET  /api/v1/agencies/:id/verify        # Verify agency code
POST /api/v1/auth/verify-email          # Email verification
GET  /api/v1/subscription-plans         # Available plans
```

### **Data Models**

#### **Agency Registration**
```typescript
interface AgencySignupRequest {
  // Personal Info
  firstName: string
  lastName: string
  email: string
  phone: string
  password: string
  
  // Agency Info
  agencyName: string
  agencyDescription?: string
  businessLicense?: string
  website?: string
  
  // Contact Info
  businessAddress: Address
  businessPhone: string
  businessEmail: string
  
  // Service Areas
  serviceAreas: string[]
  
  // Subscription
  subscriptionPlanId: string
  billingAddress?: Address
}
```

#### **Owner Registration**
```typescript
interface OwnerSignupRequest {
  // Personal Info
  firstName: string
  lastName: string
  email: string
  phone: string
  password: string
  
  // Organization Choice
  organizationType: 'join_agency' | 'create_agency'
  
  // If joining agency
  agencyId?: string
  agencyCode?: string
  joinReason?: string
  
  // If creating agency
  agencyInfo?: {
    name: string
    description?: string
    address: Address
  }
}
```

#### **Renter Registration**
```typescript
interface RenterSignupRequest {
  // Personal Info
  firstName: string
  lastName: string
  email: string
  phone: string
  password: string
  
  // Agency & Property
  agencyId: string
  agencyCode?: string
  propertyAddress?: string
  leaseStartDate?: string
  moveInDate?: string
  
  // Verification
  landlordEmail?: string
  referenceCode?: string
}
```

## 🎨 **UI/UX Mockups**

### **1. Enhanced Login Page**
```vue
<!-- Add signup option to existing login -->
<div class="text-center mt-6">
  <p class="text-sm text-gray-600">
    New to MAAGI?
    <router-link
      :to="{ name: 'signup' }"
      class="font-medium text-indigo-600 hover:text-indigo-500"
    >
      Get Started
    </router-link>
  </p>
</div>
```

### **2. User Type Selection Page**
- Large, visual cards for each user type
- Clear value propositions
- Progressive disclosure of features
- Mobile-responsive design

### **3. Multi-Step Forms**
- Progress indicator at top
- Form validation with real-time feedback
- Back/Next navigation
- Save progress capability
- Clear error states

### **4. Agency Search Interface**
- Search by name, city, or agency code
- List view with agency details
- Request access buttons
- "Can't find your agency?" option

## 🔐 **Security & Verification**

### **Email Verification**
- Required for all signups
- Unique verification tokens
- Expiration handling
- Resend capability

### **Agency Verification**
- Admin approval for join requests
- Business license validation
- Identity verification for agencies
- Fraud prevention measures

### **Access Control**
- Role-based permissions from signup
- Tenant isolation enforcement  
- Data privacy compliance
- Audit trail for all signups

## 📱 **Mobile Optimization**

### **Responsive Design**
- Touch-friendly interface
- Simplified forms for mobile
- Progressive enhancement
- Offline capability for form data

### **Mobile-Specific Features**
- Camera integration for document upload
- Location services for address lookup
- SMS verification option
- One-touch contact information

## 🎯 **Conversion Optimization**

### **Onboarding Flow**
- Welcome tutorial for new users
- Quick setup guides
- Sample data for exploration
- Progressive feature discovery

### **Retention Features**
- Email drip campaigns
- Setup completion tracking
- Success metrics dashboard
- Support chat integration

## 📊 **Analytics & Metrics**

### **Signup Funnel Tracking**
- User type selection rates
- Form completion rates
- Drop-off points analysis
- Conversion by source

### **Business Metrics**
- Agencies created per month
- Owner-to-agency ratios
- Renter signup success rates
- Time-to-first-value

## 🚀 **Implementation Phases**

### **Phase 1: Foundation** (Week 1-2)
- [ ] Update login page with signup option
- [ ] Create user type selection page
- [ ] Basic form components
- [ ] Routing setup

### **Phase 2: Agency Signup** (Week 3-4)
- [ ] Agency registration flow
- [ ] Subscription plan integration
- [ ] Email verification
- [ ] Admin dashboard integration

### **Phase 3: Owner Signup** (Week 5-6)
- [ ] Owner registration forms
- [ ] Agency search functionality
- [ ] Join request system
- [ ] Agency creation option

### **Phase 4: Renter Signup** (Week 7-8)
- [ ] Renter registration flow
- [ ] Property verification
- [ ] Agency code system
- [ ] Landlord notification

### **Phase 5: Enhancement** (Week 9-10)
- [ ] Mobile optimization
- [ ] Analytics integration
- [ ] A/B testing setup
- [ ] Performance optimization

## 🧪 **Testing Strategy**

### **Unit Tests**
- Form validation logic
- API service functions
- Utility functions
- Component behavior

### **Integration Tests**
- Signup flow end-to-end
- Email verification process
- Agency search functionality
- Role assignment

### **E2E Tests**
- Complete user journeys
- Cross-browser compatibility
- Mobile device testing
- Performance testing

## 📋 **Success Criteria**

### **User Experience**
- ✅ 90%+ form completion rate
- ✅ <2 minutes average signup time
- ✅ <5% support requests for signup issues
- ✅ 95% mobile compatibility score

### **Business Impact**
- ✅ 50% increase in new agency signups
- ✅ 80% of owners successfully join agencies
- ✅ 95% renter verification success rate
- ✅ 30% reduction in manual onboarding

## 🎨 **Design System Integration**

### **Components to Create**
- SignupWizard wrapper component
- UserTypeCard selection component
- AgencySearchInput with autocomplete
- SubscriptionPlanCard component
- ProgressIndicator for multi-step forms
- VerificationStatus component

### **Styling Consistency**
- Use existing Tailwind classes
- Follow current color scheme
- Maintain typography hierarchy
- Responsive breakpoints alignment

---

## 🚀 **Getting Started**

This design proposal provides a comprehensive roadmap for implementing multi-tenant self-service signup. The phased approach allows for iterative development and testing, ensuring each component works perfectly before moving to the next.

**Ready to begin implementation!** 🎯