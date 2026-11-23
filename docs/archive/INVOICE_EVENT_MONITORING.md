# Invoice Event Consumption Monitoring Guide

## 🎯 How to Verify Events Are Being Consumed

### 1. **Application Startup Logs**
When your application starts, look for these log messages:

```bash
# Check if invoice module started successfully
grep -i "Invoice Module" logs/app.log
# Should see: "✅ Invoice Module initialized successfully"

# Check if NATS subscriber started
grep -i "NATS invoice event subscriber started" logs/app.log
# Should see: "NATS invoice event subscriber started successfully"
```

### 2. **Health Check Endpoints** 
Use the new health check endpoints to monitor status:

```bash
# Check overall invoice module health
curl http://localhost:8080/api/v1/invoice/health/status

# Check NATS subscriber details
curl http://localhost:8080/api/v1/invoice/health/subscriber

# Check event handler status
curl http://localhost:8080/api/v1/invoice/health/events
```

**Expected healthy response:**
```json
{
  "status": "healthy",
  "module": "Invoice",
  "subscriber": {
    "is_running": true,
    "subject": "invoice.created",
    "subscription_subject": "invoice.created",
    "is_valid": true,
    "messages_delivered": 5,
    "messages_pending": 0,
    "messages_dropped": 0
  },
  "is_running": true
}
```

### 3. **Real-Time Event Consumption Logs**
When events are being processed, you'll see:

```bash
# Watch for incoming events
tail -f logs/app.log | grep -i "received invoice.created message"

# Watch for successful processing
tail -f logs/app.log | grep -i "successfully processed invoice.created event"

# Watch for PDF generation
tail -f logs/app.log | grep -i "PDF.*generated"
```

**Expected log patterns:**
```
[INFO] Received invoice.created message from NATS subject=invoice.created message_size=245
[INFO] Processing invoice.created event from NATS invoice_id=123e4567-e89b-12d3-a456-426614174000 invoice_number=INV-2025-001 auto_generate_pdf=true is_automated=true
[INFO] Successfully processed invoice.created event invoice_id=123e4567-e89b-12d3-a456-426614174000 processing_time_ms=250
```

### 4. **Test Event Publishing**
Trigger the financial cron manually to verify end-to-end flow:

```bash
# Manual trigger (if you have this endpoint)
curl -X POST http://localhost:8080/api/v1/financial/trigger-recurring-invoices

# Or check the cron schedule logs
grep -i "processing recurring invoice generation" logs/app.log
```

### 5. **NATS Monitoring** 
If you have NATS monitoring enabled:

```bash
# Check NATS server for subscriptions
nats server list

# Check specific subject statistics
nats stream info invoice.created
```

### 6. **Debug Mode Logging**
Add debug logging to see more details:

```bash
# In your application logs, debug messages show:
tail -f logs/app.log | grep -E "(DEBUG|invoice\.created)"
```

### 7. **Error Detection**
Watch for errors that indicate problems:

```bash
# Check for subscription errors
grep -i "failed.*subscribe" logs/app.log

# Check for event processing errors
grep -i "failed.*handle.*invoice.created" logs/app.log

# Check for PDF generation errors
grep -i "failed.*PDF" logs/app.log
```

## 🚨 Common Issues & Solutions

### Issue: No events being received
**Check:**
1. NATS connection: `curl http://localhost:8080/api/v1/invoice/health/subscriber`
2. Financial cron running: `grep "FinancialScheduler.*started" logs/app.log`
3. Event publishing: `grep "publishing.*invoice.created" logs/app.log`

### Issue: Events received but not processed
**Check:**
1. PDF handler errors: `grep "HandleInvoiceCreated.*error" logs/app.log`
2. Storage service: `grep "storage.*error" logs/app.log`

### Issue: Module not starting
**Check:**
1. Module registration: `grep "Invoice.*priority.*9" logs/app.log`
2. NATS connection: `grep "NATS connection.*invoice" logs/app.log`

## 📊 Monitoring Dashboard Queries

If you're using metrics/monitoring:

```
# Event processing rate
rate(invoice_events_processed_total[5m])

# Event processing latency
histogram_quantile(0.95, invoice_event_processing_duration_seconds)

# Failed event processing
rate(invoice_events_failed_total[5m])
```

## 🔧 Quick Troubleshooting Commands

```bash
# Check if everything is running
curl -s http://localhost:8080/api/v1/invoice/health/status | jq .

# Force trigger an invoice creation (if endpoint exists)
curl -X POST http://localhost:8080/api/v1/financial/invoices/generate-test

# Check NATS subscription stats
curl -s http://localhost:8080/api/v1/invoice/health/subscriber | jq '.messages_delivered'

# Monitor live event processing
tail -f logs/app.log | grep -E "(invoice\.created|PDF.*generated)"
```

## ✅ Success Indicators

You know events are being consumed properly when you see:

1. **Startup**: ✅ "Invoice NATS subscriber started successfully"
2. **Health**: ✅ `/health/status` returns `"status": "healthy"`
3. **Activity**: ✅ Regular "Successfully processed invoice.created event" logs
4. **Stats**: ✅ `messages_delivered` > 0 in health endpoint
5. **PDFs**: ✅ "Mock PDF storage" logs showing PDF generation

The system is working end-to-end when:
- Financial cron triggers → Events published → NATS delivers → Invoice module processes → PDF generated → Storage confirmed