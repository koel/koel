import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { http } from '@/services/http'
import { playlistRadioService as service } from './playlistRadioService'

describe('playlistRadioService', () => {
  const h = createHarness({
    beforeEach: () => (service.state.links = {}),
  })

  it('fetches the link and remembers whether the playlist is on air', async () => {
    const playlist = h.factory('playlist').make()
    const getMock = h.mock(http, 'get').mockResolvedValue({ url: 'https://koel.test/radio/abc/stream.mp3' })

    expect(service.hasFetchedLink(playlist)).toBe(false)
    expect(await service.fetchLink(playlist)).toBe('https://koel.test/radio/abc/stream.mp3')
    expect(getMock).toHaveBeenCalledWith(`playlists/${playlist.id}/radio`)
    expect(service.hasFetchedLink(playlist)).toBe(true)
    expect(service.isOnAir(playlist)).toBe(true)
  })

  it('remembers a playlist that is off air', async () => {
    const playlist = h.factory('playlist').make()
    h.mock(http, 'get').mockResolvedValue({ url: null })

    await service.fetchLink(playlist)

    expect(service.hasFetchedLink(playlist)).toBe(true)
    expect(service.isOnAir(playlist)).toBe(false)
  })

  it('starts the radio', async () => {
    const playlist = h.factory('playlist').make()
    const postMock = h.mock(http, 'post').mockResolvedValue({ url: 'https://koel.test/radio/def/stream.mp3' })

    expect(await service.start(playlist)).toBe('https://koel.test/radio/def/stream.mp3')
    expect(postMock).toHaveBeenCalledWith(`playlists/${playlist.id}/radio`)
    expect(service.linkOf(playlist)).toBe('https://koel.test/radio/def/stream.mp3')
  })

  it('stops the radio', async () => {
    const playlist = h.factory('playlist').make()
    service.state.links[playlist.id] = 'https://koel.test/radio/abc/stream.mp3'
    const deleteMock = h.mock(http, 'delete').mockResolvedValue({})

    await service.stop(playlist)

    expect(deleteMock).toHaveBeenCalledWith(`playlists/${playlist.id}/radio`)
    expect(service.isOnAir(playlist)).toBe(false)
  })

  it.each(['genre', 'artist'] as const)('broadcasts the %s through its own endpoint', async type => {
    const source = h.factory(type).make()
    const postMock = h.mock(http, 'post').mockResolvedValue({ url: 'https://koel.test/radio/src/stream.mp3' })

    await service.start(source)

    expect(postMock).toHaveBeenCalledWith(`${type}s/${source.id}/radio`)
    expect(service.isOnAir(source)).toBe(true)
  })

  it('broadcasts the favorites through their own endpoint', async () => {
    const postMock = h.mock(http, 'post').mockResolvedValue({ url: 'https://koel.test/radio/fav/stream.mp3' })

    await service.start('favorites')

    expect(postMock).toHaveBeenCalledWith('favorites/radio')
    expect(service.isOnAir('favorites')).toBe(true)
  })

  it('broadcasts the library through its own endpoint', async () => {
    const postMock = h.mock(http, 'post').mockResolvedValue({ url: 'https://koel.test/radio/lib/stream.mp3' })

    await service.start('library')

    expect(postMock).toHaveBeenCalledWith('songs/radio')
    expect(service.isOnAir('library')).toBe(true)
  })
})
