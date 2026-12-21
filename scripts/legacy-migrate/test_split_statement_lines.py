#!/usr/bin/env python3
"""Unit tests for split_statement_lines.py (statement-line classification)."""

import os
import sys
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

import split_statement_lines as s  # noqa: E402

HERE = os.path.dirname(os.path.abspath(__file__))
AGENCY = os.path.join(HERE, "examples", "kcra", "statement-line-rules.json")
COLS = {"owner": "idpro", "statement": "idreleve", "date": "datereleve", "ref": "idsavedep",
        "description": "libelle", "amount": "montant"}


def row(text, amount="100000", sid="4604", ref=None, owner="110", date="2026-04-20"):
    return {"idpro": owner, "idreleve": sid, "datereleve": date, "idsavedep": ref or text[:8],
            "libelle": text, "montant": amount}


class ClassifyTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rules = s.load_rules(country="CI", agency_path=AGENCY)

    def c(self, text, category=""):
        return s.classify(text, self.rules, category)

    def test_costs_by_category_with_precedence(self):
        self.assertEqual(self.c("Règlement Facture CIE Période du 04/01/26")["category"], "utilities")
        self.assertEqual(self.c("Provision Acompte Impôt 2026")["category"], "property_tax")
        self.assertEqual(self.c("Assignation en expulsion SEAN Fidèle")["category"], "professional_legal")
        self.assertEqual(self.c("Provision Sécurité Mai 2026 Dokui (SEVEN FORCE)")["category"], "security")
        self.assertEqual(self.c("TRAVAUX DE NETTOYAGE- APPARTEMENT 2 PIECES")["category"], "repair",
                         "works before services when both match")
        self.assertEqual(self.c("Provision Sécurité Mai 2026")["purpose"], "owner_cost")

    def test_agency_charges_are_skipped_including_agency_wording(self):
        self.assertEqual(self.c("Commission Agire Group")["purpose"], "agency_charge")
        self.assertEqual(self.c("Com. Pas de porte Mme KOUAME Carine")["purpose"], "agency_charge")

    def test_payouts_channels_and_third_parties(self):
        om = self.c("Orange Money à M. KOUASSI Yves")
        self.assertEqual((om["purpose"], om["channel"], om["recipient_type"]), ("payout", "orange_money", "owner"))
        rel = self.c("Remise de fonds au beau père M. TEH Toh")
        self.assertEqual((rel["purpose"], rel["channel"], rel["recipient_type"]), ("payout", "cash", "third_party"))
        bank = self.c("Virement sur compte BBG M. N'ZI")
        self.assertEqual((bank["purpose"], bank["channel"]), ("payout", "bank_transfer"))

    def test_a_transfer_naming_a_cost_pays_a_vendor(self):
        c = self.c("Transfert WAVE au N° 01 43 19 19 64 (Prestataire Ramassage Ordures  M. INZA)")
        self.assertEqual((c["purpose"], c["category"], c["channel"]), ("owner_cost", "cleaning", "wave"))

    def test_advances(self):
        cost = self.c("Avance ( Travaux de Jardinage)")
        # "Travaux" (works) wins over gardening (a service): works before services.
        self.assertEqual((cost["purpose"], cost["funded_by"], cost["category"]), ("owner_cost", "agency_advance", "repair"))
        cash = self.c("Avance à Monsieur KOUAME René")
        self.assertEqual((cash["purpose"], cash["funded_by"]), ("payout", "agency_advance"))
        rent = self.c("Avance ( Loyer Fév 26 MARBRE DE LUXE)")
        self.assertEqual(rent["purpose"], "payout", "rent the agency advanced to the owner is cash to the owner")
        self.assertEqual(self.c("Remboursement prêt à M. KOUAME (01 Juin 2026)")["purpose"], "advance_recovery")
        self.assertEqual(self.c("Remboursement AGIRE GROUP (Loyer Déc 25 - Janv 26)")["purpose"], "advance_recovery",
                         "agency wording comes from the agency rules file")

    def test_refunds_reserves_and_rent_lines(self):
        self.assertEqual(self.c("Remboursement Caution Mme IRIE LOU")["purpose"], "renter_refund")
        self.assertEqual(self.c("Remboursement Location Appartement M. KAMAGATE Issouf")["purpose"], "renter_refund")
        self.assertEqual(self.c("Provision travaux")["purpose"], "reserve_held")
        self.assertEqual(self.c("Loyer Avril 26 OPEN GATES")["purpose"], "paid_on_owner_behalf",
                         "owners don't collect rent: a rent line is their own rent, paid for them")
        works = self.c("Loyer Fév 26 M. OUEDRAOGO Chamsedine ( Travaux plomberie)")
        self.assertEqual((works["purpose"], works["category"]), ("owner_cost", "repair"), "the rent paid for the works")
        got = self.c("Le montant a été encaissé par le propriétaire le 01 novembre 2025.")
        self.assertEqual(got["purpose"], "payout", "money the owner received is a payout")
        self.assertEqual(self.c("Frais VISA CANADA")["purpose"], "paid_on_owner_behalf")

    def test_the_export_category_settles_the_purpose(self):
        cases = [
            ("Commission Agire Group", "Commission", "agency_charge", ""),
            ("Acompte Impôt 2026", "Impôt", "owner_cost", "property_tax"),
            ("Loyer Fév 26 M. OUEDRAOGO Chamsedine ( Travaux plomberie)", "Travaux", "owner_cost", "repair"),
            ("Provision Sécurité Mai 2026", "Provision", "reserve_held", "security"),
            ("Loyer Mars 26 Appartement Zone 4 (Mme BALDE)", "Loyer", "paid_on_owner_behalf", ""),
            ("Envoi au propriétaire", "versement orange money", "payout", ""),
        ]
        for text, category, purpose, cost in cases:
            c = self.c(text, category)
            self.assertEqual((c["purpose"], c["category"]), (purpose, cost), text)
        bill = self.c("Règlement facture plombier", "Avance facture")
        self.assertEqual((bill["purpose"], bill["funded_by"]), ("owner_cost", "agency_advance"))
        self.assertEqual(self.c("Complément frais de location Studio", "autre")["reason"], "no_rule",
                         "'autre' falls back to the description")
        nsia = self.c("Provision ( Montant à virer sur compte NSIA Mme N'ZI)", "Provision")
        self.assertEqual((nsia["purpose"], nsia["channel"]), ("payout", "bank_transfer"),
                         "the agency file turns its transfers filed under Provision into payouts")
        self.assertEqual(self.c("Provision Ramassage ordures Juin 26", "Provision")["purpose"], "reserve_held")

    def test_what_goes_to_review(self):
        self.assertEqual(self.c("Complément frais de location Studio")["reason"], "no_rule")
        c = self.c("Loyer Fév 26 virement au propriétaire")
        self.assertEqual((c["purpose"], c["reason"]), ("review", "purpose_conflict"))


class SplitTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rules = s.load_rules(country="CI", agency_path=AGENCY)

    def test_each_line_lands_in_one_place(self):
        rows = [
            row("Commission Agire Group", "264000", ref="1"),
            row("Prestataire Sécurité Mars 26  SEVEN FORCE)", "250000", ref="2"),
            row("Remise de fonds au beau père M. TEH Toh", "1000000", ref="3"),
            row("Remboursement prêt à M. KOUAME (01 Juin 2026)", "700000", ref="4", owner="23", date="2026-07-20"),
            row("Complément frais de location Studio", "85000", ref="5"),
            row("Commission Agire Group pas de porte", "0", ref="6"),
        ]
        out, summary = s.split(rows, self.rules, COLS)
        self.assertEqual({k: v["lines"] for k, v in summary.items()},
                         {"expenses": 1, "owner_payouts": 1, "advances": 1, "review_items": 1, "skipped": 2})
        e = out["expenses"][0]
        self.assertEqual((e["category"], e["purpose"], e["bearer_type"], e["status"], e["vendor_name"]),
                         ("security", "owner_cost", "owner", "paid", ""), "names never become vendors")
        p = out["owner_payouts"][0]
        self.assertEqual((p["net_amount"], p["payment_method"], p["status"]), (1000000, "cash", "completed"))
        a = out["advances"][0]
        self.assertEqual((a["paid_on"], a["recovered_on"], a["legacy_owner_id"]), ("2026-06-01", "2026-07-20", "23"))
        self.assertEqual(out["review_items"][0]["source_ref"], "legacy:5")

    def test_outside_period_and_statement_totals(self):
        rows = [row("Le montant a été encaissé par le propriétaire le 01 novembre 2025.", "2200000", sid="4411", ref="1"),
                row("Facture CIE du 15 décembre 2025", "40000", sid="4411", ref="4"),
                row("Orange Money à M. TRAORE", "180000", sid="9", ref="2"),
                row("Commission Agire Group", "20000", sid="9", ref="3")]
        out, _ = s.split(rows, self.rules, COLS, period_start="2026-01-01", statement_totals={"9": 20000})
        reasons = sorted(r["reason"] for r in out["review_items"])
        self.assertEqual(reasons, ["outside_period", "statement_total_mismatch"])
        self.assertEqual(out["owner_payouts"][0]["statement_line_ref"], "legacy:1",
                         "a payout is dated by its statement, whatever date its text names")
        self.assertEqual(len(out["skipped"]), 1, "commission is skipped even on a statement that doesn't add up")

    def test_reads_the_category_column(self):
        rows = [dict(row("Loyer Mars 26 Appartement Zone 4 (Mme BALDE)", "660000", ref="1"), categorie_depense="Loyer")]
        out, _ = s.split(rows, self.rules, dict(COLS, category="categorie_depense"))
        self.assertEqual(out["expenses"][0]["purpose"], "paid_on_owner_behalf")


class ReadRowsTest(unittest.TestCase):
    def test_finds_the_header_below_blank_rows(self):
        import tempfile
        with tempfile.NamedTemporaryFile("w", suffix=".csv", delete=False, encoding="utf-8") as f:
            f.write(",,,\n,,,\nidpro,libelle,montant\n23,Orange Money à M. KOUAME,50000\n")
        try:
            rows = s.read_rows(f.name, required=("idpro", "libelle", "montant"))
        finally:
            os.unlink(f.name)
        self.assertEqual(rows, [{"idpro": "23", "libelle": "Orange Money à M. KOUAME", "montant": "50000"}])


if __name__ == "__main__":
    unittest.main()
