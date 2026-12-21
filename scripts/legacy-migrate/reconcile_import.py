#!/usr/bin/env python3
"""Compare a legacy re-import's input files with what the database holds.

Reads the transformed files that reimport.sh imports (examples/<tenant>/*-out/*.csv) and
the database exports written by reconcile-import.sh, then reports, per file, how many rows
and how much money reached the database, which rows didn't, and a money in / money out
summary of the tenant's ledger.

The "Raw files" sections compare the database with the agency's own legacy files (invoices,
payments, renter and owner opening balances, hierarchy) per appel, and write every
difference, with its renter, to a CSV (--raw-diff-csv).

Usage (normally through reconcile-import.sh):
    python3 reconcile_import.py --examples-dir examples/kcra --db-dir <exports> [--json-out f] [--strict]
        [--raw-diff-csv f] [--raw-invoices f --raw-invoices-config m.json ...] [--reconcile-to YYYY-MM]

Exit code: 0, or 1 with --strict when any section has a gap.
"""

import argparse
import contextlib
import csv
import glob
import io
import json
import os
import sys
from collections import defaultdict
from datetime import datetime

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import transform  # noqa: E402  (read_csv finds the header of the raw legacy exports)

# Transformed files, relative to the tenant's examples dir (same paths reimport.sh writes).
FILES = {
    "invoices": "invoices-out/invoices.csv",
    "renter_opening_balances": "openbal-out/renter-opening-balances.csv",
    "renter_payments": "payments-out/renter-payments.csv",
    "first_payments": "premier-out/renter-payments.csv",
    "owner_disbursements": "disbursements-out/owner-disbursements.csv",
    "owner_opening_balances": "ownerbal-out/owner-opening-balances.csv",
    "expenses": "expenses-out/expenses.csv",
}
# reimport.sh --statement-lines writes the expenses here instead; it wins when present.
ALTERNATE_FILES = {
    "expenses": "statement-lines-out/expenses.csv",
}
# Raw legacy files, found in the tenant's examples dir when no path is given: glob patterns
# (Butler and KCRA name them differently), then the mapping that names their columns.
RAW_FILES = {
    "invoices": (["01-*.csv"], ["invoices-mapping.json", "../../mapping-template.json"]),
    "payments": (["02-[Pp]aiements*.csv"], ["payments-mapping-v5.json"]),
    "renter_balances": (["A1-*.csv", "02-Balance_Locataires*.csv"], ["balance-mapping-dec2025.json"]),
    "owner_balances": (["A2-*.csv"], ["owner-balance-mapping.json"]),
    "hierarchy": (["00-*.csv"], []),
}
# The mapping section each raw file's columns are read from.
RAW_SECTIONS = {
    "invoices": "invoices",
    "payments": "renter_payments",
    "renter_balances": "renter_opening_balances",
    "owner_balances": "owner_opening_balances",
}
TOLERANCE = 0.5  # amounts are whole minor units; anything above is a real difference


def num(value):
    """Parse an amount cell ('', '1,234.00', '-5') into a float."""
    if value is None:
        return 0.0
    s = str(value).strip().replace(",", "")
    try:
        return float(s) if s else 0.0
    except ValueError:
        return 0.0  # text in an amount column (a shifted row): the agency data report lists it


def money(value):
    return f"{value:,.0f}"


def read_rows(path):
    with open(path, encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))


class Section:
    """One file's comparison: headline lines plus the gaps found."""

    def __init__(self, name, title):
        self.name, self.title = name, title
        self.lines, self.gaps, self.skipped = [], [], None

    def line(self, text):
        self.lines.append(text)

    def gap(self, text, amount=0.0, examples=()):
        self.gaps.append({"text": text, "amount": amount, "examples": list(examples)[:5]})

    def as_dict(self):
        return {"name": self.name, "title": self.title, "lines": self.lines,
                "gaps": self.gaps, "skipped": self.skipped}


class Database:
    """The tenant's rows, as exported by reconcile-import.sh."""

    def __init__(self, db_dir):
        load = lambda n: read_rows(os.path.join(db_dir, f"{n}.csv"))
        self.invoices = load("invoices")
        self.payments = load("payments")
        self.disbursements = load("disbursements")
        self.ledger = load("ledger")
        self.expenses = load("expenses")
        self.job_errors = load("job_errors")
        balances = load("balances")
        self.balances = {k: num(v) for k, v in balances[0].items()} if balances else {}
        self.jobs = load("jobs")
        # Exports the raw-file checks read; absent in an older export dir.
        optional = lambda n: load(n) if os.path.exists(os.path.join(db_dir, f"{n}.csv")) else None
        self.invoice_detail = optional("invoice_detail")
        self.renter_opening_credits = optional("renter_opening_credits") or []
        self.owner_opening = optional("owner_opening")
        self.invoices_by_legacy_id = defaultdict(list)
        for r in self.invoices:
            self.invoices_by_legacy_id[r["legacy_id"]].append(r)
        invoice_legacy_id = {r["id"]: r["legacy_id"] for r in self.invoices}
        self.paid_by_legacy_id = defaultdict(float)
        for p in self.payments:
            self.paid_by_legacy_id[invoice_legacy_id.get(p["invoice_id"], "")] += num(p["amount"])

    def ledger_rows(self, **match):
        return [r for r in self.ledger if all(r[k] == v for k, v in match.items())]


def check_invoices(rows, db):
    s = Section("invoices", "Invoices")
    missing, different, same = [], [], 0
    for r in rows:
        found = db.invoices_by_legacy_id.get(r["legacy_invoice_id"])
        if not found:
            missing.append(r)
        elif abs(num(found[0]["total"]) - num(r["total_amount"])) > TOLERANCE:
            different.append((r, found[0]))
        else:
            same += 1
    shared = sorted(k for k, v in db.invoices_by_legacy_id.items() if len(v) > 1 and k)
    s.line(f"file: {len(rows)} invoices, {money(sum(num(r['total_amount']) for r in rows))}")
    s.line(f"in the database with the same amount: {same}")
    counts = defaultdict(int)
    for r in rows:
        counts[r["legacy_invoice_id"]] += 1
    repeated = sorted(k for k, n in counts.items() if n > 1)
    if repeated:
        s.line(f"legacy ids listed more than once in the file: {len(repeated)} ({', '.join(repeated[:5])})")
    if different:
        s.gap(f"{len(different)} invoices have a different amount in the database",
              sum(num(b["total"]) - num(a["total_amount"]) for a, b in different),
              [f"{a['legacy_invoice_id']}: file {money(num(a['total_amount']))}, "
               f"database {money(num(b['total']))}" for a, b in different])
    if missing:
        s.gap(f"{len(missing)} invoices are not in the database",
              sum(num(r["total_amount"]) for r in missing),
              [f"{r['legacy_invoice_id']} {money(num(r['total_amount']))}" for r in missing])
    if shared:
        s.line(f"legacy ids used by more than one database invoice: {len(shared)} ({', '.join(shared[:5])})")
    return s


