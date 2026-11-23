# Swagger API Documentation Setup

## Quick Start (Option 1 - Recommended)

### Step 1: Install Dependencies

```bash
# Install swag CLI tool
go install github.com/swaggo/swag/cmd/swag@latest

# Add Swagger middleware dependencies
go get -u github.com/swaggo/gin-swagger
go get -u github.com/swaggo/files
```

### Step 2: Add Swagger Info to main.go

Add these annotations before the main function in `cmd/api/main.go`:

```go
// @title MAAGI Real Estate Management API
// @version 1.0
// @description Comprehensive API for real estate management in West Africa
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.maggi.com/support
// @contact.email support@maggi.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
```

### Step 3: Add Swagger Routes

Add to your main.go after other route definitions:

```go
import (
    _ "maagi/docs" // This will be generated
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
)

// In main() function, after setting up routes:
// Swagger documentation
r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
```

### Step 4: Generate Documentation

```bash
# Generate swagger documentation
swag init -g cmd/api/main.go --output docs --parseDependency --parseInternal

# Format the generated files
swag fmt
```

### Step 5: Access Documentation

Start your API server and navigate to:
- Swagger UI: http://localhost:8080/swagger/index.html
- JSON Spec: http://localhost:8080/swagger/doc.json

## Authentication Testing in Swagger UI

1. Click "Authorize" button in Swagger UI
2. Enter: `Bearer <your-jwt-token>`
3. Click "Authorize" to set token for all requests

## Module-Specific Documentation

Each module's endpoints are automatically grouped by tags:

- **Auth**: Authentication and authorization
- **Properties**: Property management
- **Financial**: Invoices, payments, revenue
- **Tenants**: Tenant management
- **Rental**: Leases and rent payments
- **Maintenance**: Work orders and contractors
- **Tax**: Tax calculations and compliance
- **Reporting**: Analytics and reports

## Updating Documentation

After making changes to API annotations:

```bash
# Regenerate documentation
swag init -g cmd/api/main.go --output docs --parseDependency --parseInternal

# Verify no errors
go build ./...

# Restart server to see changes
```

## Alternative: Using Makefile

Add to your Makefile:

```makefile
.PHONY: swagger
swagger:
	@echo "Generating Swagger documentation..."
	@swag init -g cmd/api/main.go --output docs --parseDependency --parseInternal
	@echo "✅ Swagger docs generated at http://localhost:8080/swagger/index.html"

.PHONY: swagger-fmt
swagger-fmt:
	@echo "Formatting Swagger annotations..."
	@swag fmt

.PHONY: run-with-swagger
run-with-swagger: swagger
	@echo "Starting API with Swagger UI..."
	@go run ./cmd/api/main.go
```

## Testing Without Authentication

For easier testing during development, you can temporarily disable auth for Swagger endpoints:

```go
// Add a public swagger route (for development only!)
public := r.Group("/api/v1/public")
{
    // ... other public routes
    
    // Development: Allow testing without auth
    if cfg.IsDevelopment() {
        public.GET("/test/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
    }
}
```

## Troubleshooting

### Common Issues:

1. **"Failed to load spec"**: Run `swag init` to generate docs
2. **Missing endpoints**: Check that handlers have proper annotations
3. **Auth not working**: Ensure "Bearer " prefix in token
4. **Changes not showing**: Regenerate with `swag init` and restart server

## Best Practices

1. **Keep annotations updated**: When adding/modifying endpoints
2. **Use consistent tags**: Group related endpoints
3. **Document request/response models**: Use struct tags
4. **Include examples**: Add example values in annotations
5. **Version your API**: Use path versioning (/api/v1, /api/v2)