# File Upload API Documentation

## Overview

The MAAGI Real Estate Management System provides comprehensive file upload capabilities for property images, documents, and other media. The API supports secure file uploads with automatic image processing, validation, and multi-tenant isolation.

## Base URL
```
https://api.maagi.com/v1
```

## Authentication
All file upload endpoints require Bearer token authentication:
```
Authorization: Bearer <your-jwt-token>
```

## Property File Upload Endpoints

### 1. Upload Property Image

Upload images for a specific property with automatic thumbnail generation.

**Endpoint:** `POST /properties/{propertyId}/images`

**Content-Type:** `multipart/form-data`

**Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `image` | file | Yes | Image file (JPEG, PNG, GIF, WebP, SVG) |
| `image_type` | string | No | Type of image: `exterior`, `interior`, `floor_plan`, `other` (default: `other`) |
| `alt_text` | string | No | Alt text for accessibility |
| `is_primary` | boolean | No | Set as primary property image (default: `false`) |
| `display_order` | integer | No | Display order for image gallery |

**Example Request:**
```bash
curl -X POST \
  https://api.maagi.com/v1/properties/123e4567-e89b-12d3-a456-426614174000/images \
  -H "Authorization: Bearer your-jwt-token" \
  -F "image=@property-exterior.jpg" \
  -F "image_type=exterior" \
  -F "alt_text=Beautiful front view of the property" \
  -F "is_primary=true"
```

**Response:**
```json
{
  "message": "property image uploaded successfully",
  "file": {
    "id": "987fcdeb-51a2-4567-8901-234567890123",
    "original_name": "property-exterior.jpg",
    "file_name": "123e4567-e89b-12d3-a456-426614174000.jpg",
    "file_size": 2048576,
    "mime_type": "image/jpeg",
    "storage_url": "https://cdn.maagi.com/files/properties/2024/01/15/123e4567-e89b-12d3-a456-426614174000.jpg",
    "file_type": "image",
    "file_category": "property_image",
    "is_public": true,
    "width": 1920,
    "height": 1080,
    "created_at": "2024-01-15T10:30:00Z"
  },
  "thumbnail_url": "https://cdn.maagi.com/files/properties/2024/01/15/thumb_987fcdeb-51a2-4567-8901-234567890123.jpg",
  "image_id": "img_789abc12-def3-4567-8901-234567890456",
  "is_primary": true
}
```

### 2. Upload Property Document

Upload documents related to a property (contracts, certificates, etc.).

**Endpoint:** `POST /properties/{propertyId}/documents`

**Content-Type:** `multipart/form-data`

**Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `document` | file | Yes | Document file (PDF, DOC, DOCX, XLS, XLSX, TXT, CSV) |
| `document_type` | string | Yes | Type: `contract`, `certificate`, `inspection`, `insurance`, `other` |
| `title` | string | No | Document title (defaults to filename) |

**Example Request:**
```bash
curl -X POST \
  https://api.maagi.com/v1/properties/123e4567-e89b-12d3-a456-426614174000/documents \
  -H "Authorization: Bearer your-jwt-token" \
  -F "document=@property-contract.pdf" \
  -F "document_type=contract" \
  -F "title=Purchase Agreement"
```

**Response:**
```json
{
  "message": "property document uploaded successfully",
  "file": {
    "id": "456fcdeb-51a2-4567-8901-234567890789",
    "original_name": "property-contract.pdf",
    "file_name": "456fcdeb-51a2-4567-8901-234567890789.pdf",
    "file_size": 1048576,
    "mime_type": "application/pdf",
    "storage_url": "https://api.maagi.com/v1/files/456fcdeb-51a2-4567-8901-234567890789",
    "file_type": "document",
    "file_category": "property_document",
    "is_public": false,
    "created_at": "2024-01-15T10:35:00Z"
  },
  "document_id": "doc_321abc12-def3-4567-8901-234567890654"
}
```

### 3. Get Property Images

Retrieve all images for a specific property.

**Endpoint:** `GET /properties/{propertyId}/images`

**Example Request:**
```bash
curl -X GET \
  https://api.maagi.com/v1/properties/123e4567-e89b-12d3-a456-426614174000/images \
  -H "Authorization: Bearer your-jwt-token"
```

