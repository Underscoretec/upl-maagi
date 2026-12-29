package handlers

import (
	"fmt"
	"io"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	ownerServices "maagi/internal/modules/owner/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// ImportOwnersOnly ingests an owners CSV and creates owners.
// Required columns: "Nom et Prenoms", "Contact", "Email".
// Other columns (e.g., Code, Cni/passeport/attestation) are stored in Metadata.
func (h *OwnersPropertiesImportHandlerV2) ImportOwnersOnly(c *gin.Context) {
	// IDs
	var userID, tenantID domain.ID
	if v, ok := c.Get("user_id"); ok {
		if id, ok2 := v.(domain.ID); ok2 {
			userID = id
		}
	}
	if v, ok := c.Get("tenant_id"); ok {
		if id, ok2 := v.(domain.ID); ok2 {
			tenantID = id
		}
	}
	if userID.IsEmpty() || tenantID.IsEmpty() {
		// fallback parse strings
		if s := c.GetString("user_id"); s != "" {
			if id, err := domain.ParseID(s); err == nil {
				userID = id
			}
		}
		if s := c.GetString("tenant_id"); s != "" {
			if id, err := domain.ParseID(s); err == nil {
				tenantID = id
			}
		}
	}
	if userID.IsEmpty() || tenantID.IsEmpty() {
		presentation.SendErrorResponse(c, 401, "missing authentication context: user_id or tenant_id", nil)
		return
	}

	file, fileHeader, err := c.Request.FormFile("file")
	if err != nil {
		presentation.SendErrorResponse(c, 400, "file missing: "+err.Error(), nil)
		return
	}
	defer file.Close()

	// Stream CSV for bulk friendliness (avoid loading all records in memory).
	csvReader, mappedHeaders, _, err := h.orchestrator.NewStreamingCSVReader(file)
	if err != nil {
		presentation.SendErrorResponse(c, 400, "csv parse error: "+err.Error(), nil)
		return
	}

	usesOwnerPrefixedColumns := false
	for _, hname := range mappedHeaders {
		n := strings.ToLower(strings.TrimSpace(hname))
		if strings.HasPrefix(n, "owner_") || n == "legacy_owner_id" {
			usesOwnerPrefixedColumns = true
			break
		}
	}

	if usesOwnerPrefixedColumns {
		processor := importProcessors.NewOwnerImportProcessorWithProvider(h.getOwnerFacade)
		// Initialize in-job de-dup cache.
		_ = processor.PreProcess(c.Request.Context(), nil)

		created := 0
		skipped := 0
		failed := 0
		totalRows := 0
		errs := []string{}

		processOptions := importDomain.ProcessOptions{SkipDuplicates: true, ContinueOnError: true}

		for {
			row, rerr := csvReader.Read()
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				presentation.SendErrorResponse(c, 400, fmt.Sprintf("csv read error at row %d: %v", totalRows+2, rerr), nil)
				return
			}
			totalRows++

			rec := make(map[string]string, len(mappedHeaders))
			for i, key := range mappedHeaders {
				if i < len(row) {
					rec[key] = strings.TrimSpace(row[i])
				} else {
					rec[key] = ""
				}
			}

			res, perr := processor.ProcessRecord(c.Request.Context(), rec, tenantID, userID, processOptions)
			if perr != nil {
				failed++
				errs = append(errs, fmt.Sprintf("row %d: owner process error: %v", totalRows, perr))
				continue
			}

			switch res.Action {
			case importDomain.ImportActionCreated:
				created++
			case importDomain.ImportActionSkipped:
				skipped++
			default:
				failed++
			}

			if len(res.ValidationErrors) > 0 {
				for _, ve := range res.ValidationErrors {
					errs = append(errs, fmt.Sprintf("row %d: %s", totalRows, ve.Message))
				}
			}
			if len(res.ProcessingErrors) > 0 {
				for _, pe := range res.ProcessingErrors {
					// Skip INFO noise (e.g., synthetic email) in the error list.
					if strings.EqualFold(string(pe.Code), "INFO") {
						continue
					}
					errs = append(errs, fmt.Sprintf("row %d: %s", totalRows, pe.Message))
				}
			}
		}

		presentation.SendSuccessResponse(c, 200, "Owners imported successfully", gin.H{
			"created":    created,
			"skipped":    skipped,
			"failed":     failed,
			"errors":     errs,
			"total_rows": totalRows,
			"file_name": func() string {
				if fileHeader != nil {
					return fileHeader.Filename
				}
				return ""
			}(),
		})
		return
	}

	// Legacy/French owners-only import path (kept for backwards compatibility)
	// NOTE: This path loads all records in memory and is not intended for denormalized migration CSVs.
	// Rewind file because NewStreamingCSVReader consumed from the stream.
	if seeker, ok := file.(io.Seeker); ok {
		_, _ = seeker.Seek(0, io.SeekStart)
	} else {
		presentation.SendErrorResponse(c, 400, "cannot rewind uploaded file for legacy parsing; please re-upload", nil)
		return
	}
	records, err := h.orchestrator.ParseCSV(c.Request.Context(), file)
	if err != nil {
		presentation.SendErrorResponse(c, 400, "csv parse error: "+err.Error(), nil)
		return
	}

	// Normalize and map headers for known keys
	created := 0
	errs := []string{}
	warnings := []string{}

	for i, rec := range records {
		// Skip potential preface line like "Liste des proprietaire à ce jour"
		if i == 0 {
			preface := false
			for k := range rec {
				if strings.Contains(normalizeHeader(k), "liste_des_proprietaire") {
					preface = true
					break
				}
			}
			if preface {
				h.logger.Info("owners-only: skipping preface line",
					domain.Field{Key: "row", Value: i + 1})
				continue
			}
		}
		english := map[string]string{}
		if i < 3 {
			// Debug: log raw keys to diagnose header matching
			rawKeys := make([]string, 0, len(rec))
			for k := range rec {
				rawKeys = append(rawKeys, k)
			}
			h.logger.Info("owners-only: raw headers",
				domain.Field{Key: "row", Value: i + 1},
				domain.Field{Key: "headers", Value: strings.Join(rawKeys, ", ")})
		}
		for fr, v := range rec {
			norm := normalizeHeader(fr)
			switch norm {
			// French format headers
			case "nom_et_prenoms":
				english["full_name"] = strings.TrimSpace(v)
			case "contact", "telephone", "tel":
				english["contact"] = strings.TrimSpace(v)
			case "email", "mail", "courriel":
				english["email"] = strings.TrimSpace(v)
			// Denormalized migration (owner_*) headers
			case "owner_first_name":
				english["first_name"] = strings.TrimSpace(v)
			case "owner_last_name":
				english["last_name"] = strings.TrimSpace(v)
			case "owner_company_name":
				english["company_name"] = strings.TrimSpace(v)
			case "owner_email":
				english["email"] = strings.TrimSpace(v)
			case "owner_phone":
				english["phone"] = strings.TrimSpace(v)
			case "owner_secondary_phone":
				english["secondary_phone"] = strings.TrimSpace(v)
			case "owner_manager_name":
				english["manager_name"] = strings.TrimSpace(v)
			case "owner_salutation", "salutation":
				english["salutation"] = strings.TrimSpace(v)
			case "owner_manager_salutation", "manager_salutation":
				english["manager_salutation"] = strings.TrimSpace(v)
			case "owner_address_street":
				english["address_street"] = strings.TrimSpace(v)
			case "owner_address_city":
				english["address_city"] = strings.TrimSpace(v)
			case "owner_address_postal_code":
				english["address_postal_code"] = strings.TrimSpace(v)
			case "owner_address_country":
				english["address_country"] = strings.TrimSpace(v)
			case "owner_passport_number":
				english["passport_number"] = strings.TrimSpace(v)
			case "owner_national_id":
				english["national_id"] = strings.TrimSpace(v)
			case "owner_tax_id":
				english["tax_id"] = strings.TrimSpace(v)
			case "code":
				english["code"] = strings.TrimSpace(v)
			case "n°", "n":
				english["numero"] = strings.TrimSpace(v)
			// English format headers
			case "first_name", "firstname":
				english["first_name"] = strings.TrimSpace(v)
			case "last_name", "lastname":
				english["last_name"] = strings.TrimSpace(v)
			case "owner_type", "ownertype":
				english["owner_type"] = strings.TrimSpace(v)
			case "company_name", "companyname":
				english["company_name"] = strings.TrimSpace(v)
			case "manager_name", "managername":
				english["manager_name"] = strings.TrimSpace(v)
			case "phone":
				english["phone"] = strings.TrimSpace(v)
			case "secondary_phone", "secondaryphone":
				english["secondary_phone"] = strings.TrimSpace(v)
			case "address_street", "addressstreet":
				english["address_street"] = strings.TrimSpace(v)
			case "address_city", "addresscity":
				english["address_city"] = strings.TrimSpace(v)
			case "address_postal_code", "addresspostalcode":
				english["address_postal_code"] = strings.TrimSpace(v)
			case "address_country", "addresscountry":
				english["address_country"] = strings.TrimSpace(v)
			// Identity document fields (will be encrypted)
			case "passport_number", "passportnumber":
				english["passport_number"] = strings.TrimSpace(v)
			case "national_id", "nationalid":
				english["national_id"] = strings.TrimSpace(v)
			case "tax_id", "taxid":
				english["tax_id"] = strings.TrimSpace(v)
			default:
				// capture ID document by fuzzy header match (French format)
				if strings.Contains(norm, "cni") || strings.Contains(norm, "passeport") || strings.Contains(norm, "attestation") {
					english["id_doc"] = strings.TrimSpace(v)
				} else {
					english[norm] = strings.TrimSpace(v)
				}
			}
		}
		// Fallback scan in case headers have unexpected spaces/diacritics
		fullName := strings.TrimSpace(english["full_name"])
		contact := strings.TrimSpace(english["contact"])
		email := strings.TrimSpace(english["email"])
		if fullName == "" {
			for rk, rv := range rec {
				nk := strings.ToLower(strings.TrimSpace(rk))
				nkn := normalizeHeader(nk)
				if strings.Contains(nk, "nom et prenom") || strings.Contains(nk, "nom et prenoms") || strings.Contains(nk, "nom et prénoms") ||
					strings.Contains(nkn, "nom_et_prenoms") || (strings.Contains(nk, "nom") && (strings.Contains(nk, "prenom") || strings.Contains(nk, "prénom"))) {
					fullName = strings.TrimSpace(rv)
					break
				}
			}
			if fullName == "" {
				if v, ok := rec["Nom et Prenoms"]; ok {
					fullName = strings.TrimSpace(v)
				}
			}
		}
		if contact == "" {
			for rk, rv := range rec {
				nk := strings.ToLower(strings.TrimSpace(rk))
				nkn := normalizeHeader(nk)
				if nk == "contact" || strings.Contains(nk, "telephone") || nk == "tel" || nkn == "contact" {
					contact = strings.TrimSpace(rv)
					break
				}
			}
		}
		if email == "" {
			for rk, rv := range rec {
				nk := strings.ToLower(strings.TrimSpace(rk))
				nkn := normalizeHeader(nk)
				if nk == "email" || nk == "mail" || nk == "courriel" || nkn == "email" {
					email = strings.TrimSpace(rv)
					break
				}
			}
		}
		// Check if this is English format (has first_name/last_name) or French format (has full_name)
		isEnglishFormat := english["first_name"] != "" || english["last_name"] != "" || english["owner_type"] != ""

		var firstName, lastName, companyName, managerName, ownerType, phone, secondaryPhone string
		var addressStreet, addressCity, addressPostalCode, addressCountry string
		var passportNumber, nationalID, taxID string

		if isEnglishFormat {
			// English format: use explicit columns
			firstName = english["first_name"]
			lastName = english["last_name"]
			companyName = english["company_name"]
			managerName = english["manager_name"]
			ownerType = english["owner_type"]
			if code, ok := domain.ParsePartyCategory(ownerType); ok {
				ownerType = code
			}
			if ownerType == "" {
				ownerType = domain.PartyCategoryIndividual
			}
			phone = english["phone"]
			if phone == "" {
				phone = contact // fallback to contact column
			}
			secondaryPhone = english["secondary_phone"]
			email = english["email"]
			if email == "" {
				email = strings.TrimSpace(english["email"])
			}
			// Address fields
			addressStreet = english["address_street"]
			addressCity = english["address_city"]
			addressPostalCode = english["address_postal_code"]
			addressCountry = english["address_country"]
			// Identity documents (will be encrypted by the facade)
			passportNumber = english["passport_number"]
			nationalID = english["national_id"]
			taxID = english["tax_id"]

			h.logger.Info("owners-only: English format detected",
				domain.Field{Key: "row", Value: i + 1},
				domain.Field{Key: "first_name", Value: firstName},
				domain.Field{Key: "last_name", Value: lastName},
				domain.Field{Key: "email", Value: email},
				domain.Field{Key: "has_passport", Value: passportNumber != ""},
				domain.Field{Key: "has_national_id", Value: nationalID != ""},
				domain.Field{Key: "has_tax_id", Value: taxID != ""})

			// Validate required fields for English format
			if email == "" {
				errs = append(errs, fmtError(i, "missing required field: email"))
				continue
			}
			if !domain.IsOrganizationCategory(ownerType) && firstName == "" && lastName == "" {
				errs = append(errs, fmtError(i, "missing required fields: first_name and last_name for individual owner"))
				continue
			}
			if domain.IsOrganizationCategory(ownerType) && companyName == "" {
				errs = append(errs, fmtError(i, "missing required field: company_name for non-individual owner"))
				continue
			}
		} else {
			// French format: derive from full_name
			h.logger.Info("owners-only: French format detected",
				domain.Field{Key: "row", Value: i + 1},
				domain.Field{Key: "full_name", Value: fullName},
				domain.Field{Key: "contact", Value: contact},
				domain.Field{Key: "email", Value: email})

			// Email is optional for French format; only require full name and contact
			if fullName == "" || contact == "" {
				errs = append(errs, fmtError(i, "missing required fields (Nom et Prenoms, Contact)"))
				continue
			}

			// Split name; if single token, treat as company owner
			parts := strings.Fields(fullName)
			if len(parts) <= 1 {
				companyName = fullName
				ownerType = "company"
			} else {
				lastName = parts[len(parts)-1]
				firstName = strings.Join(parts[:len(parts)-1], " ")
				ownerType = "individual"
			}
			phone = contact
		}

		// Build metadata from original row
		metadata := map[string]interface{}{}
		for k, v := range rec {
			metadata[k] = strings.TrimSpace(v)
		}

		// Titles (owner_salutation / owner_manager_salutation): bad values are left
		// empty and reported as warnings; they never reject the row.
		salutation, managerSalutation, salutationWarnings := importProcessors.ResolveOwnerSalutations(english, ownerType, managerName)
		for _, w := range salutationWarnings {
			warnings = append(warnings, fmtError(i, w))
		}

		req := ownerServices.CreateOwnerRequest{
			Salutation:        salutation,
			ManagerSalutation: managerSalutation,
			FirstName:         firstName,
			LastName:          lastName,
			CompanyName:       companyName,
			ManagerName:       managerName,
			Email:             email,
			Phone:             phone,
			SecondaryPhone:    secondaryPhone,
			Status:            "active",
			OwnerType:         ownerType,
			Metadata:          metadata,
			// Identity documents (will be encrypted by facade)
			PassportNumber: passportNumber,
			NationalID:     nationalID,
			TaxID:          taxID,
		}

		// Add address if any field is present
		if addressStreet != "" || addressCity != "" || addressPostalCode != "" || addressCountry != "" {
			req.Address = &ownerServices.AddressRequest{
				Street:     addressStreet,
				City:       addressCity,
				PostalCode: addressPostalCode,
				Country:    addressCountry,
			}
		}

		_, cErr := h.getOwnerFacade().CreateOwner(c.Request.Context(), req, userID, tenantID)
		if cErr != nil {
			h.logger.Error("owners-only: create failed",
				domain.Field{Key: "row", Value: i + 1},
				domain.Field{Key: "error", Value: cErr.Error()},
				domain.Field{Key: "name", Value: fullName})
			errs = append(errs, fmtError(i, "owner create failed: "+cErr.Error()))
			continue
		}
		created++
	}

	presentation.SendSuccessResponse(c, 200, "Owners imported successfully", gin.H{"created": created, "errors": errs, "warnings": warnings, "total_rows": len(records)})
}
