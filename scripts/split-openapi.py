#!/usr/bin/env python3
"""
Split monolithic openapi.yaml into modular domain files.

Usage: python3 scripts/split-openapi.py

Reads:  docs/api/openapi.yaml (monolith)
Writes: docs/api/components/schemas/{domain}.yaml
        docs/api/components/parameters/common.yaml
        docs/api/components/responses/common.yaml
        docs/api/paths/{domain}.yaml
        docs/api/openapi.yaml (slim aggregator)
"""

import yaml
import os
import sys
import copy
import re
from collections import defaultdict

BASE_DIR = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "docs", "api")
MONOLITH = os.path.join(BASE_DIR, "openapi.yaml")
BACKUP = os.path.join(BASE_DIR, "openapi-monolith-backup.yaml")

# ── Domain mapping: path prefix → domain name ──
# Order matters: more specific prefixes first
PATH_PREFIX_TO_DOMAIN = [
    # Auth
    ("/auth/", "auth"),
    ("/secure/", "auth"),
    ("/public/", "auth"),
    # Users
    ("/users/", "users"),
    ("/users", "users"),
    ("/activities/", "users"),
    ("/activities", "users"),
    # Tenants
    ("/tenants/", "tenants"),
    ("/tenants", "tenants"),
    # Properties
    ("/properties/", "properties"),
    ("/properties", "properties"),
    ("/listings/", "properties"),
    ("/listings", "properties"),
    # Units
    ("/units/", "units"),
    ("/units", "units"),
    # Engagements
    ("/engagements/", "engagements"),
    ("/engagements", "engagements"),
    # Sales
    ("/sales/", "sales"),
    ("/viewings/", "sales"),
    ("/viewings", "sales"),
    # Rental
    ("/rental/", "rental"),
    ("/rental", "rental"),
    # Owners
    ("/owners/", "owners"),
    ("/owners", "owners"),
    ("/agreements/", "owners"),
    ("/agreements", "owners"),
    # Financial
    ("/invoices/", "financial"),
    ("/invoices", "financial"),
    ("/invoice/", "financial"),
    ("/payments/", "financial"),
    ("/payments", "financial"),
    ("/accounts/", "financial"),
    ("/accounts", "financial"),
    ("/ledger-adjustments/", "financial"),
    ("/ledger-adjustments", "financial"),
    ("/revenue/", "financial"),
    ("/revenue", "financial"),
    ("/recurring-schedules/", "financial"),
    ("/recurring-schedules", "financial"),
    ("/expenses/", "financial"),
    ("/expenses", "financial"),
    # Maintenance
    ("/maintenance/", "maintenance"),
    ("/maintenance", "maintenance"),
    ("/vendors/", "maintenance"),
    ("/vendors", "maintenance"),
    # Documents
    ("/documents/", "documents"),
    ("/documents", "documents"),
    ("/templates/", "documents"),
    ("/templates", "documents"),
    ("/files/", "documents"),
    ("/files", "documents"),
    ("/brand-settings/", "documents"),
    ("/brand-settings", "documents"),
    ("/ocr/", "documents"),
    ("/ocr", "documents"),
    # Notifications
    ("/notifications/", "notifications"),
    ("/notifications", "notifications"),
    ("/communications/", "notifications"),
    ("/communications", "notifications"),
    # Imports
    ("/imports/", "imports"),
    ("/imports", "imports"),
    # Reporting
    ("/reporting/", "reporting"),
    ("/reporting", "reporting"),
    ("/dashboards/", "reporting"),
    ("/dashboards", "reporting"),
    ("/analytics/", "reporting"),
    ("/analytics", "reporting"),
    ("/reports/", "reporting"),
    ("/reports", "reporting"),
    # Tax
    ("/tax/", "tax"),
    ("/tax", "tax"),
    # Workflows
    ("/workflows/", "workflows"),
    ("/workflows", "workflows"),
    # Search
    ("/search/", "search"),
    ("/search", "search"),
    # Realtime
    ("/sse/", "realtime"),
    ("/sse", "realtime"),
    ("/ws/", "realtime"),
    ("/ws", "realtime"),
    ("/realtime/", "realtime"),
    ("/realtime", "realtime"),
    # Admin / Health
    ("/admin/", "admin"),
    ("/admin", "admin"),
    ("/health", "admin"),
]

