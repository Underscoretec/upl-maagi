#!/usr/bin/env python3
"""Data-quality report for the agency: what to fix in its export, what to confirm.

Reads the agency's raw legacy files (the same files reimport.sh imported) and,
when given, the import jobs' rejected rows exported by reconcile-import.sh, and
writes a report the agency can act on, in French and in English (self-contained
HTML, A4-printable). Each finding names the file, the spreadsheet rows and what
is expected:

  fix       To correct in the export: the import cannot be exact until it is.
  confirm   To confirm by the agency: plausible data that needs their word.
  handled   How the import handled it: a workaround the agency should know about.

Row numbers are the spreadsheet's (the header row of a file is counted, as are
the annotation rows above it), so the agency finds the row by its number.

Usage:
  agency_data_report.py --raw-dir DIR --examples-dir DIR --out-dir DIR
      [--agency "Agency name"] [--job-errors job_error_rows.csv] [--reconcile-to YYYY-MM]
      [--date YYYY-MM-DD]
"""

import argparse
import csv
import glob
import html as _html
import io
import json
import os
import re
import sys
from collections import Counter, defaultdict
from dataclasses import dataclass, field
from datetime import date

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from transform import _parse_amount, parse_date, read_text, stray_line_breaks  # noqa: E402

LANGS = ("fr", "en")
TOL = 0.5

MONTHS = {
    "fr": ["janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre",
           "novembre", "décembre"],
    "en": ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October",
           "November", "December"],
}

# Each raw file, found in the raw dir by these patterns: (patterns, columns that mark its header row).
RAW = {
    "hierarchy": (["00-*.csv"], ["legacy_renter_id", "legacy_unit_id"]),
    "invoices": (["01-*.csv"], ["numappel"]),
    "payments": (["02-[Pp]aiements*.csv"], ["numero_appel", "idr"]),
    "first_payments": (["02-[Pp]remier*.csv"], ["iddem", "date_paiement_facture"]),
    "expenses": (["03-*.csv"], ["libelle", "montant"]),
    "statements": (["04-*.csv"], ["idreleve"]),
    "renter_balances": (["A1-*.csv"], ["numero_appel", "montant_reste"]),
    "owner_balances": (["A2-*.csv"], ["idpro"]),
}

T = {
    "title": {"fr": "Contrôle des données de l'export", "en": "Export data check"},
    "intro": {
        "fr": "Ce document liste les anomalies relevées dans les fichiers exportés de votre ancien logiciel, après leur "
              "import d'essai dans MAAGI. Pour chaque point, il indique le fichier et les lignes concernés, puis ce qui "
              "est attendu : une correction de l'export, ou une confirmation de l'agence.",
        "en": "This document lists the problems found in the files exported from your previous software, after their "
              "trial import into MAAGI. For each point it gives the file and rows concerned, then what is expected: a "
              "correction of the export, or a confirmation from the agency.",
    },
    "rows_note": {
        "fr": "Les numéros de ligne sont ceux du tableur (la ligne d'en-tête des colonnes et les lignes au-dessus sont "
              "comptées). Montants en {cur}.",
        "en": "Row numbers are the spreadsheet's (the column header row and any rows above it are counted). Amounts in "
              "{cur}.",
    },
    "files_checked": {"fr": "Fichiers contrôlés", "en": "Files checked"},
    "period": {"fr": "Période", "en": "Period"},
    "fix": {"fr": "À corriger dans l'export", "en": "To correct in the export"},
    "fix_sub": {"fr": "Bloquent un import exact", "en": "Block an exact import"},
    "confirm": {"fr": "À confirmer par l'agence", "en": "To confirm by the agency"},
    "confirm_sub": {"fr": "Données plausibles, à valider", "en": "Plausible data, to validate"},
    "handled": {"fr": "Traitement à l'import", "en": "How the import handled it"},
    "handled_sub": {"fr": "Pour information, à valider", "en": "For information, to validate"},
    "handled_intro": {
        "fr": "Ces points ont été traités par l'import pour qu'il aboutisse. Chacun doit être validé par l'agence, et "
              "corrigé dans l'ancien logiciel si possible avant l'export définitif.",
        "en": "The import worked around these points so that it could complete. The agency should validate each one, and "
              "correct it in the previous software if possible before the final export.",
    },
    "badge_fix": {"fr": "À CORRIGER", "en": "TO CORRECT"},
    "badge_confirm": {"fr": "À CONFIRMER", "en": "TO CONFIRM"},
    "badge_handled": {"fr": "TRAITÉ", "en": "HANDLED"},
    "file": {"fr": "Fichier", "en": "File"},
    "files": {"fr": "Fichiers", "en": "Files"},
    "expected": {"fr": "Attendu", "en": "Expected"},
    "to_confirm": {"fr": "À confirmer", "en": "To confirm"},
    "nothing": {"fr": "Aucune anomalie relevée.", "en": "No problems found."},
    "none_section": {"fr": "Rien à signaler.", "en": "Nothing to report."},
    "rows": {"fr": "ligne {n}", "en": "row {n}"},
    "rows_pl": {"fr": "lignes {n}", "en": "rows {n}"},
    "more": {"fr": "… et {n} autres", "en": "… and {n} more"},
    "footer": {
        "fr": "Contrôle réalisé le {date} sur les fichiers de l'export. Les identifiants entre parenthèses sont ceux de "
              "l'ancien logiciel.",
        "en": "Check made on {date} on the exported files. Identifiers in brackets are those of the previous software.",
    },
}


def tr(key, lang, **kw):
    s = T[key][lang]
    return s.format(**kw) if kw else s


# ─── Reading ─────────────────────────────────────────────────────────────────

def num(value):
    v = _parse_amount(str(value or "").strip())
    return float(v) if v is not None else 0.0


def iso(value):
    d = parse_date(str(value or "").strip(), "auto") or ""
    return d[:10] if len(d) >= 10 and d[4] == "-" else ""


class Sheet:
    """A raw export file with its spreadsheet row numbers. Annotation rows above the
    header are skipped; data rows keep their own row number."""

    def __init__(self, kind, path, header_cols):
        self.kind, self.path, self.name = kind, path, os.path.basename(path)
        lines = list(csv.reader(io.StringIO(read_text(path))))
        self.line_breaks = stray_line_breaks(path)  # removed by the import, as here
        self.header_line, self.header = 0, []
        for i, row in enumerate(lines):
            cells = [c.strip() for c in row]
            if all(c in cells for c in header_cols):
                self.header_line, self.header = i + 1, cells
                break
        self.rows, self.blank = [], 0
        for i, row in enumerate(lines[self.header_line:], start=self.header_line + 1):
            if not any(c.strip() for c in row):
                self.blank += 1
                continue
            d, extra = {}, []
            for k, v in zip(self.header, row):
                if not k:
                    extra.append(v.strip())  # unnamed columns: free-text notes
                elif k not in d:  # a repeated column name keeps its first value
                    d[k] = v.strip()
            extra += [v.strip() for v in row[len(self.header):]]
            d["_notes"] = " ".join(x for x in extra if x)
            d["_line"] = i
            self.rows.append(d)

    def col(self, *names):
        return next((n for n in names if n and n in self.header), None)


def load_sheets(raw_dir, paths=None):
    paths, sheets = paths or {}, {}
    for kind, (patterns, cols) in RAW.items():
        path = paths.get(kind)
        if not path:
            matches = sorted({m for p in patterns for m in glob.glob(os.path.join(raw_dir, p))})
            if kind == "payments":
                matches = [m for m in matches if "premier" not in os.path.basename(m).lower()]
            path = matches[0] if len(matches) == 1 else None
        if path and os.path.exists(path):
            s = Sheet(kind, path, cols)
            if s.header:
                sheets[kind] = s
    return sheets


# ─── Findings ────────────────────────────────────────────────────────────────

@dataclass
class Issue:
    kind: str                 # fix | confirm | handled
    title: dict               # {lang: text}
    files: dict               # {lang: text}
    body: dict = field(default_factory=dict)
    columns: dict = field(default_factory=dict)   # {lang: [headers]}
    rows: list = field(default_factory=list)      # [[cell or {lang: text}]]
    expected: dict = field(default_factory=dict)
    numeric: tuple = ()        # indexes of right-aligned (amount) columns


def L(fr, en):
    return {"fr": fr, "en": en}


class Context:
    def __init__(self, sheets, examples_dir, reconcile_to="", currency="FCFA", rules_path=""):
        self.s = sheets
        self.rules_path = rules_path
        self.examples_dir = examples_dir
        self.currency = currency
        self.names = {}
        for kind in ("invoices", "payments", "renter_balances"):
            sh = sheets.get(kind)
            if sh:
                for r in sh.rows:
                    if r.get("iddem") and r.get("nomd"):
                        self.names.setdefault(r["iddem"], r["nomd"])
        h = sheets.get("hierarchy")
        if h:
            for r in h.rows:
                rid = r.get("legacy_renter_id")
                nm = " ".join(x for x in (r.get("renter_last_name"), r.get("renter_first_name")) if x) or r.get(
                    "renter_company_name", "")
                if rid and nm:
                    self.names.setdefault(rid, nm)
        months = sorted({m for m in (self.month_of(r) for r in self.rows("invoices")) if m})
        self.first_month = months[0] if months else ""
        self.last_month = reconcile_to or (months[-1] if months else "")

    def rows(self, kind):
        return self.s[kind].rows if kind in self.s else []

    def fname(self, kind):
        return self.s[kind].name if kind in self.s else kind

    def renter(self, rid):
        n = self.names.get(rid, "")
        return f"{n} ({rid})" if n else rid

    @staticmethod
    def month_of(r):
        d = iso(r.get("dateappel") or r.get("date_appel") or "")
        return d[:7]


