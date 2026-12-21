#!/usr/bin/env python3
"""Split a legacy owner-statement line file into MAAGI import files.

Every line that takes money from an owner's share is classified by purpose,
cost category, who funded it, how it was paid and to whom, using rule files:
the platform rules, the country's vocabulary and, optionally, the agency's own
wording (configs/reference/statement_line_rules). Earlier rules win; agency
rules come first, then country, then platform.

Each line goes to exactly one output:

  expenses.csv          owner costs, refunds to renters, payments made for the
                        owner (such as the owner's own rent), money kept back
                        for future repairs and charges (expenses import; a cost
                        funded by an agency advance is marked
                        funded_by=agency_advance)
  owner_payouts.csv     payouts to the owner or someone they designated,
                        including cash advances settled on the statement
                        (owner_disbursements import)
  advances.csv          paybacks of loans made outside a statement
                        (owner_advances import: the loan and its recovery)
  review_items.csv      lines the rules can't settle (review_items import)
  skipped.csv           agency charges (MAAGI computes commission) and
                        zero amounts, with the reason

When the export has an expense category column (categorie_depense), a known
category settles the line's purpose; the description still gives the cost
category, the channel and the recipient. Lines with no category, an unknown one
or "autre" are classified from their description alone.

A line goes to review when no rule matches, when rules for different purposes
conflict, when it names a date before the import period, or when its
statement's lines don't add up to the statement total (with --statements).
Names on lines never become vendors: they are kept as the recipient name.

Usage:
  split_statement_lines.py --input 03-Depenses.csv --output-dir out/ \\
      --country CI [--agency-rules agency.json] [--period-start 2026-01-01] \\
      [--statements 04-Reversements.csv --statement-id-col 2 --statement-total-col 9] \\
      [--skip-rows 2] [--currency XOF] [--col-category categorie_depense]

Input columns (KCRA statement-line export): idpro (owner), idreleve
(statement), datereleve (statement date), idsavedep (line id), libelle
(description), montant (amount), categorie_depense (expense category, optional). Override with --col-* flags.
"""

import argparse
import csv
import io
import json
import os
import re
import sys
import unicodedata
from collections import defaultdict

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from transform import read_text  # noqa: E402

HERE = os.path.dirname(os.path.abspath(__file__))
DEFAULT_RULES_DIR = os.path.normpath(os.path.join(HERE, "..", "..", "configs", "reference", "statement_line_rules"))

OWNER_SHARE_PURPOSES = {"owner_cost", "paid_on_owner_behalf", "renter_refund", "reserve_held"}
# rent_line ("Loyer …") is a hint, never an output purpose: owners don't collect
# rent, so a rent line on their statement is their own rent paid for them, rent
# the agency advanced, or, with a cost named, what that rent paid for.
SINGLE_PURPOSES = ("rent_line", "paid_on_owner_behalf", "payout")

MONTHS_FR = {"janvier": 1, "fevrier": 2, "février": 2, "mars": 3, "avril": 4, "mai": 5, "juin": 6, "juillet": 7,
             "aout": 8, "août": 8, "septembre": 9, "octobre": 10, "novembre": 11, "decembre": 12, "décembre": 12}
DATE_IN_TEXT = re.compile(r"(\d{1,2})\s+(" + "|".join(MONTHS_FR) + r")\s+(\d{4})", re.I)


# ─── Rules ────────────────────────────────────────────────────────────────────

def _load(path):
    with open(path, encoding="utf-8") as f:
        return json.load(f)


def load_rules(rules_dir=DEFAULT_RULES_DIR, country=None, agency_path=None):
    """Merge agency, country and platform rules; earlier entries win."""
    layers = []
    if agency_path:
        layers.append(_load(agency_path))
    if country:
        cpath = os.path.join(rules_dir, "country", f"{country.upper()}.json")
        if os.path.exists(cpath):
            layers.append(_load(cpath))
    layers.append(_load(os.path.join(rules_dir, "platform.json")))

    merged = {"purposes": [], "categories": [], "channels": [], "advance_funding_patterns": [], "third_party_patterns": [],
              "source_categories": []}
    for layer in layers:
        for key in ("purposes", "categories", "channels", "source_categories"):
            merged[key].extend(layer.get(key, []))
        for key in ("advance_funding_patterns", "third_party_patterns"):
            merged[key].extend(layer.get(key, []))
    compiled = {
        "purposes": [(e["purpose"], [re.compile(p, re.I) for p in e["patterns"]]) for e in merged["purposes"]],
        "categories": [(e["category"], [re.compile(p, re.I) for p in e["patterns"]]) for e in merged["categories"]],
        "channels": [(e["channel"], [re.compile(p, re.I) for p in e["patterns"]]) for e in merged["channels"]],
        "advance": [re.compile(p, re.I) for p in merged["advance_funding_patterns"]],
        "third_party": [re.compile(p, re.I) for p in merged["third_party_patterns"]],
        "source_categories": [
            ({_label(label) for label in e["labels"]},
             [re.compile(p, re.I) for p in e.get("when_description", [])], e)
            for e in merged["source_categories"]],
    }
    return compiled


