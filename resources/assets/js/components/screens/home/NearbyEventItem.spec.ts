import { describe, expect, it } from 'vite-plus/test'
import { screen } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import Component from './NearbyEventItem.vue'

describe('nearbyEventItem.vue', () => {
  const h = createHarness()

  it('links to the event page', () => {
    const event = h.factory('artist-live-event').make()

    h.render(Component, { props: { event } })

    expect(screen.getByRole('link').getAttribute('href')).toBe(event.url)
    expect(screen.getByRole('link').getAttribute('target')).toBe('_blank')
  })

  it('shows the event image', () => {
    const event = h.factory('artist-live-event').make()

    const { container } = h.render(Component, { props: { event } })

    expect(container.querySelector('img')?.getAttribute('src')).toBe(event.image)
  })

  it('shows a placeholder without an image', () => {
    const event = h.factory('artist-live-event').make({ image: '' })

    const { container } = h.render(Component, { props: { event } })

    expect(container.querySelector('img')).toBeNull()
  })
})
