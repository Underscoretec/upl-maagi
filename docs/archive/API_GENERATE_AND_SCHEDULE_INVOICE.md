# Generate Invoice Immediately and Create Recurring Schedule API

## Overview

This API endpoint allows you to **generate a PDF invoice immediately** and **create a recurring schedule** for automated future invoice generation—all in a single API call.

### Endpoint
```
POST /api/v1/recurring-schedules/generate-and-schedule
```

### What it does
1. **Immediate Invoice Generation**: Creates an invoice with the specified details and triggers PDF generation immediately
2. **Recurring Schedule Setup**: Creates a recurring schedule that will automatically generate invoices based on the frequency you specify (daily, weekly, monthly, yearly)
3. **Optional Email Delivery**: If `auto_send` is enabled, the invoice is automatically sent to the client's email

---

## Authentication

Requires authentication with a bearer token. The user must have the `financial:create` permission.

```
Authorization: Bearer <your-token>
```

---

## Request Body

### Example Request
```json
{
  "client_id": "550e8400-e29b-41d4-a716-446655440000",
  "client_name": "John Doe",
  "client_email": "john.doe@example.com",
  "client_phone": "+1234567890",
  "invoice_title": "Monthly Rent - Apartment 101",
  "invoice_description": "Monthly rent payment for Apartment 101",
  "currency": "XOF",
  "tax_rate": 18.0,
  "items": [
    {
      "description": "Apartment Rent",
      "quantity": 1.0,
      "unit_price": {
        "amount": 250000,
        "currency": "XOF"
      },
      "tax_rate": 18.0,
      "category": "rent"
    }
  ],
  "schedule_name": "Monthly Rent - Apartment 101",
  "schedule_description": "Recurring monthly rent invoice for Apartment 101",
  "frequency": "monthly",
  "interval": 1,
  "start_date": "2025-12-01T00:00:00Z",
  "end_date": null,
  "days_in_advance": 5,
  "due_days_offset": 30,
  "auto_send": true,
  "max_occurrences": null,
  "property_id": "660e8400-e29b-41d4-a716-446655440001",
  "payment_terms": "Net 30",
  "payment_methods": ["bank_transfer", "mobile_money"],
  "template": "standard",
  "language": "fr",
  "notes": "Thank you for your prompt payment",
  "terms": "Payment due within 30 days",
  "tags": ["rent", "recurring"]
}
```

### Required Fields

| Field | Type | Description |
|-------|------|-------------|
| `client_id` | UUID | Unique identifier of the client |
| `client_name` | string | Full name of the client |
| `client_email` | string | Valid email address of the client |
| `invoice_title` | string | Title for the invoice |
| `currency` | string | Currency code (e.g., "XOF", "USD", "EUR") |
| `items` | array | Array of invoice line items (minimum 1 item) |
| `schedule_name` | string | Name for the recurring schedule |
| `frequency` | string | Frequency of recurrence: `"daily"`, `"weekly"`, `"monthly"`, `"yearly"` |
| `interval` | integer | Interval between occurrences (min: 1) |
| `start_date` | datetime | When the recurring schedule should start |

### Optional Fields

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `client_phone` | string | - | Client's phone number |
| `invoice_description` | string | - | Description for the invoice |
| `tax_rate` | float | 0.0 | Tax rate percentage (0-100) |
| `schedule_description` | string | - | Description for the recurring schedule |
| `end_date` | datetime | null | When the recurring schedule should end (null = no end) |
| `days_in_advance` | integer | 0 | Days before due date to generate invoice |
| `due_days_offset` | integer | 0 | Days after generation date when invoice is due |
| `auto_send` | boolean | false | Automatically send invoice via email |
| `max_occurrences` | integer | null | Maximum number of invoices to generate (null = unlimited) |
| `property_id` | UUID | - | Associated property ID |
| `contract_id` | UUID | - | Associated contract ID |
| `project_id` | UUID | - | Associated project ID |
| `payment_terms` | string | - | Payment terms description |
| `payment_methods` | array | [] | Accepted payment methods |
| `template` | string | "standard" | Invoice template to use |
| `language` | string | "en" | Language for invoice (e.g., "en", "fr") |
| `notes` | string | - | Additional notes on invoice |
| `terms` | string | - | Terms and conditions |
| `tags` | array | [] | Tags for categorization |

### Item Structure

Each item in the `items` array should have:

```json
{
  "description": "Item description",
  "quantity": 1.0,
  "unit_price": {
    "amount": 10000,
    "currency": "XOF"
  },
  "tax_rate": 18.0,
  "category": "rent",
  "product_code": "RENT-001",
  "property_id": "optional-property-id",
  "service_id": "optional-service-id"
}
```

### Frequency Options

- `"daily"` - Generate invoice every day(s)
- `"weekly"` - Generate invoice every week(s)
- `"monthly"` - Generate invoice every month(s)
- `"yearly"` - Generate invoice every year(s)