def _source_category(rules, source_category, text):
    """The first entry naming this category whose description patterns, if any, match."""
    label = _label(source_category)
    if not label:
        return None
    return next((e for labels, pats, e in rules["source_categories"]
                 if label in labels and (not pats or _any(pats, text))), None)


def _label(text):
    """Category labels compare without case, accents or extra spaces."""
    plain = unicodedata.normalize("NFKD", text or "").encode("ascii", "ignore").decode()
    return " ".join(plain.lower().split())


def _any(patterns, text):
    return any(p.search(text) for p in patterns)


def _strip_advance(text):
    return re.sub(r"^\s*avance\s*(\(|:|-)?\s*|\bavance\s+(à|a)\s+", "", text, flags=re.I).strip(" ()")


def classify(description, rules, source_category=""):
    """Classify one line. Returns a dict with purpose (or 'review'), category,
    funded_by, channel, recipient_type and, for review, reason + detail. A known
    source_category (the export's own expense category) settles the purpose."""
    text = (description or "").strip()
    funded = "agency_advance" if _any(rules["advance"], text) else "owner_funds"
    body = _strip_advance(text) if funded == "agency_advance" else text

    hits = [purpose for purpose, pats in rules["purposes"] if _any(pats, body)]
    category = next((cat for cat, pats in rules["categories"] if _any(pats, body)), "")
    channel = next((ch for ch, pats in rules["channels"] if _any(pats, text)), "")
    third_party = _any(rules["third_party"], text)

    out = {"purpose": "", "category": category, "funded_by": funded, "channel": channel,
           "recipient_type": "", "reason": "", "reason_detail": ""}

    known = _source_category(rules, source_category, text)
    if known:
        out["purpose"] = known["purpose"]
        out["category"] = category or known.get("category", "")
        out["funded_by"] = known.get("funded_by", funded)
        return _recipient(out, third_party)

    for strong in ("agency_charge", "advance_recovery", "renter_refund", "reserve_held"):
        if strong in hits:
            out["purpose"] = strong
            break
    if not out["purpose"]:
        singles = [h for h in SINGLE_PURPOSES if h in hits]
        if "payout" in singles and category:
            # A transfer naming a cost (e.g. "Transfert WAVE ... (Ramassage ordures)")
            # pays a vendor; it is a cost, not a payout.
            singles.remove("payout")
        if "rent_line" in singles and category:
            # "Loyer Fév 26 … (Travaux plomberie)": the rent paid for the works.
            singles.remove("rent_line")
        if len(singles) > 1:
            out.update(purpose="review", reason="purpose_conflict", reason_detail=" / ".join(singles))
        elif singles and category and singles[0] != "paid_on_owner_behalf":
            out.update(purpose="review", reason="purpose_conflict", reason_detail=f"{singles[0]} / {category}")
        elif singles == ["rent_line"] and funded == "agency_advance":
            # "Avance (Loyer Fév 26 …)": the agency advanced the rent to the owner
            # before the renter paid — cash handed to the owner.
            out["purpose"] = "payout"
        elif singles == ["rent_line"]:
            # "Loyer Mars 26 Appartement Zone 4": the owner's own rent, paid for them.
            out["purpose"] = "paid_on_owner_behalf"
        elif singles:
            out["purpose"] = singles[0]
        elif category:
            out["purpose"] = "owner_cost"
        elif funded == "agency_advance":
            # "Avance à Monsieur X" with nothing else: cash handed to the owner.
            out["purpose"] = "payout"
        else:
            out.update(purpose="review", reason="no_rule")

    return _recipient(out, third_party)


def _recipient(out, third_party):
    p = out["purpose"]
    if p == "payout":
        out["recipient_type"] = "third_party" if third_party else "owner"
    elif p == "renter_refund":
        out["recipient_type"] = "renter"
    elif p in ("owner_cost", "paid_on_owner_behalf"):
        out["recipient_type"] = "third_party" if third_party else "vendor"
    return out