def money(v):
    s = f"{abs(v):,.0f}".replace(",", "\u202f")
    return f"\u2212{s}" if round(v) < 0 else s


def month_label(ym, lang):
    if not ym or len(ym) < 7:
        return ""
    return f"{MONTHS[lang][int(ym[5:7]) - 1]} {ym[:4]}"


def lines_text(lines, lang):
    lines = sorted(set(lines))
    shown = ", ".join(str(n) for n in lines[:12])
    if len(lines) > 12:
        shown += " " + tr("more", lang, n=len(lines) - 12)
    return (tr("rows", lang, n=shown) if len(lines) == 1 else tr("rows_pl", lang, n=shown))


def bill_months(r):
    """The months an invoice row covers (a quarter covers three)."""
    start = Context.month_of(r)
    if not start:
        return []
    n = max(int(num(r.get("periode")) or 1), 1)
    y, m = int(start[:4]), int(start[5:7])
    out = []
    for _ in range(n):
        out.append(f"{y:04d}-{m:02d}")
        m += 1
        if m > 12:
            y, m = y + 1, 1
    return out


def month_range(first, last):
    if not first or not last or first > last:
        return []
    y, m = int(first[:4]), int(first[5:7])
    out = []
    while f"{y:04d}-{m:02d}" <= last:
        out.append(f"{y:04d}-{m:02d}")
        m += 1
        if m > 12:
            y, m = y + 1, 1
    return out


# ─── Checks: to correct ──────────────────────────────────────────────────────

def check_duplicate_invoice_numbers(c):
    by = defaultdict(list)
    for r in c.rows("invoices"):
        if r.get("numappel"):
            by[r["numappel"]].append(r)
    dups = {k: v for k, v in by.items() if len(v) > 1}
    if not dups:
        return None
    rows = []
    for k, rs in sorted(dups.items()):
        renters = sorted({x.get("iddem", "") for x in rs})
        who = c.renter(renters[0]) if len(renters) == 1 else L(f"{len(renters)} locataires", f"{len(renters)} renters")
        content = {lang: "; ".join(f"{month_label(c.month_of(x), lang)}: {money(num(x.get('mnt_total_du')))}"
                                    for x in rs) for lang in LANGS}
        rows.append([k, who, ", ".join(str(x["_line"]) for x in rs), content])
    f = c.fname("invoices")
    return Issue(
        "fix", L("Numéros d'appel en double", "Invoice numbers used twice"),
        L(f"{f}, colonne numappel", f"{f}, column numappel"),
        L("Un numéro d'appel doit désigner un seul appel. Lorsqu'il apparaît sur plusieurs lignes, MAAGI n'en conserve "
          "qu'une : les autres appels sont perdus. (Dans le fichier des paiements, un même numéro peut revenir : c'est "
          "normal lorsqu'un appel est réglé en plusieurs fois.)",
          "An invoice number must designate one invoice. When it appears on several rows, MAAGI keeps only one: the "
          "others are lost. (In the payments file, a number may repeat: that is normal when an invoice is paid in "
          "several payments.)"),
        L(["Numéro d'appel", "Locataire", "Lignes", "Contenu (total dû)"],
          ["Invoice number", "Renter", "Rows", "Content (total due)"]),
        rows,
        L("un numéro distinct pour chaque appel, et la suppression des lignes en double.",
          "a distinct number for each invoice, and the duplicate rows removed."))


def check_invoice_payment_renter(c):
    inv = {}
    for r in c.rows("invoices"):
        inv.setdefault(r.get("numappel"), r)
    rows = []
    for p in c.rows("payments"):
        i = inv.get(p.get("numero_appel"))
        if i and p.get("iddem") and i.get("iddem") and p["iddem"] != i["iddem"]:
            rows.append([p["numero_appel"],
                         {lang: f"{c.renter(i['iddem'])} · {lines_text([i['_line']], lang)}" for lang in LANGS},
                         {lang: f"{c.renter(p['iddem'])} · {lines_text([p['_line']], lang)}" for lang in LANGS}])
    if not rows:
        return None
    fi, fp = c.fname("invoices"), c.fname("payments")
    return Issue(
        "fix", L("Appels payés par un autre locataire", "Invoices paid by another renter"),
        L(f"{fi} et {fp}", f"{fi} and {fp}"),
        L("L'appel est au nom d'un locataire dans le fichier des appels, mais le paiement qui le règle est au nom d'un "
          "autre. MAAGI rattache le paiement à l'appel : le loyer serait encaissé sur le mauvais bail.",
          "The invoice is in one renter's name in the invoices file, but the payment that settles it is in another's. "
          "MAAGI links the payment to the invoice: the rent would be collected on the wrong lease."),
        L(["Numéro d'appel", "Appel au nom de", "Payé par"], ["Invoice number", "Invoice in the name of", "Paid by"]),
        rows,
        L("l'appel au nom du locataire qui paie, ou le paiement rattaché au bon appel.",
          "the invoice in the name of the renter who pays, or the payment linked to the right invoice."))


def check_payments_without_invoice(c):
    known = {r.get("numappel") for r in c.rows("invoices")} | {r.get("numero_appel") for r in c.rows("renter_balances")}
    rows = []
    for p in c.rows("payments"):
        a = p.get("numero_appel")
        if a and a not in known:
            d = iso(p.get("datepaiement"))
            rows.append([c.renter(p.get("iddem", "")), a, str(p["_line"]), d, money(num(p.get("montant_total_loyer_paye")))])
    if not rows:
        return None
    fp, fi = c.fname("payments"), c.fname("invoices")
    return Issue(
        "fix", L("Paiements rattachés à des appels absents", "Payments for invoices missing from the export"),
        L(f"{fp} ; aucun appel correspondant dans {fi} ni dans les soldes 2025",
          f"{fp}; no matching invoice in {fi} or in the 2025 balances"),
        L("Ces paiements règlent un numéro d'appel qui ne figure pas dans l'export. MAAGI crée alors l'appel à partir du "
          "paiement, sans connaître la période ni le montant réellement appelés.",
          "These payments settle an invoice number that is not in the export. MAAGI then creates the invoice from the "
          "payment, without knowing the period or the amount actually invoiced."),
        L(["Locataire", "Numéro d'appel payé", "Ligne", "Date", "Montant"],
          ["Renter", "Invoice number paid", "Row", "Date", "Amount"]),
        rows,
        L("ajouter les appels que ces paiements règlent, ou rattacher les paiements aux bons appels.",
          "add the invoices these payments settle, or link the payments to the right invoices."),
        numeric=(4,))


# Columns that hold a number on every row of a file: text there means the row's columns are shifted.
NUMERIC_COLUMNS = {
    "invoices": ("periode", "monthly_rent", "monthly_charge", "mnt_total_du"),
    "payments": ("montant_total_loyer_paye", "montantr", "chargelocr"),
    "expenses": ("montant",),
}


def is_number(value):
    v = (value or "").strip().replace("\u202f", "").replace(" ", "")
    return not v or _parse_amount(v) is not None


def party(c, r):
    """The renter (or owner) a raw row is about, or a dash when it names none."""
    if r.get("iddem"):
        return c.renter(r["iddem"])
    if r.get("idpro") or r.get("nomp"):
        return f"{r.get('nomp', '')} ({r.get('idpro', '')})".strip()
    return "—"


def check_shifted_rows(c):
    rows = []
    for kind, cols in NUMERIC_COLUMNS.items():
        sh = c.s.get(kind)
        if not sh:
            continue
        present = [col for col in cols if col in sh.header]
        for r in sh.rows:
            bad = [col for col in present if not is_number(r.get(col))]
            if bad:
                rows.append([sh.name, str(r["_line"]), party(c, r),
                             L(", ".join(f"{col} = « {r.get(col)} »" for col in bad),
                               ", ".join(f"{col} = “{r.get(col)}”" for col in bad))])
    if not rows:
        return None
    return Issue(
        "fix", L("Lignes aux colonnes décalées", "Rows with shifted columns"),
        L("voir le tableau", "see the table"),
        L("Sur ces lignes, une colonne qui contient toujours un nombre contient du texte : les valeurs sont décalées "
          "d'une colonne, ou la ligne est coupée en deux (la ligne précédente porte alors le début de l'appel). "
          "L'import lit des valeurs fausses sur ces lignes, ou les refuse.",
          "On these rows a column that always holds a number holds text: the values are shifted by one column, or the "
          "row is split in two (the row above then holds the start of the record). The import reads wrong values on "
          "these rows, or refuses them."),
        L(["Fichier", "Ligne", "Locataire ou propriétaire", "Valeur inattendue"],
          ["File", "Row", "Renter or owner", "Unexpected value"]),
        rows,
        L("des valeurs à leur place sur chacune de ces lignes.", "the values in their own columns on each of these rows."))


