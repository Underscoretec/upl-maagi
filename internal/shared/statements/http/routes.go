package http

import (
	"github.com/gin-gonic/gin"

	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
)

// statementsViewPermission is the permission slug gating both statements
// endpoints (agency_financials:view), split into the (resource, action) pair
// AuthMiddleware.RequirePermission expects. Seeded by migration
// 20261016174858_provision_agency_financial_visibility_permissions.sql.
const (
	statementsPermissionResource = "agency_financials"
	statementsPermissionAction   = "view"
)

// RegisterRoutes registers the shared, party-agnostic statements endpoints
// under the given router group (expected to already be scoped to /api/v1,
// with auth + tenant-context middleware applied — see the bootstrap wiring in
// cmd/api/register_routes.go). Both routes require agency_financials:view.
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler, authMiddle *authMiddleware.AuthMiddleware) {
	requireView := authMiddle.RequirePermission(statementsPermissionResource, statementsPermissionAction)

	rg.GET("/statements", requireView, handler.ListStatements)
	rg.GET("/statements/:party_type/:id", requireView, handler.GetStatement)
}