def date_in_text(text):
    m = DATE_IN_TEXT.search(text or "")
    if not m:
        return ""
    day, month, year = int(m.group(1)), MONTHS_FR[m.group(2).lower()], int(m.group(3))
    return f"{year:04d}-{month:02d}-{day:02d}"


# ─── Splitting ────────────────────────────────────────────────────────────────

EXPENSE_HEADERS = ["category", "description", "reference", "amount", "currency", "bearer_type", "incurred_date",
                   "status", "notes", "purpose", "funded_by", "channel", "channel_detail", "recipient_type",
                   "vendor_name", "legacy_owner_id", "legacy_property_id"]
PAYOUT_HEADERS = ["amount", "net_amount", "commission_rate", "disbursement_date", "payment_method",
                  "transaction_reference", "statement_line_ref", "notes", "currency", "status", "legacy_owner_id"]
ADVANCE_HEADERS = ["kind", "amount", "currency", "paid_on", "recovered_on", "description", "source_ref", "legacy_owner_id"]
REVIEW_HEADERS = ["reason", "reason_detail", "amount", "currency", "occurred_on", "description", "source_ref",
                  "legacy_owner_id", "proposed_purpose", "proposed_category", "proposed_channel"]
SKIP_HEADERS = ["reason", "source_ref", "legacy_owner_id", "occurred_on", "description", "amount"]


def _amount(raw):
    try:
        return int(round(float(str(raw).replace(",", "").replace(" ", "") or 0)))
    except ValueError:
        return None


def split(rows, rules, cols, currency="XOF", period_start="", statement_totals=None):
    """Classify rows and return {output_name: [row dicts]} plus a summary."""
    out = {"expenses": [], "owner_payouts": [], "advances": [], "review_items": [], "skipped": []}

    # Statements whose lines don't add up to their total go to review whole.
    mismatched = set()
    if statement_totals is not None:
        sums = defaultdict(int)
        for r in rows:
            a = _amount(r.get(cols["amount"]))
            if a:
                sums[r.get(cols["statement"], "")] += a
        for sid, total in sums.items():
            if sid in statement_totals and statement_totals[sid] is not None and statement_totals[sid] != total:
                mismatched.add(sid)

    for r in rows:
        owner = (r.get(cols["owner"]) or "").strip()
        sid = (r.get(cols["statement"]) or "").strip()
        when = (r.get(cols["date"]) or "").strip()[:10]
        ref = (r.get(cols["ref"]) or "").strip()
        text = (r.get(cols["description"]) or "").strip()
        amount = _amount(r.get(cols["amount"]))
        source = f"legacy:{ref}" if ref else f"legacy:{sid}:{text[:40]}"

        if not amount:
            out["skipped"].append({"reason": "zero_amount", "source_ref": source, "legacy_owner_id": owner,
                                   "occurred_on": when, "description": text, "amount": r.get(cols["amount"], "")})
            continue

        c = classify(text, rules, r.get(cols.get("category", ""), "") if cols.get("category") else "")
        if c["purpose"] != "review":
            named = date_in_text(text)
            # A payout is dated by the statement that paid it, whatever date its text names.
            if period_start and named and named < period_start and c["purpose"] not in ("advance_recovery", "payout"):
                c.update(purpose="review", reason="outside_period", reason_detail=f"dated {named}")
            elif sid in mismatched and c["purpose"] != "agency_charge":
                c.update(purpose="review", reason="statement_total_mismatch",
                         reason_detail=f"statement {sid} lines differ from its total")

        p = c["purpose"]
        if p == "agency_charge":
            out["skipped"].append({"reason": "agency_charge", "source_ref": source, "legacy_owner_id": owner,
                                   "occurred_on": when, "description": text, "amount": amount})
        elif p == "review":
            out["review_items"].append({
                "reason": c["reason"], "reason_detail": c["reason_detail"], "amount": amount, "currency": currency,
                "occurred_on": when, "description": text, "source_ref": source, "legacy_owner_id": owner,
                "proposed_purpose": "", "proposed_category": c["category"], "proposed_channel": c["channel"]})
        elif p == "payout":
            note = text if c["recipient_type"] != "third_party" else f"{text} (paid to a third party for the owner)"
            out["owner_payouts"].append({
                "amount": amount, "net_amount": amount, "commission_rate": 0, "disbursement_date": when,
                "payment_method": c["channel"] or "bank_transfer", "transaction_reference": source,
                "statement_line_ref": source,
                "notes": note, "currency": currency, "status": "completed", "legacy_owner_id": owner})
        elif p == "advance_recovery":
            out["advances"].append({
                "kind": "loan_payback", "amount": amount, "currency": currency, "paid_on": date_in_text(text),
                "recovered_on": when, "description": text, "source_ref": source, "legacy_owner_id": owner})
        else:
            out["expenses"].append({
                "category": c["category"] or "other", "description": text, "reference": source, "amount": amount,
                "currency": currency, "bearer_type": "owner", "incurred_date": when, "status": "paid",
                "notes": f"Imported from statement {sid}" if sid else "Imported",
                "purpose": p, "funded_by": c["funded_by"], "channel": c["channel"], "channel_detail": "",
                "recipient_type": c["recipient_type"], "vendor_name": "",
                "legacy_owner_id": owner, "legacy_property_id": ""})

    summary = {name: {"lines": len(v), "amount": sum(int(x.get("amount") or 0) for x in v)} for name, v in out.items()}
    return out, summary


