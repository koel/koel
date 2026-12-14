import type { Mock } from 'vite-plus/test'
import { describe, expect, it, vi } from 'vite-plus/test'
import { screen } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { playlistRadioService } from '@/services/playlistRadioService'
import { copyText } from '@/utils/helpers'
import { useContextMenu } from '@/composables/useContextMenu'
import { assertOpenContextMenu } from '@/__tests__/assertions'
import PlaylistRadioContextMenu from '@/components/playlist/PlaylistRadioContextMenu.vue'
import Component from './PlaylistRadioButton.vue'

const mockHandleHttpError = vi.fn()

vi.mock('@/composables/useContextMenu')

vi.mock('@/composables/useErrorHandler', () => ({
  useErrorHandler: () => ({
    handleHttpError: mockHandleHttpError,
  }),
}))

vi.mock('@/utils/helpers', async original => {
  const mod = await original<typeof import('@/utils/helpers')>()
  return { ...mod, copyText: vi.fn() }
})

describe('playlistRadioButton.vue', () => {
  const h = createHarness({
    beforeEach: () => {
      playlistRadioService.state.links = {}
      vi.mocked(copyText).mockClear()
    },
  })

  it('broadcasts and copies the link', async () => {
    const playlist = h.factory('playlist').make()
    const startMock = h.mock(playlistRadioService, 'start').mockResolvedValue('https://koel.test/radio/abc')
    h.render(Component, { props: { source: playlist } })

    await h.user.click(screen.getByTestId('playlist-radio-btn'))

    expect(startMock).toHaveBeenCalledWith(playlist)
    expect(copyText).toHaveBeenCalledWith('https://koel.test/radio/abc')
  })

  it('reports a failed broadcast', async () => {
    const error = new Error('Server error')
    h.mock(playlistRadioService, 'start').mockRejectedValue(error)
    h.render(Component, { props: { source: 'favorites' } })

    await h.user.click(screen.getByTestId('playlist-radio-btn'))

    expect(mockHandleHttpError).toHaveBeenCalledWith(error)
  })

  it('opens the radio menu while on air', async () => {
    const { openContextMenu } = useContextMenu()
    const playlist = h.factory('playlist').make()
    playlistRadioService.state.links = { [playlist.id]: 'https://koel.test/radio/abc' }
    const startMock = h.mock(playlistRadioService, 'start')
    h.render(Component, { props: { source: playlist } })

    expect(screen.getByTestId('playlist-radio-btn').dataset.onAir).toBeDefined()
    await h.user.click(screen.getByTestId('playlist-radio-btn'))

    await assertOpenContextMenu(openContextMenu as Mock, PlaylistRadioContextMenu, { source: playlist })
    expect(startMock).not.toHaveBeenCalled()
  })
})
