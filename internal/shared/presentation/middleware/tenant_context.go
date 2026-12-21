package middleware

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"
)

// pilotPool is the dedicated, RLS-fenced sqlc/pgx pool. When set,
// TenantContextMiddleware attaches a lazy per-request pgx unit of work
// (database.PgxUoW) so migrated sqlc/pgx handlers can share ONE tenant-scoped
// tx for the request (Track C — Phase 2). Set via SetPilotPool at startup; nil ⇒
// no pgx UoW (GORM-only path, unchanged).
var pilotPool *pgxpool.Pool

// SetPilotPool registers the sqlc/pgx pilot pool used by the per-request pgx unit
// of work. Call once during startup, after the pool is opened.
func SetPilotPool(pool *pgxpool.Pool) {
	pilotPool = pool
}

// TenantContextMiddleware sets up per-request tenant isolation for RLS.
//
// It extracts tenant_id and role from the Gin context (set by AuthMiddleware) and
// stashes them on the request context (database.ContextWithTenant / ContextWithUserRole)
// so pgx repositories can open tenant-scoped transactions (database.RunInTenantTx /
// InTenantTx), and enforces tenant status (suspended/inactive) before the handler runs.
//
// When the pilot pgx pool is wired it also attaches a lazy per-request pgx unit of
// work (database.PgxUoW) so opted-in handlers can share ONE tenant-scoped tx; it is
// committed/rolled back based on the response status. Handlers that don't opt in run
// their own self-contained database.RunInTenantTx.
//
// This middleware MUST be applied after AuthMiddleware in the middleware chain.
func TenantContextMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		// Extract tenant_id set by AuthMiddleware from JWT claims.
		// Auth module middleware stores domain.ID; shared middleware stores string.
		if tenantID, exists := c.Get("tenant_id"); exists {
			if tid := fmt.Sprintf("%v", tenantID); tid != "" {
				ctx = database.ContextWithTenant(ctx, tid)
			}
		}

		// Extract role set by AuthMiddleware from JWT claims
		if role, exists := c.Get("role"); exists {
			if r, ok := role.(string); ok && r != "" {
				ctx = database.ContextWithUserRole(ctx, r)
			}
		}

		tenantID := database.TenantFromContext(ctx)
		if tenantID == "" {
			c.Request = c.Request.WithContext(ctx)
			c.Next()
			return
		}

		// Check tenant status BEFORE opening the RLS transaction.
		// Skip for the system tenant and platform admin roles.
		if tenantStatusChecker != nil && tenantID != "00000000-0000-0000-0000-000000000001" {
			// Check if user is a platform admin (exempt from tenant status checks)
			isPlatformAdmin := false
			if roles, exists := c.Get("roles"); exists {
				if rolesSlice, ok := roles.([]string); ok {
					isPlatformAdmin = isSystemAdmin(rolesSlice)
				} else if roleInterface, ok := roles.([]interface{}); ok {
					roleStrs := make([]string, len(roleInterface))
					for i, r := range roleInterface {
						if str, ok := r.(string); ok {
							roleStrs[i] = str
						}
					}
					isPlatformAdmin = isSystemAdmin(roleStrs)
				}
			}
			if !isPlatformAdmin {
				if role, exists := c.Get("role"); exists {
					if roleStr, ok := role.(string); ok && roleStr != "" {
						isPlatformAdmin = isSystemAdmin([]string{roleStr})
					}
				}
			}

			if !isPlatformAdmin {
				status, err := tenantStatusChecker.GetStatus(c.Request.Context(), tenantID)
				if err != nil {
					// Fail closed: an agency whose status cannot be read may be suspended.
					// (The status cache answers with the last status it read when a read
					// fails, so this only happens when none was ever read.)
					log.Printf("WARNING: tenant status check failed for %s: %v (refusing request)", tenantID, err)
					presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "tenant_status_unavailable",
						"Your organization's status could not be checked. Please try again shortly.", nil)
					c.Abort()
					return
				} else {
					switch status {
					case "suspended":
						presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "tenant_suspended",
							"Your organization's account has been suspended. Please contact your administrator.", nil)
						c.Abort()
						return
					case "inactive":
						presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "tenant_inactive",
							"Your organization's account has been deactivated. Please contact support.", nil)
						c.Abort()
						return
					}
				}
			}
		}

		// Per-request pgx unit of work: migrated sqlc/pgx handlers can share ONE
		// tenant-scoped pgx tx for this request (SET LOCAL ROLE + app.current_tenant_id
		// are applied when the tx opens). It is LAZY — opens no connection unless a
		// handler calls database.RequestTx — and is committed/rolled back below.
		// Handlers that don't opt in run their own self-contained database.RunInTenantTx.
		var uow *database.PgxUoW
		if pilotPool != nil {
			userRole := database.UserRoleFromContext(ctx)
			uow = database.NewPgxUoW(pilotPool, tenantID, userRole)
			ctx = database.WithPgxUoW(ctx, uow)
		}

		c.Request = c.Request.WithContext(ctx)

		// Handle panics — roll back the pgx UoW if one was opened.
		defer func() {
			if r := recover(); r != nil {
				if uow != nil {
					_ = uow.Rollback(context.Background())
				}
				panic(r)
			}
		}()

		c.Next()

		// Commit or rollback the pgx UoW based on response status, on a fresh
		// context — the request context may already be cancelled once the response
		// has been written.
		if c.Writer.Status() >= http.StatusInternalServerError || len(c.Errors) > 0 {
			if uow != nil {
				_ = uow.Rollback(context.Background())
			}
		} else if uow != nil {
			if err := uow.Commit(context.Background()); err != nil {
				log.Printf("ERROR: failed to commit pgx unit-of-work: %v", err)
				_ = uow.Rollback(context.Background())
			}
		}
	}
}