def check_overlapping_leases(c):
    by_unit = defaultdict(list)
    for r in c.rows("hierarchy"):
        if r.get("legacy_unit_id") and r.get("legacy_renter_id") and iso(r.get("lease_start_date")):
            by_unit[r["legacy_unit_id"]].append(r)
    rows = []
    for unit, rs in sorted(by_unit.items()):
        rs = sorted(rs, key=lambda x: iso(x.get("lease_start_date")))
        for a, b in zip(rs, rs[1:]):
            end_a = iso(a.get("lease_end_date")) or "9999-12-31"
            if iso(b.get("lease_start_date")) <= end_a and a["legacy_renter_id"] != b["legacy_renter_id"]:
                rows.append([unit, f"{c.renter(a['legacy_renter_id'])}",
                             f"{iso(a.get('lease_start_date'))} → {iso(a.get('lease_end_date')) or '…'}",
                             str(a["_line"]), c.renter(b["legacy_renter_id"]),
                             f"{iso(b.get('lease_start_date'))} → {iso(b.get('lease_end_date')) or '…'}", str(b["_line"])])
    if not rows:
        return None
    f = c.fname("hierarchy")
    return Issue(
        "fix", L("Baux qui se chevauchent sur un même logement", "Overlapping leases on the same unit"),
        L(f"{f}, colonnes lease_start_date et lease_end_date", f"{f}, columns lease_start_date and lease_end_date"),
        L("Deux baux couvrent le même logement sur une même période. MAAGI garde celui qui vient en premier dans le "
          "fichier et refuse l'autre : ses appels, ses paiements et son solde ne peuvent pas être importés. Souvent, un "
          "bail résilié garde sa date de fin prévue au lieu de la date où le locataire est parti.",
          "Two leases cover the same unit over the same period. MAAGI keeps the one that comes first in the file and "
          "refuses the other: its invoices, payments and balance cannot be imported. Often a terminated lease keeps "
          "its planned end date instead of the date the renter left."),
        L(["Logement", "Bail 1", "Dates", "Ligne", "Bail 2", "Dates", "Ligne"],
          ["Unit", "Lease 1", "Dates", "Row", "Lease 2", "Dates", "Row"]),
        rows,
        L("les dates réelles des deux baux : pour un bail résilié, la date où le locataire est parti.",
          "the real dates of both leases: for a terminated lease, the date the renter left."))


JOB_FILES = {
    "legacy_combo": "hierarchy", "invoices": "invoices", "renter_opening_balances": "renter_balances",
    "renter_payments_invoice": "payments", "renter_payments": "payments", "owner_opening_balances": "owner_balances",
    "owner_disbursements": "statements", "expenses": "expenses",
}

REASONS = [
    (r"did not resolve to a lease",
     L("aucun bail de la hiérarchie ne correspond à ce locataire et à ce logement",
       "no lease in the hierarchy matches this renter and unit")),
    (r"overlaps with the requested period",
     L("le logement a déjà un bail actif sur cette période", "the unit already has an active lease over this period")),
    (r"balance is required", L("le solde est vide", "the balance is empty")),
    (r"not found|does not exist", L("référence introuvable dans la hiérarchie", "reference not found in the hierarchy")),
]


# Rows the conversion before the import set aside, per raw file (reimport.sh writes them).
# Raw files the import receives after a conversion (the others are sent as they are).
CONVERTED = {"invoices", "payments", "first_payments", "renter_balances", "owner_balances", "statements"}

REJECTED_FILES = {
    "invoices": "invoices-out/rejected-invoices.csv",
    "payments": "payments-out/rejected-renter-payments.csv",
    "first_payments": "premier-out/rejected-renter-payments.csv",
    "renter_balances": "openbal-out/rejected-renter-opening-balances.csv",
    "owner_balances": "ownerbal-out/rejected-owner-opening-balances.csv",
    "statements": "disbursements-out/rejected-owner-disbursements.csv",
}

CONVERSION_REASONS = [
    (r"amount_due is required", L("le montant dû est vide", "the amount due is empty")),
    (r"amount_paid is not a valid number", L("le montant payé n'est pas un nombre", "the amount paid is not a number")),
    (r"issue_date is required", L("la date d'émission est vide", "the issue date is empty")),
    (r"one of lease_id / renter_code / legacy ids", L("ni le locataire ni le logement ne sont indiqués",
                                                       "neither the renter nor the unit is given")),
    (r"balance is required", L("le solde est vide", "the balance is empty")),
    (r"date", L("une date est vide ou invalide", "a date is empty or invalid")),
]


def conversion_rejections(c, skip_lines):
    """Rows of each raw file the conversion set aside: [(kind, raw row, reason)]. Empty rows
    and rows in skip_lines (reported elsewhere) are left out."""
    out = []
    for kind, rel in REJECTED_FILES.items():
        sh = c.s.get(kind)
        if not sh:
            continue
        by_line = {r["_line"]: r for r in sh.rows}
        for rej in read_csv_rows(os.path.join(c.examples_dir, rel)):
            try:
                line = sh.header_line + int(rej.get("_row_index") or 0)
            except ValueError:
                continue
            raw = by_line.get(line)
            if raw is None or (sh.name, line) in skip_lines or (sh.name, line + 1) in skip_lines:
                continue  # an empty row, or one reported with the shifted rows (also the first half of a split row)
            text = rej.get("_reason", "")
            reason = next((r for pat, r in CONVERSION_REASONS if re.search(pat, text)), L(text, text))
            out.append((kind, raw, reason))
    return out


def job_line(c, kind, error):
    """The spreadsheet row of an import error ("Row 22: ..."). The import counts the
    rows of the file it was sent, header first: the raw file itself, or the
    conversion's output, which leaves out the rows the conversion set aside."""
    m = re.match(r"Row (\d+)", error)
    sh = c.s.get(kind)
    if not m or not sh:
        return None
    index = int(m.group(1)) - 1  # data rows from 1
    rel = REJECTED_FILES.get(kind)
    if rel and kind in CONVERTED:
        set_aside = set()
        for rej in read_csv_rows(os.path.join(c.examples_dir, rel)):
            try:
                set_aside.add(int(rej.get("_row_index") or 0))
            except ValueError:
                pass
        raw, sent = 0, 0
        while sent < index:
            raw += 1
            if raw not in set_aside:
                sent += 1
            if raw > len(sh.rows) + len(set_aside) + sh.blank:
                return None
        index = raw
    return sh.header_line + index


def refused_lease_line(c, renter_id, unit_id, refused_lines):
    """The hierarchy row of this renter's lease on this unit when the import refused it."""
    for r in c.rows("hierarchy"):
        if (r.get("legacy_renter_id") == renter_id and r.get("legacy_unit_id") == unit_id
                and r["_line"] in refused_lines):
            return r["_line"]
    return None


def check_import_rejections(c, job_rows):
    rows = []
    shifted = {(r[0], int(r[1])) for r in (check_shifted_rows(c) or Issue("", {}, {})).rows}
    for kind, raw, reason in conversion_rejections(c, shifted):
        who = party(c, raw)
        ref = raw.get("numappel") or raw.get("numero_appel") or ""
        rows.append([c.fname(kind), str(raw["_line"]), who, ref, reason])
    # Hierarchy rows whose lease the import refused for overlapping another lease.
    refused_leases = {job_line(c, "hierarchy", j.get("error", "")) for j in job_rows
                      if j.get("type") == "legacy_combo" and re.search(r"overlaps with the requested period", j.get("error", ""))}
    refused_leases.discard(None)
    for j in job_rows:
        text = j.get("error", "")
        if "one of owner_code / owner_email / legacy_owner_id" in text:
            continue  # empty rows of the file: reported with the empty rows
        if re.search(r"overlaps with the requested period", text):
            continue  # reported with the overlapping leases
        if j.get("type") == "owner_opening_balances" and "balance is required" in text:
            continue  # reported with the empty owner balances
        reason = next((r for pat, r in REASONS if re.search(pat, text)), None)
        if reason is None:
            reason = L(text, text)
        renter = re.search(r'legacy_renter_id=\\?"([^"\\]*)', text)
        unit = re.search(r'legacy_unit_id=\\?"([^"\\]*)', text)
        kind = JOB_FILES.get(j.get("type", ""), "")
        who = c.renter(renter.group(1)) if renter and renter.group(1) else ""
        if re.search(r"did not resolve to a lease", text) and renter and unit:
            refused = refused_lease_line(c, renter.group(1), unit.group(1), refused_leases)
            if refused:
                reason = L(f"le bail de ce locataire (hiérarchie, ligne {refused}) a été refusé : il chevauche un autre "
                           "bail du logement (voir les baux qui se chevauchent)",
                           f"this renter's lease (hierarchy, row {refused}) was refused: it overlaps another lease on "
                           "the unit (see the overlapping leases)")
        line = job_line(c, kind, text)
        if line and (c.fname(kind), line) in shifted:
            continue  # reported with the shifted rows
        rows.append([c.fname(kind) if kind else j.get("type", ""), str(line or ""),
                     who, L(f"logement {unit.group(1)}", f"unit {unit.group(1)}") if unit else "", reason])
    if not rows:
        return None
    return Issue(
        "fix", L("Lignes refusées par l'import", "Rows the import refused"),
        L("plusieurs fichiers (voir le tableau)", "several files (see the table)"),
        L("Ces lignes n'ont pas pu être importées : écartées à la lecture du fichier, ou refusées par MAAGI. Les "
          "montants qu'elles portent manquent dans MAAGI.",
          "These rows could not be imported: set aside when the file was read, or refused by MAAGI. The amounts they "
          "carry are missing in MAAGI."),
        L(["Fichier", "Ligne", "Locataire", "Appel ou logement", "Raison"], ["File", "Row", "Renter", "Invoice or unit", "Reason"]),
        rows,
        L("corriger la donnée en cause dans l'export (le plus souvent : ajouter le bail du locataire à la hiérarchie).",
          "correct the data concerned in the export (most often: add the renter's lease to the hierarchy)."))


