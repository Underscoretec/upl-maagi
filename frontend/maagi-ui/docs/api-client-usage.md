# API Client Usage Guide

This guide explains how to use the standardized API client and authentication system implemented in the MAAGI frontend application.

## Overview

The MAAGI API client provides a standardized way to communicate with the backend APIs, including automatic token management, error handling, retry logic, and comprehensive type safety.

## Core Components

### 1. API Client (`@/services/apiClient.ts`)

The main API client provides a configured Axios instance with built-in features:

- Automatic request/response logging
- Retry logic for failed requests
- Standardized error handling
- File upload capabilities
- Query parameter building

#### Basic Usage

```typescript
import { createApiClient } from '@/services/apiClient'

// Create a client with default configuration
const client = createApiClient()

// Create a client with custom configuration
const customClient = createApiClient({
  baseURL: 'https://api.example.com',
  timeout: 10000,
  retries: 5
})
```

#### Making Requests

```typescript
// GET request
const users = await client.get('/users')

// POST request
const newUser = await client.post('/users', {
  name: 'John Doe',
  email: 'john@example.com'
})

// PUT request
const updatedUser = await client.put('/users/123', userData)

// DELETE request
await client.delete('/users/123')
```

### 2. Authentication Service (`@/services/authApi.ts`)

The authentication service handles all auth-related operations with automatic token management.

#### Login/Logout

```typescript
import { authApi } from '@/services/authApi'

// Login
const loginResponse = await authApi.login({
  email: 'user@example.com',
  password: 'password123'
})

// Logout
await authApi.logout()
```

#### User Management

```typescript
// Get current user
const user = await authApi.getCurrentUser()

// Update profile
const updatedUser = await authApi.updateProfile({
  firstName: 'Jane',
  lastName: 'Smith'
})

// Change password
await authApi.changePassword('oldPassword', 'newPassword')
```

#### Permission Checking

```typescript
// Check if user has permission
const canCreateUsers = authApi.hasPermission('users', 'create')

// Check if user has role
const isAdmin = authApi.hasRole('Admin', 'Manager')

// Get permissions for resource
const userPermissions = authApi.getPermissions('users')
```

### 3. Auth Store (`@/stores/auth.ts`)

The Pinia store provides reactive authentication state management.

#### Usage in Components

```vue
<script setup lang="ts">
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()

// Initialize auth state (call once in app setup)
await authStore.initialize()

// Access reactive state
console.log('Is authenticated:', authStore.isAuthenticated)
console.log('Current user:', authStore.user)
console.log('User permissions:', authStore.userPermissions)
</script>

<template>
  <div v-if="authStore.isAuthenticated">
    Welcome, {{ authStore.userFullName }}!
  </div>
</template>
```

#### Actions

```typescript
// Login
await authStore.login({ email: 'user@example.com', password: 'password' })

// Register
await authStore.register({
  email: 'new@example.com',
  password: 'password',
  firstName: 'John',
  lastName: 'Doe',
  userType: 'manager'
})

// Logout
await authStore.logout()

// Check permissions
const canEdit = authStore.hasPermission('properties', 'update')
```

## API Response Types

All API responses follow standardized interfaces defined in `@/types/api.ts`:

```typescript
interface ApiResponse<T = any> {
  success: boolean
  data: T
  message?: string
  errors?: Record<string, string[]>
  meta?: ResponseMeta
}

interface PaginatedResponse<T> extends ApiResponse<T[]> {
  meta: {
    total: number
    page: number
    limit: number
    totalPages: number
    hasNext: boolean
    hasPrev: boolean
  }
}
```

## Error Handling

The API client provides comprehensive error handling with the `MAAGIApiError` class:

```typescript
try {
  const result = await client.get('/api/users')
} catch (error) {
  if (error instanceof MAAGIApiError) {
    console.log('API Error:', error.message)
    console.log('Status Code:', error.status)
    console.log('Error Code:', error.code)
    console.log('Details:', error.details)
  }
}
```

## File Uploads

The API client includes built-in file upload functionality:

```typescript
import { uploadFiles } from '@/services/apiClient'

const files = [file1, file2] // File objects
const client = createApiClient()

await uploadFiles(client, '/upload', files, {
  allowedTypes: ['image/jpeg', 'image/png'],
  maxSize: 5 * 1024 * 1024, // 5MB
  onProgress: (progress) => {
    console.log(`Upload progress: ${progress.percentage}%`)
  }
})
```

## Creating Service Classes

When creating new API services, follow this pattern:

```typescript
import { createApiClient } from '@/services/apiClient'
import type { ApiResponse, PaginatedResponse } from '@/types/api'

class PropertyApiService {
  private client = createApiClient()

  async getProperties(filters?: PropertyFilters): Promise<PaginatedResponse<Property>> {
    const response = await this.client.get('/properties', { params: filters })
    return response.data
  }

  async createProperty(data: CreatePropertyRequest): Promise<ApiResponse<Property>> {
    const response = await this.client.post('/properties', data)
    return response.data
  }

  async updateProperty(id: string, data: UpdatePropertyRequest): Promise<ApiResponse<Property>> {
    const response = await this.client.put(`/properties/${id}`, data)
    return response.data
  }

  async deleteProperty(id: string): Promise<ApiResponse<void>> {
    const response = await this.client.delete(`/properties/${id}`)
    return response.data
  }
}

export const propertyApi = new PropertyApiService()
```

## Best Practices

1. **Always use TypeScript interfaces** for request/response data
2. **Handle errors gracefully** using try/catch blocks
3. **Use the auth store** for authentication state management
4. **Check permissions** before allowing user actions
5. **Initialize auth state** once at app startup
6. **Use standardized API client** for all HTTP requests
7. **Follow consistent naming conventions** for API service methods

## Testing

Unit tests are provided for both API client and authentication service. Run tests with:

```bash
npm run test:unit
```

Test files are located in:
- `/src/tests/unit/apiClient.test.ts`
- `/src/tests/unit/authApi.test.ts`

## Configuration

API client configuration can be customized through environment variables or the config object:

```typescript
const client = createApiClient({
  baseURL: process.env.VITE_API_BASE_URL || '/api/v1',
  timeout: 30000,
  retries: 3,
  retryDelay: 1000,
  enableLogging: process.env.NODE_ENV === 'development'
})
```

## Migration from Mock Data

When replacing mock data with real API calls:

1. Replace mock service methods with real API calls
2. Update interfaces to match backend response format
3. Add error handling for network failures
4. Test with both successful and error scenarios
5. Update unit tests to reflect new behavior

This completes the foundation for all future API integrations in the MAAGI system.