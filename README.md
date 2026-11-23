# MAAGI Real Estate Management System

A production-grade event-driven application for real estate property and rental management built with Go, following Domain-Driven Design (DDD) principles.

## 🏗️ Architecture

- **Backend**: Go 1.25+ with Gin framework
- **Database**: PostgreSQL 17 with schema-per-module
- **Messaging**: NATS JetStream for event-driven architecture
- **Cache**: Redis for session management and caching
- **Authentication**: JWT with RBAC/PBAC authorization
- **Architecture Pattern**: Modular Monolith with DDD

## 🚀 Quick Start

New here? Start with **[CONTRIBUTING.md](CONTRIBUTING.md)**: how the repository is organised, the daily workflow and the conventions. To set up your machine, follow **[docs/operations/dev-environment-setup.md](docs/operations/dev-environment-setup.md)**, from a fresh clone to a signed-in agency.

Prerequisites: Go 1.27, Node.js 20.19+ or 22.12+, Podman (with podman-compose).

## 📁 Project Structure

```
MAAGI/
├── cmd/api/                    # Application entrypoint
├── internal/
│   ├── modules/                # Business modules (DDD)
│   │   ├── auth/              # Authentication & Authorization
│   │   ├── property/          # Property Management
│   │   ├── rental/            # Rental Operations
│   │   ├── financial/         # Financial Management
│   │   ├── maintenance/       # Maintenance Management
│   │   ├── tax/               # Tax Management
│   │   └── reporting/         # Reports & Analytics
│   └── shared/                # Shared components
│       ├── domain/            # Common domain models
│       └── infrastructure/    # Shared infrastructure
├── scripts/                   # Deployment & utility scripts
├── docs/                     # Architecture documentation
└── test/                     # Integration tests
```

### Module Structure (DDD)

Each module follows Domain-Driven Design layers:

```
internal/modules/auth/
├── domain/                    # Domain layer
│   ├── user.go               # Entities
│   ├── role.go               # Aggregates
│   ├── events.go             # Domain events
│   └── repositories.go       # Repository interfaces
├── application/               # Application layer
│   ├── services/             # Application services
│   ├── commands/             # Command handlers
│   └── queries/              # Query handlers
├── infrastructure/           # Infrastructure layer
│   ├── repositories/         # Data access
│   └── external/             # External services
└── interfaces/               # Interface layer
    └── http/                 # REST API handlers
```

## 🗄️ Database

### Schema Organization

The system uses PostgreSQL with schema-per-module approach:

- `auth` - User management and authentication
- `property` - Property information and management
- `rental` - Lease agreements and rental operations
- `financial` - Payments, invoices, and financial tracking
- `maintenance` - Property maintenance requests and work orders
- `tax` - Tax notices and payment tracking
- `reporting` - Generated reports and analytics

### Migrations

Database migrations are handled by GORM's AutoMigrate feature. To run migrations:

```bash
go run cmd/migrate/main.go
```

## 🔐 Authentication & Authorization

The system implements a hybrid RBAC + PBAC authorization model:

### Roles

- **agency_admin**: Full agency management access
- **agent**: Property and lease management within agency
- **owner**: Property owner with read access to owned properties
- **tenant**: Tenant with access to lease and payment information

### API Authentication

All API endpoints (except registration/login) require JWT authentication:

```bash
# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@agency.com", "password": "password"}'

# Use the returned token
curl -X GET http://localhost:8080/api/v1/properties \
  -H "Authorization: Bearer <your-jwt-token>"
```

## 📊 Monitoring & Health Checks

### Health Check Endpoints

- **API**: `GET /health`
- **Database**: `GET /health/db`
- **NATS**: `GET /health/nats`
- **Redis**: `GET /health/redis`

### Service Monitoring

- **NATS Monitoring**: http://localhost:8222
- **Application Metrics**: Prometheus format at `/metrics`

## 🧪 Testing

### Run Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific module tests
go test ./internal/modules/auth/...

# Run integration tests
go test ./test/integration/...
```

### Test Structure

- **Unit Tests**: Located alongside source files (`*_test.go`)
- **Integration Tests**: In `/test/integration/`
- **Domain Tests**: Focus on business logic validation
- **Repository Tests**: Database interaction testing

## 🔄 Event-Driven Architecture

The system uses NATS JetStream for event-driven communication between modules:

### Domain Events

Events are published when domain state changes:

```go
// Example: User registration event
user.AddEvent(NewUserRegisteredEvent(user.ID, user.TenantID, user.Email.String(), userType))
```

### Event Handlers

Modules can subscribe to events from other modules:

```go
// Example: Send welcome email when user registers
func (h *EmailHandler) HandleUserRegistered(ctx context.Context, event UserRegisteredEvent) error {
    return h.emailService.SendWelcomeEmail(event.Email)
}
```

## 🐳 Development with Containers

**New machine:** follow [docs/operations/dev-environment-setup.md](docs/operations/dev-environment-setup.md), from a fresh clone to a signed-in agency.

The local stack (PostgreSQL, NATS, Redis, Vault, Garage, MailHog, observability, Temporal) is defined in `docker-compose.dev.yml` and driven by the Makefile:

```bash
make dev-services     # start the stack and wait for it to be healthy
make dev-hot          # run the API with hot reload (or: make run-local)
make stop-services    # stop the stack
```

The production stacks are `docker-compose.vps.yml` (single-server VPS) and `docker-compose.production-{infra,app,db}.yml` (Hetzner). The deploy workflows copy them by name: do not move or rename them without updating `.github/workflows/`.

## 🌍 Environment Configuration

Configuration is managed through environment variables with fallback to config files:

### Key Environment Variables

```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=maagi_user
DB_PASSWORD=maagi_password
DB_NAME=maagi_db

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRES_IN=3600

