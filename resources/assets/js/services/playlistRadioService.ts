import { reactive } from 'vue'
import { http } from '@/services/http'

interface PlaylistRadioLink {
  url: string | null
}

export type RadioSource = Playlist | Genre | Artist | 'favorites'

const keyOf = (source: RadioSource) => (source === 'favorites' ? source : source.id)

const endpointOf = (source: RadioSource) =>
  source === 'favorites' ? 'favorites/radio' : `${source.type}/${source.id}/radio`

export const playlistRadioService = {
  state: reactive({
    links: {} as Record<string, string | null>,
  }),

  isOnAir(source: RadioSource) {
    return Boolean(this.state.links[keyOf(source)])
  },

  linkOf(source: RadioSource) {
    return this.state.links[keyOf(source)] ?? null
  },

  hasFetchedLink(source: RadioSource) {
    return keyOf(source) in this.state.links
  },

  async fetchLink(source: RadioSource) {
    const { url } = await http.get<PlaylistRadioLink>(endpointOf(source))
    this.state.links[keyOf(source)] = url

    return url
  },

  async start(source: RadioSource) {
    const { url } = await http.post<PlaylistRadioLink>(endpointOf(source))
    this.state.links[keyOf(source)] = url

    return url!
  },

  async stop(source: RadioSource) {
    await http.delete(endpointOf(source))
    this.state.links[keyOf(source)] = null
  },
}
