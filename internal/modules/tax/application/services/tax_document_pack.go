package services

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_document_pack.go — the document pack (property tax redesign P0.5c): the documents of chosen years and kinds in
// one download (a ZIP), the files held in one folder per year, and a contents list naming every document of the
// selection with what is in the pack and, for those not in it, why (missing, being collected, not available and the
// reason, held without a file). The agency builds it from the taxpayer's documents page; the owner from the portal.

// Limits of one pack.
const (
	DocumentPackMaxFiles = 300
	DocumentPackMaxBytes = 200 << 20
)

// WithFileReader adds reading stored files, to put them in the document pack.
func (s *TaxDocumentService) WithFileReader(r OwnerTaxReceiptFiles) *TaxDocumentService {
	s.fileReader = r
	return s
}

// DocumentPackRequest selects the documents of a pack: the years (from, to) and the kinds (empty: all).
type DocumentPackRequest struct {
	FromYear int
	ToYear   int
	Kinds    []string
	Language string
}

// DocumentPack is a built pack.
type DocumentPack struct {
	Filename string
	Content  []byte
	Files    int
}

// DocumentPack builds a taxpayer's document pack.
func (s *TaxDocumentService) DocumentPack(ctx context.Context, tenantID, profileID sharedDomain.ID, req DocumentPackRequest) (*DocumentPack, error) {
	f, err := s.facts(ctx, tenantID, profileID)
	if err != nil {
		return nil, err
	}
	return s.buildPack(ctx, tenantID, f, req)
}

// MyDocumentPack builds the pack of one of the owner's taxpayer profiles (owner portal).
func (s *TaxDocumentService) MyDocumentPack(ctx context.Context, tenantID, ownerID, profileID sharedDomain.ID, req DocumentPackRequest) (*DocumentPack, error) {
	if !s.ownsProfile(ctx, tenantID, ownerID, profileID) {
		return nil, domain.NewFiscalError(domain.ErrCodeDocumentsTaxpayerUnknown, "taxpayer not found")
	}
	return s.DocumentPack(ctx, tenantID, profileID, req)
}

func (s *TaxDocumentService) buildPack(ctx context.Context, tenantID sharedDomain.ID, f *interfaces.TaxpayerDocumentFacts, req DocumentPackRequest) (*DocumentPack, error) {
	now := s.now()
	if req.ToYear == 0 || req.ToYear > now.Year() {
		req.ToYear = now.Year()
	}
	if req.FromYear == 0 {
		req.FromYear = f.FirstYear
	}
	if req.FromYear == 0 || req.FromYear > req.ToYear {
		req.FromYear = req.ToYear
	}
	kinds := map[string]bool{}
	for _, k := range req.Kinds {
		if k = strings.TrimSpace(k); k != "" {
			kinds[k] = true
		}
	}
	lang := req.Language
	if lang != "en" {
		lang = "fr"
	}
	docs := BuildTaxpayerDocuments(f, s.kinds(f.CountryCode), req.FromYear, now).Documents
	var selected []TaxDocumentResponse
	for _, d := range docs {
		if d.FiscalYear < req.FromYear || d.FiscalYear > req.ToYear || (len(kinds) > 0 && !kinds[d.Kind]) {
			continue
		}
		selected = append(selected, d)
	}
	if len(selected) == 0 {
		return nil, domain.NewFiscalError(domain.ErrCodeDocumentPackEmpty, "no document of these years and kinds")
	}
	sort.SliceStable(selected, func(i, j int) bool {
		if selected[i].FiscalYear != selected[j].FiscalYear {
			return selected[i].FiscalYear < selected[j].FiscalYear
		}
		return kindOrder(selected[i].Kind) < kindOrder(selected[j].Kind)
	})

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	var lines []string
	files, total := 0, 0
	used := map[string]int{}
	for _, d := range selected {
		label := packLabel(d, lang)
		line := ""
		if d.Status == domain.DocumentHeld && d.HeldBy != nil && s.fileReader != nil {
			fileID, err := s.repo.HeldFile(ctx, tenantID, f.ProfileID, d.Kind, *d.HeldBy)
			if err != nil {
				return nil, err
			}
			if fileID != nil {
				att, err := s.fileReader.ReadFile(ctx, *fileID)
				if err == nil && len(att.Content) > 0 {
					files++
					total += len(att.Content)
					if files > DocumentPackMaxFiles || total > DocumentPackMaxBytes {
						return nil, domain.NewFiscalError(domain.ErrCodeDocumentPackTooLarge, "choose fewer years")
					}
					name := packFileName(d, att.Filename, lang, used)
					w, err := zw.Create(name)
					if err != nil {
						return nil, err
					}
					if _, err := w.Write(att.Content); err != nil {
						return nil, err
					}
					line = fmt.Sprintf("%s — %s", label, name)
				}
			}
		}
		if line == "" {
			line = fmt.Sprintf("%s — %s", label, packMissingReason(d, lang))
		}
		lines = append(lines, line)
	}
	contents := packContents(titledOwner(ctx, tenantID, f.OwnerName, f.OwnerSalutation, lang), req, lines, files, lang, now)
	w, err := zw.Create(map[string]string{"en": "contents.txt", "fr": "sommaire.txt"}[lang])
	if err != nil {
		return nil, err
	}
	if _, err := w.Write([]byte(contents)); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("documents-impot-foncier-%d-%d.zip", req.FromYear, req.ToYear)
	if lang == "en" {
		name = fmt.Sprintf("property-tax-documents-%d-%d.zip", req.FromYear, req.ToYear)
	}
	return &DocumentPack{Filename: name, Content: buf.Bytes(), Files: files}, nil
}