# ── Schema ownership: schema name pattern → domain ──
# Schemas referenced by 3+ domains go to "common"
SCHEMA_OVERRIDES = {
    # Common (cross-domain)
    "Money": "common",
    "PaginatedData": "common",
    "ErrorResponse": "common",
    "APISuccessResponse": "common",
    "APIErrorResponse": "common",
    "Address": "common",
    "AuditFields": "common",
    "SuccessResponse": "common",
    "ValidationError": "common",
    "StatusUpdateRequest": "common",
    "BulkStatusUpdateRequest": "common",
    "DateRange": "common",
}

# Pattern-based schema assignment
SCHEMA_PATTERNS = [
    (r"^Login|^Register|^Token|^MagicLink|^Password|^Passkey|^WebAuthn|^Auth|^Session|^RefreshToken|^Activation", "auth"),
    (r"^User|^Role|^Permission|^Department|^Team|^Invitation|^Activity|^TrackActivity|^UpdateUIPreferences", "users"),
    (r"^Tenant|^Organization|^Localization|^BrandSetting", "tenants"),
    (r"^Property(?!Owner)|^Listing(?!Sale)|^PropertyImage|^PropertyFile|^PropertyFilter|^PropertyStats|^PropertyLocation|^CreateProperty|^UpdateProperty", "properties"),
    (r"^Unit|^CreateUnit|^UpdateUnit", "units"),
    (r"^Engagement|^CreateEngagement|^UpdateEngagement", "engagements"),
    (r"^Sale|^Viewing|^Offer|^SalesListing|^CreateSalesListing|^UpdateSalesListing|^ScheduleViewing|^CompleteViewing|^SubmitOffer|^CounterOffer", "sales"),
    (r"^Lease|^Rent(?!er)|^RenterP|^Renter(?!Account)|^Prospect|^Vetting|^Settlement(?!Deduction)|^Amendment|^Transfer|^AutoRenewal|^Party|^CreateLease|^UpdateLease|^SignLease|^RenewLease|^TerminateLease|^CancelLease|^BulkUpdateLease|^AddLease|^CreateProspect|^UpdateProspect|^ApproveProspect|^RejectProspect|^CreateRenter|^UpdateRenter|^VerifyRenter|^RejectRenter|^SetEmployment|^SetFinancial|^SetRentalPreferences|^AddReference|^AddRentalHistory|^UploadRenterDocument|^SendRenterMessage|^OptOutRenewal|^CreateAmendment|^UpdateAmendment|^ApproveAmendment|^RejectAmendment|^CreateTransfer|^UpdateTransfer|^RejectTransfer|^SubmitApplication|^OnboardingProgress|^EmergencyContact|^Reference|^NextPayment|^RecentPayment|^UrgencyBanner", "rental"),
    (r"^Owner|^BankAccount|^OwnerGroup|^OwnerStatement|^OwnerFinancial|^OwnerAnalytics|^OwnerDocument|^OwnerPortal|^Agreement|^BankInfo", "owners"),
    (r"^Invoice|^Payment(?!Wave)|^PaymentWave|^Account(?!Activation)|^Ledger|^Commission|^Financial|^Recurring|^Expense|^Revenue|^RenterAccount|^Advance|^Payout|^Deduction|^CreateExpense|^UpdateExpense|^MarkExpensePaid|^VoidExpense|^RejectExpense|^AttachReceipt|^AttachAdjustment|^CreateLedgerAdjustment|^UpdateLedgerAdjustment|^RejectLedgerAdjustment|^CreateRecurring|^UpdateRecurring|^PauseRecurring|^CancelRecurring|^CreateOwnerAccount|^CreateRenterAccount|^PostOwnerLedger|^PostOwnerPayout|^PostAgencyLedger|^PostDoubleEntry|^PostEntry|^BatchLedger|^PendingPayouts|^InitiateSettlement|^WriteOff|^RejectAdvance|^CreateOwnerAdvance|^DepositAction|^AgencyAccount|^AgencyStats|^AgencyExpenses|^AnnotateLine|^DeferLine|^Discard|^Reopen|^ComplianceReport", "financial"),
    (r"^Maintenance|^WorkOrder|^Vendor|^MaintenanceCategory|^MaintenanceRequest|^CreateVendor|^UpdateVendor|^CreateRenterMaintenance|^Escalate|^SecurityFlag", "maintenance"),
    (r"^Document|^Template|^Brand|^OCR|^File(?!ter)|^SignedURL|^CSVTemplate", "documents"),
    (r"^Notification|^Communication|^Email|^SMS|^Push|^Message(?!.*Renter)|^Channel|^Delivery|^UpdateNotification|^TrackCommunication|^Subscriber|^Usage", "notifications"),
    (r"^Import|^CreateImport|^Processing", "imports"),
    (r"^Report|^Dashboard|^KPI|^Analytics|^Chart", "reporting"),
    (r"^Tax", "tax"),
    (r"^Workflow|^Stage|^Transition|^EffectiveWorkflow|^SaveOverrides", "workflows"),
    (r"^Search|^Filter|^SavedSearch|^AddSavedSearch", "search"),
    (r"^SSE|^WebSocket|^Realtime|^Event(?!Bus)", "realtime"),
    # Common catch-alls that are truly shared
    (r"^DaySchedule|^WorkingHours|^UpdateWorkingHours|^Direction|^Language|^Priority|^Theme", "common"),
]

