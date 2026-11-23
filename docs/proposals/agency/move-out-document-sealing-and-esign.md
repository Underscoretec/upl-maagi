# Move-out document sealing (Tier 1) and e-signature options

## Revision history

| Date | Version | Notes |
|---|---|---|
| 2026-10-24 | 0.1 | Initial proposal — cryptographically seal the generated état des lieux / solde de tout compte PDFs (PAdES + RFC-3161 timestamp) as the pragmatic Tier-1 e-signature, with a survey of open-source options and a path to a Tier-2 signing platform. |

## 1. Summary

The move-out flow already **captures** signatures (typed / drawn / uploaded, in `rental.condition_report_signatures`) and **generates** documents (the signed exit report `move_condition_report` → EDL-, the settlement `move_out_settlement` → STC-). What it does not yet do is make those PDFs **tamper-evident**: there is no cryptographic seal, so a generated PDF could be altered after the fact with no technical trace.

**Tier 1** adds that seal: after a document is rendered, apply a **PAdES** digital signature plus an **RFC-3161 trusted timestamp**, embedding the captured signatures as the visible appearance. This is self-hosted, needs no signing-platform vendor, and gives legal-grade tamper-evidence. It builds directly on the `esign` method already accepted by the signature API (today a no-op placeholder alongside typed/drawn/uploaded).

**Tier 2** (a full remote "send for signature" ceremony via an open-source platform) is sketched for later and is out of scope here.

## 2. Context — current state

- Capture: `ConditionReportSignature{role, method ∈ {typed, drawn, uploaded_pdf, esign}, signatory_name, signed_at, signature_file_id}`.
- Generation: documents module renders Handlebars → HTML → ChromeDP → PDF → S3 (`DocumentGenerationService.GenerateDocument`). The état folds in the comparison + both signatures; the solde renders the Ressources/Dépenses ledger.
- Gap: the rendered PDF is not cryptographically signed; "esign" is a stub.

## 3. Open-source options

### 3a. Signature *platforms* (self-hosted "send for signature")
Full signer invites, multi-party fields, audit trail, API/embeddable UI.

| Project | Stack | License (verify current) | Notes |
|---|---|---|---|
| **DocuSeal** | Ruby on Rails | AGPL-3.0 (+ paid) | Best API + embeddable field builder; Docker self-host. Easiest to integrate. |
| **Documenso** | TS / Next.js | AGPL-3.0 (+ enterprise) | Most polished UX; certificate-sealed PDFs; API/webhooks. |
| **OpenSign** | Node + Parse / React | AGPL-3.0 | Templates, signer workflows, API. |

**AGPL caveat:** self-hosting / API use as-is is generally fine; copyleft obligations trigger if the project is *modified* and exposed as a service. Confirm with counsel for the deployment.

### 3b. PDF-signing *libraries* (seal a PDF we already generate) — the Tier-1 engine
Apply a PAdES/PKCS#7 signature (optionally LTV + timestamp) to the generated PDF; the visible appearance carries the captured signature.

| Library | Language | License | Notes |
|---|---|---|---|
| **digitorus/pdfsign** | Go | BSD | In-process signing in our Go backend — the natural fit. |
| **pyHanko** | Python | MIT | Most complete: PAdES-B-LTA, LTV, RFC-3161 timestamps, validation. Run as a sidecar. |
| **Apache PDFBox** | Java | Apache-2.0 | Mature; needs a JVM. |
| **iText 7** | Java | AGPL / commercial | Strong signing; license-sensitive. |
| **pdfcpu** | Go | Apache-2.0 | PDF toolkit; signing support is limited vs pdfsign. |
| **unipdf (UniDoc)** | Go | AGPL / commercial | Capable but restrictive license. |

## 4. Decision

**Ship Tier 1 with a Go in-process seal (`digitorus/pdfsign`), escalating to a pyHanko sidecar only if we need LTV / long-term validation.** Rationale: no vendor, stays in the generation pipeline, and `digitorus/pdfsign` matches the Go backend. pyHanko is the fallback when B-LTA / validation-grade archival is required (it is materially more complete than any Go option).

## 5. Design (Tier 1)

