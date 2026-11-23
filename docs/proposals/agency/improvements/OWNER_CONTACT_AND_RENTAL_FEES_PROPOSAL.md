# Agency Improvements: Owner Secondary Contact & Rental Property Fees

**Author:** Claude
**Date:** December 11, 2025
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Priority:** Medium

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft"). Evidence: `SecondaryPhone` on Owner + `RentalFees` (`lease_terms.go:84`) + `LeaseFeeManager.vue`. Tracked in docs/BACKLOG.md §C. |

## 1. Executive Summary

This proposal addresses two enhancements to improve agency operations:

1. **Owner Secondary Contact**: Add an optional secondary phone number for property owners to improve communication reliability
2. **Rental Property Fees**: Add structured one-time and recurring fee fields for rental properties to accurately calculate total monthly charges for renters

---

## 2. Current State Analysis

### 2.1 Property Owner Contact Information

**Current Schema (`internal/modules/owner/domain/owner.go`):**
```go
type Owner struct {
    // ...
    Email              string     `json:"email"`
    Phone              string     `json:"phone"`
    // ...
}
```

**Limitation:** Only one phone number is captured. In practice, property owners often have:
- Primary phone (mobile)
- Secondary phone (office, landline, or alternate mobile)
- Emergency contact number

### 2.2 Rental Property Fees

**Current Schema (`internal/modules/rental/domain/lease_terms.go`):**

The `RentalConditions` struct captures some fees:
```go
type RentalConditions struct {
    PetDeposit       *domain.Money `json:"pet_deposit,omitempty"`
    PetRentSurcharge *domain.Money `json:"pet_rent_surcharge,omitempty"`
    ParkingFee       *domain.Money `json:"parking_fee,omitempty"`
    StorageFee       *domain.Money `json:"storage_fee,omitempty"`
    AmenityFees      []AmenityFee  `json:"amenity_fees,omitempty"`
}

type AmenityFee struct {
    Name      string       `json:"name"`
    Amount    domain.Money `json:"amount"`
    Frequency string       `json:"frequency"` // "monthly", "annually", "one_time"
    Optional  bool         `json:"optional"`
}
```

**Limitation:**
- No dedicated fields for generic one-time move-in fees (admin fees, key deposits, cleaning deposits)
- No structured recurring fees beyond specific amenity fees
- No method to calculate total monthly charges including all fees

---

## 3. Proposed Solution

### 3.1 Feature 1: Secondary Contact Phone Numbers

This feature adds optional secondary phone numbers for both **Property Owners** and **Renters**.

#### 3.1.1 Owner Domain Model Changes

**File:** `internal/modules/owner/domain/owner.go`

```go
type Owner struct {
    // ... existing fields ...

    // Contact Information - Enhanced
    Email              string `json:"email" gorm:"column:email;unique;not null"`
    Phone              string `json:"phone" gorm:"column:phone"`
    SecondaryPhone     string `json:"secondary_phone,omitempty" gorm:"column:secondary_phone"`  // Optional - empty string if not provided
    PreferredContact   string `json:"preferred_contact" gorm:"column:preferred_contact;default:'phone'"` // phone, secondary_phone, email

    // ... rest of fields ...
}
```

> **Note:** `SecondaryPhone` uses `string` (not `*string`) because an empty string is sufficient to represent "not provided" for optional phone fields. This simplifies JSON serialization and avoids nil pointer checks.

#### 3.1.2 Renter Domain Model Changes

**File:** `internal/modules/rental/domain/renter_profile.go`

```go
type RenterProfile struct {
    // ... existing fields ...

    // Personal Information
    FirstName      string     `json:"first_name" gorm:"not null"`
    LastName       string     `json:"last_name" gorm:"not null"`
    FullName       string     `json:"full_name" gorm:"-"`
    Email          string     `json:"email" gorm:"not null;index"`
    Phone          string     `json:"phone" gorm:"not null"`
    SecondaryPhone string     `json:"secondary_phone,omitempty" gorm:"column:secondary_phone"`  // Optional secondary contact
    PhoneNumber    string     `json:"phone_number" gorm:"column:phone"`
    DateOfBirth    *time.Time `json:"date_of_birth,omitempty"`

    // ... rest of fields ...
}
```

> **Note:** The renter's secondary phone is optional. An empty string indicates no secondary phone was provided.

#### 3.1.3 Database Schema

> **NOTE:** The `secondary_phone` column **already exists** in both database tables:
> - `owner.owners.secondary_phone VARCHAR(50)` - added in migration `20250828120005_owner_tables.sql`
> - `rental.tenant_profiles.secondary_phone VARCHAR(50)` - added in migration `20250828120007_rental_tables.sql`
>
> **No database migration is required.** The implementation only needs to:
> 1. Add the field to the Go domain models
> 2. Expose the field via the API
> 3. Add the field to the frontend forms

**Optional Enhancement Migration** (if preferred_contact is desired for owners):

**File:** `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_add_owner_preferred_contact.sql`

```sql
-- Migration: Add preferred contact method to property owners
-- Purpose: Allow owners to specify their preferred contact method
-- Date: 2025-12-11

ALTER TABLE owner.owners
ADD COLUMN IF NOT EXISTS preferred_contact VARCHAR(20) DEFAULT 'phone';

COMMENT ON COLUMN owner.owners.preferred_contact IS 'Preferred contact method: phone, secondary_phone, or email';
```

#### 3.1.3 API Changes

**Create/Update Owner Request:**
```json
{
  "first_name": "John",
  "last_name": "Smith",
  "email": "john.smith@example.com",
  "phone": "+1-555-123-4567",
  "secondary_phone": "+1-555-987-6543",
  "preferred_contact": "phone"
}
```

