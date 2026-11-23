# MAAGI Search Implementation Guide

## Overview

This guide documents the comprehensive search capabilities implemented in the MAAGI Real Estate Management System. The search system provides production-grade search functionality for **Properties**, **Property Owners**, and **Renters/Tenants** without using external search engines like Elasticsearch.

## Architecture

The search implementation follows Domain-Driven Design (DDD) principles with the following layers:

```
├── Domain Layer
│   ├── SearchQuery (Advanced filtering)
│   ├── SearchResult (Comprehensive results)
│   ├── SearchRepository (Interface)
│   └── SearchService (Interface)
├── Application Layer
│   └── SearchService (Business logic)
├── Infrastructure Layer
│   └── PostgreSQLSearchRepository (Database implementation)
└── Presentation Layer
    ├── SearchHandler (HTTP handlers)
    └── SearchRoutes (API endpoints)
```

## Key Features

### 🏡 Property Search
- **Location-based search**: City, region, neighborhood, GPS coordinates, bounding box
- **Physical characteristics**: Bedrooms, bathrooms, area, floors, parking
- **Property features**: Garden, pool, balcony, elevator, security, AC, pet-friendly
- **Financial filters**: Price ranges, rent ranges, currency
- **Property types**: House, apartment, condo, commercial, land, warehouse, etc.
- **Status filtering**: Available, rented, sold, under repair, withdrawn

### 👤 Property Owner Search
- **Personal information**: Name, email, phone, company details
- **Portfolio metrics**: Number of properties, active listings, rented properties
- **Financial data**: Portfolio value, monthly rental income
- **Geographic distribution**: Cities and regions where they own properties
- **Property types**: Types of properties in their portfolio
- **Activity tracking**: Registration date, last activity

### 🏠 Renter/Tenant Search
- **Personal information**: Name, email, phone, demographics
- **Lease information**: Active lease status, lease history, payment status
- **Financial criteria**: Income, credit score, payment history
- **Preferences**: Location preferences, property types, pet ownership
- **Application status**: Pending, approved, rejected applications
- **Vetting status**: Background checks, employment verification

## API Endpoints

### Base URL
```
/api/v1/search
```

### 1. Comprehensive Search
**POST** `/search`

Search across all entity types with advanced filtering.

```json
{
  "query": "luxury apartment",
  "search_types": ["property", "owner", "renter"],
  "limit": 20,
  "offset": 0,
  "sort_by": "relevance_score",
  "sort_order": "desc",
  "use_cache": true,
  "full_text_search": true
}
```

**Response:**
```json
{
  "status": "success",
  "message": "Search completed successfully",
  "data": {
    "properties": [...],
    "owners": [...],
    "renters": [...],
    "total_results": 150,
    "execution_time": "45ms"
  }
}
```

### 2. Property Search
**POST** `/search/properties`

Dedicated property search with comprehensive filtering.

```json
{
  "query": "apartment near downtown",
  "city": "Dakar",
  "region": "Dakar Region",
  "property_types": ["apartment", "condo"],
  "min_bedrooms": 2,
  "max_bedrooms": 4,
  "min_area": 60,
  "max_area": 120,
  "has_balcony": true,
  "has_security": true,
  "min_monthly_rent": 200000,
  "max_monthly_rent": 500000,
  "currency": "XOF"
}
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "properties": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "title": "Modern 3BR Apartment in Plateau",
        "property_type": "apartment",
        "city": "Dakar",
        "bedrooms": 3,
        "bathrooms": 2,
        "total_area": 85.5,
        "monthly_rent": {
          "amount": 350000,
          "currency": "XOF"
        },
        "gps": {
          "latitude": 14.6928,
          "longitude": -17.4467
        },
        "relevance_score": 0.95
      }
    ],
    "total_results": 25
  }
}
```

### 3. Property Owner Search
**POST** `/search/owners`

Search for property owners with portfolio analytics.

