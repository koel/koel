import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { overviewStore } from '@/stores/overviewStore'
import Component from './NearbyEvents.vue'

describe('nearbyEvents.vue', () => {
  const h = createHarness()

  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('shows a skeleton while loading', () => {
    h.mock(overviewStore, 'fetchNearbyEvents').mockReturnValue(new Promise(() => {}))

    h.render(Component)

    screen.getByRole('status')
  })

  it('renders the events', async () => {
    h.mock(overviewStore, 'fetchNearbyEvents').mockResolvedValue({
      events: h.factory('artist-live-event').make(3),
      checking: false,
    })

    h.render(Component)

    await waitFor(() => expect(screen.getAllByRole('listitem')).toHaveLength(3))
  })

  it('keeps the section without events', async () => {
    h.mock(overviewStore, 'fetchNearbyEvents').mockResolvedValue({ events: [], checking: false })

    h.render(Component)

    await waitFor(() => expect(screen.queryByRole('status')).toBeNull())
    screen.getByRole('heading')
    expect(screen.queryByRole('link')).toBeNull()
  })

  it('keeps the skeleton and checks again while events are being looked up', async () => {
    const fetchMock = h
      .mock(overviewStore, 'fetchNearbyEvents')
      .mockResolvedValueOnce({ events: [], checking: true })
      .mockResolvedValueOnce({ events: h.factory('artist-live-event').make(2), checking: true })
      .mockResolvedValueOnce({ events: h.factory('artist-live-event').make(3), checking: false })

    h.render(Component)

    await vi.advanceTimersByTimeAsync(0)
    screen.getByRole('status')

    await vi.advanceTimersByTimeAsync(3_000)
    expect(screen.getAllByRole('listitem')).toHaveLength(2)

    await vi.advanceTimersByTimeAsync(3_000)
    expect(screen.getAllByRole('listitem')).toHaveLength(3)

    await vi.advanceTimersByTimeAsync(9_000)
    expect(fetchMock).toHaveBeenCalledTimes(3)
  })

  it('stops checking once unmounted', async () => {
    const fetchMock = h.mock(overviewStore, 'fetchNearbyEvents').mockResolvedValue({ events: [], checking: true })

    const { unmount } = h.render(Component)

    await vi.advanceTimersByTimeAsync(0)
    unmount()
    await vi.advanceTimersByTimeAsync(9_000)

    expect(fetchMock).toHaveBeenCalledOnce()
  })
})