**Response:**
```json
{
  "images": [
    {
      "id": "987fcdeb-51a2-4567-8901-234567890123",
      "original_name": "property-exterior.jpg",
      "storage_url": "https://cdn.maagi.com/files/properties/2024/01/15/123e4567-e89b-12d3-a456-426614174000.jpg",
      "thumbnail_url": "https://cdn.maagi.com/files/properties/2024/01/15/thumb_987fcdeb-51a2-4567-8901-234567890123.jpg",
      "file_size": 2048576,
      "mime_type": "image/jpeg",
      "width": 1920,
      "height": 1080,
      "is_public": true,
      "created_at": "2024-01-15T10:30:00Z"
    }
  ],
  "count": 1
}
```

### 4. Get Property Documents

Retrieve all documents for a specific property (requires appropriate permissions).

**Endpoint:** `GET /properties/{propertyId}/documents`

**Example Request:**
```bash
curl -X GET \
  https://api.maagi.com/v1/properties/123e4567-e89b-12d3-a456-426614174000/documents \
  -H "Authorization: Bearer your-jwt-token"
```

**Response:**
```json
{
  "documents": [
    {
      "id": "456fcdeb-51a2-4567-8901-234567890789",
      "original_name": "property-contract.pdf",
      "file_size": 1048576,
      "mime_type": "application/pdf",
      "file_type": "document",
      "is_public": false,
      "created_at": "2024-01-15T10:35:00Z",
      "download_url": "https://api.maagi.com/v1/files/456fcdeb-51a2-4567-8901-234567890789?token=temp-access-token"
    }
  ],
  "count": 1
}
```

### 5. Delete Property File

Delete a specific file (image or document) from a property.

**Endpoint:** `DELETE /properties/{propertyId}/files/{fileId}`

**Example Request:**
```bash
curl -X DELETE \
  https://api.maagi.com/v1/properties/123e4567-e89b-12d3-a456-426614174000/files/987fcdeb-51a2-4567-8901-234567890123 \
  -H "Authorization: Bearer your-jwt-token"
```

**Response:**
```json
{
  "message": "file deleted successfully"
}
```

## General File Upload Endpoint

### Upload Generic File

For files not specifically related to properties.

**Endpoint:** `POST /files`

**Content-Type:** `multipart/form-data`

**Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `file` | file | Yes | File to upload |
| `category` | string | No | File category: `general`, `user_avatar`, `user_document` |
| `is_public` | boolean | No | Make file publicly accessible (default: `false`) |
| `process_image` | boolean | No | Enable image processing for images (default: `true`) |

**Example Request:**
```bash
curl -X POST \
  https://api.maagi.com/v1/files \
  -H "Authorization: Bearer your-jwt-token" \
  -F "file=@user-avatar.jpg" \
  -F "category=user_avatar" \
  -F "is_public=true" \
  -F "process_image=true"
```

## File Serving Endpoints

### 1. Serve File by ID

Serves a file by its unique ID with proper caching and CDN support.

**Endpoint:** `GET /files/{fileId}`

**Parameters:**
- `fileId` (path): File UUID

**Headers:**
- `Authorization: Bearer <token>` (required for private files)
- `If-None-Match: "<etag>"` (optional, for conditional requests)
- `If-Modified-Since: <date>` (optional, for conditional requests)

**Example Request:**
```bash
curl -X GET \
  https://api.maagi.com/v1/files/987fcdeb-51a2-4567-8901-234567890123 \
  -H "Authorization: Bearer your-jwt-token"
```

**Response:**
```
Status: 200 OK / 301 Moved Permanently (CDN redirect) / 304 Not Modified
Content-Type: image/jpeg
Content-Length: 2048576
Content-Disposition: inline; filename="property-exterior.jpg"
Cache-Control: public, max-age=86400
ETag: "987fcdeb-51a2-4567-8901-234567890123-1640995200"
Last-Modified: Fri, 31 Dec 2021 12:00:00 GMT

[Binary file content or CDN redirect]
```

### 2. Get Signed URL

Generates a temporary signed URL for secure access to private files.

**Endpoint:** `GET /files/{fileId}/signed-url`

**Parameters:**
- `fileId` (path): File UUID  
- `expires_in` (query): Expiry time in seconds (max 86400, default 3600)