```json
{
  "owner_first_name": "Amadou",
  "owner_email": "amadou@example.com",
  "owner_status": ["active"],
  "min_properties_owned": 5,
  "has_active_listings": true,
  "property_types": ["apartment", "house"]
}
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "owners": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440001",
        "full_name": "Amadou Diallo",
        "email": "amadou.diallo@example.com",
        "owner_type": "individual",
        "properties_count": 8,
        "active_listings": 3,
        "rented_properties": 5,
        "total_portfolio_value": {
          "amount": 15000000,
          "currency": "XOF"
        },
        "monthly_rental_income": {
          "amount": 1200000,
          "currency": "XOF"
        },
        "property_cities": ["Dakar", "Thiès"],
        "property_types": ["apartment", "house", "commercial"]
      }
    ],
    "total_results": 12
  }
}
```

### 4. Renter/Tenant Search
**POST** `/search/renters`

Search for renters and tenants with lease information.

```json
{
  "renter_status": ["active", "prospective"],
  "has_active_lease": true,
  "min_credit_score": 600,
  "min_renter_income": 500000,
  "renter_has_children": false,
  "application_status": ["approved"],
  "vetting_status": ["completed"]
}
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "renters": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440002",
        "full_name": "Fatou Seck",
        "email": "fatou.seck@example.com",
        "renter_status": "active",
        "has_active_lease": true,
        "current_rent": {
          "amount": 400000,
          "currency": "XOF"
        },
        "credit_score": 750,
        "monthly_income": {
          "amount": 800000,
          "currency": "XOF"
        },
        "lease_start_date": "2024-01-15",
        "lease_end_date": "2024-12-15",
        "payment_status": "current",
        "total_leases": 3
      }
    ],
    "total_results": 45
  }
}
```

### 5. Location-Based Search
**POST** `/search/location`

GPS and geographic boundary search.

```json
{
  "lat": 14.6928,
  "lng": -17.4467,
  "radius_km": 5,
  "property_types": ["apartment"],
  "min_bedrooms": 2
}
```

### 6. Advanced Search
**POST** `/search/advanced`

Full-featured search with fuzzy matching and aggregations.

```json
{
  "query": "luxury properties",
  "full_text_search": true,
  "fuzzy_matching": true,
  "include_aggregations": true,
  "use_cache": true
}
```

## Database Schema Integration

The search implementation integrates with the following database schemas:

### Properties Schema
```sql
-- Properties table with spatial indexing
CREATE INDEX idx_properties_location ON properties USING GIST (
  ST_Point(longitude, latitude)
);

-- Full-text search index
CREATE INDEX idx_properties_search ON properties USING GIN (
  to_tsvector('english', title || ' ' || description)
);
```

### Users/Owners Schema
```sql
-- User search indexes
CREATE INDEX idx_users_name ON users (first_name, last_name);
CREATE INDEX idx_users_email ON users USING GIN (email gin_trgm_ops);
CREATE INDEX idx_users_type_status ON users (user_type, status);
```

### Renter Profiles Schema
```sql
-- Renter-specific indexes
CREATE INDEX idx_renter_profiles_income ON renter_profiles (
  (monthly_income->>'amount')::numeric
);
CREATE INDEX idx_renter_profiles_credit ON renter_profiles (credit_score);
```

## Search Performance Optimizations

### 1. Database Indexes
- **Spatial indexes** for geospatial queries
- **Full-text indexes** for text search
- **Composite indexes** for common filter combinations
- **Partial indexes** for frequently filtered statuses

### 2. Query Optimization
- **Efficient JOIN strategies** for related entity queries
- **Aggregation queries** for portfolio metrics
- **Pagination** with proper LIMIT/OFFSET handling
- **Query caching** for repeated searches

### 3. Result Caching
- **Redis-based caching** for search results
- **Configurable TTL** for different search types
- **Cache invalidation** on data updates
- **Cache warming** for popular queries

## Usage Examples

### Example 1: Find Properties for Investment
```bash
curl -X POST "http://localhost:8080/api/v1/search/properties" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "city": "Dakar",
    "property_types": ["apartment", "commercial"],
    "min_area": 100,
    "property_status": ["available"],
    "max_sales_price": 50000000,
    "currency": "XOF",
    "sort_by": "price",
    "sort_order": "asc"
  }'
```

