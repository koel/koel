import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { http } from '@/services/http'
import { eventBus } from '@/utils/eventBus'
import { albumStore } from '@/stores/albumStore'
import { artistStore } from '@/stores/artistStore'
import { playableStore } from '@/stores/playableStore'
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

  it('fetches the items of a tag into the vaults', async () => {
    const items = {
      songs: [h.factory('song').make()],
      albums: [h.factory('album').make()],
      artists: [h.factory('artist').make()],
    }

    h.mock(http, 'get').mockResolvedValue(items)
    const songSyncMock = h.mock(playableStore, 'syncWithVault').mockReturnValue(items.songs)
    const albumSyncMock = h.mock(albumStore, 'syncWithVault').mockReturnValue(items.albums)
    const artistSyncMock = h.mock(artistStore, 'syncWithVault').mockReturnValue(items.artists)

    expect(await tagStore.fetchItems('some-tag')).toEqual(items)
    expect(http.get).toHaveBeenCalledWith('tags/some-tag/items')
    expect(songSyncMock).toHaveBeenCalledWith(items.songs)
    expect(albumSyncMock).toHaveBeenCalledWith(items.albums)
    expect(artistSyncMock).toHaveBeenCalledWith(items.artists)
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

  it('deletes a tag', async () => {
    const [tag, otherTag] = h.factory('tag').make(2)
    tagStore.init([tag, otherTag])
    const deleteMock = h.mock(http, 'delete')

    await tagStore.delete(tag)

    expect(deleteMock).toHaveBeenCalledWith(`tags/${tag.id}`)
    expect(tagStore.state.tags).toEqual([otherTag])
  })
})
