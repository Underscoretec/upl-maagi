#!/usr/bin/env python3
"""
Re-upload the production-ready Handlebars templates (see the TEMPLATES
manifest below) after a tenant data wipe (e.g. the clear_tenant_data script
that scorched scheduled payments also nukes documents.templates rows).

Smart path — for each template:
  1. Look up an existing template with the same name + document_type.
  2. If found → POST a new version + publish it (preserves the template_id
     so any saved-document references stay valid; the version log shows the
     upgrade). Matches the UI's "Upload new version" button.
  3. If not → POST /documents/setup (multipart, first-time create that also
     runs the downstream wiring the document generator relies on).
  4. Re-apply the `set_default` flag from the manifest after either path.

Idempotent: re-runs version-bump existing templates rather than failing on
the (tenant_id, name) unique constraint.

Usage:
  python3 scripts/ops/upload_templates.py                   # defaults
  python3 scripts/ops/upload_templates.py --base-url http://localhost:8080 \\
                                          --email king@kcra.com \\
                                          --password password123

Per-tenant: the user logged in determines the tenant context.
"""
import argparse
import io
import json
import mimetypes
import os
import sys
import urllib.error
import urllib.parse
import urllib.request
import uuid


# ── Template manifest ─────────────────────────────────────────────────────

# Anchored at the repo root — script lives at scripts/ops/.
REPO_ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
TEMPLATE_DIR = os.path.join(REPO_ROOT, "docs", "proposals", "agency", "templates")

# Each entry: file → (display_name, document_type, category, set_default).
# document_type must match the Go DocumentType enum (internal/modules/
# documents/domain/types.go).
#
# Transition note (renter-statements-and-document-culture.md §7):
#   - rent_notice_modern.hbs is the renamed per-period avis, now on its OWN
#     document_type "rent_notice" (no longer the overloaded "renter_statement").
#     It is the default rent_notice template.
#   - renter_statement_modern.hbs is the legacy-named file for the SAME
#     per-period avis; also document_type "rent_notice", set_default=False so
#     it does not steal the default from rent_notice_modern.hbs.
#   - renter_account_statement_modern.hbs now has its OWN document_type
#     "renter_account_statement" (no longer shares "statement" with the owner
#     account statement) and is the default template for that type.
TEMPLATES = [
    ("facture_proforma_modern.hbs",          "Facture Proforma — Modern",          "proposal_invoice",          "modern",         True),
    ("facture_proforma_modern_stamped.hbs",  "Facture Proforma — Modern (stamped)","proposal_invoice",          "modern_stamped", False),
    ("owner_account_statement_modern.hbs",   "Owner Account Statement — Modern",   "statement",                 "modern",         True),
    ("renter_account_statement_modern.hbs",  "Renter Account Statement — Modern",  "renter_account_statement",  "modern",         True),
    ("premiere_facture_modern.hbs",          "Première Facture — Modern",          "invoice",                   "modern_first",   False),
    ("rent_receipt_modern.hbs",              "Rent Receipt — Modern",              "receipt",                   "modern",         True),
    ("rent_receipt_modern_stamped.hbs",      "Rent Receipt — Modern (stamped)",    "receipt",                   "modern_stamped", False),
    ("rental_invoice_modern.hbs",            "Rental Invoice — Modern",            "invoice",                   "modern",         True),
    ("renter_statement_modern.hbs",          "Renter Statement — Modern",          "rent_notice",               "modern",         False),
    ("rent_notice_modern.hbs",               "Rent Notice — Modern",               "rent_notice",               "modern",         True),
]


# ── HTTP helpers ──────────────────────────────────────────────────────────

def _parse_body(raw):
    """Return parsed JSON when possible, else wrap raw text in a pseudo-dict
    so callers can still .get('message') without exploding on plain-text
    Gin error pages (e.g. '404 page not found')."""
    if not raw:
        return {}
    try:
        return json.loads(raw)
    except json.JSONDecodeError:
        return {"message": raw.strip()[:200]}


