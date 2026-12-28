import { orderBy } from 'lodash-es'
import { reactive } from 'vue'
import { http } from '@/services/http'
import { eventBus } from '@/utils/eventBus'
import { flattenParams } from '@/utils/helpers'
import { albumStore } from '@/stores/albumStore'
import { artistStore } from '@/stores/artistStore'
import { playableStore, type SongListCursorPaginateParams } from '@/stores/playableStore'
import { playlistStore } from '@/stores/playlistStore'
import { radioStationStore } from '@/stores/radioStationStore'

export interface TagWithSongsSummary extends Tag {
  song_count: number
  length: number
}

const taggableTypes = {
  songs: 'playable',
  albums: 'album',
  artists: 'artist',
  podcasts: 'podcast',
  'radio-stations': 'radio-station',
} as const

const identify = (taggables: Taggable[]) => ({
  type: taggableTypes[taggables[0].type],
  ids: taggables.map(taggable => taggable.id),
})

export const tagStore = {
  state: reactive<{ tags: Tag[] }>({
    tags: [],
  }),

  init(tags: Tag[]) {
    this.state.tags = orderBy(tags, tag => tag.name.toLowerCase())
  },

  async fetchAll() {
    this.init(await http.get<Tag[]>('tags'))
  },

  async refresh() {
    await this.fetchAll()
    eventBus.emit('TAGS_UPDATED')
  },

  byId(id: Tag['id']) {
    return this.state.tags.find(tag => tag.id === id)
  },

  async fetchShared(taggables: Taggable[]) {
    return await http.post<Tag[]>('tags/shared', identify(taggables))
  },

  async updateTaggableTags(taggables: Taggable[], added: Tag['name'][], removed: Tag['name'][]) {
    this.init(await http.put<Tag[]>('tags/assignments', { ...identify(taggables), add: added, remove: removed }))
    eventBus.emit('TAGS_UPDATED')
  },

  async fetchOne(id: Tag['id']) {
    return await http.get<TagWithSongsSummary>(`tags/${id}`)
  },

  async fetchSongsToQueue(id: Tag['id'], random = false, limit = 500) {
    const query = new URLSearchParams({ limit: String(limit), random: String(random) })

    return playableStore.syncWithVault(await http.get<Song[]>(`tags/${id}/songs/queue?${query}`)) as Song[]
  },

  async paginateSongs(id: Tag['id'], params: SongListCursorPaginateParams) {
    const query = new URLSearchParams(flattenParams(params))
    query.set('cursor', params.cursor ?? '')

    const resource = await http.get<CursorPaginatorResource<Song>>(`tags/${id}/songs?${query}`)

    return { items: playableStore.syncWithVault(resource.data) as Song[], nextCursor: resource.meta.next_cursor }
  },

  async paginateAlbums(id: Tag['id'], cursor: string) {
    const resource = await http.get<CursorPaginatorResource<Album>>(
      `tags/${id}/albums?${new URLSearchParams({ cursor })}`,
    )

    return { items: albumStore.syncWithVault(resource.data), nextCursor: resource.meta.next_cursor }
  },

  async paginateArtists(id: Tag['id'], cursor: string) {
    const resource = await http.get<CursorPaginatorResource<Artist>>(
      `tags/${id}/artists?${new URLSearchParams({ cursor })}`,
    )

    return { items: artistStore.syncWithVault(resource.data), nextCursor: resource.meta.next_cursor }
  },

  async paginatePodcasts(id: Tag['id'], cursor: string) {
    const resource = await http.get<CursorPaginatorResource<Podcast>>(
      `tags/${id}/podcasts?${new URLSearchParams({ cursor })}`,
    )

    return { items: resource.data, nextCursor: resource.meta.next_cursor }
  },

  async paginateRadioStations(id: Tag['id'], cursor: string) {
    const resource = await http.get<CursorPaginatorResource<RadioStation>>(
      `tags/${id}/radio-stations?${new URLSearchParams({ cursor })}`,
    )

    return { items: radioStationStore.sync(resource.data), nextCursor: resource.meta.next_cursor }
  },

  async rename(tag: Tag, name: Tag['name']) {
    const updated = await http.put<Tag>(`tags/${tag.id}`, { name })

    if (updated.id !== tag.id) {
      this.pointSmartPlaylistRulesToTag(tag, updated)
    }

    await this.fetchAll()

    return updated
  },

  pointSmartPlaylistRulesToTag(from: Tag, to: Tag) {
    playlistStore.state.playlists
      .filter(playlist => playlist.is_smart)
      .flatMap(playlist => playlist.rules)
      .flatMap(group => group.rules)
      .filter(rule => rule.model.name === 'tag')
      .forEach(rule => (rule.value = rule.value.map(id => (id === from.id ? to.id : id))))
  },

  async delete(tag: Tag) {
    await http.delete(`tags/${tag.id}`)
    this.state.tags = this.state.tags.filter(existing => existing.id !== tag.id)
  },
}
