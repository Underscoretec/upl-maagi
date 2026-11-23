package services

import (
	"context"
	"net"
	"strings"

	auditpb "maagi/internal/grpc/generated/proto/audit/v1"
	auditDomain "maagi/internal/modules/audit/domain"
	"maagi/internal/shared/domain"
)

// AuditEventEnricher implements audit event enrichment
type AuditEventEnricher struct {
	logger domain.Logger
}

// NewAuditEventEnricher creates a new audit event enricher
func NewAuditEventEnricher(logger domain.Logger) auditDomain.AuditEventEnricher {
	return &AuditEventEnricher{
		logger: logger,
	}
}

// EnrichEvent enriches an audit event with additional context
func (e *AuditEventEnricher) EnrichEvent(ctx context.Context, event *auditpb.AuditEvent) error {
	// Add basic metadata if missing
	if event.Metadata == nil {
		event.Metadata = make(map[string]string)
	}

	// Add enrichment timestamp
	event.Metadata["enriched_at"] = "true"
	event.Metadata["enricher_version"] = "1.0.0"

	// Enrich with geolocation if client IP is available
	if event.RequestContext != nil && event.RequestContext.ClientIp != "" {
		if err := e.AddGeolocation(ctx, event, event.RequestContext.ClientIp); err != nil {
			e.logger.Warn("Failed to add geolocation", domain.Field{Key: "error", Value: err})
		}
	}

	// Enrich user context if user ID is available
	if event.UserContext != nil && event.UserContext.UserId != "" {
		if userID, err := domain.ParseID(event.UserContext.UserId); err == nil {
			if err := e.AddUserContext(ctx, event, userID); err != nil {
				e.logger.Warn("Failed to enrich user context", domain.Field{Key: "error", Value: err})
			}
		}
	}

	// Enrich tenant context if tenant ID is available
	if event.UserContext != nil && event.UserContext.TenantId != "" {
		if tenantID, err := domain.ParseID(event.UserContext.TenantId); err == nil {
			if err := e.AddTenantContext(ctx, event, tenantID); err != nil {
				e.logger.Warn("Failed to enrich tenant context", domain.Field{Key: "error", Value: err})
			}
		}
	}

	// Add security context enrichment
	if err := e.AddSecurityContext(ctx, event); err != nil {
		e.logger.Warn("Failed to add security context", domain.Field{Key: "error", Value: err})
	}

	return nil
}

// AddGeolocation adds geolocation information based on client IP
func (e *AuditEventEnricher) AddGeolocation(ctx context.Context, event *auditpb.AuditEvent, clientIP string) error {
	// Basic IP validation and classification
	ip := net.ParseIP(clientIP)
	if ip == nil {
		return nil // Invalid IP
	}

	if event.RequestContext == nil {
		event.RequestContext = &auditpb.RequestContext{}
	}

	if event.RequestContext.ClientLocation == nil {
		event.RequestContext.ClientLocation = &auditpb.GeoLocation{}
	}

	// Classify IP type
	if ip.IsLoopback() {
		event.RequestContext.ClientLocation.Country = "Local"
		event.RequestContext.ClientLocation.Region = "Localhost"
		event.RequestContext.ClientLocation.City = "Local"
		event.RequestContext.ClientLocation.Timezone = "Local"
	} else if ip.IsPrivate() {
		event.RequestContext.ClientLocation.Country = "Private"
		event.RequestContext.ClientLocation.Region = "Private Network"
		event.RequestContext.ClientLocation.City = "Internal"
		event.RequestContext.ClientLocation.Timezone = "Internal"
	} else {
		// For public IPs, we would typically use a geolocation service
		// For now, just mark as external
		event.RequestContext.ClientLocation.Country = "External"
		event.RequestContext.ClientLocation.Region = "External Network"
		event.RequestContext.ClientLocation.City = "External"
		event.RequestContext.ClientLocation.Timezone = "External"
		
		// In production, integrate with services like MaxMind GeoIP2, IP2Location, etc.
		// geo, err := geoService.GetLocation(clientIP)
		// if err == nil {
		//     event.RequestContext.ClientLocation.Country = geo.Country
		//     event.RequestContext.ClientLocation.Region = geo.Region
		//     event.RequestContext.ClientLocation.City = geo.City
		//     event.RequestContext.ClientLocation.Timezone = geo.Timezone
		//     event.RequestContext.ClientLocation.Latitude = geo.Latitude
		//     event.RequestContext.ClientLocation.Longitude = geo.Longitude
		//     event.RequestContext.ClientLocation.Isp = geo.ISP
		// }
	}

	// Add to tags for easier filtering
	if event.Tags == nil {
		event.Tags = []string{}
	}

	ipType := "external"
	if ip.IsLoopback() {
		ipType = "localhost"
	} else if ip.IsPrivate() {
		ipType = "private"
	}
	event.Tags = append(event.Tags, "geo:"+ipType)

	return nil
}