def check_renter_opening_balances(rows, db):
    s = Section("renter_opening_balances", "Renter opening balances")
    owed = [r for r in rows if num(r["balance"]) > 0]
    credit = [r for r in rows if num(r["balance"]) < 0]
    owed_total, credit_total = sum(num(r["balance"]) for r in owed), -sum(num(r["balance"]) for r in credit)
    s.line(f"file: {len(rows)} rows, {len(owed)} owed ({money(owed_total)}), "
           f"{len(credit)} in credit ({money(credit_total)}), {len(rows) - len(owed) - len(credit)} zero")
    # Owed balances become invoices whose legacy id starts with SOLDE-; credits become
    # renter credit, held as cash dated on or before the as-of date.
    solde = [v[0] for k, v in db.invoices_by_legacy_id.items() if k.startswith("SOLDE-")]
    db_owed = sum(num(r["total"]) for r in solde)
    as_of = max((r["as_of_date"] for r in rows if r.get("as_of_date")), default="")
    held = [r for r in db.ledger_rows(category="overpayment_cash_held") if as_of and r["occurred_on"] <= as_of]
    db_credit = sum(num(r["amount"]) for r in held)
    s.line(f"database: {len(solde)} opening-balance invoices ({money(db_owed)}), "
           f"{len(held)} credits held up to {as_of or '?'} ({money(db_credit)})")
    if abs(db_owed - owed_total) > TOLERANCE:
        s.gap("owed balances differ from the opening-balance invoices", db_owed - owed_total)
    if abs(db_credit - credit_total) > TOLERANCE:
        s.gap("credit balances differ from the credit held", db_credit - credit_total)
    return s


def check_payments(name, title, rows, db):
    s = Section(name, title)
    # A receipt listed twice is one payment (the import skips the copy), and a row
    # with no invoice id can't be matched to an invoice: count both apart.
    seen, repeats, no_invoice, kept = set(), [], [], []
    for r in rows:
        ref = (r.get("transaction_reference") or "").strip()
        if ref and ref in seen:
            repeats.append(r)
            continue
        if ref:
            seen.add(ref)
        if not (r.get("legacy_invoice_id") or "").strip():
            no_invoice.append(r)
            continue
        kept.append(r)
    paid = defaultdict(float)
    for r in kept:
        paid[r["legacy_invoice_id"]] += num(r["amount_paid"])
    found = {k: v for k, v in paid.items() if k in db.paid_by_legacy_id}
    absent = {k: v for k, v in paid.items() if k not in db.paid_by_legacy_id}
    different = [(k, v, db.paid_by_legacy_id[k]) for k, v in found.items()
                 if abs(v - db.paid_by_legacy_id[k]) > TOLERANCE]
    s.line(f"file: {len(rows)} payment rows on {len(paid)} invoices, {money(sum(paid.values()))}")
    if repeats:
        s.line(f"not counted: {len(repeats)} rows repeat a receipt listed earlier "
               f"({money(sum(num(r['amount_paid']) for r in repeats))})")
    if no_invoice:
        s.gap(f"{len(no_invoice)} rows have no invoice id, so they can't be matched",
              -sum(num(r["amount_paid"]) for r in no_invoice),
              [f"receipt {r.get('transaction_reference') or '(none)'} renter {r.get('legacy_renter_id') or '(none)'} "
               f"{money(num(r['amount_paid']))}" for r in no_invoice])
    s.line(f"database: {money(sum(db.paid_by_legacy_id[k] for k in found))} paid on {len(found)} of those invoices")
    if different:
        s.gap(f"{len(different)} invoices have a different amount paid",
              sum(b - a for _, a, b in different),
              [f"{k}: file {money(a)}, database {money(b)}" for k, a, b in different])
    if absent:
        no_invoice = sum(1 for k in absent if k not in db.invoices_by_legacy_id)
        s.gap(f"{len(absent)} invoices have no payment in the database "
              f"({no_invoice} of them have no invoice either)",
              -sum(absent.values()), [f"{k} {money(v)}" for k, v in absent.items()])
    return s


def check_owner_disbursements(rows, db):
    s = Section("owner_disbursements", "Owner disbursements")
    by_ref = {r["reference"]: r for r in db.disbursements}
    s.line(f"file: {len(rows)} rows, collected {money(sum(num(r['amount']) for r in rows))}, "
           f"paid out {money(sum(num(r['net_amount']) for r in rows))}")
    s.line(f"database: {len(db.disbursements)} disbursements, "
           f"{money(sum(num(r['amount']) for r in db.disbursements))}")
    paid_rows = [r for r in rows if num(r["net_amount"]) > 0]
    missing = [r for r in paid_rows if r["transaction_reference"] not in by_ref]
    different = [(r, by_ref[r["transaction_reference"]]) for r in paid_rows
                 if r["transaction_reference"] in by_ref
                 and abs(num(by_ref[r["transaction_reference"]]["amount"]) - num(r["net_amount"])) > TOLERANCE]
    if missing:
        s.gap(f"{len(missing)} paid-out rows have no disbursement",
              -sum(num(r["net_amount"]) for r in missing),
              [f"ref {r['transaction_reference']} owner {r.get('legacy_owner_id', '')} "
               f"{money(num(r['net_amount']))}" for r in missing])
    if different:
        s.gap(f"{len(different)} disbursements have a different amount",
              sum(num(b["amount"]) - num(a["net_amount"]) for a, b in different),
              [f"ref {a['transaction_reference']}: file {money(num(a['net_amount']))}, "
               f"database {money(num(b['amount']))}" for a, b in different])
    # A ledger payout with no disbursement behind it is money recorded as paid out that the
    # file doesn't show as paid (e.g. rows whose net is 0).
    linked = {r["ledger_transaction_id"] for r in db.disbursements} | {r["id"] for r in db.disbursements}
    payouts = db.ledger_rows(account_type="owner", category="owner_period_payout")
    orphans = [r for r in payouts if r["transaction_id"] not in linked]
    s.line(f"ledger owner payouts: {len(payouts)}, {money(-sum(num(r['amount']) for r in payouts))}")
    if orphans:
        s.gap(f"{len(orphans)} ledger payouts have no disbursement",
              -sum(num(r["amount"]) for r in orphans),
              [f"{r['occurred_on']} {money(-num(r['amount']))}" for r in orphans])
    odd_dates = [r for r in rows if not r["disbursement_date"][:2] in ("19", "20")]
    if odd_dates:
        s.gap(f"{len(odd_dates)} rows have an implausible date", 0,
              [f"ref {r['transaction_reference']} dated {r['disbursement_date']}" for r in odd_dates])
    return s