**Owner Response:**
```json
{
  "id": "uuid",
  "first_name": "John",
  "last_name": "Smith",
  "email": "john.smith@example.com",
  "phone": "+1-555-123-4567",
  "secondary_phone": "+1-555-987-6543",
  "preferred_contact": "phone"
}
```

#### 3.1.4 Frontend Changes

**Owner Form (`OwnerForm.vue` or similar):**

Add new field after phone:

```vue
<div class="form-group">
  <label>{{ $t('owner.secondaryPhone') }}</label>
  <input
    v-model="form.secondary_phone"
    type="tel"
    :placeholder="$t('owner.secondaryPhonePlaceholder')"
  />
  <span class="help-text">{{ $t('owner.secondaryPhoneHelp') }}</span>
</div>

<div class="form-group">
  <label>{{ $t('owner.preferredContact') }}</label>
  <select v-model="form.preferred_contact">
    <option value="phone">{{ $t('owner.contactMethods.phone') }}</option>
    <option value="secondary_phone">{{ $t('owner.contactMethods.secondaryPhone') }}</option>
    <option value="email">{{ $t('owner.contactMethods.email') }}</option>
  </select>
</div>
```

**i18n Keys:**
```json
{
  "owner": {
    "secondaryPhone": "Secondary Phone",
    "secondaryPhonePlaceholder": "Optional alternate number",
    "secondaryPhoneHelp": "Provide an alternate contact number (office, landline, etc.)",
    "preferredContact": "Preferred Contact Method",
    "contactMethods": {
      "phone": "Primary Phone",
      "secondaryPhone": "Secondary Phone",
      "email": "Email"
    }
  }
}
```

---

### 3.2 Feature 2: Rental Property Fees

#### 3.2.1 Domain Model Changes

**File:** `internal/modules/rental/domain/lease_terms.go`

Add new types for structured fees:

```go
// FeeType represents the type of fee
type FeeType string

const (
    FeeTypeOneTime   FeeType = "one_time"
    FeeTypeRecurring FeeType = "recurring"
)

// RecurringFrequency represents how often a recurring fee is charged
type RecurringFrequency string

const (
    FrequencyMonthly   RecurringFrequency = "monthly"
    FrequencyQuarterly RecurringFrequency = "quarterly"
    FrequencyAnnually  RecurringFrequency = "annually"
)

// RentalFee represents a fee associated with a rental property
type RentalFee struct {
    ID          string             `json:"id"`                    // Unique identifier
    Name        string             `json:"name"`                  // e.g., "Admin Fee", "Key Deposit"
    Description string             `json:"description,omitempty"` // Optional description
    Amount      domain.Money       `json:"amount"`                // Fee amount
    FeeType     FeeType            `json:"fee_type"`              // one_time or recurring
    Frequency   RecurringFrequency `json:"frequency,omitempty"`   // Only for recurring fees
    Refundable  bool               `json:"refundable"`            // For one-time fees like deposits
    Mandatory   bool               `json:"mandatory"`             // Required vs optional fee
    TaxExempt   bool               `json:"tax_exempt"`            // Whether fee is tax exempt
}

// RentalFees holds all fees for a rental property
type RentalFees struct {
    OneTimeFees   []RentalFee `json:"one_time_fees,omitempty"`
    RecurringFees []RentalFee `json:"recurring_fees,omitempty"`
}
```

**Update RentalConditions:**

```go
type RentalConditions struct {
    // ... existing fields ...

    // Structured Fees - NEW
    Fees RentalFees `json:"fees,omitempty"`
}
```

#### 3.2.2 Fee Calculation Methods

**File:** `internal/modules/rental/domain/lease_terms.go`

```go
// CalculateTotalMonthlyCharges returns the total monthly amount including rent and recurring fees
func (l *Lease) CalculateTotalMonthlyCharges() domain.Money {
    total := l.MonthlyRent

    // Add recurring monthly fees from RentalConditions
    for _, fee := range l.RentalConditions.Fees.RecurringFees {
        if fee.Frequency == FrequencyMonthly {
            total = total.Add(fee.Amount)
        }
    }

    // Add existing recurring surcharges
    if l.RentalConditions.PetRentSurcharge != nil {
        total = total.Add(*l.RentalConditions.PetRentSurcharge)
    }
    if l.RentalConditions.ParkingFee != nil {
        total = total.Add(*l.RentalConditions.ParkingFee)
    }
    if l.RentalConditions.StorageFee != nil {
        total = total.Add(*l.RentalConditions.StorageFee)
    }

    return total
}

// CalculateTotalOneTimeFees returns the sum of all one-time fees due at move-in
func (l *Lease) CalculateTotalOneTimeFees() domain.Money {
    total := domain.NewMoney(0, l.MonthlyRent.Currency)

    // Add security deposit
    total = total.Add(l.SecurityDeposit)

    // Add one-time fees
    for _, fee := range l.RentalConditions.Fees.OneTimeFees {
        total = total.Add(fee.Amount)
    }

    // Add existing one-time deposits
    if l.RentalConditions.PetDeposit != nil {
        total = total.Add(*l.RentalConditions.PetDeposit)
    }

    return total
}

// GetMoveInTotal returns total amount due at move-in (first month + one-time fees)
func (l *Lease) GetMoveInTotal() domain.Money {
    monthlyCharges := l.CalculateTotalMonthlyCharges()
    oneTimeFees := l.CalculateTotalOneTimeFees()
    return monthlyCharges.Add(oneTimeFees)
}
```

#### 3.2.3 Database Migration

**File:** `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_add_rental_fees.sql`

