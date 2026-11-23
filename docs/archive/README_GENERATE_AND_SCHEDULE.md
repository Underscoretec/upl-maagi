# Generate Invoice Immediately + Create Recurring Schedule - Implementation Complete ✅

## What Was Implemented

A new API endpoint that allows you to **generate a PDF invoice immediately** and **create a recurring schedule** for automated future invoices—all in **one API call**.

## Endpoint

```
POST /api/v1/recurring-schedules/generate-and-schedule
```

## Quick Example

```bash
curl -X POST http://localhost:8080/api/v1/recurring-schedules/generate-and-schedule \
  -H "Authorization: Bearer YOUR_TOKEN" \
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

## What Happens

1. ✅ Invoice is created with status `draft`
2. ✅ PDF generation is triggered automatically via event bus
3. ✅ Email is sent to client (if `auto_send: true`)
4. ✅ Recurring schedule is created for future invoices
5. ✅ Next generation date is calculated based on frequency

## Files Modified/Created

### Core Implementation
- `internal/modules/financial/application/services/recurring_invoice_generation_service.go` - Service logic
- `internal/modules/financial/presentation/handlers/recurring_schedule_handler.go` - HTTP handler
- `internal/modules/financial/presentation/handlers/recurring_schedule_types.go` - Request/Response types
- `internal/modules/financial/presentation/routes/financial_routes.go` - Route registration

### Documentation
- `docs/API_GENERATE_AND_SCHEDULE_INVOICE.md` - Complete API documentation
- `docs/IMPLEMENTATION_GENERATE_AND_SCHEDULE.md` - Implementation details
- `docs/README_GENERATE_AND_SCHEDULE.md` - This file

### Examples
- `examples/test_generate_and_schedule_api.go` - Usage examples in Go

## Features

✅ **Single API Call** - No need to call separate endpoints  
✅ **Immediate Invoice** - First invoice generated right away  
✅ **Automatic PDF** - PDF generated via event bus  
✅ **Email Integration** - Optional automatic email delivery  
✅ **Flexible Scheduling** - Daily, weekly, monthly, yearly frequencies  
✅ **Full Control** - Start dates, end dates, max occurrences, intervals  
✅ **Multi-Currency** - Support for any currency (XOF, USD, EUR, etc.)  
✅ **Multi-Language** - Invoice templates in multiple languages  

## Use Cases

### 1. Monthly Rent
```json
{
  "invoice_title": "Rent - November 2025",
  "frequency": "monthly",
  "interval": 1
}
```

### 2. Quarterly Fees
```json
{
  "invoice_title": "Q4 2025 Service Fee",
  "frequency": "monthly",
  "interval": 3
}
```

### 3. Weekly Services
```json
{
  "invoice_title": "Weekly Cleaning",
  "frequency": "weekly",
  "interval": 1,
  "max_occurrences": 52
}
```

### 4. Annual Invoices
```json
{
  "invoice_title": "Property Tax 2025",
  "frequency": "yearly",
  "interval": 1
}
```

## How to Use

### Step 1: Get Authentication Token
```bash
# Login to get your token
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "password"}'
```

### Step 2: Prepare Request
Create a JSON file with your invoice and schedule details:

```json
{
  "client_id": "your-client-uuid",
  "client_name": "Client Name",
  "client_email": "client@example.com",
  "invoice_title": "Your Invoice Title",
  "currency": "XOF",
  "items": [
    {
      "description": "Item description",
      "quantity": 1.0,
      "unit_price": {"amount": 100000, "currency": "XOF"},
      "tax_rate": 18.0
    }
  ],
  "schedule_name": "Your Schedule Name",
  "frequency": "monthly",
  "interval": 1,
  "start_date": "2025-12-01T00:00:00Z",
  "due_days_offset": 30,
  "auto_send": true
}
```

### Step 3: Make API Call
```bash
curl -X POST http://localhost:8080/api/v1/recurring-schedules/generate-and-schedule \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d @invoice_request.json
```

### Step 4: Check Response
```json
{
  "success": true,
  "message": "Invoice FACT-2025-001 created and recurring schedule...",
  "invoice_id": "invoice-uuid",
  "invoice_number": "FACT-2025-001",
  "schedule_id": "schedule-uuid",
  "pdf_generated": true,
  "email_sent": true,
  "next_generation_at": "2025-12-01T00:00:00Z",
  "total_amount": {
    "amount": 295000,
    "currency": "XOF"
  }
}
```

## Testing

### Manual Test
```bash
# Replace with your actual values
export TOKEN="your-auth-token"
export CLIENT_ID="your-client-uuid"

