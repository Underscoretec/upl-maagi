#!/usr/bin/env python3
"""
MAAGI Legacy Data Transform Script

Transforms legacy CSV exports into MAAGI import format using a per-customer
JSON mapping configuration. See mapping-template.json for the config schema.

Usage:
    python transform.py --config mapping.json --input legacy.csv \
        --output-dir ./out --type renter_payments
"""

import argparse
import csv
import io
import json
import os
import re
import sys
import time
import zipfile
from calendar import monthrange
from collections import defaultdict
from datetime import datetime, timedelta


# ---------------------------------------------------------------------------
# CSV dialect presets
# ---------------------------------------------------------------------------

class ExcelFRDialect(csv.Dialect):
    """Francophone Excel export dialect: semicolon delimiter, doubled quotes,
    \r\n line terminator. Tolerates UTF-8 BOM via the encoding hint
    'utf-8-sig' chosen in read_csv when the user picks this dialect."""

    delimiter = ";"
    quotechar = '"'
    doublequote = True
    skipinitialspace = False
    lineterminator = "\r\n"
    quoting = csv.QUOTE_MINIMAL


csv.register_dialect("excel-fr", ExcelFRDialect)


_CSV_DIALECT_PRESETS = {
    "excel": {"delimiter": ",", "dialect": "excel"},
    "excel-fr": {"delimiter": ";", "dialect": "excel-fr"},
}


# ---------------------------------------------------------------------------
# Configuration helpers
# ---------------------------------------------------------------------------

def load_config(path):
    """Load and return the mapping configuration JSON."""
    with open(path, encoding="utf-8") as f:
        return json.load(f)


# ---------------------------------------------------------------------------
# Date handling
# ---------------------------------------------------------------------------

_DATE_FORMAT_MAP = {
    "YYYY-MM-DD": "%Y-%m-%d",
    "DD/MM/YYYY": "%d/%m/%Y",
    "DD-MM-YYYY": "%d-%m-%Y",
    "MM/DD/YYYY": "%m/%d/%Y",
    "DD.MM.YYYY": "%d.%m.%Y",
}


# Excel stores a date as the number of days since 1899-12-30; a sheet exported without
# date formatting shows that number (45809 = 2025-06-01). Accepted range: 1954-2119.
_EXCEL_EPOCH = datetime(1899, 12, 30)
_EXCEL_SERIAL_RANGE = (20000, 80000)


def _excel_serial_date(value):
    """Return YYYY-MM-DD for an Excel serial date ('45809' or '45809.0'), else None."""
    head, _, tail = value.partition(".")
    if not head.isdigit() or (tail and set(tail) != {"0"}):
        return None
    n = int(head)
    if not _EXCEL_SERIAL_RANGE[0] <= n <= _EXCEL_SERIAL_RANGE[1]:
        return None
    return (_EXCEL_EPOCH + timedelta(days=n)).strftime("%Y-%m-%d")


def parse_date(value, fmt):
    """Parse a date string and return YYYY-MM-DD, or the original value on failure.

    An Excel serial date (a bare day count) is converted whatever *fmt* says."""
    if not value or not value.strip():
        return value
    value = value.strip()
    if fmt == "auto":
        for python_fmt in _DATE_FORMAT_MAP.values():
            try:
                return datetime.strptime(value, python_fmt).strftime("%Y-%m-%d")
            except ValueError:
                continue
        return _excel_serial_date(value) or value
    python_fmt = _DATE_FORMAT_MAP.get(fmt, fmt)
    try:
        return datetime.strptime(value, python_fmt).strftime("%Y-%m-%d")
    except ValueError:
        return _excel_serial_date(value) or value


def is_valid_date(value, fmt):
    """Return True if value can be parsed as a date with *fmt*."""
    result = parse_date(value, fmt)
    # If the output matches ISO format, parsing succeeded
    try:
        datetime.strptime(result, "%Y-%m-%d")
        return True
    except ValueError:
        return False


# ---------------------------------------------------------------------------
# Entity & value resolution
# ---------------------------------------------------------------------------

def resolve_entity(value, entity_type, entity_map):
    """Look up a legacy ID in the entity map.  Returns the mapped value or None."""
    mappings = entity_map.get(entity_type, {}).get("mappings", {})
    return mappings.get(str(value))


def map_value(value, map_name, value_maps):
    """Translate a legacy enum value via value_maps."""
    vmap = value_maps.get(map_name, {})
    key = str(value).strip()
    return vmap.get(key.upper(), vmap.get(key, value))


# ---------------------------------------------------------------------------
# Commission derivation (D4 formula)
#
# When a customer's legacy CSV does not carry a commission column, derive
# (commission_amount, commission_rate) from the disbursement balance equation:
#
#     implied_commission = total_collected
#                        − expenses
#                        − deposit
#                        − net_disbursed
#                        + prior_balance
#
#     rate = implied_commission / total_collected × 100
#
# Edge guards:
#   • total_collected == 0    → commission=0, rate=0, NO warning (zero-rent period)
#   • implied < 0             → commission=0, rate=0, WARNING raised
#   • rate > 100              → commission=0, rate=0, WARNING raised
#
# The five input roles are fixed by the formula; only the LEGACY column names
# carrying each role vary per customer (declared via the per-type
# `commission_derivation.inputs` block in the mapping config).
# ---------------------------------------------------------------------------

def _to_decimal_loose(value):
    """Parse a numeric string for the implied-commission derivation, tolerating
    thousands separators and both the US ('1,234.56') and European ('1.234,56')
    conventions, comma-as-decimal, and embedded spaces. Empty/None/unparseable
    → 0.0.

    Delegates to _parse_amount (the single robust money parser) so commission
    derivation handles the SAME formats as the rest of the pipeline. Previously
    this did only `"," → "."` when there was no dot, so a US-thousands value
    like '720,000.00' (which KCRA's Reversements export uses on some rows) fell
    through to float() → ValueError → 0.0, silently zeroing net_disbursed and
    inflating the implied commission to ~100% — which the 30% cap then rejected
    on import (9 owner-disbursement rows failed this way). Only called by
    _apply_commission_derivation (forward ref to _parse_amount is fine — resolved
    at call time)."""
    v = _parse_amount(value)
    return 0.0 if v is None else v


def _parse_amount(value):
    """Parse a numeric amount tolerating thousands separators and both the US
    ('1,234.56') and European ('1.234,56' / '1234,56') conventions.

    Needed because some KCRA exports (e.g. the premier-paiement file) format
    money as '320,000.00' (comma = thousands) while others use plain integers.
    Returns a float, or None for empty/None/unparseable input.
    """
    if value is None:
        return None
    s = str(value).strip().replace(" ", "").replace("\xa0", "")
    if not s:
        return None
    neg = s.startswith("-")
    if neg:
        s = s[1:]
    has_comma, has_dot = "," in s, "." in s
    if has_comma and has_dot:
        # The rightmost separator is the decimal point.
        if s.rfind(",") > s.rfind("."):
            s = s.replace(".", "").replace(",", ".")  # European: 1.234,56
        else:
            s = s.replace(",", "")                    # US: 1,234.56
    elif has_comma:
        parts = s.split(",")
        # Grouped in 3s (and a <=3-digit lead) → thousands; otherwise decimal comma.
        if len(parts) > 1 and all(len(p) == 3 for p in parts[1:]) and len(parts[0]) <= 3:
            s = "".join(parts)
        else:
            s = s.replace(",", ".")
    try:
        v = float(s)
        return -v if neg else v
    except ValueError:
        return None


def compute_implied_commission(total_collected, expenses, deposit,
                               net_disbursed, prior_balance):
    """Compute implied commission and rate per the D4 balance equation.

    Returns (commission_amount, commission_rate, is_valid). is_valid=False
    means the caller should warn and fall back to (0, 0).
    """
    implied = (
        total_collected
        - expenses
        - deposit
        - net_disbursed
        + prior_balance
    )

    if total_collected == 0:
        # Cannot derive a percentage; not necessarily an error (zero-rent period).
        return 0.0, 0.0, True

    if implied < 0:
        return 0.0, 0.0, False

    rate = implied / total_collected * 100.0
    if rate > 100.0:
        return 0.0, 0.0, False

    return implied, rate, True


def _apply_commission_derivation(legacy_row, output, commission_derivation,
                                 warnings=None, row_label=None):
    """If `commission_derivation` is configured, derive commission_amount and
    commission_rate from the raw legacy row and stamp them on `output`
    (overwriting anything the regular column loop produced for those fields).

    `warnings` is an optional list to which a fallback message is appended
    when the derivation hits an edge guard (negative implied or rate > 100%).
    `row_label` is a short string used in the warning text for traceability.
    """
    if not commission_derivation:
        return
    if commission_derivation.get("method") != "implied_from_balance_equation":
        return
    inputs = commission_derivation.get("inputs", {})
    if not inputs:
        return

    col_total    = inputs.get("total_collected", "")
    col_expenses = inputs.get("expenses", "")
    col_deposit  = inputs.get("deposit", "")
    col_net      = inputs.get("net_disbursed", "")
    col_prior    = inputs.get("prior_balance", "")

    total_collected = _to_decimal_loose(legacy_row.get(col_total, "")) if col_total else 0.0
    expenses        = _to_decimal_loose(legacy_row.get(col_expenses, "")) if col_expenses else 0.0
    deposit         = _to_decimal_loose(legacy_row.get(col_deposit, "")) if col_deposit else 0.0
    net_disbursed   = _to_decimal_loose(legacy_row.get(col_net, "")) if col_net else 0.0
    prior_balance   = _to_decimal_loose(legacy_row.get(col_prior, "")) if col_prior else 0.0

    commission_amount, commission_rate, is_valid = compute_implied_commission(
        total_collected, expenses, deposit, net_disbursed, prior_balance,
    )

    if not is_valid:
        implied_raw = (
            total_collected - expenses - deposit - net_disbursed + prior_balance
        )
        if warnings is not None:
            label = row_label or "(row)"
            warnings.append(
                "%s: implied_commission=%.2f is out of valid range "
                "[0, %.2f]; using commission_amount=0, rate=0 (fallback)"
                % (label, implied_raw, total_collected)
            )
        commission_amount = 0.0
        commission_rate = 0.0

    # Format consistent with the rest of the pipeline: amount as int when
    # whole, rate with four decimals (matches the legacy standalone adapter).
    if commission_amount == int(commission_amount):
        output["commission_amount"] = str(int(commission_amount))
    else:
        output["commission_amount"] = str(commission_amount)
    output["commission_rate"] = "%.4f" % commission_rate


def _apply_disbursement_date_fallback(output, warnings=None, row_label=None):
    """Owner-disbursement safety net: when disbursement_date (mapped from datepai)
    is not a valid ISO date, fall back to period_start (derived from datereleve,
    always valid). Some legacy Reversements rows have an amount typed into the
    date cell (e.g. '200000'); parse_date leaves such a value unchanged and the
    non-blank-only validation lets it through, so the backend then rejects the
    whole payout. Recovering to the statement month keeps the row."""
    dd = output.get("disbursement_date")
    ps = output.get("period_start")
    if not dd or not ps:
        return
    if is_valid_date(dd, "YYYY-MM-DD"):
        return
    if is_valid_date(ps, "YYYY-MM-DD"):
        if warnings is not None:
            warnings.append(
                "%s: disbursement_date %r is not a valid date; falling back to "
                "period_start %s" % (row_label or "(row)", dd, ps)
            )
        output["disbursement_date"] = ps


def _apply_invoice_issue_date_fallback(output, warnings=None, row_label=None):
    """Invoice safety net: an invoice whose issue date is empty (some exports leave
    datedb blank) takes its due date, so the invoice is imported instead of being
    rejected for "issue_date is required". The row is named in the warnings, and the
    agency data report lists the invoices whose issue date was empty."""
    if "legacy_invoice_id" not in output or (output.get("issue_date") or "").strip():
        return
    due = (output.get("due_date") or "").strip()
    if due and is_valid_date(due, "YYYY-MM-DD"):
        if warnings is not None:
            warnings.append("%s: issue_date is empty; using due_date %s" % (row_label or "(row)", due))
        output["issue_date"] = due


# ---------------------------------------------------------------------------
# Row transformation
# ---------------------------------------------------------------------------

def _derive_month_bound(iso_date_str, kind):
    """Replace an ISO date string (YYYY-MM-DD) with the first/last day of its
    month per *kind* ('month_start' or 'month_end'). On parse failure or
    unknown kind, returns the input unchanged.

    Used by the per-column `derive` primitive so a single source date column
    (e.g. KCRA's `datereleve`) can populate both period_start and period_end
    in canonical owner_disbursements output.
    """
    if not isinstance(iso_date_str, str):
        return iso_date_str
    try:
        d = datetime.strptime(iso_date_str.strip(), "%Y-%m-%d").date()
    except (ValueError, TypeError):
        return iso_date_str
    if kind == "month_start":
        return d.replace(day=1).isoformat()
    if kind == "month_end":
        last = monthrange(d.year, d.month)[1]
        return d.replace(day=last).isoformat()
    return iso_date_str


def append_columns(value, mapping, legacy_row):
    """Join *value* with the values of mapping["append_columns"] from the same
    row, separated by mapping["separator"] (default "-"). Used when one source
    id is not unique on its own: Butler reuses a receipt number (idr) across
    payments of different appels, so idr + numero_appel makes the reference.
    Empty appended values are left out."""
    cols = mapping.get("append_columns")
    if not cols or value == "" or legacy_row is None:
        return value
    parts = [str(value)] + [(legacy_row.get(c) or "").strip() for c in cols]
    return mapping.get("separator", "-").join(p for p in parts if p)


def _apply_column_mapping(value, mapping, value_maps, output, legacy_row=None):
    """Apply value_map / date_format / derive / scale to *value* per *mapping*
    and write the result onto *output* at mapping["target"]. Returns the
    (possibly transformed) value so callers can chain if needed.

    Date semantics: date_format runs BEFORE derive, so derive always sees an
    ISO YYYY-MM-DD. When derive is configured without date_format, value is
    assumed to already be ISO (per the primitive's documented contract).
    """
    target = mapping["target"]

    if "value_map" in mapping:
        value = map_value(value, mapping["value_map"], value_maps)

    if "date_format" in mapping:
        value = parse_date(value, mapping["date_format"])

    if "derive" in mapping:
        value = _derive_month_bound(value, mapping["derive"])

    if "scale" in mapping:
        try:
            scaled = float(value) * mapping["scale"]
            if mapping.get("truncate_decimals", False) or scaled == int(scaled):
                value = str(int(scaled))
            else:
                value = str(scaled)
        except (ValueError, TypeError):
            pass

    # Prepend a fixed string — used to synthesize a stable key from a source id
    # when the legacy export has no natural one (e.g. a first-payment file with no
    # invoice number: iddem -> legacy_invoice_id with prefix "PREMFACT-").
    if "prefix" in mapping and value != "":
        value = str(mapping["prefix"]) + str(value)

    value = append_columns(value, mapping, legacy_row)

    output[target] = value
    return value