```sql
-- Migration: Add structured fees to rental_conditions JSONB
-- Purpose: Support one-time and recurring fees for rental properties
-- Date: 2025-12-11

-- Note: Since rental_conditions is stored as JSONB, no schema change is required.
-- The new fields will be stored within the existing JSONB column.
-- This migration adds documentation and validation.

COMMENT ON COLUMN rental_management.leases.rental_conditions IS
'JSONB containing rental conditions including:
- Pet policy (pet_deposit, pet_rent_surcharge, allowed_pet_types, max_pets)
- Parking (parking_included, parking_spaces, parking_fee)
- Storage (storage_included, storage_units, storage_fee)
- Utilities (utilities_included)
- Amenities (gym_access, pool_access, laundry_access, amenity_fees)
- Fees (NEW: one_time_fees, recurring_fees with amount, frequency, refundable, mandatory)';

-- Add index for fee queries if needed
CREATE INDEX IF NOT EXISTS idx_leases_fees_gin
ON rental_management.leases
USING GIN ((rental_conditions -> 'fees'));
```

#### 3.2.4 API Changes

**Create/Update Lease Request - fees section:**
```json
{
  "rental_conditions": {
    "fees": {
      "one_time_fees": [
        {
          "name": "Admin Fee",
          "description": "Non-refundable administrative processing fee",
          "amount": { "amount": 15000, "currency": "CAD" },
          "fee_type": "one_time",
          "refundable": false,
          "mandatory": true,
          "tax_exempt": false
        },
        {
          "name": "Key Deposit",
          "description": "Refundable deposit for building keys and fobs",
          "amount": { "amount": 5000, "currency": "CAD" },
          "fee_type": "one_time",
          "refundable": true,
          "mandatory": true,
          "tax_exempt": true
        }
      ],
      "recurring_fees": [
        {
          "name": "Amenity Fee",
          "description": "Access to gym and pool facilities",
          "amount": { "amount": 5000, "currency": "CAD" },
          "fee_type": "recurring",
          "frequency": "monthly",
          "mandatory": false,
          "tax_exempt": false
        },
        {
          "name": "Internet Package",
          "description": "High-speed internet included",
          "amount": { "amount": 7500, "currency": "CAD" },
          "fee_type": "recurring",
          "frequency": "monthly",
          "mandatory": true,
          "tax_exempt": false
        }
      ]
    }
  }
}
```

**Lease Response - with calculated totals:**
```json
{
  "id": "uuid",
  "monthly_rent": { "amount": 150000, "currency": "CAD" },
  "security_deposit": { "amount": 150000, "currency": "CAD" },
  "rental_conditions": {
    "fees": {
      "one_time_fees": [...],
      "recurring_fees": [...]
    }
  },
  "calculated_charges": {
    "monthly_rent": { "amount": 150000, "currency": "CAD" },
    "recurring_fees_total": { "amount": 12500, "currency": "CAD" },
    "total_monthly": { "amount": 162500, "currency": "CAD" },
    "one_time_fees_total": { "amount": 20000, "currency": "CAD" },
    "security_deposit": { "amount": 150000, "currency": "CAD" },
    "move_in_total": { "amount": 332500, "currency": "CAD" }
  }
}
```

#### 3.2.5 Frontend Changes

**Lease Form - Fees Section:**

```vue
<template>
  <div class="fees-section">
    <h3>{{ $t('lease.fees.title') }}</h3>

    <!-- One-Time Fees -->
    <div class="fee-category">
      <h4>{{ $t('lease.fees.oneTime') }}</h4>
      <p class="help-text">{{ $t('lease.fees.oneTimeHelp') }}</p>

      <div v-for="(fee, index) in form.rental_conditions.fees.one_time_fees" :key="fee.id" class="fee-item">
        <input v-model="fee.name" :placeholder="$t('lease.fees.feeName')" />
        <MoneyInput v-model="fee.amount" />
        <label>
          <input type="checkbox" v-model="fee.refundable" />
          {{ $t('lease.fees.refundable') }}
        </label>
        <label>
          <input type="checkbox" v-model="fee.mandatory" />
          {{ $t('lease.fees.mandatory') }}
        </label>
        <button @click="removeOneTimeFee(index)" class="btn-danger-sm">
          <TrashIcon class="h-4 w-4" />
        </button>
      </div>

      <button @click="addOneTimeFee" class="btn-secondary-sm">
        <PlusIcon class="h-4 w-4" />
        {{ $t('lease.fees.addOneTimeFee') }}
      </button>
    </div>

    <!-- Recurring Fees -->
    <div class="fee-category">
      <h4>{{ $t('lease.fees.recurring') }}</h4>
      <p class="help-text">{{ $t('lease.fees.recurringHelp') }}</p>

      <div v-for="(fee, index) in form.rental_conditions.fees.recurring_fees" :key="fee.id" class="fee-item">
        <input v-model="fee.name" :placeholder="$t('lease.fees.feeName')" />
        <MoneyInput v-model="fee.amount" />
        <select v-model="fee.frequency">
          <option value="monthly">{{ $t('lease.fees.frequency.monthly') }}</option>
          <option value="quarterly">{{ $t('lease.fees.frequency.quarterly') }}</option>
          <option value="annually">{{ $t('lease.fees.frequency.annually') }}</option>
        </select>
        <label>
          <input type="checkbox" v-model="fee.mandatory" />
          {{ $t('lease.fees.mandatory') }}
        </label>
        <button @click="removeRecurringFee(index)" class="btn-danger-sm">
          <TrashIcon class="h-4 w-4" />
        </button>
      </div>

      <button @click="addRecurringFee" class="btn-secondary-sm">
        <PlusIcon class="h-4 w-4" />
        {{ $t('lease.fees.addRecurringFee') }}
      </button>
    </div>

    <!-- Calculated Summary -->
    <div class="fee-summary card">
      <h4>{{ $t('lease.fees.summary') }}</h4>
      <dl>
        <dt>{{ $t('lease.fees.monthlyRent') }}</dt>
        <dd>{{ formatMoney(form.monthly_rent) }}</dd>

        <dt>{{ $t('lease.fees.recurringFeesTotal') }}</dt>
        <dd>{{ formatMoney(calculatedRecurringTotal) }}</dd>

        <dt class="font-bold">{{ $t('lease.fees.totalMonthly') }}</dt>
        <dd class="font-bold text-lg">{{ formatMoney(calculatedMonthlyTotal) }}</dd>

        <dt>{{ $t('lease.fees.oneTimeFeesTotal') }}</dt>
        <dd>{{ formatMoney(calculatedOneTimeTotal) }}</dd>

        <dt>{{ $t('lease.fees.securityDeposit') }}</dt>
        <dd>{{ formatMoney(form.security_deposit) }}</dd>

        <dt class="font-bold text-blue-600">{{ $t('lease.fees.moveInTotal') }}</dt>
        <dd class="font-bold text-lg text-blue-600">{{ formatMoney(calculatedMoveInTotal) }}</dd>
      </dl>
    </div>
  </div>
</template>
```

