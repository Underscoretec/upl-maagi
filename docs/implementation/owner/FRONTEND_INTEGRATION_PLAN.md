# Owner Financial Module - Frontend Integration Plan

## Overview

This document outlines the implementation plan for integrating the Owner Financial Management frontend with the newly completed backend API. The backend provides comprehensive financial automation including statement generation, payment wave processing, and transfer order management.

## Current State Analysis

### Existing Frontend Implementation

#### Components
- `/src/features/owners/views/`
  - `OwnerListView.vue` - Owner listing with filters
  - `OwnerDetailView.vue` - Owner detail page
  - `OwnerEditView.vue` - Owner editing
  - `OwnerCreateView.vue` - Owner creation
- `/src/features/owners/components/`
  - `OwnerListTable.vue` - Owner table component
  - `OwnerFinancialSummary.vue` - Financial summary display
  - `OwnerBulkActions.vue` - Bulk operations
  - `/payment/PaymentWaveCalendar.vue` - Payment schedule visualization
  - `/payment/PaymentWaveProcessor.vue` - Payment wave processing UI
  - `/statements/StatementGenerator.vue` - Statement generation UI
  - `/transfers/TransferOrderCreator.vue` - Transfer order creation UI

#### Services
- `ownerService.ts` - Basic CRUD operations
- `ownerPaymentService.ts` - Payment operations (needs alignment)

#### Types
- `types/owner.ts` - Basic owner types
- `types/ownerFinancial.ts` - Comprehensive financial types (Phase 1)

#### State Management
- `stores/owner.ts` - Owner CRUD state
- `stores/ownerFinancial.ts` - Financial operations state
- `stores/ownerFinancialStore.ts` - Additional financial state

#### Localization
- `locales/enhanced/en/owner.json` - English translations (comprehensive)
- `locales/enhanced/fr/owner.json` - French translations (comprehensive)

#### E2E Tests
- `tests/e2e/owner-management.spec.ts`
- `tests/e2e/owner-crud.spec.ts`
- `tests/e2e/property-owner-assignment.spec.ts`
- `tests/e2e/owners.spec.ts`

### Backend API Endpoints (Newly Implemented)

All endpoints are under `/api/v1/owners/` with JWT authentication and audit middleware.

#### Statement Operations
- `POST /:owner_id/statements` - Generate statement
- `GET /:owner_id/statements` - List statements with pagination
- `GET /:owner_id/statements/:statement_id` - Get specific statement
- `POST /:owner_id/statements/:statement_id/send` - Send statement to owner

#### Financial Operations
- `POST /:owner_id/statements/:statement_id/rental-income` - Record rental income
- `POST /:owner_id/statements/:statement_id/expenses` - Record expense
- `POST /:owner_id/statements/:statement_id/adjustments` - Record adjustment
- `PUT /expenses/:expense_id/approve` - Approve expense
- `PUT /adjustments/:adjustment_id/approve` - Approve adjustment

#### Payment Operations
- `POST /payment-waves/process` - Process payment wave (11th or 20th)
- `GET /payment-waves/schedule` - Get payment wave schedule
- `POST /transfer-orders` - Create transfer orders
- `GET /:owner_id/payment-schedule` - Get owner payment schedule
- `PUT /:owner_id/payment-schedule` - Update owner payment schedule

#### Reporting Operations
- `GET /:owner_id/balance` - Get current owner balance
- `GET /:owner_id/financial-summary` - Get financial summary
- `GET /pending-statements` - Get all pending statements

## Gap Analysis

### 1. Service Layer Alignment
**Current State:** Services exist but may not match new backend API structure
**Required:**
- Update `ownerPaymentService.ts` to match new endpoint structure
- Create `ownerFinancialService.ts` for statement operations
- Implement proper error handling for backend validation errors
- Add request/response type guards

### 2. Type System Alignment
**Current State:** `ownerFinancial.ts` has comprehensive Phase 1 types
**Required:**
- Align backend statement structure (period_start_date, period_end_date, etc.)
- Add missing types for approval workflows
- Ensure Money type compatibility
- Add StatementPeriod type to match backend structure

