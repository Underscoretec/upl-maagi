# Property File Upload API

API reference for uploading images and documents to properties via multipart form data.

**Base URL:** `http://localhost:8080/api/v1`

**Authentication:** All endpoints require a valid JWT Bearer token in the `Authorization` header.

**Permissions:** Property owner, agency admins, agency managers, and property managers can upload files.

---

## 1. Upload Property Image

Upload a single image file to a property.

**Endpoint:** `POST /properties/{propertyId}/images`

**Content-Type:** `multipart/form-data`

### Form Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `image` | file | **Yes** | The image file (JPEG, PNG, WebP, GIF) |
| `image_type` | string | No | Image category (defaults to `other`) |
| `alt_text` | string | No | Alt text for accessibility |
| `is_primary` | string | No | Set as primary image (`true` / `false`) |

### Image Types

`exterior`, `interior`, `kitchen`, `bathroom`, `bedroom`, `living_room`, `garden`, `pool`, `parking`, `floor_plan`, `other`

### HTTPie

```bash
# Basic upload
http --form POST localhost:8080/api/v1/properties/{id}/images \
  Authorization:"Bearer $TOKEN" \
  image@./photo.jpg

# With all options
http --form POST localhost:8080/api/v1/properties/{id}/images \
  Authorization:"Bearer $TOKEN" \
  image@./photo.jpg \
  image_type=exterior \
  alt_text="Front view of property" \
  is_primary=true
```

### cURL

```bash
# Basic upload
curl -X POST http://localhost:8080/api/v1/properties/{id}/images \
  -H "Authorization: Bearer $TOKEN" \
  -F "image=@./photo.jpg"

# With all options
curl -X POST http://localhost:8080/api/v1/properties/{id}/images \
  -H "Authorization: Bearer $TOKEN" \
  -F "image=@./photo.jpg" \
  -F "image_type=exterior" \
  -F "alt_text=Front view of property" \
  -F "is_primary=true"
```

### Success Response (201 Created)

```json
{
  "success": true,
  "message": "Property image uploaded successfully",
  "data": {
    "file": {
      "id": "a1b2c3d4-...",
      "file_name": "photo.jpg",
      "original_name": "photo.jpg",
      "content_type": "image/jpeg",
      "file_size": 245760,
      "file_category": "property_image",
      "storage_url": "https://storage.example.com/...",
      "is_public": true,
      "created_at": "2026-03-05T10:00:00Z"
    },
    "thumbnail_url": "https://storage.example.com/.../thumb_photo.jpg",
    "image_id": "e5f6g7h8-...",
    "is_primary": true
  }
}
```

---

## 2. Upload Property Document

Upload a single document file to a property.

**Endpoint:** `POST /properties/{propertyId}/documents`

**Content-Type:** `multipart/form-data`

### Form Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `document` | file | **Yes** | The document file (PDF, DOC, XLSX, etc.) |
| `document_type` | string | **Yes** | Document category |
| `title` | string | No | Document title (defaults to filename) |

### Document Types

`title_deed`, `land_certificate`, `building_permit`, `tax_document`, `inspection_report`, `insurance`, `other`

### HTTPie

```bash
# Basic upload
http --form POST localhost:8080/api/v1/properties/{id}/documents \
  Authorization:"Bearer $TOKEN" \
  document@./deed.pdf \
  document_type=title_deed

# With custom title
http --form POST localhost:8080/api/v1/properties/{id}/documents \
  Authorization:"Bearer $TOKEN" \
  document@./report.pdf \
  document_type=inspection_report \
  title="Annual Inspection 2026"
```

### cURL

```bash
# Basic upload
curl -X POST http://localhost:8080/api/v1/properties/{id}/documents \
  -H "Authorization: Bearer $TOKEN" \
  -F "document=@./deed.pdf" \
  -F "document_type=title_deed"

# With custom title
curl -X POST http://localhost:8080/api/v1/properties/{id}/documents \
  -H "Authorization: Bearer $TOKEN" \
  -F "document=@./report.pdf" \
  -F "document_type=inspection_report" \
  -F "title=Annual Inspection 2026"
```

### Success Response (201 Created)

```json
{
  "success": true,
  "message": "Property document uploaded successfully",
  "data": {
    "file": {
      "id": "b2c3d4e5-...",
      "file_name": "deed.pdf",
      "original_name": "deed.pdf",
      "content_type": "application/pdf",
      "file_size": 1048576,
      "file_category": "property_document",
      "storage_url": "https://storage.example.com/...",
      "is_public": false,
      "created_at": "2026-03-05T10:00:00Z"
    },
    "document_id": "f6g7h8i9-..."
  }
}
```

---

## 3. List Property Images

**Endpoint:** `GET /properties/{propertyId}/images/list`

### HTTPie

```bash
http GET localhost:8080/api/v1/properties/{id}/images/list \
  Authorization:"Bearer $TOKEN"
```

### cURL

```bash
curl http://localhost:8080/api/v1/properties/{id}/images/list \
  -H "Authorization: Bearer $TOKEN"
```

### Response (200 OK)

```json
{
  "success": true,
  "message": "Images retrieved successfully",
  "data": {
    "images": [ ... ],
    "count": 3
  }
}
```

---

## 4. List Property Documents

**Endpoint:** `GET /properties/{propertyId}/documents/list`

### HTTPie

```bash
http GET localhost:8080/api/v1/properties/{id}/documents/list \
  Authorization:"Bearer $TOKEN"
```

### cURL

```bash
curl http://localhost:8080/api/v1/properties/{id}/documents/list \
  -H "Authorization: Bearer $TOKEN"
```

### Response (200 OK)

```json
{
  "success": true,
  "message": "Documents retrieved successfully",
  "data": {
    "documents": [ ... ],
    "count": 2
  }
}
```

---

## 5. Delete Property File

Delete an image or document from a property.

**Endpoint:** `DELETE /properties/{propertyId}/files/{fileId}`

### HTTPie

```bash
http DELETE localhost:8080/api/v1/properties/{id}/files/{fileId} \
  Authorization:"Bearer $TOKEN"
```

### cURL

```bash
curl -X DELETE http://localhost:8080/api/v1/properties/{id}/files/{fileId} \
  -H "Authorization: Bearer $TOKEN"
```

---

## Error Responses

| Status | Message | Cause |
|--------|---------|-------|
| 400 | Image file is required | Missing `image` field |
| 400 | Document file is required | Missing `document` field |
| 400 | Document type is required | Missing `document_type` field |
| 400 | Invalid property ID | Malformed UUID |
| 401 | Authentication required | Missing or invalid Bearer token |
| 403 | Insufficient permissions | User is not the owner or an agency staff member |
| 404 | Property not found | Property ID does not exist |

## Max File Size

The multipart form limit is **32 MB**. Files exceeding this will return a 400 error.