def _iter_mappings(config):
    """Yield the list of column-mappings for a source column.

    The mapping config supports two shapes per source column:
      • dict  — single mapping (the original shape).
      • list  — N mappings sharing the same source value, used when one
                column must populate multiple output targets (e.g. KCRA's
                `datereleve` → period_start + period_end via `derive`).
    """
    if isinstance(config, list):
        return config
    return [config]


def _iter_column_mappings(column_config):
    """Iterate (legacy_col, mapping_dict) pairs across the whole column_config,
    flattening the array-of-mappings shape. Use this in helpers that need to
    look up a target/lookup/date_format across all configured mappings — keeps
    them oblivious to whether a given source column is a dict or a list.

    Keys starting with an underscore are treated as inline comment slots
    (e.g. "_columns_note") and skipped — same convention used elsewhere in
    the mapping config (`_comment`, `_revision_history`, etc.).
    """
    for legacy_col, cfg in column_config.items():
        if legacy_col.startswith("_"):
            continue
        for mapping in _iter_mappings(cfg):
            yield legacy_col, mapping


def transform_row(legacy_row, column_config, entity_map, value_maps, defaults,
                  commission_derivation=None, warnings=None, row_label=None,
                  line_items_assembly=None, invoice_decomposition=None):
    """Transform a single legacy CSV row into a MAAGI-format dict.

    Returns (output_dict, error_string).  If error_string is not None the row
    should be skipped and the error recorded as a warning.

    Per-column config is a dict for a single mapping, or a list of dicts when
    one source column must populate multiple output fields (used by the
    `derive` primitive — e.g. one date → period_start + period_end).

    When `commission_derivation` is supplied (the per-type config's
    `commission_derivation` block), a post-processing step derives
    commission_amount + commission_rate from the raw legacy row via the D4
    balance equation and overwrites whatever the column loop produced for
    those targets. See _apply_commission_derivation for the contract.

    When `line_items_assembly` is supplied (the per-type config's
    `line_items_assembly` block), a post-processing step composes the
    `line_items` JSON column from N source columns. See _assemble_line_items
    for the config contract. Skipped when the row's payment_kind doesn't
    match the configured trigger value.
    """
    output = dict(defaults)

    for legacy_col, config in column_config.items():
        if legacy_col.startswith("_"):
            continue  # inline comment slot (e.g. "_columns_note")
        raw = legacy_row.get(legacy_col, "")
        value = raw.strip() if raw else ""
        if not value:
            continue

        for mapping in _iter_mappings(config):
            target = mapping["target"]
            current = value

            # --- Entity lookup ---
            if "lookup" in mapping:
                entity_type = mapping["lookup"]
                resolved = resolve_entity(current, entity_type, entity_map)
                if resolved is None:
                    return None, "unmapped_%s: %s" % (entity_type, current)

                if isinstance(resolved, dict):
                    # Complex mapping (renter with lease/property/unit, or owner)
                    explicit_field = mapping.get("field")
                    if explicit_field and explicit_field in resolved:
                        # The config says exactly which field to pull
                        output[target] = resolved[explicit_field]
                    elif "lease_number" in resolved:
                        output["lease_id"] = resolved["lease_number"]
                        if "renter_code" in resolved:
                            output["renter_code"] = resolved["renter_code"]
                        if "property_code" in resolved:
                            output["property_id"] = resolved["property_code"]
                        if "unit_number" in resolved:
                            output["unit_id"] = resolved["unit_number"]
                    elif target in resolved:
                        output[target] = resolved[target]
                    else:
                        # Fallback: dump all mapped fields
                        for k, v in resolved.items():
                            output[k] = v
                    continue  # skip further processing for this mapping
                else:
                    current = str(resolved)

            _apply_column_mapping(current, mapping, value_maps, output, legacy_row)

    # --- D4 commission derivation (post-processing) ---
    # Authoritative source when configured — overwrites column-loop output.
    _apply_commission_derivation(
        legacy_row, output, commission_derivation,
        warnings=warnings, row_label=row_label,
    )

    # --- Owner-disbursement date safety net (post-processing) ---
    # Only for owner_disbursements (gated on commission_derivation, which only
    # that type configures). Some legacy rows have a non-date typed into datepai
    # (e.g. an amount like '200000'); parse_date passes such a value through
    # unchanged and the transform's own validation only checks non-blank, so it
    # reaches the backend and is rejected ("must be YYYY-MM-DD"). Fall back to
    # the statement period start (period_start, derived from datereleve and
    # always a valid ISO date) so an otherwise-good payout isn't lost to one bad
    # cell.
    if commission_derivation:
        _apply_disbursement_date_fallback(output, warnings=warnings, row_label=row_label)

    # --- Line-items composition (post-processing) ---
    # Only fires when payment_kind matches the configured trigger value.
    _assemble_line_items(legacy_row, output, line_items_assembly)

    # --- Invoice arrears decomposition (post-processing) ---
    # Splits the legacy running balance into a current-period charge + a carried
    # prior_balance line. Absent from config → no-op. Runs after line-items so it
    # authoritatively sets line_items/total_amount for invoice-mode facture rows.
    _apply_invoice_decomposition(legacy_row, output, invoice_decomposition)

    # --- Invoice issue date safety net (post-processing) ---
    _apply_invoice_issue_date_fallback(output, warnings=warnings, row_label=row_label)

    return output, None


def _assemble_line_items(legacy_row, output, assembly_config):
    """Compose the `line_items` JSON column from N source columns.

    Config shape:
        {
          "when_payment_kind": "first_payment",
          "components": [
            {
              "source":     "<legacy column name>",
              "code":       "<line item code>",
              "label":      "<human-readable label>",
              "kind":       "deposit" | "prepaid_rent" | "fee" | "rent" | "other",
              "description_source": "<optional legacy column for free-form notes>"
            },
            ...
          ]
        }

    Only fires when `output["payment_kind"] == when_payment_kind`. Components
    with a zero/blank amount are skipped (so a row with no `frais_autres`
    doesn't produce an empty line item). When NO components have non-zero
    amounts, the output `line_items` key is left untouched — the backend's
    FirstPaymentCompositionValidator will hard-reject the row downstream,
    surfacing the gap to the operator instead of producing a silently empty
    composition.
    """
    if not assembly_config:
        return

    # Standalone invoices (and any always-on config) compose line_items on every
    # row — there is no payment_kind gate. Set `"always": true` in the assembly
    # config, or omit it for the renter-payments first-payment gate.
    if not assembly_config.get("always", False):
        trigger = assembly_config.get("when_payment_kind", "first_payment")
        if output.get("payment_kind") != trigger:
            return

    components = assembly_config.get("components", [])
    items = []
    for comp in components:
        source = comp.get("source")
        if not source:
            continue
        raw = (legacy_row.get(source) or "").strip()
        if not raw:
            continue
        base = _parse_amount(raw)
        if base is None or base <= 0:
            continue

        # Optional multiplier column (e.g. monthly rent × periode for a
        # multi-month appel). Blank/invalid resolves to ×1 so a missing
        # multiplier never zeroes the line.
        mult = 1
        mult_src = comp.get("multiply_by")
        if mult_src:
            m = _parse_amount((legacy_row.get(mult_src) or "").strip())
            if m is not None and m > 0:
                mult = int(m) if m == int(m) else m
        amount = base * mult

        item = {
            "code":       comp.get("code", source),
            "label":      comp.get("label", source),
            "quantity":   mult,
            "unit_price": int(base) if base == int(base) else base,
            "amount":     int(amount) if amount == int(amount) else amount,
            "kind":       comp.get("kind", "other"),
        }
        # Optional free-form description column (e.g. frais_autres_description).
        desc_source = comp.get("description_source")
        if desc_source:
            desc = (legacy_row.get(desc_source) or "").strip()
            if desc:
                item["description"] = desc
        items.append(item)

    if items:
        payload = json.dumps(items, ensure_ascii=False)
        output["line_items"] = payload
        # When the row also carries an inline legacy invoice (first-payment
        # appel), reuse the same composition for the invoice so the created
        # Facture is itemised (deposit / prepaid rent / fees) rather than a
        # single "Loyer" summary line. Opt-in; recurring rows have no assembly
        # and fall through to invoice_total (single summary line).
        if assembly_config.get("also_emit_invoice_line_items"):
            output["invoice_line_items"] = payload
        # Drive invoice totals from the composed line items. `set_total_from_items`
        # is a list of output fields (e.g. ["amount_due","invoice_total"] or, when
        # the invoice is paid in full at composition, also "amount_paid") that are
        # set to the sum of the item amounts — required because the backend's
        # FirstPaymentCompositionValidator hard-rejects a row whose line_items sum
        # != amount_due. Source totals are often blank (mnt_total_du /
        # montant_facture), so the sum is the authoritative total.
        set_fields = assembly_config.get("set_total_from_items")
        if set_fields:
            total = sum(it["amount"] for it in items)
            total_str = str(int(total)) if float(total) == int(total) else str(total)
            for fld in set_fields:
                output[fld] = total_str


def _month_end_span(iso_start, periode):
    """Last day of the month (periode-1) months after iso_start (YYYY-MM-DD).

    period_end for a multi-month appel spans `periode` calendar months from the
    period_start month; periode<=1 gives the end of the start month. Returns the
    input unchanged on parse failure.
    """
    if not isinstance(iso_start, str):
        return iso_start
    try:
        d = datetime.strptime(iso_start.strip(), "%Y-%m-%d").date()
    except (ValueError, TypeError):
        return iso_start
    span = max(int(periode), 1)
    m = d.month + span - 1
    y = d.year + (m - 1) // 12
    m = (m - 1) % 12 + 1
    last = monthrange(y, m)[1]
    return "%04d-%02d-%02d" % (y, m, last)


def _apply_invoice_decomposition(legacy_row, output, config):
    """Decompose a legacy avis d'échéance into a CURRENT-period charge plus a
    carried prior balance (arrears when positive, credit when negative).

    The AE Facture amount columns (`mntdu` / `mntchargedu` / `mnt_total_du`) are
    running BALANCES — they grow with arrears and shrink on payment — so they
    must not be used as a per-invoice charge (that double-counts arrears across
    consecutive appels). This step instead:

      • builds `line_items` = the current period's rent/charges/penalty, scaled
        by `periode` (a quarterly appel = 3× the monthly rent);
      • sets `total_amount` to that current charge (NOT the balance);
      • emits `prior_balance` = `mnt_total_du − current charge` — the carried
        balance the importer posts as a DISTINCT "Solde antérieur" line
        (arrears if > 0, credit if < 0), so the rendered avis reconciles to the
        legacy total due without blending arrears into the rent line;
      • spans `period_end` across `periode` months from `period_start`.

    Absent from config → no-op (behaviour unchanged).
    """
    if not config:
        return

    def num(col):
        raw = (legacy_row.get(col) or "").strip()
        try:
            return int(float(raw)) if raw else 0
        except (ValueError, TypeError):
            return 0

    periode = max(num(config.get("periode_source", "periode")), 1)
    rent = num(config.get("rent_source", "mntloyer"))
    charge = num(config.get("charge_source", "mntcharge"))
    penalty = num(config.get("penalty_source", "penalite"))
    balance = num(config.get("balance_source", "mnt_total_du"))

    items = []
    if rent > 0:
        items.append({"code": "rent", "label": config.get("rent_label", "Loyer"),
                      "quantity": periode, "unit_price": rent, "amount": rent * periode, "kind": "rent"})
    if charge > 0:
        items.append({"code": "charge", "label": config.get("charge_label", "Charges"),
                      "quantity": periode, "unit_price": charge, "amount": charge * periode, "kind": "fee"})
    if penalty > 0:
        items.append({"code": "penalty", "label": config.get("penalty_label", "Penalite"),
                      "quantity": 1, "unit_price": penalty, "amount": penalty, "kind": "penalty"})

    current = rent * periode + charge * periode + penalty
    if items:
        output["line_items"] = json.dumps(items, ensure_ascii=False)
    output["total_amount"] = str(current)
    output[config.get("prior_balance_target", "prior_balance")] = str(balance - current)

    ps = output.get("period_start", "")
    if ps:
        output["period_end"] = _month_end_span(ps, periode)


def _day_before(iso_date):
    """The day before an ISO date (YYYY-MM-DD). For a first-of-month date this is
    the last day of the previous month. Returns the input unchanged on failure."""
    try:
        d = datetime.strptime(iso_date.strip(), "%Y-%m-%d").date()
    except (ValueError, TypeError):
        return iso_date
    if d.day > 1:
        return d.replace(day=d.day - 1).isoformat()
    m = d.month - 1 or 12
    y = d.year - (1 if d.month == 1 else 0)
    last = monthrange(y, m)[1]
    return "%04d-%02d-%02d" % (y, m, last)


def _emit_opening_balance_rows(transformed_rows, config):
    """Emit one opening-balance obligation per lease (renter+unit) carrying the
    pre-window arrears the imported period invoices don't cover.

    The earliest appel's `prior_balance` is the balance owed BEFORE the first
    imported period (accumulated arrears from before the export window). Seeding
    it as a distinct opening_balance invoice — dated just before the earliest
    period — makes ArrearsForLeaseBefore (and the avis "Impayés" line) reconcile
    to the legacy total_due without back-filling the pre-window months.

    Only POSITIVE balances (arrears) are emitted here; a negative earliest
    balance is a pre-window CREDIT that must be seeded as a renter_credit (a
    separate path — invoices cannot carry a negative total). Returns [] when the
    feature is not configured.
    """
    if not config or not config.get("emit_opening_balance"):
        return []
    prior_key = config.get("prior_balance_target", "prior_balance")
    label = config.get("opening_balance_label", "Solde anterieur reporte")
    role = config.get("opening_balance_role", "opening_balance")

    # Group per lease. In the bundle flow rows carry a resolved lease_id; in the
    # bundle-less flow they carry only the legacy renter+unit ids. Either way,
    # one opening-balance obligation per distinct lease.
    id_fields = ("lease_id", "renter_code", "property_id", "unit_id",
                 "legacy_lease_id", "legacy_lease_number",
                 "legacy_renter_id", "legacy_unit_id", "legacy_owner_id", "currency")
    groups = {}
    for r in transformed_rows:
        key = r.get("lease_id") or (r.get("legacy_renter_id", ""), r.get("legacy_unit_id", ""))
        if not key or key == ("", ""):
            continue
        groups.setdefault(key, []).append(r)

    out = []
    for rows in groups.values():
        dated = [r for r in rows if r.get("period_start")]
        if not dated:
            continue
        earliest = min(dated, key=lambda r: r["period_start"])
        try:
            pb = int(float(earliest.get(prior_key, "0") or 0))
        except (ValueError, TypeError):
            pb = 0
        if pb <= 0:
            continue
        ob_start = _day_before(earliest["period_start"])
        line = [{"code": "opening_balance", "label": label, "quantity": 1,
                 "unit_price": pb, "amount": pb, "kind": "rent"}]
        # Carry the earliest row's identity (resolved lease_id/renter_code in the
        # bundle flow, legacy ids otherwise) so the seed lands on the same lease.
        ob = {k: earliest[k] for k in id_fields if earliest.get(k)}
        ob.update({
            "legacy_invoice_id": earliest.get("legacy_invoice_id", "OB") + "-OB",
            "billing_role": role,
            "currency": earliest.get("currency", "XOF"),
            "issue_date": ob_start, "due_date": ob_start,
            "period_start": ob_start, "period_end": ob_start,
            "total_amount": str(pb),
            "line_items": json.dumps(line, ensure_ascii=False),
        })
        out.append(ob)
    return out