def check_owner_opening_balances(rows, db):
    s = Section("owner_opening_balances", "Owner opening balances")
    nonzero = [r for r in rows if num(r["balance"]) != 0]
    unidentified = [r for r in rows if not (r.get("owner_code") or r.get("owner_email") or r.get("legacy_owner_id"))]
    total = sum(abs(num(r["balance"])) for r in nonzero)
    s.line(f"file: {len(rows)} rows, {len(nonzero)} non-zero, {money(total)} in absolute value")
    if unidentified:
        s.gap(f"{len(unidentified)} rows have no owner code, email or legacy id "
              "(check --skip-rows: the header was probably not found)")
    posted = db.ledger_rows(account_type="owner", source_type="owner_opening_balance")
    db_total = sum(abs(num(r["amount"])) for r in posted)
    s.line(f"ledger: {len(posted)} owner opening entries, {money(db_total)} in absolute value")
    if abs(db_total - total) > TOLERANCE:
        s.gap("owner opening balances differ from the ledger", db_total - total)
    return s


def check_expenses(rows, db):
    s = Section("expenses", "Expenses")
    total = sum(num(r["amount"]) + num(r.get("tax_amount")) for r in rows)
    db_total = sum(num(r["total"]) for r in db.expenses)
    s.line(f"file: {len(rows)} expenses, {money(total)}")
    s.line(f"database: {len(db.expenses)} expenses, {money(db_total)}")
    if abs(db_total - total) > TOLERANCE:
        s.gap("expenses differ from the database", db_total - total)
    return s


def import_jobs(db):
    s = Section("import_jobs", "Import jobs")
    for j in db.jobs:
        s.line(f"{j['created_at']}  {j['type']:24} {j['file_name']:30} "
               f"ok {j['ok']:>5}  failed {j['failed']:>4}  skipped {j['skipped']:>4}")
    for e in db.job_errors:
        s.gap(f"{e['type']}: {e['count']} × {e['reason']}")
    return s


def money_flow(db):
    """Agency cash in and out, and what the agency earned, from the ledger."""
    s = Section("money_flow", "Money in and out (agency ledger)")
    total = lambda **m: sum(num(r["amount"]) for r in db.ledger_rows(account_type="agency", **m))
    collected = total(category="trust_cash_in") + total(category="overpayment_cash_held")
    paid_out = total(category="owner_period_payout")
    earned = total(category="commission_income") + total(category="fee_revenue") \
        + total(category="credit_application", bucket="commission")
    by_month = defaultdict(lambda: [0.0, 0.0])
    for r in db.ledger_rows(account_type="agency", bucket="cash"):
        by_month[r["occurred_on"][:7]][0 if num(r["amount"]) >= 0 else 1] += num(r["amount"])
    s.line(f"money in (renter payments and credit held): {money(collected)}")
    s.line(f"money out (owner payouts):                  {money(paid_out)}")
    s.line(f"cash held:                                  {money(collected + paid_out)}")
    s.line(f"agency earnings (commission and fees):      {money(earned)}")
    s.line(f"security deposits held:                     {money(total(category='deposit_held'))}")
    s.line("month       in              out")
    for month in sorted(by_month):
        cash_in, cash_out = by_month[month]
        s.line(f"{month}  {money(cash_in):>14}  {money(cash_out):>14}")
    return s


def signed(r):
    """An agency entry's effect on its bucket: debits reduce it (payouts already carry a minus)."""
    return -num(r["amount"]) if r.get("entry_type") == "debit" else num(r["amount"])


def trust_check(db):
    """The cash in trust, plus advances out to owners and lines held under review, must equal
    what it is owed to: owners, the agency, renters' unused credit and their deposits. Owner
    opening balances are owed without cash behind them."""
    s = Section("trust_check", "Trust cash check")
    if not db.balances:
        s.skipped = "no account balances exported"
        return s
    bucket = lambda b: sum(signed(r) for r in db.ledger_rows(account_type="agency", bucket=b))
    cash = bucket("cash")
    advances = bucket("owner_advances")
    under_review = bucket("under_review")
    held = cash + advances + under_review
    owners = db.balances["owners_net"]
    earnings = bucket("commission")
    deposits = bucket("deposit_liability")
    credit = db.balances["renter_credit"]
    # What the owners' opening balances add to what they are owed: their owner legs
    # (a credit raises the owner's balance, a debit lowers it).
    opening = sum(signed(r) for r in db.ledger_rows(account_type="owner", source_type="owner_opening_balance"))
    expected = owners + earnings + credit + deposits - opening
    s.line(f"owners' net balance:          {money(owners):>14}  (in credit {money(db.balances['owners_in_credit'])}; "
           f"{int(db.balances['owners_owing_count'])} owners owe {money(owners - db.balances['owners_in_credit'])})")
    s.line(f"agency commission and fees:   {money(earnings):>14}")
    s.line(f"renter credit not yet used:   {money(credit):>14}")
    s.line(f"security deposits held:       {money(deposits):>14}")
    s.line(f"less owner opening balances:  {money(-opening):>14}  (owed from before the window, no cash)")
    s.line(f"= cash that should be held:   {money(expected):>14}")
    s.line(f"cash held in the ledger:      {money(cash):>14}")
    if advances or under_review:
        s.line(f"advances out to owners:       {money(advances):>14}")
        s.line(f"lines held under review:      {money(under_review):>14}")
        s.line(f"= held for what is owed:      {money(held):>14}")
    s.line(f"renters owe (open invoices):  {money(db.balances['renters_owed']):>14}")
    if abs(expected - held) > TOLERANCE:
        s.gap("trust cash differs from what it is owed to", held - expected)
    return s


# ─── Raw legacy files ────────────────────────────────────────────────────────


def mapping_sources(section):
    """{target: source column} from a mapping section's columns (first source wins)."""
    sources = {}
    for column, spec in (section.get("columns") or {}).items():
        for m in spec if isinstance(spec, list) else [spec]:
            if isinstance(m, dict) and m.get("target"):
                sources.setdefault(m["target"], column)
    return sources


def pick(header, *candidates):
    """The first candidate column the file has (mapping first, then known names)."""
    for c in candidates:
        if c and c in header:
            return c
    return None


def month(value):
    """'YYYY-MM' of a raw date (ISO or an Excel serial), '' when it isn't a date."""
    d = transform.parse_date(value or "", "auto") or ""
    return d[:7] if len(d) >= 7 and d[:4].isdigit() and d[4] == "-" else ""


def read_raw(path, expected_columns=()):
    """Rows of a raw legacy export: annotation rows above the header are skipped."""
    with contextlib.redirect_stdout(io.StringIO()):
        rows, header = transform.read_csv(path, expected_columns=list(expected_columns) or None)
    return rows, header or []


def load_mapping(path, section):
    if not path or not os.path.exists(path):
        return {}
    with open(path, encoding="utf-8") as f:
        return json.load(f).get(section) or {}


