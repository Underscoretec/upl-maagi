/** Health status as returned by GET {base}/health (e.g. /v2/health). */
export interface HealthStatus {
  status?: 'healthy' | 'unhealthy' | 'degraded'
  [key: string]: unknown
}

class SystemOverviewApiService {
  /**
   * Get platform health. Health is at {baseURL}/health (e.g. /v2/health when server base is /v2).
   * Uses fetch so we can call the correct path; see docs/RENTAL_API_FRONTEND_FLOWS_AUDIT.md.
   */
  async getHealth(): Promise<HealthStatus> {
    return getHealthNoAuth()
  }
}

/** Health is at {baseURL}/health (e.g. /v2/health when server base is /v2). */
async function getHealthNoAuth(): Promise<HealthStatus> {
  const baseURL =
    import.meta.env.VITE_API_URL ||
    import.meta.env.VITE_API_BASE_URL ||
    '/api/v1'
  const base = typeof baseURL === 'string' ? baseURL.replace(/\/?$/, '') : ''
  const healthUrl = base ? `${base}/health` : '/health'
  try {
    const res = await fetch(healthUrl, { method: 'GET', credentials: 'include' })
    const data = await res.json().catch(() => ({}))
    return { ...data, status: res.ok ? (data.status ?? 'healthy') : 'unhealthy' }
  } catch {
    return { status: 'unhealthy' }
  }
}

export const systemOverviewApi = new SystemOverviewApiService()
export { getHealthNoAuth }
