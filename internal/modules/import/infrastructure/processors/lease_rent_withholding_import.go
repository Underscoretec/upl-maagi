package processors

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// lease_rent_withholding_import.go — the lease imports read renter withholding at source (property tax
// redesign §6.2) from two optional columns: withholds_tax (true/false; yes/no, oui/non and the VRAI/FAUX French
// Excel writes are read too) and withholding_from (YYYY-MM-DD,
// defaults to the lease start), also accepted with the lease_ prefix the combined import uses. Which renters may withhold is the country's rule; a row the rule refuses
// still creates its lease, without withholding, and says why.

// warningRentWithholding is the row metadata key of a refused withholding.
const warningRentWithholding = "warning_rent_withholding"

// importedRentWithholding reads the withholding columns of a row. nil when the row does not withhold.
func importedRentWithholding(record map[string]string, leaseStart time.Time) (*rentalServices.RentWithholdingInput, error) {
	col := func(key string) string {
		if v := strings.TrimSpace(record["lease_"+key]); v != "" {
			return v
		}
		return strings.TrimSpace(record[key])
	}
	raw := strings.ToLower(col("withholds_tax"))
	switch raw {
	case "", "false", "no", "non", "n", "faux", "0":
		if col("withholding_from") != "" {
			return nil, fmt.Errorf("withholding_from is set but withholds_tax is not true")
		}
		return nil, nil
	case "true", "yes", "oui", "y", "o", "vrai", "1":
	default:
		return nil, fmt.Errorf("withholds_tax must be true or false, got %q", col("withholds_tax"))
	}
	from := leaseStart
	if v := col("withholding_from"); v != "" {
		d, err := time.Parse("2006-01-02", v)
		if err != nil {
			return nil, fmt.Errorf("withholding_from must be a date (YYYY-MM-DD), got %q", v)
		}
		from = d
	}
	if from.IsZero() {
		return nil, fmt.Errorf("withholds_tax needs withholding_from or the lease start date")
	}
	return &rentalServices.RentWithholdingInput{From: &from}, nil
}

// leaseCreator is what createLeaseWithWithholding needs from the lease service.
type leaseCreator interface {
	CreateLease(ctx context.Context, req rentalServices.CreateLeaseRequest, tenantID, createdBy domain.ID) (*rentalServices.LeaseResponse, error)
}

// createLeaseWithWithholding creates the lease; when the country's rule refuses its withholding it creates
// the lease without it and returns the reason as a warning.
func createLeaseWithWithholding(ctx context.Context, svc leaseCreator, req rentalServices.CreateLeaseRequest, tenantID, userID domain.ID) (*rentalServices.LeaseResponse, string, error) {
	resp, err := svc.CreateLease(ctx, req, tenantID, userID)
	if err == nil || req.RentWithholding == nil || !isRentWithholdingError(err) {
		return resp, "", err
	}
	req.RentWithholding = nil
	resp, retryErr := svc.CreateLease(ctx, req, tenantID, userID)
	if retryErr != nil {
		return nil, "", retryErr
	}
	return resp, "lease created without renter withholding: " + err.Error(), nil
}

func isRentWithholdingError(err error) bool {
	var de *domain.DomainError
	return errors.As(err, &de) && (de.Type == rentalServices.ErrCodeRentWithholdingNotAllowed || de.Type == rentalServices.ErrCodeRentWithholdingInvalidDate ||
		de.Type == rentalServices.ErrCodeRentWithholdingNeedsTaxNumber)
}
