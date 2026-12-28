import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { http } from '@/services/http'
import { eventBus } from '@/utils/eventBus'
import { albumStore } from '@/stores/albumStore'
import { artistStore } from '@/stores/artistStore'
import models from '@/config/smart-playlist/models'
import { playableStore } from '@/stores/playableStore'
import { playlistStore } from '@/stores/playlistStore'
import { radioStationStore } from '@/stores/radioStationStore'
import { tagStore } from '@/stores/tagStore'

describe('tagStore', () => {
  const h = createHarness({
    beforeEach: () => (tagStore.state.tags = []),
  })

  it('keeps tags sorted by name regardless of case', () => {
    const rock = h.factory('tag').make({ name: 'rock' })
    const chill = h.factory('tag').make({ name: 'Chill' })

    tagStore.init([rock, chill])

    expect(tagStore.state.tags).toEqual([chill, rock])
  })

  it('fetches the tags shared by several items', async () => {
    const albums = h.factory('album').make(2)
    const tags = [h.factory('tag').make()]
    const postMock = h.mock(http, 'post').mockResolvedValue(tags)

    expect(await tagStore.fetchShared(albums)).toEqual(tags)
    expect(postMock).toHaveBeenCalledWith('tags/shared', { type: 'album', ids: albums.map(album => album.id) })
  })

  it('names podcasts and radio stations by their taggable types', async () => {
    const podcast = h.factory('podcast').make()
    const station = h.factory('radio-station').make()
    const postMock = h.mock(http, 'post').mockResolvedValue([])

    await tagStore.fetchShared([podcast])
    await tagStore.fetchShared([station])

    expect(postMock).toHaveBeenCalledWith('tags/shared', { type: 'podcast', ids: [podcast.id] })
    expect(postMock).toHaveBeenCalledWith('tags/shared', { type: 'radio-station', ids: [station.id] })
  })

  it('updates the tags of several items and takes the returned tags', async () => {
    const songs = h.factory('song').make(2)
    const tags = h.factory('tag').make(2)
    const putMock = h.mock(http, 'put').mockResolvedValue(tags)
    const emitMock = h.mock(eventBus, 'emit')

    await tagStore.updateTaggableTags(songs, ['Chill'], ['Rock'])

    expect(putMock).toHaveBeenCalledWith('tags/assignments', {
      type: 'playable',
      ids: songs.map(song => song.id),
      add: ['Chill'],
      remove: ['Rock'],
    })
    expect(tagStore.state.tags).toHaveLength(2)
    expect(emitMock).toHaveBeenCalledWith('TAGS_UPDATED')
  })

  it('fetches a tag with the count and length of its songs', async () => {
    const tag = { ...h.factory('tag').make(), song_count: 2, length: 300 }
    h.mock(http, 'get').mockResolvedValue(tag)

    expect(await tagStore.fetchOne(tag.id)).toEqual(tag)
    expect(http.get).toHaveBeenCalledWith(`tags/${tag.id}`)
  })

  it('fetches the songs of a tag to queue', async () => {
    const songs = h.factory('song').make(2)
    h.mock(http, 'get').mockResolvedValue(songs)
    const syncMock = h.mock(playableStore, 'syncWithVault').mockReturnValue(songs)

    expect(await tagStore.fetchSongsToQueue('some-tag', true)).toEqual(songs)
    expect(http.get).toHaveBeenCalledWith('tags/some-tag/songs/queue?limit=500&random=true')
    expect(syncMock).toHaveBeenCalledWith(songs)
  })

  it('pages through the songs of a tag', async () => {
    const songs = h.factory('song').make(2)
    h.mock(http, 'get').mockResolvedValue({ data: songs, meta: { next_cursor: 'next-token' } })
    const syncMock = h.mock(playableStore, 'syncWithVault').mockReturnValue(songs)

    expect(await tagStore.paginateSongs('some-tag', { cursor: 'prev-token', sort: 'title', order: 'desc' })).toEqual({
      items: songs,
      nextCursor: 'next-token',
    })

    expect(http.get).toHaveBeenCalledWith('tags/some-tag/songs?cursor=prev-token&sort=title&order=desc')
    expect(syncMock).toHaveBeenCalledWith(songs)
  })

  it('pages through the albums of a tag', async () => {
    const albums = h.factory('album').make(2)
    h.mock(http, 'get').mockResolvedValue({ data: albums, meta: { next_cursor: null } })
    const syncMock = h.mock(albumStore, 'syncWithVault').mockReturnValue(albums)

    expect(await tagStore.paginateAlbums('some-tag', 'token')).toEqual({ items: albums, nextCursor: null })
    expect(http.get).toHaveBeenCalledWith('tags/some-tag/albums?cursor=token')
    expect(syncMock).toHaveBeenCalledWith(albums)
  })

  it('pages through the artists of a tag', async () => {
    const artists = h.factory('artist').make(2)
    h.mock(http, 'get').mockResolvedValue({ data: artists, meta: { next_cursor: null } })
    const syncMock = h.mock(artistStore, 'syncWithVault').mockReturnValue(artists)

    expect(await tagStore.paginateArtists('some-tag', 'token')).toEqual({ items: artists, nextCursor: null })
    expect(http.get).toHaveBeenCalledWith('tags/some-tag/artists?cursor=token')
    expect(syncMock).toHaveBeenCalledWith(artists)
  })

  it('pages through the podcasts of a tag', async () => {
    const podcasts = h.factory('podcast').make(2)
    h.mock(http, 'get').mockResolvedValue({ data: podcasts, meta: { next_cursor: null } })

    expect(await tagStore.paginatePodcasts('some-tag', 'token')).toEqual({ items: podcasts, nextCursor: null })
    expect(http.get).toHaveBeenCalledWith('tags/some-tag/podcasts?cursor=token')
  })

  it('pages through the radio stations of a tag', async () => {
    const stations = h.factory('radio-station').make(2)
    h.mock(http, 'get').mockResolvedValue({ data: stations, meta: { next_cursor: null } })
    const syncMock = h.mock(radioStationStore, 'sync').mockReturnValue(stations)

    expect(await tagStore.paginateRadioStations('some-tag', 'token')).toEqual({ items: stations, nextCursor: null })
    expect(http.get).toHaveBeenCalledWith('tags/some-tag/radio-stations?cursor=token')
    expect(syncMock).toHaveBeenCalledWith(stations)
  })

  it('renames a tag', async () => {
    const tag = h.factory('tag').make({ name: 'Chill' })
    tagStore.init([tag])
    const renamed = { ...tag, name: 'Mellow' }
    h.mock(http, 'put').mockResolvedValue(renamed)
    h.mock(http, 'get').mockResolvedValue([renamed])

    expect(await tagStore.rename(tag, 'Mellow')).toEqual(renamed)

    expect(http.put).toHaveBeenCalledWith(`tags/${tag.id}`, { name: 'Mellow' })
    expect(tagStore.byId(tag.id)?.name).toBe('Mellow')
  })

  it('points smart playlist rules to the tag a rename merges into', async () => {
    const [tag, namesake] = h.factory('tag').make(2)
    tagStore.init([tag, namesake])
    const rule: SmartPlaylistRule = {
      id: crypto.randomUUID(),
      model: models.find(model => model.name === 'tag')!,
      operator: 'is',
      value: [tag.id],
    }
    const playlist = h.factory('playlist').make({ is_smart: true, rules: [{ id: crypto.randomUUID(), rules: [rule] }] })
    playlistStore.init([h.factory('playlist').make({ rules: null as any }), playlist])
    h.mock(http, 'put').mockResolvedValue(namesake)
    h.mock(http, 'get').mockResolvedValue([namesake])

    await tagStore.rename(tag, namesake.name)

    expect(playlist.rules[0].rules[0].value).toEqual([namesake.id])
  })

  it('deletes a tag', async () => {
    const [tag, otherTag] = h.factory('tag').make(2)
    tagStore.init([tag, otherTag])
    const deleteMock = h.mock(http, 'delete')

    await tagStore.delete(tag)

    expect(deleteMock).toHaveBeenCalledWith(`tags/${tag.id}`)
    expect(tagStore.state.tags).toEqual([otherTag])
  })
})