def check_opening_balance_vs_carryover(c, opposite_only=True):
    if "renter_balances" not in c.s or "invoices" not in c.s:
        return None
    arrears_col = c.s["invoices"].col("Arrieres_Combines", "arrieres", "Arrieres_Loyer")
    if not arrears_col:
        return None
    balance = defaultdict(float)
    a1_lines = defaultdict(list)
    for r in c.rows("renter_balances"):
        if r.get("iddem"):
            balance[r["iddem"]] += num(r.get("montant_reste"))
            a1_lines[r["iddem"]].append(r["_line"])
    first = {}
    for r in sorted(c.rows("invoices"), key=lambda x: (c.month_of(x), x["_line"])):
        if r.get("iddem") and c.month_of(r):
            first.setdefault(r["iddem"], r)
    rows = []
    for rid, bal in sorted(balance.items()):
        f = first.get(rid)
        if not f or abs(bal) < TOL:
            continue
        carried = num(f.get(arrears_col))
        if abs(carried - bal) <= TOL:
            continue
        opposite = (bal < 0 < carried) or (carried < 0 < bal)
        if opposite != opposite_only:
            continue
        if bal < 0 < carried:
            # A credit beside a carried-over debt: most often the payment came in after the
            # first invoice was produced, and also settled what that invoice carries over.
            likely = money(carried + bal)
            nature = L(f"sens opposés ; solde probable : {likely}", f"opposite signs; likely balance: {likely}")
        else:
            nature = L("sens opposés" if opposite else "montants différents",
                       "opposite signs" if opposite else "different amounts")
        rows.append([c.renter(rid), money(bal), {lang: lines_text(a1_lines[rid], lang) for lang in LANGS},
                     L(f"{month_label(c.month_of(f), 'fr')} ({f.get('numappel')})",
                       f"{month_label(c.month_of(f), 'en')} ({f.get('numappel')})"),
                     money(carried), money(carried - bal), nature])
    if not rows:
        return None
    fa, fi = c.fname("renter_balances"), c.fname("invoices")
    title = (L("Soldes de début de période contraires au report du premier appel",
               "Opening balances opposite to the first invoice's carry-over") if opposite_only else
             L("Soldes de début de période différents du report du premier appel",
               "Opening balances that differ from the first invoice's carry-over"))
    return Issue(
        "fix" if opposite_only else "confirm", title,
        L(f"{fa} (montant_reste) et {fi} ({arrears_col})", f"{fa} (montant_reste) and {fi} ({arrears_col})"),
        L("Le solde du locataire au début de la période (fichier des soldes) devrait être celui que reporte son premier "
          "appel. Un écart vient d'un solde faux, d'un report faux, ou d'appels absents entre les deux (voir les mois "
          "sans appel). Un solde négatif est une somme que l'agence doit au locataire."
          + (" Un solde négatif face à un arriéré reporté vient le plus souvent d'un paiement arrivé après l'édition du "
             "premier appel : il a aussi réglé l'arriéré, que le fichier des soldes ne déduit pas. Le solde probable est "
             "alors l'arriéré reporté moins ce paiement." if opposite_only else ""),
          "The renter's balance at the start of the period (balances file) should be what their first invoice carries "
          "over. A difference comes from a wrong balance, a wrong carry-over, or invoices missing in between (see the "
          "months without an invoice). A negative balance is money the agency owes the renter."
          + (" A negative balance beside a carried-over debt most often comes from a payment received after the first "
             "invoice was produced: it also settled the debt, which the balances file does not deduct. The likely "
             "balance is then the carried-over debt minus that payment." if opposite_only else "")),
        L(["Locataire", "Solde (fichier des soldes)", "Lignes", "Premier appel", "Reporté", "Écart", "Nature"],
          ["Renter", "Balance (balances file)", "Rows", "First invoice", "Carried over", "Difference", "Kind"]),
        rows,
        L("le solde réel au début de la période et son sens, et les appels manquants s'il y en a.",
          "the real balance at the start of the period and its sign, and the missing invoices if any."),
        numeric=(1, 4, 5))


def check_owner_balance_rows(c):
    sh = c.s.get("owner_balances")
    if not sh:
        return None
    col = sh.col("solde", "balance")
    rows = [[f"{r.get('nomp', '')} ({r.get('idpro', '')})", str(r["_line"])]
            for r in sh.rows if r.get("idpro") and col and not r.get(col)]
    if not rows:
        return None
    return Issue(
        "fix", L("Soldes propriétaires vides", "Owner balances left empty"),
        L(f"{sh.name}, colonne {col}", f"{sh.name}, column {col}"),
        L("Ces propriétaires n'ont pas de solde d'ouverture : MAAGI ne peut pas savoir ce que l'agence leur devait au "
          "début de la période.",
          "These owners have no opening balance: MAAGI cannot know what the agency owed them at the start of the "
          "period."),
        L(["Propriétaire", "Ligne"], ["Owner", "Row"]), rows,
        L("le solde de chaque propriétaire (0 s'il n'y a rien à reporter).",
          "each owner's balance (0 when there is nothing to carry over)."))


# ─── Checks: to confirm ──────────────────────────────────────────────────────

def check_months_without_invoice(c):
    if not c.rows("hierarchy") or not c.rows("invoices") or not c.first_month or not c.last_month:
        return None
    covered = defaultdict(set)
    for r in c.rows("invoices"):
        for m in bill_months(r):
            covered[(r.get("iddem"), r.get("idbat"))].add(m)
            covered[(r.get("iddem"), "")].add(m)
    rows = []
    for r in c.rows("hierarchy"):
        rid, unit = r.get("legacy_renter_id"), r.get("legacy_unit_id")
        status = (r.get("lease_status") or "active").lower()
        start, end = iso(r.get("lease_start_date"))[:7], iso(r.get("lease_end_date"))[:7]
        if not rid or not start or status not in ("active", "actif", ""):
            continue
        first = max(start, c.first_month)
        last = min(end, c.last_month) if end else c.last_month
        have = covered.get((rid, unit)) or covered.get((rid, ""), set())
        missing = [m for m in month_range(first, last) if m not in have]
        if not missing:
            continue
        note = L("", "")
        if start > c.first_month:
            note = L(f"bail débuté en {month_label(start, 'fr')}", f"lease started in {month_label(start, 'en')}")
        rows.append([c.renter(rid), unit, {lang: ", ".join(month_label(m, lang) for m in missing) for lang in LANGS},
                     note])
    if not rows:
        return None
    fi, fh = c.fname("invoices"), c.fname("hierarchy")
    return Issue(
        "confirm", L("Mois sans appel", "Months without an invoice"),
        L(f"{fi} comparé aux baux actifs de {fh}, de {month_label(c.first_month, 'fr')} (ou du début du bail) à "
          f"{month_label(c.last_month, 'fr')}",
          f"{fi} compared with the active leases of {fh}, from {month_label(c.first_month, 'en')} (or the start of the "
          f"lease) to {month_label(c.last_month, 'en')}"),
        L("Un mois sans appel peut être un loyer payé d'avance, un appel pas encore émis, ou un appel absent de l'export. "
          "Lors du rapprochement, MAAGI crée l'appel de chaque mois manquant à partir du bail.",
          "A month without an invoice may be rent paid in advance, an invoice not yet issued, or an invoice missing from "
          "the export. When reconciling, MAAGI creates the invoice of each missing month from the lease."),
        L(["Locataire", "Logement", "Mois sans appel", "Remarque"], ["Renter", "Unit", "Months without an invoice", "Note"]),
        rows,
        L("pour chaque locataire, la raison de l'absence. Un appel émis par l'ancien logiciel doit figurer dans l'export.",
          "for each renter, why the invoice is missing. An invoice the previous software issued must be in the export."))


NUMBER_RE = re.compile(r"^(.*)/(\d+)$")


def check_same_month_invoices(c):
    by = defaultdict(list)
    for r in c.rows("invoices"):
        mo = c.month_of(r)
        if r.get("iddem") and mo:
            by[(r["iddem"], r.get("idbat", ""), mo)].append(r)
    rows = []
    for (rid, unit, mo), rs in sorted(by.items(), key=lambda kv: (c.renter(kv[0][0]), kv[0][2])):
        if len(rs) < 2:
            continue
        numbers = {lang: "; ".join(f"{x.get('numappel')} ({L('ligne', 'row')[lang]} {x['_line']}, "
                                   f"{money(num(x.get('mnt_total_du')))})" for x in rs) for lang in LANGS}
        rows.append([c.renter(rid), unit, {lang: month_label(mo, lang) for lang in LANGS}, numbers, rs[0].get("numappel")])
    if not rows:
        return None
    f = c.fname("invoices")
    return Issue(
        "confirm", L("Deux appels pour le même mois", "Two invoices for the same month"),
        L(f"{f}, colonnes iddem, idbat et la période", f"{f}, columns iddem, idbat and the period"),
        L("Ces locataires ont plusieurs appels pour le même logement et le même mois. MAAGI conserve le premier et "
          "écarte les autres.",
          "These renters have several invoices for the same unit and the same month. MAAGI keeps the first one and "
          "sets the others aside."),
        L(["Locataire", "Logement", "Mois", "Appels", "Conservé"], ["Renter", "Unit", "Month", "Invoices", "Kept"]),
        rows,
        L("l'appel valable pour chaque mois, et la suppression des autres.",
          "the valid invoice for each month, and the others removed."))