The `interval` field determines how often within that frequency (e.g., `interval: 2` with `frequency: "monthly"` means every 2 months).

---

## Response

### Success Response (201 Created)

```json
{
  "success": true,
  "message": "Invoice FACT-2025-001 created and recurring schedule Monthly Rent - Apartment 101 established for monthly invoices",
  "invoice_id": "770e8400-e29b-41d4-a716-446655440002",
  "invoice_number": "FACT-2025-001",
  "schedule_id": "880e8400-e29b-41d4-a716-446655440003",
  "schedule_name": "Monthly Rent - Apartment 101",
  "pdf_generated": true,
  "email_sent": true,
  "next_generation_at": "2025-12-01T00:00:00Z",
  "total_amount": {
    "amount": 295000,
    "currency": "XOF"
  },
  "invoice": {
    "id": "770e8400-e29b-41d4-a716-446655440002",
    "invoice_number": "FACT-2025-001",
    "client_name": "John Doe",
    "total_amount": {
      "amount": 295000,
      "currency": "XOF"
    },
    "currency": "XOF",
    "status": "draft",
    "due_date": "2025-12-05T00:00:00Z",
    "created_at": "2025-11-05T10:30:00Z"
  },
  "schedule": {
    "id": "880e8400-e29b-41d4-a716-446655440003",
    "name": "Monthly Rent - Apartment 101",
    "description": "Recurring monthly rent invoice for Apartment 101",
    "client_id": "550e8400-e29b-41d4-a716-446655440000",
    "client_name": "John Doe",
    "client_email": "john.doe@example.com",
    "frequency": "monthly",
    "interval": 1,
    "start_date": "2025-12-01T00:00:00Z",
    "next_generation": "2025-12-01T00:00:00Z",
    "status": "active",
    "auto_send": true,
    "current_occurrence": 0,
    "total_generated": 0,
    "created_at": "2025-11-05T10:30:00Z"
  }
}
```

### Error Response (400 Bad Request)

```json
{
  "success": false,
  "message": "Invalid request body",
  "error": "Field validation for 'ClientEmail' failed on the 'email' tag"
}
```

### Error Response (401 Unauthorized)

```json
{
  "success": false,
  "message": "Authentication required",
  "error": "tenant_id not found"
}
```

### Error Response (500 Internal Server Error)

```json
{
  "success": false,
  "message": "Failed to generate invoice and create schedule",
  "error": "database connection error"
}
```

---

## Usage Examples

### cURL Example

```bash
curl -X POST https://api.example.com/api/v1/recurring-schedules/generate-and-schedule \
  -H "Authorization: Bearer your-token-here" \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": "550e8400-e29b-41d4-a716-446655440000",
    "client_name": "John Doe",
    "client_email": "john.doe@example.com",
    "invoice_title": "Monthly Rent - Apartment 101",
    "currency": "XOF",
    "items": [{
      "description": "Apartment Rent",
      "quantity": 1.0,
      "unit_price": {"amount": 250000, "currency": "XOF"},
      "tax_rate": 18.0
    }],
    "schedule_name": "Monthly Rent Schedule",
    "frequency": "monthly",
    "interval": 1,
    "start_date": "2025-12-01T00:00:00Z",
    "due_days_offset": 30,
    "auto_send": true
  }'
```

### JavaScript/TypeScript Example

```typescript
const response = await fetch('/api/v1/recurring-schedules/generate-and-schedule', {
  method: 'POST',
  headers: {
    'Authorization': `Bearer ${token}`,
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    client_id: '550e8400-e29b-41d4-a716-446655440000',
    client_name: 'John Doe',
    client_email: 'john.doe@example.com',
    invoice_title: 'Monthly Rent - Apartment 101',
    currency: 'XOF',
    items: [{
      description: 'Apartment Rent',
      quantity: 1.0,
      unit_price: { amount: 250000, currency: 'XOF' },
      tax_rate: 18.0
    }],
    schedule_name: 'Monthly Rent Schedule',
    frequency: 'monthly',
    interval: 1,
    start_date: '2025-12-01T00:00:00Z',
    due_days_offset: 30,
    auto_send: true
  })
});

const result = await response.json();
console.log('Invoice ID:', result.invoice_id);
console.log('Schedule ID:', result.schedule_id);
console.log('Next invoice will be generated at:', result.next_generation_at);
```

### Python Example