### Example 2: Find High-Value Property Owners
```bash
curl -X POST "http://localhost:8080/api/v1/search/owners" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "min_properties_owned": 10,
    "has_active_listings": true,
    "property_cities": ["Dakar", "Thiès"],
    "sort_by": "portfolio_value",
    "sort_order": "desc"
  }'
```

### Example 3: Find Qualified Rental Applicants
```bash
curl -X POST "http://localhost:8080/api/v1/search/renters" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "renter_status": ["prospective"],
    "min_credit_score": 650,
    "min_renter_income": 600000,
    "has_evictions": false,
    "vetting_status": ["completed"],
    "background_check_passed": true
  }'
```

## Advanced Features

### 1. Full-Text Search
Uses PostgreSQL's built-in full-text search capabilities:
- **Text preprocessing** with stemming and stop words
- **Relevance scoring** based on term frequency
- **Multi-language support** (English, French)
- **Fuzzy matching** for typo tolerance

### 2. Geospatial Search
Leverages PostGIS for spatial queries:
- **Point-in-radius** search using ST_DWithin
- **Bounding box** queries with ST_Within
- **Distance calculations** with proper projections
- **Spatial indexing** for performance

### 3. Aggregations and Analytics
Provides search insights:
- **Result counts** by category
- **Price statistics** (min, max, average, median)
- **Geographic distribution** of results
- **Popular filters** and search terms

### 4. Search Suggestions
Auto-complete functionality:
- **Location suggestions** based on property data
- **Property type suggestions** with result counts
- **Feature suggestions** for advanced filtering
- **Recent searches** for user convenience

## Error Handling

The search API includes comprehensive error handling:

### 400 Bad Request
```json
{
  "status": "error",
  "message": "Invalid request format",
  "details": {
    "field": "min_bedrooms",
    "issue": "must be a positive integer"
  }
}
```

### 500 Internal Server Error
```json
{
  "status": "error",
  "message": "Search failed",
  "details": {
    "error_code": "SEARCH_TIMEOUT",
    "retry_after": 1000
  }
}
```

## Security Considerations

### 1. Authentication & Authorization
- **JWT token validation** for all search endpoints
- **Tenant isolation** ensuring users only see their data
- **Role-based access** for different search capabilities

### 2. Rate Limiting
- **Request throttling** to prevent abuse
- **Complex query limits** for resource-intensive searches
- **Cache hit rewards** for repeated queries

### 3. Data Privacy
- **PII filtering** in search results
- **Audit logging** for search activities
- **Anonymized analytics** for insights

## Monitoring and Metrics

### Performance Metrics
- **Search latency** (p50, p95, p99)
- **Cache hit rates** by search type
- **Database query performance**
- **Memory usage** during search operations

### Business Metrics
- **Search volume** by entity type
- **Popular search terms** and filters
- **Conversion rates** (search to action)
- **User engagement** with search features

## Maintenance and Operations

### Database Maintenance
```sql
-- Refresh search statistics
ANALYZE properties, users, renter_profiles;

-- Rebuild text search indexes
REINDEX INDEX idx_properties_search;

-- Update spatial statistics
SELECT UpdateGeometrySRID('properties', 'geom', 4326);
```

### Cache Management
```bash
# Warm up popular searches
curl -X POST "http://localhost:8080/api/v1/search/cache/warmup"

# Clear search cache
curl -X DELETE "http://localhost:8080/api/v1/search/cache"
```

## Future Enhancements

### Planned Features
1. **Machine Learning-based relevance** scoring
2. **Personalized search** recommendations
3. **Voice search** integration
4. **Image-based property** search
5. **Predictive search** suggestions
6. **Advanced analytics** dashboard

### Scalability Improvements
1. **Read replicas** for search queries
2. **Search result pagination** optimization
3. **Async search** for complex queries
4. **Distributed caching** strategy

## Conclusion

The MAAGI search implementation provides a robust, scalable, and feature-rich search experience for real estate management. It leverages PostgreSQL's advanced features while maintaining clean architecture principles and production-grade performance characteristics.

For additional support or feature requests, please refer to the main project documentation or contact the development team.