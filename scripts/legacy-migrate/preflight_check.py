#!/usr/bin/env python3
"""Check legacy export files before a (re-)import.

Each file is read through its own mapping (the same reader and date formats as
transform.py), so the checks work for any agency's export: they look at what a
column is mapped TO (amount_paid, paid_date, legacy_owner_id, ...), never at the
legacy column names.

Findings:
  ERROR  rows the import would reject or get wrong: a mapped column missing from
         the file, an empty amount / date / reference, a date that does not parse
         or has an impossible year, a paid / payout / expense date after today, one
         transaction reference on different rows, an owner / renter / unit /
         property not in the hierarchy file.
  WARN   rows to confirm with the agency: a month inside the period with far fewer
         rows than the others (an incomplete export), rows dated outside the main
         period, identical rows repeated, negative amounts, owners with the same
         name under different ids, active leases with a 0% commission rate.

Usage:
  preflight_check.py --hierarchy combo.csv \\
      --file renter_payments payments.csv payments-mapping.json \\
      --file owner_disbursements disb.csv disb-mapping.json \\
      [--report findings.csv] [--warn-only]

Exit code 1 when there is at least one ERROR (unless --warn-only), so
reimport.sh can stop before importing.
"""

import argparse
import csv
import json
import os
import statistics
import sys
from collections import Counter, defaultdict
from datetime import date, datetime

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from transform import _parse_amount, append_columns, parse_date, read_csv  # noqa: E402

MIN_YEAR = 2000
EXAMPLES = 5
# A month with fewer rows than this share of the median month looks incomplete.
THIN_MONTH_RATIO = 0.25

# Per file type: targets that must be filled on every row, and the date that
# places a row in a month (for the coverage check).
REQUIRED = {
    "renter_payments": ["amount_paid", "paid_date", "transaction_reference", "legacy_renter_id"],
    "invoices": ["legacy_invoice_id", "due_date", "legacy_renter_id"],
    "owner_disbursements": ["amount", "disbursement_date", "legacy_owner_id"],
    "expenses": ["amount", "incurred_date", "legacy_owner_id"],
    "owner_opening_balances": ["balance", "legacy_owner_id"],
    "renter_opening_balances": ["balance", "legacy_renter_id"],
}
MONTH_DATE = {
    "renter_payments": "paid_date",
    "invoices": "due_date",
    "owner_disbursements": "disbursement_date",
    "expenses": "incurred_date",
}
# Dates of something that already happened: never after today.
PAST_DATES = {"paid_date", "disbursement_date", "incurred_date"}
UNIQUE = {"renter_payments": "transaction_reference", "owner_disbursements": "transaction_reference",
          "invoices": "legacy_invoice_id"}
AMOUNT_TARGETS = {"amount_paid", "amount", "balance", "late_fee_amount", "net_amount"}
# Signed amounts: an opening balance below zero is a credit (the agency owes the
# renter or owner), so a negative value is normal there.
SIGNED_TARGETS = {"balance"}
# Opening-balance rows with a zero balance are skipped by the import.
ZERO_SKIPPED = {"owner_opening_balances", "renter_opening_balances"}
# target -> hierarchy column holding the known ids
REFERENCES = {
    "legacy_owner_id": "legacy_owner_id",
    "legacy_renter_id": "legacy_renter_id",
    "legacy_unit_id": "legacy_unit_id",
    "legacy_property_id": "legacy_property_id",
}


class Findings:
    def __init__(self):
        self.items = []

    def add(self, severity, source, check, count, examples=(), detail=""):
        if count:
            self.items.append({
                "severity": severity, "file": source, "check": check, "count": count,
                "examples": "; ".join(str(e) for e in list(examples)[:EXAMPLES]), "detail": detail,
            })

    @property
    def errors(self):
        return [f for f in self.items if f["severity"] == "ERROR"]


def mapped_targets(section):
    """target -> [(source column, date_format)] from a mapping section."""
    out = defaultdict(list)
    for col, spec in (section.get("columns") or {}).items():
        for s in spec if isinstance(spec, list) else [spec]:
            if isinstance(s, dict) and s.get("target"):
                out[s["target"]].append((col, s.get("date_format", "")))
    return out


def mapping_specs(section, target):
    """[(source column, mapping)] for one target, to rebuild a composed value."""
    out = []
    for col, spec in (section.get("columns") or {}).items():
        for s in spec if isinstance(spec, list) else [spec]:
            if isinstance(s, dict) and s.get("target") == target:
                out.append((col, s))
    return out


def composed_value(row, specs):
    """The value the import writes for a target, with append_columns applied."""
    for col, spec in specs:
        v = (row.get(col) or "").strip()
        if v:
            return append_columns(v, spec, row)
    return ""


def first_value(row, sources):
    for col, _ in sources:
        v = (row.get(col) or "").strip()
        if v:
            return v
    return ""


def iso_date(value, fmt):
    parsed = parse_date(value, fmt or "auto")
    try:
        return datetime.strptime(parsed, "%Y-%m-%d").date()
    except (TypeError, ValueError):
        return None


