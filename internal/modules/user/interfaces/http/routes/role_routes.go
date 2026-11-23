package routes

import (
	"github.com/gin-gonic/gin"
	
	"maagi/internal/modules/user/interfaces/http/handlers"
)

// SetupRoleRoutes sets up all role-related routes
func SetupRoleRoutes(api *gin.RouterGroup, roleHandler *handlers.RoleHandler) {
	// Role CRUD operations
	// Note: GET /api/v1/roles automatically filters roles based on the current user's permissions
	// - System roles are only visible to system administrators
	// - Users can only see roles at or below their organization level
	roles := api.Group("/roles")
	{
		roles.POST("", roleHandler.CreateRole)           // POST /api/v1/roles
		roles.GET("", roleHandler.ListRoles)             // GET /api/v1/roles?category=agency (filtered by permissions)
		roles.GET("/:id", roleHandler.GetRole)           // GET /api/v1/roles/:id
		roles.PUT("/:id", roleHandler.UpdateRole)        // PUT /api/v1/roles/:id
		roles.DELETE("/:id", roleHandler.DeleteRole)     // DELETE /api/v1/roles/:id

		// Role hierarchy (also filtered by permissions)
		roles.GET("/hierarchy", roleHandler.GetRoleHierarchy) // GET /api/v1/roles/hierarchy
	}

	// Role assignment operations
	assignments := api.Group("/role-assignments")
	{
		assignments.POST("", roleHandler.AssignRole)                              // POST /api/v1/role-assignments
		assignments.POST("/bulk", roleHandler.BulkAssignRoles)                    // POST /api/v1/role-assignments/bulk
		assignments.DELETE("/users/:user_id/roles/:role_id", roleHandler.RemoveRole) // DELETE /api/v1/role-assignments/users/:user_id/roles/:role_id
	}

	// User permissions
	users := api.Group("/users")
	{
		users.GET("/:user_id/permissions", roleHandler.GetUserEffectivePermissions) // GET /api/v1/users/:user_id/permissions
	}
}

// SetupRoleManagementRoutes sets up administrative role management routes (for admins only)
func SetupRoleManagementRoutes(admin *gin.RouterGroup, roleHandler *handlers.RoleHandler) {
	// Administrative role operations (require higher privileges)
	admin.POST("/roles", roleHandler.CreateRole)
	admin.PUT("/roles/:id", roleHandler.UpdateRole)
	admin.DELETE("/roles/:id", roleHandler.DeleteRole)
	admin.POST("/role-assignments/bulk", roleHandler.BulkAssignRoles)
}