### 5.1 Where it hooks in
A **sealing step after `generatePDF`** in the documents module (before the final `SetContent`/S3 upload), applied to the sealable document types (`move_condition_report`, `move_out_settlement`; extensible to avis/receipts later). Flagged (`document_sealing_enabled`), default off, so rollout is controlled.

- Input: the rendered PDF bytes + the signing material.
- Output: a PAdES-signed PDF (replaces the stored bytes); record `sealed=true` + the signature metadata (signer, timestamp, cert subject) on the document.

### 5.2 Signing material (the cert)
PAdES needs an X.509 cert + key (PKCS#12). Two models:
- **Platform/organizational seal (recommended MVP):** one platform (or per-agency) **organizational certificate** seals the document "as issued by the agency" — the documents are agency artifacts, not personal qualified signatures. Store the P12 in secrets/**Vault**; never in the repo or DB.
- **Per-signer qualified certificates:** required only for *qualified* e-signatures (see §6) — needs a QTSP and per-person certs; out of Tier-1 scope.

Start with an organizational seal; the visible appearance lists the captured party signatures (renter + agency, with method + date) so the human intent is on the page and the crypto seal guarantees integrity.

### 5.3 Timestamp (trusted time)
Add an **RFC-3161 timestamp** from a TSA (e.g. a configured TSA URL; freeTSA.org for dev, a local/commercial TSA for prod) → yields **PAdES-B-T**. This proves *when* the document existed, independent of the agency clock — important for a settlement. LTV (B-LTA, embedding revocation data for long-term validation) is the pyHanko escalation.

### 5.4 Validation (optional, later)
A verify endpoint/CLI (pyHanko validates best) to confirm a stored/uploaded PDF's seal + timestamp, for disputes.

### 5.5 Config
- `document_sealing_enabled` flag (default off).
- TSA URL, cert reference (Vault path) — platform config, optionally per-tenant (a country-pack / tenant dimension if agencies bring their own org cert).

## 6. Legal note (CI / OHADA / eIDAS)

- **Simple** e-signature = what we capture today (typed/drawn/uploaded + audit trail).
- **Advanced** = uniquely linked to the signer + tamper-evident — a PAdES seal + TSA moves toward this.
- **Qualified** = advanced + a qualified certificate from a **QTSP** on a qualified device — highest legal weight; needs a CA, not an OSS concern.

For OHADA / Ivorian recognition, **PAdES + a trusted timestamp (Tier 1)** is the pragmatic sweet spot for agency-issued documents; qualified signatures are only needed where the law demands them. Confirm specifics with counsel.

## 7. Phasing

| Phase | Delivers |
|---|---|
| **t1a** | Seal `move_condition_report` + `move_out_settlement` on generation with an organizational cert via `digitorus/pdfsign`; `document_sealing_enabled` flag; Vault-stored P12; record seal metadata. |
| **t1b** | RFC-3161 timestamp (PAdES-B-T) + a verify path (pyHanko) for LTV/validation. |
| **Tier 2** (separate) | Integrate a self-hosted platform (DocuSeal recommended) and map the `esign` method to it: request → signer portal → webhook → store the signed PDF as `signature_file_id` + mark the report/settlement signed. |

## 8. Open questions

1. **Cert source** — self-signed organizational cert (cheapest; tamper-evidence only) vs a CA-issued org cert (trusted chain) vs per-agency certs (tenant dimension)?
2. **Seal timing** — on document generation, or only on finalize (settlement) / full-signature (état)?
3. **TSA** — which timestamp authority for prod (cost, availability, jurisdiction)?
4. **Go seal vs pyHanko sidecar** — start Go (`pdfsign`) and add the sidecar only for LTV, or go straight to pyHanko for validation-grade from day one?
5. **Scope** — seal only move-out documents, or extend the sealing step to avis/receipts too?

## 9. References

- `docs/proposals/agency/move-out-inspection-and-settlement.md` (the capture + documents this seals).
- Signature capture: `rental.condition_report_signatures` (method incl. `esign`).
- Document generation: documents module (`DocumentGenerationService`, ChromeDP renderer).
- Libraries: digitorus/pdfsign (Go), pyHanko (Python); platforms: DocuSeal, Documenso, OpenSign.
