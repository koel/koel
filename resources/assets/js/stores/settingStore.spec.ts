import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { http } from '@/services/http'
import { commonStore } from '@/stores/commonStore'
import { settingStore } from '@/stores/settingStore'

describe('settingStore', () => {
  const h = createHarness()

  it('initializes the store', () => {
    settingStore.init({ media_path: '/media/path' })
    expect(settingStore.state.media_path).toEqual('/media/path')
  })

  it('updates the media path', async () => {
    const requestMock = h.mock(http, 'request').mockResolvedValue({ data: '', status: 204 })

    expect(await settingStore.updateMediaPath('/dev/null')).toBe(false)
    expect(requestMock).toHaveBeenCalledWith('put', 'settings/media-path', { path: '/dev/null' })
    expect(settingStore.state.media_path).toEqual('/dev/null')
  })

  it('tells when the scan of a new media path goes on in the background', async () => {
    h.mock(http, 'request').mockResolvedValue({ data: '', status: 202 })

    expect(await settingStore.updateMediaPath('/dev/null')).toBe(true)
  })

  it('updates branding', async () => {
    const putMock = h.mock(http, 'put')
    await settingStore.updateBranding({
      name: 'Koel',
    })

    expect(putMock).toHaveBeenCalledWith('settings/branding', { name: 'Koel' })
  })

  it.each<[AiSettings, boolean]>([
    [{ enabled: true, provider: 'openai', has_api_key: true }, true],
    [{ enabled: false, provider: 'openai', has_api_key: true }, false],
    [{ enabled: true, provider: 'openai', has_api_key: false }, false],
  ])('shows or hides the AI assistant after saving %o', async (saved, usesAi) => {
    commonStore.state.uses_ai = !usesAi
    h.mock(http, 'put').mockResolvedValue(saved)

    await settingStore.updateAi({ enabled: saved.enabled, provider: 'openai' })

    expect(commonStore.state.uses_ai).toBe(usesAi)
  })

  it('shows or hides YouTube after saving its API key', async () => {
    commonStore.state.uses_you_tube = true
    const putMock = h.mock(http, 'put').mockResolvedValue({ has_api_key: false, enabled: false })

    await settingStore.updateYouTubeApiKey(null)

    expect(putMock).toHaveBeenCalledWith('settings/youtube', { api_key: null })
    expect(settingStore.state.youtube).toEqual({ has_api_key: false })
    expect(commonStore.state.uses_you_tube).toBe(false)
  })
})
