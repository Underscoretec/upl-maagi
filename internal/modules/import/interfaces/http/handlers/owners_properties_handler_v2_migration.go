package handlers

import (
	"fmt"
	"io"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	propertyServices "maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// ImportPropertiesFromOwnersCSV creates properties and attaches them to owners referenced in the CSV.
// Mandatory columns: Propriétaire, Biens, Commune, Quartier, Ilot, Lot, Section, Centre, Poste Comptable, NCC, Statut
func (h *OwnersPropertiesImportHandlerV2) ImportPropertiesFromOwnersCSV(c *gin.Context) {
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

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		presentation.SendErrorResponse(c, 400, "file missing: "+err.Error(), nil)
		return
	}
	defer file.Close()

	records, err := h.orchestrator.ParseCSV(c.Request.Context(), file)
	if err != nil {
		presentation.SendErrorResponse(c, 400, "csv parse error: "+err.Error(), nil)
		return
	}

	// Preload owners (simple page) and build lookup
	ownersResp, _ := h.getOwnerFacade().ListOwners(c.Request.Context(), tenantID, 500, 0, "", "", "", "")
	ownerByKey := map[string]domain.ID{}
	if ownersResp != nil {
		for _, o := range ownersResp.Owners {
			full := strings.ToLower(strings.TrimSpace(strings.TrimSpace(o.FirstName + " " + o.LastName)))
			if full != "" {
				ownerByKey[full] = o.ID
			}
			company := strings.ToLower(strings.TrimSpace(o.CompanyName))
			if company != "" {
				ownerByKey["company:"+company] = o.ID
			}
		}
	}

	created := 0
	errs := []string{}

	// Helper to normalize and pick values
	get := func(rec map[string]string, keys ...string) string {
		for _, k := range keys {
			for ok, v := range rec {
				nk := strings.ToLower(strings.TrimSpace(ok))
				if nk == strings.ToLower(strings.TrimSpace(k)) {
					return strings.TrimSpace(v)
				}
			}
		}
		return ""
	}

	for i, rec := range records {
		// Extract mandatory fields with French labels
		proprietaire := get(rec, "Propriétaire")
		typeBien := get(rec, "Biens")
		commune := get(rec, "Commune")
		quartier := get(rec, "Quartier")
		ilot := get(rec, "Ilot")
		lot := get(rec, "Lot")
		section := get(rec, "Section")
		centre := get(rec, "Centre")
		poste := get(rec, "Poste Comptable")
		ncc := get(rec, "NCC")
		statut := get(rec, "Statut")

		// Validate mandatory
		if strings.TrimSpace(proprietaire) == "" || strings.TrimSpace(typeBien) == "" || strings.TrimSpace(commune) == "" || strings.TrimSpace(quartier) == "" ||
			strings.TrimSpace(ilot) == "" || strings.TrimSpace(lot) == "" || strings.TrimSpace(section) == "" || strings.TrimSpace(centre) == "" || strings.TrimSpace(poste) == "" || strings.TrimSpace(ncc) == "" || strings.TrimSpace(statut) == "" {
			errs = append(errs, fmtError(i, "missing mandatory property fields"))
			continue
		}

		// Resolve owner key
		parts := strings.Fields(strings.TrimSpace(proprietaire))
		var ownerKey string
		if len(parts) <= 1 {
			ownerKey = "company:" + strings.ToLower(strings.TrimSpace(proprietaire))
		} else {
			last := parts[len(parts)-1]
			first := strings.Join(parts[:len(parts)-1], " ")
			ownerKey = strings.ToLower(strings.TrimSpace(first + " " + last))
		}
		ownerID := ownerByKey[ownerKey]
		if ownerID.IsEmpty() {
			// Try company fallback without prefix
			if id, ok := ownerByKey["company:"+strings.ToLower(strings.TrimSpace(proprietaire))]; ok {
				ownerID = id
			}
		}
		if ownerID.IsEmpty() {
			errs = append(errs, fmtError(i, "owner not found for: "+proprietaire))
			continue
		}

		// Optional fields
		cite := get(rec, "Cité")
		parcelle := get(rec, "Parcelle")
		copro := get(rec, "Copropriété")
		code := get(rec, "Code")

		// Build metadata from cadastral and admin fields
		metadata := map[string]interface{}{
			"code":            code,
			"ilot":            ilot,
			"lot":             lot,
			"section":         section,
			"parcelle":        parcelle,
			"copropriete":     copro,
			"centre":          centre,
			"poste_comptable": poste,
			"ncc":             ncc,
			"statut":          statut,
			"commune":         commune,
			"quartier":        quartier,
			"cite":            cite,
		}

		// Property Title synthesize
		title := strings.TrimSpace(typeBien + " - " + quartier)
		if title == "" {
			title = "Bien"
		}

		// Address: use commune/quartier placeholders
		street := quartier
		city := commune
		country := "Senegal"
		addr, addrErr := domain.NewAddress(street, city, country)
		if addrErr != nil {
			errs = append(errs, fmtError(i, "invalid address: "+addrErr.Error()))
			continue
		}

		pType := propertyDomain.PropertyType(strings.ToLower(typeBien))
		if string(pType) == "" {
			pType = propertyDomain.PropertyType("apartment")
		}

		req := propertyServices.CreatePropertyRequest{
			Title:        title,
			Description:  "",
			PropertyType: pType,
			Address:      addr,
			City:         city,
			Neighborhood: quartier,
			Region:       "",
			Country:      country,
			OwnerID:      ownerID,
		}
		// If CreatePropertyRequest does not support Metadata directly, include metadata by description fallback
		if req.Description == "" && len(metadata) > 0 {
			// lightweight embed: key=value pairs
			pairs := make([]string, 0, len(metadata))
			for k, v := range metadata {
				pairs = append(pairs, k+"="+fmt.Sprint(v))
			}
			req.Description = strings.Join(pairs, "; ")
		}

		if _, pErr := h.propertyService.CreateProperty(c.Request.Context(), req, userID, tenantID); pErr != nil {
			h.logger.Error("owners+properties: property create failed",
				domain.Field{Key: "row", Value: i + 1},
				domain.Field{Key: "error", Value: pErr.Error()},
				domain.Field{Key: "owner_key", Value: ownerKey})
			errs = append(errs, fmtError(i, "property create failed: "+pErr.Error()))
			continue
		}
		created++
	}

	presentation.SendSuccessResponse(c, 200, "Properties imported successfully", gin.H{"created": created, "errors": errs, "total_rows": len(records)})
}