def check_out_of_sequence(c):
    by_prefix = defaultdict(list)
    for r in c.rows("invoices"):
        m = NUMBER_RE.match(r.get("numappel") or "")
        if m:
            by_prefix[m.group(1)].append((c.month_of(r), m.group(2), r))
    rows = []
    for prefix, items in sorted(by_prefix.items()):
        lengths = Counter(len(n) for _, n, _ in items)
        usual = lengths.most_common(1)[0][0]
        # Numbers past a jump of more than 50 in the lease's numbering: typed by hand,
        # or placeholders (several of them can follow each other, as 9968, 9969).
        nums = sorted({int(n) for _, n, _ in items if len(n) == usual})
        jump_from = next((b for a, b in zip(nums, nums[1:]) if b > a + 50), None)
        for mo, n, r in items:
            odd_len = len(n) != usual
            jump = len(n) == usual and jump_from is not None and int(n) >= jump_from
            if odd_len or jump:
                rows.append([c.renter(r.get("iddem", "")), r.get("numappel"), str(r["_line"]),
                             {lang: month_label(mo, lang) for lang in LANGS}])
    if not rows:
        return None
    f = c.fname("invoices")
    return Issue(
        "confirm", L("Numéros d'appel hors séquence", "Invoice numbers out of sequence"),
        L(f"{f}, colonne numappel", f"{f}, column numappel"),
        L("Ces numéros ne suivent pas la numérotation des autres appels du même bail (longueur ou saut inhabituels). "
          "Ils peuvent avoir été saisis à la main ou remplacer un appel annulé.",
          "These numbers do not follow the numbering of the lease's other invoices (unusual length or jump). They may "
          "have been typed by hand or replace a cancelled invoice."),
        L(["Locataire", "Numéro", "Ligne", "Période"], ["Renter", "Number", "Row", "Period"]),
        rows,
        L("que ces appels sont valides, et s'ils remplacent d'autres appels.",
          "that these invoices are valid, and whether they replace other invoices."))


def check_commission_rates(c):
    rows = []
    for r in c.rows("hierarchy"):
        status = (r.get("lease_status") or "active").lower()
        if r.get("legacy_renter_id") and status in ("active", "actif", "") and num(r.get("rental_commission_rate")) <= 0:
            unit = " · ".join(x for x in (r.get("legacy_unit_id"), r.get("unit_number") or r.get("unit_description", "")[:30]) if x)
            rows.append([c.renter(r["legacy_renter_id"]), unit, str(r["_line"])])
    if not rows:
        return None
    f = c.fname("hierarchy")
    return Issue(
        "confirm", L("Baux actifs sans taux de commission", "Active leases without a commission rate"),
        L(f"{f}, colonne rental_commission_rate", f"{f}, column rental_commission_rate"),
        L("Aucune commission ne sera calculée sur les loyers de ces baux.",
          "No commission will be calculated on these leases' rent."),
        L(["Locataire", "Logement", "Ligne"], ["Renter", "Unit", "Row"]), rows,
        L("le taux de commission de chacun de ces baux.", "the commission rate of each of these leases."))


def check_duplicate_receipts(c):
    by = defaultdict(list)
    for p in c.rows("payments"):
        if p.get("idr"):
            by[p["idr"]].append(p)
    rows = []
    for receipt, ps in sorted(by.items()):
        appels = {p.get("numero_appel") for p in ps}
        if len(appels) > 1:
            rows.append([receipt, c.renter(ps[0].get("iddem", "")),
                         "; ".join(f"{p.get('numero_appel')} · {iso(p.get('datepaiement'))} · "
                                   f"{money(num(p.get('montant_total_loyer_paye')))}" for p in ps),
                         ", ".join(str(p["_line"]) for p in ps)])
    if not rows:
        return None
    f = c.fname("payments")
    return Issue(
        "confirm", L("Même numéro de reçu pour plusieurs paiements", "One receipt number for several payments"),
        L(f"{f}, colonne idr", f"{f}, column idr"),
        L("Un numéro de reçu identifie normalement un seul paiement. Pour n'en perdre aucun, MAAGI identifie chaque "
          "paiement par le reçu et l'appel.",
          "A receipt number normally identifies one payment. So that none is lost, MAAGI identifies each payment by the "
          "receipt and the invoice."),
        L(["Reçu", "Locataire", "Paiements (appel · date · montant)", "Lignes"],
          ["Receipt", "Renter", "Payments (invoice · date · amount)", "Rows"]),
        rows,
        L("qu'il s'agit de paiements distincts, et un numéro de reçu distinct pour chacun.",
          "that these are distinct payments, and a distinct receipt number for each."))


# A month named in a line's text ("Loyer Fév 26", "Juillet 2026"): the line is about that month, so
# the same line on two statements is suspicious. Recurring lines (commission, tax instalments) are not.
NAMED_MONTH = re.compile(r"\b(janv|f[ée]v|mars|avr|mai|juin|juil|ao[uû]t|sept|oct|nov|d[ée]c)[a-zéû]*\.?\s*'?\d{2,4}\b", re.I)


def check_statement_duplicates(c):
    by = defaultdict(list)
    for r in c.rows("expenses"):
        text = (r.get("libelle") or "").strip()
        if (r.get("categorie_depense") or "").strip().lower() == "commission" or not NAMED_MONTH.search(text):
            continue
        key = (r.get("idpro"), text.lower(), num(r.get("montant")))
        if key[1] and key[2]:
            by[key].append(r)
    rows = []
    for (_, text, amount), rs in by.items():
        statements = {r.get("idreleve") for r in rs}
        if len(rs) > 1 and len(statements) > 1:
            rows.append([f"{rs[0].get('nomp', '')} ({rs[0].get('idpro', '')})", rs[0].get("libelle", "")[:70],
                         money(amount), ", ".join(f"{r.get('idreleve') or '—'} ({iso(r.get('datereleve'))})" for r in rs),
                         ", ".join(str(r["_line"]) for r in rs)])
    if not rows:
        return None
    f = c.fname("expenses")
    return Issue(
        "confirm", L("Même dépense sur plusieurs relevés", "Same expense on several statements"),
        L(f"{f}", f"{f}"),
        L("La même ligne (même propriétaire, même libellé portant sur un mois donné, même montant) figure sur plusieurs "
          "relevés. MAAGI l'impute autant de fois au propriétaire.",
          "The same line (same owner, same text about a given month, same amount) is on several statements. MAAGI "
          "charges it to the owner as many times."),
        L(["Propriétaire", "Libellé", "Montant", "Relevés", "Lignes"], ["Owner", "Text", "Amount", "Statements", "Rows"]),
        rows,
        L("s'il s'agit de dépenses distinctes ou d'un doublon à retirer.",
          "whether these are distinct expenses or a duplicate to remove."),
        numeric=(2,))


def statement_lines_out(c, name):
    path = os.path.join(c.examples_dir, "statement-lines-out", name)
    if not os.path.exists(path):
        return []
    with open(path, encoding="utf-8", newline="") as f:
        return list(csv.DictReader(f))


def expense_line(c, ref):
    """The export row a transformed statement line came from: legacy:<line id>, or
    legacy:<statement>:<start of the text> when the line had no id."""
    parts = (ref or "").replace("legacy:", "", 1).split(":", 1)
    for r in c.rows("expenses"):
        if r.get("idsavedep") and r["idsavedep"] == parts[0]:
            return r
    if len(parts) == 2:
        for r in c.rows("expenses"):
            if r.get("idreleve") == parts[0] and (r.get("libelle") or "").strip().startswith(parts[1].strip()):
                return r
    return None


REVIEW_REASONS = {
    "no_rule": L("aucune règle ne reconnaît la ligne", "no rule recognises the line"),
    "purpose_conflict": L("plusieurs sens possibles", "more than one possible meaning"),
    "outside_period": L("date antérieure à la période", "date before the period"),
    "statement_total_mismatch": L("le relevé ne correspond pas à son total", "the statement does not match its total"),
}


def check_statement_lines_unplaced(c):
    rows = []
    for r in statement_lines_out(c, "review_items.csv"):
        src = expense_line(c, r.get("source_ref"))
        rows.append([r.get("description", "")[:80], money(num(r.get("amount"))), r.get("occurred_on", ""),
                     str(src["_line"]) if src else "—",
                     REVIEW_REASONS.get(r.get("reason", ""), L(r.get("reason", ""), r.get("reason", "")))])
    if not rows:
        return None
    f = c.fname("expenses")
    return Issue(
        "confirm", L("Lignes de relevé à préciser", "Statement lines to clarify"),
        L(f"{f}", f"{f}"),
        L("L'import n'a pas pu déterminer ce que représentent ces lignes. Elles sont mises de côté dans MAAGI, et l'agence "
          "les traite une à une (dépense du propriétaire, dépense de l'agence, avance, versement…).",
          "The import could not tell what these lines are. They are set aside in MAAGI, and the agency sorts them out one "
          "by one (owner expense, agency expense, advance, payout…)."),
        L(["Libellé", "Montant", "Date", "Ligne", "Raison"], ["Text", "Amount", "Date", "Row", "Reason"]),
        rows,
        L("ce que représente chaque ligne, et la bonne catégorie dans l'ancien logiciel.",
          "what each line is, and the right category in the previous software."),
        numeric=(1,))


