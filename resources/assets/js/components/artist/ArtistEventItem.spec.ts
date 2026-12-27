import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { screen } from '@testing-library/vue'
import ArtistEventItem from './ArtistEventItem.vue'

describe('artistEvent.vue', () => {
  const h = createHarness()

  const renderComponent = (event?: LiveEvent) => {
    event = event ?? h.factory('live-event').make()

    const rendered = h.render(ArtistEventItem, {
      props: {
        event,
      },
    })

    return {
      ...rendered,
      event,
    }
  }

  it('renders', () => {
    renderComponent(
      h.factory('live-event').make({
        id: 'foo',
        name: 'Metalfest',
        url: 'https://www.metalfest.com/tix',
        image: 'https://www.metalfest.com/tix/logo.png',
        dates: {
          start: 'Sat, 1 Jan 2022, 12:00',
          end: 'Sat, 1 Jan 2022, 13:00',
        },
        venue: {
          name: 'Backstage',
          url: 'https://www.metalfest.com/venue/backstage',
          city: 'Munich',
          country: 'Germany',
        },
      }),
    )

    screen.getByText('Metalfest')
    expect(screen.getByRole('link').getAttribute('href')).toBe('https://www.metalfest.com/tix')
  })

  it('renders an event without a start date', () => {
    const { event } = renderComponent(h.factory('live-event').make({ dates: { start: null, end: null } }))

    expect(screen.getByRole('link').getAttribute('href')).toBe(event.url)
  })
})