def _aggregate_rows(legacy_rows, agg_config):
    """Collapse several source rows that share a group key into one row.

    Used when multiple legacy rows describe ONE logical entity — e.g. KCRA V4's
    per-(appel, month) rows that together form a single rent-call invoice (one
    `numero_appel`, several `periode_mois`). Config shape:

        {
          "group_key": "numero_appel",
          "ops":  { "<col>": "sum" | "max" | "min" | "first", ... },
          "emit": { "<new_col>": { "source": "<col>", "op": "min"|"max"|"sum" }, ... }
        }

    `ops` overwrite an existing column with its aggregate across the group (e.g.
    montant_total_du → max = the balance called; montant_total_loyer_paye → sum
    = total paid). `emit` add NEW synthesized columns (e.g. periode_mois_start =
    min, periode_mois_end = max — so the invoice period can span the whole
    cycle). Every other column takes the first non-blank value in the group.

    Rows whose group_key is blank are NOT grouped — each passes through
    unchanged (e.g. payments with no appel number). Group order follows first
    appearance. max/min compare numerically when every value parses as a
    number, else lexicographically (correct for ISO YYYY-MM-DD dates).
    """
    if not agg_config:
        return legacy_rows
    key = agg_config.get("group_key")
    if not key:
        return legacy_rows
    ops = agg_config.get("ops", {})
    emit = agg_config.get("emit", {})

    def _fnum(v):
        try:
            return float((v or "").strip().replace(",", ""))
        except (ValueError, AttributeError):
            return None

    def _fmt(n):
        if n is None:
            return ""
        return str(int(round(n))) if abs(n - round(n)) < 1e-9 else ("%.2f" % n)

    def _agg(values, op):
        nonblank = [v for v in values if (v or "").strip() != ""]
        if not nonblank:
            return ""
        if op == "first":
            return nonblank[0]
        if op == "sum":
            return _fmt(sum((_fnum(v) or 0.0) for v in nonblank))
        if op in ("max", "min"):
            nums = [_fnum(v) for v in nonblank]
            if all(n is not None for n in nums):
                return _fmt(max(nums) if op == "max" else min(nums))
            stripped = [v.strip() for v in nonblank]
            return max(stripped) if op == "max" else min(stripped)
        return nonblank[0]

    groups = {}         # group_key -> list of rows (dict preserves order, 3.7+)
    passthrough = []
    for row in legacy_rows:
        gk = (row.get(key) or "").strip()
        if not gk:
            passthrough.append(row)
            continue
        groups.setdefault(gk, []).append(row)

    out = []
    for rows in groups.values():
        merged = dict(rows[0])
        # Backfill any blank base field from the first non-blank in the group.
        cols = set()
        for r in rows:
            cols.update(r.keys())
        for c in cols:
            if (merged.get(c) or "").strip() == "":
                for r in rows:
                    if (r.get(c) or "").strip() != "":
                        merged[c] = r[c]
                        break
        for col, op in ops.items():
            merged[col] = _agg([r.get(col, "") for r in rows], op)
        for new_col, spec in emit.items():
            merged[new_col] = _agg(
                [r.get(spec.get("source"), "") for r in rows],
                spec.get("op", "first"),
            )
        out.append(merged)
    out.extend(passthrough)
    return out


# ---------------------------------------------------------------------------
# Opening-balance calculation
# ---------------------------------------------------------------------------

def _entity_key_for_type(import_type):
    """Return the legacy-CSV column used to group rows by entity, and the
    MAAGI output column that receives the opening balance."""
    if import_type == "renter_payments":
        return "renter_code", "opening_balance"
    elif import_type == "owner_disbursements":
        return "owner_email", "opening_balance"
    return None, None


def _group_key_from_legacy(row, column_config, import_type):
    """Extract the legacy entity ID from a raw CSV row for grouping."""
    if import_type == "renter_payments":
        for legacy_col, mapping in _iter_column_mappings(column_config):
            if mapping.get("lookup") == "renters":
                return row.get(legacy_col, "").strip()
    elif import_type == "owner_disbursements":
        for legacy_col, mapping in _iter_column_mappings(column_config):
            if mapping.get("lookup") == "owners":
                return row.get(legacy_col, "").strip()
    return None


def _date_column_for_type(column_config, import_type):
    """Return (legacy_col, date_format) for the primary date column."""
    preferred_targets = {
        "renter_payments": "due_date",
        "owner_disbursements": "disbursement_date",
        "invoices": "issue_date",
    }
    target_name = preferred_targets.get(import_type, "due_date")
    for legacy_col, mapping in _iter_column_mappings(column_config):
        if mapping.get("target") == target_name:
            return legacy_col, mapping.get("date_format", "YYYY-MM-DD")
    # Fallback: first date column
    for legacy_col, mapping in _iter_column_mappings(column_config):
        if "date_format" in mapping:
            return legacy_col, mapping["date_format"]
    return None, None


def calculate_opening_balances(legacy_rows, column_config, entity_map,
                               value_maps, defaults, cutoff_date, import_type,
                               commission_derivation=None,
                               line_items_assembly=None):
    """Compute per-entity opening balances from pre-cutoff rows.

    Returns:
        balances: dict mapping legacy_entity_id -> balance amount (int/float)
        post_cutoff_rows: list of (legacy_row, transformed_row) for rows on/after cutoff
        warnings: list of warning strings
    """
    if not cutoff_date:
        # No cutoff -- every row passes through, no balances
        transformed = []
        warnings = []
        for idx, row in enumerate(legacy_rows):
            out, err = transform_row(
                row, column_config, entity_map, value_maps, defaults,
                commission_derivation=commission_derivation,
                line_items_assembly=line_items_assembly,
                warnings=warnings, row_label="Row %d" % (idx + 1),
            )
            if err:
                warnings.append("Row %d: %s -- skipped" % (idx + 1, err))
            else:
                transformed.append((row, out))
        return {}, transformed, warnings

    date_col, date_fmt = _date_column_for_type(column_config, import_type)

    # Accumulators keyed by legacy entity id
    balances = defaultdict(lambda: {"due": 0, "paid": 0, "gross": 0,
                                    "commission": 0, "net": 0})
    post_cutoff = []
    warnings = []
    cutoff_dt = datetime.strptime(cutoff_date, "%Y-%m-%d")

    for idx, row in enumerate(legacy_rows):
        # Determine the date for this row
        raw_date = row.get(date_col, "").strip() if date_col else ""
        parsed = parse_date(raw_date, date_fmt) if raw_date else ""
        try:
            row_dt = datetime.strptime(parsed, "%Y-%m-%d")
        except ValueError:
            # Cannot parse date -- transform and keep with a warning
            out, err = transform_row(
                row, column_config, entity_map, value_maps, defaults,
                commission_derivation=commission_derivation,
                line_items_assembly=line_items_assembly,
                warnings=warnings, row_label="Row %d" % (idx + 1),
            )
            if err:
                warnings.append("Row %d: %s -- skipped" % (idx + 1, err))
            else:
                warnings.append("Row %d: date '%s' is invalid -- included but no balance calc" % (idx + 1, raw_date))
                post_cutoff.append((row, out))
            continue

        legacy_id = _group_key_from_legacy(row, column_config, import_type)

        if row_dt < cutoff_dt:
            # Accumulate into balance
            if import_type == "renter_payments":
                for lcol, mapping in _iter_column_mappings(column_config):
                    if mapping.get("target") == "amount_due":
                        try:
                            balances[legacy_id]["due"] += float(row.get(lcol, 0) or 0)
                        except (ValueError, TypeError):
                            pass
                    if mapping.get("target") == "amount_paid":
                        try:
                            balances[legacy_id]["paid"] += float(row.get(lcol, 0) or 0)
                        except (ValueError, TypeError):
                            pass
            elif import_type == "owner_disbursements":
                for lcol, mapping in _iter_column_mappings(column_config):
                    t = mapping.get("target")
                    try:
                        val = float(row.get(lcol, 0) or 0)
                    except (ValueError, TypeError):
                        val = 0
                    if t == "amount":
                        balances[legacy_id]["gross"] += val
                    elif t == "commission_rate":
                        # commission_rate is a percentage; calculate later
                        pass
                    elif t == "net_amount":
                        balances[legacy_id]["net"] += val
            warnings.append("Row %d: before cutoff (%s) -- used for balance" % (idx + 1, cutoff_date))
        else:
            out, err = transform_row(
                row, column_config, entity_map, value_maps, defaults,
                commission_derivation=commission_derivation,
                line_items_assembly=line_items_assembly,
                warnings=warnings, row_label="Row %d" % (idx + 1),
            )
            if err:
                warnings.append("Row %d: %s -- skipped" % (idx + 1, err))
            else:
                post_cutoff.append((row, out))

    # Compute final balance numbers
    computed = {}
    for legacy_id, acc in balances.items():
        if import_type == "renter_payments":
            computed[legacy_id] = acc["due"] - acc["paid"]
        elif import_type == "owner_disbursements":
            computed[legacy_id] = acc["gross"] - acc["net"]

    return dict(computed), post_cutoff, warnings


def apply_opening_balances(transformed_rows, balances, column_config,
                           import_type, entity_map, manual_balances=None):
    """Stamp opening_balance on the first output row per entity.

    *balances* comes from calculate_opening_balances (legacy_id -> amount).
    *manual_balances* is an optional dict of legacy_id -> amount for the
    manual source mode.

    Returns the (possibly modified) list of output dicts.
    """
    bal = manual_balances if manual_balances is not None else balances
    if not bal:
        return [out for (_raw, out) in transformed_rows]

    # Figure out which MAAGI column identifies the entity
    maagi_key, bal_col = _entity_key_for_type(import_type)
    if not maagi_key or not bal_col:
        return [out for (_raw, out) in transformed_rows]

    # Build legacy_id -> maagi_key value mapping
    id_to_maagi = {}
    entity_section = "renters" if import_type == "renter_payments" else "owners"
    mappings = entity_map.get(entity_section, {}).get("mappings", {})
    for lid, val in mappings.items():
        if isinstance(val, dict):
            id_to_maagi[lid] = val.get(maagi_key, lid)
        else:
            id_to_maagi[lid] = val

    seen = set()
    results = []
    for raw_row, out in transformed_rows:
        legacy_id = _group_key_from_legacy(raw_row, column_config, import_type)
        if legacy_id and legacy_id not in seen and legacy_id in bal:
            out[bal_col] = str(int(bal[legacy_id])) if bal[legacy_id] == int(bal[legacy_id]) else str(bal[legacy_id])
            seen.add(legacy_id)
        results.append(out)
    return results


# ---------------------------------------------------------------------------
# Bundle loader — single denormalised lease export from the MAAGI
# `GET /api/v1/leases/export` endpoint.
#
# Builds five in-memory dicts in one pass keyed on the legacy_*_id columns:
#   - leases_by_legacy_lease_id
#   - leases_by_legacy_lease_number
#   - renters_by_legacy_renter_id
#   - properties_by_legacy_property_id
#   - units_by_legacy_unit_id
# Plus a derived index for triangulation:
#   - leases_by_renter_property: {(renter_id, property_id): [lease_row, ...]}
# ---------------------------------------------------------------------------

# Staleness contract (Decisions §7 of the proposal).
_BUNDLE_STALE_WARN_SECONDS = 24 * 60 * 60          # 24 hours
_BUNDLE_STALE_ERROR_SECONDS = 7 * 24 * 60 * 60     # 7 days


def check_bundle_staleness(bundle_path, now=None):
    """Validate the bundle CSV's mtime against the current run time.

    Per Decisions §7:
      - delta > 7 days  -> SystemExit (force re-export).
      - 24h < delta <=7d -> stderr warning, proceed.
      - delta <= 24h    -> silent.

    *now* is injectable for tests (epoch seconds).
    """
    if not os.path.exists(bundle_path):
        raise SystemExit("bundle file not found: %s" % bundle_path)
    mtime = os.path.getmtime(bundle_path)
    current = time.time() if now is None else now
    delta = current - mtime
    if delta > _BUNDLE_STALE_ERROR_SECONDS:
        days = delta / 86400.0
        raise SystemExit(
            "bundle is too old (%.1f days since export); "
            "re-export and try again." % days
        )
    if delta > _BUNDLE_STALE_WARN_SECONDS:
        hours = delta / 3600.0
        sys.stderr.write(
            "warning: bundle is %.1f hours old; entities created since "
            "export will land in unresolved-payments.csv\n" % hours
        )


def _empty_bundle():
    """Return an empty bundle dict in the canonical shape."""
    return {
        "leases_by_legacy_lease_id": {},
        "leases_by_legacy_lease_number": {},
        "renters_by_legacy_renter_id": {},
        "properties_by_legacy_property_id": {},
        "units_by_legacy_unit_id": {},
        # All leases per unit (list, not dict) — needed for date-windowed
        # disambiguation when a unit hosted multiple tenancies over time.
        "leases_by_legacy_unit_id": defaultdict(list),
        "leases_by_renter_property": defaultdict(list),
        # Direct (renter, unit) lookup — primary resolver path post-backend-fix
        # that preserves legacy_unit_id on every lease.
        "leases_by_renter_unit": defaultdict(list),
        "all_leases": [],
    }


def _parse_bundle_date(value):
    """Parse a YYYY-MM-DD date from the bundle. Returns datetime or None."""
    if not value:
        return None
    value = value.strip()
    if not value:
        return None
    try:
        return datetime.strptime(value, "%Y-%m-%d")
    except ValueError:
        # Bundle dates are emitted as ISO by the MAAGI lease export.
        return None