def raw_invoices(rows, header, mapping):
    """One bill per appel of the invoices file: rent and charges × periode, total."""
    src = mapping_sources(mapping)
    dec = mapping.get("invoice_decomposition") or {}
    comps = {c.get("kind"): c for c in (mapping.get("line_items_assembly") or {}).get("components") or []}
    appel = pick(header, src.get("legacy_invoice_id"), "numappel", "numero_appel")
    renter = pick(header, src.get("legacy_renter_id"), "iddem")
    unit = pick(header, src.get("legacy_unit_id"), "idbat")
    period = pick(header, src.get("period_start"), "dateappel", "date_appel")
    rent = pick(header, dec.get("rent_source") or comps.get("rent", {}).get("source"), "monthly_rent", "mntloyer")
    charge = pick(header, dec.get("charge_source") or comps.get("fee", {}).get("source"), "monthly_charge", "mntcharge")
    penalty = pick(header, dec.get("penalty_source") or comps.get("penalty", {}).get("source"), "penalty", "penalite")
    periode = pick(header, dec.get("periode_source") or comps.get("rent", {}).get("multiply_by"), "periode")
    # A decomposition always scales by periode; an assembly only components that say so.
    scaled = bool(dec) or bool(comps.get("rent", {}).get("multiply_by")) or not comps
    total_col = pick(header, src.get("total_amount"))
    bills = []
    for r in rows:
        key = (r.get(appel) or "").strip() if appel else ""
        if not key:
            continue
        p = max(int(num(r.get(periode))) if periode else 1, 1) if scaled else 1
        b = {"appel": key, "renter": (r.get(renter) or "").strip() if renter else "",
             "unit": (r.get(unit) or "").strip() if unit else "", "name": (r.get("nomd") or "").strip(),
             "month": month(r.get(period)) if period else "", "source": "invoices",
             "rent": num(r.get(rent)) * p if rent else 0.0,
             "charges": num(r.get(charge)) * p if charge else 0.0,
             "penalty": num(r.get(penalty)) if penalty else 0.0}
        b["total"] = num(r.get(total_col)) if total_col else b["rent"] + b["charges"] + b["penalty"]
        bills.append(b)
    return bills


def raw_payments(rows, header, mapping):
    """One row per payment of the payments file (a receipt repeated on one appel counts once)."""
    src = mapping_sources(mapping)
    comps = {c.get("kind"): c for c in (mapping.get("line_items_assembly") or {}).get("components") or []}
    appel = pick(header, src.get("legacy_invoice_id"), "numero_appel")
    renter = pick(header, src.get("legacy_renter_id"), "iddem")
    unit = pick(header, src.get("legacy_unit_id"), "idbat")
    receipt = pick(header, src.get("transaction_reference"), "idr")
    paid = pick(header, src.get("amount_paid"), "montant_total_loyer_paye")
    penalty = pick(header, src.get("late_fee_amount"), "mntpenalite")
    period = pick(header, src.get("invoice_period_start"), src.get("due_date"), "date_appel")
    rent_due = pick(header, comps.get("rent", {}).get("source"), "mntloyer")
    charge_due = pick(header, comps.get("fee", {}).get("source"), "mntcharge")
    periode = pick(header, comps.get("rent", {}).get("multiply_by"), "periode")
    out, seen, repeats = [], set(), 0
    for r in rows:
        key = (r.get(appel) or "").strip() if appel else ""
        ref = ((r.get(receipt) or "").strip() if receipt else "", key)
        if ref[0] and ref in seen:
            repeats += 1
            continue
        seen.add(ref)
        p = max(int(num(r.get(periode))) if periode else 1, 1)
        out.append({"appel": key, "renter": (r.get(renter) or "").strip() if renter else "",
                    "unit": (r.get(unit) or "").strip() if unit else "", "name": (r.get("nomd") or "").strip(),
                    "month": month(r.get(period)) if period else "",
                    "paid": num(r.get(paid)) if paid else 0.0,
                    "rent_paid": num(r.get("montantr")), "charges_paid": num(r.get("chargelocr")),
                    "penalty_paid": num(r.get(penalty)) if penalty else 0.0,
                    "rent_billed": num(r.get(rent_due)) * p if rent_due else 0.0,
                    "charges_billed": num(r.get(charge_due)) * p if charge_due else 0.0})
    return out, repeats


def raw_renter_balances(rows, header, mapping):
    src = mapping_sources(mapping)
    renter = pick(header, src.get("legacy_renter_id"), "iddem", "id_locataire")
    balance = pick(header, src.get("balance"), "montant_reste")
    name = pick(header, "nomd", "nom_locataire")
    return [{"renter": (r.get(renter) or "").strip() if renter else "",
             "name": (r.get(name) or "").strip() if name else "",
             "balance": num(r.get(balance)) if balance else 0.0} for r in rows]


def raw_owner_balances(rows, header, mapping):
    """Each owner's opening balance as the owner leg posts it (a credit is positive)."""
    columns = mapping.get("columns") or {}
    src = mapping_sources(mapping)
    owner = pick(header, src.get("legacy_owner_id"), "idpro")
    balance = pick(header, src.get("balance"), "solde")
    spec = columns.get(balance) or {}
    scale = num((spec[0] if isinstance(spec, list) else spec).get("scale", 1)) if balance in columns else -1.0
    name = pick(header, src.get("notes"), "nomp", "Propriétaire")
    # The emitted balance is balance × scale; a negative one is credited to the owner.
    return [{"owner": (r.get(owner) or "").strip() if owner else "",
             "name": (r.get(name) or "").strip() if name else "",
             "balance": -num(r.get(balance)) * scale if balance else 0.0} for r in rows]


def commission_rates(rows):
    """{(legacy renter id, legacy unit id): rental commission rate %} from the hierarchy file."""
    rates = {}
    for r in rows:
        key = ((r.get("legacy_renter_id") or "").strip(), (r.get("legacy_unit_id") or "").strip())
        rate = (r.get("rental_commission_rate") or "").strip()
        if key[0] and rate:
            rates[key] = num(rate)
    return rates


class RawFiles:
    """The agency's raw legacy files, read through their mappings."""

    def __init__(self, bills=None, payments=None, renter_balances=None, owner_balances=None,
                 rates=None, notes=None, transformed_ids=()):
        self.bills = bills or []
        self.payments = payments
        self.renter_balances = renter_balances
        self.owner_balances = owner_balances
        self.rates = rates
        self.notes = notes or []
        self.transformed_ids = set(transformed_ids)
        self.invoice_months = sorted({b["month"] for b in self.bills if b["month"]})
        # Bills of appels the invoices file misses, from the payments file's own columns.
        known = {b["appel"] for b in self.bills}
        self.all_bills = {b["appel"]: b for b in reversed(self.bills)}
        for p in self.payments or []:
            if p["appel"] and p["appel"] not in known:
                known.add(p["appel"])
                self.all_bills[p["appel"]] = {
                    "appel": p["appel"], "renter": p["renter"], "unit": p["unit"], "name": p["name"],
                    "month": p["month"], "source": "payments", "rent": p["rent_billed"],
                    "charges": p["charges_billed"], "penalty": 0.0,
                    "total": p["rent_billed"] + p["charges_billed"]}
        self.names = {}
        for b in list(self.all_bills.values()) + (self.renter_balances or []):
            if b["renter"] and b["name"]:
                self.names.setdefault(b["renter"], b["name"])

    @property
    def last_month(self):
        return self.invoice_months[-1] if self.invoice_months else ""


