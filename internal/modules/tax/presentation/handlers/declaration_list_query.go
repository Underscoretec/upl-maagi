package handlers

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tax/application/services"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/shared/presentation"
)

// Error codes returned by GET /tax/declarations for a bad query parameter.
const (
	errCodeDeclarationListInvalidPagination  = "tax.declarations.invalid_pagination"
	errCodeDeclarationListInvalidStatus      = "tax.declarations.invalid_status"
	errCodeDeclarationListInvalidQuarter     = "tax.declarations.invalid_quarter"
	errCodeDeclarationListInvalidLegalStatus = "tax.declarations.invalid_legal_status"
)

const declarationListMaxSearchRunes = 200

var legalStatusPattern = regexp.MustCompile(`^[a-z][a-z_]{0,49}$`)

// declarationListQuery is the parsed query of GET /tax/declarations.
type declarationListQuery struct {
	Filters  services.ListTaxDeclarationsFilters
	Page     int
	PageSize int
}

// parseDeclarationListQuery reads year, page and page_size (or the older limit and offset),
// search, status, quarter, tax_center, legal_status and owner_code. It returns an error code
// when a parameter is invalid. An unknown or out-of-range year falls back to the current year,
// as the endpoint always did.
func parseDeclarationListQuery(c *gin.Context, now time.Time) (declarationListQuery, string) {
	var q declarationListQuery

	year := now.Year()
	if y, err := strconv.Atoi(strings.TrimSpace(c.Query("year"))); err == nil && y >= 2000 && y <= 2100 {
		year = y
	}

	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		return q, errCodeDeclarationListInvalidPagination
	}
	// Older callers send limit/offset instead of page/page_size.
	if _, ok := c.GetQuery("page_size"); !ok {
		if v, ok := c.GetQuery("limit"); ok {
			n, err := strconv.Atoi(v)
			if err != nil {
				return q, errCodeDeclarationListInvalidPagination
			}
			pp.PageSize = n
		}
	}
	offsetSet := false
	offset := 0
	if _, ok := c.GetQuery("page"); !ok {
		if v, ok := c.GetQuery("offset"); ok {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return q, errCodeDeclarationListInvalidPagination
			}
			offset, offsetSet = n, true
		}
	}
	pp.Defaults()
	if offsetSet {
		pp.Page = offset/pp.PageSize + 1
	} else {
		offset = pp.Offset()
	}

	status := strings.TrimSpace(c.Query("status"))
	if status != "" && !domain.IsDeclarationPaymentStatus(status) {
		return q, errCodeDeclarationListInvalidStatus
	}

	quarter := 0
	if v := strings.TrimSpace(c.Query("quarter")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 4 {
			return q, errCodeDeclarationListInvalidQuarter
		}
		quarter = n
	}

	legalStatus := strings.TrimSpace(c.Query("legal_status"))
	if legalStatus != "" && !legalStatusPattern.MatchString(legalStatus) {
		return q, errCodeDeclarationListInvalidLegalStatus
	}

	search := strings.TrimSpace(c.Query("search"))
	if r := []rune(search); len(r) > declarationListMaxSearchRunes {
		search = string(r[:declarationListMaxSearchRunes])
	}

	q.Page = pp.Page
	q.PageSize = pp.PageSize
	q.Filters = services.ListTaxDeclarationsFilters{
		Year:        year,
		Limit:       pp.PageSize,
		Offset:      offset,
		Search:      search,
		Status:      status,
		Quarter:     quarter,
		TaxCenter:   strings.TrimSpace(c.Query("tax_center")),
		LegalStatus: legalStatus,
		OwnerCode:   strings.TrimSpace(c.Query("owner_code")),
		AsOf:        now,
	}
	return q, ""
}