def load_bundle(bundle_path, encoding="utf-8"):
    """Load the lease-export bundle CSV into a set of lookup dicts.

    Single pass over the file; each row contributes to multiple dicts.
    Empty `legacy_*_id` cells are skipped (the lease may not have been
    legacy-imported, in which case it cannot match any legacy payment row).

    Returns a dict shaped like _empty_bundle().
    """
    if encoding.lower().replace("-", "") == "utf8":
        encoding = "utf-8-sig"  # tolerate BOM

    bundle = _empty_bundle()

    with open(bundle_path, encoding=encoding, newline="") as f:
        reader = csv.DictReader(f)
        for row in reader:
            # Normalise: every value becomes a stripped string (or "").
            norm = {
                k: (v.strip() if isinstance(v, str) else "")
                for k, v in row.items()
            }
            bundle["all_leases"].append(norm)

            legacy_lease_id = norm.get("legacy_lease_id", "")
            legacy_lease_number = norm.get("legacy_lease_number", "")
            legacy_renter_id = norm.get("legacy_renter_id", "")
            legacy_property_id = norm.get("legacy_property_id", "")
            legacy_unit_id = norm.get("legacy_unit_id", "")

            if legacy_lease_id:
                bundle["leases_by_legacy_lease_id"][legacy_lease_id] = norm
            if legacy_lease_number:
                bundle["leases_by_legacy_lease_number"][legacy_lease_number] = norm
            if legacy_renter_id:
                # Renter may appear on multiple lease rows; keep the first.
                bundle["renters_by_legacy_renter_id"].setdefault(
                    legacy_renter_id, norm,
                )
            if legacy_property_id:
                bundle["properties_by_legacy_property_id"].setdefault(
                    legacy_property_id, norm,
                )
            if legacy_unit_id:
                bundle["units_by_legacy_unit_id"].setdefault(
                    legacy_unit_id, norm,
                )
                bundle["leases_by_legacy_unit_id"][legacy_unit_id].append(norm)

            # Triangulation index. Key on legacy IDs because that's what the
            # incoming payment row carries.
            if legacy_renter_id and legacy_property_id:
                key = (legacy_renter_id, legacy_property_id)
                bundle["leases_by_renter_property"][key].append(norm)
            if legacy_renter_id and legacy_unit_id:
                key = (legacy_renter_id, legacy_unit_id)
                bundle["leases_by_renter_unit"][key].append(norm)

    return bundle


# ---------------------------------------------------------------------------
# Lease resolver — three strategies in priority order.
#
# Per Decisions §3 of legacy-id-persistence-and-payment-resolver.md:
#   1. Direct lookup by `legacy_lease_id`.
#   2. Direct lookup by `legacy_lease_number`.
#   3. Triangulation by (legacy_renter_id, legacy_property_id, payment_date),
#      narrowed by legacy_unit_id when available (Decisions §9).
# ---------------------------------------------------------------------------

# Outcome buckets returned by resolve_lease().
RESOLVED = "resolved"
UNRESOLVED = "unresolved"
AMBIGUOUS = "ambiguous"
REJECTED = "rejected"

# Backend mandatory fields for renter_payments per
# internal/modules/import/infrastructure/processors/renter_payment_import_processor.go
# (lease_id OR renter_code is satisfied implicitly by the bundle resolver — both
# are populated from the matched bundle row before validation runs).
RENTER_PAYMENT_VALID_STATUSES = {"paid", "partial", "overdue", "cancelled", "pending"}
RENTER_PAYMENT_VALID_KINDS = {"first_payment", "recurring"}


def _validate_renter_payment_row(row):
    """Return a reason string if the row would be rejected by the backend
    import processor, or None if it would pass validation. Catches missing
    mandatory fields BEFORE the row reaches renter-payments.csv so operators
    don't have to discover the problem at import time.

    Mirrors the checks at renter_payment_import_processor.go:360-460:
        - amount_due:  required, parseable as positive number
        - amount_paid: required, parseable as non-negative number
        - due_date:    required, non-empty
        - status:      required, in RENTER_PAYMENT_VALID_STATUSES

    Period-matcher cross-checks (Phase 4b.4, Appendix F.4 / F.6 of the proposal):
        - payment_kind:     if present, must be in RENTER_PAYMENT_VALID_KINDS
        - coverage_periods: if present, must be a positive integer
        - line_items:       if present, must be valid JSON array of objects
                            carrying an "amount" each
        - composition:      when payment_kind=first_payment AND line_items
                            is populated, the sum of line-item amounts must
                            equal amount_due within ±1 minor unit (matches
                            the backend FirstPaymentCompositionValidator's
                            CompositionClean tolerance — anything outside
                            this is rejected upstream by the source-side
                            transform rather than reaching the importer)
    """
    def _is_blank(v):
        return v is None or str(v).strip() == ""

    def _to_num(v):
        try:
            return float(str(v).strip())
        except (ValueError, TypeError):
            return None

    if _is_blank(row.get("amount_due")):
        return "amount_due is required"
    amt_due = _to_num(row.get("amount_due"))
    if amt_due is None:
        return "amount_due is not a valid number"
    if amt_due <= 0:
        return "amount_due must be positive"

    if _is_blank(row.get("amount_paid")):
        return "amount_paid is required"
    amt_paid = _to_num(row.get("amount_paid"))
    if amt_paid is None:
        return "amount_paid is not a valid number"
    if amt_paid < 0:
        return "amount_paid cannot be negative"

    if _is_blank(row.get("due_date")):
        return "due_date is required"

    status = (row.get("status") or "").strip()
    if not status:
        return "status is required"
    if status not in RENTER_PAYMENT_VALID_STATUSES:
        return "status must be one of: " + ", ".join(sorted(RENTER_PAYMENT_VALID_STATUSES))

    payment_kind = (row.get("payment_kind") or "").strip().lower()
    if payment_kind and payment_kind not in RENTER_PAYMENT_VALID_KINDS:
        return "payment_kind must be one of: " + ", ".join(sorted(RENTER_PAYMENT_VALID_KINDS))

    cov = (row.get("coverage_periods") or "").strip()
    if cov:
        try:
            cov_int = int(cov)
        except (ValueError, TypeError):
            return "coverage_periods is not a valid integer"
        if cov_int <= 0:
            return "coverage_periods must be a positive integer"

    line_items_raw = (row.get("line_items") or "").strip()
    if line_items_raw:
        try:
            items = json.loads(line_items_raw)
        except (ValueError, TypeError):
            return "line_items is not valid JSON"
        if not isinstance(items, list):
            return "line_items must be a JSON array"
        line_total = 0.0
        for idx, item in enumerate(items):
            if not isinstance(item, dict):
                return "line_items[{}] must be an object".format(idx)
            item_amt = _to_num(item.get("amount"))
            if item_amt is None:
                return "line_items[{}].amount is required and must be a number".format(idx)
            line_total += item_amt

        # Composition cross-check (hard reject) only when explicitly first_payment.
        # Tolerance ±1 minor unit matches FirstPaymentCompositionValidator's
        # CompositionClean default (services/first_payment_composition_validator.go).
        if payment_kind == "first_payment":
            if abs(line_total - amt_due) > 1.0:
                return ("line_items sum ({:.0f}) does not match amount_due ({:.0f}) "
                        "for first_payment row — fix the source decomposition before re-importing"
                        ).format(line_total, amt_due)

    return None


# Backend mandatory fields for owner_disbursements per
# internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go
OWNER_DISBURSEMENT_VALID_STATUSES = {"completed", "pending", "cancelled"}


def _validate_owner_disbursement_row(row):
    """Return a reason string if the row would be rejected by the backend
    owner-disbursement processor, or None if it would pass."""
    def _is_blank(v):
        return v is None or str(v).strip() == ""

    def _to_num(v):
        try:
            return float(str(v).strip())
        except (ValueError, TypeError):
            return None

    # A legacy_owner_id (the source `idpro`) lets the importer resolve BOTH the owner and its
    # representative property server-side (no export/bundle) — so when present, property_id and the
    # owner_code/owner_email are not required. See internal-legacy-id-resolution.md.
    has_legacy_owner = not _is_blank(row.get("legacy_owner_id"))

    if not has_legacy_owner and _is_blank(row.get("property_id")):
        return "property_id is required"

    # Owner identifier soft transition (mirrors backend Phase 2):
    # owner_code is preferred (stable, not PII). owner_email still accepted
    # but emits a deprecation log at import time. At least one is required
    # (or a legacy_owner_id); email format is only validated when email is the
    # SOLE identifier present.
    owner_code = (row.get("owner_code") or "").strip()
    email = (row.get("owner_email") or "").strip()
    if not has_legacy_owner and not owner_code and not email:
        return "owner_code, owner_email, or legacy_owner_id is required"
    if not has_legacy_owner and not owner_code and email:
        if "@" not in email or "." not in email.split("@")[-1]:
            return "owner_email is not a valid email"

    if _is_blank(row.get("amount")):
        return "amount is required"
    amt = _to_num(row.get("amount"))
    if amt is None or amt <= 0:
        return "amount must be a positive number"

    if _is_blank(row.get("disbursement_date")):
        return "disbursement_date is required"

    status = (row.get("status") or "").strip().lower()
    if not status:
        return "status is required"
    if status not in OWNER_DISBURSEMENT_VALID_STATUSES:
        return "status must be one of: " + ", ".join(sorted(OWNER_DISBURSEMENT_VALID_STATUSES))

    return None


# Backend mandatory fields for expenses per
# internal/modules/import/infrastructure/processors/expense_import_processor.go
# Categories mirror financial/domain/expense_category.go's validExpenseCategories.
EXPENSE_VALID_CATEGORIES = {
    # Property-related
    "maintenance", "repair", "insurance", "utilities", "hoa_fees",
    "property_tax", "land_tax", "cleaning", "security", "gardening",
    # Agency operations
    "office_rent", "software_subscription", "marketing", "professional_legal",
    "professional_accounting", "bank_fees", "office_supplies", "travel",
    # Renter-related
    "damage", "late_penalty",
    # Catch-all
    "other",
}
EXPENSE_VALID_BEARER_TYPES = {"owner", "renter", "agency", "passthrough"}


def _validate_expense_row(row):
    """Return a reason string if the row would be rejected by the backend
    expense processor, or None if it would pass."""
    def _is_blank(v):
        return v is None or str(v).strip() == ""

    def _to_num(v):
        try:
            return float(str(v).strip())
        except (ValueError, TypeError):
            return None

    category = (row.get("category") or "").strip()
    if not category:
        return "category is required"
    if category not in EXPENSE_VALID_CATEGORIES:
        return "category is not a valid ExpenseCategory: " + category

    description = (row.get("description") or "").strip()
    if not description:
        return "description is required"
    if len(description) > 2000:
        return "description exceeds 2000 characters"

    if _is_blank(row.get("amount")):
        return "amount is required"
    amt = _to_num(row.get("amount"))
    if amt is None:
        return "amount must be a valid positive decimal number"
    if amt <= 0:
        return "amount must be positive"

    bearer = (row.get("bearer_type") or "").strip()
    if not bearer:
        return "bearer_type is required"
    if bearer not in EXPENSE_VALID_BEARER_TYPES:
        return "bearer_type must be one of: " + ", ".join(sorted(EXPENSE_VALID_BEARER_TYPES))

    if _is_blank(row.get("incurred_date")):
        return "incurred_date is required"

    return None


# Backend mandatory fields for the standalone Invoices import per
# internal/modules/import/infrastructure/processors/invoice_import_processor.go
# ValidateRecord: legacy_invoice_id, one of lease_id/renter_code, issue_date,
# currency, and total_amount OR line_items.
def _validate_invoice_row(row):
    """Return a reason string if the row would be rejected by the backend
    invoice processor, or None if it would pass."""
    def _blank(v):
        return v is None or str(v).strip() == ""

    if _blank(row.get("legacy_invoice_id")):
        return "legacy_invoice_id is required"
    # The billed party is resolvable by an explicit lease_id / renter_code OR by legacy ids the
    # importer resolves server-side (no export/bundle): a direct legacy_lease_id / legacy_lease_number,
    # or legacy_renter_id + legacy_unit_id for triangulation. See internal-legacy-id-resolution.md.
    has_legacy_ref = (
        not _blank(row.get("legacy_lease_id"))
        or not _blank(row.get("legacy_lease_number"))
        or (not _blank(row.get("legacy_renter_id")) and not _blank(row.get("legacy_unit_id")))
    )
    if _blank(row.get("lease_id")) and _blank(row.get("renter_code")) and not has_legacy_ref:
        return "one of lease_id / renter_code / legacy ids is required"
    if _blank(row.get("issue_date")):
        return "issue_date is required"
    if _blank(row.get("currency")):
        return "currency is required"
    if _blank(row.get("total_amount")) and _blank(row.get("line_items")):
        return "one of total_amount / line_items is required"
    if not _blank(row.get("total_amount")):
        try:
            if float(str(row.get("total_amount")).strip()) <= 0:
                return "total_amount must be positive"
        except (ValueError, TypeError):
            return "total_amount must be a valid decimal number"
    return None


# Validator registry — add new import types here as we add support.
_VALIDATORS_BY_TYPE = {
    "renter_payments":     _validate_renter_payment_row,
    "owner_disbursements": _validate_owner_disbursement_row,
    "expenses":            _validate_expense_row,
    "invoices":            _validate_invoice_row,
}