def find_raw_file(examples_dir, kind, given=None):
    """The raw file to read: the one given, else the single match of the kind's patterns."""
    if given:
        return given, None
    matches = sorted({m for pattern in RAW_FILES[kind][0] for m in glob.glob(os.path.join(examples_dir, pattern))
                      if "premier" not in os.path.basename(m).lower()})  # first payments are not the payments file
    if len(matches) > 1:
        return None, f"several {kind.replace('_', ' ')} files match ({', '.join(os.path.basename(m) for m in matches)})"
    return (matches[0], None) if matches else (None, None)


def find_mapping(examples_dir, kind, given=None):
    if given:
        return given
    for name in RAW_FILES[kind][1]:
        path = os.path.normpath(os.path.join(examples_dir, name))
        if os.path.exists(path):
            return path
    return None


def load_raw_files(examples_dir, paths=None):
    """Read the raw files (paths: {kind: file, kind + '_config': mapping}, any may be missing)."""
    paths = paths or {}
    loaded, notes = {}, []
    for kind in RAW_FILES:
        path, problem = find_raw_file(examples_dir, kind, paths.get(kind))
        if problem:
            notes.append(f"{problem}: set its path")
        if not path or not os.path.exists(path):
            continue
        mapping = load_mapping(find_mapping(examples_dir, kind, paths.get(kind + "_config")), RAW_SECTIONS.get(kind, ""))
        rows, header = read_raw(path, mapping.get("columns", {}).keys())
        notes.append(f"{kind.replace('_', ' ')}: {os.path.basename(path)} ({len(rows)} rows)")
        loaded[kind] = (rows, header, mapping)
    raw = {"notes": notes}
    if "invoices" in loaded:
        raw["bills"] = raw_invoices(*loaded["invoices"])
    if "payments" in loaded:
        raw["payments"], repeats = raw_payments(*loaded["payments"])
        if repeats:
            notes.append(f"payments: {repeats} rows repeat a receipt on the same appel and are counted once")
    if "renter_balances" in loaded:
        raw["renter_balances"] = raw_renter_balances(*loaded["renter_balances"])
    if "owner_balances" in loaded:
        raw["owner_balances"] = raw_owner_balances(*loaded["owner_balances"])
    if "hierarchy" in loaded:
        raw["rates"] = commission_rates(loaded["hierarchy"][0])
    # Invoices created from the transformed files (first payments) are from the files too.
    ids = set()
    for key in ("invoices", "renter_payments", "first_payments"):
        path = os.path.join(examples_dir, FILES[key])
        if os.path.exists(path):
            ids |= {(r.get("legacy_invoice_id") or "").strip() for r in read_rows(path)}
    raw["transformed_ids"] = ids - {""}
    return RawFiles(**raw)


class Differences:
    """Every raw-file difference, one row each, for the CSV and the per-renter examples."""

    COLUMNS = ["check", "legacy_renter_id", "renter_name", "appel", "period", "item",
               "file_amount", "database_amount", "difference", "note"]

    def __init__(self):
        self.rows = []

    def add(self, check, renter, name, appel="", period="", item="", file_amount=0.0, db_amount=0.0, note=""):
        row = {"check": check, "legacy_renter_id": renter, "renter_name": name, "appel": appel,
               "period": period, "item": item, "file_amount": file_amount, "database_amount": db_amount,
               "difference": db_amount - file_amount, "note": note}
        self.rows.append(row)
        return row

    def write(self, path):
        os.makedirs(os.path.dirname(os.path.abspath(path)), exist_ok=True)
        with open(path, "w", encoding="utf-8", newline="") as f:
            w = csv.DictWriter(f, fieldnames=self.COLUMNS)
            w.writeheader()
            for r in self.rows:
                w.writerow({k: (f"{r[k]:.0f}" if isinstance(r[k], float) else r[k]) for k in self.COLUMNS})


def by_renter(rows):
    """Examples grouped by renter, largest difference first."""
    groups = defaultdict(list)
    for r in rows:
        groups[(r["legacy_renter_id"], r["renter_name"])].append(r)
    ordered = sorted(groups.items(), key=lambda kv: -abs(sum(r["difference"] for r in kv[1])))
    out = []
    for (renter, name), rs in ordered:
        appels = ", ".join(f"{r['appel'] or r['period'] or r['item']} {money(r['difference'])}" for r in rs[:3])
        more = f" (+{len(rs) - 3} more)" if len(rs) > 3 else ""
        out.append(f"renter {renter or '?'} {name}: {len(rs)} × {money(sum(r['difference'] for r in rs))} — {appels}{more}")
    return out


def raw_gap(section, text, rows):
    if rows:
        section.gap(f"{len(rows)} {text}", sum(r["difference"] for r in rows), by_renter(rows))


def _renter(raw, bill, inv):
    renter = bill.get("renter") or (inv or {}).get("legacy_renter_id", "")
    return renter, raw.names.get(renter) or (inv or {}).get("renter_name", "") or bill.get("name", "")


def _db_invoices(db):
    """{legacy id: invoice detail row} (the first when a legacy id is shared)."""
    out = {}
    for r in db.invoice_detail or []:
        if r["legacy_id"]:
            out.setdefault(r["legacy_id"], r)
    return out


def check_raw_billed(raw, db, diffs):
    s = Section("raw_billed", "Raw files: amounts billed per appel")
    invoices = _db_invoices(db)
    bills = [b for b in raw.all_bills.values() if b["appel"] in invoices]
    from_payments = sum(1 for b in raw.all_bills.values() if b["source"] == "payments")
    s.line(f"file: {len(raw.all_bills)} appels ({from_payments} only in the payments file), "
           f"rent {money(sum(b['rent'] for b in raw.all_bills.values()))}, "
           f"charges {money(sum(b['charges'] for b in raw.all_bills.values()))}")
    s.line(f"in the database: {len(bills)}, rent {money(sum(num(invoices[b['appel']]['rent_billed']) for b in bills))}, "
           f"charges {money(sum(num(invoices[b['appel']]['charges_billed']) for b in bills))}")
    found = {"rent": [], "charges": [], "total": []}
    for b in bills:
        inv = invoices[b["appel"]]
        renter, name = _renter(raw, b, inv)
        for item, db_field in (("rent", "rent_billed"), ("charges", "charges_billed"), ("total", "total")):
            if abs(num(inv[db_field]) - b[item]) > TOLERANCE:
                found[item].append(diffs.add("billed", renter, name, b["appel"], b["month"], item, b[item],
                                             num(inv[db_field]), f"from the {b['source']} file"))
    raw_gap(s, "appels have a different rent billed (rent × periode)", found["rent"])
    raw_gap(s, "appels have different charges billed (charges × periode vs the fee lines)", found["charges"])
    raw_gap(s, "appels have a different invoice total", found["total"])
    return s


