# MAAGI Advanced Search & Filtering Architecture

> **Text matching:** every free-text search ignores accents, case, apostrophes and hyphens. How to write one: [Text Search Matching](text-search-matching.md). Parts of this older document (GORM, `ILIKE` examples) predate that rule.

## Table of Contents
1. [Overview](#overview)
2. [System Architecture](#system-architecture)
3. [Domain Model](#domain-model)
4. [Technical Implementation](#technical-implementation)
5. [API Design](#api-design)
6. [Performance & Optimization](#performance--optimization)
7. [Security Considerations](#security-considerations)
8. [Monitoring & Analytics](#monitoring--analytics)
9. [Deployment & Scaling](#deployment--scaling)
10. [Future Enhancements](#future-enhancements)

## Overview

The MAAGI Advanced Search & Filtering system provides comprehensive real estate search capabilities across properties, sales listings, and rental listings. Built using Domain-Driven Design (DDD) principles, the system leverages PostgreSQL's advanced features including JSONB queries, full-text search, and PostGIS geospatial capabilities.

### Key Features
- **Multi-Entity Search**: Properties, sales listings, rental listings, maintenance requests
- **Advanced Filtering**: JSONB-based property features, financial ranges, geographic boundaries
- **Geospatial Search**: GPS coordinates, radius search, bounding box queries
- **Full-Text Search**: PostgreSQL tsvector with relevance ranking
- **Performance Optimization**: Redis caching, search analytics, query optimization
- **Auto-Complete**: Real-time search suggestions and type-ahead functionality

### Technology Stack
- **Backend**: Go with Gin framework
- **Database**: PostgreSQL with PostGIS extension
- **Cache**: Redis for search result caching
- **ORM**: GORM with custom query builders
- **Architecture**: Domain-Driven Design (DDD)

## System Architecture

### High-Level Architecture
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   REST API      │    │   GraphQL API   │    │   WebSocket     │
│   Endpoints     │    │   (Future)      │    │   (Real-time)   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
┌─────────────────────────────────────────────────────────────────┐
│                    Presentation Layer                           │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐ │
│  │ Search Handler  │  │ Route Manager   │  │ Middleware      │ │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                 │
┌─────────────────────────────────────────────────────────────────┐
│                    Application Layer                            │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐ │
│  │ Search Service  │  │ Cache Service   │  │ Analytics Svc   │ │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                 │
┌─────────────────────────────────────────────────────────────────┐
│                     Domain Layer                                │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐ │
│  │ Search Query    │  │ Search Result   │  │ Search Types    │ │
│  │ Aggregates      │  │ Value Objects   │  │ & Enums         │ │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                 │
┌─────────────────────────────────────────────────────────────────┐
│                  Infrastructure Layer                           │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐ │
│  │ PostgreSQL      │  │ Redis Cache     │  │ External APIs   │ │
│  │ Repository      │  │ Repository      │  │ (Future)        │ │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### Module Structure
```
internal/modules/search/
├── application/
│   └── services/
│       └── search_service.go          # Business logic and orchestration
├── domain/
│   ├── search_query.go                # Search domain models
│   ├── repositories.go                # Repository interfaces
│   └── search_result.go               # Result aggregates
├── infrastructure/
│   └── repositories/
│       ├── postgres_search_repository.go  # PostgreSQL implementation
│       └── redis_cache_repository.go      # Redis cache implementation
├── presentation/
│   ├── handlers/
│   │   └── search_handler.go          # HTTP handlers
│   └── routes/
│       └── search_routes.go           # Route definitions
└── module.go                          # Module initialization
```

## Domain Model

### Core Entities

#### SearchQuery
The main aggregate root representing a comprehensive search request:
```go
type SearchQuery struct {
    Query       string                 // Full-text search query
    SearchTypes []SearchType          // Entity types to search
    Limit       int                   // Result pagination
    Offset      int                   // Pagination offset
    SortBy      string               // Sorting field
    SortOrder   SortOrder            // ASC/DESC
    
    Location    *LocationSearch       // Geographic filters
    Property    *PropertyFilters      // Property-specific filters
    Listing     *ListingFilters       // Listing-specific filters
    Financial   *FinancialFilters     // Price and financial filters
    DateRange   *DateRangeFilters     // Date-based filters
    Options     *SearchOptions        // Advanced search options
}
```

#### LocationSearch
Geographic search capabilities:
```go
type LocationSearch struct {
    // Text-based location
    City         string
    Region       string
    Country      string
    Neighborhood string
    PostalCode   string
    
    // GPS-based search
    GPS          *GPSSearch      // Radius search from coordinates
    BoundingBox  *BoundingBox    // Rectangular area search
}
```

#### PropertyFilters
Advanced property filtering with JSONB support:
```go
type PropertyFilters struct {
    PropertyTypes  []string            // house, apartment, etc.
    PropertyStatus []string            // available, rented, etc.
    
    // Physical characteristics
    MinBedrooms    *int
    MaxBedrooms    *int
    MinBathrooms   *int
    MaxBathrooms   *int
    MinArea        *float64           // m²
    MaxArea        *float64           // m²
    
    // JSONB-based features
    Features       *FeatureFilters    // Pool, garden, elevator, etc.
    Utilities      *UtilityFilters    // Electricity, water, internet
}
```

### Value Objects

#### FeatureFilters
JSONB-based property feature filtering:
```go
type FeatureFilters struct {
    HasGarden        *bool
    HasPool          *bool
    HasBalcony       *bool
    HasElevator      *bool
    HasSecurity      *bool
    HasAirCon        *bool
    PetFriendly      *bool
    AccessibleDesign *bool
}
```

#### GPSSearch
Geospatial search parameters:
```go
type GPSSearch struct {
    Latitude     float64
    Longitude    float64
    RadiusKM     float64    // Search radius in kilometers
    RadiusMeters int        // Precise radius in meters
}
```

### Search Types
```go
type SearchType string

const (
    SearchTypeProperty          SearchType = "property"
    SearchTypeSalesListing      SearchType = "sales_listing"
    SearchTypeRentalListing     SearchType = "rental_listing"
    SearchTypeMaintenanceRequest SearchType = "maintenance_request"
    SearchTypeUser              SearchType = "user"
    SearchTypeAll               SearchType = "all"
)
```

## Technical Implementation

### Database Schema Integration

#### Properties Table
```sql
CREATE TABLE properties (
    id UUID PRIMARY KEY,
    title VARCHAR NOT NULL,
    description TEXT,
    property_type VARCHAR NOT NULL,
    property_status VARCHAR NOT NULL,
    latitude DECIMAL(10,8),
    longitude DECIMAL(11,8),
    
    -- JSONB fields for advanced filtering
    features JSONB,           -- Property features (pool, garden, etc.)
    address JSONB,            -- Structured address data
    legal_restrictions JSONB, -- Legal and zoning information
    
    -- Physical characteristics
    bedrooms INTEGER,
    bathrooms INTEGER,
    total_area DECIMAL(10,2),
    land_area DECIMAL(10,2),
    parking_spaces INTEGER,
    
    -- Indexing for performance
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for optimal search performance
CREATE INDEX idx_properties_location ON properties USING GIST (
    ST_SetSRID(ST_MakePoint(longitude, latitude), 4326)
);
CREATE INDEX idx_properties_features ON properties USING GIN (features);
CREATE INDEX idx_properties_fulltext ON properties USING GIN (
    to_tsvector('english', title || ' ' || description)
);
CREATE INDEX idx_properties_type_status ON properties (property_type, property_status);
CREATE INDEX idx_properties_bedrooms_bathrooms ON properties (bedrooms, bathrooms);
```

#### Sales Listings Table
```sql
CREATE TABLE sales_listings (
    id UUID PRIMARY KEY,
    property_id UUID REFERENCES properties(id),
    status VARCHAR NOT NULL,
    price JSONB NOT NULL,        -- Money object with amount and currency
    commission_rate DECIMAL(5,2),
    is_exclusive BOOLEAN DEFAULT false,
    
    -- Marketing and visibility
    marketing_channels JSONB,    -- Array of marketing channels
    featured_until TIMESTAMP,
    
    -- Statistics
    view_count INTEGER DEFAULT 0,
    inquiry_count INTEGER DEFAULT 0,
    
    listed_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_sales_listings_price ON sales_listings USING GIN (price);
CREATE INDEX idx_sales_listings_status ON sales_listings (status);
CREATE INDEX idx_sales_listings_featured ON sales_listings (featured_until) WHERE featured_until IS NOT NULL;
```

### JSONB Query Implementation

#### Property Features Search
```go
func (r *PostgreSQLSearchRepository) buildFeatureFilters(db *gorm.DB, features *domain.FeatureFilters, tableAlias string) *gorm.DB {
    if features.HasPool != nil {
        db = db.Where(fmt.Sprintf("%s.features->>'has_pool' = ?", tableAlias), 
                     fmt.Sprintf("%t", *features.HasPool))
    }
    
    if features.HasGarden != nil {
        db = db.Where(fmt.Sprintf("%s.features->>'has_garden' = ?", tableAlias), 
                     fmt.Sprintf("%t", *features.HasGarden))
    }
    
    if features.HasElevator != nil {
        db = db.Where(fmt.Sprintf("%s.features->>'has_elevator' = ?", tableAlias), 
                     fmt.Sprintf("%t", *features.HasElevator))
    }
    
    return db
}
```

#### Complex JSONB Queries
```go
// Search for properties with specific amenities
db.Where("features @> ?", `{"has_pool": true, "has_garden": true}`)

// Search by array elements in JSONB
db.Where("features->'amenities' ? ?", "swimming_pool")

// Numeric comparisons in JSONB
db.Where("(features->>'parking_spaces')::int >= ?", minParkingSpaces)
```

### Geospatial Query Implementation

#### GPS Radius Search
```go
func (r *PostgreSQLSearchRepository) buildGPSFilters(db *gorm.DB, gps *domain.GPSSearch, tableAlias string) *gorm.DB {
    return db.Where(fmt.Sprintf(`
        ST_DWithin(
            ST_SetSRID(ST_MakePoint(%s.longitude, %s.latitude), 4326),
            ST_SetSRID(ST_MakePoint(?, ?), 4326),
            ?
        )`, tableAlias, tableAlias), 
        gps.Longitude, gps.Latitude, gps.RadiusKM*1000) // Convert km to meters
}
```

#### Bounding Box Search
```go
func (r *PostgreSQLSearchRepository) buildBoundingBoxFilters(db *gorm.DB, bbox *domain.BoundingBox, tableAlias string) *gorm.DB {
    return db.Where(fmt.Sprintf(`
        %s.latitude BETWEEN ? AND ? AND 
        %s.longitude BETWEEN ? AND ?`, tableAlias, tableAlias),
        bbox.SouthLat, bbox.NorthLat, bbox.WestLng, bbox.EastLng)
}
```

### Full-Text Search Implementation

#### PostgreSQL Full-Text Search
```go
func (r *PostgreSQLSearchRepository) buildFullTextSearch(db *gorm.DB, searchText string, tableAlias string) *gorm.DB {
    tsQuery := "plainto_tsquery('english', ?)"
    tsVector := fmt.Sprintf("to_tsvector('english', %s.title || ' ' || %s.description)", tableAlias, tableAlias)
    
    return db.Where(fmt.Sprintf("%s @@ %s", tsVector, tsQuery), searchText).
             Select(fmt.Sprintf("*, ts_rank_cd(%s, %s) as relevance_score", tsVector, tsQuery))
}
```

#### Fuzzy Matching
```go
func (r *PostgreSQLSearchRepository) buildFuzzySearch(db *gorm.DB, searchText string, tableAlias string) *gorm.DB {
    // Use PostgreSQL similarity functions
    return db.Where(fmt.Sprintf("similarity(%s.title, ?) > 0.3", tableAlias), searchText).
             Or(fmt.Sprintf("similarity(%s.description, ?) > 0.2", tableAlias), searchText)
}
```

### Caching Strategy

#### Cache Key Generation
```go
func (s *SearchService) generateCacheKey(tenantID shared.ID, query domain.SearchQuery) string {
    queryStr := fmt.Sprintf("%s-%v-%s-%s-%d-%d",
        tenantID,
        query.SearchTypes,
        query.Query,
        query.SortBy,
        query.Limit,
        query.Offset)
    
    // Add filters to cache key
    if query.Location != nil && query.Location.GPS != nil {
        queryStr += fmt.Sprintf("-lat%f-lng%f-r%f",
            query.Location.GPS.Latitude,
            query.Location.GPS.Longitude,
            query.Location.GPS.RadiusKM)
    }
    
    // Generate MD5 hash for consistent key length
    hash := md5.Sum([]byte(queryStr))
    return fmt.Sprintf("search:%x", hash)
}
```

#### Cache TTL Strategy
```go
// Different TTL based on search type and complexity
func (s *SearchService) getCacheTTL(query domain.SearchQuery) time.Duration {
    if query.Location != nil && query.Location.GPS != nil {
        return 15 * time.Minute // Location searches change less frequently
    }
    
    if query.Financial != nil {
        return 5 * time.Minute  // Price searches need fresher data
    }
    
    return 1 * time.Hour // General searches
}
```

## API Design

### REST Endpoints

#### Primary Search Endpoints
```http
POST /api/v1/search
Content-Type: application/json

{
  "query": "luxury apartment",
  "search_types": ["property", "sales_listing"],
  "location": {
    "city": "Los Angeles",
    "gps": {
      "latitude": 34.0522,
      "longitude": -118.2437,
      "radius_km": 5.0
    }
  },
  "property": {
    "property_types": ["apartment", "condo"],
    "min_bedrooms": 2,
    "max_bedrooms": 4,
    "features": {
      "has_pool": true,
      "has_elevator": true
    }
  },
  "financial": {
    "min_sales_price": {"amount": 500000, "currency": "USD"},
    "max_sales_price": {"amount": 1500000, "currency": "USD"}
  },
  "options": {
    "use_cache": true,
    "include_aggregations": true,
    "full_text_search": true,
    "fuzzy_matching": true
  }
}
```

#### Response Format
```json
{
  "properties": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "title": "Luxury Downtown Apartment",
      "description": "Beautiful 3BR/2BA with city views",
      "property_type": "apartment",
      "property_status": "available",
      "city": "Los Angeles",
      "region": "California",
      "gps": {
        "latitude": 34.0522,
        "longitude": -118.2437,
        "distance": 2.3
      },
      "price": {"amount": 850000, "currency": "USD"},
      "bedrooms": 3,
      "bathrooms": 2,
      "total_area": 120.5,
      "relevance_score": 0.85,
      "matching_reasons": ["Location match", "Price range match", "Bedroom criteria"]
    }
  ],
  "total_results": 147,
  "total_pages": 15,
  "current_page": 1,
  "execution_time": "235ms",
  "search_insights": {
    "location_insights": {
      "covered_areas": ["Downtown", "Hollywood", "Beverly Hills"],
      "average_price": {"amount": 725000, "currency": "USD"},
      "property_density": 45.2
    },
    "aggregations": {
      "property_types": {
        "apartment": 89,
        "condo": 43,
        "house": 15
      },
      "price_ranges": {
        "500k-750k": 67,
        "750k-1M": 52,
        "1M-1.5M": 28
      }
    }
  }
}
```

#### Specialized Endpoints

**Location-Based Search**
```http
POST /api/v1/search/location?lat=34.0522&lng=-118.2437&radius_km=5
```

**Full-Text Search**
```http
GET /api/v1/search/fulltext?q=luxury+apartment&search_types=property&limit=20
```

**Auto-Complete Suggestions**
```http
GET /api/v1/search/suggestions?q=downtown+la&suggestion_types=location,property_type
```

**Search Analytics**
```http
GET /api/v1/search/analytics?date_from=2023-01-01&date_to=2023-12-31
```

### Query Parameters

#### Common Parameters
- `q` - Search query string
- `limit` - Number of results (default: 20, max: 100)
- `offset` - Pagination offset (default: 0)
- `sort_by` - Sort field (price, created_at, relevance_score)
- `sort_order` - Sort direction (asc, desc)

#### Location Parameters
- `city`, `region`, `country` - Text-based location
- `lat`, `lng`, `radius_km` - GPS coordinates and radius
- `north_lat`, `south_lat`, `east_lng`, `west_lng` - Bounding box

#### Property Parameters
- `property_types` - Array of property types
- `min_bedrooms`, `max_bedrooms` - Bedroom range
- `min_area`, `max_area` - Area range in m²
- `has_pool`, `has_garden`, `has_elevator` - Boolean features

#### Financial Parameters
- `min_sales_price`, `max_sales_price` - Price range
- `currency` - Currency code (USD, EUR, etc.)

## Performance & Optimization

### Database Optimization

#### Indexing Strategy
```sql
-- Composite indexes for common query patterns
CREATE INDEX idx_properties_type_status_bedrooms ON properties (property_type, property_status, bedrooms);
CREATE INDEX idx_properties_price_area ON properties ((price->>'amount')::numeric, total_area);

-- Partial indexes for active listings
CREATE INDEX idx_active_sales_listings ON sales_listings (property_id, price) 
WHERE status = 'active';

-- GIN indexes for JSONB fields
CREATE INDEX idx_properties_features_gin ON properties USING GIN (features);
CREATE INDEX idx_listings_marketing_gin ON sales_listings USING GIN (marketing_channels);

-- Full-text search indexes
CREATE INDEX idx_properties_fts ON properties USING GIN (
    to_tsvector('english', title || ' ' || description)
);
```

#### Query Optimization
```go
// Use EXPLAIN ANALYZE to optimize queries
func (r *PostgreSQLSearchRepository) optimizeQuery(db *gorm.DB) *gorm.DB {
    // Prefer indexed columns in WHERE clauses
    // Use covering indexes when possible
    // Limit subquery complexity
    return db.Select("id, title, property_type, price, bedrooms, bathrooms, total_area").
             Limit(100) // Always limit results
}
```

### Caching Strategy

#### Multi-Level Caching
```go
type CacheStrategy struct {
    L1Cache time.Duration // Application-level cache (5 minutes)
    L2Cache time.Duration // Redis cache (1 hour)
    L3Cache time.Duration // CDN cache for static results (24 hours)
}

func (s *SearchService) getCacheStrategy(query domain.SearchQuery) CacheStrategy {
    if query.isLocationBased() {
        return CacheStrategy{
            L1Cache: 10 * time.Minute,
            L2Cache: 4 * time.Hour,
            L3Cache: 24 * time.Hour,
        }
    }
    
    return CacheStrategy{
        L1Cache: 5 * time.Minute,
        L2Cache: 1 * time.Hour,
        L3Cache: 6 * time.Hour,
    }
}
```

#### Cache Invalidation
```go
// Invalidate related caches when data changes
func (s *SearchService) InvalidateRelatedCaches(propertyID shared.ID) error {
    patterns := []string{
        fmt.Sprintf("search:*property*%s*", propertyID),
        "search:*location*", // Location-based searches
        "search:*aggregations*", // Searches with aggregations
    }
    
    for _, pattern := range patterns {
        if err := s.cacheRepo.InvalidateSearchCache(ctx, pattern); err != nil {
            s.logger.Error("Cache invalidation failed", 
                shared.Field{Key: "pattern", Value: pattern})
        }
    }
    
    return nil
}
```

### Performance Monitoring

#### Query Performance Metrics
```go
type QueryMetrics struct {
    ExecutionTime    time.Duration
    CacheHitRate     float64
    ResultCount      int64
    IndexUsage       map[string]bool
    SlowQueryThreshold time.Duration
}

func (r *PostgreSQLSearchRepository) recordMetrics(query domain.SearchQuery, metrics QueryMetrics) {
    if metrics.ExecutionTime > metrics.SlowQueryThreshold {
        r.logger.Warn("Slow query detected",
            shared.Field{Key: "execution_time", Value: metrics.ExecutionTime},
            shared.Field{Key: "query_type", Value: query.SearchTypes},
            shared.Field{Key: "result_count", Value: metrics.ResultCount})
    }
}
```

## Security Considerations

### Input Validation

#### SQL Injection Prevention
```go
func (r *PostgreSQLSearchRepository) validateInput(query domain.SearchQuery) error {
    // Validate all user inputs
    if len(query.Query) > 1000 {
        return fmt.Errorf("search query too long")
    }
    
    // Sanitize special characters
    sanitized := strings.ReplaceAll(query.Query, "'", "''")
    query.Query = sanitized
    
    // Validate numeric ranges
    if query.Property != nil {
        if query.Property.MinBedrooms != nil && *query.Property.MinBedrooms < 0 {
            return fmt.Errorf("invalid bedroom count")
        }
    }
    
    return nil
}
```

#### Rate Limiting
```go
func (h *SearchHandler) applyRateLimit(c *gin.Context) error {
    clientIP := c.ClientIP()
    key := fmt.Sprintf("search_rate_limit:%s", clientIP)
    
    count, err := h.cache.Increment(key, 1, time.Minute)
    if err != nil {
        return err
    }
    
    if count > 100 { // 100 searches per minute
        return fmt.Errorf("rate limit exceeded")
    }
    
    return nil
}
```

### Data Privacy

#### Tenant Isolation
```go
func (r *PostgreSQLSearchRepository) ensureTenantIsolation(db *gorm.DB, tenantID shared.ID) *gorm.DB {
    // Always include tenant_id in queries
    return db.Where("tenant_id = ?", tenantID)
}
```

#### Sensitive Data Filtering
```go
func (s *SearchService) filterSensitiveData(results []domain.PropertyResult, userRole string) []domain.PropertyResult {
    for i := range results {
        if userRole != "admin" {
            // Hide sensitive information for non-admin users
            results[i].ContactInfo = domain.ContactInfo{}
            results[i].InternalNotes = ""
        }
    }
    return results
}
```

## Monitoring & Analytics

### Search Analytics

#### Query Analytics
```go
type SearchAnalytics struct {
    TotalSearches      int64
    UniqueUsers        int64
    AverageResults     float64
    TopSearchTerms     []TermAnalytics
    TopFilters         []FilterAnalytics
    ConversionRate     float64 // % searches leading to property views
    PopularLocations   []LocationAnalytics
    PriceRangeDistribution map[string]int64
}
```

#### Performance Analytics
```go
type PerformanceMetrics struct {
    AverageResponseTime time.Duration
    CacheHitRate       float64
    SlowQueryCount     int64
    ErrorRate          float64
    ThroughputQPS      float64
}
```

### Logging Strategy

#### Structured Logging
```go
func (s *SearchService) logSearchQuery(ctx context.Context, tenantID shared.ID, query domain.SearchQuery, result *domain.SearchResult) {
    s.logger.Info("Search executed",
        shared.Field{Key: "tenant_id", Value: tenantID},
        shared.Field{Key: "search_types", Value: query.SearchTypes},
        shared.Field{Key: "has_location", Value: query.Location != nil},
        shared.Field{Key: "has_filters", Value: query.Property != nil},
        shared.Field{Key: "result_count", Value: result.TotalResults},
        shared.Field{Key: "execution_time", Value: result.ExecutionTime},
        shared.Field{Key: "cache_used", Value: query.Options.UseCache})
}
```

#### Error Tracking
```go
func (r *PostgreSQLSearchRepository) handleError(err error, query domain.SearchQuery) error {
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return domain.ErrSearchNoResults
    }
    
    if strings.Contains(err.Error(), "timeout") {
        return domain.ErrSearchTimeout
    }
    
    // Log unexpected errors for investigation
    r.logger.Error("Unexpected search error",
        shared.Field{Key: "error", Value: err.Error()},
        shared.Field{Key: "query_types", Value: query.SearchTypes})
    
    return domain.ErrSearchFailed
}
```

## Deployment & Scaling

### Database Scaling

#### Read Replicas
```go
type DatabaseConfig struct {
    Primary   *gorm.DB // Write operations
    ReadOnly  *gorm.DB // Read operations (searches)
    Analytics *gorm.DB // Analytics queries
}

func (r *PostgreSQLSearchRepository) selectDatabase(operation string) *gorm.DB {
    switch operation {
    case "search":
        return r.config.ReadOnly
    case "analytics":
        return r.config.Analytics
    default:
        return r.config.Primary
    }
}
```

#### Partitioning Strategy
```sql
-- Partition properties by region for better performance
CREATE TABLE properties_north_america PARTITION OF properties
FOR VALUES IN ('US', 'CA', 'MX');

CREATE TABLE properties_europe PARTITION OF properties
FOR VALUES IN ('UK', 'DE', 'FR', 'ES', 'IT');

-- Time-based partitioning for search logs
CREATE TABLE search_logs_2024_01 PARTITION OF search_logs
FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');
```

### Application Scaling

#### Horizontal Scaling
```yaml
# Kubernetes deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: search-service
spec:
  replicas: 5
  selector:
    matchLabels:
      app: search-service
  template:
    spec:
      containers:
      - name: search-service
        image: maagi/search-service:latest
        env:
        - name: DB_READ_REPLICAS
          value: "3"
        - name: CACHE_CLUSTER_ENDPOINTS
          value: "redis-cluster:6379"
        resources:
          requests:
            memory: "512Mi"
            cpu: "250m"
          limits:
            memory: "1Gi"
            cpu: "500m"
```

#### Load Balancing
```go
type LoadBalancer struct {
    ReadReplicas []string
    Current      int
    mutex        sync.RWMutex
}

func (lb *LoadBalancer) GetNextReplica() string {
    lb.mutex.Lock()
    defer lb.mutex.Unlock()
    
    replica := lb.ReadReplicas[lb.Current]
    lb.Current = (lb.Current + 1) % len(lb.ReadReplicas)
    
    return replica
}
```

### Cache Scaling

#### Redis Cluster Configuration
```go
type RedisClusterConfig struct {
    Nodes []string
    PoolSize int
    ReadTimeout time.Duration
    WriteTimeout time.Duration
}

func NewRedisCluster(config RedisClusterConfig) *redis.ClusterClient {
    return redis.NewClusterClient(&redis.ClusterOptions{
        Addrs:        config.Nodes,
        PoolSize:     config.PoolSize,
        ReadTimeout:  config.ReadTimeout,
        WriteTimeout: config.WriteTimeout,
    })
}
```

## Future Enhancements

### Planned Features

#### 1. Machine Learning Integration
- **Relevance Scoring**: ML-based relevance ranking
- **Personalization**: User behavior-based search customization
- **Recommendation Engine**: Similar properties and smart suggestions

#### 2. Advanced Analytics
- **Search Intent Detection**: Natural language processing for query understanding
- **Trend Analysis**: Market trend analysis based on search patterns
- **Predictive Analytics**: Property price predictions and market insights

#### 3. Real-Time Features
- **Live Search**: WebSocket-based real-time search updates
- **Instant Suggestions**: Real-time auto-complete with typing
- **Live Filters**: Dynamic filter updates based on available properties

#### 4. External Integrations
- **Map Services**: Integration with Google Maps, Mapbox
- **Third-Party Data**: MLS integration, market data providers
- **Social Media**: Property sharing and social search

#### 5. Performance Enhancements
- **Elasticsearch Integration**: Advanced full-text search capabilities
- **GraphQL API**: Flexible query interface for frontend applications
- **CDN Integration**: Global search result caching

### Migration Path

#### Phase 1: Core Optimization (Q1 2024)
- Database query optimization
- Enhanced caching strategies
- Performance monitoring implementation

#### Phase 2: ML Integration (Q2 2024)
- Basic relevance scoring
- User behavior tracking
- Simple recommendation engine

#### Phase 3: Advanced Features (Q3 2024)
- Real-time search capabilities
- Advanced analytics dashboard
- External API integrations

#### Phase 4: Scale & Optimize (Q4 2024)
- Global deployment
- Advanced ML features
- Enterprise-grade performance

---

## Conclusion

The MAAGI Advanced Search & Filtering system provides a robust, scalable foundation for real estate search capabilities. Built with modern architecture principles and leveraging PostgreSQL's advanced features, the system can handle complex queries efficiently while maintaining high performance through strategic caching and optimization.

The modular design allows for easy extension and enhancement, while the comprehensive API provides flexibility for various client applications. With proper monitoring and analytics in place, the system can evolve based on user behavior and performance metrics.

---

**Document Version**: 1.0  
**Last Updated**: December 2024  
**Authors**: MAAGI Development Team  
**Review Status**: Architecture Review Pending