def resolve_lease(payment_row, bundle):
    """Resolve a legacy payment row to a MAAGI lease.

    *payment_row* is a dict carrying any of:
        legacy_lease_id, legacy_lease_number,
        legacy_renter_id, legacy_property_id, legacy_unit_id,
        payment_date  (YYYY-MM-DD; required for triangulation)

    *bundle* is the dict returned by load_bundle().

    Returns (outcome, lease_row_or_candidates, reason):
      - outcome == RESOLVED    -> lease_row is the matching bundle row, reason=""
      - outcome == UNRESOLVED  -> lease_row is None, reason is a short string
      - outcome == AMBIGUOUS   -> lease_row is a list of candidate bundle rows,
                                  reason="multiple leases match"
    """
    def _v(key):
        v = payment_row.get(key, "")
        return v.strip() if isinstance(v, str) else ""

    legacy_lease_id = _v("legacy_lease_id")
    legacy_lease_number = _v("legacy_lease_number")
    legacy_renter_id = _v("legacy_renter_id")
    legacy_property_id = _v("legacy_property_id")
    legacy_unit_id = _v("legacy_unit_id")
    legacy_owner_id = _v("legacy_owner_id")
    payment_date_str = _v("payment_date")
    payment_dt = _parse_bundle_date(payment_date_str)

    def _filter_by_date(candidates):
        """Drop leases whose start/end date excludes the payment date."""
        if payment_dt is None:
            return candidates
        out = []
        for lease in candidates:
            start_dt = _parse_bundle_date(lease.get("start_date", ""))
            end_dt = _parse_bundle_date(lease.get("end_date", ""))
            if start_dt is not None and payment_dt < start_dt:
                continue
            if end_dt is not None and payment_dt > end_dt:
                continue
            out.append(lease)
        return out

    def _filter_by_owner(candidates):
        """Tiebreaker: keep only leases whose legacy_owner_id matches."""
        if not legacy_owner_id or len(candidates) <= 1:
            return candidates
        owner_filtered = [
            lease for lease in candidates
            if lease.get("legacy_owner_id", "") == legacy_owner_id
        ]
        return owner_filtered if owner_filtered else candidates

    # Strategy 1: direct lookup by legacy_lease_id.
    if legacy_lease_id:
        match = bundle["leases_by_legacy_lease_id"].get(legacy_lease_id)
        if match is not None:
            return RESOLVED, match, ""

    # Strategy 2: direct lookup by legacy_lease_number.
    if legacy_lease_number:
        match = bundle["leases_by_legacy_lease_number"].get(legacy_lease_number)
        if match is not None:
            return RESOLVED, match, ""

    # Renter is mandatory for any triangulation strategy below.
    if not legacy_renter_id:
        return UNRESOLVED, None, "missing legacy_renter_id"
    if legacy_renter_id not in bundle["renters_by_legacy_renter_id"]:
        return UNRESOLVED, None, "renter not found"

    # Strategy 0 — direct (renter, unit) lookup.
    # Most precise post-backend-fix where every lease has legacy_unit_id.
    # Avoids the property step entirely; pinpoints the unit of the payment.
    if legacy_unit_id:
        candidates = list(
            bundle["leases_by_renter_unit"].get(
                (legacy_renter_id, legacy_unit_id), []
            )
        )
        if candidates:
            candidates = _filter_by_date(candidates) or candidates
            candidates = _filter_by_owner(candidates)
            if len(candidates) == 1:
                return RESOLVED, candidates[0], ""
            if len(candidates) > 1:
                return AMBIGUOUS, candidates, "multiple leases match unit"

    # Strategy 3: legacy property-based triangulation (fallback).
    if not legacy_property_id:
        return UNRESOLVED, None, "missing legacy_property_id"
    if legacy_property_id not in bundle["properties_by_legacy_property_id"]:
        return UNRESOLVED, None, "property not found"

    candidates = list(
        bundle["leases_by_renter_property"].get(
            (legacy_renter_id, legacy_property_id), []
        )
    )
    if not candidates:
        return UNRESOLVED, None, "no lease for renter+property"

    candidates = _filter_by_date(candidates)
    if not candidates:
        return UNRESOLVED, None, "no active lease on date"

    # Optional unit-level disambiguation (Decisions §9).
    if legacy_unit_id and len(candidates) > 1:
        unit_filtered = [
            lease for lease in candidates
            if lease.get("legacy_unit_id", "") == legacy_unit_id
        ]
        if unit_filtered:
            candidates = unit_filtered

    candidates = _filter_by_owner(candidates)

    if len(candidates) == 1:
        return RESOLVED, candidates[0], ""
    return AMBIGUOUS, candidates, "multiple leases match"


# ---------------------------------------------------------------------------
# Output headers per import type
# ---------------------------------------------------------------------------

HEADERS = {
    "renter_payments": [
        "lease_id", "renter_code", "property_id", "unit_id",
        "amount_due", "amount_paid", "due_date", "paid_date",
        "status", "payment_method", "transaction_reference",
        "late_fee_amount", "notes", "attachment_files",
        "currency", "skip_ledger", "opening_balance",
        # Phase 4b period-matcher columns. Backend accepts these as optional;
        # blank values fall through to the §9.1 heuristic classifier.
        "payment_kind", "line_items", "coverage_periods", "bundle_id",
        # Inline legacy-invoice columns. When legacy_invoice_id is populated the
        # renter-payment import upserts the matching legacy invoice (avis
        # d'échéance / appel de loyer) and correlates this payment against it.
        # All blank => payment-only row (no invoice created). See the invoice
        # import processor template + docs/proposals/agency/bulk-import/
        # legacy-migration/renter-payments-import.md §1.1.
        "legacy_invoice_id", "invoice_total", "invoice_line_items",
        "invoice_issue_date", "invoice_due_date",
        "invoice_period_start", "invoice_period_end", "invoice_billing_role",
        # Legacy correlation ids — carried through so the importer can resolve the
        # lease server-side (no export/bundle): legacy_lease_id / legacy_lease_number
        # for customers whose leases carry a direct id, and legacy_renter_id +
        # legacy_unit_id for the KCRA triangulation path (empty legacy_lease_id).
        # legacy_payment_id keys per-payment idempotency. Resolution authority only
        # applies when lease_id is blank (additive during transition). See
        # internal-legacy-id-resolution.md.
        "legacy_lease_id", "legacy_lease_number",
        "legacy_renter_id", "legacy_unit_id", "legacy_owner_id", "legacy_payment_id",
    ],
    "owner_disbursements": [
        "owner_code", "owner_email", "property_id",
        "amount", "commission_rate", "net_amount",
        "disbursement_date", "period_start", "period_end",
        "payment_method", "transaction_reference",
        "status", "notes",
        "currency", "skip_ledger", "opening_balance",
        # Legacy correlation id (the source `idpro`) — so the importer resolves the
        # owner AND its representative property server-side (no export/bundle), since
        # a disbursement is owner-level and carries no property in the source.
        # See internal-legacy-id-resolution.md.
        "legacy_owner_id", "legacy_property_id",
    ],
    "expenses": [
        "category", "description", "reference",
        "amount", "tax_amount",
        "bearer_type", "bearer_identifier", "property_reference",
        "vendor_name", "incurred_date", "due_date",
        "status", "notes", "currency",
        # Statement-line attributes (purpose, who funded it, how and to whom it was
        # paid). Blank = defaults from bearer_type. vendor_name never creates a vendor.
        "purpose", "funded_by", "channel", "channel_detail", "payment_reference",
        "recipient_type",
        # Legacy correlation ids — passed through so the importer can resolve them server-side
        # (no export/bundle). Emitted when the config maps them; blank otherwise.
        "legacy_owner_id", "legacy_property_id",
    ],
    # Standalone Invoices import (EntityTypeInvoices) — one legacy invoice
    # (avis d'échéance / appel de loyer) per row, run BEFORE payments so the
    # payment importer can settle them. Matches the InvoiceImportProcessor
    # template. total_amount OR line_items must be present (line_items wins).
    "invoices": [
        "legacy_invoice_id", "lease_id", "renter_code", "billing_role",
        "issue_date", "due_date", "period_start", "period_end",
        "currency", "total_amount", "line_items", "prior_balance", "notes",
        # Legacy correlation ids — so the importer resolves the billed lease
        # server-side (no export/bundle) when lease_id is blank: legacy_lease_id /
        # legacy_lease_number for a direct link, legacy_renter_id + legacy_unit_id
        # for the KCRA triangulation path. See internal-legacy-id-resolution.md.
        "legacy_lease_id", "legacy_lease_number",
        "legacy_renter_id", "legacy_unit_id",
    ],
    # Renter opening balances (EntityTypeRenterOpeningBalances) — one row per
    # renter-unit's pre-window net balance. Positive → opening-balance arrears
    # invoice; negative → on-ledger renter credit; 0 → skipped by the backend.
    # Resolved via the lease bundle (renter+unit+date), so property_id/unit_id are
    # populated on output too. Run AFTER invoices and BEFORE renter payments.
    "renter_opening_balances": [
        "lease_id", "renter_code", "property_id", "unit_id",
        "balance", "currency", "as_of_date",
        # legacy_lease_id / legacy_lease_number for a direct link; legacy_renter_id +
        # legacy_unit_id for the KCRA triangulation (server-side resolution, no bundle).
        "legacy_lease_id", "legacy_lease_number",
        "legacy_renter_id", "legacy_unit_id", "legacy_owner_id", "notes",
    ],
    # owner_opening_balances — A2 "solde proprietaires": one row per owner seeding the
    # pre-window owner-account balance. balance = -solde (sign inverted): negative →
    # owner-account credit (agency owes owner); positive → debit (owner owes agency);
    # 0 → skipped. Resolved server-side via legacy_owner_id (idpro). Run AFTER disbursements.
    "owner_opening_balances": [
        "owner_code", "owner_email", "legacy_owner_id",
        "balance", "currency", "as_of_date", "notes",
    ],
}


# ---------------------------------------------------------------------------
# Report generation
# ---------------------------------------------------------------------------

def generate_report(source_file, total_rows, output_rows, warnings,
                    balances, import_type, transformed):
    """Build a validation-report dict."""
    skipped_reasons = defaultdict(int)
    for w in warnings:
        if "before cutoff" in w:
            skipped_reasons["before_cutoff"] += 1
        elif "unmapped_" in w:
            # Extract entity type
            for part in w.split():
                if part.startswith("unmapped_"):
                    skipped_reasons[part.rstrip(":")] += 1
                    break
        elif "invalid" in w.lower():
            skipped_reasons["invalid_date"] += 1

    # Opening-balance summary keyed by MAAGI identifier
    balance_summary = {}
    for lid, amount in balances.items():
        balance_summary[lid] = amount

    # Totals
    totals = {}
    if import_type == "renter_payments":
        total_due = 0
        total_paid = 0
        for row in transformed:
            try:
                total_due += float(row.get("amount_due", 0) or 0)
            except (ValueError, TypeError):
                pass
            try:
                total_paid += float(row.get("amount_paid", 0) or 0)
            except (ValueError, TypeError):
                pass
        totals["total_due"] = total_due
        totals["total_paid"] = total_paid
        totals["total_opening_balance"] = sum(balances.values())
    elif import_type == "owner_disbursements":
        total_gross = 0
        total_net = 0
        for row in transformed:
            try:
                total_gross += float(row.get("amount", 0) or 0)
            except (ValueError, TypeError):
                pass
            try:
                total_net += float(row.get("net_amount", 0) or 0)
            except (ValueError, TypeError):
                pass
        totals["total_gross"] = total_gross
        totals["total_net"] = total_net
        totals["total_opening_balance"] = sum(balances.values())
    elif import_type == "expenses":
        total_amount = 0
        total_tax = 0
        for row in transformed:
            try:
                total_amount += float(row.get("amount", 0) or 0)
            except (ValueError, TypeError):
                pass
            try:
                total_tax += float(row.get("tax_amount", 0) or 0)
            except (ValueError, TypeError):
                pass
        totals["total_amount"] = total_amount
        totals["total_tax"] = total_tax
    elif import_type == "invoices":
        total_invoiced = 0
        for row in transformed:
            try:
                total_invoiced += float(row.get("total_amount", 0) or 0)
            except (ValueError, TypeError):
                pass
        totals["total_invoiced"] = total_invoiced

    # Overpayment warnings
    if import_type == "renter_payments":
        for i, row in enumerate(transformed):
            try:
                due = float(row.get("amount_due", 0) or 0)
                paid = float(row.get("amount_paid", 0) or 0)
                if paid > due > 0:
                    warnings.append(
                        "Output row %d: amount_paid (%s) > amount_due (%s) -- overpayment"
                        % (i + 1, row.get("amount_paid", ""), row.get("amount_due", ""))
                    )
            except (ValueError, TypeError):
                pass

    return {
        "source_file": source_file,
        "total_rows": total_rows,
        "output_rows": output_rows,
        "skipped_rows": total_rows - output_rows,
        "skipped_reason": dict(skipped_reasons),
        "opening_balances": balance_summary,
        "warnings": warnings,
        "totals": totals,
    }


# ---------------------------------------------------------------------------
# CSV I/O
# ---------------------------------------------------------------------------

# A line break typed inside a cell: spreadsheets export it as a lone carriage
# return, which CSV readers take for the end of the row.
STRAY_CR = re.compile(r"\r(?!\n)")


def read_text(path, encoding="utf-8-sig"):
    """The text of a CSV export, without the line breaks typed inside its cells
    (lone carriage returns in a file whose rows end with CR LF). Read as is, a row
    holding one is split in two: its end lands on a row of its own."""
    with open(path, encoding=encoding, newline="") as f:
        text = f.read()
    return STRAY_CR.sub("", text) if "\r\n" in text else text


def stray_line_breaks(path, encoding="utf-8-sig"):
    """The rows (1-based, as the spreadsheet counts them) holding a line break typed
    inside a cell, which read_text removes."""
    with open(path, encoding=encoding, newline="") as f:
        text = f.read()
    if "\r\n" not in text:
        return []
    return [i for i, line in enumerate(text.split("\r\n"), start=1) if "\r" in line]


def read_csv(path, encoding="utf-8", delimiter=",", skip_rows=0, dialect=None,
             expected_columns=None):
    """Read a CSV file and return (list of OrderedDict rows, fieldnames).

    Handles BOM in UTF-8 files.

    HEADER DETECTION — two cooperating mechanisms:

    1. Comment preamble (PREFERRED): any leading row whose first cell (stripped)
       begins with '#' is a comment/annotation line and is dropped. The first
       non-comment row is the header. Mark every annotation/label row in the
       source with '#' and the header is found regardless of how many annotation
       rows precede it — NO per-file --skip-rows tuning needed (use 0). This is
       the de-facto CSV comment convention (pandas comment='#', csvkit, …).

    2. *skip_rows* (LEGACY fallback): discards N leading LOGICAL rows before the
       '#' scan — kept for source files not yet marked with '#'. Default 0.

    Both are applied in order: drop N rows, then drop leading '#' comment rows,
    then the first remaining row is the header.

    3. *expected_columns* (the mapping's source columns): when the first remaining
       row names none of them, the header is the first of the next rows that names
       at least half of them — for exports with unmarked blank or total rows above
       the header (e.g. an A2 owner-balance sheet). Without a match nothing changes.

    Robustness: all LOGICAL rows are read with ONE csv.reader first (a multi-line
    quoted cell counts as one row), then sliced — avoiding the two-reader
    buffering ambiguity that previously made the effective skip file-dependent.
    The surviving rows are re-parsed via DictReader so the dict semantics
    (restval for short rows, extras, duplicate headers) are unchanged.

    *dialect* is the registered csv.Dialect name (e.g. 'excel-fr'). When set,
    its delimiter wins over the *delimiter* argument.
    """
    if encoding.lower().replace("-", "") == "utf8":
        encoding = "utf-8-sig"  # handles BOM transparently

    reader_kwargs = {}
    if dialect:
        reader_kwargs["dialect"] = dialect
    else:
        reader_kwargs["delimiter"] = delimiter

    rows = list(csv.reader(io.StringIO(read_text(path, encoding)), **reader_kwargs))

    # 1. legacy skip_rows (count-based), then 2. drop leading '#' comment rows.
    rows = rows[max(0, int(skip_rows or 0)):]
    while rows and rows[0] and str(rows[0][0]).lstrip().startswith("#"):
        rows = rows[1:]
    if expected_columns:
        rows = _skip_to_header(rows, expected_columns)
    if not rows:
        return [], []

    # Re-serialise the surviving rows and parse with DictReader so the returned
    # dict shape is identical to the previous implementation.
    buf = io.StringIO()
    csv.writer(buf, **reader_kwargs).writerows(rows)
    buf.seek(0)
    reader = csv.DictReader(buf, **reader_kwargs)
    return list(reader), reader.fieldnames