def row_label(i, row, sources_by_target):
    ref = first_value(row, sources_by_target.get("transaction_reference", [])) or \
        first_value(row, sources_by_target.get("legacy_invoice_id", []))
    return f"row {i}" + (f" ({ref})" if ref else "")


def load_hierarchy(path):
    rows, _ = read_csv(path)
    known = {col: {(r.get(col) or "").strip() for r in rows} - {""} for col in REFERENCES.values()}
    return rows, known


def check_hierarchy(rows, findings, source):
    owners = {}
    for r in rows:
        oid = (r.get("legacy_owner_id") or "").strip()
        if oid and oid not in owners:
            name = " ".join(filter(None, [(r.get("owner_first_name") or "").strip(), (r.get("owner_last_name") or "").strip()]))
            owners[oid] = (name or (r.get("owner_company_name") or "").strip()).lower()
    by_name = defaultdict(list)
    for oid, name in owners.items():
        if name:
            by_name[name].append(oid)
    dup = {n: ids for n, ids in by_name.items() if len(ids) > 1}
    findings.add("WARN", source, "owners with the same name under different ids", len(dup),
                 [f"{n} ({', '.join(ids)})" for n, ids in sorted(dup.items())],
                 "Two people with one name, or one owner entered twice: merge them in the export if it is one person.")

    zero = []
    for r in rows:
        if (r.get("lease_status") or "").strip().lower() != "active":
            continue
        rate = (r.get("rental_commission_rate") or "").strip()
        if rate == "" or not _parse_amount(rate):
            zero.append(f"renter {r.get('legacy_renter_id', '')} unit {r.get('legacy_unit_id', '')}")
    findings.add("WARN", source, "active leases with no commission rate (0 or blank)", len(zero), zero,
                 "Confirm each is intended: statements will show no commission for these leases.")


def check_file(import_type, path, mapping_path, known, findings, today=None):
    today = today or date.today()
    source = os.path.basename(path)
    with open(mapping_path, encoding="utf-8") as f:
        section = json.load(f).get(import_type)
    if not section:
        findings.add("ERROR", source, f"mapping has no '{import_type}' section", 1, [os.path.basename(mapping_path)])
        return
    targets = mapped_targets(section)
    columns = sorted({c for srcs in targets.values() for c, _ in srcs})
    rows, header = read_csv(path, skip_rows=section.get("skip_rows", 0) or 0, expected_columns=columns)
    header = {h.strip() for h in (header or []) if h}

    # A target mapped from alternative columns needs only one of them.
    missing = sorted({c for srcs in targets.values() if all(x not in header for x, _ in srcs) for c, _ in srcs})
    findings.add("ERROR", source, "mapped columns missing from the file", len(missing), missing,
                 "The file's header does not name these columns; fix the export or the mapping.")
    if not rows:
        findings.add("ERROR", source, "no data rows", 1)
        return

    for target in REQUIRED.get(import_type, []):
        srcs = targets.get(target)
        if not srcs or all(c not in header for c, _ in srcs):
            continue
        empty = [row_label(i, r, targets) for i, r in enumerate(rows, 1) if not first_value(r, srcs)]
        findings.add("ERROR", source, f"empty {target}", len(empty), empty)

    month_rows = Counter()
    for target, srcs in targets.items():
        dated = [(c, fmt) for c, fmt in srcs if fmt and c in header]
        if not dated:
            continue
        bad, wrong_year, future = [], [], []
        for i, r in enumerate(rows, 1):
            raw = first_value(r, dated)
            if not raw:
                continue
            d = iso_date(raw, dated[0][1])
            if d is None:
                bad.append(f"{row_label(i, r, targets)}: {raw}")
            elif not MIN_YEAR <= d.year <= today.year + 1:
                wrong_year.append(f"{row_label(i, r, targets)}: {raw}")
            else:
                if target in PAST_DATES and d > today:
                    future.append(f"{row_label(i, r, targets)}: {raw}")
                if target == MONTH_DATE.get(import_type):
                    month_rows[d.strftime("%Y-%m")] += 1
        findings.add("ERROR", source, f"{target}: date does not parse", len(bad), bad)
        findings.add("ERROR", source, f"{target}: impossible year", len(wrong_year), wrong_year)
        findings.add("ERROR", source, f"{target}: after today", len(future), future)

    for target in sorted(AMOUNT_TARGETS & targets.keys()):
        srcs = [(c, f) for c, f in targets[target] if c in header]
        bad, negative = [], []
        for i, r in enumerate(rows, 1):
            raw = first_value(r, srcs)
            if not raw:
                continue
            v = _parse_amount(raw)
            if v is None:
                bad.append(f"{row_label(i, r, targets)}: {raw}")
            elif v < 0 and target not in SIGNED_TARGETS:
                negative.append(f"{row_label(i, r, targets)}: {raw}")
        findings.add("ERROR", source, f"{target}: not a number", len(bad), bad)
        findings.add("WARN", source, f"{target}: negative", len(negative), negative)

    unique = UNIQUE.get(import_type)
    if unique and targets.get(unique):
        specs = mapping_specs(section, unique)
        by_ref = defaultdict(set)
        for r in rows:
            ref = composed_value(r, specs)
            if ref:
                # Only what the import reads: other columns may differ harmlessly.
                by_ref[ref].add(tuple((c, (r.get(c) or "").strip()) for c in columns))
        counts = Counter(composed_value(r, specs) for r in rows)
        conflicting = sorted(k for k, variants in by_ref.items() if len(variants) > 1)
        repeated = sorted(k for k, variants in by_ref.items() if len(variants) == 1 and counts[k] > 1)
        findings.add("ERROR", source, f"same {unique} on different rows", len(conflicting), conflicting,
                     "The import keeps one row per reference, so the others are lost: give each its own reference.")
        findings.add("WARN", source, "rows repeated (same values in every mapped column)", len(repeated), repeated,
                     "The import keeps one copy; confirm the repeat is an export glitch, not a second payment.")

    if import_type in ZERO_SKIPPED:
        balance_srcs = [(c, f) for c, f in targets.get("balance", []) if c in header]
        rows = [r for r in rows if _parse_amount(first_value(r, balance_srcs)) != 0]

    if known:
        for target, col in REFERENCES.items():
            srcs = [(c, f) for c, f in targets.get(target, []) if c in header]
            if not srcs or not known.get(col):
                continue
            unknown = Counter(v for v in (first_value(r, srcs) for r in rows) if v and v not in known[col])
            findings.add("ERROR", source, f"{target} not in the hierarchy file", len(unknown),
                         [f"{v} ({n} rows)" for v, n in unknown.most_common()],
                         "These rows cannot be matched to a lease, owner or property and will be rejected.")

    check_months(month_rows, findings, source)