def check_rent_paid_for_owner(c):
    rows = []
    for r in statement_lines_out(c, "expenses.csv"):
        if r.get("purpose") != "paid_on_owner_behalf" or not (r.get("description") or "").lower().startswith("loyer"):
            continue
        src = expense_line(c, r.get("reference"))
        owner = f"{src.get('nomp', '')} ({src.get('idpro', '')})" if src else ""
        rows.append([owner, r.get("description", "")[:70], money(num(r.get("amount"))), r.get("incurred_date", ""),
                     str(src["_line"]) if src else "—"])
    if not rows:
        return None
    f = c.fname("expenses")
    return Issue(
        "confirm", L("Loyers payés pour le compte du propriétaire", "Rent paid on the owner's behalf"),
        L(f"{f}, catégorie « Loyer »", f"{f}, category “Loyer”"),
        L("Ces lignes de catégorie « Loyer » sont traitées comme un paiement fait pour le propriétaire (par exemple son "
          "propre loyer réglé à son bailleur) et déduites de ce qui lui revient.",
          "These lines in the “Loyer” category are treated as a payment made for the owner (for example their own rent "
          "paid to their landlord) and deducted from what they are owed."),
        L(["Propriétaire", "Libellé", "Montant", "Date", "Ligne"], ["Owner", "Text", "Amount", "Date", "Row"]),
        rows,
        L("que ces lignes sont bien des paiements faits pour le propriétaire, et non des versements au propriétaire.",
          "that these lines are payments made for the owner, not payouts to the owner."),
        numeric=(2,))


def first_payment_total(r):
    """What a first payment collected: the amount received when given, else the amount
    calculated (advance rent and fees) plus the security deposit."""
    received = num(r.get("montant_total_encaisse"))
    return received if received > 0 else num(r.get("montant_total_calcule")) + num(r.get("mntcaution"))


def check_first_payments_to_owner(c):
    rows = []
    for r in c.rows("first_payments"):
        note = " ".join(str(v) for k, v in r.items() if k != "_line").lower()  # includes the unnamed notes
        if not re.search(r"re[çc]u par (le |la )?propr", note):  # "propriétaire", also misspelt
            continue
        d = iso(r.get("date_paiement_facture"))
        late = c.last_month and d[:7] > c.last_month
        rows.append([c.renter(r.get("iddem", "")), f"{r.get('nomp', '')} ({r.get('idpro', '')})", d,
                     money(first_payment_total(r)), str(r["_line"]),
                     L("date après la fin de la période" if late else "",
                       "date after the end of the period" if late else "")])
    if not rows:
        return None
    f = c.fname("first_payments")
    return Issue(
        "confirm", L("Premiers paiements reçus directement par le propriétaire",
                     "First payments received directly by the owner"),
        L(f"{f}", f"{f}"),
        L("Le premier paiement de ces locataires a été encaissé par le propriétaire, pas par l'agence. MAAGI le "
          "compte comme encaissé puis versé au propriétaire. Une date postérieure à la période exportée est "
          "probablement une erreur de saisie.",
          "These renters' first payment was received by the owner, not the agency. MAAGI counts it as collected then "
          "paid out to the owner. A date after the exported period is probably a typing error."),
        L(["Locataire", "Propriétaire", "Date", "Montant", "Ligne", "Remarque"],
          ["Renter", "Owner", "Date", "Amount", "Row", "Note"]),
        rows,
        L("la date réelle de chaque paiement, et qu'il a bien été remis au propriétaire.",
          "the real date of each payment, and that it was handed to the owner."),
        numeric=(3,))


def invoice_amount(r):
    """What an invoice row bills for its own period: rent and charges × periode, plus penalty."""
    if not (r.get("monthly_rent") or r.get("monthly_charge")):
        return num(r.get("mnt_total_du"))  # an export without the per-period columns
    p = max(int(num(r.get("periode")) or 1), 1)
    return (num(r.get("monthly_rent")) + num(r.get("monthly_charge"))) * p + num(r.get("penalty"))


def check_large_payments(c):
    inv = {}
    for r in c.rows("invoices"):
        inv.setdefault(r.get("numappel"), r)
    rows = []
    for p in c.rows("payments"):
        i = inv.get(p.get("numero_appel"))
        paid = num(p.get("montant_total_loyer_paye"))
        billed = invoice_amount(i) if i else 0
        if i and billed > 0 and paid > 2 * billed:
            rows.append([c.renter(p.get("iddem", "")), p["numero_appel"],
                         {lang: month_label(c.month_of(i), lang) for lang in LANGS},
                         money(billed), money(paid), iso(p.get("datepaiement")), str(p["_line"])])
    if not rows:
        return None
    f = c.fname("payments")
    return Issue(
        "confirm", L("Paiements très supérieurs à l'appel réglé", "Payments far larger than the invoice they settle"),
        L(f"{f}, colonne montant_total_loyer_paye, comparée à l'appel dans {c.fname('invoices')}",
          f"{f}, column montant_total_loyer_paye, compared with the invoice in {c.fname('invoices')}"),
        L("Ces paiements dépassent largement le montant de l'appel qu'ils règlent. MAAGI règle l'appel et garde le reste "
          "en avoir du locataire, imputé sur ses appels suivants. S'il s'agit de loyers payés d'avance, les mois "
          "concernés sont souvent ceux qui n'ont pas d'appel (voir les mois sans appel).",
          "These payments are far larger than the invoice they settle. MAAGI settles the invoice and keeps the rest as "
          "the renter's credit, applied to their next invoices. When it is rent paid in advance, the months concerned "
          "are often those without an invoice (see the months without an invoice)."),
        L(["Locataire", "Appel", "Période", "Montant appelé", "Payé", "Date", "Ligne"],
          ["Renter", "Invoice", "Period", "Invoiced", "Paid", "Date", "Row"]),
        rows,
        L("les mois que couvre chacun de ces paiements, et les appels correspondants s'ils ont été émis.",
          "the months each payment covers, and the matching invoices if they were issued."),
        numeric=(3, 4))


def check_payment_total_vs_detail(c):
    sh = c.s.get("payments")
    if not sh or not all(col in sh.header for col in ("montant_total_loyer_paye", "montantr", "chargelocr")):
        return None
    rows = []
    for p in sh.rows:
        total = num(p.get("montant_total_loyer_paye"))
        detail = num(p.get("montantr")) + num(p.get("chargelocr")) + num(p.get("mntpenalite"))
        if is_number(p.get("montant_total_loyer_paye")) and abs(total - detail) > TOL:
            rows.append([c.renter(p.get("iddem", "")), p.get("numero_appel", ""), money(total), money(detail),
                         money(total - detail), str(p["_line"])])
    if not rows:
        return None
    return Issue(
        "confirm", L("Total payé différent du détail du paiement", "Total paid different from the payment's detail"),
        L(f"{sh.name}, colonnes montant_total_loyer_paye, montantr, chargelocr et mntpenalite",
          f"{sh.name}, columns montant_total_loyer_paye, montantr, chargelocr and mntpenalite"),
        L("Le total payé devrait être la somme du loyer, des charges et des pénalités payés. MAAGI retient le total.",
          "The total paid should be the sum of the rent, charges and penalties paid. MAAGI keeps the total."),
        L(["Locataire", "Appel", "Total payé", "Loyer + charges + pénalités", "Écart", "Ligne"],
          ["Renter", "Invoice", "Total paid", "Rent + charges + penalties", "Difference", "Row"]),
        rows,
        L("le montant réellement payé et sa répartition.", "the amount actually paid and how it splits."),
        numeric=(2, 3, 4))


# ─── How the import handled it ───────────────────────────────────────────────

def check_invoices_without_issue_date(c):
    sh = c.s.get("invoices")
    if not sh or "datedb" not in sh.header:
        return None
    missing = [r for r in sh.rows if r.get("numappel") and not r.get("datedb")]
    if not missing:
        return None
    return Issue(
        "handled", L("Appels sans date d'émission", "Invoices without an issue date"),
        L(f"{sh.name}, colonne datedb", f"{sh.name}, column datedb"),
        L(f"La date d'émission est vide sur {len(missing)} des {len(sh.rows)} appels ({lines_text([r['_line'] for r in missing], 'fr')}). "
          "MAAGI leur donne la date de l'appel (dateappel).",
          f"The issue date is empty on {len(missing)} of the {len(sh.rows)} invoices ({lines_text([r['_line'] for r in missing], 'en')}). "
          "MAAGI gives them the invoice's date (dateappel)."),
        expected=L("confirmer que ces appels ont bien été émis, et renseigner leur date d'émission dans l'export.",
                   "confirm that these invoices were issued, and fill in their issue date in the export."))




def agency_rules(c):
    path = c.rules_path or os.path.join(c.examples_dir, "statement-line-rules.json")
    if not os.path.exists(path):
        path = os.path.join(os.path.dirname(c.s["expenses"].path), "statement-line-rules.json") if "expenses" in c.s else ""
    if not path or not os.path.exists(path):
        return []
    with open(path, encoding="utf-8") as f:
        return json.load(f).get("source_categories") or []


PURPOSES = {
    "payout": L("versement au propriétaire", "payout to the owner"),
    "owner_cost": L("dépense du propriétaire", "owner expense"),
    "reserve_held": L("provision conservée par l'agence", "money kept back by the agency"),
    "paid_on_owner_behalf": L("paiement pour le compte du propriétaire", "payment on the owner's behalf"),
    "agency_charge": L("commission de l'agence", "agency commission"),
}