**i18n Keys:**
```json
{
  "lease": {
    "fees": {
      "title": "Fees & Charges",
      "oneTime": "One-Time Fees",
      "oneTimeHelp": "Fees charged once at move-in (admin fees, key deposits, etc.)",
      "recurring": "Recurring Fees",
      "recurringHelp": "Fees charged on a regular basis in addition to rent",
      "feeName": "Fee name",
      "refundable": "Refundable",
      "mandatory": "Mandatory",
      "addOneTimeFee": "Add One-Time Fee",
      "addRecurringFee": "Add Recurring Fee",
      "frequency": {
        "monthly": "Monthly",
        "quarterly": "Quarterly",
        "annually": "Annually"
      },
      "summary": "Payment Summary",
      "monthlyRent": "Monthly Rent",
      "recurringFeesTotal": "Recurring Fees",
      "totalMonthly": "Total Monthly Payment",
      "oneTimeFeesTotal": "One-Time Fees",
      "securityDeposit": "Security Deposit",
      "moveInTotal": "Total Due at Move-In"
    }
  }
}
```

---

## 4. Implementation Plan

### Phase 1: Secondary Contact Phone Numbers (1-2 days)

> **NOTE:** Database columns already exist. No migration needed for `secondary_phone`.

| Task | Effort | Owner |
|------|--------|-------|
| Update Owner domain model (add SecondaryPhone field) | 0.5h | Backend |
| Update Owner repository to include secondary_phone | 0.5h | Backend |
| Update Owner API handlers | 0.5h | Backend |
| Update RenterProfile domain model (add SecondaryPhone field) | 0.5h | Backend |
| Update RenterProfile repository to include secondary_phone | 0.5h | Backend |
| Update Renter API handlers | 0.5h | Backend |
| Update Owner form component | 2h | Frontend |
| Update Renter form component | 2h | Frontend |
| Add i18n translations (EN/FR) | 1h | Frontend |
| Unit tests (Owner + Renter) | 2h | Backend |
| E2E tests | 1h | Frontend |

### Phase 2: Rental Property Fees (2-3 days)

| Task | Effort | Owner |
|------|--------|-------|
| Add RentalFee types to domain | 1h | Backend |
| Update RentalConditions struct | 0.5h | Backend |
| Implement calculation methods | 2h | Backend |
| Update Lease API handlers | 2h | Backend |
| Create Fees form component | 4h | Frontend |
| Create Fee summary component | 2h | Frontend |
| Integration with Lease form | 2h | Frontend |
| Add i18n translations (EN/FR) | 1h | Frontend |
| Unit tests for calculations | 2h | Backend |
| E2E tests | 2h | Frontend |

---

## 5. Testing Strategy

### 5.1 Unit Tests

**Owner Secondary Contact:**
```go
func TestOwner_SecondaryPhoneValidation(t *testing.T) {
    // Test valid phone formats
    // Test nil secondary phone (optional)
    // Test preferred contact enum values
}
```

**Rental Fees Calculation:**
```go
func TestLease_CalculateTotalMonthlyCharges(t *testing.T) {
    // Test with no recurring fees
    // Test with monthly recurring fees
    // Test with quarterly fees (excluded from monthly)
    // Test with existing surcharges (pet, parking, storage)
}

func TestLease_CalculateTotalOneTimeFees(t *testing.T) {
    // Test with no one-time fees
    // Test with multiple one-time fees
    // Test with security deposit and pet deposit
}

func TestLease_GetMoveInTotal(t *testing.T) {
    // Test complete move-in calculation
    // Test with various fee combinations
}
```

### 5.2 E2E Tests

- Owner creation with secondary phone
- Owner update with secondary phone
- Lease creation with custom fees
- Verify fee calculations display correctly
- Verify move-in total in renter portal

---

## 6. Backward Compatibility

### 6.1 Owner Secondary Contact
- New field is optional (empty string = not provided)
- Existing owners without secondary phone will have empty string `""`
- No breaking changes to existing API contracts

### 6.2 Rental Fees
- New fields are stored in existing JSONB column
- Existing leases without fees section will have empty arrays
- Calculation methods handle missing data gracefully
- No breaking changes to existing API contracts

---

## 7. Future Enhancements

### 7.1 Owner Contact
- Emergency contact person (separate from owner)
- Contact preferences by time of day
- SMS notification preferences

### 7.2 Rental Fees
- Fee templates for common configurations
- Prorate fees for mid-month move-ins
- Fee adjustments and credits
- Tax calculation integration
- Invoice generation with fee breakdown

---

