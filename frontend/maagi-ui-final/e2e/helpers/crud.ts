import { Page, expect, Response } from '@playwright/test'
import { expectToast } from './onboarding.js'

/**
 * Entity type definitions for routing and API endpoints
 */
export type EntityType =
  | 'properties'
  | 'owners'
  | 'renters'
  | 'prospects'
  | 'leases'
  | 'invoices'
  | 'documents'
  | 'maintenance-requests'
  | 'schedules'
  | 'templates'

/**
 * Entity route mappings
 */
const entityRoutes: Record<
  EntityType,
  { list: string; create: string; detail: (id: string) => string; edit: (id: string) => string }
> = {
  properties: {
    list: '/properties',
    create: '/properties/create',
    detail: (id: string) => `/properties/${id}`,
    edit: (id: string) => `/properties/${id}/edit`,
  },
  owners: {
    list: '/owner-management',
    create: '/owner-management/onboard',
    detail: (id: string) => `/owner-management/${id}`,
    edit: (id: string) => `/owner-management/${id}/edit`,
  },
  renters: {
    list: '/renter-management',
    create: '/renter-management/onboard',
    detail: (id: string) => `/renter-management/${id}`,
    edit: (id: string) => `/renter-management/${id}/edit`,
  },
  prospects: {
    list: '/prospect-management',
    create: '/prospect-management/create',
    detail: (id: string) => `/prospect-management/${id}`,
    edit: (id: string) => `/prospect-management/${id}/edit`,
  },
  leases: {
    list: '/lease-management',
    create: '/lease-management/create',
    detail: (id: string) => `/lease-management/${id}`,
    edit: (id: string) => `/lease-management/${id}/edit`,
  },
  invoices: {
    list: '/invoices',
    create: '/documents/generate/invoice',
    detail: (id: string) => `/documents/${id}`,
    edit: (id: string) => `/documents/${id}/edit`,
  },
  documents: {
    list: '/documents',
    create: '/documents/generate',
    detail: (id: string) => `/documents/${id}`,
    edit: (id: string) => `/documents/${id}/edit`,
  },
  'maintenance-requests': {
    list: '/maintenance/requests',
    create: '/maintenance/requests/create',
    detail: (id: string) => `/maintenance/requests/${id}`,
    edit: (id: string) => `/maintenance/requests/${id}/edit`,
  },
  schedules: {
    list: '/schedules',
    create: '/schedules/create',
    detail: (id: string) => `/schedules/${id}`,
    edit: (id: string) => `/schedules/${id}/edit`,
  },
  templates: {
    list: '/documents/templates',
    create: '/documents/templates/create',
    detail: (id: string) => `/documents/templates/${id}`,
    edit: (id: string) => `/documents/templates/${id}/edit`,
  },
}

/**
 * API endpoint mappings
 */
const apiEndpoints: Record<
  EntityType,
  {
    list: string
    create: string
    detail: (id: string) => string
    update: (id: string) => string
    delete: (id: string) => string
  }
> = {
  properties: {
    list: '/properties',
    create: '/properties',
    detail: (id: string) => `/properties/${id}`,
    update: (id: string) => `/properties/${id}`,
    delete: (id: string) => `/properties/${id}`,
  },
  owners: {
    list: '/owners',
    create: '/owners',
    detail: (id: string) => `/owners/${id}`,
    update: (id: string) => `/owners/${id}`,
    delete: (id: string) => `/owners/${id}`,
  },
  renters: {
    list: '/rental/renter-profiles',
    create: '/rental/renter-profiles',
    detail: (id: string) => `/rental/renter-profiles/${id}`,
    update: (id: string) => `/rental/renter-profiles/${id}`,
    delete: (id: string) => `/rental/renter-profiles/${id}`,
  },
  prospects: {
    list: '/rental/prospects',
    create: '/rental/prospects',
    detail: (id: string) => `/rental/prospects/${id}`,
    update: (id: string) => `/rental/prospects/${id}`,
    delete: (id: string) => `/rental/prospects/${id}`,
  },
  leases: {
    list: '/rental/leases',
    create: '/rental/leases',
    detail: (id: string) => `/rental/leases/${id}`,
    update: (id: string) => `/rental/leases/${id}`,
    delete: (id: string) => `/rental/leases/${id}`,
  },
  invoices: {
    list: '/documents',
    create: '/documents/generate',
    detail: (id: string) => `/documents/${id}`,
    update: (id: string) => `/documents/${id}`,
    delete: (id: string) => `/documents/${id}`,
  },
  documents: {
    list: '/documents',
    create: '/documents/generate',
    detail: (id: string) => `/documents/${id}`,
    update: (id: string) => `/documents/${id}`,
    delete: (id: string) => `/documents/${id}`,
  },
  'maintenance-requests': {
    list: '/maintenance/requests',
    create: '/maintenance/requests',
    detail: (id: string) => `/maintenance/requests/${id}`,
    update: (id: string) => `/maintenance/requests/${id}`,
    delete: (id: string) => `/maintenance/requests/${id}`,
  },
  schedules: {
    list: '/schedules',
    create: '/schedules',
    detail: (id: string) => `/schedules/${id}`,
    update: (id: string) => `/schedules/${id}`,
    delete: (id: string) => `/schedules/${id}`,
  },
  templates: {
    list: '/documents/templates',
    create: '/documents/templates',
    detail: (id: string) => `/documents/templates/${id}`,
    update: (id: string) => `/documents/templates/${id}`,
    delete: (id: string) => `/documents/templates/${id}`,
  },
}

