# MAAGI Tenant Management Guide

## Table of Contents
- [Overview](#overview)
- [Tenant Onboarding Procedures](#tenant-onboarding-procedures)
- [Tenant Configuration](#tenant-configuration)
- [User Management within Tenants](#user-management-within-tenants)
- [Tenant Offboarding Procedures](#tenant-offboarding-procedures)
- [Troubleshooting](#troubleshooting)
- [API Reference](#api-reference)

## Overview

This guide provides detailed procedures for managing tenants in the MAAGI system. It covers the complete tenant lifecycle from initial onboarding through to eventual offboarding, including configuration, user management, and troubleshooting.

## Tenant Onboarding Procedures

### Prerequisites
- Valid business registration
- Primary admin contact information
- Payment method configured
- Technical requirements assessment completed

### Standard Onboarding Process

#### Step 1: Initial Tenant Registration

**API Endpoint**: `POST /api/v1/tenants/register`

```bash
curl -X POST "https://api.maagi.com/v1/tenants/register" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: {admin_api_key}" \
  -d '{
    "agency_name": "Premium Real Estate Dakar",
    "agency_type": "independent_agency",
    "admin_email": "admin@premiumrealestate.sn",
    "admin_first_name": "Aminata",
    "admin_last_name": "Diallo",
    "admin_password": "SecurePassword123!",
    "address": {
      "street": "Avenue Léopold Sédar Senghor, Immeuble Fahd",
      "city": "Dakar",
      "region": "Dakar",
      "postal_code": "12500",
      "country": "SN"
    },
    "contact": {
      "phone": "+221771234567",
      "fax": "+221338234567",
      "website": "https://premiumrealestate.sn",
      "email": "contact@premiumrealestate.sn"
    },
    "subscription_plan": "professional",
    "payment_method": {
      "type": "card",
      "provider": "stripe",
      "billing_contact": "billing@premiumrealestate.sn"
    },
    "localization": {
      "primary_language": "fr",
      "secondary_language": "en",
      "timezone": "Africa/Dakar",
      "currency": "XOF",
      "date_format": "DD/MM/YYYY"
    },
    "initial_setup": {
      "import_existing_data": true,
      "data_sources": ["excel", "csv"],
      "estimated_properties": 150,
      "estimated_users": 8
    }
  }'
```

**Expected Response**:
```json
{
  "success": true,
  "data": {
    "tenant_id": "uuid-tenant-id",
    "admin_user_id": "uuid-admin-user-id",
    "subscription_id": "uuid-subscription-id",
    "status": "provisioning",
    "onboarding_steps": [
      {
        "step": "tenant_created",
        "status": "completed",
        "completed_at": "2024-01-15T10:30:00Z"
      },
      {
        "step": "admin_user_created",
        "status": "completed",
        "completed_at": "2024-01-15T10:30:05Z"
      },
      {
        "step": "subscription_activated",
        "status": "completed",
        "completed_at": "2024-01-15T10:30:10Z"
      },
      {
        "step": "default_setup",
        "status": "in_progress",
        "estimated_completion": "2024-01-15T10:35:00Z"
      }
    ],
    "next_steps": [
      "Complete email verification",
      "Configure agency branding",
      "Import initial property data",
      "Add team members"
    ]
  }
}
```

#### Step 2: Verify Onboarding Status

Monitor the onboarding progress:

```bash
curl -X GET "https://api.maagi.com/v1/tenants/{tenant_id}/onboarding/status" \
  -H "Authorization: Bearer {admin_token}"
```

#### Step 3: Complete Initial Configuration

Once provisioning is complete, guide the tenant through initial setup:

1. **Email Verification**
   - Admin receives email verification link
   - Must verify within 24 hours

2. **Agency Branding Setup**
   ```bash
   curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/branding" \
     -H "Authorization: Bearer {admin_token}" \
     -H "Content-Type: application/json" \
     -d '{
       "logo_url": "https://premiumrealestate.sn/logo.png",
       "primary_color": "#1E3A8A",
       "secondary_color": "#3B82F6",
       "brand_fonts": ["Inter", "Open Sans"],
       "letterhead_template": "professional_modern"
     }'
   ```

3. **Property Types and Categories**
   ```bash
   curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/property-config" \
     -H "Authorization: Bearer {admin_token}" \
     -H "Content-Type: application/json" \
     -d '{
       "property_types": [
         {
           "name": "Villa",
           "code": "VILLA",
           "description": "Villa individuelle"
         },
         {
           "name": "Appartement",
           "code": "APARTMENT", 
           "description": "Appartement en immeuble"
         },
         {
           "name": "Terrain",
           "code": "LAND",
           "description": "Terrain à bâtir"
         }
       ],
       "transaction_types": ["sale", "rent", "lease"],
       "property_features": [
         "piscine", "jardin", "garage", "climatisation", 
         "sécurité", "gardiennage", "ascenseur"
       ]
     }'
   ```

#### Step 4: Data Migration (if applicable)

For tenants migrating from existing systems:

1. **Prepare Data Import Template**
   ```bash
   curl -X GET "https://api.maagi.com/v1/tenants/{tenant_id}/import/template?type=properties" \
     -H "Authorization: Bearer {admin_token}" \
     -o "property_import_template.xlsx"
   ```

2. **Validate Import Data**
   ```bash
   curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/import/validate" \
     -H "Authorization: Bearer {admin_token}" \
     -F "file=@property_data.xlsx" \
     -F "type=properties"
   ```

3. **Execute Data Import**
   ```bash
   curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/import/execute" \
     -H "Authorization: Bearer {admin_token}" \
     -F "file=@property_data.xlsx" \
     -F "type=properties" \
     -F "options={\"skip_validation\": false, \"batch_size\": 50}"
   ```

### Enterprise Onboarding Process

For large agencies or franchise networks:

#### 1. Pre-onboarding Assessment
- Technical integration requirements
- Data migration complexity assessment
- Custom feature requirements
- SLA and support level determination

#### 2. Custom Configuration
- Multi-location setup
- Custom role definitions
- Integration with existing systems
- Branded mobile applications

#### 3. Dedicated Support
- Assigned customer success manager
- Technical implementation specialist  
- Training and certification programs
- Priority support channel

## Tenant Configuration

### Basic Configuration

#### Agency Information Management
```bash
# Update agency details
curl -X PATCH "https://api.maagi.com/v1/tenants/{tenant_id}" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "agency_name": "Premium Real Estate Dakar - Plateau",
    "contact": {
      "phone": "+221771234568",
      "email": "contact@premiumrealestate.sn",
      "website": "https://premiumrealestate.sn"
    },
    "business_hours": {
      "monday": {"open": "08:00", "close": "18:00"},
      "tuesday": {"open": "08:00", "close": "18:00"},
      "wednesday": {"open": "08:00", "close": "18:00"},
      "thursday": {"open": "08:00", "close": "18:00"},
      "friday": {"open": "08:00", "close": "18:00"},
      "saturday": {"open": "09:00", "close": "17:00"},
      "sunday": {"closed": true}
    }
  }'
```

#### Regional and Localization Settings
```bash
curl -X PATCH "https://api.maagi.com/v1/tenants/{tenant_id}/localization" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "primary_language": "fr",
    "supported_languages": ["fr", "en", "wo"],
    "timezone": "Africa/Dakar",
    "currency": "XOF",
    "date_format": "DD/MM/YYYY",
    "number_format": {
      "decimal_separator": ",",
      "thousands_separator": " ",
      "currency_position": "suffix"
    },
    "address_format": {
      "street_first": true,
      "postal_code_format": "\\d{5}",
      "required_fields": ["street", "city", "region"]
    }
  }'
```

### Advanced Configuration

#### Notification Preferences
```bash
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/notifications/config" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "email_notifications": {
      "enabled": true,
      "from_address": "noreply@premiumrealestate.sn",
      "from_name": "Premium Real Estate",
      "smtp_config": {
        "provider": "orange_senegal",
        "custom_smtp": false
      }
    },
    "sms_notifications": {
      "enabled": true,
      "provider": "orange_senegal",
      "sender_id": "PREMIUM_RE",
      "default_templates": {
        "property_alert": "Nouvelle propriété disponible: {property_title} à {price} FCFA. Plus d'infos: {link}",
        "viewing_reminder": "Rappel: Visite prévue demain à {time} pour {property_title}. Contact: {agent_phone}"
      }
    },
    "in_app_notifications": {
      "enabled": true,
      "retention_days": 90,
      "categories": ["properties", "viewings", "contracts", "payments", "system"]
    }
  }'
```

#### Document Templates
```bash
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/templates" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "templates": [
      {
        "type": "property_listing",
        "name": "Fiche Propriété Standard",
        "language": "fr",
        "format": "pdf",
        "template_url": "https://templates.maagi.com/property_listing_fr.html",
        "variables": [
          "property_title", "price", "surface", "rooms", 
          "location", "description", "agent_contact"
        ]
      },
      {
        "type": "rental_contract",
        "name": "Contrat de Bail Standard",
        "language": "fr", 
        "format": "pdf",
        "template_url": "https://templates.maagi.com/rental_contract_sn_fr.html",
        "legal_compliance": ["senegal_rental_law_2020"]
      }
    ]
  }'
```

#### Integration Settings
```bash
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/integrations" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "integrations": [
      {
        "type": "payment_gateway",
        "provider": "orange_money",
        "config": {
          "merchant_id": "PREMIUM_RE_001",
          "api_key": "encrypted_api_key",
          "webhook_url": "https://api.premiumrealestate.sn/webhooks/orange-money"
        },
        "enabled": true
      },
      {
        "type": "property_portal",
        "provider": "expat_dakar",
        "config": {
          "api_key": "portal_api_key",
          "auto_sync": true,
          "sync_frequency": "hourly"
        },
        "enabled": true
      },
      {
        "type": "accounting",
        "provider": "sage_senegal",
        "config": {
          "company_code": "PREM001",
          "sync_transactions": true
        },
        "enabled": false
      }
    ]
  }'
```

## User Management within Tenants

### User Roles and Permissions

#### Standard Roles
1. **Agency Admin** (`agency_admin`)
   - Full access to all tenant resources
   - User management capabilities
   - Billing and subscription management
   - Integration configuration

2. **Agency Manager** (`agency_manager`) 
   - Property management
   - Team supervision
   - Reporting and analytics
   - Limited user management

3. **Senior Agent** (`senior_agent`)
   - Property CRUD operations
   - Client management
   - Lead assignment
   - Junior agent mentoring

4. **Agent** (`agent`)
   - Assigned property management
   - Client interaction
   - Basic reporting
   - Own profile management

5. **Assistant** (`assistant`)
   - Administrative support
   - Document preparation
   - Appointment scheduling
   - Read-only access to properties

#### Custom Role Creation
```bash
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/roles" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Property Photographer",
    "code": "photographer",
    "description": "Specialized role for property photography management",
    "permissions": [
      {
        "resource": "properties",
        "actions": ["read", "update_media"]
      },
      {
        "resource": "media",
        "actions": ["create", "read", "update", "delete"]
      },
      {
        "resource": "appointments",
        "actions": ["read", "create"]
      }
    ],
    "restrictions": {
      "properties": {
        "scope": "assigned_only",
        "filters": ["status:active"]
      }
    }
  }'
```

### User Lifecycle Management

#### Adding New Users
```bash
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/users" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "mamadou.fall@premiumrealestate.sn",
    "first_name": "Mamadou",
    "last_name": "Fall",
    "phone": "+221776543210",
    "user_type": "agent",
    "roles": ["agent"],
    "profile": {
      "title": "Agent Commercial",
      "department": "Ventes",
      "hire_date": "2024-01-15",
      "supervisor_id": "uuid-manager-id",
      "specializations": ["residential", "luxury_properties"],
      "languages": ["fr", "wo", "en"]
    },
    "send_welcome_email": true,
    "initial_password_policy": "auto_generate"
  }'
```

#### User Profile Management
```bash
# Update user profile
curl -X PATCH "https://api.maagi.com/v1/tenants/{tenant_id}/users/{user_id}" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "profile": {
      "title": "Agent Commercial Senior",
      "department": "Ventes Résidentielles",
      "commission_rate": 2.5,
      "target_monthly_sales": 5,
      "working_hours": {
        "monday": {"start": "08:00", "end": "18:00"},
        "tuesday": {"start": "08:00", "end": "18:00"},
        "wednesday": {"start": "08:00", "end": "18:00"},
        "thursday": {"start": "08:00", "end": "18:00"},
        "friday": {"start": "08:00", "end": "18:00"},
        "saturday": {"start": "09:00", "end": "17:00"},
        "sunday": "off"
      }
    }
  }'
```

#### User Permissions and Access Control
```bash
# Assign additional role
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/users/{user_id}/roles" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "role_id": "uuid-senior-agent-role",
    "effective_date": "2024-02-01T00:00:00Z",
    "expiry_date": null
  }'

# Grant specific permissions
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/users/{user_id}/permissions" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "permissions": [
      {
        "resource": "reports",
        "actions": ["read", "generate"],
        "scope": "own_properties"
      }
    ]
  }'
```

#### User Deactivation and Reactivation
```bash
# Deactivate user
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/users/{user_id}/deactivate" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "reason": "temporary_leave",
    "effective_date": "2024-03-01T00:00:00Z",
    "reassign_properties": true,
    "new_assignee_id": "uuid-replacement-agent",
    "notify_clients": true
  }'

# Reactivate user
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/users/{user_id}/activate" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "restore_previous_assignments": false,
    "send_reactivation_email": true
  }'
```

## Tenant Offboarding Procedures

### Planned Offboarding

#### Phase 1: Pre-offboarding (30 days before)
1. **Offboarding Notice**
   ```bash
   curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/offboarding/notice" \
     -H "Authorization: Bearer {admin_token}" \
     -H "Content-Type: application/json" \
     -d '{
       "reason": "business_closure",
       "effective_date": "2024-03-31T23:59:59Z",
       "final_billing_date": "2024-03-31",
       "data_export_requested": true,
       "data_retention_period": 90,
       "alternative_contact": "legal@premiumrealestate.sn"
     }'
   ```

2. **Account Freeze Prevention**
   ```bash
   curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/billing/final-invoice" \
     -H "Authorization: Bearer {admin_token}" \
     -H "Content-Type: application/json" \
     -d '{
       "billing_period": "2024-03-01:2024-03-31",
       "include_usage_charges": true,
       "apply_early_termination_fees": false
     }'
   ```

#### Phase 2: Data Export (14 days before)
1. **Generate Export Package**
   ```bash
   curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/data/export" \
     -H "Authorization: Bearer {admin_token}" \
     -H "Content-Type: application/json" \
     -d '{
       "export_format": "json",
       "include_media": true,
       "include_documents": true,
       "include_audit_logs": false,
       "compression": "zip",
       "encryption": "aes256"
     }'
   ```

2. **Verify Export Integrity**
   ```bash
   curl -X GET "https://api.maagi.com/v1/tenants/{tenant_id}/data/export/{export_id}/verify" \
     -H "Authorization: Bearer {admin_token}"
   ```

#### Phase 3: Service Suspension (Effective Date)
1. **Suspend Tenant Services**
   ```bash
   curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/suspend" \
     -H "Authorization: Bearer {system_admin_token}" \
     -H "Content-Type: application/json" \
     -d '{
       "suspend_reason": "offboarding_effective",
       "maintain_data_access": true,
       "disable_user_logins": true,
       "stop_billing": true
     }'
   ```

2. **Cancel Subscriptions**
   ```bash
   curl -X DELETE "https://api.maagi.com/v1/tenants/{tenant_id}/subscription" \
     -H "Authorization: Bearer {system_admin_token}" \
     -H "Content-Type: application/json" \
     -d '{
       "cancellation_reason": "tenant_offboarding",
       "refund_unused_portion": false,
       "effective_immediately": true
     }'
   ```

#### Phase 4: Data Retention (90 days)
1. **Schedule Data Deletion**
   ```bash
   curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/schedule-deletion" \
     -H "Authorization: Bearer {system_admin_token}" \
     -H "Content-Type: application/json" \
     -d '{
       "deletion_date": "2024-06-30T00:00:00Z",
       "retention_categories": {
         "properties": "soft_delete",
         "users": "anonymize",
         "documents": "archive",
         "transactions": "audit_retain",
         "logs": "purge"
       }
     }'
   ```

### Emergency Offboarding

For immediate terminations due to violations or legal issues:

```bash
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/emergency-suspend" \
  -H "Authorization: Bearer {system_admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "reason": "terms_violation",
    "violation_type": "data_abuse",
    "immediate_suspension": true,
    "disable_data_export": true,
    "notify_users": false,
    "escalation_contact": "legal@maagi.com"
  }'
```

### Data Recovery Procedures

For tenants requesting data recovery within retention period:

```bash
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/data/recover" \
  -H "Authorization: Bearer {system_admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "recovery_request_id": "uuid-request-id",
    "recovery_scope": "full_tenant_data",
    "new_tenant_id": "uuid-new-tenant-id",
    "verification_required": true,
    "legal_authorization": "court_order_12345"
  }'
```

## Troubleshooting

### Common Onboarding Issues

#### 1. Email Verification Problems
**Symptom**: Admin user cannot verify email
**Solutions**:
```bash
# Resend verification email
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/users/{user_id}/resend-verification" \
  -H "Authorization: Bearer {system_admin_token}"

# Manually verify email (admin override)
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/users/{user_id}/force-verify-email" \
  -H "Authorization: Bearer {system_admin_token}" \
  -d '{"verified_by": "support_agent_id", "reason": "email_delivery_issue"}'
```

#### 2. Payment Method Failures
**Symptom**: Subscription activation fails
**Solutions**:
```bash
# Check payment method status
curl -X GET "https://api.maagi.com/v1/tenants/{tenant_id}/payment-methods" \
  -H "Authorization: Bearer {admin_token}"

# Add alternative payment method
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/payment-methods" \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "bank_transfer",
    "provider": "orange_money",
    "details": {
      "phone": "+221771234567",
      "account_name": "Premium Real Estate"
    }
  }'
```

#### 3. Data Import Errors
**Symptom**: Property import fails validation
**Solutions**:
```bash
# Get detailed validation errors
curl -X GET "https://api.maagi.com/v1/tenants/{tenant_id}/import/{import_id}/errors" \
  -H "Authorization: Bearer {admin_token}"

# Download corrected template
curl -X GET "https://api.maagi.com/v1/tenants/{tenant_id}/import/template?version=v2&locale=fr" \
  -H "Authorization: Bearer {admin_token}" \
  -o "property_template_corrected.xlsx"
```

### Performance Issues

#### 1. Slow API Responses
**Diagnostic Steps**:
```bash
# Check tenant resource usage
curl -X GET "https://api.maagi.com/v1/tenants/{tenant_id}/metrics/performance" \
  -H "Authorization: Bearer {admin_token}"

# Review slow queries
curl -X GET "https://api.maagi.com/v1/tenants/{tenant_id}/metrics/queries?slow_only=true" \
  -H "Authorization: Bearer {system_admin_token}"
```

#### 2. Storage Quota Exceeded
**Solutions**:
```bash
# Check current usage
curl -X GET "https://api.maagi.com/v1/tenants/{tenant_id}/storage/usage" \
  -H "Authorization: Bearer {admin_token}"

# Clean up unused files
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/storage/cleanup" \
  -H "Authorization: Bearer {admin_token}" \
  -d '{"older_than_days": 90, "unused_only": true}'

# Upgrade storage quota
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/subscription/upgrade" \
  -H "Authorization: Bearer {admin_token}" \
  -d '{"component": "storage", "new_limit": "10GB"}'
```

### User Access Issues

#### 1. Login Problems
```bash
# Reset user password
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/users/{user_id}/password-reset" \
  -H "Authorization: Bearer {admin_token}" \
  -d '{"send_email": true, "temporary_password": false}'

# Check user status
curl -X GET "https://api.maagi.com/v1/tenants/{tenant_id}/users/{user_id}/status" \
  -H "Authorization: Bearer {admin_token}"
```

#### 2. Permission Issues
```bash
# Audit user permissions
curl -X GET "https://api.maagi.com/v1/tenants/{tenant_id}/users/{user_id}/permissions/audit" \
  -H "Authorization: Bearer {admin_token}"

# Grant temporary elevated access
curl -X POST "https://api.maagi.com/v1/tenants/{tenant_id}/users/{user_id}/permissions/temporary" \
  -H "Authorization: Bearer {admin_token}" \
  -d '{
    "permissions": ["properties:read", "reports:generate"],
    "duration_hours": 24,
    "reason": "urgent_client_request"
  }'
```

## API Reference

### Authentication
All API requests require authentication using Bearer tokens:
```
Authorization: Bearer {jwt_token}
```

### Rate Limits
- Standard tenants: 1000 requests/hour
- Professional tenants: 5000 requests/hour  
- Enterprise tenants: 10000 requests/hour

### Error Response Format
```json
{
  "error": true,
  "error_code": "VALIDATION_FAILED",
  "message": "Request validation failed",
  "details": {
    "field": "agency_name",
    "issue": "Agency name already exists"
  },
  "request_id": "uuid-request-id",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Webhook Events

Configure webhook endpoints to receive tenant lifecycle events:

```bash
curl -X POST "https://api.maagi.com/v1/webhooks" \
  -H "Authorization: Bearer {system_admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://your-system.com/webhooks/maagi",
    "events": [
      "tenant.created",
      "tenant.suspended", 
      "tenant.offboarded",
      "user.created",
      "user.deactivated",
      "subscription.updated"
    ],
    "secret": "webhook_secret_key"
  }'
```

**Event Payload Example**:
```json
{
  "event": "tenant.created",
  "event_id": "uuid-event-id",
  "timestamp": "2024-01-15T10:30:00Z",
  "data": {
    "tenant_id": "uuid-tenant-id",
    "agency_name": "Premium Real Estate Dakar",
    "admin_user_id": "uuid-admin-user-id",
    "subscription_plan": "professional",
    "onboarding_status": "completed"
  }
}
```

This comprehensive guide provides all necessary procedures and API references for effective tenant management in the MAAGI system. For additional support, contact the technical support team or refer to the developer documentation.