/**
 * Unit Testing Utilities
 *
 * Common utilities and helpers for Vue component testing with Vitest
 */

import { mount, VueWrapper } from '@vue/test-utils'
import type { MountingOptions } from '@vue/test-utils'
import { createRouter, createWebHistory } from 'vue-router'
import type { Router } from 'vue-router'
// eslint-disable-next-line @typescript-eslint/ban-ts-comment
// @ts-ignore - i18next-vue doesn't export createI18n properly
import createI18n from 'i18next-vue'
import { createPinia } from 'pinia'
import type { Pinia } from 'pinia'
import type { Component } from 'vue'
import { vi } from 'vitest'
import en from '@/i18n/locales/en.json'
import fr from '@/i18n/locales/fr.json'

/**
 * Create a test router with minimal routes
 */
export function createTestRouter(): Router {
  return createRouter({
    history: createWebHistory(),
    routes: [
      {
        path: '/',
        name: 'home',
        component: { template: '<div>Home</div>' },
      },
      {
        path: '/owner-management',
        name: 'owner-management',
        component: { template: '<div>Owner Management</div>' },
      },
      {
        path: '/owner-management/:id',
        name: 'owner-detail',
        component: { template: '<div>Owner Detail</div>' },
      },
    ],
  })
}

/**
 * Create a test i18n instance
 */
export function createTestI18n() {
  // @ts-ignore - i18next-vue export issue
  return createI18n({
    lng: 'en',
    fallbackLng: 'en',
    resources: {
      en: { translation: en },
      fr: { translation: fr },
    },
  } as any)
}

/**
 * Create a test Pinia instance
 */
export function createTestPinia(): Pinia {
  return createPinia()
}

/**
 * Mount a component with all necessary plugins and utilities
 */
export function mountWithPlugins<T extends Component>(
  component: T,
  options?: MountingOptions<any>,
): VueWrapper<any> {
  const router = createTestRouter()
  const pinia = createTestPinia()
  const i18n = createTestI18n()

  const mountOptions: any = {
    global: {
      plugins: [router, pinia, i18n],
      ...options?.global,
    },
    ...(options ? { ...options, slots: options.slots } : {}),
  }
  return mount(component, mountOptions)
}

/**
 * Wait for async operations to complete
 */
export function waitFor(ms: number = 0): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

/**
 * Wait for Vue's next tick
 */
export async function waitForNextTick(wrapper?: VueWrapper<any>): Promise<void> {
  if (wrapper) {
    await wrapper.vm.$nextTick()
  } else {
    await new Promise((resolve) => {
      setTimeout(resolve, 0)
    })
  }
}

/**
 * Mock router push/back methods
 */
export function createMockRouter() {
  return {
    push: vi.fn(),
    replace: vi.fn(),
    back: vi.fn(),
    forward: vi.fn(),
    go: vi.fn(),
    currentRoute: {
      value: {
        path: '/',
        name: 'home',
        params: {},
        query: {},
      },
    },
  }
}

/**
 * Mock API responses
 */
export function createMockApiResponse<T>(data: T, status: number = 200) {
  return {
    data: {
      success: status >= 200 && status < 300,
      data,
    },
    status,
    statusText: status >= 200 && status < 300 ? 'OK' : 'Error',
    headers: {},
    config: {},
  }
}

/**
 * Mock API error
 */
export function createMockApiError(message: string, status: number = 400) {
  const error: any = new Error(message)
  error.response = {
    data: {
      success: false,
      message,
      code: 'ERROR',
    },
    status,
    statusText: 'Error',
    headers: {},
  }
  return error
}

/**
 * Common test props factory
 */
export function createTestProps<T extends Record<string, any>>(
  defaults: Partial<T>,
  overrides?: Partial<T>,
): T {
  return { ...defaults, ...overrides } as T
}
