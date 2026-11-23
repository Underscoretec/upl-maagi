# MAAGI Financial API Documentation

## Overview

The MAAGI Financial API provides comprehensive financial management capabilities for real estate operations, including invoicing, payments, revenue tracking, commission management, and financial reporting.

## API Base URL
```
http://localhost:8080/api/v1
```

## Authentication

All API endpoints (except webhooks) require Bearer token authentication:

```http
Authorization: Bearer {access_token}
```

The access token is obtained from the authentication endpoint and contains user and tenant information in JWT claims. See the [Authentication API](../bruno/MAAGI_REST_APIs/MAAGI_REST_APIs/Authentication/) for login endpoints.

### Getting an Access Token

```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "admin@maagi-demo.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 3600,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440300",
    "email": "admin@maagi-demo.com",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001"
  }
}
```

## Core Financial Modules

### 1. Invoice Management

#### Create Invoice
```http
POST /invoices
Content-Type: application/json
Authorization: Bearer {access_token}

{
  "invoice_number": "INV-2025-001",
  "client_id": "uuid-client-id",
  "amount": {
    "amount": 100000,
    "currency": "XOF"
  },
  "due_date": "2025-09-10T00:00:00Z",
  "description": "Property rental fee for January 2025",
  "items": [
    {
      "description": "Monthly rent",
      "quantity": 1,
      "unit_price": {
        "amount": 80000,
        "currency": "XOF"
      }
    },
    {
      "description": "Service charge",
      "quantity": 1,
      "unit_price": {
        "amount": 20000,
        "currency": "XOF"
      }
    }
  ]
}
```

#### List Invoices
```http
GET /invoices?page=1&limit=20&status=pending
Authorization: Bearer {access_token}
```

#### Get Invoice Details
```http
GET /invoices/{invoice-id}
Authorization: Bearer {access_token}
```

#### Preview Invoice as HTML
Read-only HTML render of a persisted invoice — no PDF, no document persisted, no
event. Dates render in the tenant's country civil format. Returns `text/html`.
```http
GET /invoices/{invoice-id}/preview
Authorization: Bearer {access_token}
```

#### Preview a Draft Invoice (Proforma) as HTML
Renders an HTML preview from a draft request **without persisting anything** —
the proforma primitive. Same construction as create, so the preview matches what
would be issued. Returns `text/html`.
```http
POST /invoices/preview
Content-Type: application/json
Authorization: Bearer {access_token}

{
  "client_id": "…",
  "client_name": "…",
  "client_email": "…",
  "title": "Proforma",
  "currency": "XOF",
  "type": "rental",
  "due_date": "2026-09-20T00:00:00Z",
  "items": [{ "description": "Rent", "quantity": 1, "unit_price": 90000 }]
}
```

#### Update Invoice Status
```http
PUT /invoices/{invoice-id}/status
Content-Type: application/json
Authorization: Bearer {access_token}

{
  "status": "paid",
  "notes": "Payment received via mobile money"
}
```

#### Mark Invoice as Paid
```http
POST /invoices/{invoice-id}/mark-paid
Content-Type: application/json

{
  "payment_method": "mobile_money",
  "payment_reference": "MM-TXN-123456",
  "paid_amount": {
    "amount": 100000,
    "currency": "XOF"
  }
}
```

#### Get Invoice Statistics
```http
GET /invoices/stats?from=2025-01-01&to=2025-12-31
```

**Response:**
```json
{
  "total_invoices": 156,
  "total_amount": {
    "amount": 15600000,
    "currency": "XOF"
  },
  "paid_amount": {
    "amount": 12480000,
    "currency": "XOF"
  },
  "outstanding_amount": {
    "amount": 3120000,
    "currency": "XOF"
  },
  "overdue_count": 12,
  "average_amount": {
    "amount": 100000,
    "currency": "XOF"
  }
}
```

### 2. Payment Processing

#### Initiate Payment
```http
POST /payments
Content-Type: application/json
Authorization: Bearer {access_token}

{
  "payer_id": "uuid-payer-id",
  "payee_id": "uuid-payee-id",
  "amount": {
    "amount": 50000,
    "currency": "XOF"
  },
  "payment_method": "mobile_money",
  "description": "Commission payment to agent",
  "invoice_id": "uuid-invoice-id",
  "metadata": {
    "phone_number": "+223XXXXXXXX",
    "provider": "orange_money"
  }
}
```

#### List Payments
```http
GET /payments?page=1&limit=20&status=completed&method=mobile_money
```

#### Get Payment Details
```http
GET /payments/{payment-id}
```

#### Refund Payment
```http
POST /payments/{payment-id}/refund
Content-Type: application/json

{
  "refund_amount": {
    "amount": 25000,
    "currency": "XOF"
  },
  "reason": "Partial refund due to service issue"
}
```

#### Payment Statistics
```http
GET /payments/stats?from=2025-01-01&to=2025-12-31
```

#### Payment Method Analytics
```http
GET /payments/method-analytics?period=monthly
```

