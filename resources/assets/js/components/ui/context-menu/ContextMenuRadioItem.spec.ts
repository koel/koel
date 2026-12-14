import { describe, expect, it, vi } from 'vite-plus/test'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { playlistRadioService } from '@/services/playlistRadioService'
import { copyText } from '@/utils/helpers'
import Component from './ContextMenuRadioItem.vue'

vi.mock('@/utils/helpers', async original => {
  const mod = await original<typeof import('@/utils/helpers')>()
  return { ...mod, copyText: vi.fn() }
})

describe('contextMenuRadioItem.vue', () => {
  const h = createHarness({
    beforeEach: () => {
      vi.mocked(copyText).mockClear()
      playlistRadioService.state.links = {}
    },
  })

  it('broadcasts the source as radio and copies the link', async () => {
    const source = h.factory('artist').make()
    const fetchLinkMock = h.mock(playlistRadioService, 'fetchLink').mockResolvedValue(null)
    const startMock = h.mock(playlistRadioService, 'start').mockResolvedValue('https://koel.test/radio/abc')
    h.render(Component, { props: { source } })

    expect(fetchLinkMock).toHaveBeenCalledWith(source)
    await h.user.click(screen.getByRole('menuitem', { name: 'Broadcast as Radio' }))

    await waitFor(() => {
      expect(startMock).toHaveBeenCalledWith(source)
      expect(copyText).toHaveBeenCalledWith('https://koel.test/radio/abc')
    })
  })

  it('copies the link of a source on air', async () => {
    const source = h.factory('artist').make()
    const fetchLinkMock = h.mock(playlistRadioService, 'fetchLink')
    const startMock = h.mock(playlistRadioService, 'start')
    playlistRadioService.state.links = { [source.id]: 'https://koel.test/radio/abc' }
    h.render(Component, { props: { source } })

    await h.user.click(screen.getByRole('menuitem', { name: 'Copy Radio Link' }))

    await waitFor(() => expect(copyText).toHaveBeenCalledWith('https://koel.test/radio/abc'))
    expect(startMock).not.toHaveBeenCalled()
    expect(fetchLinkMock).not.toHaveBeenCalled()
  })
})
