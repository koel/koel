import { describe, expect, it } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { defineComponent } from 'vue'
import { createHarness } from '@/__tests__/TestHarness'
import { eventBus } from '@/utils/eventBus'
import { searchStore } from '@/stores/searchStore'
import { commonStore } from '@/stores/commonStore'
import { usePageTitle } from '@/composables/usePageTitle'
import Component from './SearchExcerptsScreen.vue'

describe('searchExcerptsScreen.vue', () => {
  const h = createHarness({
    beforeEach: () => {
      searchStore.state.keywords = ''
      searchStore.state.excerpt.lyrics_matches = []
    },
  })

  it('executes searching when the search keyword is changed', async () => {
    const mock = h.mock(searchStore, 'excerptSearch')
    h.render(Component)

    eventBus.emit('SEARCH_KEYWORDS_CHANGED', 'search me')

    await waitFor(() => expect(mock).toHaveBeenCalledWith('search me'))
  })

  it.each([
    ['ALBUM_MERGED', () => eventBus.emit('ALBUM_MERGED', h.factory('album').make(), h.factory('album').make())],
    ['ARTIST_MERGED', () => eventBus.emit('ARTIST_MERGED', h.factory('artist').make(), h.factory('artist').make())],
  ])('searches again after %s so the merged-away item disappears', async (_, emitMerge) => {
    const mock = h.mock(searchStore, 'excerptSearch')
    h.render(Component)
    eventBus.emit('SEARCH_KEYWORDS_CHANGED', 'beatles')
    await waitFor(() => expect(mock).toHaveBeenCalledOnce())

    emitMerge()

    await waitFor(() => expect(mock).toHaveBeenCalledTimes(2))
    expect(mock).toHaveBeenLastCalledWith('beatles')
  })

  it.each([
    ['searches again', { album_ids: ['album-id'], artist_ids: [], genre_ids: [] }, 2],
    ['does not search again', { album_ids: [], artist_ids: [], genre_ids: [] }, 1],
  ])('%s after a song update depending on whether albums or artists were removed', async (_, removed, calls) => {
    const mock = h.mock(searchStore, 'excerptSearch')
    h.render(Component)
    eventBus.emit('SEARCH_KEYWORDS_CHANGED', 'beatles')
    await waitFor(() => expect(mock).toHaveBeenCalledOnce())

    eventBus.emit('SONGS_UPDATED', { songs: [], albums: [], artists: [], removed })
    await h.tick()

    expect(mock).toHaveBeenCalledTimes(calls)
  })

  it('searches for keywords typed before the screen was first opened', async () => {
    const mock = h.mock(searchStore, 'excerptSearch')
    searchStore.state.keywords = 'beatles'

    h.render(Component)

    await waitFor(() => expect(mock).toHaveBeenCalledWith('beatles'))
  })

  it('keeps showing the loading state while the latest search is pending', async () => {
    let resolveEarlierSearch: () => void = () => {}

    h.mock(searchStore, 'excerptSearch')
      .mockReturnValueOnce(new Promise<void>(resolve => (resolveEarlierSearch = resolve)))
      .mockReturnValueOnce(new Promise<void>(() => {}))

    h.render(Component)

    eventBus.emit('SEARCH_KEYWORDS_CHANGED', 'foo')
    eventBus.emit('SEARCH_KEYWORDS_CHANGED', 'foobar')
    await waitFor(() => screen.getByRole('status'))

    resolveEarlierSearch()
    await h.tick()

    screen.getByRole('status')
  })

  it('puts the search terms in the page title', async () => {
    h.mock(searchStore, 'excerptSearch')
    const DocumentTitle = defineComponent({ setup: () => usePageTitle().syncDocumentTitle(), template: '<div />' })
    h.visit('/search')
    h.render(DocumentTitle)
    h.render(Component)

    eventBus.emit('SEARCH_KEYWORDS_CHANGED', 'Dio')

    await waitFor(() => expect(document.title).toBe('Dio – Koel'))
  })

  it.each([
    [true, true],
    [false, false],
  ])('shows podcast and radio results only when those are enabled (%s)', async (usesPodcasts, usesRadio) => {
    h.mock(searchStore, 'excerptSearch')
    commonStore.state.uses_podcasts = usesPodcasts
    commonStore.state.uses_radio = usesRadio
    h.render(Component)

    eventBus.emit('SEARCH_KEYWORDS_CHANGED', 'foo')
    await waitFor(() => screen.getByTestId('playable-excerpts'))

    expect(Boolean(screen.queryByTestId('podcast-excerpts'))).toBe(usesPodcasts)
    expect(Boolean(screen.queryByTestId('radio-station-excerpts'))).toBe(usesRadio)
  })

  it('shows the lyrics block only when something is found in lyrics', async () => {
    const song = h.factory('song').make()
    h.mock(searchStore, 'excerptSearch')
      .mockResolvedValueOnce(undefined)
      .mockImplementationOnce(async () => {
        searchStore.state.excerpt.lyrics_matches = [{ song, line: 'Mary had a little lamb' }]
      })
    h.render(Component)

    eventBus.emit('SEARCH_KEYWORDS_CHANGED', 'mary')
    await waitFor(() => screen.getByTestId('playable-excerpts'))
    expect(screen.queryByTestId('lyrics-excerpts')).toBeNull()

    eventBus.emit('SEARCH_KEYWORDS_CHANGED', 'mary had')
    await waitFor(() => screen.getByTestId('lyrics-excerpts'))
  })

  it('searches again when a song found in lyrics is deleted', async () => {
    const song = h.factory('song').make()
    const mock = h.mock(searchStore, 'excerptSearch')
    searchStore.state.excerpt.lyrics_matches = [{ song, line: 'Mary had a little lamb' }]
    h.render(Component)
    eventBus.emit('SEARCH_KEYWORDS_CHANGED', 'mary had')
    await waitFor(() => expect(mock).toHaveBeenCalledOnce())

    eventBus.emit('SONGS_DELETED', [song])

    await waitFor(() => expect(mock).toHaveBeenCalledTimes(2))
  })
})