## 8. Acceptance Criteria

### Feature 1: Secondary Contact Phone Numbers

**Owner Secondary Contact:**
- [ ] Agency can add optional secondary phone when creating owner
- [ ] Agency can update secondary phone on existing owners
- [ ] Agency can set preferred contact method
- [ ] Secondary phone displays in owner detail view
- [ ] Secondary phone appears in owner list export
- [ ] Bulk import template includes secondary_phone column
- [ ] Bulk import correctly processes secondary_phone field

**Renter Secondary Contact:**
- [ ] Agency can add optional secondary phone when creating renter
- [ ] Agency can update secondary phone on existing renters
- [ ] Secondary phone displays in renter detail view
- [ ] Secondary phone appears in renter list export
- [ ] Lease import template includes renter_secondary_phone column
- [ ] Lease import correctly processes renter_secondary_phone field

### Feature 2: Rental Property Fees
- [ ] Agency can add one-time fees to lease
- [ ] Agency can add recurring fees to lease
- [ ] One-time fees can be marked as refundable
- [ ] Fees can be marked as mandatory or optional
- [ ] Total monthly charges calculate correctly
- [ ] Move-in total displays correctly
- [ ] Renter portal shows fee breakdown
- [ ] Fee calculations appear on rental invoice
- [ ] Bulk import template includes one_time_fees and recurring_fees columns
- [ ] Bulk import correctly parses semicolon-separated fee format

---

## 9. Appendix

### A. Common One-Time Fees
| Fee Name | Typical Amount | Refundable | Notes |
|----------|---------------|------------|-------|
| Admin/Processing Fee | $100-$300 | No | One-time admin costs |
| Key Deposit | $25-$100 | Yes | Per key/fob |
| Cleaning Deposit | $100-$300 | Yes | Returned if clean |
| Move-In Fee | $100-$500 | No | Building elevator/common area |
| Pet Registration | $100-$300 | No | Per pet |

### B. Common Recurring Fees
| Fee Name | Typical Amount | Frequency | Notes |
|----------|---------------|-----------|-------|
| Pet Rent | $25-$75/month | Monthly | Per pet surcharge |
| Parking | $50-$200/month | Monthly | Per space |
| Storage | $25-$100/month | Monthly | Per unit |
| Amenity Package | $25-$75/month | Monthly | Gym, pool access |
| Internet | $50-$100/month | Monthly | Bundled service |
| Cable/TV | $50-$150/month | Monthly | Bundled service |

---

## 10. Bulk Import Template Updates

Both features require updates to the bulk import system to support the new fields.

### 10.1 Owner Import Template

> **NOTE:** The `secondary_phone` database column already exists in `owner.owners`.
> The existing `owner_import_processor.go` needs to be updated to include this field.

**File:** `internal/modules/import/infrastructure/processors/owner_import_processor.go`

Add new field to the template (after the existing `phone` field):

```go
func (p *OwnerImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
    return &importDomain.ProcessorTemplate{
        // ... existing fields ...
        Fields: []importDomain.TemplateField{
            // ... existing fields ...
            {
                Name:        "phone",
                DisplayName: "Phone Number",
                Required:    false,
                DataType:    "string",
                Description: "Owner's primary phone number",
                Example:     "+1-555-0123",
            },
            // NEW FIELD
            {
                Name:        "secondary_phone",
                DisplayName: "Secondary Phone",
                Required:    false,
                DataType:    "string",
                Description: "Owner's alternate phone number (office, landline, etc.)",
                Example:     "+1-555-0456",
            },
            // ... rest of existing fields ...
        },
        SampleData: []map[string]string{
            {
                // ... existing sample data ...
                "phone":           "+1-555-0123",
                "secondary_phone": "+1-555-0456",  // NEW
            },
            {
                // ... second sample ...
                "phone":           "+1-555-0789",
                "secondary_phone": "",  // Optional, can be empty
            },
        },
    }
}
```

**Update `convertToCreateRequest`:**

```go
func (p *OwnerImportProcessor) convertToCreateRequest(record map[string]string) ownerServices.CreateOwnerRequest {
    // ... existing code ...
    req := ownerServices.CreateOwnerRequest{
        // ... existing fields ...
        Phone:          strings.TrimSpace(record["phone"]),
        SecondaryPhone: strings.TrimSpace(record["secondary_phone"]),  // NEW
        // ... rest of fields ...
    }
    return req
}
```

**File:** `internal/modules/import/domain/import_template.go`

Update `GetOwnersTemplate()`:

```go
func GetOwnersTemplate() ImportTemplate {
    return ImportTemplate{
        ID:          "owners",
        Name:        "Property Owners",
        Type:        "owners",
        Description: "Import property owners with contact and tax information",
        Headers: []string{
            "first_name",
            "last_name",
            "email",
            "phone",
            "secondary_phone",  // NEW
            "address",
            "city",
            "province",
            "postal_code",
            "tax_id",
            "preferred_language",
        },
        SampleData: [][]string{
            {
                "John",
                "Doe",
                "john.doe@example.com",
                "+1-555-0123",
                "+1-555-0456",  // NEW - secondary phone
                "123 Main St",
                "Montreal",
                "QC",
                "H3A 1A1",
                "123456789",
                "en",
            },
            {
                "Marie",
                "Dubois",
                "marie.dubois@exemple.com",
                "+1-555-0789",
                "",  // NEW - optional, can be empty
                "456 Rue Principale",
                "Quebec City",
                "QC",
                "G1R 4P5",
                "987654321",
                "fr",
            },
        },
    }
}
```

**CSV Template File:** `examples/csv-templates/owners_import_template.csv`

