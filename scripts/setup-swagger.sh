#!/bin/bash

# Setup Swagger for MAAGI API
# This script installs and configures Swagger UI for API documentation

set -e

echo "🚀 Setting up Swagger documentation for MAAGI API..."
echo "=================================================="

# Check if swag is installed
if ! command -v swag &> /dev/null; then
    echo "📦 Installing swag CLI tool..."
    go install github.com/swaggo/swag/cmd/swag@latest
    echo "✅ Swag CLI installed"
else
    echo "✅ Swag CLI already installed"
fi

# Add Swagger dependencies
echo "📦 Adding Swagger dependencies..."
go get -u github.com/swaggo/gin-swagger
go get -u github.com/swaggo/files
echo "✅ Dependencies added"

# Check if main.go has swagger annotations
if ! grep -q "@title" cmd/api/main.go; then
    echo "📝 Adding Swagger annotations to main.go..."
    # Create a backup
    cp cmd/api/main.go cmd/api/main.go.backup
    
    # Add swagger annotations at the beginning of the file (after package declaration)
    sed -i '' '3i\
// @title MAAGI Real Estate Management API\
// @version 1.0\
// @description Comprehensive API for real estate management in West Africa\
// @termsOfService http://swagger.io/terms/\
\
// @contact.name API Support\
// @contact.url http://www.maagi.com/support\
// @contact.email support@maagi.com\
\
// @license.name Apache 2.0\
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html\
\
// @host localhost:8080\
// @BasePath /api/v1\
\
// @securityDefinitions.apikey BearerAuth\
// @in header\
// @name Authorization\
// @description Type "Bearer" followed by a space and JWT token.\
' cmd/api/main.go
    echo "✅ Swagger annotations added"
else
    echo "✅ Swagger annotations already present"
fi

# Generate Swagger documentation
echo "📚 Generating Swagger documentation..."
swag init -g cmd/api/main.go --output docs --parseDependency --parseInternal

if [ -f "docs/swagger/swagger.json" ]; then
    echo "✅ Swagger documentation generated successfully"
    echo ""
    echo "📊 API Statistics:"
    echo "=================="
    
    # Count endpoints per module
    echo "Endpoints by module:"
    for tag in "Auth" "Properties" "Financial" "Tenants" "Rental" "Maintenance" "Tax" "Reporting"; do
        count=$(grep -o "\"$tag\"" docs/swagger/swagger.json 2>/dev/null | wc -l | tr -d ' ')
        if [ "$count" -gt 0 ]; then
            printf "  %-15s: %s endpoints\n" "$tag" "$count"
        fi
    done
    
    echo ""
    echo "✅ Setup Complete!"
    echo "=================="
    echo ""
    echo "📝 Next steps:"
    echo "1. Add swagger route to cmd/api/main.go:"
    echo "   import ("
    echo '       _ "maagi/docs"'
    echo '       swaggerFiles "github.com/swaggo/files"'
    echo '       ginSwagger "github.com/swaggo/gin-swagger"'
    echo "   )"
    echo ""
    echo "   // Add after other routes:"
    echo '   r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))'
    echo ""
    echo "2. Restart your API server"
    echo "3. Access Swagger UI at: http://localhost:8080/swagger/index.html"
    echo ""
    echo "🎯 Tip: Run 'make swagger' to regenerate docs after API changes"
else
    echo "❌ Failed to generate Swagger documentation"
    exit 1
fi