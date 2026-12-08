import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'

import RouteProgress from '../components/RouteProgress.vue'
import { navigating, trackNavigation } from '../router/progress'

afterEach(() => {
  navigating.value = false
  vi.useRealTimers()
})

describe('navigation tracking', () => {
  it('is busy from the start of a page change until it lands, even behind a slow guard', async () => {
    let release!: () => void
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/', component: { template: '<p>home</p>' } },
        { path: '/slow', component: { template: '<p>slow</p>' } },
      ],
    })
    trackNavigation(router)
    // Registered after, like the access guard: the tracker must already be busy while it waits.
    router.beforeEach((to) =>
      to.path === '/slow' ? new Promise<void>((resolve) => (release = resolve)) : undefined,
    )
    await router.push('/')
    expect(navigating.value).toBe(false)

    const done = router.push('/slow')
    await vi.waitFor(() => expect(release).toBeTypeOf('function'))
    expect(navigating.value).toBe(true)

    release()
    await done
    expect(navigating.value).toBe(false)
  })
})

describe('progress bar', () => {
  const stateOf = (wrapper: ReturnType<typeof mount>) =>
    wrapper.get('[data-testid="route-progress"]').attributes('data-state')

  it('shows only for page changes slower than 200 ms, then fades out', async () => {
    vi.useFakeTimers()
    const wrapper = mount(RouteProgress)

    navigating.value = true
    await nextTick()
    vi.advanceTimersByTime(199)
    await nextTick()
    expect(stateOf(wrapper)).toBe('idle')

    vi.advanceTimersByTime(1)
    await nextTick()
    expect(stateOf(wrapper)).toBe('loading')

    navigating.value = false
    await nextTick()
    expect(stateOf(wrapper)).toBe('done')
    vi.advanceTimersByTime(300)
    await nextTick()
    expect(stateOf(wrapper)).toBe('idle')
  })

  it('never appears for a fast page change', async () => {
    vi.useFakeTimers()
    const wrapper = mount(RouteProgress)

    navigating.value = true
    await nextTick()
    vi.advanceTimersByTime(120)
    navigating.value = false
    await nextTick()
    vi.advanceTimersByTime(1000)
    await nextTick()
    expect(stateOf(wrapper)).toBe('idle')
  })
})