func packLabel(d TaxDocumentResponse, lang string) string { return documentLabel(d, lang) }

func packFileName(d TaxDocumentResponse, original, lang string, used map[string]int) string {
	ext := strings.ToLower(path.Ext(original))
	if ext == "" || len(ext) > 6 {
		ext = ".pdf"
	}
	base := map[string][2]string{
		domain.DocumentNotice:      {"tax-notice", "avis-imposition"},
		domain.DocumentStatement:   {"account-statement", "fiche-de-compte"},
		domain.DocumentReceipt:     {"receipt", "quittance"},
		domain.DocumentCertificate: {"certificate", "attestation"},
	}[d.Kind]
	stem := base[1]
	if lang == "en" {
		stem = base[0]
	}
	if stem == "" {
		stem = "document"
	}
	key := fmt.Sprintf("%d/%s", d.FiscalYear, stem)
	used[key]++
	if used[key] > 1 {
		return fmt.Sprintf("%s-%d%s", key, used[key], ext)
	}
	return key + ext
}

func packMissingReason(d TaxDocumentResponse, lang string) string {
	en := lang == "en"
	switch d.Status {
	case domain.DocumentHeld:
		if en {
			return "held without a file: ask the agency for a copy"
		}
		return "détenu sans fichier : demandez une copie à l'agence"
	case domain.DocumentRequested, domain.DocumentReceived:
		if en {
			return "being collected"
		}
		return "en cours de collecte"
	case domain.DocumentNotAvailable, domain.DocumentNotHeld:
		reason := d.Reason
		if d.Status == domain.DocumentNotHeld {
			reason = d.OwnerNote
		}
		if en {
			return strings.TrimSuffix("not available: "+reason, ": ")
		}
		return strings.TrimSuffix("indisponible : "+reason, " : ")
	}
	if en {
		return "missing"
	}
	return "manquant"
}

func packContents(owner string, req DocumentPackRequest, lines []string, files int, lang string, now time.Time) string {
	var b strings.Builder
	if lang == "en" {
		fmt.Fprintf(&b, "Property tax documents — %s\nYears %d to %d, prepared on %s\n%d files in this pack.\n\n", owner, req.FromYear, req.ToYear, noticeDate(now, lang), files)
	} else {
		fmt.Fprintf(&b, "Documents d'impôt foncier — %s\nAnnées %d à %d, établi le %s\n%d fichiers dans ce dossier.\n\n", owner, req.FromYear, req.ToYear, noticeDate(now, lang), files)
	}
	for _, l := range lines {
		b.WriteString("- " + l + "\n")
	}
	return b.String()
}
