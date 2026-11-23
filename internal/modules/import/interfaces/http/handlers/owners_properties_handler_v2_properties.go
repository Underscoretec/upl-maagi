package handlers

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	ownerServices "maagi/internal/modules/owner/application/services"
	propertyServices "maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// ImportOwnersAndProperties performs a two-pass CSV import: owners first, then properties
func (h *OwnersPropertiesImportHandlerV2) ImportOwnersAndProperties(c *gin.Context) {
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
	// Fallback to string IDs if middleware stores strings
	if userID.IsEmpty() || tenantID.IsEmpty() {
		userIDStr := c.GetString("user_id")
		tenantIDStr := c.GetString("tenant_id")
		if !userID.IsEmpty() && tenantID.IsEmpty() {
			// no-op
		}
		if userID.IsEmpty() && userIDStr != "" {
			if id, err := domain.ParseID(userIDStr); err == nil {
				userID = id
			}
		}
		if tenantID.IsEmpty() && tenantIDStr != "" {
			if id, err := domain.ParseID(tenantIDStr); err == nil {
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

	// Stream CSV for bulk friendliness; branch based on detected headers.
	csvReader, mappedHeaders, _, err := h.orchestrator.NewStreamingCSVReader(file)
	if err != nil {
		presentation.SendErrorResponse(c, 400, "csv parse error: "+err.Error(), nil)
		return
	}

	usesOwnerPrefixedColumns := false
	usesPropertyPrefixedColumns := false
	for _, hname := range mappedHeaders {
		n := strings.ToLower(strings.TrimSpace(hname))
		if strings.HasPrefix(n, "owner_") || n == "legacy_owner_id" {
			usesOwnerPrefixedColumns = true
		}
		if strings.HasPrefix(n, "property_") || n == "legacy_property_id" {
			usesPropertyPrefixedColumns = true
		}
	}

	if usesOwnerPrefixedColumns && usesPropertyPrefixedColumns {
		ownerProcessor := importProcessors.NewOwnerImportProcessorWithProvider(h.getOwnerFacade)
		_ = ownerProcessor.PreProcess(c.Request.Context(), nil)
		propertyProcessor := importProcessors.NewPropertyImportProcessor(h.propertyService)
		_ = propertyProcessor.PreProcess(c.Request.Context(), nil)

		ownersCreated := 0
		ownersSkipped := 0
		ownersFailed := 0
		propertiesCreated := 0
		propertiesSkipped := 0
		propertiesFailed := 0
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

			ownerIDStr := ""
			if ownerRes.EntityID != nil && !ownerRes.EntityID.IsEmpty() {
				ownerIDStr = ownerRes.EntityID.String()
				rec["owner_id"] = ownerIDStr
			}

			hasAnyPropertyData := strings.TrimSpace(rec["legacy_property_id"]) != "" || strings.TrimSpace(rec["property_title"]) != "" || strings.TrimSpace(rec["property_type"]) != ""
			if !hasAnyPropertyData {
				continue
			}
			if ownerIDStr == "" {
				propertiesFailed++
				errs = append(errs, fmt.Sprintf("row %d: property skipped because owner was not resolved/created", totalRows))
				continue
			}

			propRes, perr := propertyProcessor.ProcessRecord(c.Request.Context(), rec, tenantID, userID, processOptions)
			if perr != nil {
				propertiesFailed++
				errs = append(errs, fmt.Sprintf("row %d: property process error: %v", totalRows, perr))
				continue
			}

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
		}

		presentation.SendSuccessResponse(c, 200, "Owners and properties imported successfully", gin.H{
			"owners_created":     ownersCreated,
			"owners_skipped":     ownersSkipped,
			"owners_failed":      ownersFailed,
			"properties_created": propertiesCreated,
			"properties_skipped": propertiesSkipped,
			"properties_failed":  propertiesFailed,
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

	// Legacy/French owners+properties import path (kept for backwards compatibility)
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

	// map headers
	frToEn := getFrenchToEnglishMapping()

	ownersIndex := make(map[string]domain.ID)
	ownersCreated := 0
	propertiesCreated := 0
	errors := []string{}

	// First pass: create unique owners
	parsedRows := make([]map[string]string, 0, len(records))
	for rowIdx, rec := range records {
		h.logger.Info("import v2: parsing row",
			domain.Field{Key: "row", Value: rowIdx + 1},
			domain.Field{Key: "raw_headers_count", Value: len(rec)})
		english := map[string]string{}
		for fr, v := range rec {
			norm := normalizeHeader(fr)
			key := frToEn[norm]
			if key == "" {
				key = norm
			}
			english[key] = strings.TrimSpace(v)
		}
		parsedRows = append(parsedRows, english)
		// derive owner key
		// If mapping missed, try scanning original keys for variants of proprietaire
		fullName := firstNonEmpty(english["owner_full_name"], english["owner_name"])
		if strings.TrimSpace(fullName) == "" {
			for frKey, v := range rec {
				norm := normalizeHeader(frKey)
				if strings.Contains(norm, "proprietaire") || strings.Contains(norm, "proprietaire_nom_complet") || strings.Contains(norm, "nom_du_proprietaire") {
					fullName = strings.TrimSpace(v)
					break
				}
			}
		}
		np := splitName(fullName)
		first, last := np.first, np.last
		if first == "" && last == "" {
			if english["owner_first_name"] != "" || english["owner_last_name"] != "" {
				first = english["owner_first_name"]
				last = english["owner_last_name"]
			}
		}
		company := firstNonEmpty(english["company_name"], english["owner_company_name"])
		// If we only have a single-token name (no last) and no explicit company, treat it as company to satisfy validation
		if company == "" && first != "" && last == "" {
			company = first
			first = ""
			last = ""
		}
		h.logger.Info("import v2: owner fields derived",
			domain.Field{Key: "row", Value: rowIdx + 1},
			domain.Field{Key: "full_name", Value: fullName},
			domain.Field{Key: "first", Value: first},
			domain.Field{Key: "last", Value: last},
			domain.Field{Key: "company", Value: company})
		var ownerKey string
		if first != "" || last != "" {
			ownerKey = strings.ToLower(strings.TrimSpace(first + " " + last))
		} else if company != "" {
			ownerKey = "company:" + strings.ToLower(company)
		} else {
			placeholder := "row-" + strconv.Itoa(rowIdx+1) + "-owner"
			first = placeholder
			ownerKey = strings.ToLower(strings.TrimSpace(first))
			errors = append(errors, "row "+strconv.Itoa(rowIdx+1)+": owner identity missing - synthesized placeholder")
			h.logger.Warn("import v2: owner identity missing, synthesized placeholder",
				domain.Field{Key: "row", Value: rowIdx + 1})
		}
		h.logger.Info("import v2: owner key decided",
			domain.Field{Key: "row", Value: rowIdx + 1},
			domain.Field{Key: "owner_key", Value: ownerKey})
		if _, exists := ownersIndex[ownerKey]; exists {
			continue
		}
		// DB lookup to avoid duplicates (simple first page scan)
		ownersResp, listErr := h.getOwnerFacade().ListOwners(c.Request.Context(), tenantID, 100, 0, "", "", "", "")
		if listErr == nil && ownersResp != nil {
			normKey := strings.ToLower(ownerKey)
			for _, o := range ownersResp.Owners {
				full := strings.ToLower(strings.TrimSpace(strings.TrimSpace(o.FirstName + " " + o.LastName)))
				companyNorm := strings.ToLower(strings.TrimSpace(o.CompanyName))
				if full == normKey || (strings.HasPrefix(normKey, "company:") && companyNorm == strings.TrimPrefix(normKey, "company:")) {
					ownersIndex[ownerKey] = o.ID
					h.logger.Info("import v2: matched existing owner",
						domain.Field{Key: "row", Value: rowIdx + 1},
						domain.Field{Key: "owner_id", Value: o.ID.String()})
					break
				}
			}
		}
		if _, exists := ownersIndex[ownerKey]; exists {
			continue
		}
		// create owner
		unmatchedOwner := map[string]interface{}{}
		for k, v := range english {
			switch k {
			case "owner_full_name", "owner_first_name", "owner_last_name", "owner_name", "owner_company_name", "company_name", "email", "phone", "address_street", "address_postal_code", "address_country", "city":
				continue
			default:
				if v != "" {
					unmatchedOwner[k] = v
				}
			}
		}
		email := strings.TrimSpace(english["email"])
		if email == "" {
			emailKey := strings.TrimPrefix(ownerKey, "company:")
			email = strings.ReplaceAll(emailKey, " ", ".") + "@placeholder.local"
		}
		ownerType := "individual"
		if (first == "" && last == "") && company != "" {
			ownerType = "company"
		}
		ownerReq := ownerServices.CreateOwnerRequest{
			FirstName:   first,
			LastName:    last,
			CompanyName: company,
			Email:       email,
			Phone:       english["phone"],
			OwnerType:   ownerType,
			Status:      "active",
			Metadata:    unmatchedOwner,
		}
		addrStreet := english["address_street"]
		addrCity := english["city"]
		addrPostal := english["address_postal_code"]
		addrCountry := english["address_country"]
		if addrCountry == "" {
			addrCountry = "Senegal"
		}
		if addrStreet != "" || addrCity != "" || addrPostal != "" || addrCountry != "" {
			ownerReq.Address = &ownerServices.AddressRequest{Street: addrStreet, City: addrCity, PostalCode: addrPostal, Country: addrCountry}
		}
		resp, err2 := h.getOwnerFacade().CreateOwner(c.Request.Context(), ownerReq, userID, tenantID)
		if err2 != nil {
			errors = append(errors, "row "+strconv.Itoa(rowIdx+1)+": owner create failed: "+err2.Error())
			h.logger.Error("import v2: owner create failed",
				domain.Field{Key: "row", Value: rowIdx + 1},
				domain.Field{Key: "error", Value: err2.Error()})
			continue
		}
		ownersIndex[ownerKey] = resp.ID
		ownersCreated++
		h.logger.Info("import v2: owner created",
			domain.Field{Key: "row", Value: rowIdx + 1},
			domain.Field{Key: "owner_id", Value: resp.ID.String()})
	}

	// Second pass: create properties linked to ownersIndex
	for rowIdx, english := range parsedRows {
		fullName := firstNonEmpty(english["owner_full_name"], english["owner_name"])
		np := splitName(fullName)
		first, last := np.first, np.last
		if first == "" && last == "" {
			if english["owner_first_name"] != "" || english["owner_last_name"] != "" {
				first = english["owner_first_name"]
				last = english["owner_last_name"]
			}
		}
		company := firstNonEmpty(english["company_name"], english["owner_company_name"])
		if company == "" && first != "" && last == "" {
			company = first
			first = ""
			last = ""
		}
		var ownerKey string
		if first != "" || last != "" {
			ownerKey = strings.ToLower(strings.TrimSpace(first + " " + last))
		} else if company != "" {
			ownerKey = "company:" + strings.ToLower(company)
		} else {
			ownerKey = strings.ToLower("row-" + strconv.Itoa(rowIdx+1) + "-owner")
		}
		h.logger.Info("import v2: creating property",
			domain.Field{Key: "row", Value: rowIdx + 1},
			domain.Field{Key: "owner_key", Value: ownerKey})
		unmatchedProperty := map[string]interface{}{}
		for k, v := range english {
			switch k {
			case "property_name", "property_type", "city", "address_street", "address_postal_code", "address_country":
				// known property keys
			default:
				if v != "" {
					unmatchedProperty[k] = v
				}
			}
		}
		// Build property request with required fields
		title := english["title"]
		if title == "" {
			title = firstNonEmpty(english["property_name"])
		}
		if title == "" {
			// As last resort, synthesize a title from owner/company and street
			ownerLabel := strings.TrimSpace(strings.TrimSpace(first + " " + last))
			if ownerLabel == "" {
				ownerLabel = company
			}
			street := english["address_street"]
			if ownerLabel != "" || street != "" {
				title = strings.TrimSpace(strings.Join([]string{ownerLabel, street}, " "))
				if title == "" {
					title = "Propriété"
				}
			} else {
				title = "Propriété"
			}
		}
		pType := propertyDomain.PropertyType(english["property_type"])
		if string(pType) == "" {
			pType = propertyDomain.PropertyType("apartment")
		}
		// Address (ensure non-empty values)
		pStreet := english["address_street"]
		pCity := english["city"]
		// pPostal := english["address_postal_code"]
		pCountry := english["address_country"]
		if pStreet == "" {
			pStreet = "Unknown Street"
		}
		if pCity == "" {
			pCity = "Unknown City"
		}
		if pCountry == "" {
			pCountry = "Senegal"
		}
		addr, addrErr := domain.NewAddress(pStreet, pCity, pCountry)
		if addrErr != nil {
			errors = append(errors, "row "+strconv.Itoa(rowIdx+1)+": invalid address: "+addrErr.Error())
			continue
		}
		propReq := propertyServices.CreatePropertyRequest{
			Title:        title,
			Description:  english["description"],
			PropertyType: pType,
			Address:      addr,
			City:         pCity,
			Neighborhood: english["neighborhood"],
			Region:       english["region"],
			Country:      pCountry,
			OwnerID:      ownersIndex[ownerKey],
		}
		_, pErr := h.propertyService.CreateProperty(c.Request.Context(), propReq, userID, tenantID)
		if pErr != nil {
			errors = append(errors, "row "+strconv.Itoa(rowIdx+1)+": property create failed: "+pErr.Error())
			h.logger.Error("import v2: property create failed",
				domain.Field{Key: "row", Value: rowIdx + 1},
				domain.Field{Key: "error", Value: pErr.Error()})
			continue
		}
		propertiesCreated++
		h.logger.Info("import v2: property created",
			domain.Field{Key: "row", Value: rowIdx + 1},
			domain.Field{Key: "title", Value: title})
	}

	presentation.SendSuccessResponse(c, 200, "Owners and properties imported successfully", gin.H{
		"owners_created":     ownersCreated,
		"properties_created": propertiesCreated,
		"errors":             errors,
		"total_rows":         len(records),
	})
}