### 3. Component Integration
**Current State:** UI components exist but may not be fully connected
**Required:**
- Connect StatementGenerator to backend API
- Implement PaymentWaveProcessor workflow
- Add TransferOrderCreator backend integration
- Update OwnerFinancialSummary with real data
- Add expense/adjustment approval UI

### 4. Localization Additions
**Current State:** Comprehensive owner.json translations exist
**Required:**
- Add keys for statement operations (approve, reject, etc.)
- Add error message translations
- Add success message translations
- Add validation message translations
- Ensure role-aware contextual translations

### 5. State Management
**Current State:** Multiple Pinia stores exist but may need consolidation
**Required:**
- Consolidate ownerFinancial.ts and ownerFinancialStore.ts
- Add caching strategy for statements
- Implement optimistic updates for approvals
- Add real-time updates for payment processing

### 6. E2E Testing
**Current State:** Basic owner CRUD tests exist
**Required:**
- Statement generation workflow tests
- Payment wave processing tests
- Expense approval workflow tests
- Bulk operations tests
- Cross-role permission tests (Admin, Finance Manager, etc.)

## Implementation Phases

### Phase 1: Service Layer Integration (Priority: HIGH)
**Duration:** 2-3 days

#### Tasks
1. **Create ownerFinancialService.ts**
   - Implement all statement CRUD operations
   - Add rental income, expense, adjustment recording
   - Implement approval operations
   - Add proper error handling

2. **Update ownerPaymentService.ts**
   - Align with new payment wave endpoints
   - Implement transfer order operations
   - Add payment schedule management

3. **Type Alignment**
   - Update OwnerStatement type to match backend
   - Add StatementPeriod interface
   - Ensure Money type compatibility
   - Add request/response DTOs

#### Acceptance Criteria
- All API endpoints callable from frontend
- Proper error handling with user-friendly messages
- TypeScript compilation without errors
- Unit tests for service methods

### Phase 2: Core UI Integration (Priority: HIGH)
**Duration:** 3-4 days

#### Tasks
1. **Statement Management UI**
   - Connect StatementGenerator to backend
   - Implement statement list view with filters
   - Add statement detail view with line items
   - Implement "Send Statement" action

2. **Financial Operations UI**
   - Add rental income recording form
   - Implement expense recording with approval workflow
   - Add adjustment recording form
   - Create approval action buttons

3. **OwnerFinancialSummary Enhancement**
   - Connect to real backend data
   - Display balance information
   - Show payment schedule
   - Add statement history

#### Acceptance Criteria
- Users can generate statements
- Users can view statement details
- Users can record income, expenses, adjustments
- Users can approve expenses and adjustments
- All data displays correctly with proper formatting

### Phase 3: Payment Wave Processing (Priority: MEDIUM)
**Duration:** 3-4 days

#### Tasks
1. **PaymentWaveProcessor Integration**
   - Connect to payment wave API endpoints
   - Implement 5-step workflow (Review → Create Orders → Approval → Process → Complete)
   - Add progress tracking
   - Implement error recovery

2. **PaymentWaveCalendar Enhancement**
   - Show next payment dates (11th and 20th)
   - Display owner assignments
   - Add payment status indicators
   - Implement drill-down to owner details

3. **TransferOrderCreator Integration**
   - Connect to transfer order API
   - Implement bank grouping
   - Add CSV/PDF export
   - Implement approval workflow

#### Acceptance Criteria
- Finance managers can process payment waves
- Transfer orders created correctly
- Export files generate properly
- Approval workflow functions correctly

### Phase 4: State Management & Optimization (Priority: MEDIUM)
**Duration:** 2 days

#### Tasks
1. **Consolidate Pinia Stores**
   - Merge ownerFinancial and ownerFinancialStore
   - Implement caching strategy
   - Add optimistic updates
   - Implement real-time sync

2. **Performance Optimization**
   - Add pagination for statement lists
   - Implement virtual scrolling for large lists
   - Add debouncing for search/filters
   - Optimize re-renders

#### Acceptance Criteria
- Single source of truth for financial data
- Fast UI responsiveness
- Proper loading states
- Efficient API calls

