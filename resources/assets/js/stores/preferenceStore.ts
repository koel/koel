import { reactive, ref } from 'vue'
import { http } from '@/services/http'
import { lastWriteWins } from '@/utils/lastWriteWins'
import { forceReloadWindow } from '@/utils/helpers'

export const defaultPreferences: UserPreferences = {
  volume: 7,
  show_now_playing_notification: true,
  repeat_mode: 'NO_REPEAT',
  confirm_before_closing: false,
  equalizer: {
    name: 'Default',
    preamp: 0,
    gains: [0, 0, 0, 0, 0, 0, 0, 0, 0, 0],
  },
  current_equalizer_preset: {
    name: 'Default',
    preamp: 0,
    gains: [0, 0, 0, 0, 0, 0, 0, 0, 0, 0],
  },
  equalizer_presets: [],
  albums_view_mode: 'grid',
  artists_view_mode: 'grid',
  radio_stations_view_mode: 'grid',
  albums_sort_field: 'name',
  artists_sort_field: 'name',
  genres_sort_field: 'name',
  podcasts_sort_field: 'title',
  radio_stations_sort_field: 'name',
  albums_sort_order: 'asc',
  artists_sort_order: 'asc',
  genres_sort_order: 'asc',
  podcasts_sort_order: 'asc',
  radio_stations_sort_order: 'asc',
  albums_favorites_only: false,
  artists_favorites_only: false,
  podcasts_favorites_only: false,
  radio_stations_favorites_only: false,
  transcode_on_mobile: false,
  transcode_quality: 128,
  stream_lossless_when_supported: true,
  support_bar_no_bugging: false,
  show_album_art_overlay: true,
  lyrics_zoom_level: 1,
  theme: 'classic',
  visualizer: 'default',
  active_extra_panel_tab: null,
  make_uploads_public: false,
  detect_duplicate_uploads: true,
  include_public_media: true,
  continuous_playback: false,
  crossfade_duration: 0,
  music_playback_speed: 1,
  podcast_playback_speed: 1,
  normalize_volume: true,
  show_waveform: true,
  home_blocks_order: [],
}

const preferenceSavers = new Map<keyof UserPreferences, (value: any) => Promise<boolean>>()

const preferenceStore = {
  isTemporary: false,
  initialized: ref(false),

  state: reactive<UserPreferences>(structuredClone(defaultPreferences)),

  init(preferences: Partial<UserPreferences> = {}) {
    for (const key of Object.keys(this.state)) {
      if (!(key in defaultPreferences)) {
        delete (this.state as Record<string, unknown>)[key]
      }
    }

    Object.assign(this.state, structuredClone(defaultPreferences), preferences)

    for (const key of ['albums_view_mode', 'artists_view_mode', 'radio_stations_view_mode'] as const) {
      if ((this.state[key] as string) === 'thumbnails') {
        this.state[key] = 'grid'
      }
    }
    if (this.state.albums_view_mode === 'list') {
      this.state.albums_view_mode = 'table'
    }
    if (this.state.artists_view_mode === 'list') {
      this.state.artists_view_mode = 'table'
    }

    this.setupProxy()

    this.initialized.value = true
  },

  /**
   * Proxy the state properties, so that each can be directly accessed using the key.
   */
  setupProxy() {
    Object.keys(this.state).forEach(key => {
      Object.defineProperty(this, key, {
        get: (): any => this.get(key),
        set: (value: any): void => {
          this.set(key, value)
        },
        configurable: true,
      })
    })
  },

  set(key: keyof UserPreferences, value: any) {
    if (this.state[key] === value) {
      return
    }

    this.state[key] = value

    if (!this.isTemporary) {
      this.update(key, value)
    } else {
      this.isTemporary = false
    }
  },

  get(key: keyof UserPreferences) {
    return this.state?.[key]
  },

  async update(key: keyof UserPreferences, value: any) {
    if (!preferenceSavers.has(key)) {
      preferenceSavers.set(
        key,
        lastWriteWins(latestValue => http.silently.withRetries.patch('me/preferences', { key, value: latestValue })),
      )
    }

    const saved = await preferenceSavers.get(key)!(value)

    if (saved && key === 'include_public_media') {
      forceReloadWindow()
    }
  },

  // Calling preferenceStore.temporary.volume = 7 won't trigger saving.
  // This is useful in tests as it doesn't create stray HTTP requests.
  get temporary() {
    this.isTemporary = true
    return this as unknown as ExportedType
  },
}

type ExportedType = Omit<typeof preferenceStore, 'setupProxy' | 'isTemporary'> & UserPreferences

const exported = preferenceStore as unknown as ExportedType

export { exported as preferenceStore }
