import { describe, expect, it } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import Router from '@/router'
import { tagStore, type TaggedItems } from '@/stores/tagStore'
import { eventBus } from '@/utils/eventBus'
import Component from './TagScreen.vue'

describe('tagScreen.vue', () => {
  const h = createHarness()

  const renderComponent = async (items: TaggedItems) => {
    const tag = h.factory('tag').make()
    tagStore.state.tags = [tag]
    const fetchMock = h.mock(tagStore, 'fetchItems').mockResolvedValue(items)

    h.visit(`tags/${tag.id}`).render(Component, {
      global: {
        stubs: {
          PlayableExcerptResultsBlock: h.stub('tagged-songs'),
          AlbumExcerptResultsBlock: h.stub('tagged-albums'),
          ArtistExcerptResultsBlock: h.stub('tagged-artists'),
        },
      },
    })

    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith(tag.id))

    return { tag }
  }

  it('shows only the parts with tagged items', async () => {
    await renderComponent({ songs: h.factory('song').make(2), albums: [], artists: [h.factory('artist').make()] })

    await waitFor(() => {
      screen.getByTestId('tagged-songs')
      screen.getByTestId('tagged-artists')
      expect(screen.queryByTestId('tagged-albums')).toBeNull()
    })
  })

  it('shows the empty state when nothing is tagged', async () => {
    await renderComponent({ songs: [], albums: [], artists: [] })

    await waitFor(() => screen.getByTestId('screen-empty-state'))
  })

  it('goes to the tag list once its tag is gone', async () => {
    const goMock = h.mock(Router, 'go')
    await renderComponent({ songs: [], albums: [], artists: [] })

    tagStore.state.tags = []
    eventBus.emit('TAGS_UPDATED')

    await waitFor(() => expect(goMock).toHaveBeenCalledWith(Router.url('tags.index')))
  })
})