def read_statement_totals(path, id_col, total_col, skip_rows=0):
    totals = {}
    for i, row in enumerate(csv.reader(io.StringIO(read_text(path)))):
        if i < skip_rows or len(row) <= max(id_col, total_col) or not row[id_col].strip().isdigit():
            continue
        totals[row[id_col].strip()] = _amount(row[total_col])
    return totals


def read_rows(path, skip_rows=0, required=()):
    """Read the file from its header row: the first row at or after skip_rows
    that names every required column (legacy exports often carry blank or title
    rows above it)."""
    lines = read_text(path).splitlines()
    for i in range(skip_rows, len(lines)):
        cells = {c.strip() for c in next(csv.reader([lines[i]]), [])}
        if all(col in cells for col in required):
            if i > skip_rows:
                print(f"Header found on row {i + 1}: skipped {i} row(s) above it", file=sys.stderr)
            return list(csv.DictReader(lines[i:]))
    sys.exit(f"{path}: no header row names the columns {', '.join(required)}")


def write(out, output_dir):
    os.makedirs(output_dir, exist_ok=True)
    headers = {"expenses": EXPENSE_HEADERS, "owner_payouts": PAYOUT_HEADERS, "advances": ADVANCE_HEADERS,
               "review_items": REVIEW_HEADERS, "skipped": SKIP_HEADERS}
    for name, rows in out.items():
        with open(os.path.join(output_dir, f"{name}.csv"), "w", encoding="utf-8", newline="") as f:
            w = csv.DictWriter(f, fieldnames=headers[name], extrasaction="ignore")
            w.writeheader()
            w.writerows(rows)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--input", required=True)
    ap.add_argument("--output-dir", required=True)
    ap.add_argument("--rules-dir", default=DEFAULT_RULES_DIR)
    ap.add_argument("--country", default="CI")
    ap.add_argument("--agency-rules")
    ap.add_argument("--currency", default="XOF")
    ap.add_argument("--period-start", default="", help="YYYY-MM-DD; lines naming an earlier date go to review")
    ap.add_argument("--skip-rows", type=int, default=0)
    ap.add_argument("--statements", help="statement totals file (e.g. 04-Reversements) for the total check")
    ap.add_argument("--statement-id-col", type=int, default=2)
    ap.add_argument("--statement-total-col", type=int, default=9)
    ap.add_argument("--statement-skip-rows", type=int, default=0)
    for key, default in (("owner", "idpro"), ("statement", "idreleve"), ("date", "datereleve"),
                         ("ref", "idsavedep"), ("description", "libelle"), ("amount", "montant"),
                         ("category", "categorie_depense")):
        ap.add_argument(f"--col-{key}", default=default)
    args = ap.parse_args(argv)

    rules = load_rules(args.rules_dir, args.country, args.agency_rules)
    cols = {k: getattr(args, f"col_{k}") for k in ("owner", "statement", "date", "ref", "description", "amount", "category")}
    totals = None
    if args.statements:
        totals = read_statement_totals(args.statements, args.statement_id_col, args.statement_total_col,
                                       args.statement_skip_rows)
    rows = read_rows(args.input, args.skip_rows, required=(cols["owner"], cols["description"], cols["amount"]))
    out, summary = split(rows, rules, cols, args.currency, args.period_start, totals)
    write(out, args.output_dir)
    reasons = defaultdict(int)
    for r in out["review_items"]:
        reasons[r["reason"]] += 1
    print(json.dumps({"summary": summary, "review_reasons": dict(reasons)}, indent=2, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    sys.exit(main())
