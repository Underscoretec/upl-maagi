# Working API Endpoints Documentation

**Generated:** $(date '+%Y-%m-%d %H:%M:%S')
**Base URL:** http://localhost:8080

This document lists all **tested and verified** API endpoints that are currently working in the MAAGI system.

> **Note:** Endpoints marked as requiring authentication have been tested and return proper error messages indicating they require a valid JWT token.

---

## Table of Contents

1. [Health & Status Endpoints](#health--status-endpoints)
2. [Authentication Endpoints](#authentication-endpoints)
3. [Property Management](#property-management)
4. [Owner Management](#owner-management)
5. [Financial Management](#financial-management)
6. [Rental Management](#rental-management)
7. [User Management](#user-management)
8. [Tenant Management](#tenant-management)
9. [Notifications](#notifications)
10. [Realtime & WebSocket](#realtime--websocket)
11. [Health Monitoring](#health-monitoring)
12. [Import & Bulk Operations](#import--bulk-operations)
13. [Search](#search)
14. [Files](#files)
15. [Maintenance](#maintenance)
16. [Reporting](#reporting)
17. [Tax](#tax)

---

## Health & Status Endpoints


### Health Check

**Endpoint:** `GET /health`

**Status Code:** 200

**Response:**
```json
{
  "service": "MAGGI Real Estate API",
  "status": "healthy",
  "version": "1.0.0"
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/health' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---


### Database Health Check

**Endpoint:** `GET /health/db`

**Status Code:** 200

**Response:**
```json
{
  "database": "connected",
  "status": "healthy"
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/health/db' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---


### Test Route

**Endpoint:** `GET /test`

**Status Code:** 200

**Response:**
```json
<!DOCTYPE html>
<html>
<head><title>MAAGI API Test</title></head>
<body>
<h1>MAAGI API is running!</h1>
<p>Auth API: <a href="/api/v1/auth/health">/api/v1/auth/health</a></p>
<p>Property API: <a href="/api/v1/properties">/api/v1/properties</a></p>
<p>Owner API: <a href="/api/v1/owners">/api/v1/owners</a></p>
<p>Financial API: <a href="/api/v1/financial/payments">/api/v1/financial/payments</a></p>
<p>Rental API: <a href="/api/v1/rental/leases">/api/v1/rental/leases</a></p>
</body>
</html>
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/test' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---


### Financial Module Health

**Endpoint:** `GET /api/v1/financial/health`

**Status Code:** 200

**Response:**
```json
{
  "data": {
    "module": "financial",
    "status": "healthy",
    "version": "1.0.0"
  },
  "message": "Financial module is healthy",
  "success": true
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/financial/health' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---


### Rental Module Health

**Endpoint:** `GET /api/v1/rental/health`

**Status Code:** 200

**Response:**
```json
{
  "success": true,
  "message": "Rental module is healthy",
  "data": {
    "service": "rental",
    "status": "healthy",
    "version": "1.0.0"
  }
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/rental/health' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---


### Prometheus Metrics

**Endpoint:** `GET /metrics`

**Status Code:** 200

**Response:**
```json
# HELP grpc_active_connections Number of active gRPC connections
# TYPE grpc_active_connections gauge
grpc_active_connections 0
# HELP grpc_migration_progress Progress of gRPC migration (0-100)
# TYPE grpc_migration_progress gauge
grpc_migration_progress 100
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/metrics' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---

## Authentication Endpoints


### Refresh Token

**Endpoint:** `POST /api/v1/auth/refresh`

**Request Payload:**
```json
{
  "refresh_token": "test"
}
```

**Status Code:** 401

**Response:**
```json
{
  "error": "Unauthorized",
  "message": "Invalid refresh token",
  "details": "invalid token"
}
```

**cURL Command:**
```bash
curl -X POST 'http://localhost:8080/api/v1/auth/refresh' -H 'Authorization: Bearer YOUR_TOKEN' -H 'Content-Type: application/json' -d '{"refresh_token":"test"}'
```

> **⚠️ Requires Authentication** - Endpoint is working but needs a valid JWT token

---


### Verify Magic Link

**Endpoint:** `POST /api/v1/auth/magic-link/verify`

**Request Payload:**
```json
{
  "token": "test"
}
```

**Status Code:** 401

**Response:**
```json
{
  "error": "Unauthorized",
  "message": "Invalid or expired magic link",
  "details": "invalid or expired magic link"
}
```

**cURL Command:**
```bash
curl -X POST 'http://localhost:8080/api/v1/auth/magic-link/verify' -H 'Authorization: Bearer YOUR_TOKEN' -H 'Content-Type: application/json' -d '{"token":"test"}'
```

> **⚠️ Requires Authentication** - Endpoint is working but needs a valid JWT token

---

## Property Management


### List Properties

**Endpoint:** `GET /api/v1/properties`

**Status Code:** 200

**Response:**
```json
{
  "success": true,
  "message": "Properties retrieved successfully",
  "data": {
    "properties": [
      {
        "id": "c0776421-4a35-4dd5-bef1-89ba63422248",
        "created_at": "2025-11-02T20:13:02.258321Z",
        "updated_at": "2025-11-02T20:13:02.258321Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 1,
        "title": "Test New Property",
        "description": "",
        "property_type": "house",
        "property_status": "available",
        "address": {
          "street": "Perferendis necessit",
          "city": "Id est quae culpa ",
          "district": "Ut harum vitae adipi",
          "country": "Et quidem molestias "
        },
        "neighborhood": "In in vitae magnam e",
        "city": "Id est quae culpa ",
        "region": "Maiores reiciendis m",
        "country": "Et quidem molestias ",
        "gps": {
          "latitude": 41,
          "longitude": 81
        },
        "characteristics": {
          "total_area": 4,
          "living_area": 23,
          "land_area": 0,
          "bedrooms": 1,
          "bathrooms": 1,
          "floors": 19,
          "parking_spaces": 73,
          "condition": "good",
          "furnishing": "fully_furnished",
          "features": {
            "has_garden": true,
            "has_pool": false,
            "has_balcony": true,
            "has_terrace": true,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": false,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": []
          },
          "utilities": {
            "electricity": false,
            "water": false,
            "gas": false,
            "internet": false,
            "cable_tv": false,
            "waste_collection": false
          }
        },
        "property_code": "FP5YU-589FL-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440302",
        "purchase_price": {
          "amount": 2000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 2000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "9e156d2b-363d-426c-8854-722889eeed9e",
        "created_at": "2025-11-02T19:42:04.296028Z",
        "updated_at": "2025-11-02T19:42:04.296028Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 1,
        "title": "Laboriosam qui ut s",
        "description": "Tempor aut quia aute",
        "property_type": "land",
        "property_status": "available",
        "address": {
          "street": "Illum dignissimos c",
          "city": "Illo eos sequi dolo",
          "district": "Eum voluptatem mini",
          "country": "Rem tempore sapient"
        },
        "neighborhood": "Voluptas iste iure l",
        "city": "Illo eos sequi dolo",
        "region": "Est voluptas ration",
        "country": "Rem tempore sapient",
        "gps": {
          "latitude": 42,
          "longitude": 58
        },
        "characteristics": {
          "total_area": 4,
          "living_area": 60,
          "land_area": 0,
          "bedrooms": 4,
          "bathrooms": 7,
          "floors": 59,
          "parking_spaces": 93,
          "condition": "good",
          "furnishing": "semi_furnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": true,
            "has_security": true,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": true,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": []
          },
          "utilities": {
            "electricity": false,
            "water": false,
            "gas": false,
            "internet": false,
            "cable_tv": false,
            "waste_collection": false
          }
        },
        "property_code": "FP5YU-EZ2ZY-6",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440302",
        "purchase_price": {
          "amount": 76,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 76,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440405",
        "created_at": "2025-10-08T19:25:15.439969Z",
        "updated_at": "2025-10-25T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Bureau Commercial Centre-Ville",
        "description": "Espace de bureau moderne au centre-ville de Dakar, parfait pour entreprises et cabinets professionnels. Climatisé avec parking.",
        "property_type": "office",
        "property_status": "available",
        "address": {
          "street": "Avenue Lamine Gueye",
          "city": "Dakar",
          "district": "Centre-Ville",
          "country": "Senegal"
        },
        "neighborhood": "Centre-Ville",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.6937,
          "longitude": -17.4441
        },
        "characteristics": {
          "total_area": 150,
          "living_area": 150,
          "land_area": 0,
          "bedrooms": 0,
          "bathrooms": 2,
          "floors": 1,
          "parking_spaces": 5,
          "year_built": 2019,
          "condition": "excellent",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": true,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST08-DEMO8-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440302",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 8500000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 9350000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440404",
        "created_at": "2025-10-03T19:25:15.439969Z",
        "updated_at": "2025-10-18T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Terrain à Bâtir - Saly",
        "description": "Beau terrain à bâtir dans la station balnéaire de Saly. Proche de la plage et des commodités. Idéal pour projet résidentiel ou hôtelier.",
        "property_type": "land",
        "property_status": "available",
        "address": {
          "street": "Route de Saly",
          "city": "Mbour",
          "district": "Saly Station",
          "country": "Senegal"
        },
        "neighborhood": "Saly Station",
        "city": "Mbour",
        "region": "Thiès",
        "country": "Senegal",
        "gps": {
          "latitude": 14.2833,
          "longitude": -17.1167
        },
        "characteristics": {
          "total_area": 1200,
          "living_area": 0,
          "land_area": 1200,
          "bedrooms": 0,
          "bathrooms": 0,
          "floors": 0,
          "parking_spaces": 0,
          "condition": "excellent",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": false,
            "has_air_conditioning": false,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": false,
            "water": false,
            "gas": false,
            "internet": false,
            "cable_tv": false,
            "waste_collection": false
          }
        },
        "property_code": "TST07-DEMO7-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440303",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 3600000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 3960000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440407",
        "created_at": "2025-09-28T19:25:15.439969Z",
        "updated_at": "2025-10-15T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Entrepôt Industriel Thiaroye",
        "description": "Grand entrepôt industriel avec quai de chargement, idéal pour stockage et distribution. Sécurisé 24h/24.",
        "property_type": "warehouse",
        "property_status": "available",
        "address": {
          "street": "Zone Industrielle",
          "city": "Pikine",
          "district": "Thiaroye",
          "country": "Senegal"
        },
        "neighborhood": "Thiaroye",
        "city": "Pikine",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.7644,
          "longitude": -17.3894
        },
        "characteristics": {
          "total_area": 800,
          "living_area": 750,
          "land_area": 1000,
          "bedrooms": 0,
          "bathrooms": 2,
          "floors": 1,
          "parking_spaces": 10,
          "year_built": 2016,
          "condition": "good",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": false,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": false,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST06-DEMO6-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440303",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 12000000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 13200000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440406",
        "created_at": "2025-09-23T19:25:15.439969Z",
        "updated_at": "2025-10-21T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Boutique Commerciale Sandaga",
        "description": "Boutique bien située au marché Sandaga, idéale pour commerce de détail. Grande vitrine, espace de stockage inclus.",
        "property_type": "retail",
        "property_status": "available",
        "address": {
          "street": "Marché Sandaga",
          "city": "Dakar",
          "district": "Medina",
          "country": "Senegal"
        },
        "neighborhood": "Medina",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.676,
          "longitude": -17.4556
        },
        "characteristics": {
          "total_area": 80,
          "living_area": 60,
          "land_area": 0,
          "bedrooms": 0,
          "bathrooms": 1,
          "floors": 1,
          "parking_spaces": 0,
          "year_built": 2012,
          "condition": "good",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": false,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": false,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST05-DEMO5-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440304",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 3200000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 3520000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440403",
        "created_at": "2025-09-18T19:25:15.439969Z",
        "updated_at": "2025-10-23T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Studio Meublé à Mermoz",
        "description": "Studio moderne entièrement meublé, parfait pour jeune professionnel ou étudiant. Proche des transports en commun.",
        "property_type": "apartment",
        "property_status": "available",
        "address": {
          "street": "Rue Mermoz",
          "city": "Dakar",
          "district": "Mermoz",
          "country": "Senegal"
        },
        "neighborhood": "Mermoz",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.7167,
          "longitude": -17.4833
        },
        "characteristics": {
          "total_area": 35,
          "living_area": 30,
          "land_area": 0,
          "bedrooms": 1,
          "bathrooms": 1,
          "floors": 1,
          "parking_spaces": 0,
          "year_built": 2018,
          "condition": "good",
          "furnishing": "fully_furnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": true,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": false,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": true,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST04-DEMO4-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440302",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 1800000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 1980000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440400",
        "created_at": "2025-09-03T19:25:15.439969Z",
        "updated_at": "2025-10-28T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Villa Moderne à Almadies",
        "description": "Magnifique villa moderne avec vue sur mer, située dans le quartier résidentiel des Almadies. Comprend un jardin paysager, une piscine et un garage pour deux voitures.",
        "property_type": "house",
        "property_status": "available",
        "address": {
          "street": "Rue de la Corniche Ouest",
          "city": "Dakar",
          "district": "Almadies",
          "country": "Senegal"
        },
        "neighborhood": "Almadies",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.7392,
          "longitude": -17.4856
        },
        "characteristics": {
          "total_area": 350,
          "living_area": 280,
          "land_area": 800,
          "bedrooms": 4,
          "bathrooms": 3,
          "floors": 2,
          "parking_spaces": 2,
          "year_built": 2020,
          "condition": "excellent",
          "furnishing": "semi_furnished",
          "features": {
            "has_garden": true,
            "has_pool": true,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": true,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": true,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST03-DEMO3-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440302",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 18000000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 19800000000,
          "currency": "XOF"
        },
        "documents": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440800",
            "created_at": "2025-09-08T19:25:15.439969Z",
            "updated_at": "2025-09-08T19:25:15.439969Z",
            "created_by": "00000000-0000-0000-0000-000000000000",
            "updated_by": "00000000-0000-0000-0000-000000000000",
            "tenant_id": "00000000-0000-0000-0000-000000000000",
            "property_id": "550e8400-e29b-41d4-a716-446655440400",
            "document_type": "title_deed",
            "title": "Titre Foncier Villa Almadies",
            "file_name": "",
            "file_size": 512000,
            "mime_type": "application/pdf",
            "file_url": "",
            "uploaded_by": "550e8400-e29b-41d4-a716-446655440302",
            "uploaded_at": "0001-01-01T00:00:00Z",
            "is_verified": false
          },
          {
            "id": "550e8400-e29b-41d4-a716-446655440801",
            "created_at": "2025-09-08T19:25:15.439969Z",
            "updated_at": "2025-09-08T19:25:15.439969Z",
            "created_by": "00000000-0000-0000-0000-000000000000",
            "updated_by": "00000000-0000-0000-0000-000000000000",
            "tenant_id": "00000000-0000-0000-0000-000000000000",
            "property_id": "550e8400-e29b-41d4-a716-446655440400",
            "document_type": "building_permit",
            "title": "Permis de Construire",
            "file_name": "",
            "file_size": 256000,
            "mime_type": "application/pdf",
            "file_url": "",
            "uploaded_by": "550e8400-e29b-41d4-a716-446655440302",
            "uploaded_at": "0001-01-01T00:00:00Z",
            "is_verified": false
          }
        ],
        "images": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440700",
            "created_at": "2025-09-13T19:25:15.439969Z",
            "updated_at": "2025-09-13T19:25:15.439969Z",
            "created_by": "00000000-0000-0000-0000-000000000000",
            "updated_by": "00000000-0000-0000-0000-000000000000",
            "tenant_id": "00000000-0000-0000-0000-000000000000",
            "property_id": "550e8400-e29b-41d4-a716-446655440400",
            "image_type": "",
            "title": "Vue façade villa",
            "description": "Vue de la façade principale de la villa",
            "file_name": "",
            "file_size": 0,
            "image_url": "",
            "thumbnail_url": "/storage/properties/thumbs/villa_almadies_facade_thumb.jpg",
            "width": 0,
            "height": 0,
            "is_primary": true,
            "sort_order": 0,
            "uploaded_by": "550e8400-e29b-41d4-a716-446655440301",
            "uploaded_at": "0001-01-01T00:00:00Z"
          },
          {
            "id": "550e8400-e29b-41d4-a716-446655440701",
            "created_at": "2025-09-13T19:25:15.439969Z",
            "updated_at": "2025-09-13T19:25:15.439969Z",
            "created_by": "00000000-0000-0000-0000-000000000000",
            "updated_by": "00000000-0000-0000-0000-000000000000",
            "tenant_id": "00000000-0000-0000-0000-000000000000",
            "property_id": "550e8400-e29b-41d4-a716-446655440400",
            "image_type": "",
            "title": "Salon principal",
            "description": "Vue du salon avec vue mer",
            "file_name": "",
            "file_size": 0,
            "image_url": "",
            "thumbnail_url": "/storage/properties/thumbs/villa_almadies_salon_thumb.jpg",
            "width": 0,
            "height": 0,
            "is_primary": false,
            "sort_order": 0,
            "uploaded_by": "550e8400-e29b-41d4-a716-446655440301",
            "uploaded_at": "0001-01-01T00:00:00Z"
          }
        ],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440402",
        "created_at": "2025-08-19T19:25:15.439969Z",
        "updated_at": "2025-10-13T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Maison Familiale à Sicap Liberté",
        "description": "Maison familiale dans un quartier calme, idéale pour une famille. Jardin, terrasse, garage couvert.",
        "property_type": "house",
        "property_status": "available",
        "address": {
          "street": "Rue 6 x 27",
          "city": "Dakar",
          "district": "Sicap Liberté",
          "country": "Senegal"
        },
        "neighborhood": "Sicap Liberté",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.7167,
          "longitude": -17.4833
        },
        "characteristics": {
          "total_area": 180,
          "living_area": 150,
          "land_area": 300,
          "bedrooms": 3,
          "bathrooms": 2,
          "floors": 1,
          "parking_spaces": 1,
          "year_built": 2010,
          "condition": "good",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": true,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": false,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": true,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": true,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST02-DEMO2-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440304",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 6500000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 7150000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440401",
        "created_at": "2025-08-04T19:25:15.439969Z",
        "updated_at": "2025-10-03T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Appartement de Standing à Plateau",
        "description": "Bel appartement de 3 pièces au cœur du Plateau, proche des bureaux et commerces. Ascenseur, balcon avec vue sur la ville.",
        "property_type": "apartment",
        "property_status": "rented",
        "address": {
          "street": "Avenue Léopold Sédar Senghor",
          "city": "Dakar",
          "district": "Plateau",
          "country": "Senegal"
        },
        "neighborhood": "Plateau",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.6928,
          "longitude": -17.4467
        },
        "characteristics": {
          "total_area": 120,
          "living_area": 100,
          "land_area": 0,
          "bedrooms": 2,
          "bathrooms": 2,
          "floors": 1,
          "parking_spaces": 0,
          "year_built": 2015,
          "condition": "good",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": true,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": true,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST01-DEMO1-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440303",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 4500000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 4950000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440702",
            "created_at": "2025-08-14T19:25:15.439969Z",
            "updated_at": "2025-08-14T19:25:15.439969Z",
            "created_by": "00000000-0000-0000-0000-000000000000",
            "updated_by": "00000000-0000-0000-0000-000000000000",
            "tenant_id": "00000000-0000-0000-0000-000000000000",
            "property_id": "550e8400-e29b-41d4-a716-446655440401",
            "image_type": "",
            "title": "Vue immeuble",
            "description": "Vue de l'immeuble au Plateau",
            "file_name": "",
            "file_size": 0,
            "image_url": "",
            "thumbnail_url": "/storage/properties/thumbs/appt_plateau_building_thumb.jpg",
            "width": 0,
            "height": 0,
            "is_primary": true,
            "sort_order": 0,
            "uploaded_by": "550e8400-e29b-41d4-a716-446655440301",
            "uploaded_at": "0001-01-01T00:00:00Z"
          }
        ],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      }
    ],
    "total": 10,
    "page": 1,
    "page_size": 10
  }
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/properties' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---


### Get Property Code Formats

**Endpoint:** `GET /api/v1/properties/codes/formats`

**Status Code:** 200

**Response:**
```json
{
  "success": true,
  "message": "Property code formats retrieved",
  "data": {
    "capacity": {
      "v1": {
        "properties_per_tenant": 1048576,
        "tenants": 32768,
        "total_combinations": 34359738368
      },
      "v2": {
        "properties_per_tenant": 33554432,
        "tenants": 33554432,
        "total_combinations": 1073741824000
      }
    },
    "charset": "ABCDEFGHJKLMNPQRSTUVWXYZ23456789",
    "current_version": 2,
    "excluded_chars": [
      "0",
      "O",
      "1",
      "I",
      "L"
    ],
    "formats": {
      "v1": {
        "description": "Legacy format with 3-char tenant prefix and 4-char property suffix",
        "example": "MAG-7K9P",
        "length": 8,
        "pattern": "ABC-1X2Z"
      },
      "v2": {
        "description": "Enhanced format with checksum validation",
        "example": "MAG01-7K9P2-X",
        "features": [
          "checksum",
          "collision_detection",
          "higher_capacity"
        ],
        "length": 13,
        "pattern": "ABC12-XY345-K"
      }
    },
    "supported_versions": [
      1,
      2
    ]
  }
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/properties/codes/formats' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---


### Search Properties

**Endpoint:** `POST /api/v1/properties/search`

**Request Payload:**
```json
{
  "query": "test"
}
```

**Status Code:** 200

**Response:**
```json
{
  "success": true,
  "message": "Properties retrieved successfully",
  "data": {
    "properties": [
      {
        "id": "c0776421-4a35-4dd5-bef1-89ba63422248",
        "created_at": "2025-11-02T20:13:02.258321Z",
        "updated_at": "2025-11-02T20:13:02.258321Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 1,
        "title": "Test New Property",
        "description": "",
        "property_type": "house",
        "property_status": "available",
        "address": {
          "street": "Perferendis necessit",
          "city": "Id est quae culpa ",
          "district": "Ut harum vitae adipi",
          "country": "Et quidem molestias "
        },
        "neighborhood": "In in vitae magnam e",
        "city": "Id est quae culpa ",
        "region": "Maiores reiciendis m",
        "country": "Et quidem molestias ",
        "gps": {
          "latitude": 41,
          "longitude": 81
        },
        "characteristics": {
          "total_area": 4,
          "living_area": 23,
          "land_area": 0,
          "bedrooms": 1,
          "bathrooms": 1,
          "floors": 19,
          "parking_spaces": 73,
          "condition": "good",
          "furnishing": "fully_furnished",
          "features": {
            "has_garden": true,
            "has_pool": false,
            "has_balcony": true,
            "has_terrace": true,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": false,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": []
          },
          "utilities": {
            "electricity": false,
            "water": false,
            "gas": false,
            "internet": false,
            "cable_tv": false,
            "waste_collection": false
          }
        },
        "property_code": "FP5YU-589FL-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440302",
        "purchase_price": {
          "amount": 2000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 2000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "9e156d2b-363d-426c-8854-722889eeed9e",
        "created_at": "2025-11-02T19:42:04.296028Z",
        "updated_at": "2025-11-02T19:42:04.296028Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 1,
        "title": "Laboriosam qui ut s",
        "description": "Tempor aut quia aute",
        "property_type": "land",
        "property_status": "available",
        "address": {
          "street": "Illum dignissimos c",
          "city": "Illo eos sequi dolo",
          "district": "Eum voluptatem mini",
          "country": "Rem tempore sapient"
        },
        "neighborhood": "Voluptas iste iure l",
        "city": "Illo eos sequi dolo",
        "region": "Est voluptas ration",
        "country": "Rem tempore sapient",
        "gps": {
          "latitude": 42,
          "longitude": 58
        },
        "characteristics": {
          "total_area": 4,
          "living_area": 60,
          "land_area": 0,
          "bedrooms": 4,
          "bathrooms": 7,
          "floors": 59,
          "parking_spaces": 93,
          "condition": "good",
          "furnishing": "semi_furnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": true,
            "has_security": true,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": true,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": []
          },
          "utilities": {
            "electricity": false,
            "water": false,
            "gas": false,
            "internet": false,
            "cable_tv": false,
            "waste_collection": false
          }
        },
        "property_code": "FP5YU-EZ2ZY-6",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440302",
        "purchase_price": {
          "amount": 76,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 76,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440405",
        "created_at": "2025-10-08T19:25:15.439969Z",
        "updated_at": "2025-10-25T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Bureau Commercial Centre-Ville",
        "description": "Espace de bureau moderne au centre-ville de Dakar, parfait pour entreprises et cabinets professionnels. Climatisé avec parking.",
        "property_type": "office",
        "property_status": "available",
        "address": {
          "street": "Avenue Lamine Gueye",
          "city": "Dakar",
          "district": "Centre-Ville",
          "country": "Senegal"
        },
        "neighborhood": "Centre-Ville",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.6937,
          "longitude": -17.4441
        },
        "characteristics": {
          "total_area": 150,
          "living_area": 150,
          "land_area": 0,
          "bedrooms": 0,
          "bathrooms": 2,
          "floors": 1,
          "parking_spaces": 5,
          "year_built": 2019,
          "condition": "excellent",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": true,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST08-DEMO8-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440302",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 8500000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 9350000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440404",
        "created_at": "2025-10-03T19:25:15.439969Z",
        "updated_at": "2025-10-18T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Terrain à Bâtir - Saly",
        "description": "Beau terrain à bâtir dans la station balnéaire de Saly. Proche de la plage et des commodités. Idéal pour projet résidentiel ou hôtelier.",
        "property_type": "land",
        "property_status": "available",
        "address": {
          "street": "Route de Saly",
          "city": "Mbour",
          "district": "Saly Station",
          "country": "Senegal"
        },
        "neighborhood": "Saly Station",
        "city": "Mbour",
        "region": "Thiès",
        "country": "Senegal",
        "gps": {
          "latitude": 14.2833,
          "longitude": -17.1167
        },
        "characteristics": {
          "total_area": 1200,
          "living_area": 0,
          "land_area": 1200,
          "bedrooms": 0,
          "bathrooms": 0,
          "floors": 0,
          "parking_spaces": 0,
          "condition": "excellent",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": false,
            "has_air_conditioning": false,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": false,
            "water": false,
            "gas": false,
            "internet": false,
            "cable_tv": false,
            "waste_collection": false
          }
        },
        "property_code": "TST07-DEMO7-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440303",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 3600000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 3960000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440407",
        "created_at": "2025-09-28T19:25:15.439969Z",
        "updated_at": "2025-10-15T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Entrepôt Industriel Thiaroye",
        "description": "Grand entrepôt industriel avec quai de chargement, idéal pour stockage et distribution. Sécurisé 24h/24.",
        "property_type": "warehouse",
        "property_status": "available",
        "address": {
          "street": "Zone Industrielle",
          "city": "Pikine",
          "district": "Thiaroye",
          "country": "Senegal"
        },
        "neighborhood": "Thiaroye",
        "city": "Pikine",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.7644,
          "longitude": -17.3894
        },
        "characteristics": {
          "total_area": 800,
          "living_area": 750,
          "land_area": 1000,
          "bedrooms": 0,
          "bathrooms": 2,
          "floors": 1,
          "parking_spaces": 10,
          "year_built": 2016,
          "condition": "good",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": false,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": false,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST06-DEMO6-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440303",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 12000000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 13200000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440406",
        "created_at": "2025-09-23T19:25:15.439969Z",
        "updated_at": "2025-10-21T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Boutique Commerciale Sandaga",
        "description": "Boutique bien située au marché Sandaga, idéale pour commerce de détail. Grande vitrine, espace de stockage inclus.",
        "property_type": "retail",
        "property_status": "available",
        "address": {
          "street": "Marché Sandaga",
          "city": "Dakar",
          "district": "Medina",
          "country": "Senegal"
        },
        "neighborhood": "Medina",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.676,
          "longitude": -17.4556
        },
        "characteristics": {
          "total_area": 80,
          "living_area": 60,
          "land_area": 0,
          "bedrooms": 0,
          "bathrooms": 1,
          "floors": 1,
          "parking_spaces": 0,
          "year_built": 2012,
          "condition": "good",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": false,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": false,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST05-DEMO5-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440304",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 3200000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 3520000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440403",
        "created_at": "2025-09-18T19:25:15.439969Z",
        "updated_at": "2025-10-23T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Studio Meublé à Mermoz",
        "description": "Studio moderne entièrement meublé, parfait pour jeune professionnel ou étudiant. Proche des transports en commun.",
        "property_type": "apartment",
        "property_status": "available",
        "address": {
          "street": "Rue Mermoz",
          "city": "Dakar",
          "district": "Mermoz",
          "country": "Senegal"
        },
        "neighborhood": "Mermoz",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.7167,
          "longitude": -17.4833
        },
        "characteristics": {
          "total_area": 35,
          "living_area": 30,
          "land_area": 0,
          "bedrooms": 1,
          "bathrooms": 1,
          "floors": 1,
          "parking_spaces": 0,
          "year_built": 2018,
          "condition": "good",
          "furnishing": "fully_furnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": true,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": false,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": true,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST04-DEMO4-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440302",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 1800000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 1980000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440400",
        "created_at": "2025-09-03T19:25:15.439969Z",
        "updated_at": "2025-10-28T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Villa Moderne à Almadies",
        "description": "Magnifique villa moderne avec vue sur mer, située dans le quartier résidentiel des Almadies. Comprend un jardin paysager, une piscine et un garage pour deux voitures.",
        "property_type": "house",
        "property_status": "available",
        "address": {
          "street": "Rue de la Corniche Ouest",
          "city": "Dakar",
          "district": "Almadies",
          "country": "Senegal"
        },
        "neighborhood": "Almadies",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.7392,
          "longitude": -17.4856
        },
        "characteristics": {
          "total_area": 350,
          "living_area": 280,
          "land_area": 800,
          "bedrooms": 4,
          "bathrooms": 3,
          "floors": 2,
          "parking_spaces": 2,
          "year_built": 2020,
          "condition": "excellent",
          "furnishing": "semi_furnished",
          "features": {
            "has_garden": true,
            "has_pool": true,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": true,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": true,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST03-DEMO3-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440302",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 18000000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 19800000000,
          "currency": "XOF"
        },
        "documents": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440800",
            "created_at": "2025-09-08T19:25:15.439969Z",
            "updated_at": "2025-09-08T19:25:15.439969Z",
            "created_by": "00000000-0000-0000-0000-000000000000",
            "updated_by": "00000000-0000-0000-0000-000000000000",
            "tenant_id": "00000000-0000-0000-0000-000000000000",
            "property_id": "550e8400-e29b-41d4-a716-446655440400",
            "document_type": "title_deed",
            "title": "Titre Foncier Villa Almadies",
            "file_name": "",
            "file_size": 512000,
            "mime_type": "application/pdf",
            "file_url": "",
            "uploaded_by": "550e8400-e29b-41d4-a716-446655440302",
            "uploaded_at": "0001-01-01T00:00:00Z",
            "is_verified": false
          },
          {
            "id": "550e8400-e29b-41d4-a716-446655440801",
            "created_at": "2025-09-08T19:25:15.439969Z",
            "updated_at": "2025-09-08T19:25:15.439969Z",
            "created_by": "00000000-0000-0000-0000-000000000000",
            "updated_by": "00000000-0000-0000-0000-000000000000",
            "tenant_id": "00000000-0000-0000-0000-000000000000",
            "property_id": "550e8400-e29b-41d4-a716-446655440400",
            "document_type": "building_permit",
            "title": "Permis de Construire",
            "file_name": "",
            "file_size": 256000,
            "mime_type": "application/pdf",
            "file_url": "",
            "uploaded_by": "550e8400-e29b-41d4-a716-446655440302",
            "uploaded_at": "0001-01-01T00:00:00Z",
            "is_verified": false
          }
        ],
        "images": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440700",
            "created_at": "2025-09-13T19:25:15.439969Z",
            "updated_at": "2025-09-13T19:25:15.439969Z",
            "created_by": "00000000-0000-0000-0000-000000000000",
            "updated_by": "00000000-0000-0000-0000-000000000000",
            "tenant_id": "00000000-0000-0000-0000-000000000000",
            "property_id": "550e8400-e29b-41d4-a716-446655440400",
            "image_type": "",
            "title": "Vue façade villa",
            "description": "Vue de la façade principale de la villa",
            "file_name": "",
            "file_size": 0,
            "image_url": "",
            "thumbnail_url": "/storage/properties/thumbs/villa_almadies_facade_thumb.jpg",
            "width": 0,
            "height": 0,
            "is_primary": true,
            "sort_order": 0,
            "uploaded_by": "550e8400-e29b-41d4-a716-446655440301",
            "uploaded_at": "0001-01-01T00:00:00Z"
          },
          {
            "id": "550e8400-e29b-41d4-a716-446655440701",
            "created_at": "2025-09-13T19:25:15.439969Z",
            "updated_at": "2025-09-13T19:25:15.439969Z",
            "created_by": "00000000-0000-0000-0000-000000000000",
            "updated_by": "00000000-0000-0000-0000-000000000000",
            "tenant_id": "00000000-0000-0000-0000-000000000000",
            "property_id": "550e8400-e29b-41d4-a716-446655440400",
            "image_type": "",
            "title": "Salon principal",
            "description": "Vue du salon avec vue mer",
            "file_name": "",
            "file_size": 0,
            "image_url": "",
            "thumbnail_url": "/storage/properties/thumbs/villa_almadies_salon_thumb.jpg",
            "width": 0,
            "height": 0,
            "is_primary": false,
            "sort_order": 0,
            "uploaded_by": "550e8400-e29b-41d4-a716-446655440301",
            "uploaded_at": "0001-01-01T00:00:00Z"
          }
        ],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440402",
        "created_at": "2025-08-19T19:25:15.439969Z",
        "updated_at": "2025-10-13T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Maison Familiale à Sicap Liberté",
        "description": "Maison familiale dans un quartier calme, idéale pour une famille. Jardin, terrasse, garage couvert.",
        "property_type": "house",
        "property_status": "available",
        "address": {
          "street": "Rue 6 x 27",
          "city": "Dakar",
          "district": "Sicap Liberté",
          "country": "Senegal"
        },
        "neighborhood": "Sicap Liberté",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.7167,
          "longitude": -17.4833
        },
        "characteristics": {
          "total_area": 180,
          "living_area": 150,
          "land_area": 300,
          "bedrooms": 3,
          "bathrooms": 2,
          "floors": 1,
          "parking_spaces": 1,
          "year_built": 2010,
          "condition": "good",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": true,
            "has_pool": false,
            "has_balcony": false,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": false,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": true,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": true,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST02-DEMO2-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440304",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 6500000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 7150000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440401",
        "created_at": "2025-08-04T19:25:15.439969Z",
        "updated_at": "2025-10-03T19:25:15.439969Z",
        "updated_by": "550e8400-e29b-41d4-a716-446655440301",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "title": "Appartement de Standing à Plateau",
        "description": "Bel appartement de 3 pièces au cœur du Plateau, proche des bureaux et commerces. Ascenseur, balcon avec vue sur la ville.",
        "property_type": "apartment",
        "property_status": "rented",
        "address": {
          "street": "Avenue Léopold Sédar Senghor",
          "city": "Dakar",
          "district": "Plateau",
          "country": "Senegal"
        },
        "neighborhood": "Plateau",
        "city": "Dakar",
        "region": "Dakar",
        "country": "Senegal",
        "gps": {
          "latitude": 14.6928,
          "longitude": -17.4467
        },
        "characteristics": {
          "total_area": 120,
          "living_area": 100,
          "land_area": 0,
          "bedrooms": 2,
          "bathrooms": 2,
          "floors": 1,
          "parking_spaces": 0,
          "year_built": 2015,
          "condition": "good",
          "furnishing": "unfurnished",
          "features": {
            "has_garden": false,
            "has_pool": false,
            "has_balcony": true,
            "has_terrace": false,
            "has_elevator": false,
            "has_security": true,
            "has_air_conditioning": true,
            "has_central_heating": false,
            "has_fireplace": false,
            "has_storage": false,
            "pet_friendly": false,
            "accessible_design": false,
            "additional_features": null
          },
          "utilities": {
            "electricity": true,
            "water": true,
            "gas": false,
            "internet": true,
            "cable_tv": false,
            "waste_collection": true
          }
        },
        "property_code": "TST01-DEMO1-X",
        "property_code_version": 2,
        "owner_id": "550e8400-e29b-41d4-a716-446655440303",
        "manager_id": "550e8400-e29b-41d4-a716-446655440301",
        "purchase_price": {
          "amount": 4500000000,
          "currency": "XOF"
        },
        "current_value": {
          "amount": 4950000000,
          "currency": "XOF"
        },
        "documents": [],
        "images": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440702",
            "created_at": "2025-08-14T19:25:15.439969Z",
            "updated_at": "2025-08-14T19:25:15.439969Z",
            "created_by": "00000000-0000-0000-0000-000000000000",
            "updated_by": "00000000-0000-0000-0000-000000000000",
            "tenant_id": "00000000-0000-0000-0000-000000000000",
            "property_id": "550e8400-e29b-41d4-a716-446655440401",
            "image_type": "",
            "title": "Vue immeuble",
            "description": "Vue de l'immeuble au Plateau",
            "file_name": "",
            "file_size": 0,
            "image_url": "",
            "thumbnail_url": "/storage/properties/thumbs/appt_plateau_building_thumb.jpg",
            "width": 0,
            "height": 0,
            "is_primary": true,
            "sort_order": 0,
            "uploaded_by": "550e8400-e29b-41d4-a716-446655440301",
            "uploaded_at": "0001-01-01T00:00:00Z"
          }
        ],
        "legal_info": {},
        "created_by": "550e8400-e29b-41d4-a716-446655440301"
      }
    ],
    "total": 10,
    "page": 1,
    "page_size": 10
  }
}
```

**cURL Command:**
```bash
curl -X POST 'http://localhost:8080/api/v1/properties/search' -H 'Authorization: Bearer YOUR_TOKEN' -H 'Content-Type: application/json' -d '{"query":"test"}'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---

## Owner Management


### List Owners

**Endpoint:** `GET /api/v1/owners`

**Status Code:** 200

**Response:**
```json
{
  "success": true,
  "message": "Owners retrieved successfully",
  "data": {
    "owners": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440302",
        "created_at": "2025-11-02T19:25:15.375396Z",
        "updated_at": "2025-11-02T19:25:15.375396Z",
        "created_by": "550e8400-e29b-41d4-a716-446655440300",
        "updated_by": "550e8400-e29b-41d4-a716-446655440300",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "first_name": "Amadou",
        "last_name": "Diop",
        "email": "amadou.diop@example.com",
        "phone": "+221771234569",
        "owner_type": "individual",
        "status": "active",
        "verification_status": "pending",
        "properties_count": 5
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440303",
        "created_at": "2025-11-02T19:25:15.375396Z",
        "updated_at": "2025-11-02T19:25:15.375396Z",
        "created_by": "550e8400-e29b-41d4-a716-446655440300",
        "updated_by": "550e8400-e29b-41d4-a716-446655440300",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "first_name": "Fatou",
        "last_name": "Sall",
        "email": "fatou.sall@example.com",
        "phone": "+221771234570",
        "owner_type": "individual",
        "status": "active",
        "verification_status": "pending",
        "properties_count": 3
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440304",
        "created_at": "2025-11-02T19:25:15.375396Z",
        "updated_at": "2025-11-02T19:25:15.375396Z",
        "created_by": "550e8400-e29b-41d4-a716-446655440300",
        "updated_by": "550e8400-e29b-41d4-a716-446655440300",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "first_name": "Ousmane",
        "last_name": "Ba",
        "email": "ousmane.ba@example.com",
        "phone": "+221771234571",
        "owner_type": "individual",
        "status": "active",
        "verification_status": "pending",
        "properties_count": 2
      },
      {
        "id": "11111111-2222-3333-4444-555555555555",
        "created_at": "2025-11-02T19:25:15.375396Z",
        "updated_at": "2025-11-02T19:25:15.375396Z",
        "created_by": "550e8400-e29b-41d4-a716-446655440300",
        "updated_by": "550e8400-e29b-41d4-a716-446655440300",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "version": 0,
        "first_name": "Amadou",
        "last_name": "Test Owner",
        "email": "amadou.test@example.com",
        "phone": "+221771234999",
        "owner_type": "individual",
        "status": "active",
        "verification_status": "pending",
        "properties_count": 0
      }
    ],
    "total": 4,
    "page": 1,
    "page_size": 10
  }
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/owners' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---

## Financial Management


### List Invoices

**Endpoint:** `GET /api/v1/invoices`

**Status Code:** 200

**Response:**
```json
{
  "success": true,
  "message": "Invoices retrieved successfully",
  "data": {
    "invoices": [],
    "total_count": 0,
    "page": 1,
    "page_size": 20,
    "total_pages": 0
  }
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/invoices' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---


### List Payments

**Endpoint:** `GET /api/v1/payments`

**Status Code:** 200

**Response:**
```json
{
  "success": true,
  "message": "Payments retrieved successfully",
  "data": {
    "payments": [],
    "total_count": 0,
    "page": 1,
    "page_size": 20,
    "total_pages": 0
  }
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/payments' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---


### Get Payment Statistics

**Endpoint:** `GET /api/v1/payments/stats`

**Status Code:** 200

**Response:**
```json
{
  "success": true,
  "message": "Payment statistics retrieved successfully",
  "data": {
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "period": "2025-10-05 to 2025-11-04",
    "total_amount": 0,
    "total_count": 0,
    "completed_amount": 0,
    "completed_count": 0,
    "failed_count": 0,
    "pending_count": 0,
    "avg_amount": 0,
    "by_method": {},
    "by_type": {},
    "success_rate": 0,
    "currency": "XOF"
  }
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/payments/stats' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---


### Get Revenue Statistics

**Endpoint:** `GET /api/v1/revenue/stats`

**Status Code:** 200

**Response:**
```json
{
  "success": true,
  "message": "Revenue statistics retrieved successfully",
  "data": {
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "period": "2025-10-05 to 2025-11-04",
    "total_revenue": 0,
    "revenue_growth": 0,
    "by_category": {},
    "by_source": {},
    "monthly_revenue": [],
    "currency": "XOF"
  }
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/revenue/stats' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---

## Rental Management


### List Prospects

**Endpoint:** `GET /api/v1/rental/prospects`

**Status Code:** 200

**Response:**
```json
{
  "success": true,
  "message": "Prospects retrieved successfully",
  "data": {
    "prospects": [],
    "total": 0,
    "page": 1,
    "page_size": 20
  }
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/rental/prospects' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---

## User Management


### List Users

**Endpoint:** `GET /api/v1/users`

**Status Code:** 200

**Response:**
```json
{
  "success": true,
  "message": "Users retrieved successfully",
  "data": {
    "data": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440300",
        "email": "admin@maagi-demo.com",
        "first_name": "Admin",
        "last_name": "User",
        "phone": "+221771234567",
        "primary_role": "Agency Administrator",
        "roles": [
          "Agency Administrator"
        ],
        "ui_profile": "agency_dashboard",
        "status": "active",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "last_login_at": "2025-11-02T19:25:15Z",
        "email_verified_at": "2025-11-02T19:25:15Z",
        "preferred_language": "fr",
        "created_at": "2025-11-02T19:25:15Z",
        "updated_at": "2025-11-02T19:26:19Z"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440305",
        "email": "ibrahima.ndiaye@maagi-demo.com",
        "first_name": "Ibrahima",
        "last_name": "Ndiaye",
        "phone": "+221771234572",
        "primary_role": "Real Estate Agent",
        "roles": [
          "Real Estate Agent",
          "Property Agent"
        ],
        "ui_profile": "agency_dashboard",
        "status": "active",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "last_login_at": "2025-11-02T19:25:15Z",
        "email_verified_at": "2025-11-02T19:25:15Z",
        "preferred_language": "fr",
        "created_at": "2025-11-02T19:25:15Z",
        "updated_at": "2025-11-02T19:26:02Z"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440306",
        "email": "awa.cisse@maagi-demo.com",
        "first_name": "Awa",
        "last_name": "Cisse",
        "phone": "+221771234573",
        "primary_role": "Real Estate Agent",
        "roles": [
          "Real Estate Agent",
          "Property Agent"
        ],
        "ui_profile": "agency_dashboard",
        "status": "active",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "last_login_at": "2025-11-02T19:25:15Z",
        "email_verified_at": "2025-11-02T19:25:15Z",
        "preferred_language": "fr",
        "created_at": "2025-11-02T19:25:15Z",
        "updated_at": "2025-11-02T19:26:02Z"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440302",
        "email": "amadou.diop@example.com",
        "first_name": "Amadou",
        "last_name": "Diop",
        "phone": "+221771234569",
        "primary_role": "Property Owner",
        "roles": [
          "Property Owner"
        ],
        "ui_profile": "owner_portal",
        "status": "active",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "last_login_at": "2025-11-02T19:25:15Z",
        "email_verified_at": "2025-11-02T19:25:15Z",
        "preferred_language": "fr",
        "created_at": "2025-11-02T19:25:15Z",
        "updated_at": "2025-11-02T19:26:02Z"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440303",
        "email": "fatou.sall@example.com",
        "first_name": "Fatou",
        "last_name": "Sall",
        "phone": "+221771234570",
        "primary_role": "Property Owner",
        "roles": [
          "Property Owner"
        ],
        "ui_profile": "owner_portal",
        "status": "active",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "last_login_at": "2025-11-02T19:25:15Z",
        "email_verified_at": "2025-11-02T19:25:15Z",
        "preferred_language": "fr",
        "created_at": "2025-11-02T19:25:15Z",
        "updated_at": "2025-11-02T19:26:02Z"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440304",
        "email": "ousmane.ba@example.com",
        "first_name": "Ousmane",
        "last_name": "Ba",
        "phone": "+221771234571",
        "primary_role": "Property Owner",
        "roles": [
          "Property Owner"
        ],
        "ui_profile": "owner_portal",
        "status": "active",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "last_login_at": "2025-11-02T19:25:15Z",
        "email_verified_at": "2025-11-02T19:25:15Z",
        "preferred_language": "fr",
        "created_at": "2025-11-02T19:25:15Z",
        "updated_at": "2025-11-02T19:26:02Z"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440500",
        "email": "finance@maagi-demo.com",
        "first_name": "Finance",
        "last_name": "Manager",
        "phone": "+221771234570",
        "roles": [
          "Finance Manager"
        ],
        "ui_profile": "financial_dashboard",
        "status": "active",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "email_verified_at": "2025-11-02T19:26:18Z",
        "preferred_language": "en",
        "created_at": "2025-11-02T19:26:18Z",
        "updated_at": "2025-11-02T19:26:18Z"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440600",
        "email": "renter01@maagi-demo.com",
        "first_name": "John",
        "last_name": "Renter",
        "phone": "+221771234571",
        "roles": [
          "Renter"
        ],
        "ui_profile": "renter_portal",
        "status": "active",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "email_verified_at": "2025-11-02T19:26:18Z",
        "preferred_language": "en",
        "created_at": "2025-11-02T19:26:18Z",
        "updated_at": "2025-11-02T19:26:18Z"
      },
      {
        "id": "b0000000-0000-0000-0000-000000000001",
        "email": "sysadmin@maagi.com",
        "first_name": "System",
        "last_name": "Administrator",
        "phone": "+221771111111",
        "roles": [
          "Platform Administrator"
        ],
        "ui_profile": "admin_dashboard",
        "status": "active",
        "tenant_id": "00000000-0000-0000-0000-000000000001",
        "email_verified_at": "2025-11-02T19:26:19Z",
        "preferred_language": "en",
        "created_at": "2025-11-02T19:26:19Z",
        "updated_at": "2025-11-02T19:26:19Z"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440301",
        "email": "manager@maagi-demo.com",
        "first_name": "Property",
        "last_name": "Manager",
        "phone": "+221771234568",
        "primary_role": "Property Manager",
        "roles": [
          "Property Manager",
          "Agency Administrator"
        ],
        "ui_profile": "agency_dashboard",
        "status": "active",
        "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
        "last_login_at": "2025-11-04T19:33:25Z",
        "email_verified_at": "2025-11-02T19:25:15Z",
        "preferred_language": "fr",
        "created_at": "2025-11-02T19:25:15Z",
        "updated_at": "2025-11-04T19:33:25Z"
      }
    ],
    "pagination": {
      "limit": 20,
      "page": 1,
      "total": 10,
      "total_pages": 1
    }
  }
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/users' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---

## Health Monitoring


### Get Outbox Metrics

**Endpoint:** `GET /api/v1/health/outbox`

**Status Code:** 200

**Response:**
```json
{
  "metrics": {
    "failed_count": 0,
    "unpublished_count": 0
  },
  "status": "healthy"
}
```

**cURL Command:**
```bash
curl -X GET 'http://localhost:8080/api/v1/health/outbox' -H 'Authorization: Bearer YOUR_TOKEN'
```

> **✅ Tested with Authentication** - Endpoint working with valid JWT token

---


---

## Summary

- **Working Endpoints (200 OK):** 17
- **Endpoints Requiring Authentication (401/403):** 2
- **Failed/Not Found Endpoints (404/500):** 19

> **Note:** Endpoints returning 401/403 are functional and working correctly - they simply require authentication. These are counted as working endpoints.

**Generated:** 2025-11-04 19:33:26