def check_category_corrections(c, rules=None):
    rules = rules if rules is not None else agency_rules(c)
    rows = []
    for rule in rules:
        pats = [re.compile(p, re.I) for p in rule.get("when_description") or []]
        if not pats:
            continue
        labels = {x.lower() for x in rule.get("labels") or []}
        for r in c.rows("expenses"):
            if (r.get("categorie_depense") or "").strip().lower() in labels and any(p.search(r.get("libelle") or "") for p in pats):
                rows.append([f"{r.get('nomp', '')} ({r.get('idpro', '')})", (r.get("libelle") or "")[:70],
                             money(num(r.get("montant"))), r.get("categorie_depense", ""),
                             PURPOSES.get(rule.get("purpose"), L(rule.get("purpose", ""), rule.get("purpose", ""))),
                             str(r["_line"])])
    if not rows:
        return None
    f = c.fname("expenses")
    return Issue(
        "handled", L("Lignes classées dans une autre catégorie que celle de l'export",
                     "Lines classed in another category than the export's"),
        L(f"{f}, colonne categorie_depense", f"{f}, column categorie_depense"),
        L("Le libellé de ces lignes contredit leur catégorie. L'import suit le libellé.",
          "These lines' text contradicts their category. The import follows the text."),
        L(["Propriétaire", "Libellé", "Montant", "Catégorie de l'export", "Traitée comme", "Ligne"],
          ["Owner", "Text", "Amount", "Export category", "Treated as", "Row"]),
        rows,
        L("valider ce traitement, et corriger la catégorie dans l'ancien logiciel (par exemple « Versement » pour un "
          "virement au propriétaire).",
          "validate this treatment, and correct the category in the previous software (for example “Versement” for a "
          "transfer to the owner)."),
        numeric=(2,))


def check_expense_owner_ids(c):
    """idpro names the owner who bears an expense (the import uses it). idproprio is often
    empty, which is fine; filled with another owner, it contradicts idpro."""
    sh = c.s.get("expenses")
    if not sh or "idproprio" not in sh.header:
        return None
    rows = [[str(r["_line"]), f"{r.get('nomp', '')} ({r.get('idpro', '')})", r.get("idproprio", ""),
             (r.get("libelle") or "")[:70], money(num(r.get("montant")))]
            for r in sh.rows if r.get("idproprio") and r.get("idpro") and r["idproprio"] != r["idpro"]]
    if not rows:
        return None
    return Issue(
        "confirm", L("Dépenses dont idproprio contredit idpro", "Expenses whose idproprio contradicts idpro"),
        L(f"{sh.name}, colonnes idpro et idproprio", f"{sh.name}, columns idpro and idproprio"),
        L("MAAGI impute chaque dépense au propriétaire de la colonne idpro. Sur ces lignes, idproprio désigne un "
          "autre propriétaire.",
          "MAAGI charges each expense to the owner in the idpro column. On these rows, idproprio names another owner."),
        L(["Ligne", "Propriétaire (idpro)", "idproprio", "Libellé", "Montant"],
          ["Row", "Owner (idpro)", "idproprio", "Text", "Amount"]),
        rows,
        L("le propriétaire qui supporte chacune de ces dépenses.", "the owner who bears each of these expenses."),
        numeric=(4,))


def check_line_breaks_in_cells(c):
    rows = [[sh.name, ", ".join(str(n) for n in sh.line_breaks)] for sh in c.s.values() if sh.line_breaks]
    if not rows:
        return None
    return Issue(
        "handled", L("Retours à la ligne dans une cellule", "Line breaks inside a cell"),
        L("voir le tableau", "see the table"),
        L("Une cellule de ces lignes contient un retour à la ligne (souvent à la fin d'un numéro d'appel ou d'un mode de "
          "paiement), invisible dans le tableur. Lu tel quel, il coupe la ligne en deux. L'import le retire.",
          "A cell on these rows holds a line break (often at the end of an invoice number or a payment method), which "
          "the spreadsheet does not show. Read as is, it splits the row in two. The import removes it."),
        L(["Fichier", "Lignes"], ["File", "Rows"]), rows,
        L("retirer ces retours à la ligne dans le logiciel précédent.", "remove these line breaks in the previous software."))


def check_blank_rows(c):
    rows = [[s.name, str(s.blank)] for s in c.s.values() if s.blank >= 5]
    if not rows:
        return None
    return Issue(
        "handled", L("Lignes vides en fin de fichier", "Empty rows at the end of files"),
        L("voir le tableau", "see the table"),
        L("Ces fichiers contiennent des lignes vides (souvent ajoutées par le tableur). L'import les ignore, mais elles "
          "apparaissent comme des lignes en erreur dans son compte rendu.",
          "These files contain empty rows (often added by the spreadsheet). The import ignores them, but they show as "
          "rows in error in its summary."),
        L(["Fichier", "Lignes vides"], ["File", "Empty rows"]), rows,
        L("exporter sans les lignes vides.", "export without the empty rows."), numeric=(1,))


# ─── Report ──────────────────────────────────────────────────────────────────

FIX_CHECKS = [check_shifted_rows, check_duplicate_invoice_numbers, check_invoice_payment_renter, check_payments_without_invoice,
              check_overlapping_leases, check_opening_balance_vs_carryover, check_owner_balance_rows]
CONFIRM_CHECKS = [check_months_without_invoice, check_same_month_invoices, check_large_payments, check_payment_total_vs_detail,
                  check_out_of_sequence, check_commission_rates, check_duplicate_receipts,
                  check_statement_duplicates, check_statement_lines_unplaced, check_rent_paid_for_owner,
                  check_first_payments_to_owner, check_expense_owner_ids]
HANDLED_CHECKS = [check_line_breaks_in_cells, check_category_corrections, check_invoices_without_issue_date,
                  check_blank_rows]


# Each raw file, what the import made of it: (raw kind, transformed file sent to the import,
# import job type, the rows set aside on purpose — a transformed file of them, or the job's skipped).
SUMMARY_FILES = [
    ("hierarchy", None, "legacy_combo", "skipped"),
    ("invoices", "invoices-out/invoices.csv", "invoices", None),
    ("payments", "payments-out/renter-payments.csv", "renter_payments_invoice", None),
    ("first_payments", "premier-out/renter-payments.csv", "renter_payments_invoice", None),
    ("renter_balances", "openbal-out/renter-opening-balances.csv", "renter_opening_balances", "skipped"),
    ("owner_balances", "ownerbal-out/owner-opening-balances.csv", "owner_opening_balances", "skipped"),
    ("statements", "disbursements-out/owner-disbursements.csv", "owner_disbursements", None),
    ("expenses", None, ("expenses", "owner_disbursements"), "statement-lines-out/skipped.csv"),
]

T.update({
    "summary": {"fr": "Bilan de l'import", "en": "Import summary"},
    "summary_intro": {
        "fr": "Pour chaque fichier : les lignes qu'il contient, celles importées dans MAAGI, celles écartées "
              "volontairement (soldes à zéro, commissions que MAAGI recalcule, lignes vides non comptées), et celles "
              "qui n'ont pas pu être importées. Ces dernières sont détaillées dans les points « À corriger ».",
        "en": "For each file: the rows it holds, those imported into MAAGI, those set aside on purpose (zero balances, "
              "commissions MAAGI recalculates; empty rows are not counted), and those that could not be imported. The "
              "last are detailed in the “To correct” points.",
    },
    "col_file": {"fr": "Fichier", "en": "File"},
    "col_rows": {"fr": "Lignes", "en": "Rows"},
    "col_imported": {"fr": "Importées", "en": "Imported"},
    "col_aside": {"fr": "Écartées volontairement", "en": "Set aside on purpose"},
    "col_missing": {"fr": "Non importées", "en": "Not imported"},
})


def read_csv_rows(path):
    if not path or not os.path.exists(path):
        return []
    with open(path, encoding="utf-8", newline="") as f:
        return list(csv.DictReader(f))


def import_summary(c, db_dir):
    """Rows per raw file: in the file, imported, set aside on purpose, not imported."""
    jobs = read_csv_rows(os.path.join(db_dir, "jobs.csv")) if db_dir else []
    if not jobs:
        return []
    # A job is matched by its type and the transformed file it imported; two jobs of the same
    # file (payments, then first payments) are taken in order.
    used, rows = set(), []

    def job(kind_type, file_name=None):
        for i, j in enumerate(jobs):
            if i in used or j.get("type") != kind_type:
                continue
            if file_name and j.get("file_name") != file_name:
                continue
            used.add(i)
            return j
        return None

    for kind, sent, job_type, aside in SUMMARY_FILES:
        if kind not in c.s:
            continue
        in_file = len(c.rows(kind))
        imported = set_aside = 0
        types = job_type if isinstance(job_type, tuple) else (job_type,)
        for t in types:
            name = os.path.basename(sent) if sent else None
            if kind == "expenses":
                name = "expenses.csv" if t == "expenses" else "owner_payouts.csv"
            j = job(t, name)
            if j:
                imported += int(num(j.get("ok")))
                if aside == "skipped":
                    set_aside += int(num(j.get("skipped")))
        if aside and aside != "skipped":
            set_aside += len(read_csv_rows(os.path.join(c.examples_dir, aside)))
        if set_aside >= c.s[kind].blank:
            set_aside -= c.s[kind].blank  # a job that counts the file's empty rows as skipped
        rows.append([c.fname(kind), in_file, imported, set_aside, max(in_file - imported - set_aside, 0)])
    return rows


def build_issues(c, job_rows=()):
    issues = []
    for check in FIX_CHECKS:
        issues.append(check(c))
    issues.insert(5, check_import_rejections(c, job_rows))
    issues.append(check_opening_balance_vs_carryover(c, opposite_only=False))
    for check in CONFIRM_CHECKS + HANDLED_CHECKS:
        issues.append(check(c))
    return [i for i in issues if i]