/**
 * Navigate to entity list page
 */
export async function navigateToEntityList(page: Page, entityType: EntityType) {
  const route = entityRoutes[entityType].list
  await page.goto(route)
  await page.waitForLoadState('networkidle')
  await page.waitForTimeout(500)
}

/**
 * Navigate to entity create page
 */
export async function navigateToEntityCreate(page: Page, entityType: EntityType) {
  const route = entityRoutes[entityType].create
  await page.goto(route)
  await page.waitForLoadState('networkidle')
  await page.waitForTimeout(500)
}

/**
 * Navigate to entity detail page
 */
export async function navigateToEntityDetail(page: Page, entityType: EntityType, id: string) {
  const route = entityRoutes[entityType].detail(id)
  await page.goto(route)
  await page.waitForLoadState('networkidle')
  await page.waitForTimeout(500)
}

/**
 * Navigate to entity edit page
 */
export async function navigateToEntityEdit(page: Page, entityType: EntityType, id: string) {
  const route = entityRoutes[entityType].edit(id)
  await page.goto(route)
  await page.waitForLoadState('networkidle')
  await page.waitForTimeout(500)
}

/**
 * Wait for API response
 */
export async function waitForApiResponse(
  page: Page,
  endpoint: string,
  method: 'GET' | 'POST' | 'PUT' | 'DELETE' | 'PATCH' = 'GET',
  timeout: number = 15000,
): Promise<Response> {
  const response = await page.waitForResponse(
    (response) => {
      const url = response.url()
      const requestMethod = response.request().method()
      return url.includes(endpoint) && requestMethod === method
    },
    { timeout },
  )
  return response
}

/**
 * Validate API response structure and status
 */
export async function validateApiResponse(
  response: Response,
  expectedStatus: number,
  expectedFields?: string[],
): Promise<unknown> {
  const status = response.status()
  expect(status).toBe(expectedStatus)

  const body = await response.json().catch(() => ({}))

  if (expectedFields) {
    for (const field of expectedFields) {
      expect(body).toHaveProperty(field)
    }
  }

  return body
}

/**
 * Create entity and validate API response
 */