**Example Request:**
```bash
curl -X GET \
  "https://api.maagi.com/v1/files/987fcdeb-51a2-4567-8901-234567890123/signed-url?expires_in=7200" \
  -H "Authorization: Bearer your-jwt-token"
```

**Response:**
```json
{
  "signed_url": "https://api.maagi.com/v1/files/987fcdeb-51a2-4567-8901-234567890123?token=eyJhbGciOiJIUzI1NiIs...",
  "expires_at": 1640995200,
  "expires_in": 7200
}
```

### 3. Serve Thumbnail

Serves optimized thumbnails for image files.

**Endpoint:** `GET /files/{fileId}/thumbnail`

**Parameters:**
- `fileId` (path): File UUID

**Example Request:**
```bash
curl -X GET \
  https://api.maagi.com/v1/files/987fcdeb-51a2-4567-8901-234567890123/thumbnail
```

**Response:**
```
Status: 301 Moved Permanently (CDN redirect) / 302 Found (thumbnail redirect)
Location: https://cdn.maagi.com/files/thumbnails/thumb_987fcdeb.jpg
Cache-Control: public, max-age=31536000, immutable
```

### 4. Serve Public Files by Path

Direct serving of public files by storage path.

**Endpoint:** `GET /public/files/{filepath}`

**Parameters:**
- `filepath` (path): File storage path (e.g., `2024/01/15/image.jpg`)

**Example Request:**
```bash
curl -X GET \
  https://api.maagi.com/v1/public/files/2024/01/15/property-exterior.jpg
```

**Response:**
```
Status: 301 Moved Permanently (CDN redirect for public files)
Location: https://cdn.maagi.com/files/2024/01/15/property-exterior.jpg
```

## CDN Integration and Optimization

### CDN Configuration
- **Automatic CDN Redirect**: Public files are automatically redirected to CDN URLs
- **Multi-Domain Load Balancing**: Support for multiple CDN domains for better performance
- **Cache Optimization**: Intelligent caching with proper ETags and cache headers
- **Image Optimization**: On-the-fly image resizing, format conversion, and quality optimization

### Image Optimization Parameters
```bash
# Resize image to specific dimensions
GET https://cdn.maagi.com/files/image.jpg?w=800&h=600

# Auto-optimize quality and format
GET https://cdn.maagi.com/files/image.jpg?q=auto&f=webp

# Create thumbnail with standard sizes
GET https://cdn.maagi.com/files/image.jpg?thumbnail=medium

# Combined optimization
GET https://cdn.maagi.com/files/image.jpg?w=400&h=400&q=85&f=webp&progressive=true
```

### Caching Strategy
- **Public Files**: 1 year cache with immutable flag
- **Private Files**: 5 minutes cache, private only
- **Thumbnails**: 1 year cache with aggressive optimization
- **Conditional Requests**: ETag and Last-Modified support

## File Access and Security

### Public Files
- Property images are public by default and accessible via CDN URLs
- No authentication required for public file access
- Automatic CDN redirect for optimal performance

### Private Files
- Property documents are private by default
- Require authentication and proper permissions
- Access via temporary signed URLs for security

### File Serving Examples
```bash
# Public file (CDN redirect)
GET https://api.maagi.com/v1/files/123e4567-e89b-12d3-a456-426614174000
→ 301 Redirect to https://cdn.maagi.com/files/2024/01/15/image.jpg

# Private file (requires authentication)
GET https://api.maagi.com/v1/files/456fcdeb-51a2-4567-8901-234567890789
Authorization: Bearer your-jwt-token

# Thumbnail (optimized)
GET https://api.maagi.com/v1/files/123e4567-e89b-12d3-a456-426614174000/thumbnail
→ 301 Redirect to https://cdn.maagi.com/files/thumbnails/thumb_300x300.jpg

# Signed URL (temporary access)
GET https://api.maagi.com/v1/files/456fcdeb-51a2-4567-8901-234567890789?token=temp-token&expires=1640995200
```

## File Validation Rules

### Supported File Types

**Images:**
- Formats: JPEG, PNG, GIF, WebP, SVG
- Max size: 10MB
- Auto-generates thumbnails (300x300px)