CSS = """
:root{--ink:#1f2933;--muted:#5f6b7a;--line:#d9dee5;--soft:#f4f6f8;--accent:#1d4e89;
--fix:#b42318;--confirm:#a15c07;--handled:#5b3fa0;}
*{box-sizing:border-box}
body{margin:0;background:#fff;color:var(--ink);font:14px/1.5 "Helvetica Neue",Arial,sans-serif}
.page{max-width:880px;margin:0 auto;padding:32px 24px 48px}
h1{color:var(--accent);font-size:26px;line-height:1.2;margin:0 0 6px;text-wrap:balance}
.sub{color:var(--muted);margin:0 0 18px}
.intro{margin:0 0 8px}
.small{color:var(--muted);font-size:12.5px;margin:0 0 20px}
.cards{display:flex;flex-wrap:wrap;gap:12px;margin:0 0 28px}
.card{flex:1 1 170px;border:1px solid var(--line);border-radius:6px;padding:12px 14px}
.card b{display:block;font-size:24px;line-height:1.1}
.card span{display:block;font-weight:600}
.card small{color:var(--muted)}
.card.fix b{color:var(--fix)}.card.confirm b{color:var(--confirm)}.card.handled b{color:var(--handled)}
h2{color:var(--accent);font-size:19px;border-bottom:2px solid var(--accent);padding-bottom:6px;margin:30px 0 14px}
.issue{border-left:4px solid var(--line);padding:2px 0 2px 14px;margin:0 0 22px}
.issue h3,.files{break-after:avoid}
tr{break-inside:avoid}
.issue.fix{border-color:var(--fix)}.issue.confirm{border-color:var(--confirm)}.issue.handled{border-color:var(--handled)}
.issue h3{font-size:15.5px;margin:0 0 4px;display:flex;gap:8px;align-items:baseline;flex-wrap:wrap}
.badge{font-size:10.5px;letter-spacing:.06em;color:#fff;border-radius:3px;padding:2px 6px;font-weight:700}
.fix .badge{background:var(--fix)}.confirm .badge{background:var(--confirm)}.handled .badge{background:var(--handled)}
.files{color:var(--muted);font-size:12.5px;margin:0 0 6px}
.issue p{margin:6px 0}
.tablewrap{overflow-x:auto}
table{border-collapse:collapse;width:100%;font-size:12.5px;margin:8px 0}
th{background:var(--soft);text-align:left;font-weight:600;padding:6px 8px;border-bottom:1px solid var(--line)}
td{padding:6px 8px;border-bottom:1px solid var(--line);vertical-align:top}
td.n,th.n{text-align:right;font-variant-numeric:tabular-nums;white-space:nowrap}
code{font-family:Menlo,Consolas,monospace;font-size:12px;background:var(--soft);padding:0 3px;border-radius:2px}
.expected{margin-top:8px}
.none{color:var(--muted);font-style:italic}
footer{border-top:1px solid var(--line);margin-top:32px;padding-top:10px;color:var(--muted);font-size:12px}
@page{size:A4;margin:16mm 14mm}
@media print{.page{padding:0;max-width:none}}
"""


def esc(text):
    """Escapes report text for an HTML text node (no attribute holds report text)."""
    return _html.escape(str(text), quote=False)


def cell(v, lang):
    if isinstance(v, dict):
        v = v.get(lang, "")
    return esc(str(v))


def render_html(issues, c, lang, agency, when, files_checked, summary=()):
    counts = Counter(i.kind for i in issues)
    out = [f'<!DOCTYPE html><html lang="{lang}"><head><meta charset="utf-8">',
           '<meta name="viewport" content="width=device-width, initial-scale=1">',
           f"<title>{esc(agency)} — {tr('title', lang)}</title><style>{CSS}</style></head><body><div class=\"page\">",
           f"<h1>{esc(agency)} — {tr('title', lang)}</h1>"]
    period = ""
    if c.first_month and c.last_month:
        period = f" · {tr('period', lang)} : {month_label(c.first_month, lang)} – {month_label(c.last_month, lang)}"
        if lang == "en":
            period = period.replace(" :", ":")
    out.append(f'<p class="sub">{esc(when)}{esc(period)}</p>')
    out.append(f'<p class="intro">{tr("intro", lang)}</p>')
    sep = " : " if lang == "fr" else ": "
    out.append(f'<p class="small">{tr("files_checked", lang)}{sep}{esc(", ".join(files_checked))}. '
               f'{tr("rows_note", lang, cur=c.currency)}</p>')
    out.append('<div class="cards">')
    for kind in ("fix", "confirm", "handled"):
        out.append(f'<div class="card {kind}"><b>{counts.get(kind, 0)}</b><span>{tr(kind, lang)}</span>'
                   f'<small>{tr(kind + "_sub", lang)}</small></div>')
    out.append("</div>")
    if summary:
        out.append(f"<h2>{tr('summary', lang)}</h2><p>{tr('summary_intro', lang)}</p>")
        heads = [tr(k, lang) for k in ("col_file", "col_rows", "col_imported", "col_aside", "col_missing")]
        head = "".join(f'<th class="{"n" if k else ""}">{esc(h)}</th>' for k, h in enumerate(heads))
        body = "".join("<tr>" + "".join(
            f'<td class="{"n" if k else ""}">{"<b>" + esc(v) + "</b>" if k == 4 and v else esc(v)}</td>'
            for k, v in enumerate(r)) + "</tr>" for r in summary)
        out.append(f'<div class="tablewrap"><table class="summary"><thead><tr>{head}</tr></thead><tbody>{body}</tbody></table></div>')
    if not issues:
        out.append(f'<p class="none">{tr("nothing", lang)}</p>')
    n = 0
    for kind in ("fix", "confirm", "handled"):
        group = [i for i in issues if i.kind == kind]
        out.append(f"<h2>{tr(kind, lang)}</h2>")
        if kind == "handled" and group:
            out.append(f"<p>{tr('handled_intro', lang)}</p>")
        if not group:
            out.append(f'<p class="none">{tr("none_section", lang)}</p>')
        for i in group:
            n += 1
            out.append(f'<section class="issue {kind}"><h3><span class="badge">{tr("badge_" + kind, lang)}</span>'
                       f'{n}. {esc(i.title[lang])}</h3>')
            out.append(f'<p class="files"><b>{tr("file", lang)}{sep}</b>{esc(i.files[lang])}</p>')
            if i.body:
                out.append(f"<p>{esc(i.body[lang])}</p>")
            if i.rows:
                head = "".join(f'<th class="{"n" if k in i.numeric else ""}">{esc(h)}</th>'
                               for k, h in enumerate(i.columns[lang]))
                body = "".join("<tr>" + "".join(f'<td class="{"n" if k in i.numeric else ""}">{cell(v, lang)}</td>'
                                                for k, v in enumerate(r)) + "</tr>" for r in i.rows)
                out.append(f'<div class="tablewrap"><table><thead><tr>{head}</tr></thead><tbody>{body}</tbody></table></div>')
            if i.expected:
                label = tr("to_confirm" if kind == "confirm" else "expected", lang)
                out.append(f'<p class="expected"><b>{label}{sep}</b>{esc(i.expected[lang])}</p>')
            out.append("</section>")
    out.append(f"<footer>{tr('footer', lang, date=when)}</footer></div></body></html>")
    return "\n".join(out)


def read_job_errors(path):
    if not path or not os.path.exists(path):
        return []
    with open(path, encoding="utf-8", newline="") as f:
        return list(csv.DictReader(f))


def date_label(d, lang):
    return f"{d.day} {MONTHS[lang][d.month - 1]} {d.year}" if lang == "fr" else f"{d.day} {MONTHS[lang][d.month - 1]} {d.year}"


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--raw-dir", required=True, help="folder of the agency's raw export files")
    ap.add_argument("--examples-dir", required=True, help="the tenant's examples dir (transformed files, agency rules)")
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--agency", default="")
    ap.add_argument("--job-errors", help="CSV of rejected rows (type, error) from reconcile-import.sh")
    ap.add_argument("--db-dir", help="reconcile-import.sh's database exports (jobs.csv): the import summary")
    ap.add_argument("--reconcile-to", default="", help="YYYY-MM: last month of the period")
    ap.add_argument("--date", default="", help="YYYY-MM-DD of the check (default today)")
    ap.add_argument("--currency", default="FCFA")
    ap.add_argument("--agency-rules", default="", help="the agency's statement-line-rules.json")
    for kind in RAW:
        ap.add_argument(f"--{kind.replace('_', '-')}", dest=kind, help=f"path of the {kind} file (else found in --raw-dir)")
    args = ap.parse_args(argv)

    sheets = load_sheets(args.raw_dir, {k: getattr(args, k) for k in RAW})
    c = Context(sheets, args.examples_dir, args.reconcile_to, args.currency, args.agency_rules)
    issues = build_issues(c, read_job_errors(args.job_errors))
    summary = import_summary(c, args.db_dir)
    when = date.fromisoformat(args.date) if args.date else date.today()
    agency = args.agency or os.path.basename(os.path.normpath(args.examples_dir))
    files_checked = [f"{s.name} ({len(s.rows)})" for s in sorted(sheets.values(), key=lambda s: s.name)]
    os.makedirs(args.out_dir, exist_ok=True)
    written = []
    for lang in LANGS:
        path = os.path.join(args.out_dir, f"agency-data-report.{lang}.html")
        with open(path, "w", encoding="utf-8") as f:
            f.write(render_html(issues, c, lang, agency, date_label(when, lang), files_checked, summary))
        written.append(path)
    counts = Counter(i.kind for i in issues)
    print(f"agency data report: {counts.get('fix', 0)} to correct, {counts.get('confirm', 0)} to confirm, "
          f"{counts.get('handled', 0)} handled → {', '.join(written)}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