# Tag-to-domain mapping for schema fallback
TAG_TO_DOMAIN = {
    "Authentication": "auth",
    "Password Management": "auth",
    "Magic Link": "auth",
    "Token Management": "auth",
    "Passkey/WebAuthn": "auth",
    "Session Management": "auth",
    "User Info": "users",
    "User Management": "users",
    "User Profile": "users",
    "Role Management": "users",
    "User Activities": "users",
    "Tenant Switching": "tenants",
    "Tenant Management": "tenants",
    "Property Management": "properties",
    "Property Code Management": "properties",
    "Property Files": "properties",
    "Property Listings": "properties",
    "Property Viewings": "properties",
    "Unit Management": "units",
    "Engagement Management": "engagements",
    "Engagement Lifecycle": "engagements",
    "Sales Listings": "sales",
    "Sales Viewings": "sales",
    "Sales Offers": "sales",
    "Lease Management": "rental",
    "Lease Lifecycle": "rental",
    "Lease Amendments": "rental",
    "Lease Transfers": "rental",
    "Lease Auto-Renewal": "rental",
    "Lease Parties": "rental",
    "Payment Management": "rental",
    "Renter Management": "rental",
    "Renter Identity": "rental",
    "Renter Portal": "rental",
    "Renter Portal SSE": "rental",
    "Prospect Management": "rental",
    "Vetting Workflow": "rental",
    "Settlement": "rental",
    "Reminders": "rental",
    "Owner Management": "owners",
    "Owner Financial": "owners",
    "Owner Portal": "owners",
    "Owner Properties": "owners",
    "Owner Bank Accounts": "owners",
    "Owner Documents": "owners",
    "Owner Messages": "owners",
    "Owner Activities": "owners",
    "Owner Agreements": "owners",
    "Owner Groups": "owners",
    "Owner Verification": "owners",
    "Invoice Management": "financial",
    "Financial Management": "financial",
    "Renter Accounts": "financial",
    "Owner Accounts": "financial",
    "Agency Accounts": "financial",
    "Ledger Adjustments": "financial",
    "Recurring Expenses": "financial",
    "Owner Advances": "financial",
    "Statement Review": "financial",
    "Expense Management": "financial",
    "Revenue Management": "financial",
    "Maintenance": "maintenance",
    "Maintenance Requests": "maintenance",
    "Vendor Management": "maintenance",
    "Document Management": "documents",
    "Template Management": "documents",
    "File Management": "documents",
    "OCR": "documents",
    "Brand Settings": "documents",
    "Notification Management": "notifications",
    "Communication": "notifications",
    "Bulk Import": "imports",
    "Reporting": "reporting",
    "Dashboard": "reporting",
    "Analytics": "reporting",
    "Tax Management": "tax",
    "Workflow Configuration": "workflows",
    "Admin Workflow Definitions": "workflows",
    "Search": "search",
    "Real-time": "realtime",
    "WebSocket": "realtime",
    "SSE": "realtime",
    "Health": "admin",
    "Admin": "admin",
}


