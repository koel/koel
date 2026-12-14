import { describe, expect, it } from 'vite-plus/test'
import { screen } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { playbackService } from '@/services/QueuePlaybackService'
import { playlistRadioService } from '@/services/playlistRadioService'
import { playableStore } from '@/stores/playableStore'
import { queueStore } from '@/stores/queueStore'
import Router from '@/router'
import Component from './GenreContextMenu.vue'

describe('genreContextMenu.vue', () => {
  const h = createHarness({
    beforeEach: () => {
      h.mock(playlistRadioService, 'fetchLink').mockResolvedValue(null)
    },
  })

  const renderComponent = async (genre?: Genre) => {
    genre =
      genre ||
      h.factory('genre').make({
        name: 'Classical',
      })

    const rendered = h.render(Component, {
      props: {
        genre,
      },
    })

    return {
      ...rendered,
      genre,
    }
  }

  it('plays all', async () => {
    h.createAudioPlayer()

    const songs = h.factory('song').make(10)
    const fetchMock = h.mock(playableStore, 'fetchSongsByGenre').mockResolvedValue(songs)
    const playMock = h.mock(playbackService, 'queueAndPlay')
    const goMock = h.mock(Router, 'go')

    const { genre } = await renderComponent()
    await h.user.click(screen.getByText('Play'))
    await h.tick()

    expect(fetchMock).toHaveBeenCalledWith(genre, false)
    expect(playMock).toHaveBeenCalledWith(songs, false)
    expect(goMock).toHaveBeenCalledWith(Router.url('queue'))
  })

  it('shuffles all', async () => {
    h.createAudioPlayer()

    const songs = h.factory('song').make(10)
    const fetchMock = h.mock(playableStore, 'fetchSongsByGenre').mockResolvedValue(songs)
    const playMock = h.mock(playbackService, 'queueAndPlay')
    const goMock = h.mock(Router, 'go')

    const { genre } = await renderComponent()
    await h.user.click(screen.getByText('Shuffle'))
    await h.tick()

    expect(fetchMock).toHaveBeenCalledWith(genre, true)
    expect(playMock).toHaveBeenCalledWith(songs, false)
    expect(goMock).toHaveBeenCalledWith(Router.url('queue'))
  })

  it('adds to queue', async () => {
    const songs = h.factory('song').make(10)
    const fetchMock = h.mock(playableStore, 'fetchSongsByGenre').mockResolvedValue(songs)
    const queueMock = h.mock(queueStore, 'queue')

    const { genre } = await renderComponent()
    await h.user.click(screen.getByText('Add to Queue'))
    await h.tick()

    expect(fetchMock).toHaveBeenCalledWith(genre)
    expect(queueMock).toHaveBeenCalledWith(songs)
  })

  it('offers a radio of the genre', async () => {
    const { genre } = await renderComponent()

    expect(playlistRadioService.fetchLink).toHaveBeenCalledWith(genre)
  })

  it('has no radio for songs without a genre', async () => {
    await renderComponent(h.factory('genre').make({ id: 'no-genre', name: '' }))

    expect(playlistRadioService.fetchLink).not.toHaveBeenCalled()
  })
})
