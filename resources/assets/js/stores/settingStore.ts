import isMobile from 'ismobilejs'
import { reactive } from 'vue'
import { merge } from '@/utils/helpers'
import { http } from '@/services/http'
import { commonStore } from '@/stores/commonStore'

const HTTP_ACCEPTED = 202

export const settingStore = {
  state: reactive<Settings>({
    media_path: '',
  }),

  init(settings: Settings) {
    merge(this.state, settings)
  },

  /** Resolves to whether the scan goes on in the background. */
  async updateMediaPath(path: string) {
    const { status } = await http.request('put', 'settings/media-path', { path })

    this.state.media_path = path

    return status === HTTP_ACCEPTED
  },

  async updateBranding(data: Partial<Branding>) {
    await http.put('settings/branding', data)
  },

  async updateAi(data: { enabled: boolean; provider: AiProvider; api_key?: string }) {
    const ai = await http.put<AiSettings>('settings/ai', data)
    this.state.ai = ai
    commonStore.state.uses_ai = ai.enabled && Boolean(ai.provider) && ai.has_api_key
  },

  async updateYouTubeApiKey(apiKey: string | null) {
    const { enabled, ...youtube } = await http.put<YouTubeSettings & { enabled: boolean }>('settings/youtube', {
      api_key: apiKey,
    })

    this.state.youtube = youtube
    commonStore.state.uses_you_tube = enabled && !isMobile.any
  },
}
