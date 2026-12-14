import { describe, expect, it, vi } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { playlistRadioService } from '@/services/playlistRadioService'
import { copyText } from '@/utils/helpers'
import Component from './PlaylistRadioContextMenu.vue'

const mockShowConfirmDialog = vi.fn()

vi.mock('@/composables/useDialogBox', () => ({
  useDialogBox: () => ({
    showConfirmDialog: mockShowConfirmDialog,
  }),
}))

vi.mock('@/utils/helpers', async original => {
  const mod = await original<typeof import('@/utils/helpers')>()
  return { ...mod, copyText: vi.fn() }
})

describe('playlistRadioContextMenu.vue', () => {
  const h = createHarness({
    beforeEach: () => {
      mockShowConfirmDialog.mockReset()
      vi.mocked(copyText).mockClear()
    },
  })

  const renderComponent = () => {
    const playlist = h.factory('playlist').make()
    playlistRadioService.state.links = { [playlist.id]: 'https://koel.test/radio/abc' }

    h.render(Component, { props: { source: playlist } })

    return { playlist }
  }

  it('copies the link', async () => {
    renderComponent()

    await h.user.click(screen.getByText('Copy Link'))

    expect(copyText).toHaveBeenCalledWith('https://koel.test/radio/abc')
  })

  it('stops broadcasting once confirmed', async () => {
    const { playlist } = renderComponent()
    mockShowConfirmDialog.mockResolvedValue(true)
    const stopMock = h.mock(playlistRadioService, 'stop')

    await h.user.click(screen.getByText('Stop Broadcasting'))

    await waitFor(() => expect(stopMock).toHaveBeenCalledWith(playlist))
  })

  it('keeps broadcasting when not confirmed', async () => {
    renderComponent()
    mockShowConfirmDialog.mockResolvedValue(false)
    const stopMock = h.mock(playlistRadioService, 'stop')

    await h.user.click(screen.getByText('Stop Broadcasting'))

    await h.tick(2)
    expect(stopMock).not.toHaveBeenCalled()
  })
})