### Phase 5: Localization & Accessibility (Priority: MEDIUM)
**Duration:** 2 days

#### Tasks
1. **Complete i18n Integration**
   - Add missing translation keys
   - Implement role-aware translations
   - Add error message translations
   - Add success message translations

2. **Accessibility Improvements**
   - Add ARIA labels
   - Ensure keyboard navigation
   - Add screen reader support
   - Test with accessibility tools

#### Acceptance Criteria
- All text localized (en/fr)
- Role-aware contextual translations
- WCAG 2.1 AA compliance
- Keyboard navigation functional

### Phase 6: E2E Testing (Priority: HIGH)
**Duration:** 3-4 days

#### Tasks
1. **Statement Workflow Tests**
   - Test statement generation
   - Test statement listing and filtering
   - Test statement detail view
   - Test statement delivery

2. **Financial Operations Tests**
   - Test rental income recording
   - Test expense recording and approval
   - Test adjustment recording and approval
   - Test balance calculations

3. **Payment Wave Tests**
   - Test payment wave processing
   - Test transfer order creation
   - Test approval workflows
   - Test error handling

4. **Role-Based Tests**
   - Test Admin access
   - Test Finance Manager access
   - Test Property Manager access
   - Test permission boundaries

#### Acceptance Criteria
- All major workflows covered
- Cross-browser testing passed
- Mobile responsiveness verified
- Performance benchmarks met

## Technical Specifications

### API Response Format
All backend responses follow this format:
```json
{
  "data": { /* response payload */ },
  "meta": {
    "pagination": { /* if paginated */ }
  }
}
```

Error responses:
```json
{
  "error": "Human-readable error message",
  "details": "Technical details",
  "code": "ERROR_CODE"
}
```

### Statement Structure
Backend statement structure:
```typescript
interface OwnerStatement {
  id: string
  statement_number: string
  statement_type: 'monthly' | 'quarterly' | 'annual'
  period: {
    start_date: string // ISO 8601
    end_date: string
    month: number
    year: number
    quarter?: number
  }
  owner_id: string
  owner_name: string
  owner_email: string

  // Financial amounts (Money type)
  gross_rental_income: Money
  total_expenses: Money
  agency_commission: Money
  net_amount: Money
  tax_withheld: Money
  amount_due: Money

  // Collections (loaded via preload)
  rental_incomes: RentalIncome[]
  expenses: Expense[]
  adjustments: Adjustment[]

  // Status and dates
  status: 'draft' | 'finalized' | 'sent' | 'paid'
  issued_date: string
  due_date: string
  sent_date?: string
  paid_date?: string
}
```

### Money Type
```typescript
interface Money {
  amount: number // cents/minor units
  currency: string // e.g., 'XOF'
}
```

### Authentication
All requests require JWT token in Authorization header:
```
Authorization: Bearer <jwt_token>
```

Token contains:
- `user_id` - Current user ID
- `tenant_id` - Current tenant ID
- `roles` - User roles array

### Error Handling
Backend returns domain errors with specific codes:
- `VALIDATION_ERROR` - Input validation failed
- `NOT_FOUND` - Resource not found
- `DUPLICATE_ENTRY` - Duplicate resource
- `UNAUTHORIZED` - Permission denied
- `BUSINESS_RULE_VIOLATION` - Domain rule violated

Frontend should map these to user-friendly messages using i18n.

## Implementation Guidelines

### Code Organization
```
src/
├── features/owners/
│   ├── views/
│   │   ├── OwnerListView.vue
│   │   ├── OwnerDetailView.vue
│   │   └── OwnerFinancialView.vue (NEW)
│   ├── components/
│   │   ├── statements/
│   │   │   ├── StatementList.vue
│   │   │   ├── StatementDetail.vue
│   │   │   ├── StatementGenerator.vue
│   │   │   └── StatementLineItems.vue (NEW)
│   │   ├── payment/
│   │   │   ├── PaymentWaveCalendar.vue
│   │   │   ├── PaymentWaveProcessor.vue
│   │   │   └── PaymentScheduleEditor.vue (NEW)
│   │   └── financial/
│   │       ├── RentalIncomeForm.vue (NEW)
│   │       ├── ExpenseForm.vue (NEW)
│   │       ├── AdjustmentForm.vue (NEW)
│   │       └── ApprovalActions.vue (NEW)
├── services/
│   ├── ownerService.ts (existing)
│   ├── ownerFinancialService.ts (NEW)
│   └── ownerPaymentService.ts (update)
├── stores/
│   ├── owner.ts (existing)
│   └── ownerFinancial.ts (consolidate)
└── types/
    ├── owner.ts (existing)
    └── ownerFinancial.ts (update)
```