def http_json(method, url, *, token=None, body=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    data = json.dumps(body).encode("utf-8") if body is not None else None
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            return resp.status, _parse_body(resp.read().decode("utf-8", errors="replace"))
    except urllib.error.HTTPError as e:
        return e.code, _parse_body(e.read().decode("utf-8", errors="replace"))


def http_multipart(url, *, token, fields, file_field, file_name, file_bytes):
    """Build + POST a multipart/form-data request. stdlib has no helper for
    this, so we hand-assemble the body using a random boundary."""
    boundary = f"----maagi-upload-{uuid.uuid4().hex}"
    crlf = b"\r\n"

    buf = io.BytesIO()
    for key, value in fields.items():
        buf.write(f"--{boundary}".encode("utf-8") + crlf)
        buf.write(f'Content-Disposition: form-data; name="{key}"'.encode("utf-8") + crlf + crlf)
        buf.write(str(value).encode("utf-8") + crlf)

    content_type = mimetypes.guess_type(file_name)[0] or "text/html"
    buf.write(f"--{boundary}".encode("utf-8") + crlf)
    buf.write(
        f'Content-Disposition: form-data; name="{file_field}"; filename="{file_name}"'.encode("utf-8")
        + crlf
    )
    buf.write(f"Content-Type: {content_type}".encode("utf-8") + crlf + crlf)
    buf.write(file_bytes + crlf)
    buf.write(f"--{boundary}--".encode("utf-8") + crlf)

    headers = {
        "Content-Type": f"multipart/form-data; boundary={boundary}",
        "Authorization": f"Bearer {token}",
    }
    req = urllib.request.Request(url, data=buf.getvalue(), headers=headers, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=60) as resp:
            return resp.status, _parse_body(resp.read().decode("utf-8", errors="replace"))
    except urllib.error.HTTPError as e:
        return e.code, _parse_body(e.read().decode("utf-8", errors="replace"))


def login(base_url, email, password):
    status, body = http_json("POST", f"{base_url}/api/v1/auth/login",
                             body={"email": email, "password": password})
    if status != 200:
        sys.exit(f"login failed ({status}): {body}")
    token = body.get("access_token") or body.get("data", {}).get("access_token")
    if not token:
        sys.exit(f"login response missing token: {body}")
    return token


# ── Document-templates API ────────────────────────────────────────────────

def find_template_by_name(base_url, token, doc_type, name):
    """GET /documents/templates?document_type=X and find one with exact name.
    Returns the template dict or None."""
    qs = urllib.parse.urlencode({"document_type": doc_type, "limit": 100})
    status, body = http_json("GET", f"{base_url}/api/v1/documents/templates?{qs}", token=token)
    if status != 200:
        return None
    data = body.get("data") or body
    templates = data.get("templates") or data.get("items") or []
    for tpl in templates:
        if tpl.get("name") == name:
            return tpl
    return None


def setup_template(base_url, token, file_path, name, doc_type, category, set_default):
    """First-time create via /documents/setup (multipart). Returns
    (template_id, error)."""
    with open(file_path, "rb") as f:
        file_bytes = f.read()
    fields = {
        "name":                name,
        "document_type":       doc_type,
        "description":         f"Restored from {os.path.basename(file_path)}",
        "category":            category,
        "supported_languages": "fr,en",
        "set_default":         "true" if set_default else "false",
    }
    status, body = http_multipart(
        f"{base_url}/api/v1/documents/setup",
        token=token, fields=fields,
        file_field="template", file_name=os.path.basename(file_path), file_bytes=file_bytes,
    )
    if status not in (200, 201):
        return None, f"HTTP {status}: {body.get('message') or body.get('error') or body}"
    data = body.get("data") or body
    return data.get("template_id") or data.get("id"), None


def create_version(base_url, token, template_id, file_path):
    """POST /documents/templates/:id/versions (JSON html_template).
    Returns (version_id, error)."""
    with open(file_path, "r", encoding="utf-8") as f:
        html = f.read()
    status, body = http_json(
        "POST", f"{base_url}/api/v1/documents/templates/{template_id}/versions",
        token=token, body={"html_template": html},
    )
    if status not in (200, 201):
        return None, f"HTTP {status}: {body.get('message') or body.get('error') or body}"
    data = body.get("data") or body
    return data.get("version_id") or data.get("id"), None


def publish_version(base_url, token, template_id, version_id):
    """POST /documents/templates/:id/versions/:versionId/publish."""
    status, body = http_json(
        "POST", f"{base_url}/api/v1/documents/templates/{template_id}/versions/{version_id}/publish",
        token=token,
    )
    if status not in (200, 204):
        return f"HTTP {status}: {body.get('message') or body.get('error') or body}"
    return None


def set_default(base_url, token, template_id):
    """POST /documents/templates/:id/set-default."""
    status, body = http_json(
        "POST", f"{base_url}/api/v1/documents/templates/{template_id}/set-default",
        token=token,
    )
    if status not in (200, 204):
        return f"HTTP {status}: {body.get('message') or body.get('error') or body}"
    return None


# ── Driver ────────────────────────────────────────────────────────────────

def upsert_template(base_url, token, file_path, name, doc_type, category, is_default):
    """Smart upsert: version-bump existing template, else first-time setup.
    Returns (template_id, action_label, error)."""
    existing = find_template_by_name(base_url, token, doc_type, name)

    if existing:
        template_id = existing.get("id") or existing.get("template_id")
        if not template_id:
            return None, "", f"existing template has no id field: {existing}"

        version_id, err = create_version(base_url, token, template_id, file_path)
        if err:
            return template_id, "version-bump", f"create_version failed: {err}"

        pub_err = publish_version(base_url, token, template_id, version_id)
        if pub_err:
            return template_id, "version-bump", f"publish_version failed: {pub_err}"

        if is_default:
            sd_err = set_default(base_url, token, template_id)
            if sd_err:
                return template_id, "version-bump", f"set_default failed: {sd_err}"

        return template_id, f"new version {version_id[:8]}…", None

    # No existing — use setup endpoint for first-time create.
    template_id, err = setup_template(
        base_url, token, file_path, name, doc_type, category, is_default,
    )
    if err:
        return None, "setup", err
    return template_id, "new template", None


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[1])
    ap.add_argument("--base-url", default="http://localhost:8080")
    ap.add_argument("--email", default="admin@kcra.com")
    ap.add_argument("--password", default="password123")
    args = ap.parse_args()

    print(f"Logging in as {args.email} at {args.base_url} …")
    token = login(args.base_url, args.email, args.password)
    print("✓ authenticated\n")

    successes, failures = [], []
    for filename, name, doc_type, category, is_default in TEMPLATES:
        path = os.path.join(TEMPLATE_DIR, filename)
        if not os.path.exists(path):
            failures.append((filename, "file not found"))
            print(f"✗ {filename:42s} — file not found")
            continue

        template_id, action, err = upsert_template(
            args.base_url, token, path, name, doc_type, category, is_default,
        )
        if err:
            failures.append((filename, err))
            print(f"✗ {filename:42s} — {err}")
            continue

        default_marker = "  [DEFAULT]" if is_default else ""
        id_display = (template_id or "(no id)")[:36]
        successes.append((filename, template_id))
        print(f"✓ {filename:42s} → {id_display}  ({action}){default_marker}")

    print()
    print(f"── Summary ── {len(successes)} processed, {len(failures)} failed")
    if failures:
        sys.exit(1)


if __name__ == "__main__":
    main()