def path_to_domain(path):
    """Map a URL path to a domain name."""
    for prefix, domain in PATH_PREFIX_TO_DOMAIN:
        if path.startswith(prefix):
            return domain
    print(f"  WARNING: unmapped path {path}, assigning to 'misc'", file=sys.stderr)
    return "misc"


def schema_to_domain(name, spec):
    """Map a schema name to a domain using overrides, patterns, and ref analysis."""
    # 1. Explicit override
    if name in SCHEMA_OVERRIDES:
        return SCHEMA_OVERRIDES[name]

    # 2. Pattern matching
    for pattern, domain in SCHEMA_PATTERNS:
        if re.match(pattern, name):
            return domain

    # 3. Fallback: assign to common
    return "common"


def rewrite_schema_ref(ref, schema_domains):
    """Rewrite an internal #/components/schemas/X ref to a relative file ref."""
    if not ref.startswith("#/components/schemas/"):
        return ref
    schema_name = ref.split("/")[-1]
    domain = schema_domains.get(schema_name, "common")
    return f"{domain}.yaml#{schema_name}"


def rewrite_refs_in_obj(obj, schema_domains, context="schema"):
    """Recursively rewrite $ref strings in an object."""
    if isinstance(obj, dict):
        new_obj = {}
        for k, v in obj.items():
            if k == "$ref" and isinstance(v, str) and v.startswith("#/components/schemas/"):
                schema_name = v.split("/")[-1]
                domain = schema_domains.get(schema_name, "common")
                if context == "path":
                    new_obj[k] = f"../components/schemas/{domain}.yaml#/{schema_name}"
                else:
                    # Schema-to-schema: sibling reference
                    new_obj[k] = f"./{domain}.yaml#/{schema_name}"
            elif k == "$ref" and isinstance(v, str) and v.startswith("#/components/parameters/"):
                param_name = v.split("/")[-1]
                if context == "path":
                    new_obj[k] = f"../components/parameters/common.yaml#/{param_name}"
                else:
                    new_obj[k] = f"./common.yaml#/{param_name}"
            elif k == "$ref" and isinstance(v, str) and v.startswith("#/components/responses/"):
                resp_name = v.split("/")[-1]
                if context == "path":
                    new_obj[k] = f"../components/responses/common.yaml#/{resp_name}"
                else:
                    new_obj[k] = f"../responses/common.yaml#/{resp_name}"
            else:
                new_obj[k] = rewrite_refs_in_obj(v, schema_domains, context)
        return new_obj
    elif isinstance(obj, list):
        return [rewrite_refs_in_obj(item, schema_domains, context) for item in obj]
    return obj


def encode_path_pointer(path):
    """Encode a URL path as a JSON Pointer for $ref (/ → ~1)."""
    return path.replace("~", "~0").replace("/", "~1")