export async function createEntity(
  page: Page,
  entityType: EntityType,
  data: Record<string, unknown>,
  fillFormFn?: (page: Page, data: Record<string, unknown>) => Promise<void>,
): Promise<{ id: string; response: Response; body: unknown }> {
  const endpoint = apiEndpoints[entityType].create

  // Monitor API call
  const responsePromise = waitForApiResponse(page, endpoint, 'POST', 20000)

  // Navigate to create page
  await navigateToEntityCreate(page, entityType)

  // Fill form if function provided
  if (fillFormFn) {
    await fillFormFn(page, data)
  }

  // Submit form - button text varies by entity type
  const submitButton = page
    .locator(
      'button:has-text("Submit"), button:has-text("Create"), button:has-text("Save"), button:has-text("Generate"), button:has-text("Complete")',
    )
    .first()
  await submitButton.waitFor({ state: 'visible', timeout: 10000 })

  // Wait for button to be enabled (form validation)
  let attempts = 0
  while (attempts < 20 && !(await submitButton.isEnabled())) {
    await page.waitForTimeout(500)
    attempts++
  }

  if (await submitButton.isEnabled()) {
    await submitButton.click()
  } else {
    throw new Error('Submit button is disabled - form validation may be preventing submission')
  }

  // Wait for API response
  const response = await responsePromise
  const status = response.status()

  // If we get a 400, log the error for debugging
  if (status === 400) {
    const errorBody = await response.json().catch(() => ({}))
    console.error('❌ API returned 400 Bad Request:', JSON.stringify(errorBody, null, 2))
    throw new Error(`Property creation failed with 400: ${JSON.stringify(errorBody)}`)
  }

  const body = await validateApiResponse(response, 201, ['data'])

  // Extract ID from response - API might return data.property.id or data.id or just id
  const responseData = body as {
    data?: {
      id?: string
      property?: { id?: string }
    }
    id?: string
    property?: { id?: string }
  }

  // Try different response structures
  const id =
    responseData.data?.property?.id ||
    responseData.data?.id ||
    responseData.property?.id ||
    responseData.id ||
    ''

  if (!id) {
    console.error('❌ Response structure:', JSON.stringify(responseData, null, 2))
    throw new Error('Entity created but ID not found in response')
  }

  return { id, response, body }
}

/**
 * Read entity by ID and validate response
 */
export async function readEntity(
  page: Page,
  entityType: EntityType,
  id: string,
): Promise<{ response: Response; body: unknown }> {
  const endpoint = apiEndpoints[entityType].detail(id)

  // Monitor API call
  const responsePromise = waitForApiResponse(page, endpoint, 'GET', 10000)

  // Navigate to detail page
  await navigateToEntityDetail(page, entityType, id)

  // Wait for API response
  const response = await responsePromise
  const body = await validateApiResponse(response, 200, ['data'])

  return { response, body }
}

/**
 * List entities and validate response
 */
export async function listEntities(
  page: Page,
  entityType: EntityType,
  filters?: Record<string, unknown>,
): Promise<{ response: Response; body: unknown }> {
  const endpoint = apiEndpoints[entityType].list

  // Monitor API call
  const responsePromise = waitForApiResponse(page, endpoint, 'GET', 10000)

  // Navigate to list page
  await navigateToEntityList(page, entityType)

  // Apply filters if provided
  if (filters) {
    // Wait for filters to be available and apply them
    for (const [key, value] of Object.entries(filters)) {
      const filterInput = page
        .locator(`input[name="${key}"], input[id*="${key}"], select[name="${key}"]`)
        .first()
      if ((await filterInput.count()) > 0) {
        await filterInput.fill(String(value))
      }
    }
    // Wait for filtered results
    await page.waitForTimeout(1000)
  }

  // Wait for API response
  const response = await responsePromise
  const body = await validateApiResponse(response, 200)

  return { response, body }
}

/**
 * Update entity and validate response
 */
export async function updateEntity(
  page: Page,
  entityType: EntityType,
  id: string,
  data: Record<string, unknown>,
  fillFormFn?: (page: Page, data: Record<string, unknown>) => Promise<void>,
): Promise<{ response: Response; body: unknown }> {
  const endpoint = apiEndpoints[entityType].update(id)

  // Monitor API call
  const responsePromise = waitForApiResponse(page, endpoint, 'PUT', 20000)

  // Navigate to edit page
  await navigateToEntityEdit(page, entityType, id)

  // Wait for form to load
  await page.waitForTimeout(1000)

  // Fill form if function provided
  if (fillFormFn) {
    await fillFormFn(page, data)
  }

  // Submit form - button text varies by entity type
  // For owners, the button is "Save" with an icon
  const submitButton = page
    .locator(
      'button:has-text("Save"), button:has-text("Update"), button:has-text("Submit"), button:has-text("Complete"), button[type="submit"]',
    )
    .first()
  await submitButton.waitFor({ state: 'visible', timeout: 15000 })

  // Wait for button to be enabled (form validation)
  let attempts = 0
  while (attempts < 20 && !(await submitButton.isEnabled())) {
    await page.waitForTimeout(500)
    attempts++
  }

  if (await submitButton.isEnabled()) {
    await submitButton.click()
  } else {
    throw new Error('Submit button is disabled - form validation may be preventing submission')
  }

  // Wait for API response
  const response = await responsePromise
  const body = await validateApiResponse(response, 200, ['data'])

  return { response, body }
}

