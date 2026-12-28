import { describe, expect, it } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import Router from '@/router'
import { HTTPError } from '@/services/http'
import { commonStore } from '@/stores/commonStore'
import { tagStore } from '@/stores/tagStore'
import { eventBus } from '@/utils/eventBus'
import Component from './TagScreen.vue'

describe('tagScreen.vue', () => {
  const h = createHarness()

  const page = <T>(items: T[]) => ({ items, nextCursor: null })

  const renderComponent = async (
    songs: Song[],
    albums: Album[],
    artists: Artist[],
    podcasts: Podcast[] = [],
    stations: RadioStation[] = [],
  ) => {
    const tag = h.factory('tag').make()
    tagStore.state.tags = [tag]
    h.mock(tagStore, 'paginateSongs').mockResolvedValue(page(songs))
    h.mock(tagStore, 'paginateAlbums').mockResolvedValue(page(albums))
    const artistsMock = h.mock(tagStore, 'paginateArtists').mockResolvedValue(page(artists))
    h.mock(tagStore, 'paginatePodcasts').mockResolvedValue(page(podcasts))
    h.mock(tagStore, 'paginateRadioStations').mockResolvedValue(page(stations))

    h.visit(`tags/${tag.id}`).render(Component, {
      global: {
        stubs: {
          PlayableExcerptResultsBlock: h.stub('tagged-songs'),
          AlbumExcerptResultsBlock: h.stub('tagged-albums'),
          ArtistExcerptResultsBlock: h.stub('tagged-artists'),
          PodcastExcerptResultsBlock: h.stub('tagged-podcasts'),
          RadioStationExcerptResultsBlock: h.stub('tagged-radio-stations'),
        },
      },
    })

    await waitFor(() => expect(artistsMock).toHaveBeenCalledWith(tag.id, ''))
    await h.tick(2)
  }

  it('shows only the groups with tagged items', async () => {
    await renderComponent(h.factory('song').make(2), [], [h.factory('artist').make()])

    screen.getByTestId('tagged-songs')
    screen.getByTestId('tagged-artists')
    expect(screen.queryByTestId('tagged-albums')).toBeNull()
  })

  it('shows the tagged podcasts and radio stations', async () => {
    await renderComponent([], [], [], [h.factory('podcast').make()], [h.factory('radio-station').make()])

    screen.getByTestId('tagged-podcasts')
    screen.getByTestId('tagged-radio-stations')
  })

  it('skips podcasts and radio stations when those are turned off', async () => {
    commonStore.state.uses_podcasts = false
    commonStore.state.uses_radio = false

    try {
      await renderComponent([h.factory('song').make()], [], [])

      expect(tagStore.paginatePodcasts).not.toHaveBeenCalled()
      expect(tagStore.paginateRadioStations).not.toHaveBeenCalled()
    } finally {
      commonStore.state.uses_podcasts = true
      commonStore.state.uses_radio = true
    }
  })

  it('shows the empty state when nothing is tagged', async () => {
    await renderComponent([], [], [])

    screen.getByTestId('screen-empty-state')
  })

  it("drops the previous tag's items when another tag fails to load", async () => {
    const [tag, other] = h.factory('tag').make(2)
    tagStore.state.tags = [tag, other]
    h.mock(tagStore, 'paginateSongs')
      .mockResolvedValueOnce(page(h.factory('song').make(2)))
      .mockRejectedValue(
        new HTTPError(new Response(null, { status: 404 }), new Request('http://test/api/tags'), {} as any),
      )
    h.mock(tagStore, 'paginateAlbums').mockResolvedValue(page([]))
    h.mock(tagStore, 'paginateArtists').mockResolvedValue(page([]))
    h.mock(tagStore, 'paginatePodcasts').mockResolvedValue(page([]))
    h.mock(tagStore, 'paginateRadioStations').mockResolvedValue(page([]))
    h.mock(h.router, 'triggerNotFound')

    h.visit(`tags/${tag.id}`).render(Component)
    await waitFor(() => screen.getByTestId('tagged-songs'))

    h.visit(`tags/${other.id}`)

    await waitFor(() => screen.getByTestId('screen-empty-state'))
  })

  it('goes to the tag list once its tag is gone', async () => {
    const goMock = h.mock(Router, 'go')
    await renderComponent([], [], [])

    tagStore.state.tags = []
    eventBus.emit('TAGS_UPDATED')

    await waitFor(() => expect(goMock).toHaveBeenCalledWith(Router.url('tags.index')))
  })

  it("shows the not-found screen for someone else's tag", async () => {
    const notFoundMock = h.mock(h.router, 'triggerNotFound')
    const tag = h.factory('tag').make()
    tagStore.state.tags = [tag]
    h.mock(tagStore, 'paginateSongs').mockRejectedValue(
      new HTTPError(new Response(null, { status: 403 }), new Request('http://test/api/tags'), {} as any),
    )
    h.mock(tagStore, 'paginateAlbums').mockResolvedValue(page([]))
    h.mock(tagStore, 'paginateArtists').mockResolvedValue(page([]))

    h.visit(`tags/${tag.id}`).render(Component)

    await waitFor(() => expect(notFoundMock).toHaveBeenCalled())
  })
})
