import { orderBy } from 'lodash-es'
import { reactive } from 'vue'
import { http } from '@/services/http'
import { eventBus } from '@/utils/eventBus'
import { albumStore } from '@/stores/albumStore'
import { artistStore } from '@/stores/artistStore'
import { playableStore } from '@/stores/playableStore'

export interface TaggedItems {
  songs: Song[]
  albums: Album[]
  artists: Artist[]
}

const taggableTypes = {
  songs: 'playable',
  albums: 'album',
  artists: 'artist',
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

  async fetchItems(id: Tag['id']): Promise<TaggedItems> {
    const items = await http.get<TaggedItems>(`tags/${id}/items`)

    return {
      songs: playableStore.syncWithVault(items.songs) as Song[],
      albums: albumStore.syncWithVault(items.albums),
      artists: artistStore.syncWithVault(items.artists),
    }
  },

  async rename(tag: Tag, name: Tag['name']) {
    const updated = await http.put<Tag>(`tags/${tag.id}`, { name })
    await this.fetchAll()

    return updated
  },

  async delete(tag: Tag) {
    await http.delete(`tags/${tag.id}`)
    this.state.tags = this.state.tags.filter(existing => existing.id !== tag.id)
  },
}