**Documents:**
- Formats: PDF, DOC, DOCX, XLS, XLSX, TXT, CSV
- Max size: 50MB
- Virus scanning (when enabled)

### File Categories and Restrictions

| Category | Allowed Types | Max Size | Public Access |
|----------|---------------|----------|---------------|
| `property_image` | Images only | 10MB | Yes |
| `property_document` | Documents only | 50MB | No |
| `user_avatar` | Images only | 5MB | Yes |
| `user_document` | Documents only | 20MB | No |
| `general` | All supported | 25MB | Configurable |

## Error Responses

### Common Error Codes

| Status | Code | Description |
|--------|------|-------------|
| 400 | `INVALID_FILE_TYPE` | File type not supported |
| 400 | `FILE_TOO_LARGE` | File exceeds size limit |
| 400 | `INVALID_PROPERTY_ID` | Property ID format invalid |
| 401 | `UNAUTHORIZED` | Authentication required |
| 403 | `FORBIDDEN` | Insufficient permissions |
| 404 | `PROPERTY_NOT_FOUND` | Property does not exist |
| 404 | `FILE_NOT_FOUND` | File does not exist |
| 413 | `PAYLOAD_TOO_LARGE` | Request body too large |
| 422 | `VALIDATION_ERROR` | File validation failed |

### Error Response Format
```json
{
  "error": "VALIDATION_ERROR",
  "message": "File validation failed: file size 15728640 exceeds maximum allowed size 10485760",
  "details": {
    "field": "file_size",
    "max_allowed": 10485760,
    "actual": 15728640
  }
}
```

## Rate Limits

- File uploads: 100 requests per hour per user
- File access: 1000 requests per hour per user
- Large file uploads (>10MB): 10 requests per hour per user

## SDKs and Examples

### JavaScript/Node.js Example

```javascript
const FormData = require('form-data');
const fs = require('fs');

async function uploadPropertyImage(propertyId, imagePath, options = {}) {
  const form = new FormData();
  form.append('image', fs.createReadStream(imagePath));
  form.append('image_type', options.imageType || 'other');
  form.append('is_primary', options.isPrimary || false);
  
  if (options.altText) {
    form.append('alt_text', options.altText);
  }

  const response = await fetch(`https://api.maagi.com/v1/properties/${propertyId}/images`, {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${token}`,
      ...form.getHeaders()
    },
    body: form
  });

  return response.json();
}

// Usage
const result = await uploadPropertyImage(
  '123e4567-e89b-12d3-a456-426614174000',
  './property-exterior.jpg',
  {
    imageType: 'exterior',
    isPrimary: true,
    altText: 'Beautiful front view'
  }
);
```

### Python Example

```python
import requests

def upload_property_image(property_id, image_path, token, **kwargs):
    url = f"https://api.maagi.com/v1/properties/{property_id}/images"
    
    headers = {
        'Authorization': f'Bearer {token}'
    }
    
    with open(image_path, 'rb') as image_file:
        files = {'image': image_file}
        data = {
            'image_type': kwargs.get('image_type', 'other'),
            'is_primary': kwargs.get('is_primary', False)
        }
        
        if kwargs.get('alt_text'):
            data['alt_text'] = kwargs['alt_text']
            
        response = requests.post(url, headers=headers, files=files, data=data)
    
    return response.json()

# Usage
result = upload_property_image(
    '123e4567-e89b-12d3-a456-426614174000',
    'property-exterior.jpg',
    'your-jwt-token',
    image_type='exterior',
    is_primary=True,
    alt_text='Beautiful front view'
)
```

## Integration Notes

### Image Processing
- Thumbnails are automatically generated for all uploaded images
- Original aspect ratio is preserved
- Images are optimized for web delivery
- EXIF data is stripped for privacy

### Storage Architecture
- Files are stored with UUID-based names for security
- Organized by date hierarchy: `/year/month/day/`
- Automatic cleanup of orphaned files
- Support for multiple storage backends (Local, S3, MinIO)

### Security Features
- Content-type validation and normalization
- File extension verification
- Virus scanning integration (configurable)
- Multi-tenant isolation
- Temporary signed URLs for private file access

This API provides a robust, secure, and scalable file upload system for the MAAGI Real Estate Management platform.