**Response:**
```json
{
  "period": "monthly",
  "analytics": [
    {
      "method": "mobile_money",
      "transaction_count": 245,
      "total_amount": {
        "amount": 12250000,
        "currency": "XOF"
      },
      "success_rate": 94.2,
      "average_amount": {
        "amount": 50000,
        "currency": "XOF"
      }
    },
    {
      "method": "bank_transfer",
      "transaction_count": 89,
      "total_amount": {
        "amount": 8900000,
        "currency": "XOF"
      },
      "success_rate": 98.9,
      "average_amount": {
        "amount": 100000,
        "currency": "XOF"
      }
    }
  ]
}
```

### 3. Payment Webhooks

Payment webhooks handle callbacks from payment providers.

#### Handle Payment Webhook
```http
POST /payments/webhooks/{provider}
Content-Type: application/json

{
  "transaction_id": "provider-txn-123",
  "reference": "MAAGI-PAY-456",
  "status": "completed",
  "amount": {
    "amount": 50000,
    "currency": "XOF"
  },
  "timestamp": "2025-08-11T10:30:00Z",
  "signature": "webhook-signature-hash"
}
```

### 4. Revenue Management

#### Create Revenue Record
```http
POST /revenue
Content-Type: application/json

{
  "amount": {
    "amount": 200000,
    "currency": "XOF"
  },
  "source": "property_sale",
  "description": "Commission from property sale at Bamako",
  "property_id": "uuid-property-id",
  "recognized_date": "2025-08-11T00:00:00Z",
  "category": "sales_commission"
}
```

#### Revenue Statistics
```http
GET /revenue/stats?from=2025-01-01&to=2025-12-31&period=monthly
```

**Response:**
```json
{
  "total_revenue": {
    "amount": 25000000,
    "currency": "XOF"
  },
  "period_growth": 15.2,
  "monthly_breakdown": [
    {
      "month": "2025-01",
      "amount": {
        "amount": 2100000,
        "currency": "XOF"
      },
      "growth": 12.5
    }
  ],
  "top_sources": [
    {
      "source": "property_sales",
      "amount": {
        "amount": 15000000,
        "currency": "XOF"
      },
      "percentage": 60.0
    }
  ]
}
```

#### Revenue Growth Analysis
```http
GET /revenue/growth-analysis?period=quarterly&compare_years=2
```

#### Revenue by Category Report
```http
GET /revenue/category-report?from=2025-01-01&to=2025-12-31
```

#### Revenue Projections
```http
GET /revenue/projections?months=6&model=linear
```

#### Revenue Time Series
```http
GET /revenue/time-series?from=2025-01-01&to=2025-12-31&interval=weekly
```

### 5. Transaction Management

Transactions are automatically created for various financial activities.

#### Get Transaction Details
```http
GET /transactions/{transaction-id}
```

#### List Transactions
```http
GET /transactions?page=1&limit=20&type=sale&agent_id=uuid-agent-id
```

### 6. Commission Management

#### Commission Calculation
Commissions are automatically calculated based on transactions.

#### List Agent Commissions
```http
GET /commissions?agent_id=uuid-agent-id&status=unpaid
```

#### Mark Commission as Paid
```http
POST /commissions/{commission-id}/mark-paid
Content-Type: application/json

{
  "payment_id": "uuid-payment-id",
  "paid_date": "2025-08-11T10:30:00Z"
}
```

### 7. Financial Reporting

#### Financial Summary
```http
GET /reporting/financial-summary?from=2025-01-01&to=2025-12-31
```

**Response:**
```json
{
  "summary": {
    "total_revenue": {
      "amount": 25000000,
      "currency": "XOF"
    },
    "total_expenses": {
      "amount": 8000000,
      "currency": "XOF"
    },
    "net_profit": {
      "amount": 17000000,
      "currency": "XOF"
    },
    "profit_margin": 68.0
  },
  "key_metrics": {
    "active_properties": 89,
    "completed_transactions": 145,
    "commission_earned": {
      "amount": 3250000,
      "currency": "XOF"
    },
    "outstanding_invoices": {
      "amount": 1200000,
      "currency": "XOF"
    }
  }
}
```

#### Generate Financial Report
```http
GET /reporting/financial-report?from=2025-01-01&to=2025-12-31&format=detailed
```

#### Agent Performance Ranking
```http
GET /reporting/agent-performance?from=2025-01-01&to=2025-12-31&top=10
```

**Response:**
```json
{
  "period": {
    "from": "2025-01-01",
    "to": "2025-12-31"
  },
  "rankings": [
    {
      "rank": 1,
      "agent_id": "uuid-agent-1",
      "agent_name": "Amadou Traore",
      "total_sales": {
        "amount": 45000000,
        "currency": "XOF"
      },
      "commission_earned": {
        "amount": 2250000,
        "currency": "XOF"
      },
      "properties_sold": 15,
      "average_sale_value": {
        "amount": 3000000,
        "currency": "XOF"
      }
    }
  ]
}
```

#### Anomaly Detection
```http
GET /reporting/anomalies?from=2025-01-01&to=2025-12-31&threshold=high
```

