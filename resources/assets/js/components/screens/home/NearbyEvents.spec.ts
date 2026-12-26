import { describe, expect, it } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { overviewStore } from '@/stores/overviewStore'
import Component from './NearbyEvents.vue'

describe('nearbyEvents.vue', () => {
  const h = createHarness()

  it('shows a skeleton while loading', () => {
    h.mock(overviewStore, 'fetchNearbyEvents').mockReturnValue(new Promise(() => {}))

    h.render(Component)

    screen.getByRole('status')
  })

  it('renders the events', async () => {
    h.mock(overviewStore, 'fetchNearbyEvents').mockResolvedValue(h.factory('artist-live-event').make(3))

    h.render(Component)

    await waitFor(() => expect(screen.getAllByRole('link')).toHaveLength(3))
  })

  it('keeps the section without events', async () => {
    h.mock(overviewStore, 'fetchNearbyEvents').mockResolvedValue([])

    h.render(Component)

    await waitFor(() => expect(screen.queryByRole('status')).toBeNull())
    screen.getByRole('heading')
    expect(screen.queryByRole('link')).toBeNull()
  })
})