```python
import requests
import json

url = "https://api.example.com/api/v1/recurring-schedules/generate-and-schedule"
headers = {
    "Authorization": f"Bearer {token}",
    "Content-Type": "application/json"
}

data = {
    "client_id": "550e8400-e29b-41d4-a716-446655440000",
    "client_name": "John Doe",
    "client_email": "john.doe@example.com",
    "invoice_title": "Monthly Rent - Apartment 101",
    "currency": "XOF",
    "items": [{
        "description": "Apartment Rent",
        "quantity": 1.0,
        "unit_price": {"amount": 250000, "currency": "XOF"},
        "tax_rate": 18.0
    }],
    "schedule_name": "Monthly Rent Schedule",
    "frequency": "monthly",
    "interval": 1,
    "start_date": "2025-12-01T00:00:00Z",
    "due_days_offset": 30,
    "auto_send": True
}

response = requests.post(url, headers=headers, json=data)
result = response.json()

print(f"Invoice ID: {result['invoice_id']}")
print(f"Schedule ID: {result['schedule_id']}")
print(f"Next generation: {result['next_generation_at']}")
```

---

## How It Works

### Flow Diagram

```
┌─────────────────────────────────────────────────────────────┐
│  Client makes POST request with invoice and schedule data   │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 1: Create Immediate Invoice                           │
│  - Generate invoice with specified details                  │
│  - Calculate totals with tax                                │
│  - Assign invoice number                                    │
│  - Set due date based on due_days_offset                    │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 2: Trigger PDF Generation                             │
│  - Publish InvoiceCreated event                             │
│  - Invoice module listens and generates PDF                 │
│  - PDF saved to storage                                     │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 3: Optional Email Delivery                            │
│  - If auto_send=true, send email with PDF attachment        │
│  - Email sent to client_email                               │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 4: Create Recurring Schedule                          │
│  - Set up schedule with frequency and interval              │
│  - Calculate next_generation date                           │
│  - Store schedule in database                               │
│  - Schedule status: active                                  │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 5: Return Success Response                            │
│  - Invoice details                                          │
│  - Schedule details                                         │
│  - Next generation date                                     │
└─────────────────────────────────────────────────────────────┘
```

### Future Automated Generation

Once created, the recurring schedule will:

1. **Run Daily**: A cron job runs at 6:00 AM UTC daily
2. **Check Due Schedules**: Identifies schedules ready for generation
3. **Auto-Generate Invoices**: Creates invoices automatically based on the template
4. **Generate PDFs**: Automatically creates PDF for each invoice
5. **Send Emails**: If `auto_send` is enabled, emails are sent automatically
6. **Update Schedule**: Calculates next generation date and updates occurrence count

---

## Common Use Cases

### 1. Monthly Rent Invoices
Generate the first month's rent invoice immediately and set up automatic monthly generation:

```json
{
  "invoice_title": "Rent - November 2025",
  "frequency": "monthly",
  "interval": 1,
  "start_date": "2025-12-01T00:00:00Z",
  "due_days_offset": 7
}
```

### 2. Quarterly Service Fees
Generate Q4 invoice now and schedule quarterly invoices:

```json
{
  "invoice_title": "Q4 2025 Service Fee",
  "frequency": "monthly",
  "interval": 3,
  "start_date": "2026-01-01T00:00:00Z"
}
```

### 3. Weekly Cleaning Services
Generate this week's invoice and set up weekly recurring:

```json
{
  "invoice_title": "Weekly Cleaning - Week 45",
  "frequency": "weekly",
  "interval": 1,
  "start_date": "2025-11-12T00:00:00Z",
  "max_occurrences": 52
}
```

### 4. Annual Property Tax
Generate current year's tax invoice and schedule next year:

```json
{
  "invoice_title": "Property Tax 2025",
  "frequency": "yearly",
  "interval": 1,
  "start_date": "2026-01-01T00:00:00Z"
}
```

---

## Benefits

✅ **Single API Call**: No need to call separate endpoints for invoice creation and schedule setup  
✅ **Immediate Results**: Get your first invoice and PDF generated right away  
✅ **Automation Ready**: Recurring schedule is set up for future automated generation  
✅ **Flexible Scheduling**: Support for daily, weekly, monthly, and yearly frequencies  
✅ **Email Integration**: Optional automatic email delivery  
✅ **Full Control**: Set start dates, end dates, max occurrences, and due date offsets  

---

## Related Endpoints

- `POST /api/v1/invoices` - Create a single invoice without recurring schedule
- `POST /api/v1/recurring-schedules` - Create only a recurring schedule (no immediate invoice)
- `POST /api/v1/recurring-schedules/trigger-generation` - Manually trigger generation for all due schedules
- `GET /api/v1/recurring-schedules/:id` - Get schedule details
- `POST /api/v1/recurring-schedules/:id/pause` - Pause a schedule
- `POST /api/v1/recurring-schedules/:id/resume` - Resume a schedule

---

## Notes

- The immediate invoice is created with status `draft` initially
- PDF generation happens asynchronously via event bus
- The schedule's first occurrence count starts at 0 (immediate invoice doesn't count as an occurrence)
- If the schedule's `start_date` is in the past, the next generation will be calculated from now
- Make sure the `client_email` is valid if using `auto_send: true`

---

## Support

For issues or questions about this API endpoint, please contact the development team or check the main API documentation.
