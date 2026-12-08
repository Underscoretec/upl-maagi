import { QueryClient } from '@tanstack/vue-query'

import { isApiError } from '@/lib/api'

/**
 * The one TanStack Query client (docs/DEVELOPMENT_GUIDE.md §8): server data
 * lives here, never copied into Pinia. Cleared on sign-out (features/auth/session.ts).
 */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      // Lists change often but not by the second: moving between pages does not refetch.
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      // A 4xx will not fix itself (forbidden, not found…); retry network and server errors only.
      retry: (failureCount, error) =>
        failureCount < 2 && !(isApiError(error) && error.status >= 400 && error.status < 500),
    },
  },
})
