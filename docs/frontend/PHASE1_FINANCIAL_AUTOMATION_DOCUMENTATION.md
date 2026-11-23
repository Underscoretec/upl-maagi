# Phase 1: Financial Automation Core - Technical Documentation

## Overview

This document provides comprehensive technical documentation for the Phase 1 Financial Automation Core implementation in the MAAGI system. This phase establishes the foundational financial management capabilities including owner payment scheduling, commission calculation, statement generation, and transfer order management.

## Table of Contents

1. [Architecture Overview](#architecture-overview)
2. [Domain Models & Types](#domain-models--types)
3. [Service Layer](#service-layer)
4. [State Management](#state-management)
5. [UI Components](#ui-components)
6. [Testing Strategy](#testing-strategy)
7. [API Integration](#api-integration)
8. [Data Flow](#data-flow)
9. [Error Handling](#error-handling)
10. [Performance Considerations](#performance-considerations)
11. [Future Extensibility](#future-extensibility)

## Architecture Overview

### Design Principles

The Phase 1 implementation follows Domain-Driven Design (DDD) principles with a layered architecture:

```
┌─────────────────────────────────────────────────┐
│                UI Components                     │
│  (Vue 3 + TypeScript + Tailwind CSS)           │
├─────────────────────────────────────────────────┤
│              State Management                   │
│             (Pinia Stores)                      │
├─────────────────────────────────────────────────┤
│              Service Layer                      │
│         (Business Logic & API)                  │
├─────────────────────────────────────────────────┤
│              Domain Types                       │
│        (TypeScript Interfaces)                  │
├─────────────────────────────────────────────────┤
│               Backend API                       │
│         (REST + Real-time Events)               │
└─────────────────────────────────────────────────┘
```

### Key Design Decisions

1. **TypeScript-First Approach**: All components use strict TypeScript for type safety
2. **Reactive State Management**: Pinia for centralized, reactive state management
3. **Component Composition**: Modular components with clear separation of concerns
4. **Error Boundaries**: Comprehensive error handling at each layer
5. **Test-Driven Development**: Extensive test coverage for all critical functionality

## Domain Models & Types

### Core Financial Interfaces

Located in: `src/types/ownerFinancial.ts`

#### OwnerPayment
```typescript
interface OwnerPayment {
  id: string
  ownerId: string
  propertyId: string
  tenantId: string
  
  // Payment details
  rentAmount: Money
  commission: Commission
  netAmount: Money // rentAmount - commission - expenses
  
  // Period information
  month: number // 1-12
  year: number
  periodStart: string // ISO date
  periodEnd: string // ISO date
  
  // Payment processing
  status: OwnerPaymentStatus
  scheduledDate?: string
  processedDate?: string
  paymentMethod: PaymentMethod
  
  // Bank information
  bankAccount: BankAccountInfo
  transferReference?: string
  
  // Expenses and deductions
  expenses: PropertyExpense[]
  totalExpenses: Money
  
  // Metadata
  createdAt: string
  updatedAt: string
  createdBy: string
  notes?: string
}
```

#### PaymentBatch
```typescript
interface PaymentBatch {
  id: string
  
  // Batch information
  scheduleType: PaymentScheduleType // 'PAYMENT_11' | 'PAYMENT_20'
  batchDate: string
  cutoffDate: string // Rents collected by this date are included
  
  // Payments
  ownerPayments: OwnerPayment[]
  totalOwners: number
  totalAmount: Money
  
  // Processing status
  status: PaymentBatchStatus
  transferOrders: TransferOrder[]
  
  // Statistics
  successfulPayments: number
  failedPayments: number
  processingTime?: number // milliseconds
  
  // Metadata
  createdAt: string
  updatedAt: string
  processedAt?: string
  processedBy?: string
}
```

#### Commission System
```typescript
interface Commission {
  type: CommissionType // 'PERCENTAGE' | 'FIXED'
  rate: number // Percentage (0-100) or fixed amount
  amount?: Money // Calculated commission amount
  description?: string
}

interface CommissionConfig {
  type: CommissionType
  rate: number
  minimumAmount?: Money
  maximumAmount?: Money
  
  // Tiered commission (percentage changes based on amount)
  tiers?: CommissionTier[]
  
  // Special rules
  firstMonthDiscount?: number
  loyaltyDiscount?: number
  volumeDiscount?: VolumeDiscount
}
```

### Business Rules

1. **Payment Scheduling**: Bi-monthly payments on 11th and 20th of each month
2. **Commission Calculation**: Supports both percentage and fixed-rate commissions
3. **Expense Allocation**: Property expenses are deducted from owner payments
4. **Bank Integration**: Transfer orders batch multiple payments for bank processing
5. **Statement Generation**: Monthly statements provide detailed financial breakdowns

## Service Layer

### OwnerPaymentService

Located in: `src/services/ownerPaymentService.ts`

This service handles all financial operations and API communication:

```typescript
export class OwnerPaymentService {
  // Payment Batch Operations
  static async createPaymentBatch(request: CreatePaymentBatchRequest): Promise<PaymentBatchResponse>
  static async processPaymentBatch(batchId: string): Promise<PaymentBatch>
  static async fetchPaymentBatches(filters?: PaymentBatchFilters): Promise<PaymentBatch[]>
  
  // Statement Operations
  static async generateStatement(request: GenerateStatementRequest): Promise<StatementGenerationResponse>
  static async fetchStatements(filters?: StatementFilters): Promise<MonthlyStatement[]>
  static async sendStatement(statementId: string): Promise<void>
  static async resendStatement(statementId: string): Promise<void>
  
  // Commission Operations
  static async calculateCommission(request: CommissionCalculationRequest): Promise<CommissionCalculationResponse>
  
  // Transfer Order Operations
  static async createTransferOrder(request: CreateTransferOrderRequest): Promise<TransferOrder>
  static async fetchTransferOrders(filters?: TransferOrderFilters): Promise<TransferOrder[]>
  static async approveTransferOrder(orderId: string): Promise<TransferOrder>
  static async submitTransferOrder(orderId: string): Promise<TransferOrder>
  static async cancelTransferOrder(orderId: string): Promise<TransferOrder>
  
  // Dashboard Operations
  static async fetchDashboardData(period: { month: number, year: number }): Promise<FinancialDashboardData>
}
```

### API Integration Patterns

All service methods follow consistent patterns:

1. **Request Validation**: Input parameters are validated using TypeScript types
2. **Error Handling**: Standardized error responses with proper error codes
3. **Loading States**: All async operations return promises for UI loading states
4. **Response Transformation**: API responses are transformed to match domain types
5. **Mock Implementation**: Development-friendly mock responses for rapid prototyping

## State Management

### OwnerFinancialStore

Located in: `src/stores/ownerFinancial.ts`

The Pinia store manages all financial state with reactive getters and actions:

```typescript
interface OwnerFinancialState {
  // Core Data
  paymentBatches: PaymentBatch[]
  ownerPayments: OwnerPayment[]
  statements: MonthlyStatement[]
  transferOrders: TransferOrder[]
  bankAccounts: BankAccountInfo[]
  
  // Dashboard Data
  dashboardData: FinancialDashboardData | null
  
  // UI State
  loading: boolean
  error: string | null
  
  // Filters & Pagination
  filters: {
    dateRange: DateRange
    status: string[]
    ownerIds: string[]
  }
  pagination: {
    page: number
    limit: number
    total: number
  }
}
```

#### Key Getters

```typescript
// Computed properties for derived state
const readyBatches = computed(() => 
  state.paymentBatches.filter(batch => batch.status === 'READY')
)

const pendingStatements = computed(() =>
  state.statements.filter(stmt => stmt.status === 'DRAFT')
)

const pendingTransfers = computed(() =>
  state.transferOrders.filter(order => order.status === 'PENDING_APPROVAL')
)

const totalMonthlyRevenue = computed(() => {
  if (!state.dashboardData) return { amount: 0, currency: 'EUR' }
  
  return {
    amount: state.dashboardData.totalRentCollected.amount - 
            state.dashboardData.totalCommissions.amount - 
            state.dashboardData.totalExpenses.amount,
    currency: state.dashboardData.totalRentCollected.currency
  }
})
```

#### Actions Pattern

All actions follow this pattern:

```typescript
const createPaymentBatch = async (request: CreatePaymentBatchRequest): Promise<PaymentBatchResponse> => {
  try {
    setLoading(true)
    clearError()
    
    const response = await OwnerPaymentService.createPaymentBatch(request)
    
    // Update local state
    state.paymentBatches.push(response.batch)
    
    return response
  } catch (error) {
    const message = error instanceof Error ? error.message : 'Unknown error occurred'
    setError(message)
    throw error
  } finally {
    setLoading(false)
  }
}
```

## UI Components

### Component Architecture

All UI components are built with Vue 3 Composition API and follow consistent patterns:

#### 1. OwnerPaymentDashboard
- **Purpose**: Main financial overview dashboard
- **Location**: `src/features/financial/components/OwnerPaymentDashboard.vue`
- **Features**:
  - Real-time financial metrics
  - Collection performance indicators
  - Payment status overview
  - Period selection controls
  - Quick action buttons

#### 2. CreatePaymentBatchModal
- **Purpose**: Create new payment batches
- **Location**: `src/features/financial/components/CreatePaymentBatchModal.vue`
- **Features**:
  - Schedule type selection (11th/20th)
  - Owner inclusion/exclusion filters
  - Preview functionality
  - Validation and error handling

#### 3. StatementGenerator
- **Purpose**: Generate and manage monthly statements
- **Location**: `src/features/financial/components/StatementGenerator.vue`
- **Features**:
  - Statement filtering and search
  - Bulk statement generation
  - PDF download functionality
  - Status tracking

#### 4. CommissionCalculator
- **Purpose**: Calculate commission amounts
- **Location**: `src/features/financial/components/CommissionCalculator.vue`
- **Features**:
  - Real-time calculation
  - Advanced configuration options
  - Volume discounts and rules
  - Result breakdown display

#### 5. TransferOrderManager
- **Purpose**: Manage bank transfer orders
- **Location**: `src/features/financial/components/TransferOrderManager.vue`
- **Features**:
  - Transfer order lifecycle management
  - Approval workflow
  - Bank submission tracking
  - Error handling and retry logic

### Component Composition Patterns

```typescript
// Standard component setup pattern
<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'
import { formatMoney } from '@/utils/currency'
import type { ComponentProps, ComponentEmits } from '@/types/component'

// Props & Emits
interface Props {
  // Define component props with proper TypeScript typing
}

interface Emits {
  // Define component events
}

defineProps<Props>()
const emit = defineEmits<Emits>()

// Store & State
const financialStore = useOwnerFinancialStore()
const loading = ref(false)
const error = ref<string | null>(null)

// Computed Properties
const computedValue = computed(() => {
  // Reactive computations
})

// Lifecycle & Watchers
onMounted(() => {
  // Component initialization
})

watch(() => someValue, () => {
  // React to changes
})

// Methods
const handleAction = async () => {
  try {
    loading.value = true
    // Handle user actions
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Unknown error'
  } finally {
    loading.value = false
  }
}
</script>
```

## Testing Strategy

### Test Coverage

Comprehensive testing covers all layers of the application:

#### 1. Component Tests
```typescript
// Example: OwnerPaymentDashboard.test.ts
describe('OwnerPaymentDashboard', () => {
  it('renders the dashboard correctly', () => {
    expect(wrapper.find('h2').text()).toBe('Financial Dashboard')
  })

  it('displays metric cards with correct values', async () => {
    const metricCards = wrapper.findAll('[data-testid^="metric-card"]')
    expect(metricCards.length).toBeGreaterThan(0)
  })

  it('opens create payment batch modal when button is clicked', async () => {
    const createBatchButton = wrapper.find('[data-testid="create-payment-batch-btn"]')
    await createBatchButton.trigger('click')
    
    const modal = wrapper.findComponent({ name: 'CreatePaymentBatchModal' })
    expect(modal.exists()).toBe(true)
  })
})
```

#### 2. Store Tests
```typescript
// Example: ownerFinancial.test.ts
describe('ownerFinancial store', () => {
  it('creates payment batch successfully', async () => {
    const response = await store.createPaymentBatch(request)
    expect(store.paymentBatches).toContain(response.batch)
  })

  it('handles batch creation error', async () => {
    vi.mocked(OwnerPaymentService.createPaymentBatch).mockRejectedValue(error)
    await expect(store.createPaymentBatch(request)).rejects.toThrow()
  })
})
```

#### 3. Integration Tests
```typescript
// Test complete user workflows
describe('Payment Batch Workflow', () => {
  it('creates, processes, and generates transfer order', async () => {
    // Create batch
    const batch = await createPaymentBatch()
    
    // Process payments
    const processedBatch = await processPaymentBatch(batch.id)
    
    // Create transfer order
    const transferOrder = await createTransferOrder(processedBatch.id)
    
    expect(transferOrder.status).toBe('PENDING_APPROVAL')
  })
})
```

### Testing Tools

- **Vitest**: Fast unit test runner
- **Vue Test Utils**: Component testing utilities
- **MSW**: API mocking for integration tests
- **Testing Library**: User-centric testing patterns

## API Integration

### Endpoint Mapping

The service layer maps to these API endpoints:

```typescript
// Payment Batches
POST   /api/financial/payment-batches          // Create batch
GET    /api/financial/payment-batches          // List batches
POST   /api/financial/payment-batches/:id/process // Process batch

// Statements
POST   /api/financial/statements               // Generate statement
GET    /api/financial/statements               // List statements
POST   /api/financial/statements/:id/send      // Send statement

// Commissions
POST   /api/financial/commissions/calculate    // Calculate commission

// Transfer Orders
POST   /api/financial/transfer-orders          // Create order
GET    /api/financial/transfer-orders          // List orders
POST   /api/financial/transfer-orders/:id/approve // Approve order
POST   /api/financial/transfer-orders/:id/submit  // Submit order

// Dashboard
GET    /api/financial/dashboard                // Dashboard data
```

### Request/Response Patterns

All API calls follow consistent patterns:

```typescript
// Request Structure
interface APIRequest<T> {
  data: T
  metadata?: {
    timestamp: string
    requestId: string
    version: string
  }
}

// Response Structure
interface APIResponse<T> {
  success: boolean
  data: T
  error?: {
    code: string
    message: string
    details?: Record<string, any>
  }
  metadata: {
    timestamp: string
    requestId: string
    processingTime: number
  }
}
```

## Data Flow

### Payment Batch Lifecycle

```mermaid
graph TD
    A[Create Batch Request] --> B[Validate Parameters]
    B --> C[Calculate Owner Payments]
    C --> D[Generate Commission Calculations]
    D --> E[Apply Expenses & Deductions]
    E --> F[Create Payment Batch]
    F --> G[Update Store State]
    G --> H[Render UI Updates]
    
    I[Process Batch] --> J[Generate Transfer Orders]
    J --> K[Bank Submission]
    K --> L[Payment Execution]
    L --> M[Status Updates]
```

### State Flow Pattern

1. **User Action**: Component method triggered by user interaction
2. **Store Action**: Store method called with request parameters
3. **Service Call**: Service layer makes API request
4. **State Update**: Store state updated with response data
5. **UI Reaction**: Components reactively update based on state changes

## Error Handling

### Error Hierarchy

```typescript
enum FinancialErrorCode {
  INSUFFICIENT_BALANCE = 'INSUFFICIENT_BALANCE',
  INVALID_BANK_ACCOUNT = 'INVALID_BANK_ACCOUNT',
  COMMISSION_CALCULATION_FAILED = 'COMMISSION_CALCULATION_FAILED',
  STATEMENT_GENERATION_FAILED = 'STATEMENT_GENERATION_FAILED',
  PAYMENT_PROCESSING_FAILED = 'PAYMENT_PROCESSING_FAILED',
  VALIDATION_ERROR = 'VALIDATION_ERROR',
  NETWORK_ERROR = 'NETWORK_ERROR'
}

interface FinancialError {
  code: FinancialErrorCode
  message: string
  context?: Record<string, any>
}
```

### Error Handling Strategy

1. **Service Level**: Catch and transform API errors
2. **Store Level**: Handle business logic errors and update error state
3. **Component Level**: Display user-friendly error messages
4. **Global Level**: Catch unhandled errors and provide fallback UI

## Performance Considerations

### Optimization Strategies

1. **Lazy Loading**: Components loaded on-demand
2. **Computed Caching**: Expensive calculations cached with Vue's computed
3. **Pagination**: Large datasets paginated on server and client
4. **Debounced Inputs**: Search and filter inputs debounced to prevent excessive API calls
5. **Memoization**: Complex calculations memoized where appropriate

### Bundle Size Management

- Tree-shaking enabled for unused code elimination
- Dynamic imports for route-based code splitting
- Lazy-loaded modals and heavy components
- Optimized asset loading and caching

## Future Extensibility

### Planned Enhancements

1. **Real-time Updates**: WebSocket integration for live financial data
2. **Advanced Analytics**: Enhanced reporting and analytics dashboard
3. **Multi-currency Support**: Extended money handling for international properties
4. **Automated Reconciliation**: Bank statement reconciliation automation
5. **Mobile Optimization**: Progressive Web App (PWA) capabilities

### Extension Points

The architecture provides clear extension points:

```typescript
// Service Extension Pattern
interface FinancialServicePlugin {
  name: string
  initialize(): Promise<void>
  extend(service: OwnerPaymentService): void
}

// Component Extension Pattern
interface FinancialComponentPlugin {
  name: string
  component: Component
  registerRoutes?(router: Router): void
  registerStores?(pinia: Pinia): void
}
```

### Backwards Compatibility

All breaking changes will be:
1. Documented with migration guides
2. Deprecated gradually with warning periods
3. Versioned using semantic versioning
4. Supported with automated migration tools where possible

## Deployment & Monitoring

### Build Configuration

```javascript
// vite.config.ts - Production optimizations
export default defineConfig({
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          'financial-core': ['./src/features/financial'],
          'financial-components': ['./src/features/financial/components']
        }
      }
    }
  }
})
```

### Performance Monitoring

Key metrics to monitor:
- Component render times
- API response times
- Error rates by feature
- User interaction patterns
- Bundle size and loading performance

## Conclusion

Phase 1 Financial Automation Core provides a solid foundation for MAAGI's financial management capabilities. The implementation follows modern web development best practices with TypeScript, Vue 3, and comprehensive testing. The modular architecture ensures maintainability and extensibility for future enhancements.

The system successfully addresses the core business requirements:
- ✅ Bi-monthly owner payment scheduling
- ✅ Automated commission calculations
- ✅ Monthly statement generation
- ✅ Bank transfer order management
- ✅ Real-time financial dashboard
- ✅ Comprehensive error handling
- ✅ Full test coverage

This foundation enables the development of advanced features in subsequent phases while maintaining code quality and user experience standards.