curl -X POST http://localhost:8080/api/v1/recurring-schedules/generate-and-schedule \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"client_id\": \"$CLIENT_ID\",
    \"client_name\": \"Test Client\",
    \"client_email\": \"test@example.com\",
    \"invoice_title\": \"Test Invoice\",
    \"currency\": \"XOF\",
    \"items\": [{
      \"description\": \"Test Item\",
      \"quantity\": 1.0,
      \"unit_price\": {\"amount\": 10000, \"currency\": \"XOF\"},
      \"tax_rate\": 18.0
    }],
    \"schedule_name\": \"Test Schedule\",
    \"frequency\": \"monthly\",
    \"interval\": 1,
    \"start_date\": \"2025-12-01T00:00:00Z\",
    \"due_days_offset\": 30,
    \"auto_send\": false
  }"
```

### Run Go Example
```bash
cd /Users/animr/work/ethos/maagi
go run examples/test_generate_and_schedule_api.go
```

## Recurring Schedule Automation

Once the schedule is created, the cron job will:
1. Run daily at 6:00 AM UTC
2. Check for schedules due for generation
3. Automatically create invoices
4. Generate PDFs
5. Send emails (if auto_send is enabled)
6. Update schedule's next generation date

## Documentation

📖 **Complete API Documentation**: `docs/API_GENERATE_AND_SCHEDULE_INVOICE.md`  
📖 **Implementation Details**: `docs/IMPLEMENTATION_GENERATE_AND_SCHEDULE.md`  
📖 **Usage Examples**: `examples/test_generate_and_schedule_api.go`  

## Required Permissions

Users must have the `financial:create` permission to use this endpoint.

Available to:
- System Administrators
- Managers
- Agents

## Response Fields

| Field | Description |
|-------|-------------|
| `success` | Whether the operation was successful |
| `message` | Human-readable success message |
| `invoice_id` | UUID of the created invoice |
| `invoice_number` | Invoice number (e.g., FACT-2025-001) |
| `schedule_id` | UUID of the created schedule |
| `schedule_name` | Name of the schedule |
| `pdf_generated` | Whether PDF was generated |
| `email_sent` | Whether email was sent (if auto_send) |
| `next_generation_at` | When the next invoice will be generated |
| `total_amount` | Total amount of the invoice |
| `invoice` | Full invoice details object |
| `schedule` | Full schedule details object |

## Error Handling

### 400 Bad Request
- Invalid request body
- Missing required fields
- Invalid email format
- Invalid frequency value

### 401 Unauthorized
- Missing or invalid auth token
- Missing tenant or user context

### 500 Internal Server Error
- Database connection error
- Event bus error
- Service unavailable

## Frequency Options

- `"daily"` - Every day(s)
- `"weekly"` - Every week(s)
- `"monthly"` - Every month(s)
- `"yearly"` - Every year(s)

Use `interval` to specify multiples:
- `frequency: "monthly"`, `interval: 1` = Every month
- `frequency: "monthly"`, `interval: 3` = Every 3 months (quarterly)
- `frequency: "weekly"`, `interval: 2` = Every 2 weeks (bi-weekly)

## Next Steps

1. ✅ Test the endpoint with your authentication token
2. ✅ Create your first immediate invoice + schedule
3. ✅ Verify the invoice PDF is generated
4. ✅ Check the schedule is created and active
5. ✅ Wait for the next generation date and verify automatic invoice creation

## Support

For questions or issues:
1. Check the complete API documentation: `docs/API_GENERATE_AND_SCHEDULE_INVOICE.md`
2. Review implementation details: `docs/IMPLEMENTATION_GENERATE_AND_SCHEDULE.md`
3. Check the logs for error messages
4. Verify your authentication token is valid
5. Ensure you have the `financial:create` permission

## Summary

✨ **You now have a single API endpoint that:**
- Generates an invoice immediately
- Creates a PDF automatically
- Sends it via email (optional)
- Sets up recurring automated invoices
- All in one API call!

🎉 **Ready to use!** No additional setup required.
