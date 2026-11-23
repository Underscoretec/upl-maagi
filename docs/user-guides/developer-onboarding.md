# MAAGI Developer Onboarding Guide

## Welcome to MAAGI! 🎉

This guide will help you get up and running with the MAAGI Real Estate Management System development environment.

## Table of Contents
- [Prerequisites](#prerequisites)
- [Development Environment Setup](#development-environment-setup)
- [Project Structure](#project-structure)
- [Running the Application](#running-the-application)
- [Development Workflow](#development-workflow)
- [Testing](#testing)
- [Code Standards](#code-standards)
- [Common Tasks](#common-tasks)
- [Troubleshooting](#troubleshooting)

## Prerequisites

### Required Software
- **Go 1.24+**: [Download Go](https://golang.org/dl/)
- **Docker/Podman**: Container runtime
- **Git**: Version control
- **VSCode/GoLand**: Recommended IDEs

### Recommended Tools
- **Air**: Hot reload for Go development
- **Postman/Insomnia**: API testing
- **DBeaver/pgAdmin**: Database management
- **curl**: Command-line API testing

### System Requirements
- **OS**: Linux, macOS, or Windows with WSL2
- **RAM**: 8GB minimum, 16GB recommended
- **Storage**: 5GB free space

## Development Environment Setup

### 1. Clone the Repository
```bash
git clone <repository-url>
cd MAAGI
```

### 2. Install Dependencies
```bash
# Install Go dependencies
go mod download

# Install Air for hot reload (optional)
go install github.com/cosmtrek/air@latest
```

### 3. Environment Configuration
Create a `.env` file in the project root:
```env
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=maagi_user
DB_PASSWORD=maagi_password
DB_NAME=maagi_db
DB_SSLMODE=disable

# JWT Configuration  
JWT_SECRET=your-super-secret-jwt-key-change-in-production
JWT_EXPIRES_IN=3600

# Server Configuration
SERVER_PORT=8080
SERVER_ENV=development

# External Services (optional)
NATS_URL=nats://localhost:4222
REDIS_URL=redis://localhost:6379
```

### 4. Start Infrastructure Services
```bash
# Start PostgreSQL, NATS, and Redis
podman-compose up -d postgres nats redis

# Or with Docker Compose
docker-compose up -d postgres nats redis
```

### 5. Database Setup
The database will be automatically initialized with:
- Schema creation
- Sample data seeding
- User accounts with default passwords

### 6. Verify Setup
```bash
# Check database connectivity
podman exec -it maggi-postgres psql -U maagi_user -d maagi_db -c "SELECT COUNT(*) FROM users;"

# Should return: count = 6 (sample users)
```

## Project Structure

### High-Level Architecture
```
MAAGI/
├── cmd/api/                    # Application entrypoint
├── internal/modules/           # Business modules
│   ├── auth/                   # Authentication & authorization
│   ├── property/               # Property management  
│   ├── financial/              # Financial operations
│   └── shared/                 # Shared components
├── scripts/                    # Database and deployment scripts
├── docs/                       # Documentation
├── .air.toml                   # Hot reload configuration
├── docker-compose.yml          # Infrastructure services
├── go.mod                      # Go dependencies
└── README.md                   # Project overview
```

### Module Structure (Clean Architecture)
```
module/
├── domain/                     # Business entities & rules
│   ├── entities.go            # Core business objects
│   ├── repositories.go        # Repository interfaces
│   └── services.go            # Domain services
├── application/               # Use cases & business logic
│   ├── services/              # Application services
│   └── interfaces/            # Port interfaces
├── infrastructure/            # External concerns
│   ├── repositories/          # Database implementations
│   └── external/              # External service clients
└── presentation/              # HTTP layer
    ├── handlers/              # HTTP handlers
    ├── routes/                # Route definitions
    └── dto/                   # Data transfer objects
```

### Key Files
- `cmd/api/main.go`: Application startup
- `internal/shared/config/`: Configuration management
- `internal/shared/domain/`: Shared domain concepts
- `scripts/sql-seeds/`: Database initialization scripts

## Running the Application

### Option 1: With Hot Reload (Recommended for Development)
```bash
# Install Air if not already installed
go install github.com/cosmtrek/air@latest

# Start with hot reload
air
```

### Option 2: Standard Go Run
```bash
go run cmd/api/main.go
```

### Option 3: Docker Compose (Full Stack)
```bash
# Start everything including the app
podman-compose up -d

# View logs
podman-compose logs -f maggi-app
```

### Verify Application is Running
```bash
# Health check
curl http://localhost:8080/health

# Expected response:
{
  "status": "healthy",
  "service": "MAAGI Real Estate API", 
  "version": "1.0.0"
}
```

## Development Workflow

### 1. Authentication
All API endpoints require authentication. First, get a token:
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@maagi-demo.com",
    "password": "password123"
  }'
```

Save the `access_token` for subsequent requests.

### 2. Making API Calls
```bash
# Use the token in subsequent requests
curl -H "Authorization: Bearer <your-token>" \
     http://localhost:8080/api/v1/properties
```

### 3. Database Changes
When making schema changes:

1. **Update the SQL seed files** in `scripts/sql-seeds/`
2. **Update Go models** in the appropriate `domain/` package
3. **Restart the database** to apply changes:
   ```bash
   podman-compose restart postgres
   ```
4. **Test the changes** thoroughly

### 4. Adding New Features
Follow the Clean Architecture pattern:

1. **Domain Layer**: Define entities and business rules
2. **Application Layer**: Implement use cases
3. **Infrastructure Layer**: Add repository implementations
4. **Presentation Layer**: Create HTTP handlers and routes

## Testing

### Test Users
The system comes with pre-seeded test users:

| Email | Password | Role | Description |
|-------|----------|------|-------------|
| admin@maagi-demo.com | password123 | system_admin | Full system access |
| manager@maagi-demo.com | password123 | property_manager | Property management |
| ibrahima.ndiaye@maagi-demo.com | password123 | agent | Real estate agent |
| amadou.diop@example.com | password123 | owner | Property owner |

### Sample Data
The system includes:
- **5 Properties**: Various types (villa, apartment, house)
- **4 Listings**: 3 sales + 1 rental listing
- **Financial Records**: Sample invoices and payments
- **User Accounts**: Different role types

### Running Tests
```bash
# Run unit tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run integration tests (requires running database)
go test -tags=integration ./...
```

### Manual API Testing
Use the provided examples in `docs/API_REFERENCE.md`:

1. **Authentication**: Login and get token
2. **Properties**: List and create properties  
3. **Listings**: Create sales/rental listings
4. **Financials**: Generate invoices and payments

## Code Standards

### Go Conventions
- Follow standard Go formatting: `gofmt`
- Use `golint` and `go vet` for code quality
- Follow effective Go practices
- Use meaningful variable and function names

### Architecture Principles
- **Domain-Driven Design**: Business logic in domain layer
- **Clean Architecture**: Dependencies point inward
- **SOLID Principles**: Single responsibility, open/closed, etc.
- **DRY Principle**: Don't repeat yourself

### Database Guidelines
- **Use UUIDs** for all primary keys
- **Include audit fields** (created_at, updated_at, etc.)
- **Use JSONB** for complex nested data
- **Add proper indexes** for query performance
- **Use transactions** for multi-table operations

### API Design
- **RESTful endpoints** with proper HTTP methods
- **Consistent response format** with success/error structure
- **Proper HTTP status codes**
- **Bearer token authentication**
- **Input validation** and error handling

## Common Tasks

### Adding a New API Endpoint

1. **Define the route** in the appropriate module's routes file
2. **Create the handler** in `presentation/handlers/`
3. **Implement the service logic** in `application/services/`  
4. **Add repository methods** if needed in `infrastructure/repositories/`
5. **Update documentation** in `docs/API_REFERENCE.md`

Example:
```go
// 1. Route definition
router.GET("/api/v1/properties/:id", handler.GetProperty)

// 2. Handler implementation
func (h *PropertyHandler) GetProperty(c *gin.Context) {
    id := c.Param("id")
    property, err := h.propertyService.GetProperty(ctx, id)
    // ... handle response
}

// 3. Service method
func (s *PropertyService) GetProperty(ctx context.Context, id string) (*Property, error) {
    return s.propertyRepo.FindByID(ctx, id)
}
```

### Adding Database Migrations

1. **Create SQL file** in `scripts/sql-seeds/`
2. **Update docker-compose.yml** to mount the new file
3. **Restart database** to apply changes
4. **Update Go models** to match schema

### Debugging Common Issues

#### Database Connection Issues
```bash
# Check if PostgreSQL is running
podman ps | grep postgres

# Check database logs
podman logs maggi-postgres

# Test connection manually
podman exec -it maggi-postgres psql -U maagi_user -d maagi_db
```

#### GORM/JSONB Issues
- Ensure GORM models use `datatypes.JSON` for JSONB fields
- Check that database columns match Go struct field names
- Verify embedded struct prefixes match database column names

#### Authentication Issues
- Verify JWT secret is set in environment
- Check token expiration
- Ensure proper Bearer token format

## Troubleshooting

### Common Error Messages

#### "column does not exist"
- **Cause**: Database schema mismatch with Go models
- **Solution**: Check database schema vs Go struct tags
- **Fix**: Add missing columns or update struct tags

#### "numeric field overflow"  
- **Cause**: Monetary values exceeding BIGINT limits
- **Solution**: Use appropriate value ranges for money fields
- **Fix**: Store amounts as cents/centimes (multiply by 100)

#### "invalid or expired token"
- **Cause**: JWT token issues
- **Solution**: Generate fresh token via login endpoint
- **Fix**: Check JWT secret and expiration settings

### Development Tips

1. **Use Air for hot reload** - saves time during development
2. **Check database logs** when debugging data issues  
3. **Use Postman collections** for API testing
4. **Keep documentation updated** as you make changes
5. **Test with different user roles** to verify permissions

### Getting Help

1. **Check the documentation** in `/docs` directory
2. **Review error logs** in application output
3. **Inspect database state** using database tools
4. **Test API endpoints** with curl or Postman
5. **Ask team members** for code reviews and guidance

## Next Steps

After completing the onboarding:

1. **Explore the codebase** - understand the module structure
2. **Try the sample API calls** - familiarize yourself with endpoints
3. **Read the architecture documentation** - understand design decisions
4. **Pick up a starter task** - begin contributing to the project
5. **Set up your development environment** fully with preferred tools

## Resources

- **API Reference**: `docs/API_REFERENCE.md`
- **System Architecture**: `docs/SYSTEM_ARCHITECTURE.md`  
- **Database Schema**: `docs/DATABASE_SCHEMA.md`
- **Go Documentation**: https://golang.org/doc/
- **GORM Documentation**: https://gorm.io/docs/
- **Gin Documentation**: https://gin-gonic.com/docs/

---

Welcome to the MAAGI development team! 🚀 

*This onboarding guide is current as of the Go 1.24 upgrade and system architecture improvements.*