def month_range(first, last):
    y, m = int(first[:4]), int(first[5:])
    while f"{y:04d}-{m:02d}" <= last:
        yield f"{y:04d}-{m:02d}"
        y, m = (y + 1, 1) if m == 12 else (y, m + 1)


def check_months(month_rows, findings, source):
    """The main period runs from the first to the last month with a typical
    number of rows. Inside it, a month with far fewer rows (or none) suggests an
    incomplete export; rows before or after it are reported separately."""
    if len(month_rows) < 3:
        return
    median = statistics.median(month_rows.values())
    full = sorted(m for m, n in month_rows.items() if n >= median * THIN_MONTH_RATIO)
    if not full:
        return
    first, last = full[0], full[-1]
    thin = [f"{m}: {month_rows.get(m, 0)} rows" for m in month_range(first, last)
            if month_rows.get(m, 0) < median * THIN_MONTH_RATIO]
    findings.add("WARN", source, "months with far fewer rows than the others", len(thin), thin,
                 f"Typical month: {median:g} rows ({first} to {last}). The export may be incomplete.")
    outside = [f"{m}: {n} rows" for m, n in sorted(month_rows.items()) if m < first or m > last]
    findings.add("WARN", source, f"rows dated outside the main period ({first} to {last})",
                 sum(month_rows[m] for m in month_rows if m < first or m > last), outside,
                 "Confirm these belong in this file.")


def write_report(findings, path):
    with open(path, "w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=["severity", "file", "check", "count", "examples", "detail"])
        w.writeheader()
        w.writerows(findings.items)


def print_summary(findings, out=sys.stdout):
    if not findings.items:
        print("✔ No problems found.", file=out)
        return
    for f in sorted(findings.items, key=lambda x: (x["severity"] != "ERROR", x["file"])):
        print(f"{f['severity']:5}  {f['file']}: {f['check']} — {f['count']}", file=out)
        if f["examples"]:
            print(f"       e.g. {f['examples']}", file=out)
        if f["detail"]:
            print(f"       {f['detail']}", file=out)
    n_err, n_warn = len(findings.errors), len(findings.items) - len(findings.errors)
    print(f"\n{n_err} error(s), {n_warn} warning(s).", file=out)


def main(argv=None):
    p = argparse.ArgumentParser(description="Check legacy export files before an import.")
    p.add_argument("--hierarchy", help="the legacy combo (hierarchy) CSV: owners, properties, units, leases")
    p.add_argument("--file", nargs=3, action="append", default=[], metavar=("TYPE", "CSV", "MAPPING"),
                   help="a file to check: its import type (" + ", ".join(REQUIRED) + "), path and mapping")
    p.add_argument("--report", help="write the findings to this CSV")
    p.add_argument("--warn-only", action="store_true", help="exit 0 even when there are errors")
    args = p.parse_args(argv)

    findings = Findings()
    known = {}
    if args.hierarchy:
        rows, known = load_hierarchy(args.hierarchy)
        check_hierarchy(rows, findings, os.path.basename(args.hierarchy))
    for import_type, path, mapping in args.file:
        if not os.path.isfile(path):
            findings.add("ERROR", os.path.basename(path), "file not found", 1, [path])
            continue
        check_file(import_type, path, mapping, known, findings)

    print_summary(findings)
    if args.report:
        write_report(findings, args.report)
        print(f"Report: {args.report}")
    return 1 if findings.errors and not args.warn_only else 0


if __name__ == "__main__":
    sys.exit(main())
