import { screen, waitFor } from '@testing-library/vue'
import { describe, expect, it } from 'vite-plus/test'
import { orderBy } from 'lodash-es'
import { createHarness } from '@/__tests__/TestHarness'
import { queueStore } from '@/stores/queueStore'
import { playableStore } from '@/stores/playableStore'
import { playbackService } from '@/services/QueuePlaybackService'
import Component from './AlbumOrArtistThumbnail.vue'

describe('albumOrArtistThumbnail.vue', () => {
  const h = createHarness()

  const renderForAlbum = () => {
    const album = h.factory('album').make({
      name: 'IV',
      cover: 'https://test/album.jpg',
    })

    const rendered = h.render(Component, {
      props: {
        entity: album,
      },
    })

    return {
      ...rendered,
      album,
    }
  }

  const renderForArtist = () => {
    const artist = h.factory('artist').make({
      name: 'Led Zeppelin',
      image: 'https://test/blimp.jpg',
    })

    const rendered = h.render(Component, {
      props: {
        entity: artist,
      },
    })

    return {
      ...rendered,
      artist,
    }
  }

  it('shows the album cover', () => {
    const { album } = renderForAlbum()

    expect(screen.getByRole('img').getAttribute('src')).toBe(album.cover)
  })

  it('shows the small album cover in the small size', () => {
    const album = h.factory('album').make({
      cover: 'https://test/album.jpg',
      small_cover: 'https://test/album-small.jpg',
    })

    h.render(Component, {
      props: {
        entity: album,
        size: 'sm',
      },
    })

    expect(screen.getByRole('img').getAttribute('src')).toBe(album.small_cover)
  })

  it('shows the artist image', () => {
    const { artist } = renderForArtist()

    expect(screen.getByRole('img').getAttribute('src')).toBe(artist.image)
  })

  it('plays album', async () => {
    h.createAudioPlayer()

    const songs = h.factory('song').make(10)
    const fetchMock = h.mock(playableStore, 'fetchSongsForAlbum').mockResolvedValue(songs)
    const playMock = h.mock(playbackService, 'queueAndPlay')
    const { album } = renderForAlbum()

    await h.user.click(screen.getByRole('button'))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(album)
      expect(playMock).toHaveBeenCalledWith(songs)
    })
  })

  it('queues album', async () => {
    h.createAudioPlayer()

    const songs = h.factory('song').make(10)
    const fetchMock = h.mock(playableStore, 'fetchSongsForAlbum').mockResolvedValue(songs)
    const queueMock = h.mock(queueStore, 'queue')
    const { album } = renderForAlbum()

    await h.user.keyboard('{Alt>}')
    await h.user.click(screen.getByRole('button'))
    await h.user.keyboard('{/Alt}')

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(album)
      expect(queueMock).toHaveBeenCalledWith(orderBy(songs, ['disc', 'track']))
    })
  })

  it('plays artist', async () => {
    h.createAudioPlayer()

    const songs = h.factory('song').make(10)
    const fetchMock = h.mock(playableStore, 'fetchSongsForArtist').mockResolvedValue(songs)
    const playMock = h.mock(playbackService, 'queueAndPlay')
    const { artist } = renderForArtist()

    await h.user.click(screen.getByRole('button'))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(artist)
      expect(playMock).toHaveBeenCalledWith(songs)
    })
  })

  it('queues artist', async () => {
    const songs = h.factory('song').make(10)
    const fetchMock = h.mock(playableStore, 'fetchSongsForArtist').mockResolvedValue(songs)
    const queueMock = h.mock(queueStore, 'queue')
    const { artist } = renderForArtist()

    await h.user.keyboard('{Alt>}')
    await h.user.click(screen.getByRole('button'))
    await h.user.keyboard('{/Alt}')

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(artist)
      expect(queueMock).toHaveBeenCalledWith(orderBy(songs, ['album_id', 'disc', 'track']))
    })
  })
})
