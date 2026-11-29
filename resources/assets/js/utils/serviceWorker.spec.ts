import { afterEach, describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { registerServiceWorker } from './serviceWorker'

describe('registerServiceWorker', () => {
  createHarness()

  afterEach(() => {
    vi.unstubAllGlobals()
    window.KOEL.base_url = 'http://test/'
  })

  it.each([
    ['http://test/', 'http://test/sw.js'],
    ['http://test/music/', 'http://test/music/sw.js'],
  ])('registers the service worker from the base URL %s regardless of the current page', async (baseUrl, swUrl) => {
    window.KOEL.base_url = baseUrl
    history.replaceState(null, '', '/playlists/some-playlist-id')
    const registerMock = vi.fn().mockResolvedValue({ update: vi.fn() })
    vi.stubGlobal('navigator', { serviceWorker: { register: registerMock } })

    await registerServiceWorker()

    expect(registerMock).toHaveBeenCalledWith(swUrl)
  })

  it('does nothing when service workers are not supported', async () => {
    vi.stubGlobal('navigator', {})

    await expect(registerServiceWorker()).resolves.toBeUndefined()
  })
})