def _payments_by_appel(raw):
    paid = defaultdict(lambda: defaultdict(float))
    info = {}
    for p in raw.payments or []:
        if not p["appel"]:
            continue
        for k in ("paid", "rent_paid", "charges_paid", "penalty_paid"):
            paid[p["appel"]][k] += p[k]
        info.setdefault(p["appel"], p)
    return paid, info


def check_raw_paid(raw, db, diffs):
    s = Section("raw_paid", "Raw files: amounts paid per appel (applied + credit created)")
    if raw.payments is None:
        s.skipped = "no raw payments file"
        return s
    invoices = _db_invoices(db)
    paid, info = _payments_by_appel(raw)
    found = [k for k in paid if k in invoices]
    no_appel = [p for p in raw.payments if not p["appel"]]
    split = [p for p in raw.payments
             if abs(p["paid"] - (p["rent_paid"] + p["charges_paid"] + p["penalty_paid"])) > TOLERANCE]
    s.line(f"file: {len(raw.payments)} payments on {len(paid)} appels, {money(sum(v['paid'] for v in paid.values()))}")
    if no_appel:
        s.line(f"not counted: {len(no_appel)} payments with no appel ({money(sum(p['paid'] for p in no_appel))})")
    if split:
        s.line(f"note: {len(split)} payments where total paid ≠ rent + charges + penalty paid "
               f"({money(sum(p['paid'] - p['rent_paid'] - p['charges_paid'] - p['penalty_paid'] for p in split))})")
    applied = sum(num(invoices[k]["applied"]) for k in found)
    credit = sum(num(invoices[k]["credit_created"]) for k in found)
    s.line(f"database on {len(found)} of those appels: applied {money(applied)}, overpaid into renter credit "
           f"{money(credit)}, applied from earlier credit {money(sum(num(invoices[k]['credit_applied']) for k in found))}")
    different = []
    for k in found:
        inv = invoices[k]
        db_paid = num(inv["applied"]) + num(inv["credit_created"])
        if abs(db_paid - paid[k]["paid"]) > TOLERANCE:
            renter, name = _renter(raw, info[k], inv)
            note = f"applied {money(num(inv['applied']))} + credit created {money(num(inv['credit_created']))}"
            different.append(diffs.add("paid", renter, name, k, info[k]["month"], "paid", paid[k]["paid"], db_paid, note))
    raw_gap(s, "appels: paid in the file differs from applied + credit created", different)
    return s


def check_raw_rent_and_charges(raw, db, diffs):
    s = Section("raw_rent_charges", "Raw files: rent and charges paid per appel (ledger shares of the payments applied)")
    if raw.payments is None:
        s.skipped = "no raw payments file"
        return s
    invoices = _db_invoices(db)
    paid, info = _payments_by_appel(raw)
    found = [k for k in paid if k in invoices and invoices[k]["billing_role"] != "opening_balance"]
    s.line(f"file on {len(found)} appels in the database: rent paid {money(sum(paid[k]['rent_paid'] for k in found))}, "
           f"charges and penalties paid {money(sum(paid[k]['charges_paid'] + paid[k]['penalty_paid'] for k in found))}")
    s.line(f"ledger: rent share (owner + commission) {money(sum(num(invoices[k]['rent_collected']) for k in found))}, "
           f"fee revenue {money(sum(num(invoices[k]['fees_collected']) for k in found))} "
           "(an overpayment held as renter credit is not split)")
    rent, charges = [], []
    for k in found:
        inv = invoices[k]
        renter, name = _renter(raw, info[k], inv)
        note = f"credit created {money(num(inv['credit_created']))}" if num(inv["credit_created"]) else ""
        if abs(num(inv["rent_collected"]) - paid[k]["rent_paid"]) > TOLERANCE:
            rent.append(diffs.add("rent_paid", renter, name, k, info[k]["month"], "rent",
                                  paid[k]["rent_paid"], num(inv["rent_collected"]), note))
        file_charges = paid[k]["charges_paid"] + paid[k]["penalty_paid"]
        if abs(num(inv["fees_collected"]) - file_charges) > TOLERANCE:
            charges.append(diffs.add("charges_paid", renter, name, k, info[k]["month"], "charges and penalty",
                                     file_charges, num(inv["fees_collected"]), note))
    raw_gap(s, "appels: rent paid differs from the rent share in the ledger", rent)
    raw_gap(s, "appels: charges and penalties paid differ from the fee revenue in the ledger", charges)
    return s


def check_raw_commission(raw, db, diffs):
    s = Section("raw_commission", "Raw files: commission per appel (hierarchy rate × rent share recorded)")
    if raw.rates is None:
        s.skipped = "no hierarchy file"
        return s
    invoices = _db_invoices(db)
    expected_total, posted_total, no_rate, different = 0.0, 0.0, [], []
    for k, b in raw.all_bills.items():
        inv = invoices.get(k)
        if not inv or num(inv["rent_collected"]) == 0:
            continue
        rate = raw.rates.get((b["renter"], b["unit"]))
        renter, name = _renter(raw, b, inv)
        if rate is None:
            no_rate.append(k)
            continue
        expected = num(inv["rent_collected"]) * rate / 100
        posted = num(inv["commission"])
        expected_total += expected
        posted_total += posted
        # Commission is rounded per allocation.
        if abs(posted - expected) > max(TOLERANCE, num(inv.get("allocations"))):
            different.append(diffs.add("commission", renter, name, k, b["month"], "commission", expected, posted,
                                       f"rate {rate:g}% of {money(num(inv['rent_collected']))}"))
    s.line(f"expected {money(expected_total)}, posted {money(posted_total)}")
    if no_rate:
        s.line(f"not checked: {len(no_rate)} appels whose renter and unit have no rate in the hierarchy "
               f"({', '.join(no_rate[:5])})")
    raw_gap(s, "appels have a commission that differs from the rate", different)
    return s


