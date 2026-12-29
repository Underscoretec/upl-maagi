package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_task_sync_middleware.go — after a tax write succeeds, ask for the agency's tax tasks to be brought in step
// (property tax redesign P0.5a). One hook for every action that can open or close a tax task (a statement recorded
// or its file attached, a difference resolved, an owner payment, a receipt recorded or removed, a taxpayer's account
// number entered); the sync itself runs a few seconds later in the background and reads the records.

// WithTaxTaskSync supplies the request of a tax task sync. Without it only the nightly pass keeps the tasks in step.
func WithTaxTaskSync(t services.TaxTaskSyncTrigger) TaxRoutesOption {
	return func(c *taxRoutesConfig) { c.taskSync = t }
}

func taxTaskSyncAfterWrite(trigger services.TaxTaskSyncTrigger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if trigger == nil || isTaxReadMethod(c.Request.Method) || c.Writer.Status() >= 400 {
			return
		}
		tenantID, ok := contextTenant(c)
		if !ok {
			return
		}
		trigger.RequestTaxTaskSync(c.Request.Context(), tenantID)
	}
}

// contextTenant reads the tenant the auth middleware set: a string on the tax routes, an ID on others.
func contextTenant(c *gin.Context) (sharedDomain.ID, bool) {
	v, ok := c.Get("tenant_id")
	if !ok {
		return sharedDomain.ID{}, false
	}
	switch t := v.(type) {
	case sharedDomain.ID:
		return t, !t.IsEmpty()
	case string:
		id, err := sharedDomain.ParseID(t)
		return id, err == nil && !id.IsEmpty()
	}
	return sharedDomain.ID{}, false
}