// ImportMigration imports the denormalized migration CSV in a single upload.
// Control what gets processed with `entities` (query string or multipart form field):
//   - entities=owners,properties,renters,leases
//
// Defaults to all four. Dependencies are enforced:
//   - properties requires owners
//   - leases requires owners, properties, and renters
func (h *OwnersPropertiesImportHandlerV2) ImportMigration(c *gin.Context) {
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

	entitiesParam := strings.TrimSpace(c.Query("entities"))
	if entitiesParam == "" {
		entitiesParam = strings.TrimSpace(c.PostForm("entities"))
	}
	if entitiesParam == "" {
		entitiesParam = "owners,properties,renters,leases"
	}

	entities := map[string]bool{}
	for _, part := range strings.Split(entitiesParam, ",") {
		n := strings.ToLower(strings.TrimSpace(part))
		if n == "" {
			continue
		}
		switch n {
		case "owners", "properties", "renters", "leases":
			entities[n] = true
		default:
			presentation.SendErrorResponse(c, 400, "invalid entities value; allowed: owners,properties,renters,leases", nil)
			return
		}
	}

	importOwners := entities["owners"]
	importProperties := entities["properties"]
	importRenters := entities["renters"]
	importLeases := entities["leases"]

	if importProperties && !importOwners {
		presentation.SendErrorResponse(c, 400, "entities dependency: properties requires owners", nil)
		return
	}
	if importLeases {
		if !importOwners || !importProperties || !importRenters {
			presentation.SendErrorResponse(c, 400, "entities dependency: leases requires owners, properties, and renters", nil)
			return
		}
	}

	file, fileHeader, err := c.Request.FormFile("file")
	if err != nil {
		presentation.SendErrorResponse(c, 400, "file missing: "+err.Error(), nil)
		return
	}
	defer file.Close()

	// Stream CSV for bulk friendliness.
	csvReader, mappedHeaders, _, err := h.orchestrator.NewStreamingCSVReader(file)
	if err != nil {
		presentation.SendErrorResponse(c, 400, "csv parse error: "+err.Error(), nil)
		return
	}

	// Basic header sanity checks for the chosen entities.
	var hasOwnerCols, hasPropertyCols, hasRenterCols, hasLeaseCols bool
	for _, hname := range mappedHeaders {
		n := strings.ToLower(strings.TrimSpace(hname))
		if strings.HasPrefix(n, "owner_") || n == "legacy_owner_id" {
			hasOwnerCols = true
		}
		if strings.HasPrefix(n, "property_") || n == "legacy_property_id" {
			hasPropertyCols = true
		}
		if strings.HasPrefix(n, "renter_") {
			hasRenterCols = true
		}
		if strings.HasPrefix(n, "lease_") || n == "legacy_lease_id" {
			hasLeaseCols = true
		}
	}
	if importOwners && !hasOwnerCols {
		presentation.SendErrorResponse(c, 400, "csv missing owner_* columns", nil)
		return
	}
	if importProperties && !hasPropertyCols {
		presentation.SendErrorResponse(c, 400, "csv missing property_* columns", nil)
		return
	}
	if importRenters && !hasRenterCols {
		presentation.SendErrorResponse(c, 400, "csv missing renter_* columns", nil)
		return
	}
	if importLeases && !hasLeaseCols {
		presentation.SendErrorResponse(c, 400, "csv missing lease_* columns", nil)
		return
	}

	if importRenters && h.renterService == nil {
		presentation.SendErrorResponse(c, 500, "renter profile service unavailable", nil)
		return
	}
	if importLeases {
		if h.leaseService == nil {
			presentation.SendErrorResponse(c, 500, "lease service unavailable", nil)
			return
		}
		if h.unitService == nil {
			presentation.SendErrorResponse(c, 500, "unit service unavailable", nil)
			return
		}
	}

	var ownerProcessor *importProcessors.OwnerImportProcessor
	var propertyProcessor *importProcessors.PropertyImportProcessor
	var renterProcessor *importProcessors.RenterImportProcessor
	var leaseProcessor *importProcessors.LeaseImportProcessor

	if importOwners {
		ownerProcessor = importProcessors.NewOwnerImportProcessorWithProvider(h.getOwnerFacade)
		_ = ownerProcessor.PreProcess(c.Request.Context(), nil)
	}
	if importProperties {
		propertyProcessor = importProcessors.NewPropertyImportProcessor(h.propertyService)
		_ = propertyProcessor.PreProcess(c.Request.Context(), nil)
	}
	if importRenters {
		renterProcessor = importProcessors.NewRenterImportProcessor(h.renterService)
		_ = renterProcessor.PreProcess(c.Request.Context(), nil)
	}
	if importLeases {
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

		if ownerProcessor != nil {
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
		}

		if propertyProcessor != nil {
			hasAnyPropertyData := strings.TrimSpace(rec["legacy_property_id"]) != "" || strings.TrimSpace(rec["property_title"]) != "" || strings.TrimSpace(rec["property_type"]) != ""
			if hasAnyPropertyData {
				propRes, perr := propertyProcessor.ProcessRecord(c.Request.Context(), rec, tenantID, userID, processOptions)
				if perr != nil {
					propertiesFailed++
					errs = append(errs, fmt.Sprintf("row %d: property process error: %v", totalRows, perr))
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

		if renterProcessor != nil {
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
		}

		if leaseProcessor != nil {
			hasAnyLeaseData := strings.TrimSpace(rec["lease_start_date"]) != "" || strings.TrimSpace(rec["lease_end_date"]) != "" || strings.TrimSpace(rec["lease_monthly_rent"]) != "" || strings.TrimSpace(rec["legacy_lease_id"]) != ""
			if hasAnyLeaseData {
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
				if strings.TrimSpace(rec["renter_type"]) == "" {
					if strings.TrimSpace(rec["renter_company_name"]) != "" {
						rec["renter_type"] = "company"
					} else {
						rec["renter_type"] = "individual"
					}
				}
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

	presentation.SendSuccessResponse(c, 200, "Migration imported successfully", gin.H{
		"entities":           entitiesParam,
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
}