def check_raw_opening_balances(raw, db, diffs):
    s = Section("raw_opening", "Raw files: opening balances per renter and owner")
    if raw.renter_balances is None and raw.owner_balances is None:
        s.skipped = "no renter or owner opening-balance file"
        return s
    if raw.renter_balances is not None:
        owed, credit = defaultdict(float), defaultdict(float)
        for r in raw.renter_balances:
            (owed if r["balance"] > 0 else credit)[r["renter"]] += abs(r["balance"])
        db_owed, db_credit, names = defaultdict(float), defaultdict(float), {}
        for r in db.invoice_detail or []:
            if r["billing_role"] == "opening_balance":
                db_owed[r["legacy_renter_id"]] += num(r["total"])
                names.setdefault(r["legacy_renter_id"], r["renter_name"])
        for r in db.renter_opening_credits:
            db_credit[r["legacy_renter_id"]] += num(r["amount"])
            names.setdefault(r["legacy_renter_id"], r["renter_name"])
        s.line(f"renters, file: owed {money(sum(owed.values()))} by {sum(1 for v in owed.values() if v)}, "
               f"credit {money(sum(credit.values()))} for {sum(1 for v in credit.values() if v)}")
        s.line(f"renters, database: opening-balance invoices {money(sum(db_owed.values()))}, "
               f"opening credit {money(sum(db_credit.values()))}")
        for label, item, file_side, db_side in (("owed balances differ from the opening-balance invoices", "owed", owed, db_owed),
                                                ("credit balances differ from the opening credit", "credit", credit, db_credit)):
            rows = []
            for renter in sorted(set(file_side) | set(db_side)):
                if abs(db_side[renter] - file_side[renter]) > TOLERANCE:
                    rows.append(diffs.add("renter_opening", renter, raw.names.get(renter) or names.get(renter, ""),
                                          item=item, file_amount=file_side[renter], db_amount=db_side[renter]))
            if rows:
                s.gap(f"{len(rows)} renters: {label}", sum(r["difference"] for r in rows), by_renter(rows))
    if raw.owner_balances is not None:
        if db.owner_opening is None:
            s.line("owners: no owner opening export")
            return s
        file_side, db_side, names = defaultdict(float), defaultdict(float), {}
        for r in raw.owner_balances:
            if r["balance"]:
                file_side[r["owner"]] += r["balance"]
                names.setdefault(r["owner"], r["name"])
        for r in db.owner_opening:
            db_side[r["legacy_owner_id"]] += num(r["amount"])
            names.setdefault(r["legacy_owner_id"], r["owner_name"])
        s.line(f"owners, file: {len(file_side)} non-zero, net {money(sum(file_side.values()))} (owed to owners +)")
        s.line(f"owners, database: {len(db_side)} with an opening entry, net {money(sum(db_side.values()))}")
        rows = []
        for owner in sorted(set(file_side) | set(db_side)):
            if abs(db_side[owner] - file_side[owner]) > TOLERANCE:
                row = diffs.add("owner_opening", "", "", item="owner balance",
                                file_amount=file_side[owner], db_amount=db_side[owner],
                                note=f"owner {owner} {names.get(owner, '')}".strip())
                rows.append(row)
        if rows:
            s.gap(f"{len(rows)} owners have a different opening balance", sum(r["difference"] for r in rows),
                  [f"{r['note']}: file {money(r['file_amount'])}, database {money(r['database_amount'])}" for r in rows])
    return s


def check_raw_not_in_files(raw, db, diffs, reconcile_to=""):
    s = Section("raw_not_in_files", "Raw files: invoices in the database with no row in the files")
    known = set(raw.all_bills) | raw.transformed_ids
    last = raw.last_month
    bound = reconcile_to or last
    s.line(f"last month in the invoices file: {last or '?'}"
           + (f"; gap-filled invoices accepted up to {reconcile_to}" if reconcile_to else ""))
    unknown_id, after, filled = [], [], []
    for r in db.invoice_detail or []:
        if r["billing_role"] == "opening_balance" or (r["legacy_id"] and r["legacy_id"] in known):
            continue
        period = (r["period_start"] or "")[:7]
        note = f"{r['billing_role'] or 'no role'}, period {r['period_start'] or '?'}"
        if last and period > last:
            note += f", after the invoices file's last month {last}"
        row = diffs.add("not_in_files", r["legacy_renter_id"], r["renter_name"], r["legacy_id"], period,
                        "invoice", 0.0, num(r["total"]), note)
        if r["legacy_id"]:
            unknown_id.append(row)
        elif bound and period > bound:
            after.append(row)
        else:
            row["note"] += ", gap-filled"
            filled.append(row)
    if filled:
        s.line(f"gap-filled by MAAGI up to {bound or 'now'}: {len(filled)} invoices, {money(sum(r['difference'] for r in filled))}")
    raw_gap(s, "invoices carry a legacy id that is in none of the files", unknown_id)
    raw_gap(s, f"invoices created by MAAGI for a period after {bound}", after)
    return s


def check_raw_missing(raw, db, diffs):
    s = Section("raw_missing", "Raw files: appels missing from the database")
    invoices = _db_invoices(db)
    missing = []
    for k, b in raw.all_bills.items():
        if k not in invoices:
            renter, name = _renter(raw, b, None)
            missing.append(diffs.add("missing", renter, name, k, b["month"], "invoice", b["total"], 0.0,
                                     f"from the {b['source']} file"))
    s.line(f"{len(raw.all_bills) - len(missing)} of {len(raw.all_bills)} appels are in the database")
    raw_gap(s, "appels are not in the database", missing)
    return s


def check_raw_charges_lost(raw, db, diffs):
    s = Section("raw_charges_lost", "Raw files: charges billed in the files with no charge line in the database")
    invoices = _db_invoices(db)
    lost = []
    for k, b in raw.all_bills.items():
        inv = invoices.get(k)
        if inv and b["charges"] > TOLERANCE and int(num(inv["charge_lines"])) == 0:
            renter, name = _renter(raw, b, inv)
            lost.append(diffs.add("charges_lost", renter, name, k, b["month"], "charges", b["charges"], 0.0,
                                  f"from the {b['source']} file"))
    s.line(f"appels with charges in the files: {sum(1 for b in raw.all_bills.values() if b['charges'] > TOLERANCE)}")
    raw_gap(s, "invoices have charges in the files but no fee line", lost)
    return s


def raw_file_checks(raw, db, reconcile_to=""):
    """The raw-file sections, and the differences they found."""
    diffs = Differences()
    if db.invoice_detail is None:
        s = Section("raw_files", "Raw files")
        s.skipped = "no invoice_detail export (re-run reconcile-import.sh)"
        return [s], diffs
    if not raw.all_bills and raw.payments is None:
        s = Section("raw_files", "Raw files")
        s.skipped = "no raw invoices or payments file" + (f" ({'; '.join(raw.notes)})" if raw.notes else "")
        return [s], diffs
    head = Section("raw_files", "Raw files")
    for note in raw.notes:
        head.line(note)
    sections = [head]
    for check in (check_raw_billed, check_raw_paid, check_raw_rent_and_charges, check_raw_commission,
                  check_raw_opening_balances, check_raw_missing, check_raw_charges_lost):
        sections.append(check(raw, db, diffs))
    sections.append(check_raw_not_in_files(raw, db, diffs, reconcile_to))
    return sections, diffs


