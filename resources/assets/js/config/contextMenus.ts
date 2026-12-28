import type { RadioSource } from '@/services/playlistRadioService'

export interface ContextMenus {
  ALBUM: { album: Album }
  ALL_SONGS: Record<string, never>
  ARTIST: { artist: Artist }
  FAVORITES: { playables: Playable[] }
  GENRE: { genre: Genre }
  LISTEN_TOGETHER: Record<string, never>
  LISTEN_TOGETHER_START: Record<string, never>
  MEDIA_BROWSER: { items: MaybeArray<Song | Folder> }
  PLAYABLES: { playables: Playable[] }
  PLAYLIST: { playlist: Playlist }
  PLAYLIST_RADIO: { source: RadioSource }
  PLAYLIST_FOLDER: { folder: PlaylistFolder }
  PODCAST: { podcast: Podcast }
  RADIO_STATION: { station: RadioStation }
  SELECTED_ALBUMS: { albums: Album[] }
  SELECTED_ARTISTS: { artists: Artist[] }
  SELECTED_RADIO_STATIONS: { stations: RadioStation[] }
  TAG: { tag: Tag }
  USER: { user: User }
  THEME: { theme: Theme }
}
