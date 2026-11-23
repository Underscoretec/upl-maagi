package modules

import (
	"os"
	"time"

	"maagi/cmd/api/bootstrap"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalJobs "maagi/internal/modules/rental/infrastructure/jobs"
)

// wireProformaExpiry builds the proforma expiry sweep (issued / pending-approval proformas past their
// validity expire and release their unit) on the rental queue of the shared River client. Tenants
// are enumerated with the same SECURITY DEFINER function the tasks sweep uses.
func (m *RentalModule) wireProformaExpiry(app *bootstrap.Application) error {
	if m.prospectService == nil || app.PilotPgxPool == nil {
		return nil
	}
	sweeper := rentalServices.NewProformaExpirySweepService(&tasksTenantListerAdapter{pool: app.PilotPgxPool}, m.prospectService)

	interval := time.Duration(0)
	if v := os.Getenv("PROFORMA_EXPIRY_INTERVAL"); v != "" {
		if d, perr := time.ParseDuration(v); perr == nil && d > 0 {
			interval = d
		}
	}
	host := riverJobHost(app)
	if err := host.Add("rental", rentalJobs.ProformaExpiryJobConfig(host.Workers(), sweeper, interval, riverJobsLogger())); err != nil {
		return err
	}
	app.Logger.Info("Wired proforma expiry sweep (River, hourly)")
	return nil
}
