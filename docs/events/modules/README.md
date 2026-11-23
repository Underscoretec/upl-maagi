# Module-Specific Event Guides

This directory contains detailed event documentation for each business module in the MAAGI system.

## Available Guides

### Core Business Modules
- [Property Events](./property-events.md) - Property lifecycle and ownership events
- [Financial Events](./financial-events.md) - Payments, invoices, and transactions
- [Rental Events](./rental-events.md) - Lease management and tenant operations
- [User & Auth Events](./user-auth-events.md) - Authentication and user management

### Supporting Modules
- [Maintenance Events](./maintenance-events.md) - Property maintenance and work orders

## Guide Structure

Each module guide follows this structure:

1. **Overview** - Module purpose and scope
2. **Event Types** - Detailed event catalog
3. **Event Flows** - Common event sequences
4. **Usage Examples** - Code examples for publishing and consuming
5. **Integration Points** - Cross-module dependencies
6. **Best Practices** - Module-specific recommendations

## Quick Navigation

### By Business Domain

| Domain | Events | Stream | Guide |
|--------|--------|--------|-------|
| Property Management | 7 events | `property-events` | [property-events.md](./property-events.md) |
| Financial Operations | 22 events | `financial-events` | [financial-events.md](./financial-events.md) |
| Rental Operations | 24 events | `rental-events` | [rental-events.md](./rental-events.md) |
| User Management | 10 events | `user-events` | [user-auth-events.md](./user-auth-events.md) |
| Authentication | 8 events | `auth-events` | [user-auth-events.md](./user-auth-events.md) |
| Maintenance | 17 events | `maintenance-events` | [maintenance-events.md](./maintenance-events.md) |

### By Use Case

| Use Case | Relevant Modules |
|----------|------------------|
| **Onboarding new property** | Property → Listing → Financial |
| **Lease creation** | Rental → Financial → User |
| **Tenant screening** | Rental → User → Auth |
| **Maintenance request** | Maintenance → Property → Financial |
| **Invoice generation** | Financial → Rental → Property |
| **Commission calculation** | Financial → Rental → User |

## See Also

- [Event Catalog](../event-catalog.md) - Complete event registry
- [Pattern Guides](../patterns/README.md) - Architectural patterns
- [NATS Architecture](../../architecture/nats-event-driven-architecture.md) - System architecture

---

**Last Updated**: 2025-11-08