```csv
owner_type,first_name,last_name,company_name,manager_name,email,phone,secondary_phone,profession,nationality,...
individual,John,Doe,,,john.doe@example.com,+221771234567,+221338901234,Engineer,Senegalese,...
corporate,,,ACME Properties,James Wilson,info@acmeproperties.sn,+221338901234,+221771234567,,,,...
```

### 10.2 Lease Import - Complete Implementation

> **IMPORTANT:** The current bulk import system does NOT have a working lease import processor. The UI shows "Lease Agreements" as an option, but:
> - `EntityTypeLease` is missing from `value_objects.go`
> - No `lease_import_processor.go` exists
> - The template exists but cannot be processed
> - The existing template uses "tenant" naming (should be "renter")
>
> **Database Note:** The `secondary_phone` column already exists in `rental.tenant_profiles`.
> The new lease import processor should include `renter_secondary_phone` to populate this existing column.
>
> This section covers the complete implementation required.

#### 10.2.1 Add EntityType for Leases

**File:** `internal/modules/import/domain/value_objects.go`

```go
const (
    EntityTypeProspect EntityType = "prospects"
    EntityTypeOwner    EntityType = "owners"
    EntityTypeProperty EntityType = "properties"
    EntityTypeRenter   EntityType = "renters"
    EntityTypeLease    EntityType = "leases"  // NEW
)

// Update IsValid() method
func (e EntityType) IsValid() bool {
    switch e {
    case EntityTypeProspect, EntityTypeOwner, EntityTypeProperty, EntityTypeRenter, EntityTypeLease:
        return true
    }
    return false
}

// Update ParseEntityType() function
func ParseEntityType(s string) (EntityType, error) {
    switch strings.ToLower(s) {
    case "prospects", "prospect":
        return EntityTypeProspect, nil
    case "owners", "owner":
        return EntityTypeOwner, nil
    case "properties", "property":
        return EntityTypeProperty, nil
    case "renters", "renter":
        return EntityTypeRenter, nil
    case "leases", "lease":  // NEW
        return EntityTypeLease, nil
    default:
        return "", fmt.Errorf("invalid entity type: %s", s)
    }
}
```

#### 10.2.2 Update Lease Import Template

**File:** `internal/modules/import/domain/import_template.go`

```go
func GetLeasesTemplate() ImportTemplate {
    return ImportTemplate{
        ID:          "leases",
        Name:        "Lease Agreements",
        Type:        "leases",
        Description: "Import lease agreements with renter, payment, and fee information",
        Headers: []string{
            "property_address",
            "unit_number",
            "renter_first_name",
            "renter_last_name",
            "renter_email",
            "renter_phone",
            "renter_secondary_phone",  // NEW - optional secondary contact
            "lease_start_date",
            "lease_end_date",
            "monthly_rent",
            "security_deposit",
            "payment_day",
            "lease_status",
            "one_time_fees",
            "recurring_fees",
        },
        SampleData: [][]string{
            {
                "789 Oak Ave",
                "1A",
                "Alice",
                "Smith",
                "alice.smith@example.com",
                "+1-555-0789",
                "+1-555-0790",  // NEW - renter secondary phone
                "2024-01-01",
                "2024-12-31",
                "1200",
                "2400",
                "1",
                "active",
                "Admin Fee:150:false;Key Deposit:50:true",
                "Amenity Fee:50:monthly;Internet:75:monthly",
            },
            {
                "321 Pine St Unit 5B",
                "",
                "Bob",
                "Johnson",
                "bob.johnson@example.com",
                "+1-555-0321",
                "",  // NEW - optional, can be empty
                "2024-03-01",
                "2025-02-28",
                "1800",
                "3600",
                "1",
                "active",
                "",
                "Parking:100:monthly",
            },
        },
    }
}
```

#### 10.2.3 Create Lease Import Processor

**File:** `internal/modules/import/infrastructure/processors/lease_import_processor.go`