HEADER_SEARCH_ROWS = 20


def _skip_to_header(rows, expected_columns):
    """Drop leading rows until the one that names the expected columns (see read_csv)."""
    expected = {str(c).strip() for c in expected_columns if str(c).strip()}
    if not expected or not rows:
        return rows
    names = lambda row: {str(c).strip() for c in row}
    if names(rows[0]) & expected:
        return rows
    need = max(1, (len(expected) + 1) // 2)
    for i, row in enumerate(rows[1:HEADER_SEARCH_ROWS], start=1):
        if len(names(row) & expected) >= need:
            print("Header found on row %d: skipped %d leading row(s) above it" % (i + 1, i))
            return rows[i:]
    return rows


def write_csv(rows, headers, path):
    """Write MAAGI-format CSV."""
    with open(path, "w", encoding="utf-8", newline="") as f:
        writer = csv.DictWriter(f, fieldnames=headers, extrasaction="ignore")
        writer.writeheader()
        for row in rows:
            writer.writerow(row)


# ---------------------------------------------------------------------------
# ZIP packaging
# ---------------------------------------------------------------------------

def package_zip(csv_path, report_path, output_zip, attachments_dir=None):
    """Create a ZIP containing the output CSV, report, and optional attachments."""
    with zipfile.ZipFile(output_zip, "w", zipfile.ZIP_DEFLATED) as zf:
        zf.write(csv_path, os.path.basename(csv_path))
        zf.write(report_path, os.path.basename(report_path))
        if attachments_dir and os.path.isdir(attachments_dir):
            for root, _dirs, files in os.walk(attachments_dir):
                for fname in files:
                    fpath = os.path.join(root, fname)
                    arcname = os.path.join("attachments",
                                           os.path.relpath(fpath, attachments_dir))
                    zf.write(fpath, arcname)


# ---------------------------------------------------------------------------
# Main pipeline
# ---------------------------------------------------------------------------

def run_transform(config, legacy_rows, import_type, source_file="input.csv"):
    """Execute the full transform pipeline.

    Returns (output_rows, rejected_rows, report_dict).

    `rejected_rows` is the list of (legacy + diagnostic) dicts that the
    backend would have rejected at import time — typically missing-mandatory-
    field cases. They're routed to a separate file so operators can fix the
    source data instead of discovering the problem at import time. See the
    *_VALIDATORS_BY_TYPE registry for the per-type rules.
    """
    type_config = config.get(import_type, {})
    column_config = type_config.get("columns", {})
    defaults = type_config.get("defaults", {})
    entity_map = config.get("entity_map", {})
    value_maps = config.get("value_maps", {})
    cutoff_date = config.get("customer", {}).get("cutoff_date")
    ob_config = type_config.get("opening_balance", {})
    ob_enabled = ob_config.get("enabled", False)
    ob_source = ob_config.get("source", "calculated")
    # D4 commission derivation (currently only meaningful for owner_disbursements).
    # Absent from config → behaviour unchanged.
    commission_derivation = type_config.get("commission_derivation")
    # Phase 4b — line_items composition (Appendix F.4 hard-reject path).
    # Absent from config → behaviour unchanged.
    line_items_assembly = type_config.get("line_items_assembly")
    # Invoice arrears decomposition (standalone Invoices) — absent → no-op.
    invoice_decomposition = type_config.get("invoice_decomposition")

    total_rows = len(legacy_rows)

    if ob_enabled and ob_source == "calculated" and cutoff_date and import_type != "expenses":
        balances, post_rows, warnings = calculate_opening_balances(
            legacy_rows, column_config, entity_map, value_maps,
            defaults, cutoff_date, import_type,
            commission_derivation=commission_derivation,
            line_items_assembly=line_items_assembly,
        )
        transformed = apply_opening_balances(
            post_rows, balances, column_config, import_type, entity_map,
        )
    elif ob_enabled and ob_source == "manual":
        # Manual balances are expected in ob_config["balances"] dict
        manual = ob_config.get("balances", {})
        transformed = []
        warnings = []
        pairs = []
        for idx, row in enumerate(legacy_rows):
            out, err = transform_row(
                row, column_config, entity_map, value_maps, defaults,
                commission_derivation=commission_derivation,
                line_items_assembly=line_items_assembly,
                invoice_decomposition=invoice_decomposition,
                warnings=warnings, row_label="Row %d" % (idx + 1),
            )
            if err:
                warnings.append("Row %d: %s -- skipped" % (idx + 1, err))
            else:
                pairs.append((row, out))
        balances = {k: v for k, v in manual.items()}
        transformed = apply_opening_balances(
            pairs, {}, column_config, import_type, entity_map,
            manual_balances=manual,
        )
    else:
        balances = {}
        transformed = []
        warnings = []
        for idx, row in enumerate(legacy_rows):
            out, err = transform_row(
                row, column_config, entity_map, value_maps, defaults,
                commission_derivation=commission_derivation,
                line_items_assembly=line_items_assembly,
                invoice_decomposition=invoice_decomposition,
                warnings=warnings, row_label="Row %d" % (idx + 1),
            )
            if err:
                warnings.append("Row %d: %s -- skipped" % (idx + 1, err))
            else:
                transformed.append(out)

    # Opening-balance seed (Alt A arrears): one obligation per lease = the
    # earliest appel's pre-window carried arrears, so ArrearsForLeaseBefore (and
    # the avis "Impayés" line) reconcile to the legacy total_due. No-op unless
    # invoice_decomposition.emit_opening_balance is set (invoices only).
    transformed.extend(_emit_opening_balance_rows(transformed, invoice_decomposition))

    # Apply mandatory-field validation; route invalid rows to rejected. The
    # legacy pipeline doesn't carry the original raw row through; we use the
    # transformed dict in the diagnostic so the operator can see exactly what
    # the backend would have refused.
    transformed, rejected = _split_by_validation(
        transformed, legacy_rows, import_type,
    )

    report = generate_report(
        source_file, total_rows, len(transformed), warnings,
        balances, import_type, transformed,
    )
    report["rejected_rows"] = len(rejected)
    if rejected:
        rejection_counts = defaultdict(int)
        for r in rejected:
            rejection_counts[r.get("_reason", "unknown")] += 1
        report.setdefault("reason_counts", {})
        for reason, count in rejection_counts.items():
            report["reason_counts"][reason] = report["reason_counts"].get(reason, 0) + count

    return transformed, rejected, report


def _split_by_validation(transformed_rows, legacy_rows, import_type):
    """Walk the transformed output and pull rows that fail mandatory-field
    validation into a separate `rejected` list with diagnostics. Returns
    (kept, rejected). When no validator is registered for the import_type,
    everything is kept (backwards-compatible for types we haven't covered yet).

    `legacy_rows` is positionally aligned with `transformed_rows` only when
    no row was skipped during the transform-row stage. In the OB pipelines
    rows can be filtered out, so we don't trust positional alignment — the
    rejected diagnostic carries the transformed view (post-mapping) which is
    what the operator needs to fix the source for.
    """
    validator = _VALIDATORS_BY_TYPE.get(import_type)
    if validator is None:
        return transformed_rows, []

    kept = []
    rejected = []
    for idx, row in enumerate(transformed_rows):
        reason = validator(row)
        if reason is None:
            kept.append(row)
        else:
            view = dict(row)
            view["_reason"] = reason
            view["_row_index"] = idx + 1
            rejected.append(view)
    return kept, rejected


# ---------------------------------------------------------------------------
# Bundle-driven pipeline (Phase C)
#
# Used when --bundle is provided. For each input payment row:
#   - resolve to a bundle lease via the three-strategy resolver
#   - emit RESOLVED rows to renter-payments.csv with the matched lease_number
#   - emit UNRESOLVED rows + reason to unresolved-payments.csv
#   - emit AMBIGUOUS rows + candidate lease_numbers to ambiguous-payments.csv
#
# Column-mapping config still drives non-lease fields (amount, date, status,
# payment_method, etc.) -- the bundle only replaces lease/renter/property
# resolution.
# ---------------------------------------------------------------------------

def _bundle_resolver_input(legacy_row, column_config):
    """Project a raw legacy CSV row onto the canonical resolver-input shape.

    The mapping config tells us which legacy column carries each canonical
    legacy_*_id and which carries the payment date. We pull those out and
    hand a clean dict to resolve_lease().
    """
    proj = {}
    canonical_keys = (
        "legacy_lease_id", "legacy_lease_number",
        "legacy_renter_id", "legacy_property_id", "legacy_unit_id",
        "legacy_owner_id",
    )

    payment_date_col = None
    payment_date_fmt = "YYYY-MM-DD"

    for legacy_col, mapping in _iter_column_mappings(column_config):
        target = mapping.get("target", "")
        if target in canonical_keys:
            val = (legacy_row.get(legacy_col, "") or "").strip()
            # Don't let a second column mapping the same canonical key with a
            # blank value clobber a non-blank one (e.g. id_proprietaire + idpro
            # both → legacy_owner_id; a row carries only one). Mirrors
            # transform_row, which skips empty source values.
            if val or target not in proj:
                proj[target] = val
        # Anchor the date used for lease-window filtering on whichever column
        # maps to due_date, then paid_date, then issue_date. due_date takes
        # priority (every renter-payment row has one); issue_date is the
        # fallback for the standalone invoices type, whose rows carry an
        # issue/appel date but may have no paid_date.
        if target == "due_date":
            payment_date_col = legacy_col
            payment_date_fmt = mapping.get("date_format", "YYYY-MM-DD")
        elif target == "paid_date" and not payment_date_col:
            payment_date_col = legacy_col
            payment_date_fmt = mapping.get("date_format", "YYYY-MM-DD")
        elif target == "issue_date" and not payment_date_col:
            payment_date_col = legacy_col
            payment_date_fmt = mapping.get("date_format", "YYYY-MM-DD")

    if payment_date_col:
        raw = (legacy_row.get(payment_date_col, "") or "").strip()
        proj["payment_date"] = parse_date(raw, payment_date_fmt) if raw else ""
    else:
        proj["payment_date"] = ""

    return proj


def _transform_payment_fields(legacy_row, column_config, value_maps, defaults,
                              commission_derivation=None, warnings=None,
                              row_label=None, line_items_assembly=None,
                              invoice_decomposition=None):
    """Translate non-lookup fields (amount, date, status, method, ...).

    Mirrors transform_row() but skips entity lookups (the bundle resolver
    handles those). Used by the bundle-driven pipeline. Supports the same
    array-of-mappings shape as transform_row so one source column can drive
    multiple output targets via `derive` (e.g. period_start + period_end).

    `commission_derivation` works the same as in transform_row: when supplied,
    the D4 balance equation overwrites column-loop commission values.

    `line_items_assembly` works the same as in transform_row: when supplied
    and the row's payment_kind matches the trigger, composes the line_items
    JSON column from N source columns.
    """
    output = dict(defaults)
    for legacy_col, cfg in column_config.items():
        if legacy_col.startswith("_"):
            continue  # inline comment slot
        raw = legacy_row.get(legacy_col, "")
        value = raw.strip() if raw else ""
        if not value:
            continue

        for mapping in _iter_mappings(cfg):
            if "lookup" in mapping:
                continue  # bundle resolver owns lease/renter/property/unit
            _apply_column_mapping(value, mapping, value_maps, output, legacy_row)

    # --- D4 commission derivation (post-processing) ---
    _apply_commission_derivation(
        legacy_row, output, commission_derivation,
        warnings=warnings, row_label=row_label,
    )

    # --- Owner-disbursement date safety net (post-processing) ---
    # Same as transform_row: recover a non-date datepai (e.g. an amount typed
    # into the date cell) to the statement period_start. This bundle-driven path
    # is the one owner_disbursements actually uses (--owner-bundle), so the
    # fallback must live here too.
    if commission_derivation:
        _apply_disbursement_date_fallback(output, warnings=warnings, row_label=row_label)

    # --- Line-items composition (post-processing) ---
    _assemble_line_items(legacy_row, output, line_items_assembly)

    # --- Invoice arrears decomposition (post-processing) ---
    # Same as transform_row: splits the legacy running balance into a
    # current-period charge + prior_balance. Absent from config → no-op.
    _apply_invoice_decomposition(legacy_row, output, invoice_decomposition)

    # Same as transform_row: an empty issue date takes the due date.
    _apply_invoice_issue_date_fallback(output, warnings=warnings, row_label=row_label)

    return output


def run_transform_with_bundle(config, legacy_rows, bundle, import_type,
                              source_file="input.csv"):
    """Bundle-driven pipeline.

    Returns:
        resolved_rows: list of MAAGI-format dicts ready for renter-payments.csv
        unresolved_rows: list of dicts (legacy fields + _reason)
        ambiguous_rows: list of dicts (legacy fields + _candidate_lease_numbers)
        report: validation summary dict
    """
    type_config = config.get(import_type, {})
    column_config = type_config.get("columns", {})
    defaults = type_config.get("defaults", {})
    value_maps = config.get("value_maps", {})
    commission_derivation = type_config.get("commission_derivation")
    line_items_assembly = type_config.get("line_items_assembly")
    invoice_decomposition = type_config.get("invoice_decomposition")

    resolved_rows = []
    unresolved_rows = []
    ambiguous_rows = []
    rejected_rows = []
    warnings = []
    counts = {RESOLVED: 0, UNRESOLVED: 0, AMBIGUOUS: 0, REJECTED: 0}
    reason_counts = defaultdict(int)

    for idx, raw in enumerate(legacy_rows):
        resolver_input = _bundle_resolver_input(raw, column_config)
        outcome, payload, reason = resolve_lease(resolver_input, bundle)

        base_fields = _transform_payment_fields(
            raw, column_config, value_maps, defaults,
            commission_derivation=commission_derivation,
            line_items_assembly=line_items_assembly,
            invoice_decomposition=invoice_decomposition,
            warnings=warnings, row_label="Row %d" % (idx + 1),
        )

        if outcome == RESOLVED:
            lease_row = payload
            base_fields["lease_id"] = lease_row.get("lease_number", "")
            if lease_row.get("renter_code"):
                base_fields["renter_code"] = lease_row["renter_code"]
            if lease_row.get("property_code"):
                base_fields["property_id"] = lease_row["property_code"]
            if lease_row.get("unit_number"):
                base_fields["unit_id"] = lease_row["unit_number"]

            # Validate against backend mandatory-field rules BEFORE writing.
            # A row that would be rejected at import time has no business
            # being in the output CSV (the operator would import it, see N
            # validation errors, and have to manually figure out which rows
            # to drop). Route to rejected-{type}.csv with the reason so the
            # gap is visible without a round-trip through the API.
            validator = _VALIDATORS_BY_TYPE.get(import_type)
            if validator is not None:
                rejection_reason = validator(base_fields)
                if rejection_reason:
                    rejected_view = dict(raw)
                    rejected_view["_reason"] = rejection_reason
                    rejected_view["_row_index"] = idx + 1
                    rejected_view["_resolved_lease_id"] = base_fields.get("lease_id", "")
                    rejected_rows.append(rejected_view)
                    counts[REJECTED] += 1
                    reason_counts[rejection_reason] += 1
                    continue

            resolved_rows.append(base_fields)
            counts[RESOLVED] += 1
        elif outcome == AMBIGUOUS:
            candidate_numbers = ",".join(
                c.get("lease_number", "") for c in payload
            )
            unresolved_view = dict(raw)
            unresolved_view["_reason"] = reason
            unresolved_view["_candidate_lease_numbers"] = candidate_numbers
            unresolved_view["_row_index"] = idx + 1
            ambiguous_rows.append(unresolved_view)
            counts[AMBIGUOUS] += 1
            reason_counts[reason] += 1
        else:
            unresolved_view = dict(raw)
            unresolved_view["_reason"] = reason
            unresolved_view["_row_index"] = idx + 1
            unresolved_rows.append(unresolved_view)
            counts[UNRESOLVED] += 1
            reason_counts[reason] += 1

    # Opening-balance seed (Alt A arrears): one obligation per lease = the
    # earliest appel's pre-window carried arrears. Built from the RESOLVED rows so
    # the seed inherits their lease_id/renter_code (valid by construction). No-op
    # unless invoice_decomposition.emit_opening_balance is set (invoices only).
    ob_rows = _emit_opening_balance_rows(resolved_rows, invoice_decomposition)
    resolved_rows.extend(ob_rows)
    counts[RESOLVED] += len(ob_rows)

    report = {
        "source_file": source_file,
        "total_rows": len(legacy_rows),
        "resolved_rows": counts[RESOLVED],
        "unresolved_rows": counts[UNRESOLVED],
        "ambiguous_rows": counts[AMBIGUOUS],
        "rejected_rows": counts[REJECTED],
        "reason_counts": dict(reason_counts),
        "bundle_lease_count": len(bundle.get("all_leases", [])),
        "warnings": warnings,
    }
    return resolved_rows, unresolved_rows, ambiguous_rows, rejected_rows, report


# ---------------------------------------------------------------------------
# Owner-bundle pipeline (for owner_disbursements + expenses)
#
# The owner-bundle is the MAAGI properties export CSV (Phase 1 added
# `legacy_owner_id` and `legacy_property_id` columns to it). This pipeline
# auto-resolves the legacy owner_id/property_ref carried by the source row
# to the MAAGI owner_code/property_code expected by the import processor.
#
# Soft transition (mirrors backend Phases 2 + 3):
#   - When resolution succeeds: write owner_code (preferred, stable).
#   - When resolution fails: fall back to whatever the legacy row carried
#     (often an email). The row is routed to unresolved-{type}.csv so the
#     operator can fix it manually, but the import would still work via
#     the email-fallback path on the backend.
# ---------------------------------------------------------------------------


def _empty_owner_bundle():
    """Return an empty owner-bundle dict in the canonical shape."""
    return {
        # legacy_owner_id -> {owner_code, owner_name, owner_id, ...}
        "owners_by_legacy_id": {},
        # legacy_property_id -> {property_code, property_id, owner_id, ...}
        "properties_by_legacy_id": {},
        # property_id (UUID) -> {property_code, owner_id, ...}
        "properties_by_uuid": {},
        # owner_id (UUID) -> {owner_code, owner_name, legacy_owner_id, ...}
        "owners_by_uuid": {},
        "all_properties": [],
    }


def load_owner_bundle(bundle_path, encoding="utf-8"):
    """Load the property-export bundle CSV into lookup dicts.

    Expected columns (from Phase 1 backend export):
        property_id, property_code, owner_id, owner_code, owner_name,
        legacy_property_id, legacy_owner_id, ... (other property fields ignored)

    One owner appears on multiple property rows; the first non-empty
    occurrence wins for owner_* lookups.
    """
    if encoding.lower().replace("-", "") == "utf8":
        encoding = "utf-8-sig"  # tolerate BOM

    bundle = _empty_owner_bundle()

    with open(bundle_path, encoding=encoding, newline="") as f:
        reader = csv.DictReader(f)
        for row in reader:
            norm = {
                k: (v.strip() if isinstance(v, str) else "")
                for k, v in row.items()
            }
            bundle["all_properties"].append(norm)

            owner_id = norm.get("owner_id", "")
            owner_code = norm.get("owner_code", "")
            property_id = norm.get("property_id", "")
            property_code = norm.get("property_code", "")
            legacy_owner_id = norm.get("legacy_owner_id", "")
            legacy_property_id = norm.get("legacy_property_id", "")

            if legacy_owner_id and owner_code:
                bundle["owners_by_legacy_id"].setdefault(legacy_owner_id, norm)
            if owner_id and owner_code:
                bundle["owners_by_uuid"].setdefault(owner_id, norm)
            if legacy_property_id:
                bundle["properties_by_legacy_id"].setdefault(legacy_property_id, norm)
            if property_id:
                bundle["properties_by_uuid"].setdefault(property_id, norm)

    return bundle


def load_owners_bundle_into(bundle, owners_path, encoding="utf-8"):
    """Merge an owners-export CSV into an existing owner-bundle dict.

    The owners-export endpoint (GET /api/v1/owners/export) is the AUTHORITATIVE
    source for `legacy_owner_id → owner_code` resolution. Without it the script
    falls back to scraping owners from the property bundle, which silently
    drops owners whose properties are all in a non-managed status (terminated,
    sold, inactive) — those owners would otherwise vanish from `owners_by_legacy_id`
    and any disbursement targeting them would land in unresolved.

    Expected columns: id, owner_code, owner_name, email, phone, owner_type,
    legacy_owner_id. Extra columns are tolerated and ignored.

    Mutates the bundle in place. Entries from the owners CSV WIN over any
    entry the property bundle may have already populated.
    """
    if encoding.lower().replace("-", "") == "utf8":
        encoding = "utf-8-sig"
    with open(owners_path, encoding=encoding, newline="") as f:
        reader = csv.DictReader(f)
        for row in reader:
            norm = {
                k: (v.strip() if isinstance(v, str) else "")
                for k, v in row.items()
            }
            owner_id = norm.get("id", "")
            owner_code = norm.get("owner_code", "")
            legacy_owner_id = norm.get("legacy_owner_id", "")
            # Mirror the property-bundle shape so resolve_owner_legacy can
            # consume the same dict — `owner_name` is canonical there.
            if legacy_owner_id and owner_code:
                bundle["owners_by_legacy_id"][legacy_owner_id] = norm
            if owner_id and owner_code:
                bundle["owners_by_uuid"][owner_id] = norm


def resolve_owner_legacy(legacy_id, bundle):
    """Resolve a legacy owner identifier to its MAAGI owner_code.

    Returns (owner_code, owner_name, reason). owner_code is "" when
    unresolved, with a short reason for diagnostics.
    """
    if not legacy_id:
        return "", "", "missing legacy owner identifier"
    legacy_id = legacy_id.strip()
    if not legacy_id:
        return "", "", "missing legacy owner identifier"
    match = bundle["owners_by_legacy_id"].get(legacy_id)
    if match is None:
        return "", "", "owner not in bundle"
    return match.get("owner_code", ""), match.get("owner_name", ""), ""


def resolve_property_legacy(legacy_id, bundle):
    """Resolve a legacy property identifier to its MAAGI property_code.

    Returns (property_code, owner_code, reason). Both codes are "" when
    unresolved.
    """
    if not legacy_id:
        return "", "", "missing legacy property identifier"
    legacy_id = legacy_id.strip()
    if not legacy_id:
        return "", "", "missing legacy property identifier"
    match = bundle["properties_by_legacy_id"].get(legacy_id)
    if match is None:
        return "", "", "property not in bundle"
    return (
        match.get("property_code", ""),
        match.get("owner_code", ""),
        "",
    )


def _owner_bundle_resolver_input(legacy_row, column_config, import_type):
    """Project a raw legacy CSV row onto the canonical owner-bundle resolver
    input shape: {legacy_owner_id, legacy_property_id, fallback_owner_value,
    fallback_property_value, fallback_bearer_type}.

    The legacy CSV columns are identified via the mapping config:
        - The column with `lookup: "owners"` is the legacy owner identifier.
        - The column with `lookup: "properties"` is the legacy property ref.

    A `legacy_field` field on the column lets the operator say which kind of
    legacy ID their CSV carries (default: "legacy_owner_id" / "legacy_property_id").
    """
    proj = {
        "legacy_owner_id": "",
        "legacy_property_id": "",
        "fallback_owner_value": "",
        "fallback_property_value": "",
        "fallback_bearer_type": "",
    }
    for legacy_col, mapping in _iter_column_mappings(column_config):
        lookup = mapping.get("lookup")
        raw = (legacy_row.get(legacy_col, "") or "").strip()
        if lookup == "owners" and raw:
            proj["legacy_owner_id"] = raw
            proj["fallback_owner_value"] = raw
        elif lookup == "properties" and raw:
            proj["legacy_property_id"] = raw
            proj["fallback_property_value"] = raw
    if import_type == "expenses":
        # Bearer type tells us whether the owner identifier matters at all.
        for legacy_col, mapping in _iter_column_mappings(column_config):
            if mapping.get("target") == "bearer_type":
                bearer_raw = (legacy_row.get(legacy_col, "") or "").strip()
                # Apply value_map so we get the canonical bearer string.
                vm = mapping.get("value_map")
                if vm:
                    # Best-effort: caller passes value_maps separately, so we
                    # can't run map_value() here. Instead the caller has already
                    # mapped it via _transform_payment_fields. Use raw uppercase
                    # heuristic as a stand-in — not perfect but downstream code
                    # also reads the mapped value from base_fields["bearer_type"].
                    proj["fallback_bearer_type"] = bearer_raw
                else:
                    proj["fallback_bearer_type"] = bearer_raw
                break
    return proj


def run_transform_with_owner_bundle(config, legacy_rows, bundle, import_type,
                                     source_file="input.csv"):
    """Owner-bundle-driven pipeline for owner_disbursements + expenses.

    Resolves the legacy owner_id/property_ref to MAAGI owner_code/property_code
    using the property-export bundle. On miss, falls back to whatever the
    legacy row carried (often email) and routes the row to the diagnostic
    output for manual fixup — the import will still succeed via the backend's
    email-fallback path, but operators get visibility on which rows weren't
    auto-linked.

    Owner-statement-level property fallback (owner_disbursements only):
        Some legacy CSVs (e.g. KCRA's Paiement_Proprietaire) carry one row
        per owner per period, covering ALL of the owner's properties — there
        is NO source column with `lookup: "properties"`. In that case, when
        the owner resolves via the bundle but no legacy_property_id was
        provided, fall back to the owner's FIRST bundle entry's property_code.
        This is the documented "first property wins" policy of load_owner_bundle,
        extended here so the row satisfies the backend's mandatory property_id
        rule. The fallback is silent (not flagged as unresolved) — operators
        can split per-property after import using ledger-side reporting.

    Returns:
        resolved_rows: list of MAAGI-format dicts ready for {type}.csv
        unresolved_rows: list of dicts (legacy fields + _reason)
        rejected_rows: list of dicts that failed mandatory-field validation
        report: validation summary dict
    """
    type_config = config.get(import_type, {})
    column_config = type_config.get("columns", {})
    defaults = type_config.get("defaults", {})
    value_maps = config.get("value_maps", {})
    commission_derivation = type_config.get("commission_derivation")

    resolved_rows = []
    unresolved_rows = []
    rejected_rows = []
    warnings = []
    counts = {RESOLVED: 0, UNRESOLVED: 0, REJECTED: 0}
    reason_counts = defaultdict(int)

    for idx, raw in enumerate(legacy_rows):
        proj = _owner_bundle_resolver_input(raw, column_config, import_type)
        base_fields = _transform_payment_fields(
            raw, column_config, value_maps, defaults,
            commission_derivation=commission_derivation,
            warnings=warnings, row_label="Row %d" % (idx + 1),
        )

        # The bearer_type after value_map application drives whether the owner
        # identifier matters for expenses.
        mapped_bearer = (base_fields.get("bearer_type") or "").strip().lower()

        unresolved_reason = ""

        if import_type == "owner_disbursements":
            owner_code, owner_name, owner_reason = resolve_owner_legacy(
                proj["legacy_owner_id"], bundle,
            )
            if owner_code:
                base_fields["owner_code"] = owner_code
                # Drop the email field — owner_code is now the canonical
                # identifier. Backend Phase 2 prefers owner_code when both
                # are present, but emitting only one keeps the CSV clean.
                base_fields.pop("owner_email", None)
            else:
                # Fallback: leave whatever transform put in (likely email).
                if proj["fallback_owner_value"]:
                    base_fields["owner_email"] = proj["fallback_owner_value"]
                unresolved_reason = "owner: " + owner_reason

            prop_code, _, prop_reason = resolve_property_legacy(
                proj["legacy_property_id"], bundle,
            )
            if prop_code:
                base_fields["property_id"] = prop_code
            elif proj["fallback_property_value"]:
                base_fields["property_id"] = proj["fallback_property_value"]
                if not unresolved_reason:
                    unresolved_reason = "property: " + prop_reason
                else:
                    unresolved_reason += "; property: " + prop_reason
            else:
                # Owner-statement-level fallback. The source row has no
                # property reference at all (no column carries
                # `lookup: "properties"` AND no value was extracted). When the
                # owner was resolved via the bundle, borrow the owner's first
                # property_code — see docstring for the policy.
                owner_entry = bundle["owners_by_legacy_id"].get(
                    proj["legacy_owner_id"]
                )
                if owner_entry and owner_entry.get("property_code"):
                    base_fields["property_id"] = owner_entry["property_code"]
                    # Intentionally do NOT mark unresolved — this is the
                    # intended path for statement-level disbursements.

        elif import_type == "expenses":
            # bearer_identifier is only meaningful for bearer_type=owner.
            if mapped_bearer == "owner":
                owner_code, _, owner_reason = resolve_owner_legacy(
                    proj["legacy_owner_id"], bundle,
                )
                if owner_code:
                    base_fields["bearer_identifier"] = owner_code
                else:
                    if proj["fallback_owner_value"]:
                        base_fields["bearer_identifier"] = proj["fallback_owner_value"]
                    unresolved_reason = "bearer owner: " + owner_reason

            prop_code, _, prop_reason = resolve_property_legacy(
                proj["legacy_property_id"], bundle,
            )
            if prop_code:
                base_fields["property_reference"] = prop_code
            elif proj["fallback_property_value"]:
                base_fields["property_reference"] = proj["fallback_property_value"]
                if not unresolved_reason:
                    unresolved_reason = "property: " + prop_reason
                else:
                    unresolved_reason += "; property: " + prop_reason

        # Validate mandatory fields BEFORE writing — same logic as the lease
        # bundle pipeline. A row that would be rejected at import has no
        # business in the output CSV.
        validator = _VALIDATORS_BY_TYPE.get(import_type)
        if validator is not None:
            rejection_reason = validator(base_fields)
            if rejection_reason:
                rejected_view = dict(raw)
                rejected_view["_reason"] = rejection_reason
                rejected_view["_row_index"] = idx + 1
                rejected_rows.append(rejected_view)
                counts[REJECTED] += 1
                reason_counts[rejection_reason] += 1
                continue

        if unresolved_reason:
            # Row passes validation (because we kept the email/raw fallback)
            # but the auto-link to legacy IDs failed. Surface it to the
            # operator without dropping it from the import — they may want
            # to backfill the legacy ID into the bundle and re-run.
            unresolved_view = dict(raw)
            unresolved_view["_reason"] = unresolved_reason
            unresolved_view["_row_index"] = idx + 1
            unresolved_rows.append(unresolved_view)
            counts[UNRESOLVED] += 1
            reason_counts[unresolved_reason] += 1

        resolved_rows.append(base_fields)
        counts[RESOLVED] += 1

    report = {
        "source_file": source_file,
        "total_rows": len(legacy_rows),
        "resolved_rows": counts[RESOLVED],
        "unresolved_rows": counts[UNRESOLVED],
        "rejected_rows": counts[REJECTED],
        "reason_counts": dict(reason_counts),
        "bundle_property_count": len(bundle.get("all_properties", [])),
        "bundle_owner_count": len(bundle.get("owners_by_legacy_id", {})),
        "warnings": warnings,
    }
    return resolved_rows, unresolved_rows, rejected_rows, report


def _write_diagnostic_csv(rows, path):
    """Write an unresolved/ambiguous CSV with all original keys + diagnostics."""
    if not rows:
        # Still create the file so operators can see "0 rows".
        with open(path, "w", encoding="utf-8", newline="") as f:
            f.write("")
        return
    # Union of all keys across rows, preserving first-seen order.
    keys = []
    seen = set()
    for r in rows:
        for k in r.keys():
            if k not in seen:
                seen.add(k)
                keys.append(k)
    with open(path, "w", encoding="utf-8", newline="") as f:
        writer = csv.DictWriter(f, fieldnames=keys, extrasaction="ignore")
        writer.writeheader()
        for r in rows:
            writer.writerow(r)


def main():
    parser = argparse.ArgumentParser(
        description="MAAGI Legacy Data Transform Script",
    )
    parser.add_argument("--config",
                        help="Path to mapping config JSON (required when "
                             "--bundle is not used)")
    parser.add_argument("--bundle",
                        help="Path to lease-export bundle CSV. Used by --type "
                             "renter_payments AND --type invoices to auto-"
                             "resolve a lease via the three-strategy resolver "
                             "(legacy_lease_id -> legacy_lease_number -> "
                             "renter+property/unit+date triangulation). The "
                             "bundle carries legacy_renter_id -> renter_code, "
                             "so a Facture export that only has the legacy "
                             "renter id resolves to a MAAGI renter_code/lease. "
                             "Emits {type}.csv + unresolved/ambiguous/rejected "
                             "diagnostics.")
    parser.add_argument("--owner-bundle",
                        help="Path to property-export bundle CSV. When set, "
                             "owner_disbursements/expenses imports auto-resolve "
                             "legacy_owner_id/legacy_property_id to MAAGI "
                             "owner_code/property_code. Falls back to the "
                             "legacy values on miss (and routes the row to "
                             "unresolved-{type}.csv).")
    parser.add_argument("--owners-bundle",
                        help="Path to owners-export bundle CSV (from "
                             "/api/v1/owners/export). When set alongside "
                             "--owner-bundle, owner resolution is driven by "
                             "this file (the property bundle is then used "
                             "ONLY for property resolution). Without it, "
                             "owners are scraped from the property bundle — "
                             "which silently drops owners whose properties "
                             "are all terminated/sold/inactive. Strongly "
                             "recommended for any tenant that has churned.")
    parser.add_argument("--input", required=True,
                        help="Path to legacy CSV")
    parser.add_argument("--output-dir", required=True,
                        help="Output directory")
    parser.add_argument("--type", required=True,
                        choices=["renter_payments", "owner_disbursements", "expenses", "invoices", "renter_opening_balances", "owner_opening_balances"],
                        help="Import type")
    parser.add_argument("--encoding", default="utf-8",
                        help="Input CSV encoding (default: utf-8)")
    parser.add_argument("--delimiter", default=",",
                        help="CSV delimiter (ignored when --csv-dialect is set)")
    parser.add_argument("--skip-rows", type=int, default=0,
                        help="Skip N leading lines before parsing the header. "
                             "Use 2 for the Butler Paiement_locataire_v4.csv.")
    parser.add_argument("--csv-dialect", default=None,
                        choices=sorted(_CSV_DIALECT_PRESETS.keys()),
                        help="CSV dialect preset. 'excel-fr' uses semicolon "
                             "delimiter and tolerates UTF-8 BOM.")
    args = parser.parse_args()

    if not args.config and not args.bundle and not args.owner_bundle and not args.owners_bundle:
        parser.error("either --config, --bundle, --owner-bundle, or "
                     "--owners-bundle (with column mapping in --config) "
                     "must be supplied")
    if args.bundle and args.type not in ("renter_payments", "invoices", "renter_opening_balances"):
        parser.error("--bundle (lease-export resolver) is only valid for "
                     "--type renter_payments, invoices or renter_opening_balances; "
                     "use --owner-bundle for owner_disbursements/expenses")
    if args.owner_bundle and args.type not in ("owner_disbursements", "expenses"):
        parser.error("--owner-bundle is only valid for --type "
                     "owner_disbursements or expenses")
    if args.owners_bundle and args.type not in ("owner_disbursements", "expenses"):
        parser.error("--owners-bundle is only valid for --type "
                     "owner_disbursements or expenses")
    if (args.owner_bundle or args.owners_bundle) and args.bundle:
        parser.error("--owner-bundle/--owners-bundle and --bundle are "
                     "mutually exclusive (different pipelines for "
                     "different import types)")

    # Resolve dialect preset.
    dialect = None
    delimiter = args.delimiter
    if args.csv_dialect:
        preset = _CSV_DIALECT_PRESETS[args.csv_dialect]
        dialect = preset.get("dialect")
        delimiter = preset.get("delimiter", delimiter)

    # Load config (still needed for column mapping even in bundle mode).
    config = load_config(args.config) if args.config else {}

    # Read legacy input.
    legacy_rows, _fieldnames = read_csv(
        args.input, args.encoding, delimiter,
        skip_rows=args.skip_rows, dialect=dialect,
        expected_columns=list(((config.get(args.type) or {}).get("columns") or {}).keys()),
    )
    print("Read %d rows from %s" % (len(legacy_rows), args.input))

    # Optional per-group aggregation (e.g. collapse KCRA V4's per-(appel,month)
    # rows into one rent-call invoice). Runs on RAW rows before mapping/bundle
    # resolution, so all downstream pipelines see the aggregated rows.
    agg_config = (config.get(args.type, {}) or {}).get("row_aggregation")
    if agg_config:
        before = len(legacy_rows)
        legacy_rows = _aggregate_rows(legacy_rows, agg_config)
        print("Aggregated %d rows -> %d groups by '%s'"
              % (before, len(legacy_rows), agg_config.get("group_key")))

    os.makedirs(args.output_dir, exist_ok=True)
    type_slug = args.type.replace("_", "-")

    if args.bundle:
        check_bundle_staleness(args.bundle)
        bundle = load_bundle(args.bundle, encoding="utf-8")
        print("Loaded bundle: %d lease rows from %s"
              % (len(bundle["all_leases"]), args.bundle))

        resolved, unresolved, ambiguous, rejected, report = run_transform_with_bundle(
            config, legacy_rows, bundle, args.type,
            source_file=os.path.basename(args.input),
        )

        # Outputs. Keep the historical "payments" naming for renter_payments
        # (documented + operator muscle memory); use the type slug for other
        # bundle-resolved types (e.g. invoices) so the files are self-describing
        # (unresolved-invoices.csv, ambiguous-invoices.csv, rejected-invoices.csv).
        diag_slug = "payments" if args.type == "renter_payments" else type_slug
        csv_path = os.path.join(args.output_dir, "%s.csv" % type_slug)
        unresolved_path = os.path.join(args.output_dir,
                                       "unresolved-%s.csv" % diag_slug)
        ambiguous_path = os.path.join(args.output_dir,
                                      "ambiguous-%s.csv" % diag_slug)
        rejected_path = os.path.join(args.output_dir,
                                     "rejected-%s.csv" % diag_slug)
        report_path = os.path.join(args.output_dir, "%s-report.json" % type_slug)

        headers = HEADERS.get(args.type, [])
        write_csv(resolved, headers, csv_path)
        _write_diagnostic_csv(unresolved, unresolved_path)
        _write_diagnostic_csv(ambiguous, ambiguous_path)
        _write_diagnostic_csv(rejected, rejected_path)
        with open(report_path, "w", encoding="utf-8") as f:
            json.dump(report, f, indent=2, ensure_ascii=False)

        print("Wrote %d resolved rows to %s" % (len(resolved), csv_path))
        print("Wrote %d unresolved rows to %s" % (len(unresolved), unresolved_path))
        print("Wrote %d ambiguous rows to %s" % (len(ambiguous), ambiguous_path))
        print("Wrote %d rejected rows to %s" % (len(rejected), rejected_path))
        print("Report written to %s" % report_path)
        print("\nDone. %d input rows -> %d resolved / %d unresolved / %d ambiguous / %d rejected"
              % (report["total_rows"], report["resolved_rows"],
                 report["unresolved_rows"], report["ambiguous_rows"],
                 report["rejected_rows"]))
        return 0 if report["resolved_rows"] > 0 else 1

    if args.owner_bundle or args.owners_bundle:
        # Property bundle is OPTIONAL — when only --owners-bundle is provided,
        # start with an empty property bundle and merge owners into it. This
        # supports the owner-only flow (typical when properties weren't
        # migrated yet, or when testing the new owners-export endpoint in
        # isolation). The bundle pipeline still runs; property resolution
        # falls back to whatever the legacy CSV carried, and rows whose
        # property_id stays unresolved get caught by the same mandatory-
        # field validation as before — so the operator sees a clear
        # "property_id is required" rejection instead of the misleading
        # `unmapped_owners` warning from the legacy entity_map path.
        if args.owner_bundle:
            check_bundle_staleness(args.owner_bundle)
            bundle = load_owner_bundle(args.owner_bundle, encoding="utf-8")
            property_only_owner_count = len(bundle["owners_by_legacy_id"])
            print("Loaded owner-bundle: %d property rows, %d owners with legacy_owner_id (from property bundle)"
                  % (len(bundle["all_properties"]), property_only_owner_count))
        else:
            bundle = _empty_owner_bundle()
            property_only_owner_count = 0
            print("No --owner-bundle supplied — starting with an empty property bundle. "
                  "Property resolution will fall back to the legacy value carried by each row.")

        # Merge in the dedicated owners-export when provided. This is the
        # authoritative source for owner identity — the property bundle
        # silently drops owners whose properties are all in a non-managed
        # status (terminated, sold, inactive). Operators running migrations
        # against any churned tenant should pass --owners-bundle.
        if args.owners_bundle:
            check_bundle_staleness(args.owners_bundle)
            load_owners_bundle_into(bundle, args.owners_bundle, encoding="utf-8")
            print("Merged owners-bundle: %d owners with legacy_owner_id (total after merge — was %d)"
                  % (len(bundle["owners_by_legacy_id"]), property_only_owner_count))

        resolved, unresolved, rejected, report = run_transform_with_owner_bundle(
            config, legacy_rows, bundle, args.type,
            source_file=os.path.basename(args.input),
        )

        csv_path = os.path.join(args.output_dir, "%s.csv" % type_slug)
        unresolved_path = os.path.join(args.output_dir,
                                       "unresolved-%s.csv" % type_slug)
        rejected_path = os.path.join(args.output_dir,
                                     "rejected-%s.csv" % type_slug)
        report_path = os.path.join(args.output_dir, "%s-report.json" % type_slug)

        headers = HEADERS.get(args.type, [])
        write_csv(resolved, headers, csv_path)
        _write_diagnostic_csv(unresolved, unresolved_path)
        _write_diagnostic_csv(rejected, rejected_path)
        with open(report_path, "w", encoding="utf-8") as f:
            json.dump(report, f, indent=2, ensure_ascii=False)

        print("Wrote %d resolved rows to %s" % (len(resolved), csv_path))
        print("Wrote %d unresolved rows to %s" % (len(unresolved), unresolved_path))
        print("Wrote %d rejected rows to %s" % (len(rejected), rejected_path))
        print("Report written to %s" % report_path)
        print("\nDone. %d input rows -> %d resolved / %d unresolved / %d rejected"
              % (report["total_rows"], report["resolved_rows"],
                 report["unresolved_rows"], report["rejected_rows"]))
        return 0 if report["resolved_rows"] > 0 else 1

    # ---- Legacy (non-bundle) pipeline -------------------------------------
    transformed, rejected, report = run_transform(
        config, legacy_rows, args.type,
        source_file=os.path.basename(args.input),
    )

    csv_path = os.path.join(args.output_dir, "%s.csv" % type_slug)
    rejected_path = os.path.join(args.output_dir,
                                 "rejected-%s.csv" % type_slug)
    report_path = os.path.join(args.output_dir, "%s-report.json" % type_slug)

    headers = HEADERS.get(args.type, [])
    write_csv(transformed, headers, csv_path)
    _write_diagnostic_csv(rejected, rejected_path)
    print("Wrote %d rows to %s" % (len(transformed), csv_path))
    print("Wrote %d rejected rows to %s" % (len(rejected), rejected_path))

    with open(report_path, "w", encoding="utf-8") as f:
        json.dump(report, f, indent=2, ensure_ascii=False)
    print("Report written to %s" % report_path)

    if report.get("warnings"):
        print("\nWarnings (%d):" % len(report["warnings"]))
        for w in report["warnings"][:20]:
            print("  - %s" % w)
        if len(report["warnings"]) > 20:
            print("  ... and %d more (see report)" % (len(report["warnings"]) - 20))

    if report.get("opening_balances"):
        print("\nOpening balances:")
        for entity, amount in report["opening_balances"].items():
            print("  %s: %s" % (entity, amount))

    print("\nDone. %d input rows -> %d output rows (%d skipped)"
          % (report["total_rows"], report["output_rows"], report["skipped_rows"]))

    return 0 if report["output_rows"] > 0 else 1


if __name__ == "__main__":
    sys.exit(main())