/**
 * Delete entity and validate response
 */
export async function deleteEntity(
  page: Page,
  entityType: EntityType,
  id: string,
  confirmDelete: boolean = true,
): Promise<{ response: Response; body: unknown }> {
  const endpoint = apiEndpoints[entityType].delete(id)

  // Monitor API call
  const responsePromise = waitForApiResponse(page, endpoint, 'DELETE', 10000)

  // Navigate to detail page
  await navigateToEntityDetail(page, entityType, id)

  // Wait for page to load
  await page.waitForTimeout(1000)

  // Find and click delete button
  const deleteButton = page.locator('button:has-text("Delete"), button:has-text("Remove")').first()
  await deleteButton.waitFor({ state: 'visible', timeout: 10000 })
  await deleteButton.click()

  // Handle confirmation dialog if present
  if (confirmDelete) {
    const confirmButton = page
      .locator('button:has-text("Confirm"), button:has-text("Delete"), button:has-text("Yes")')
      .first()
    if ((await confirmButton.count()) > 0) {
      await confirmButton.click()
    }
  }

  // Wait for API response
  const response = await responsePromise
  const body = await validateApiResponse(response, 200, [])

  return { response, body }
}

/**
 * Validate toast message
 */
export async function validateToastMessage(
  page: Page,
  message: string | RegExp,
  type: 'success' | 'error' | 'info' | 'warning' = 'success',
): Promise<void> {
  // Convert RegExp to string pattern for matching
  // Use a simple pattern that can match the toast text
  const messageStr =
    message instanceof RegExp
      ? message.toString().replace(/^\/|\/$/g, '') // Remove regex delimiters
      : message
  await expectToast(page, messageStr, type)
}

/**
 * Fill form input by various selectors
 */
export async function fillFormInput(
  page: Page,
  selector: string,
  value: string,
  options?: { clear?: boolean; type?: 'fill' | 'type' },
) {
  const input = page.locator(selector).first()
  await input.waitFor({ state: 'visible', timeout: 5000 })

  if (options?.clear) {
    await input.clear()
  }

  if (options?.type === 'type') {
    await input.type(value, { delay: 50 })
  } else {
    await input.fill(value)
  }
}

/**
 * Select dropdown option
 */
export async function selectDropdownOption(
  page: Page,
  selector: string,
  value: string | { label: string },
) {
  const select = page.locator(selector).first()
  await select.waitFor({ state: 'visible', timeout: 5000 })

  if (typeof value === 'string') {
    await select.selectOption(value)
  } else {
    await select.selectOption({ label: value.label })
  }
}

/**
 * Click button by text
 */
export async function clickButton(page: Page, text: string | RegExp) {
  const button = page.locator(`button:has-text("${text}")`).first()
  await button.waitFor({ state: 'visible', timeout: 5000 })
  await button.click()
  await page.waitForTimeout(300)
}

/**
 * Wait for entity to appear in list
 */
export async function waitForEntityInList(
  page: Page,
  entityType: EntityType,
  identifier: string,
  timeout: number = 10000,
) {
  await navigateToEntityList(page, entityType)

  // Wait for entity to appear (by ID, name, or other identifier)
  const entityLocator = page.locator(`text=${identifier}`).first()
  await entityLocator.waitFor({ state: 'visible', timeout })
}

/**
 * Get entity ID from list
 */
export async function getEntityIdFromList(
  page: Page,
  entityType: EntityType,
  identifier: string,
): Promise<string | null> {
  await navigateToEntityList(page, entityType)
  await page.waitForTimeout(1000)

  // Find the row containing the identifier
  const row = page.locator(`tr:has-text("${identifier}"), div:has-text("${identifier}")`).first()

  if ((await row.count()) === 0) {
    return null
  }

  // Try to extract ID from data attributes or href
  const id =
    (await row.getAttribute('data-id')) ||
    (await row
      .locator('a')
      .first()
      .getAttribute('href')
      ?.then((href) => {
        const match = href?.match(/\/([a-f0-9-]{36})/i)
        return match ? match[1] : null
      })) ||
    null

  return id
}