```go
package processors

import (
    "context"
    "fmt"
    "strconv"
    "strings"
    "time"

    importDomain "maagi/internal/modules/import/domain"
    rentalServices "maagi/internal/modules/rental/application/services"
    "maagi/internal/shared/domain"
)

// LeaseImportProcessor implements ImportProcessor for lease imports
type LeaseImportProcessor struct {
    leaseService *rentalServices.LeaseServiceFacade
}

// NewLeaseImportProcessor creates a new lease import processor
func NewLeaseImportProcessor(leaseService *rentalServices.LeaseServiceFacade) *LeaseImportProcessor {
    return &LeaseImportProcessor{
        leaseService: leaseService,
    }
}

// GetEntityType returns the entity type this processor handles
func (p *LeaseImportProcessor) GetEntityType() importDomain.EntityType {
    return importDomain.EntityTypeLease
}

// GetTemplate returns the import template for leases
func (p *LeaseImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
    return &importDomain.ProcessorTemplate{
        EntityType:  importDomain.EntityTypeLease,
        DisplayName: "Lease Agreements",
        Description: "Import lease agreements with renter and fee information",
        Fields: []importDomain.TemplateField{
            {
                Name:        "property_address",
                DisplayName: "Property Address",
                Required:    true,
                DataType:    "string",
                Description: "Address of the property being leased",
                Example:     "123 Main St",
            },
            {
                Name:        "unit_number",
                DisplayName: "Unit Number",
                Required:    false,
                DataType:    "string",
                Description: "Unit or apartment number (if applicable)",
                Example:     "1A",
            },
            {
                Name:        "renter_first_name",
                DisplayName: "Renter First Name",
                Required:    true,
                DataType:    "string",
                Description: "First name of the renter",
                Example:     "John",
            },
            {
                Name:        "renter_last_name",
                DisplayName: "Renter Last Name",
                Required:    true,
                DataType:    "string",
                Description: "Last name of the renter",
                Example:     "Smith",
            },
            {
                Name:        "renter_email",
                DisplayName: "Renter Email",
                Required:    true,
                DataType:    "email",
                Description: "Email address of the renter",
                Example:     "john.smith@example.com",
            },
            {
                Name:        "renter_phone",
                DisplayName: "Renter Phone",
                Required:    false,
                DataType:    "string",
                Description: "Primary phone number of the renter",
                Example:     "+1-555-0123",
            },
            {
                Name:        "renter_secondary_phone",
                DisplayName: "Renter Secondary Phone",
                Required:    false,
                DataType:    "string",
                Description: "Optional secondary phone number for the renter",
                Example:     "+1-555-0456",
            },
            {
                Name:        "lease_start_date",
                DisplayName: "Lease Start Date",
                Required:    true,
                DataType:    "date",
                Description: "Start date of the lease (YYYY-MM-DD)",
                Example:     "2024-01-01",
            },
            {
                Name:        "lease_end_date",
                DisplayName: "Lease End Date",
                Required:    true,
                DataType:    "date",
                Description: "End date of the lease (YYYY-MM-DD)",
                Example:     "2024-12-31",
            },
            {
                Name:        "monthly_rent",
                DisplayName: "Monthly Rent",
                Required:    true,
                DataType:    "number",
                Description: "Monthly rent amount (in cents/smallest currency unit)",
                Example:     "150000",
            },
            {
                Name:        "security_deposit",
                DisplayName: "Security Deposit",
                Required:    true,
                DataType:    "number",
                Description: "Security deposit amount (in cents/smallest currency unit)",
                Example:     "150000",
            },
            {
                Name:        "payment_day",
                DisplayName: "Payment Day",
                Required:    false,
                DataType:    "number",
                Description: "Day of month rent is due (1-31)",
                Example:     "1",
            },
            {
                Name:        "lease_status",
                DisplayName: "Lease Status",
                Required:    false,
                DataType:    "string",
                Description: "Status of the lease",
                Example:     "active",
                Validation: &importDomain.FieldValidation{
                    AllowedValues: []string{"draft", "pending", "active", "expired", "terminated"},
                },
            },
            {
                Name:        "one_time_fees",
                DisplayName: "One-Time Fees",
                Required:    false,
                DataType:    "string",
                Description: "Semicolon-separated one-time fees. Format: name:amount:refundable",
                Example:     "Admin Fee:15000:false;Key Deposit:5000:true",
            },
            {
                Name:        "recurring_fees",
                DisplayName: "Recurring Fees",
                Required:    false,
                DataType:    "string",
                Description: "Semicolon-separated recurring fees. Format: name:amount:frequency",
                Example:     "Parking:10000:monthly;Internet:7500:monthly",
            },
        },
        SampleData: []map[string]string{
            {
                "property_address":        "789 Oak Ave",
                "unit_number":             "1A",
                "renter_first_name":       "Alice",
                "renter_last_name":        "Smith",
                "renter_email":            "alice.smith@example.com",
                "renter_phone":            "+1-555-0789",
                "renter_secondary_phone":  "+1-555-0790",  // Optional secondary phone
                "lease_start_date":        "2024-01-01",
                "lease_end_date":          "2024-12-31",
                "monthly_rent":            "120000",
                "security_deposit":        "240000",
                "payment_day":             "1",
                "lease_status":            "active",
                "one_time_fees":           "Admin Fee:15000:false;Key Deposit:5000:true",
                "recurring_fees":          "Amenity Fee:5000:monthly",
            },
        },
        SupportedFormats: []string{"csv"},
    }
}

// ValidateRecord validates a lease import record
func (p *LeaseImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
    var errors []importDomain.ValidationError

    // Required fields
    requiredFields := []string{
        "property_address", "renter_first_name", "renter_last_name",
        "renter_email", "lease_start_date", "lease_end_date",
        "monthly_rent", "security_deposit",
    }

    for _, field := range requiredFields {
        if strings.TrimSpace(record[field]) == "" {
            errors = append(errors, importDomain.ValidationError{
                Column:  field,
                Message: fmt.Sprintf("%s is required", field),
            })
        }
    }

    // Validate email format
    if email := strings.TrimSpace(record["renter_email"]); email != "" && !isValidEmail(email) {
        errors = append(errors, importDomain.ValidationError{
            Column:  "renter_email",
            Value:   email,
            Message: "invalid email format",
        })
    }

    // Validate dates
    if startDate := record["lease_start_date"]; startDate != "" {
        if _, err := time.Parse("2006-01-02", startDate); err != nil {
            errors = append(errors, importDomain.ValidationError{
                Column:  "lease_start_date",
                Value:   startDate,
                Message: "invalid date format (use YYYY-MM-DD)",
            })
        }
    }

    if endDate := record["lease_end_date"]; endDate != "" {
        if _, err := time.Parse("2006-01-02", endDate); err != nil {
            errors = append(errors, importDomain.ValidationError{
                Column:  "lease_end_date",
                Value:   endDate,
                Message: "invalid date format (use YYYY-MM-DD)",
            })
        }
    }

    // Validate numeric fields
    if rent := record["monthly_rent"]; rent != "" {
        if _, err := strconv.ParseInt(rent, 10, 64); err != nil {
            errors = append(errors, importDomain.ValidationError{
                Column:  "monthly_rent",
                Value:   rent,
                Message: "must be a valid number",
            })
        }
    }

    // Validate lease status if provided
    if status := record["lease_status"]; status != "" {
        validStatuses := map[string]bool{
            "draft": true, "pending": true, "active": true,
            "expired": true, "terminated": true,
        }
        if !validStatuses[strings.ToLower(status)] {
            errors = append(errors, importDomain.ValidationError{
                Column:  "lease_status",
                Value:   status,
                Message: "invalid status (must be: draft, pending, active, expired, or terminated)",
            })
        }
    }

    return errors
}

// ProcessRecord processes a single lease import record
func (p *LeaseImportProcessor) ProcessRecord(
    ctx context.Context,
    record map[string]string,
    tenantID, userID domain.ID,
    options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
    result := &importDomain.ProcessResult{
        Success: false,
        Action:  importDomain.ImportActionFailed,
    }

    // Validate first
    validationErrors := p.ValidateRecord(ctx, record)
    if len(validationErrors) > 0 {
        result.ValidationErrors = validationErrors
        return result, nil
    }

    // Skip if validate-only
    if options.ValidateOnly {
        result.Success = true
        result.Action = importDomain.ImportActionSkipped
        return result, nil
    }

    // TODO: Implement actual lease creation via leaseService
    // This requires:
    // 1. Looking up property by address
    // 2. Looking up or creating renter by email
    // 3. Creating the lease with fees

    result.Success = true
    result.Action = importDomain.ImportActionCreated
    return result, nil
}

// PreProcess is called before processing starts
func (p *LeaseImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
    return nil
}

// PostProcess is called after processing completes
func (p *LeaseImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
    return nil
}

// SupportsOperation checks if an operation is supported
func (p *LeaseImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
    switch operation {
    case importDomain.OperationCreate, importDomain.OperationValidate:
        return true
    default:
        return false
    }
}

// parseOneTimeFees parses "Admin Fee:15000:false;Key Deposit:5000:true" format
func parseOneTimeFees(input string) []map[string]interface{} {
    if input == "" {
        return nil
    }

    var fees []map[string]interface{}
    parts := strings.Split(input, ";")

    for _, part := range parts {
        fields := strings.Split(strings.TrimSpace(part), ":")
        if len(fields) >= 2 {
            amount, _ := strconv.ParseInt(fields[1], 10, 64)
            refundable := false
            if len(fields) >= 3 {
                refundable = strings.ToLower(fields[2]) == "true"
            }
            fees = append(fees, map[string]interface{}{
                "name":       fields[0],
                "amount":     amount,
                "refundable": refundable,
                "mandatory":  true,
            })
        }
    }
    return fees
}

// parseRecurringFees parses "Parking:10000:monthly;Internet:7500:monthly" format
func parseRecurringFees(input string) []map[string]interface{} {
    if input == "" {
        return nil
    }

    var fees []map[string]interface{}
    parts := strings.Split(input, ";")

    for _, part := range parts {
        fields := strings.Split(strings.TrimSpace(part), ":")
        if len(fields) >= 3 {
            amount, _ := strconv.ParseInt(fields[1], 10, 64)
            fees = append(fees, map[string]interface{}{
                "name":      fields[0],
                "amount":    amount,
                "frequency": fields[2],
                "mandatory": true,
            })
        }
    }
    return fees
}
```