### Component Patterns
- Use Composition API with TypeScript
- Implement role-based conditional rendering with PermissionGuard
- Use adaptive components for responsive design
- Implement proper loading and error states
- Add optimistic updates for better UX

### State Management Patterns
- Use Pinia stores for global state
- Implement caching with cache invalidation
- Use composables for reusable logic
- Add WebSocket support for real-time updates (future)

### Testing Strategy
- Unit tests for composables and utilities
- Integration tests for Pinia stores
- E2E tests for critical user workflows
- Visual regression tests for UI components

## Risk Assessment

### High Risk
1. **Complex Financial Calculations** - Ensure frontend and backend calculations match
   - Mitigation: Use backend as source of truth, display only
2. **Permission Boundaries** - Ensure proper role-based access control
   - Mitigation: Implement PermissionGuard everywhere
3. **Data Consistency** - Ensure financial data accuracy
   - Mitigation: Implement optimistic locking, proper error handling

### Medium Risk
1. **Performance with Large Data Sets** - Many statements/payments
   - Mitigation: Implement pagination, virtual scrolling
2. **Localization Completeness** - Missing translations
   - Mitigation: Comprehensive translation review
3. **Cross-Browser Compatibility** - Different browsers
   - Mitigation: Thorough E2E testing across browsers

### Low Risk
1. **UI/UX Polish** - Minor visual inconsistencies
   - Mitigation: Design review sessions
2. **Documentation** - Incomplete user docs
   - Mitigation: Document as you build

## Success Criteria

### Functional Requirements
- ✅ All backend API endpoints integrated
- ✅ Statement generation and management working
- ✅ Payment wave processing functional
- ✅ Transfer order creation operational
- ✅ Expense approval workflow complete
- ✅ Real-time balance calculations accurate

### Non-Functional Requirements
- ✅ Response time < 2s for all operations
- ✅ WCAG 2.1 AA accessibility compliance
- ✅ 100% i18n coverage (en/fr)
- ✅ 90%+ E2E test coverage for critical paths
- ✅ Cross-browser compatibility (Chrome, Firefox, Safari)
- ✅ Mobile responsive design

### User Acceptance
- ✅ Finance managers can process payment waves efficiently
- ✅ Property managers can generate statements easily
- ✅ Admins can approve expenses/adjustments smoothly
- ✅ All users find UI intuitive and responsive

## Timeline Summary

| Phase | Duration | Dependencies |
|-------|----------|--------------|
| Phase 1: Service Layer | 2-3 days | None |
| Phase 2: Core UI | 3-4 days | Phase 1 |
| Phase 3: Payment Waves | 3-4 days | Phase 1, 2 |
| Phase 4: State Management | 2 days | Phase 2 |
| Phase 5: Localization | 2 days | Phase 2, 3 |
| Phase 6: E2E Testing | 3-4 days | All phases |
| **Total** | **15-19 days** | - |

## Next Steps

1. Review and approve this plan
2. Set up project tracking (GitHub issues/Jira)
3. Begin Phase 1: Service Layer Integration
4. Daily stand-ups to track progress
5. Weekly demos to stakeholders

## References

- Backend API: `internal/modules/owner/interfaces/http/routes.go`
- Backend Handler: `internal/modules/owner/interfaces/http/handlers/owner_financial_handler.go`
- Backend Domain: `internal/modules/owner/domain/`
- Frontend Types: `frontend/maagi-ui/src/types/ownerFinancial.ts`
- i18n Files: `frontend/maagi-ui/src/locales/enhanced/{en,fr}/owner.json`
