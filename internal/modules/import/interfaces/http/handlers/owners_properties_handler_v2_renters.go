package handlers

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	ownerServices "maagi/internal/modules/owner/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// ImportOwnersAndRenters: dedicated route to handle owners + renter prospects CSV
func (h *OwnersPropertiesImportHandlerV2) ImportOwnersAndRenters(c *gin.Context) {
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
	if userID.IsEmpty() {
		if s := c.GetString("user_id"); s != "" {
			if id, perr := domain.ParseID(s); perr == nil {
				userID = id
			}
		}
	}
	if tenantID.IsEmpty() {
		if s := c.GetString("tenant_id"); s != "" {
			if id, perr := domain.ParseID(s); perr == nil {
				tenantID = id
			}
		}
	}
	if userID.IsEmpty() || tenantID.IsEmpty() {
		presentation.SendErrorResponse(c, 401, "missing authentication context", nil)
		return
	}

	file, fileHeader, err := c.Request.FormFile("file")
	if err != nil {
		presentation.SendErrorResponse(c, 400, "file missing: "+err.Error(), nil)
		return
	}
	defer file.Close()

	// Stream CSV for bulk friendliness; branch based on detected headers.
	csvReader, mappedHeaders, _, err := h.orchestrator.NewStreamingCSVReader(file)
	if err != nil {
		presentation.SendErrorResponse(c, 400, "csv parse error: "+err.Error(), nil)
		return
	}

	usesOwnerPrefixedColumns := false
	usesPropertyPrefixedColumns := false
	usesRenterPrefixedColumns := false
	usesLeasePrefixedColumns := false
	for _, hname := range mappedHeaders {
		n := strings.ToLower(strings.TrimSpace(hname))
		if strings.HasPrefix(n, "owner_") || n == "legacy_owner_id" {
			usesOwnerPrefixedColumns = true
		}
		if strings.HasPrefix(n, "property_") || n == "legacy_property_id" {
			usesPropertyPrefixedColumns = true
		}
		if strings.HasPrefix(n, "renter_") {
			usesRenterPrefixedColumns = true
		}
		if strings.HasPrefix(n, "lease_") || n == "legacy_lease_id" {
			usesLeasePrefixedColumns = true
		}
	}

	if usesOwnerPrefixedColumns && (usesRenterPrefixedColumns || usesLeasePrefixedColumns) {
		if h.renterService == nil {
			presentation.SendErrorResponse(c, 500, "renter profile service unavailable", nil)
			return
		}
		if usesLeasePrefixedColumns && h.leaseService == nil {
			presentation.SendErrorResponse(c, 500, "lease service unavailable", nil)
			return
		}

		ownerProcessor := importProcessors.NewOwnerImportProcessorWithProvider(h.getOwnerFacade)
		_ = ownerProcessor.PreProcess(c.Request.Context(), nil)
		propertyProcessor := importProcessors.NewPropertyImportProcessor(h.propertyService)
		_ = propertyProcessor.PreProcess(c.Request.Context(), nil)
		renterProcessor := importProcessors.NewRenterImportProcessor(h.renterService)
		_ = renterProcessor.PreProcess(c.Request.Context(), nil)

		var leaseProcessor *importProcessors.LeaseImportProcessor
		if usesLeasePrefixedColumns {
			leaseProcessor = importProcessors.NewLeaseImportProcessorWithUnits(h.leaseService, h.renterService, h.propertyService, h.unitService)
			_ = leaseProcessor.PreProcess(c.Request.Context(), nil)
		}

		ownersCreated, ownersSkipped, ownersFailed := 0, 0, 0
		propertiesCreated, propertiesSkipped, propertiesFailed := 0, 0, 0
		rentersCreated, rentersSkipped, rentersFailed := 0, 0, 0
		leasesCreated, leasesSkipped, leasesFailed := 0, 0, 0
		totalRows := 0
		errs := []string{}

		processOptions := importDomain.ProcessOptions{SkipDuplicates: true, ContinueOnError: true}

		setIfEmpty := func(m map[string]string, dst, src string) {
			if strings.TrimSpace(m[dst]) != "" {
				return
			}
			if v := strings.TrimSpace(m[src]); v != "" {
				m[dst] = v
			}
		}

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

			ownerRes, perr := ownerProcessor.ProcessRecord(c.Request.Context(), rec, tenantID, userID, processOptions)
			if perr != nil {
				ownersFailed++
				errs = append(errs, fmt.Sprintf("row %d: owner process error: %v", totalRows, perr))
				continue
			}
			switch ownerRes.Action {
			case importDomain.ImportActionCreated:
				ownersCreated++
			case importDomain.ImportActionSkipped:
				ownersSkipped++
			default:
				ownersFailed++
			}
			if len(ownerRes.ValidationErrors) > 0 {
				for _, ve := range ownerRes.ValidationErrors {
					errs = append(errs, fmt.Sprintf("row %d: owner: %s", totalRows, ve.Message))
				}
			}
			if len(ownerRes.ProcessingErrors) > 0 {
				for _, pe := range ownerRes.ProcessingErrors {
					if strings.EqualFold(string(pe.Code), "INFO") {
						continue
					}
					errs = append(errs, fmt.Sprintf("row %d: owner: %s", totalRows, pe.Message))
				}
			}
			if ownerRes.EntityID != nil && !ownerRes.EntityID.IsEmpty() {
				rec["owner_id"] = ownerRes.EntityID.String()
			}

			// Property is required as a dependency for leases; create/resolve it when property_* is present.
			if usesPropertyPrefixedColumns {
				hasAnyPropertyData := strings.TrimSpace(rec["legacy_property_id"]) != "" || strings.TrimSpace(rec["property_title"]) != "" || strings.TrimSpace(rec["property_type"]) != ""
				if hasAnyPropertyData {
					propRes, perr := propertyProcessor.ProcessRecord(c.Request.Context(), rec, tenantID, userID, processOptions)
					if perr != nil {
						propertiesFailed++
						errs = append(errs, fmt.Sprintf("row %d: property process error: %v", totalRows, perr))
						// continue; renters/leases may still proceed if property_id already exists (unlikely)
					} else {
						switch propRes.Action {
						case importDomain.ImportActionCreated:
							propertiesCreated++
						case importDomain.ImportActionSkipped:
							propertiesSkipped++
						default:
							propertiesFailed++
						}
						if len(propRes.ValidationErrors) > 0 {
							for _, ve := range propRes.ValidationErrors {
								errs = append(errs, fmt.Sprintf("row %d: property: %s", totalRows, ve.Message))
							}
						}
						if len(propRes.ProcessingErrors) > 0 {
							for _, pe := range propRes.ProcessingErrors {
								if strings.EqualFold(string(pe.Code), "INFO") {
									continue
								}
								errs = append(errs, fmt.Sprintf("row %d: property: %s", totalRows, pe.Message))
							}
						}
						if propRes.EntityID != nil && !propRes.EntityID.IsEmpty() {
							rec["property_id"] = propRes.EntityID.String()
						}
					}
				}
			}

			// Renters
			hasAnyRenterData := strings.TrimSpace(rec["renter_phone"]) != "" || strings.TrimSpace(rec["renter_email"]) != "" || strings.TrimSpace(rec["renter_first_name"]) != "" || strings.TrimSpace(rec["renter_company_name"]) != ""
			if hasAnyRenterData {
				renterRes, perr := renterProcessor.ProcessRecord(c.Request.Context(), rec, tenantID, userID, processOptions)
				if perr != nil {
					rentersFailed++
					errs = append(errs, fmt.Sprintf("row %d: renter process error: %v", totalRows, perr))
				} else {
					switch renterRes.Action {
					case importDomain.ImportActionCreated:
						rentersCreated++
					case importDomain.ImportActionSkipped:
						rentersSkipped++
					default:
						rentersFailed++
					}
					if len(renterRes.ValidationErrors) > 0 {
						for _, ve := range renterRes.ValidationErrors {
							errs = append(errs, fmt.Sprintf("row %d: renter: %s", totalRows, ve.Message))
						}
					}
					if len(renterRes.ProcessingErrors) > 0 {
						for _, pe := range renterRes.ProcessingErrors {
							if strings.EqualFold(string(pe.Code), "INFO") {
								continue
							}
							errs = append(errs, fmt.Sprintf("row %d: renter: %s", totalRows, pe.Message))
						}
					}
					if renterRes.EntityID != nil && !renterRes.EntityID.IsEmpty() {
						rec["renter_id"] = renterRes.EntityID.String()
					}
				}
			}

			// Leases
			if leaseProcessor != nil {
				hasAnyLeaseData := strings.TrimSpace(rec["lease_start_date"]) != "" || strings.TrimSpace(rec["lease_end_date"]) != "" || strings.TrimSpace(rec["lease_monthly_rent"]) != "" || strings.TrimSpace(rec["legacy_lease_id"]) != ""
				if hasAnyLeaseData {
					// Normalize lease_* keys into processor expected names.
					setIfEmpty(rec, "monthly_rent", "lease_monthly_rent")
					setIfEmpty(rec, "security_deposit", "lease_security_deposit")
					setIfEmpty(rec, "currency", "lease_currency")
					setIfEmpty(rec, "start_date", "lease_start_date")
					setIfEmpty(rec, "end_date", "lease_end_date")
					setIfEmpty(rec, "status", "lease_status")
					setIfEmpty(rec, "payment_day", "lease_payment_day")
					setIfEmpty(rec, "utilities_included", "lease_utilities_included")
					setIfEmpty(rec, "one_time_fees", "lease_one_time_fees")
					setIfEmpty(rec, "recurring_fees", "lease_recurring_fees")
					// Ensure lease processor has renter identifiers.
					setIfEmpty(rec, "renter_phone", "renter_phone")
					setIfEmpty(rec, "renter_email", "renter_email")
					setIfEmpty(rec, "renter_type", "renter_type")
					// If renter_type is missing but we have renter_company_name, default to company.
					if strings.TrimSpace(rec["renter_type"]) == "" {
						if strings.TrimSpace(rec["renter_company_name"]) != "" {
							rec["renter_type"] = "company"
						} else {
							rec["renter_type"] = "individual"
						}
					}
					// Ensure name fields are present for creation.
					setIfEmpty(rec, "renter_first_name", "renter_first_name")
					setIfEmpty(rec, "renter_last_name", "renter_last_name")
					setIfEmpty(rec, "company_name", "renter_company_name")
					setIfEmpty(rec, "registration_number", "renter_registration_number")
					setIfEmpty(rec, "contact_person_name", "renter_contact_person")

					if strings.TrimSpace(rec["property_id"]) == "" {
						leasesFailed++
						errs = append(errs, fmt.Sprintf("row %d: lease skipped because property_id was not resolved/created", totalRows))
						continue
					}

					leaseRes, perr := leaseProcessor.ProcessRecord(c.Request.Context(), rec, tenantID, userID, processOptions)
					if perr != nil {
						leasesFailed++
						errs = append(errs, fmt.Sprintf("row %d: lease process error: %v", totalRows, perr))
						continue
					}
					switch leaseRes.Action {
					case importDomain.ImportActionCreated:
						leasesCreated++
					case importDomain.ImportActionSkipped:
						leasesSkipped++
					default:
						leasesFailed++
					}
					if len(leaseRes.ValidationErrors) > 0 {
						for _, ve := range leaseRes.ValidationErrors {
							errs = append(errs, fmt.Sprintf("row %d: lease: %s", totalRows, ve.Message))
						}
					}
					if len(leaseRes.ProcessingErrors) > 0 {
						for _, pe := range leaseRes.ProcessingErrors {
							if strings.EqualFold(string(pe.Code), "INFO") {
								continue
							}
							errs = append(errs, fmt.Sprintf("row %d: lease: %s", totalRows, pe.Message))
						}
					}
				}
			}
		}

		presentation.SendSuccessResponse(c, 200, "Owners and renters imported successfully", gin.H{
			"owners_created":     ownersCreated,
			"owners_skipped":     ownersSkipped,
			"owners_failed":      ownersFailed,
			"properties_created": propertiesCreated,
			"properties_skipped": propertiesSkipped,
			"properties_failed":  propertiesFailed,
			"renters_created":    rentersCreated,
			"renters_skipped":    rentersSkipped,
			"renters_failed":     rentersFailed,
			"leases_created":     leasesCreated,
			"leases_skipped":     leasesSkipped,
			"leases_failed":      leasesFailed,
			"errors":             errs,
			"total_rows":         totalRows,
			"file_name": func() string {
				if fileHeader != nil {
					return fileHeader.Filename
				}
				return ""
			}(),
		})
		return
	}

	// Legacy/French owners+renter prospects import path (kept for backwards compatibility)
	// NOTE: This path loads all records in memory.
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
	if h.prospectService == nil {
		presentation.SendErrorResponse(c, 500, "prospect service unavailable", nil)
		return
	}

	// Preload existing owners to avoid duplicate creation attempts
	existingOwnersResp, _ := h.getOwnerFacade().ListOwners(c.Request.Context(), tenantID, 10000, 0, "", "", "", "")
	ownersIndex := make(map[string]domain.ID)
	emailIndex := make(map[string]domain.ID)
	if existingOwnersResp != nil {
		for _, o := range existingOwnersResp.Owners {
			key := strings.ToLower(strings.TrimSpace(strings.TrimSpace(o.FirstName + " " + o.LastName)))
			if key == "" && o.CompanyName != "" {
				key = "company:" + strings.ToLower(strings.TrimSpace(o.CompanyName))
			}
			if key != "" {
				ownersIndex[key] = o.ID
			}
			emailIndex[strings.ToLower(strings.TrimSpace(o.Email))] = o.ID
		}
	}

	ownersCreated := 0
	rentersCreated := 0
	errors := []string{}

	// Helper: derive owner key from raw name
	deriveOwnerKey := func(raw string) string {
		parts := strings.Fields(strings.TrimSpace(raw))
		if len(parts) <= 1 {
			return "company:" + strings.ToLower(strings.TrimSpace(raw))
		}
		last := parts[len(parts)-1]
		first := strings.Join(parts[:len(parts)-1], " ")
		return strings.ToLower(strings.TrimSpace(first + " " + last))
	}

	// Pass 1: ensure owners exist (create only if not preloaded)
	for rowIdx, rec := range records {
		ownerRaw := firstNonEmpty(rec["Proprietaire"], rec["Propriétaire"], rec["PROPRIETAIRE"], rec["Proprietaire "])
		if strings.TrimSpace(ownerRaw) == "" {
			continue
		}
		key := deriveOwnerKey(ownerRaw)
		if _, exists := ownersIndex[key]; exists {
			continue
		}
		fn, ln := splitName(ownerRaw).first, splitName(ownerRaw).last
		company := ""
		if ln == "" {
			company = fn
			fn = ""
		}
		emailOwner := firstNonEmpty(rec["Email proprietaire"], rec["Email Proprietaire"], rec["EMAIL PROPRIETAIRE"], rec["Email"], rec["EMAIL"])
		if emailOwner == "" {
			emailOwner = strings.ReplaceAll(strings.TrimSpace(ownerRaw), " ", ".") + "@placeholder.local"
		}
		// If email already exists, map and skip creation
		if id, ok := emailIndex[strings.ToLower(strings.TrimSpace(emailOwner))]; ok {
			ownersIndex[key] = id
			continue
		}
		ownerReq := ownerServices.CreateOwnerRequest{FirstName: fn, LastName: ln, CompanyName: company, Email: emailOwner, Phone: firstNonEmpty(rec["Contact proprietaire"], rec["Contact Proprietaire"], rec["CONTACT PROPRIETAIRE"], rec["Contact proprietaire "]), Status: "active", OwnerType: func() string {
			if company != "" {
				return "company"
			}
			return "individual"
		}()}
		resp, oErr := h.getOwnerFacade().CreateOwner(c.Request.Context(), ownerReq, userID, tenantID)
		if oErr != nil {
			// Duplicate email case: refresh existing owners and map
			if strings.Contains(strings.ToLower(oErr.Error()), "email") {
				refResp, _ := h.getOwnerFacade().ListOwners(c.Request.Context(), tenantID, 10000, 0, "", "", "", "")
				if refResp != nil {
					for _, o := range refResp.Owners {
						em := strings.ToLower(strings.TrimSpace(o.Email))
						emailIndex[em] = o.ID
						k := strings.ToLower(strings.TrimSpace(strings.TrimSpace(o.FirstName + " " + o.LastName)))
						if k == "" && o.CompanyName != "" {
							k = "company:" + strings.ToLower(strings.TrimSpace(o.CompanyName))
						}
						if k != "" {
							ownersIndex[k] = o.ID
						}
					}
				}
				if id, ok := emailIndex[strings.ToLower(strings.TrimSpace(emailOwner))]; ok {
					ownersIndex[key] = id
					continue
				}
			}
			errors = append(errors, fmtError(rowIdx, "owner create failed: "+oErr.Error()))
			continue
		}
		ownersIndex[key] = resp.ID
		emailIndex[strings.ToLower(strings.TrimSpace(emailOwner))] = resp.ID
		ownersCreated++
	}

	// Pass 2: renters (prospects) linking to owner via ReferrerID
	for rowIdx, rec := range records {
		ownerRaw := firstNonEmpty(rec["Proprietaire"], rec["Propriétaire"], rec["PROPRIETAIRE"], rec["Proprietaire "])
		renterRaw := firstNonEmpty(rec["Locataire"], rec["LOCATAIRE"], rec["Locataire "])
		renterPhone := firstNonEmpty(rec["Contact"], rec["CONTACT"], rec["Contact "])
		dateDispo := firstNonEmpty(rec["Date mise a disposition"], rec["Date mise à disposition"], rec["DATE MISE A DISPOSITION"], rec["Date mise a disposition "])
		rent := firstNonEmpty(rec["Loyer"], rec["LOYER"], rec["Loyer "])
		charge := firstNonEmpty(rec["Charge"], rec["CHARGE"], rec["Charge "])
		renterEmail := firstNonEmpty(rec["Email"], rec["EMAIL"], rec["Email locataire"], rec["Email Locataire"], rec["Email locataire "])
		if strings.TrimSpace(ownerRaw) == "" && strings.TrimSpace(renterRaw) == "" {
			continue
		}
		if strings.TrimSpace(ownerRaw) == "" || strings.TrimSpace(renterRaw) == "" || strings.TrimSpace(renterPhone) == "" || strings.TrimSpace(dateDispo) == "" || strings.TrimSpace(rent) == "" || strings.TrimSpace(charge) == "" {
			errors = append(errors, fmtError(rowIdx, "missing mandatory renter fields"))
			continue
		}
		ownerKey := deriveOwnerKey(ownerRaw)
		ownerID := ownersIndex[ownerKey]
		if ownerID.IsEmpty() {
			// Try resolve by owner email
			emailOwner := firstNonEmpty(rec["Email proprietaire"], rec["Email Proprietaire"], rec["EMAIL PROPRIETAIRE"], rec["Email"], rec["EMAIL"])
			if id, ok := emailIndex[strings.ToLower(strings.TrimSpace(emailOwner))]; ok {
				ownerID = id
			} else {
				// Create minimal owner now
				fn, ln := splitName(ownerRaw).first, splitName(ownerRaw).last
				company := ""
				if ln == "" {
					company = fn
					fn = ""
				}
				if emailOwner == "" {
					emailOwner = strings.ReplaceAll(strings.TrimSpace(ownerRaw), " ", ".") + "@placeholder.local"
				}
				ownerReq := ownerServices.CreateOwnerRequest{FirstName: fn, LastName: ln, CompanyName: company, Email: emailOwner, Phone: firstNonEmpty(rec["Contact proprietaire"], rec["Contact Proprietaire"], rec["CONTACT PROPRIETAIRE"], rec["Contact proprietaire "]), Status: "active", OwnerType: func() string {
					if company != "" {
						return "company"
					}
					return "individual"
				}()}
				resp, oErr := h.getOwnerFacade().CreateOwner(c.Request.Context(), ownerReq, userID, tenantID)
				if oErr != nil {
					if strings.Contains(strings.ToLower(oErr.Error()), "email") {
						if id2, ok2 := emailIndex[strings.ToLower(strings.TrimSpace(emailOwner))]; ok2 {
							ownerID = id2
						}
					}
					if ownerID.IsEmpty() {
						errors = append(errors, fmtError(rowIdx, "owner create failed (renter pass): "+oErr.Error()))
						continue
					}
				} else {
					ownerID = resp.ID
					emailIndex[strings.ToLower(strings.TrimSpace(emailOwner))] = resp.ID
					ownersIndex[ownerKey] = resp.ID
					ownersCreated++
				}
			}
		}
		if ownerID.IsEmpty() {
			errors = append(errors, fmtError(rowIdx, "owner resolution failed for renter row"))
			continue
		}
		partsRenter := strings.Fields(strings.TrimSpace(renterRaw))
		var renterFirst, renterLast string
		if len(partsRenter) == 0 {
			errors = append(errors, fmtError(rowIdx, "empty renter name"))
			continue
		} else if len(partsRenter) == 1 {
			renterFirst = partsRenter[0]
			renterLast = "."
		} else {
			renterLast = partsRenter[len(partsRenter)-1]
			renterFirst = strings.Join(partsRenter[:len(partsRenter)-1], " ")
		}
		if renterEmail == "" {
			renterEmail = strings.ReplaceAll(strings.ToLower(renterFirst+renterLast), " ", "") + "." + strconv.Itoa(rowIdx+1) + "@placeholder.local"
		}
		var desiredMove *time.Time
		if dateDispo != "" {
			if parsed, perr := parseFlexibleDate(dateDispo); perr == nil {
				desiredMove = &parsed
			}
		}
		mandatoryKeys := map[string]struct{}{"Proprietaire": {}, "Propriétaire": {}, "PROPRIETAIRE": {}, "Proprietaire ": {}, "Contact proprietaire": {}, "Contact Proprietaire": {}, "CONTACT PROPRIETAIRE": {}, "Contact proprietaire ": {}, "Locataire": {}, "LOCATAIRE": {}, "Locataire ": {}, "Contact": {}, "CONTACT": {}, "Contact ": {}, "Date mise a disposition": {}, "Date mise à disposition": {}, "DATE MISE A DISPOSITION": {}, "Date mise a disposition ": {}, "Loyer": {}, "LOYER": {}, "Loyer ": {}, "Charge": {}, "CHARGE": {}, "Charge ": {}, "Email": {}, "EMAIL": {}, "Email locataire": {}, "Email Locataire": {}, "Email locataire ": {}}
		meta := map[string]interface{}{}
		for k, v := range rec {
			if _, isMand := mandatoryKeys[k]; isMand {
				continue
			}
			val := strings.TrimSpace(v)
			if val == "" {
				continue
			}
			meta[normalizeHeader(k)] = sanitizeUnicode(val)
		}
		notes := "loyer=" + rent + ";charge=" + charge + ";date_dispo=" + dateDispo
		if len(notes) > 255 {
			notes = notes[:255]
		}
		prospectReq := rentalServices.CreateProspectRequest{Email: renterEmail, FirstName: renterFirst, LastName: renterLast, PhoneNumber: renterPhone, Notes: notes, Source: "csv_import", SourceDetails: meta, ReferrerID: &ownerID}
		if desiredMove != nil {
			prospectReq.DesiredMoveDate = desiredMove
		}
		if _, pErr := h.prospectService.CreateProspect(c.Request.Context(), prospectReq, tenantID, userID); pErr != nil {
			// Duplicate prospect email: skip silently
			if !strings.Contains(strings.ToLower(pErr.Error()), "already exists") {
				errors = append(errors, fmtError(rowIdx, "renter prospect create failed: "+pErr.Error()))
			}
			continue
		}
		rentersCreated++
	}

	presentation.SendSuccessResponse(c, 200, "Owners and renters imported successfully", gin.H{"owners_created": ownersCreated, "renters_created": rentersCreated, "errors": errors, "total_rows": len(records)})
}