def run(examples_dir, db, raw=None, reconcile_to="", diffs=None):
    """All sections. The raw-file differences are added to *diffs* when one is given."""
    sections = [import_jobs(db)]
    checks = [
        ("invoices", check_invoices),
        ("renter_opening_balances", check_renter_opening_balances),
        ("renter_payments", lambda r, d: check_payments("renter_payments", "Renter payments", r, d)),
        ("first_payments", lambda r, d: check_payments("first_payments", "First payments", r, d)),
        ("owner_disbursements", check_owner_disbursements),
        ("owner_opening_balances", check_owner_opening_balances),
        ("expenses", check_expenses),
    ]
    imported_files = {j["file_name"] for j in db.jobs}
    for key, check in checks:
        path = os.path.join(examples_dir, FILES[key])
        alternate = os.path.join(examples_dir, ALTERNATE_FILES.get(key, FILES[key]))
        if os.path.exists(alternate):
            path = alternate
        if not os.path.exists(path):
            s = Section(key, key.replace("_", " ").capitalize())
            s.skipped = f"no {FILES[key]}"
            sections.append(s)
            continue
        s = check(read_rows(path), db)
        if os.path.basename(path) not in imported_files:
            s.line("note: no import job for this file name since the reference job; it may not have been imported")
        sections.append(s)
    sections.append(money_flow(db))
    sections.append(trust_check(db))
    raw_sections, raw_diffs = raw_file_checks(raw or load_raw_files(examples_dir), db, reconcile_to)
    sections += raw_sections
    if diffs is not None:
        diffs.rows += raw_diffs.rows
    return sections


def render(sections, out=None):
    out = out or sys.stdout
    for s in sections:
        print(f"\n## {s.title}", file=out)
        if s.skipped:
            print(f"  skipped: {s.skipped}", file=out)
            continue
        for line in s.lines:
            print(f"  {line}", file=out)
        for g in s.gaps:
            amount = f"  ({money(g['amount'])})" if g["amount"] else ""
            print(f"  GAP {g['text']}{amount}", file=out)
            for e in g["examples"]:
                print(f"      e.g. {e}", file=out)
    gaps = sum(len(s.gaps) for s in sections if s.name != "import_jobs")
    print(f"\n{gaps} gap(s) outside the import job errors.", file=out)
    return gaps


def _md(text):
    """Text safe inside a Markdown table cell."""
    return str(text).replace("|", "\\|").replace("\n", " ")


def differences_markdown(rows):
    """The raw-file differences as Markdown: one table per renter, largest difference first."""
    if not rows:
        return "No differences between the database and the raw files.\n"
    groups = defaultdict(list)
    for r in rows:
        groups[(r["legacy_renter_id"], r["renter_name"])].append(r)
    ordered = sorted(groups.items(), key=lambda kv: -abs(sum(num(r["difference"]) for r in kv[1])))
    out = []
    for (renter, name), rs in ordered:
        total = sum(num(r["difference"]) for r in rs)
        out.append(f"### {_md(name or 'Unknown renter')} ({_md(renter or '?')}): {len(rs)} difference(s), {money(total)}\n")
        out.append("| Check | Appel | Period | Item | Files | Database | Difference | Note |")
        out.append("|---|---|---|---|--:|--:|--:|---|")
        for r in rs:
            out.append(f"| {_md(r['check'])} | {_md(r['appel'])} | {_md(r['period'])} | {_md(r['item'])} | "
                       f"{money(num(r['file_amount']))} | {money(num(r['database_amount']))} | "
                       f"{money(num(r['difference']))} | {_md(r['note'])} |")
        out.append("")
    return "\n".join(out)


def render_markdown(sections, diffs, title):
    """The whole report as a Markdown document: the sections, then every raw-file difference."""
    gaps = sum(len(s.gaps) for s in sections if s.name != "import_jobs")
    out = [f"# {title}\n",
           f"- Generated: {datetime.now().strftime('%Y-%m-%d %H:%M')}",
           f"- Gaps outside the import job errors: **{gaps}**",
           f"- Raw-file differences: **{len(diffs.rows)}**\n"]
    for s in sections:
        out.append(f"## {_md(s.title)}\n")
        if s.skipped:
            out.append(f"Skipped: {s.skipped}\n")
            continue
        if s.name == "import_jobs" and s.lines:
            out += ["```", *s.lines, "```"]  # aligned columns
        else:
            out += [f"- {line}" for line in s.lines]
        for g in s.gaps:
            amount = f" ({money(g['amount'])})" if g["amount"] else ""
            out.append(f"- **Gap:** {g['text']}{amount}")
            out += [f"  - {e}" for e in g["examples"]]
        out.append("")
    out.append("## Raw-file differences by renter\n")
    out.append(differences_markdown(diffs.rows))
    return "\n".join(out)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--examples-dir", required=True, help="the tenant's examples dir (examples/<tenant>)")
    ap.add_argument("--db-dir", required=True, help="dir with the database exports from reconcile-import.sh")
    ap.add_argument("--json-out", help="also write the report as JSON to this file")
    ap.add_argument("--md-out", help="also write the report and every raw-file difference as Markdown to this file")
    ap.add_argument("--title", default="", help="title of the Markdown report (default: the examples dir name)")
    ap.add_argument("--strict", action="store_true", help="exit 1 when any section has a gap")
    ap.add_argument("--raw-diff-csv", help="write every raw-file difference to this CSV")
    ap.add_argument("--reconcile-to", default="", help="last month MAAGI gap-filled, YYYY-MM "
                    "(default: the last month of the raw invoices file)")
    for kind in RAW_FILES:
        flag = kind.replace("_", "-")
        ap.add_argument(f"--raw-{flag}", dest=kind, help=f"raw {kind.replace('_', ' ')} file "
                        f"(default: the examples dir file matching {' or '.join(RAW_FILES[kind][0])})")
        if RAW_FILES[kind][1]:
            ap.add_argument(f"--raw-{flag}-config", dest=kind + "_config",
                            help=f"its mapping (default {RAW_FILES[kind][1][0]})")
    args = ap.parse_args(argv)

    raw_paths = {k: v for k, v in vars(args).items() if k.split("_config")[0] in RAW_FILES and v}
    diffs = Differences()
    sections = run(args.examples_dir, Database(args.db_dir), load_raw_files(args.examples_dir, raw_paths),
                   args.reconcile_to, diffs)
    gaps = render(sections)
    if args.raw_diff_csv:
        diffs.write(args.raw_diff_csv)
        print(f"{len(diffs.rows)} raw-file difference(s) written to {args.raw_diff_csv}")
    if args.json_out:
        with open(args.json_out, "w", encoding="utf-8") as f:
            json.dump([s.as_dict() for s in sections], f, indent=2, ensure_ascii=False)
    if args.md_out:
        title = args.title or f"Import check: {os.path.basename(os.path.normpath(args.examples_dir))}"
        os.makedirs(os.path.dirname(os.path.abspath(args.md_out)), exist_ok=True)
        with open(args.md_out, "w", encoding="utf-8") as f:
            f.write(render_markdown(sections, diffs, title))
        print(f"Report written to {args.md_out}")
    return 1 if args.strict and gaps else 0


if __name__ == "__main__":
    sys.exit(main())
