import { describe, expect, it } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import Router from '@/router'
import { tagStore } from '@/stores/tagStore'
import { eventBus } from '@/utils/eventBus'
import Component from './TagScreen.vue'

describe('tagScreen.vue', () => {
  const h = createHarness()

  const page = <T>(items: T[]) => ({ items, nextCursor: null })

  const renderComponent = async (songs: Song[], albums: Album[], artists: Artist[]) => {
    const tag = h.factory('tag').make()
    tagStore.state.tags = [tag]
    h.mock(tagStore, 'paginateSongs').mockResolvedValue(page(songs))
    h.mock(tagStore, 'paginateAlbums').mockResolvedValue(page(albums))
    const artistsMock = h.mock(tagStore, 'paginateArtists').mockResolvedValue(page(artists))

    h.visit(`tags/${tag.id}`).render(Component, {
      global: {
        stubs: {
          PlayableExcerptResultsBlock: h.stub('tagged-songs'),
          AlbumExcerptResultsBlock: h.stub('tagged-albums'),
          ArtistExcerptResultsBlock: h.stub('tagged-artists'),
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

  it('shows the empty state when nothing is tagged', async () => {
    await renderComponent([], [], [])

    screen.getByTestId('screen-empty-state')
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
    h.mock(tagStore, 'paginateSongs').mockRejectedValue({ status: 403 })
    h.mock(tagStore, 'paginateAlbums').mockResolvedValue(page([]))
    h.mock(tagStore, 'paginateArtists').mockResolvedValue(page([]))

    h.visit(`tags/${tag.id}`).render(Component)

    await waitFor(() => expect(notFoundMock).toHaveBeenCalled())
  })
})