# NATS
NATS_URL=nats://localhost:4222

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
```

## 📚 API Documentation

### OpenAPI Specification

The complete API specification is available in `/docs/openapi-spec.yaml`.

### AsyncAPI Specification

Event specifications are documented in `/docs/asyncapi-spec.yaml`.

### Key API Endpoints

#### Authentication
- `POST /api/v1/auth/register/agency` - Register new agency
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh JWT token
- `POST /api/v1/auth/logout` - Logout user

#### Properties
- `GET /api/v1/properties` - List properties
- `POST /api/v1/properties` - Create property
- `GET /api/v1/properties/{id}` - Get property details
- `PUT /api/v1/properties/{id}` - Update property
- `DELETE /api/v1/properties/{id}` - Delete property

#### Users
- `GET /api/v1/users/profile` - Get current user profile
- `PUT /api/v1/users/profile` - Update user profile
- `POST /api/v1/users` - Create new user (admin only)

## 🚀 Deployment

### Production Deployment

1. Build the application:
   ```bash
   go build -o maagi-api cmd/api/main.go
   ```

2. Set production environment variables
3. Run database migrations
4. Start the application:
   ```bash
   ./maagi-api
   ```

### Docker Production Build

```bash
docker build -t maagi-api .
docker run -p 8080:8080 maagi-api
```

## 🤝 Contributing

1. Follow Go best practices and conventions
2. Write tests for new features
3. Update documentation for API changes
4. Use conventional commit messages
5. Ensure all tests pass before submitting PRs

## 📋 Todo / Roadmap

- [x] Implement comprehensive search with filters for Properties, Property Owners, and Renters
- [ ] Add payment gateway integrations (Orange Money, MTN Money, Wave)
- [ ] Implement real-time notifications
- [ ] Add email templates and notification system
- [ ] Implement file upload for property documents
- [ ] Add comprehensive logging and monitoring
- [ ] Set up CI/CD pipeline
- [ ] Add frontend application (Vue.js)

## 🔍 Search Capabilities

MAAGI includes production-grade search functionality for:

### **Properties** 🏡
- Location-based search (GPS, city, region, neighborhood)
- Physical characteristics (bedrooms, bathrooms, area, floors)
- Property features (garden, pool, balcony, elevator, security)
- Financial filters (price ranges, rent ranges)
- Property types and status filtering

### **Property Owners** 👤
- Personal and company information search
- Portfolio metrics (property count, active listings)
- Financial data (portfolio value, rental income)
- Geographic distribution analysis
- Activity and registration tracking

### **Renters/Tenants** 🏠
- Personal information and demographics
- Lease status and payment history
- Financial criteria (income, credit score)
- Application and vetting status
- Property preferences and history

### **Key Features**
- **Full-text search** with PostgreSQL FTS
- **Geospatial queries** with PostGIS
- **Advanced filtering** with 50+ filter options
- **Result caching** with Redis
- **Search analytics** and insights
- **Auto-complete suggestions**
- **RESTful API** with comprehensive documentation

For detailed search documentation, see [Search Implementation Guide](docs/archive/SEARCH_IMPLEMENTATION_GUIDE.md).

### Example Usage
```bash
# Search for luxury apartments in Dakar
curl -X POST "http://localhost:8080/api/v1/search/properties" \
  -H "Authorization: Bearer YOUR_JWT" \
  -d '{"city": "Dakar", "property_types": ["apartment"], "min_bedrooms": 3}'

# Find property owners with large portfolios
curl -X POST "http://localhost:8080/api/v1/search/owners" \
  -H "Authorization: Bearer YOUR_JWT" \
  -d '{"min_properties_owned": 10, "has_active_listings": true}'

# Search for qualified rental applicants
curl -X POST "http://localhost:8080/api/v1/search/renters" \
  -H "Authorization: Bearer YOUR_JWT" \
  -d '{"min_credit_score": 650, "has_active_lease": false}'
```

## 🐛 Troubleshooting

### Common Issues

1. **Database Connection Failed**
   - Ensure PostgreSQL is running: `./scripts/start-services.sh`
   - Check database credentials in `.env`

2. **NATS Connection Failed**
   - Verify NATS is running: `podman ps` or `docker ps`
   - Check NATS URL in configuration

3. **Tests Failing**
   - Run `go mod tidy` to ensure dependencies are up to date
   - Check if test database is accessible

### Logs

```bash
# Application logs
tail -f logs/maggi.log

# Service logs
podman-compose logs -f postgres
podman-compose logs -f nats
podman-compose logs -f redis
```

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.