#### 10.2.4 Register Lease Processor

**File:** `cmd/api/bootstrap/modules/import.go`

```go
// In the import module initialization, register the lease processor:

leaseProcessor := processors.NewLeaseImportProcessor(leaseService)
importRegistry.Register(leaseProcessor)
```

#### 10.2.5 CSV Template File

**File:** `examples/csv-templates/leases_import_template.csv`

```csv
property_address,unit_number,renter_first_name,renter_last_name,renter_email,renter_phone,renter_secondary_phone,lease_start_date,lease_end_date,monthly_rent,security_deposit,payment_day,lease_status,one_time_fees,recurring_fees
789 Oak Ave,1A,Alice,Smith,alice.smith@example.com,+1-555-0789,+1-555-0790,2024-01-01,2024-12-31,120000,240000,1,active,"Admin Fee:15000:false;Key Deposit:5000:true","Amenity Fee:5000:monthly;Internet:7500:monthly"
321 Pine St,5B,Bob,Johnson,bob.johnson@example.com,+1-555-0321,,2024-03-01,2025-02-28,180000,360000,1,active,,"Parking:10000:monthly"
456 Elm Street,,Carol,Williams,carol.williams@example.com,+1-555-0456,+1-555-0457,2024-06-01,2025-05-31,150000,300000,1,pending,"Cleaning Deposit:20000:true",
```

### 10.3 CSV Fee Format Specification

For bulk imports, fees use a simplified semicolon-separated format:

**One-Time Fees Format:**
```
name:amount:refundable[;name:amount:refundable;...]
```

Examples:
- Single fee: `Admin Fee:150:false`
- Multiple fees: `Admin Fee:150:false;Key Deposit:50:true;Cleaning Deposit:200:true`

**Recurring Fees Format:**
```
name:amount:frequency[;name:amount:frequency;...]
```

Examples:
- Single fee: `Parking:100:monthly`
- Multiple fees: `Parking:100:monthly;Internet:75:monthly;Amenity Fee:50:monthly`

**Valid frequency values:** `monthly`, `quarterly`, `annually`

### 10.4 Implementation Tasks for Import

| Task | Effort | Owner |
|------|--------|-------|
| Update owner import processor with secondary_phone | 1h | Backend |
| Update owner import template | 0.5h | Backend |
| Update CSV template file for owners | 0.25h | Backend |
| Update renter import processor with secondary_phone | 1h | Backend |
| Update renter import template | 0.5h | Backend |
| Create/update lease import processor with renter_secondary_phone and fees | 3h | Backend |
| Update lease import template | 0.5h | Backend |
| Add fee parsing utilities | 1h | Backend |
| Unit tests for fee parsing and secondary phone | 1.5h | Backend |
| Update import documentation | 1h | Docs |
| E2E import tests with new fields | 2h | QA |