def write_yaml(filepath, data):
    """Write YAML with consistent formatting."""
    os.makedirs(os.path.dirname(filepath), exist_ok=True)
    with open(filepath, "w") as f:
        yaml.dump(data, f, default_flow_style=False, allow_unicode=True, sort_keys=False, width=120)
    print(f"  wrote {filepath} ({os.path.getsize(filepath)} bytes)")


def main():
    # Use backup if it exists (idempotent re-runs), otherwise read the monolith
    source = BACKUP if os.path.exists(BACKUP) else MONOLITH
    print(f"Loading monolith from {source}...")
    with open(source) as f:
        spec = yaml.safe_load(f)

    # Backup the monolith (only if backup doesn't exist yet)
    if not os.path.exists(BACKUP):
        print(f"Backing up to {BACKUP}...")
        import shutil
        shutil.copy2(MONOLITH, BACKUP)
    else:
        print(f"Backup already exists at {BACKUP}")

    components = spec.get("components", {})
    schemas = components.get("schemas", {})
    parameters = components.get("parameters", {})
    paths = spec.get("paths", {})
    tags = spec.get("tags", [])

    print(f"Found {len(schemas)} schemas, {len(parameters)} parameters, {len(paths)} paths, {len(tags)} tags")

    # ── Step 1: Assign each schema to a domain ──
    print("\n=== Step 1: Schema domain assignment ===")
    schema_domains = {}
    domain_schemas = defaultdict(dict)

    for name, schema_def in schemas.items():
        domain = schema_to_domain(name, spec)
        schema_domains[name] = domain
        domain_schemas[domain][name] = schema_def

    for domain, s in sorted(domain_schemas.items()):
        print(f"  {domain}: {len(s)} schemas")

    # ── Step 2: Assign each path to a domain ──
    print("\n=== Step 2: Path domain assignment ===")
    domain_paths = defaultdict(dict)

    for path, path_def in paths.items():
        domain = path_to_domain(path)
        domain_paths[domain][path] = path_def

    for domain, p in sorted(domain_paths.items()):
        print(f"  {domain}: {len(p)} paths")

    # ── Step 3: Rewrite $refs in schemas and write schema files ──
    print("\n=== Step 3: Writing schema files ===")
    for domain, domain_schema_defs in domain_schemas.items():
        rewritten = {}
        for name, schema_def in domain_schema_defs.items():
            rewritten[name] = rewrite_refs_in_obj(copy.deepcopy(schema_def), schema_domains, context="schema")
        filepath = os.path.join(BASE_DIR, "components", "schemas", f"{domain}.yaml")
        write_yaml(filepath, rewritten)

    # ── Step 4: Write parameters file ──
    print("\n=== Step 4: Writing parameters file ===")
    # Add commonly-referenced parameters that were missing from the monolith's components
    extra_params = {
        "UserIdPath": {
            "name": "id",
            "in": "path",
            "required": True,
            "schema": {"type": "string", "format": "uuid"},
            "description": "User ID",
        },
        "CommunicationIdPath": {
            "name": "id",
            "in": "path",
            "required": True,
            "schema": {"type": "string", "format": "uuid"},
            "description": "Communication ID",
        },
        "Limit": {
            "name": "limit",
            "in": "query",
            "schema": {"type": "integer", "default": 20, "minimum": 1, "maximum": 100},
            "description": "Maximum number of items to return",
        },
        "Offset": {
            "name": "offset",
            "in": "query",
            "schema": {"type": "integer", "default": 0, "minimum": 0},
            "description": "Number of items to skip",
        },
    }
    all_params = {**parameters, **extra_params}
    filepath = os.path.join(BASE_DIR, "components", "parameters", "common.yaml")
    write_yaml(filepath, all_params)

    # ── Step 5: Write standard responses file ──
    print("\n=== Step 5: Writing responses file ===")
    responses = {
        "BadRequest": {
            "description": "Invalid request parameters",
            "content": {
                "application/json": {
                    "schema": {"$ref": "../schemas/common.yaml#/ErrorResponse"}
                }
            }
        },
        "Unauthorized": {
            "description": "Authentication required",
            "content": {
                "application/json": {
                    "schema": {"$ref": "../schemas/common.yaml#/ErrorResponse"}
                }
            }
        },
        "Forbidden": {
            "description": "Insufficient permissions",
            "content": {
                "application/json": {
                    "schema": {"$ref": "../schemas/common.yaml#/ErrorResponse"}
                }
            }
        },
        "NotFound": {
            "description": "Resource not found",
            "content": {
                "application/json": {
                    "schema": {"$ref": "../schemas/common.yaml#/ErrorResponse"}
                }
            }
        },
        "Conflict": {
            "description": "Resource conflict",
            "content": {
                "application/json": {
                    "schema": {"$ref": "../schemas/common.yaml#/ErrorResponse"}
                }
            }
        },
        "InternalServerError": {
            "description": "Internal server error",
            "content": {
                "application/json": {
                    "schema": {"$ref": "../schemas/common.yaml#/ErrorResponse"}
                }
            }
        },
        "TooManyRequests": {
            "description": "Rate limit exceeded",
            "content": {
                "application/json": {
                    "schema": {"$ref": "../schemas/common.yaml#/ErrorResponse"}
                }
            }
        },
    }
    filepath = os.path.join(BASE_DIR, "components", "responses", "common.yaml")
    write_yaml(filepath, responses)

    # ── Step 6: Rewrite $refs in paths and write path files ──
    print("\n=== Step 6: Writing path files ===")
    for domain, paths_defs in domain_paths.items():
        rewritten = {}
        for path, path_def in paths_defs.items():
            rewritten[path] = rewrite_refs_in_obj(copy.deepcopy(path_def), schema_domains, context="path")
        filepath = os.path.join(BASE_DIR, "paths", f"{domain}.yaml")
        write_yaml(filepath, rewritten)

    # ── Step 7: Build root openapi.yaml aggregator ──
    print("\n=== Step 7: Writing root aggregator ===")
    root = {
        "openapi": spec.get("openapi", "3.0.3"),
        "info": spec.get("info", {}),
        "servers": spec.get("servers", []),
        "security": spec.get("security", []),
        "components": {
            "securitySchemes": components.get("securitySchemes", {}),
            "parameters": {},
            "schemas": {},
        },
        "paths": {},
        "tags": tags,
    }

    # Parameter refs
    for param_name in parameters:
        root["components"]["parameters"][param_name] = {
            "$ref": f"./components/parameters/common.yaml#/{param_name}"
        }

    # Schema refs (grouped by domain with comments via YAML ordering)
    for domain in sorted(domain_schemas.keys()):
        for schema_name in sorted(domain_schemas[domain].keys()):
            root["components"]["schemas"][schema_name] = {
                "$ref": f"./components/schemas/{domain}.yaml#/{schema_name}"
            }

    # Path refs (grouped by domain)
    for domain in sorted(domain_paths.keys()):
        for path in sorted(domain_paths[domain].keys()):
            pointer = encode_path_pointer(path)
            root["paths"][path] = {
                "$ref": f"./paths/{domain}.yaml#/{pointer}"
            }

    filepath = os.path.join(BASE_DIR, "openapi.yaml")
    write_yaml(filepath, root)

    print(f"\n=== Done! ===")
    print(f"Monolith backed up to: {BACKUP}")
    print(f"Root aggregator: docs/api/openapi.yaml")
    print(f"Schema files: docs/api/components/schemas/*.yaml")
    print(f"Path files: docs/api/paths/*.yaml")
    print(f"\nNext steps:")
    print(f"  1. npx @redocly/cli bundle docs/api/openapi.yaml -o docs/api/dist/openapi-bundled.yaml")
    print(f"  2. diff the bundled output against the backup")
    print(f"  3. npx @redocly/cli lint docs/api/openapi.yaml")


if __name__ == "__main__":
    main()