// AddUserContext enriches the event with additional user context
func (e *AuditEventEnricher) AddUserContext(ctx context.Context, event *auditpb.AuditEvent, userID domain.ID) error {
	// In production, this would fetch user details from user service
	// For now, just add basic metadata
	if event.Metadata == nil {
		event.Metadata = make(map[string]string)
	}

	event.Metadata["user_enriched"] = "true"
	
	// Add to tags
	if event.Tags == nil {
		event.Tags = []string{}
	}
	event.Tags = append(event.Tags, "user:authenticated")

	// In production:
	// user, err := userService.GetUser(ctx, userID)
	// if err == nil {
	//     if event.UserContext == nil {
	//         event.UserContext = &auditpb.UserContext{}
	//     }
	//     event.UserContext.DepartmentId = user.DepartmentID.String()
	//     event.UserContext.OrganizationId = user.OrganizationID.String()
	//     // Add role information, permissions, etc.
	// }

	return nil
}

// AddTenantContext enriches the event with tenant context
func (e *AuditEventEnricher) AddTenantContext(ctx context.Context, event *auditpb.AuditEvent, tenantID domain.ID) error {
	// In production, this would fetch tenant details
	if event.Metadata == nil {
		event.Metadata = make(map[string]string)
	}

	event.Metadata["tenant_enriched"] = "true"

	// Add to tags
	if event.Tags == nil {
		event.Tags = []string{}
	}
	event.Tags = append(event.Tags, "tenant:"+tenantID.String())

	// In production:
	// tenant, err := tenantService.GetTenant(ctx, tenantID)
	// if err == nil {
	//     event.Metadata["tenant_name"] = tenant.Name
	//     event.Metadata["tenant_tier"] = tenant.Tier
	//     event.Metadata["tenant_region"] = tenant.Region
	// }

	return nil
}

// AddSecurityContext adds security-related context to the event
func (e *AuditEventEnricher) AddSecurityContext(ctx context.Context, event *auditpb.AuditEvent) error {
	if event.SecurityContext == nil {
		event.SecurityContext = &auditpb.SecurityContext{}
	}

	// Analyze request for potential security concerns
	securityFlags := []string{}

	// Check for suspicious patterns in the request
	if event.RequestContext != nil {
		// Check user agent for suspicious patterns
		if event.RequestContext.UserAgent != "" {
			userAgent := strings.ToLower(event.RequestContext.UserAgent)
			if strings.Contains(userAgent, "bot") || 
			   strings.Contains(userAgent, "crawler") ||
			   strings.Contains(userAgent, "scanner") {
				securityFlags = append(securityFlags, "automated_client")
				event.SecurityContext.SuspiciousActivity = true
			}
		}

		// Check for unusual request patterns
		if event.RequestContext.ContentLength > 10*1024*1024 { // > 10MB
			securityFlags = append(securityFlags, "large_payload")
		}

		// Check client IP for known patterns
		if event.RequestContext.ClientIp != "" {
			ip := net.ParseIP(event.RequestContext.ClientIp)
			if ip != nil && !ip.IsPrivate() && !ip.IsLoopback() {
				// In production, check against threat intelligence feeds
				// For now, just tag external IPs
				securityFlags = append(securityFlags, "external_ip")
			}
		}
	}

	// Check response for error patterns
	if event.ResponseContext != nil {
		if event.ResponseContext.StatusCode >= 400 {
			securityFlags = append(securityFlags, "error_response")
			
			if event.ResponseContext.StatusCode == 401 {
				securityFlags = append(securityFlags, "authentication_failure")
			} else if event.ResponseContext.StatusCode == 403 {
				securityFlags = append(securityFlags, "authorization_failure")
			}
		}
	}

	// Check for high-frequency actions (would require historical data)
	if event.ServiceContext != nil {
		// Tag sensitive operations
		sensitiveOperations := []string{"delete", "remove", "destroy", "purge"}
		for _, op := range sensitiveOperations {
			if strings.Contains(strings.ToLower(event.ServiceContext.MethodName), op) {
				securityFlags = append(securityFlags, "destructive_operation")
				event.SecurityContext.RiskLevel = auditpb.RiskLevel_RISK_LEVEL_MEDIUM
				break
			}
		}

		// Tag administrative operations
		adminOperations := []string{"admin", "system", "config", "settings"}
		for _, op := range adminOperations {
			if strings.Contains(strings.ToLower(event.ServiceContext.MethodName), op) {
				securityFlags = append(securityFlags, "administrative_operation")
				if event.SecurityContext.RiskLevel == auditpb.RiskLevel_RISK_LEVEL_UNSPECIFIED {
					event.SecurityContext.RiskLevel = auditpb.RiskLevel_RISK_LEVEL_LOW
				}
				break
			}
		}
	}

	// Set risk factors
	event.SecurityContext.RiskFactors = securityFlags

	// Determine overall risk level if not already set
	if event.SecurityContext.RiskLevel == auditpb.RiskLevel_RISK_LEVEL_UNSPECIFIED {
		if len(securityFlags) > 3 {
			event.SecurityContext.RiskLevel = auditpb.RiskLevel_RISK_LEVEL_HIGH
		} else if len(securityFlags) > 1 {
			event.SecurityContext.RiskLevel = auditpb.RiskLevel_RISK_LEVEL_MEDIUM
		} else if len(securityFlags) > 0 {
			event.SecurityContext.RiskLevel = auditpb.RiskLevel_RISK_LEVEL_LOW
		}
	}

	// Add security tags to main tags
	if event.Tags == nil {
		event.Tags = []string{}
	}
	
	for _, flag := range securityFlags {
		event.Tags = append(event.Tags, "security:"+flag)
	}

	return nil
}