#### Transaction Statistics
```http
GET /reporting/transaction-stats?from=2025-01-01&to=2025-12-31&group_by=month
```

#### Commission Statistics
```http
GET /reporting/commission-stats?from=2025-01-01&to=2025-12-31&agent_id=uuid-agent-id
```

## Error Handling

### Standard Error Response Format
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request parameters",
    "details": {
      "field": "amount",
      "reason": "Amount must be greater than zero"
    },
    "timestamp": "2025-08-11T10:30:00Z",
    "request_id": "req-uuid-123"
  }
}
```

### Common Error Codes

| Code | Description | HTTP Status |
|------|-------------|-------------|
| `VALIDATION_ERROR` | Request validation failed | 400 |
| `UNAUTHORIZED` | Authentication required | 401 |
| `FORBIDDEN` | Insufficient permissions | 403 |
| `NOT_FOUND` | Resource not found | 404 |
| `DUPLICATE_RESOURCE` | Resource already exists | 409 |
| `INSUFFICIENT_FUNDS` | Payment amount exceeds available balance | 422 |
| `PAYMENT_FAILED` | Payment processing failed | 422 |
| `INTERNAL_ERROR` | Server error | 500 |

## Data Models

### Money Object
```json
{
  "amount": 100000,
  "currency": "XOF"
}
```

### Invoice Status
- `draft` - Invoice created but not sent
- `sent` - Invoice sent to client
- `paid` - Invoice fully paid
- `partial_paid` - Invoice partially paid
- `overdue` - Invoice past due date
- `cancelled` - Invoice cancelled

### Payment Status
- `pending` - Payment initiated but not processed
- `processing` - Payment being processed
- `completed` - Payment successfully completed
- `failed` - Payment failed
- `cancelled` - Payment cancelled
- `refunded` - Payment refunded

### Payment Methods
- `mobile_money` - Mobile money (Orange Money, MTN, Wave)
- `bank_transfer` - Bank transfer
- `cash` - Cash payment
- `check` - Check payment
- `card` - Credit/Debit card

## Rate Limiting

API endpoints are rate-limited to prevent abuse:
- **Standard endpoints**: 100 requests per minute
- **Reporting endpoints**: 20 requests per minute
- **Webhook endpoints**: 1000 requests per minute

Rate limit headers:
```http
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1625097600
```

## Pagination

List endpoints support pagination:

**Request:**
```http
GET /invoices?page=1&limit=20&sort=created_at&order=desc
```

**Response:**
```json
{
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 156,
    "total_pages": 8,
    "has_next": true,
    "has_prev": false
  }
}
```

## Filtering and Sorting

Most list endpoints support filtering and sorting:

**Query Parameters:**
- `page` - Page number (default: 1)
- `limit` - Items per page (default: 20, max: 100)
- `sort` - Sort field (e.g., `created_at`, `amount`, `status`)
- `order` - Sort order (`asc` or `desc`)
- `from` - Start date filter (ISO 8601)
- `to` - End date filter (ISO 8601)
- `status` - Status filter
- Various model-specific filters

**Example:**
```http
GET /payments?status=completed&method=mobile_money&from=2025-01-01&to=2025-12-31&sort=amount&order=desc&limit=50
```

## Webhook Security

Webhook endpoints verify signatures to ensure authenticity:

1. **Signature Header**: `X-Webhook-Signature`
2. **Verification**: HMAC-SHA256 with webhook secret
3. **Timestamp**: Must be within 5 minutes of current time

**Example Verification (Node.js):**
```javascript
const crypto = require('crypto');

function verifyWebhook(payload, signature, secret) {
  const hmac = crypto.createHmac('sha256', secret);
  hmac.update(payload);
  const computed = hmac.digest('hex');
  return crypto.timingSafeEqual(
    Buffer.from(signature, 'hex'),
    Buffer.from(computed, 'hex')
  );
}
```

## Development and Testing

### Test Environment
```
Base URL: http://localhost:8080/api/v1
```

### Test Credentials
Use the following test UUIDs for development:
- Test Tenant ID: `550e8400-e29b-41d4-a716-446655440001`
- Test User ID: `550e8400-e29b-41d4-a716-446655440002`

### Sample Postman Collection
A Postman collection with all endpoints and examples is available in the `/docs` directory.

## Monitoring and Observability

### Health Check
```http
GET /health
```

### Database Health Check
```http
GET /health/db
```

### Metrics Endpoint
```http
GET /metrics
```

## Support and Contact

For API support or questions:
- **Documentation**: `/docs/financial-api.md`
- **Integration Tests**: `/internal/modules/financial/integration_tests/`
- **Test Scripts**: `/scripts/test_financial_api.go`

## Changelog

### Version 1.0.0 (2025-08-11)
- Initial release of Financial API
- Complete invoice management system
- Payment processing with mobile money support
- Revenue tracking and analytics
- Commission management
- Comprehensive financial reporting
- PaymentWorkflow with GORM Value/Scanner interfaces
- Event-driven architecture with NATS integration
- Full authentication and authorization
- Webhook support for payment providers